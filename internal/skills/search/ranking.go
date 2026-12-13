// Purpose: Rank the strongest section of each guide and retain only the best matches.
// Pattern: Bounded ordered selection.
// Usage: Markdown scanning scores sections and Find returns results in display order.
// Related: internal/skills/search/search.go, internal/skills/search/markdown.go.
package search

import (
	"cmp"
	"slices"
	"strings"
)

type Match struct {
	Skill, Path, Heading, Excerpt string
	Line, Terms, Total            int
	score                         int
	technical                     bool
	example                       bool
}

func compare(a, b Match) int {
	if a.example != b.example {
		if a.example {
			return 1
		}
		return -1
	}
	return cmp.Or(cmp.Compare(b.score, a.score), strings.Compare(a.Skill, b.Skill), strings.Compare(a.Path, b.Path))
}

type results []Match

func (r *results) add(m Match) {
	if m.Terms == 0 || len(*r) > 0 && m.Terms < (*r)[0].Terms {
		return
	}
	if len(*r) > 0 && m.Terms > (*r)[0].Terms {
		*r = (*r)[:0]
	}
	i, _ := slices.BinarySearchFunc(*r, m, compare)
	const limit = 10
	if i >= limit {
		return
	}
	if len(*r) == limit {
		*r = (*r)[:limit-1]
	}
	*r = slices.Insert(*r, i, m)
}

// Only deliver a full reference when every term is backed by the topic itself
// and no other primary guide ties it. Body-only and use-case hits are leads.
func Confident(matches []Match) bool {
	if len(matches) == 0 {
		return false
	}
	best := matches[0]
	return best.Terms == best.Total && best.technical && !best.example &&
		(len(matches) == 1 || matches[1].example || best.score > matches[1].score)
}
