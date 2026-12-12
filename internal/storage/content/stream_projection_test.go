// Purpose: Verify streamed masking preserves JSON values and handles escape, Unicode and secret boundaries.
// Pattern: Structured streaming behavior tests.
// Usage: go test ./internal/storage/content -run TestStreamMasked.
// Related: internal/storage/content/stream_projection.go, internal/redaction/chunks.go.
package content

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/keonho-kim/meca/internal/redaction"
)

func TestStreamMaskedPreservesJSONAcrossEveryInputBoundary(t *testing.T) {
	var registry redaction.Registry
	if err := registry.Remember("secret-canary"); err != nil {
		t.Fatal(err)
	}
	raw := []byte(`{"data":"` + strings.Repeat("x", 8<<10-4) + `\ud83d\ude00 \u0073ecret-canary ` + strings.Repeat("y", 20<<10) + `","number":9007199254740993123456789}`)
	for _, size := range []int{1, 7, 8192, 32768} {
		var out bytes.Buffer
		pump := func(ctx context.Context, emit func([]byte) error) error {
			for at := 0; at < len(raw); at += size {
				if err := emit(raw[at:min(at+size, len(raw))]); err != nil {
					return err
				}
			}
			return nil
		}
		if err := StreamMasked(t.Context(), &out, true, pump, registry.NewChunkMask); err != nil {
			t.Fatal(size, err)
		}
		if !json.Valid(out.Bytes()) || strings.Contains(out.String(), "secret-canary") || !strings.Contains(out.String(), "[redacted]") || !strings.Contains(out.String(), "😀") || !strings.Contains(out.String(), "9007199254740993123456789") {
			t.Fatal("stream changed values or exposed a secret", size)
		}
	}
}
