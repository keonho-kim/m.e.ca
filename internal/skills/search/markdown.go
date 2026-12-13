// Purpose: Extract a ranked heading and a UTF-8-safe excerpt from a Markdown stream.
// Pattern: Single-pass section accumulator.
// Usage: Find scans each file with the same query and reuses the line buffer.
// Related: internal/skills/search/query.go, internal/skills/search/ranking.go.
package search

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"strings"
	"unicode"
	"unicode/utf8"
)

type section struct {
	heading, label, excerpt      string
	line, proximity, phraseBonus int
}
type document struct {
	*query
	best                    Match
	path, title, tags, uses string
	section
	seen []bool
}

func (d *document) finish() {
	if d.line == 0 {
		return
	}
	score := d.proximity + d.phraseBonus
	if strings.Contains(d.heading, d.query.phrase) {
		score += 12
	}
	if strings.Contains(d.title, d.query.phrase) {
		score += 6
	}
	if strings.Contains(d.uses, d.query.phrase) {
		score += 4
	}
	hits, primary := 0, 0
	for i, term := range d.terms {
		found := d.seen[i]
		core := false
		if strings.Contains(d.heading, term) {
			core = true
			score += 5
		}
		if strings.Contains(d.title, term) {
			core = true
			score += 3
		}
		if strings.Contains(d.tags, term) {
			core = true
			score += 6
		}
		if strings.Contains(d.uses, term) {
			found = true
			score += 3
		}
		if strings.Contains(d.path, term) {
			found = true
			score++
		}
		if core {
			primary++
		}
		if core || found {
			hits++
		}
	}
	if hits < d.minimum || hits < d.best.Terms || hits == d.best.Terms && score <= d.best.score {
		return
	}
	d.best.Line, d.best.Heading, d.best.Excerpt = d.line, d.label, d.excerpt
	d.best.Terms, d.best.score, d.best.technical = hits, score, primary == len(d.terms)
}

func (d *document) body(line []byte) {
	// Discard Markdown destinations without losing the link label.
	for pos := 0; pos < len(line); {
		at := bytes.Index(line[pos:], []byte("]("))
		if at < 0 {
			break
		}
		pos += at + 1
		end := bytes.IndexByte(line[pos:], ')')
		if end < 0 {
			break
		}
		line = append(line[:pos], line[pos+end+1:]...)
	}
	text := d.normalize(line, false)
	hits := 0
	for i, term := range d.terms {
		if bytes.Contains(text, []byte(term)) {
			d.seen[i] = true
			hits++
		}
	}
	if hits == 0 {
		return
	}
	if bytes.Contains(text, []byte(d.query.phrase)) {
		d.phraseBonus = 4
	}
	if hits > d.proximity {
		d.proximity = hits
		d.excerpt = excerpt(line)
	}
}

func (q *query) scan(ctx context.Context, f io.Reader, skill, path string, buf []byte) (Match, error) {
	d := document{query: q, seen: make([]bool, len(q.terms)), path: string(q.normalize([]byte(skill+"/"+path), false)),
		best: Match{Skill: skill, Path: path, Total: len(q.terms), example: strings.HasPrefix(path, "references/applications/")}}
	s := bufio.NewScanner(f)
	s.Buffer(buf, 1<<20)
	var fence byte
	var width int
	for n := 1; s.Scan(); n++ {
		if err := ctx.Err(); err != nil {
			return Match{}, err
		}
		line := s.Bytes()
		trim := bytes.TrimSpace(line)
		if len(trim) == 0 {
			continue
		}
		if trim[0] == '`' || trim[0] == '~' {
			k := 1
			for k < len(trim) && trim[k] == trim[0] {
				k++
			}
			if k >= 3 {
				if fence == 0 {
					fence, width = trim[0], k
				} else if trim[0] == fence && k >= width && k == len(trim) {
					fence = 0
				}
				continue
			}
		}
		if fence == 0 && line[0] == '#' {
			rest := bytes.TrimLeft(line, "#")
			if len(rest) > 0 && (rest[0] == ' ' || rest[0] == '\t') {
				d.finish()
				label := strings.Join(strings.Fields(strings.TrimRight(string(rest), "# \t")), " ")
				d.section = section{label: label, line: n, heading: string(q.normalize([]byte(label), false))}
				if len(line)-len(rest) == 1 {
					d.title = d.heading
				}
				clear(d.seen)
				continue
			}
		}
		if fence == 0 && bytes.HasSuffix(line, []byte(" -->")) {
			if value, ok := bytes.CutPrefix(line, []byte("<!-- keywords: ")); ok {
				d.tags = string(q.normalize(value, false))
				continue
			}
			if value, ok := bytes.CutPrefix(line, []byte("<!-- uses: ")); ok {
				d.uses = string(q.normalize(value, false))
				continue
			}
		}
		if d.line == 0 {
			d.section = section{label: path, line: 1, heading: d.path}
		}
		d.body(line)
	}
	d.finish()
	return d.best, s.Err()
}

// Bound the copy by displayed code points, even if a single line is large.
func excerpt(line []byte) string {
	var out strings.Builder
	left := 140
	space := false
	for len(line) > 0 && left > 0 {
		r, size := utf8.DecodeRune(line)
		line = line[size:]
		if unicode.IsSpace(r) {
			space = out.Len() > 0
			continue
		}
		if space {
			if left == 1 {
				break
			}
			out.WriteByte(' ')
			left--
			space = false
		}
		out.WriteRune(r)
		left--
	}
	return out.String()
}
