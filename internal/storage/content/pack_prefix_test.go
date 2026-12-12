// Purpose: Preserve plain text and embedded JSON while avoiding unnecessary large string restoration.
// Pattern: Lossless record transformation contract tests.
// Usage: go test ./internal/storage/content -run TestPackStringPrefixes.
// Related: internal/storage/content/pack.go, internal/storage/content/restore.go.
package content

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestPackStringPrefixesPreserveOriginalValues(t *testing.T) {
	for _, text := range []string{
		strings.Repeat("ordinary source text\n", 5000),
		strings.Repeat("x", 100000),
		strings.Repeat(" ", 100000),
		`{"key":"` + strings.Repeat("value", 10000) + `"}`,
		`  true` + strings.Repeat(" ", 100000),
		`"` + strings.Repeat("encoded string", 10000) + `"`,
		"\n" + strings.Repeat("한글", 20000),
	} {
		raw, err := json.Marshal(map[string]string{"content": text})
		if err != nil {
			t.Fatal(err)
		}
		values := map[string]json.RawMessage{}
		packed, refs, err := Pack(raw, "", func(body []byte) (string, error) {
			id := ID(body)
			values[id] = append([]byte(nil), body...)
			return id, nil
		})
		if err != nil {
			t.Fatal(err)
		}
		encoded, err := json.Marshal(refs)
		if err != nil {
			t.Fatal(err)
		}
		restored, err := Restore(packed, encoded, nil, func(id string) (json.RawMessage, error) { return values[id], nil })
		if err != nil {
			t.Fatal(err)
		}
		var got map[string]string
		if err := json.Unmarshal(restored, &got); err != nil || got["content"] != text {
			t.Fatal("packing changed a text or JSON value", err)
		}
	}
}
