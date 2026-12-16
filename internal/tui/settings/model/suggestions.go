// Purpose: Match all words in a model ID and allow ordered abbreviations for a single word.
// Pattern: Pure function.
// Usage: Model input refreshes suggestions from the current connection's discovered IDs.
// Related: internal/tui/session/model_form_keys.go.
package model

import (
	"strings"

	"github.com/keonho-kim/meca/internal/searchmatch"
)

func suggestions(models []string, query string) []string {
	query = strings.ToLower(strings.TrimSpace(query))
	words := strings.Fields(query)
	var matches []string
	for _, model := range models {
		id := strings.ToLower(model)
		matched := true
		for _, word := range words {
			if !strings.Contains(id, word) {
				matched = false
				break
			}
		}
		if matched {
			matches = append(matches, model)
		}
	}
	if len(matches) == 0 && len(words) == 1 {
		for _, model := range models {
			if searchmatch.Subsequence(query, model) {
				matches = append(matches, model)
			}
		}
	}
	return matches
}
