// Purpose: Attach at most one verified, relevant guide to an installed engineering skill.
// Pattern: Optional enrichment after ordinary skill authorization.
// Usage: The local load_skill adapter requests guidance for an explicit topic.
// Related: internal/skills/reader.go, internal/skills/search/ranking.go, internal/skills/resources.go.
package skills

import (
	"context"
	"strings"

	"github.com/keonho-kim/meca/internal/skills/instruction"
	"github.com/keonho-kim/meca/internal/skills/search"
)

type TopicReference struct {
	Path     string `json:"path"`
	Revision string `json:"revision"`
	Text     string `json:"text"`
}

type GuidedDocument struct {
	instruction.Document
	Reference  *TopicReference `json:"reference,omitempty"`
	Candidates []string        `json:"candidates,omitempty"`
}

// ForTopic keeps the authorized skill useful even if the optional index or file
// disappears. Only expose a reference body through the normal redacting reader.
func (r *Reader) ForTopic(ctx context.Context, doc instruction.Document, topic string) GuidedDocument {
	result := GuidedDocument{Document: doc}
	name, ok := strings.CutPrefix(doc.ID, "meca:")
	if topic == "" || !ok || !search.Supports(name) {
		return result
	}
	matches, err := search.Find(ctx, r.home, name, topic)
	if err != nil {
		return result
	}
	if search.Confident(matches) {
		path := matches[0].Path
		const maxGuide = 8 << 10
		page, err := r.ReadFile(ctx, doc.ID, path, 0, maxGuide, "")
		if err == nil && !page.Binary && page.NextOffset == 0 && len(page.Text) <= maxGuide && page.Text != "" && r.clean(path) == path {
			result.Reference = &TopicReference{Path: path, Revision: page.Revision, Text: guideBody(page.Text)}
			return result
		}
	}
	for _, match := range matches {
		if r.clean(match.Path) == match.Path && len(match.Path) <= 512 {
			result.Candidates = append(result.Candidates, match.Path)
			if len(result.Candidates) == 3 {
				break
			}
		}
	}
	return result
}

// Only the automatic attachment omits the search header. Explicit reads preserve
// original byte offsets and content including HTML comments and fenced examples.
func guideBody(text string) string {
	heading, rest, ok := strings.Cut(text, "\n")
	if !ok || !strings.HasPrefix(heading, "# ") {
		return text
	}
	remaining := rest
	for {
		line, tail, ok := strings.Cut(remaining, "\n")
		if !ok || !strings.HasSuffix(line, " -->") || !(strings.HasPrefix(line, "<!-- keywords: ") || strings.HasPrefix(line, "<!-- uses: ")) {
			break
		}
		remaining = tail
	}
	if len(remaining) == len(rest) {
		return text
	}
	return heading + "\n" + remaining
}
