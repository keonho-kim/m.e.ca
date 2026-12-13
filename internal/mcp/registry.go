// Purpose: Find HTTP endpoint suggestions without installing code or sending workspace information.
// Pattern: Read-only public registry adapter.
// Usage: The user explicitly submits a registry query through the MCP settings.
// Related: internal/mcp/runtime.go.
package mcp

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

func registry(ctx context.Context, params json.RawMessage) ([]Server, error) {
	var input struct{ Search string }
	if json.Unmarshal(params, &input) != nil || len(input.Search) > 120 || strings.TrimSpace(input.Search) == "" {
		return nil, invalid("registry search")
	}
	ctx, stop := context.WithTimeout(ctx, 12*time.Second)
	defer stop()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://registry.modelcontextprotocol.io/v0.1/servers?limit=40&version=latest&search="+url.QueryEscape(input.Search), nil)
	if err != nil {
		return nil, err
	}
	t := newHTTPTransport()
	defer t.CloseIdleConnections()
	resp, err := (&http.Client{Transport: t, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}).Do(req)
	if err != nil {
		return nil, failed(ctx, "registry")
	}
	defer resp.Body.Close()
	var catalog struct {
		Servers []struct {
			Server struct {
				Name    string
				Remotes []struct{ Type, URL string }
			}
		}
	}
	if resp.StatusCode != 200 || json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&catalog) != nil {
		return nil, failed(ctx, "registry")
	}
	out := []Server{}
	for _, item := range catalog.Servers {
		for _, remote := range item.Server.Remotes {
			if remote.Type != "streamable-http" || !strings.HasPrefix(remote.URL, "https://") {
				continue
			}
			pieces := strings.Split(item.Server.Name, "/")
			s := Server{Scope: "project", Name: pieces[len(pieces)-1], Transport: "http", Target: remote.URL}
			if validate(s) == nil {
				out = append(out, s)
			}
		}
	}
	return out, nil
}
