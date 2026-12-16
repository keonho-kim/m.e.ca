// Purpose: Rank local and MCP tool names, parameter hints and descriptions consistently.
// Pattern: Bounded stable top-k selection.
// Usage: Code Mode and MCP offer strongest query coverage first.
// Related: internal/tools/codemode/discovery.go, internal/mcp/discovery.go.
package searchmatch

import (
	"slices"
	"strings"
)

type ToolQuery[T any] struct {
	terms   []string
	exact   string
	hits    int
	scores  []int
	limit   int
	Matches []T
	More    bool
}

func NewToolQuery[T any](q string, n int) *ToolQuery[T] {
	text := strings.ToLower(strings.TrimSpace(q))
	return &ToolQuery[T]{terms: strings.Fields(text), exact: text, Matches: []T{}, limit: n}
}

func (q *ToolQuery[T]) Partial() bool { return q.hits > 0 && q.hits < len(q.terms) }
func (q *ToolQuery[T]) Consider(value T, name, description, parameters string) {
	name = strings.ToLower(name)
	hits, score := 0, 0
	for _, term := range q.terms {
		switch {
		case strings.Contains(name, term):
			score += 4
		case strings.Contains(parameters, term):
			score += 2
		case strings.Contains(description, term):
			score++
		default:
			continue
		}
		hits++
	}
	if hits < q.hits || hits*2 < len(q.terms) {
		return
	}
	if hits > q.hits {
		q.Matches = slices.Delete(q.Matches, 0, len(q.Matches))
		q.scores = q.scores[:0]
		q.hits = hits
		q.More = false
	}
	if name == q.exact {
		score += 1024
	}
	i := 0
	for i < len(q.scores) && q.scores[i] >= score {
		i++
	}
	if len(q.Matches) == q.limit {
		q.More = true
		if i == q.limit {
			return
		}
		q.Matches = q.Matches[:q.limit-1]
		q.scores = q.scores[:q.limit-1]
	}
	q.Matches = slices.Insert(q.Matches, i, value)
	q.scores = slices.Insert(q.scores, i, score)
}
