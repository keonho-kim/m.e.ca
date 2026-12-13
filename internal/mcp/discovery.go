// Purpose: Limit model discovery to relevant schemas and verify remote skill files.
// Pattern: Read-only SDK projections.
// Usage: invoke handles tools/search and skills/read using registered server capabilities.
// Related: internal/mcp/extensions.go, internal/mcp/client.go.
package mcp

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

type discoveryKey struct{}

type toolPage struct {
	version uint64
	cursor  string
	result  *sdk.ListToolsResult
}
type discoveryGroup struct {
	mu    sync.Mutex
	pages map[*connection]toolPage
}

// WithToolDiscovery scopes a page per active connection to one group of
// simultaneous reads. Only the SDK can reuse responses across groups.
func WithToolDiscovery(ctx context.Context) context.Context {
	return context.WithValue(ctx, discoveryKey{}, &discoveryGroup{pages: make(map[*connection]toolPage)})
}

func (c *connection) listTools(ctx context.Context, params *sdk.ListToolsParams) (*sdk.ListToolsResult, error) {
	shared, _ := ctx.Value(discoveryKey{}).(*discoveryGroup)
	if shared == nil || len(params.Meta) != 0 {
		return c.session.ListTools(ctx, params)
	}
	// The connection gate serializes one server. Never hold the group
	// lock across a network call to an independent server.
	version, cursor := c.toolsVersion.Load(), params.Cursor
	shared.mu.Lock()
	p, ok := shared.pages[c]
	shared.mu.Unlock()
	if ok && p.cursor == cursor && p.version == version {
		return p.result, nil
	}
	page, err := c.session.ListTools(ctx, params)
	if err == nil {
		shared.mu.Lock()
		shared.pages[c] = toolPage{version, cursor, page}
		shared.mu.Unlock()
	}
	return page, err
}

// Search one provider page at a time. A cursor belongs to its issuing server.
func searchTools(ctx context.Context, c *connection, data json.RawMessage) (any, error) {
	var query struct{ Query, Cursor string }
	if json.Unmarshal(data, &query) != nil || strings.TrimSpace(query.Query) == "" || len(query.Query) > 256 {
		return nil, invalid("query")
	}
	page, err := c.listTools(ctx, &sdk.ListToolsParams{Cursor: query.Cursor})
	if err != nil {
		return nil, err
	}
	terms := strings.Fields(strings.ToLower(query.Query))
	// Prefer all terms. If a caller included a business code or a synonym
	// absent from the schema, surface only the strongest partial candidates.
	best := 0
	matches := []*sdk.Tool{}
	truncated := false
	for _, t := range page.Tools {
		if t == nil {
			continue
		}
		text := strings.ToLower(t.Name + " " + t.Description)
		score := 0
		for _, term := range terms {
			if strings.Contains(text, term) {
				score++
			}
		}
		if score < best || score*2 < len(terms) {
			continue
		}
		if score > best {
			best = score
			matches = matches[:0]
			truncated = false
		}
		if len(matches) == 8 {
			truncated = true
			if best == len(terms) {
				break
			}
			continue
		}
		matches = append(matches, t)
	}
	result := map[string]any{"tools": matches, "nextCursor": page.NextCursor, "narrowQuery": truncated}
	if best > 0 && best < len(terms) {
		result["partialMatch"] = true
	}
	// A user-supplied record ID often appears only in tool arguments. On
	// a small complete catalog, avoid a separate list round trip on a miss.
	if best == 0 && query.Cursor == "" && page.NextCursor == "" && len(page.Tools) > 0 && len(page.Tools) <= 8 {
		if raw, err := json.Marshal(page.Tools); err == nil && len(raw) <= 8<<10 {
			result["alternatives"] = json.RawMessage(raw)
		}
	}
	return result, nil
}

// A URI alone does not establish skill provenance. Verify the selected file
// against the same registered server's current manifest before returning it.
func readSkill(ctx context.Context, c *sdk.ClientSession, data json.RawMessage) (any, error) {
	var p struct{ URI, File, Digest string }
	if json.Unmarshal(data, &p) != nil || p.URI == "" || p.Digest == "" {
		return nil, invalid("skill URI and digest")
	}
	if p.File == "" {
		p.File = p.URI
	}
	payload, _ := json.Marshal(map[string]string{"uri": p.URI})
	raw, err := extension(ctx, c, Request{Action: "skills/get", Params: payload})
	if err != nil {
		return nil, err
	}
	type manifest struct {
		URI       string
		Resources []struct {
			URI, Digest string
			Size        int64
		}
	}
	var item struct {
		manifest
		Skill *manifest
	}
	if json.Unmarshal(raw, &item) != nil {
		return nil, invalid("manifest")
	}
	selected := item.manifest
	if item.Skill != nil {
		selected = *item.Skill
	}
	if selected.URI != p.URI {
		return nil, stale()
	}
	for _, file := range selected.Resources {
		if file.URI != p.File || file.Digest != p.Digest {
			continue
		}
		if file.Size < 0 || file.Size > 1<<20 {
			return nil, budget()
		}
		result, err := c.ReadResource(ctx, &sdk.ReadResourceParams{URI: file.URI})
		if err != nil {
			return nil, err
		}
		if len(result.Contents) != 1 || result.Contents[0] == nil {
			return nil, stale()
		}
		src := result.Contents[0]
		body := src.Blob
		if body == nil {
			body = []byte(src.Text)
		}
		if src.URI != file.URI || int64(len(body)) != file.Size || fmt.Sprintf("sha256:%x", sha256.Sum256(body)) != file.Digest {
			return nil, stale()
		}
		return result, nil
	}
	return nil, stale()
}
