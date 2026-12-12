// Purpose: Verify large streamed fields preserve values and masking without falling back to full restoration.
// Pattern: View contract tests over fragmented verified original streams.
// Usage: go test ./internal/serverapi/detail -run TestOriginalField.
// Related: internal/serverapi/detail/original_view.go, internal/serverapi/detail/field_scan.go.
package detail

import (
	"context"
	"strings"
	"testing"

	"github.com/keonho-kim/meca/internal/commands/server"
	"github.com/keonho-kim/meca/internal/config/credentials"
	"github.com/keonho-kim/meca/internal/storage/history"
)

func TestOriginalFieldStreamsNamesValuesAndMasking(t *testing.T) {
	vault := &credentials.Vault{}
	if err := vault.Remember("field-secret"); err != nil {
		t.Fatal(err)
	}
	raw := []byte(`{"stdout":"` + strings.Repeat("x", 8<<10-2) + `\ud83d\ude00 field-secret ` + strings.Repeat("y", 100000) + `","meta":{"value":[1,true,null]},"number":9007199254740993123456789,"empty":""}`)
	for _, size := range []int{1, 7, 8192, 32768} {
		for _, test := range []struct {
			field string
			list  bool
			want  string
		}{
			{"", true, `["empty","meta","number","stdout"]`},
			{"meta", false, `{"value":[1,true,null]}`},
			{"number", false, `9007199254740993123456789`},
			{"empty", false, ``},
			{"stdout", false, strings.Repeat("x", 8<<10-2) + "😀 [redacted] " + strings.Repeat("y", 100000)},
		} {
			var out strings.Builder
			original := history.Original{JSON: true, Stream: func(ctx context.Context, emit func([]byte) error) error {
				for at := 0; at < len(raw); at += size {
					if err := emit(raw[at:min(len(raw), at+size)]); err != nil {
						return err
					}
				}
				return nil
			}}
			request := Request{Source: server.DetailSource{Field: test.field, ListFields: test.list}, NewMask: vault.NewChunkMask}
			if err := writeOriginalView(t.Context(), &out, original, request); err != nil || out.String() != test.want {
				t.Fatalf("chunk=%d field=%q list=%v bytes=%d: %v", size, test.field, test.list, out.Len(), err)
			}
		}
	}
}

func TestOriginalFieldRejectsDuplicateSelectionAndBoundsLists(t *testing.T) {
	vault := &credentials.Vault{}
	for _, test := range []struct {
		raw, field, want string
		list, fail       bool
	}{
		{`{"a":1,"a":2}`, "a", "", false, true},
		{`{"a":1,"a":2}`, "", `[]`, true, false},
		{`{"a":1}`, "missing", "", false, true},
		{`[]`, "", `[]`, true, false},
		{`{"` + strings.Repeat("k", 2049) + `":1}`, "", `[]`, true, false},
	} {
		var out strings.Builder
		original := history.Original{JSON: true, Stream: func(ctx context.Context, emit func([]byte) error) error { return emit([]byte(test.raw)) }}
		err := writeOriginalView(t.Context(), &out, original, Request{Source: server.DetailSource{Field: test.field, ListFields: test.list}, NewMask: vault.NewChunkMask})
		if (err != nil) != test.fail || !test.fail && out.String() != test.want {
			t.Fatalf("raw=%s list=%v: %v", test.raw[:min(40, len(test.raw))], test.list, err)
		}
	}
}
