// Purpose: Normalize whole search terms and resolve dictionary-backed Korean compounds.
// Pattern: Query-local parser with bounded suffix matching.
// Usage: Find builds a query from the installed aliases and reuses its token buffer.
// Related: internal/skills/search/search.go, internal/config/bootstrap/defaults/architecture/scripts/terms.txt.
package search

import (
	"bufio"
	"io"
	"strings"
	"unicode"
	"unicode/utf8"
)

type query struct {
	aliases       map[string]string
	longest       int
	terms         []string
	phrase        string
	minimum       int
	compoundFound bool
	buffer        []byte
}

func parse(dictionary io.Reader, raw string) (*query, error) {
	q := &query{aliases: make(map[string]string)}
	lines := bufio.NewScanner(dictionary)
	for lines.Scan() {
		fields := strings.Fields(lines.Text())
		for i := 1; i < len(fields); i++ {
			q.aliases[fields[i]] = fields[0]
			q.longest = max(q.longest, len(fields[i]))
		}
	}
	if err := lines.Err(); err != nil {
		return nil, err
	}
	q.phrase = string(q.normalize([]byte(raw), true))
	seen := map[string]bool{}
	for _, w := range strings.Fields(q.phrase) {
		if !seen[w] {
			q.terms = append(q.terms, " "+w+" ")
			seen[w] = true
		}
	}
	q.minimum = len(q.terms)
	if strings.IndexFunc(raw, unicode.IsSpace) >= 0 || q.compoundFound {
		q.minimum = (q.minimum + 1) / 2
	}
	return q, nil
}

// Match complete aliases only. Prefer the longest prefix with a valid remainder.
func (q *query) compound(word string) string {
	if len(word) > 256 || strings.IndexFunc(word, func(r rune) bool { return !unicode.Is(unicode.Hangul, r) }) >= 0 {
		return word
	}
	suffix := make([]string, len(word)+1)
	for i := len(word) - 1; i >= 0; i-- {
		if !utf8.RuneStart(word[i]) {
			continue
		}
		for j := min(len(word), i+q.longest); j > i; j-- {
			if j != len(word) && suffix[j] == "" {
				continue
			}
			if term, ok := q.aliases[word[i:j]]; ok {
				suffix[i] = term
				if j < len(word) {
					suffix[i] += " " + suffix[j]
				}
				break
			}
		}
	}
	if suffix[0] == "" {
		return word
	}
	q.compoundFound = true
	return suffix[0]
}

// Pad terms with spaces to distinguish short names such as INP from input.
func (q *query) normalize(line []byte, expand bool) []byte {
	out := append(q.buffer[:0], ' ')
	for i := 0; i < len(line); {
		start := len(out)
		for i < len(line) {
			b := line[i]
			if b < utf8.RuneSelf {
				i++
				if b >= 'A' && b <= 'Z' {
					b += 'a' - 'A'
				}
				if !(b >= 'a' && b <= 'z' || b >= '0' && b <= '9') {
					break
				}
				out = append(out, b)
			} else {
				r, n := utf8.DecodeRune(line[i:])
				i += n
				if !unicode.IsLetter(r) && !unicode.IsNumber(r) {
					break
				}
				out = utf8.AppendRune(out, unicode.ToLower(r))
			}
		}
		if len(out) == start {
			continue
		}
		word := out[start:]
		if alias, ok := q.aliases[string(word)]; ok {
			out = append(out[:start], alias...)
		} else if expand && word[0] >= utf8.RuneSelf {
			out = append(out[:start], q.compound(string(word))...)
		}
		out = append(out, ' ')
	}
	q.buffer = out
	return out
}
