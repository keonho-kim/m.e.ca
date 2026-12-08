// Purpose: Compare incremental JSON grammar with the standard validator across chunks and nesting limits.
// Pattern: Differential contract tests and fuzzing.
// Usage: go test ./internal/storage/content -run TestRawJSONSyntax; use -fuzz FuzzRawJSONSyntax for exploration.
// Related: internal/storage/content/json_syntax.go, internal/storage/content/json_number.go.
package content

import (
	"encoding/json"
	"strings"
	"testing"
)

func streamedJSONValid(body []byte, chunk int) bool {
	var syntax rawJSONSyntax
	for len(body) > 0 {
		take := min(len(body), chunk)
		if !syntax.write(body[:take]) {
			return false
		}
		body = body[take:]
	}
	return syntax.complete()
}

func TestRawJSONSyntaxMatchesStandardGrammar(t *testing.T) {
	for _, body := range []string{
		``, ` `, `{}`, `[]`, `{"name":null,"items":[true,false,-2.5e+3]}`,
		`{"same":1,"same":2}`, `"\ud800\udc00\udfff"`, "\"invalid\xff byte\"",
		`"\b\f\n\r\t\/\\\""`, `{"a":1,}`, `[1,]`, `[{]`, `{"a" 1}`,
		`00`, `01`, `-01`, `.1`, `1.`, `1e`, `1e+`, `1e+2`, `0.01E-7`, `-0`, `-`,
		`truefalse`, `null false`, `{"escaped":"\q"}`, `"\u000g"`, `"\u00"`,
		"\"control\x01 byte\"", `{"a":tru}`, `[false null]`, `{"a":1 "b":2}`,
		`{"` + strings.Repeat("name", 20000) + `":"` + strings.Repeat("text", 20000) + `"}`,
		strings.Repeat("[", 10000) + "0" + strings.Repeat("]", 10000),
		strings.Repeat("[", 10001) + "0" + strings.Repeat("]", 10001),
		strings.Repeat("9", 100000),
	} {
		want := json.Valid([]byte(body))
		for _, chunk := range []int{1, 7, 32 << 10} {
			if got := streamedJSONValid([]byte(body), chunk); got != want {
				t.Fatalf("syntax mismatch: bytes=%d prefix=%q chunk=%d got=%t want=%t", len(body), body[:min(len(body), 60)], chunk, got, want)
			}
		}
	}
}

func FuzzRawJSONSyntax(f *testing.F) {
	for _, seed := range []string{
		`{"key":[true,false,null,-0.1e+2,"\ud83d\ude00"]}`, `{"a":1,"a":2}`,
		`[1,]`, `"\u00ff"`, `-01`, `{"a":{"b":[{}]}}`, "\"bad\xff UTF-8\"",
	} {
		f.Add([]byte(seed), uint8(7))
	}
	f.Fuzz(func(t *testing.T, body []byte, chunk uint8) {
		if got, want := streamedJSONValid(body, int(chunk)+1), json.Valid(body); got != want {
			t.Fatalf("incremental=%t standard=%t input=%q", got, want, body)
		}
	})
}
