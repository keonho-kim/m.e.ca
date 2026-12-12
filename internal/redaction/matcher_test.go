// Purpose: Preserve longest-match and Unicode masking while measuring many shared key prefixes.
// Pattern: Secret boundary regression tests.
// Usage: go test ./internal/redaction.
// Related: internal/redaction/matcher.go, internal/redaction/stream.go.
package redaction

import (
	"testing"
)

func TestIndexedStreamSharedPrefixes(t *testing.T) {
	v := &Registry{}
	for _, key := range []string{"sk-common", "sk-common-123", "sk-common-456", "éclair", "élève", "한글키", "한글키-value"} {
		if err := v.Remember(key); err != nil {
			t.Fatal(err)
		}
	}
	for _, text := range []string{"sk-common-123!", "s\x00k-common-456!", "écl\x1bair!", "élève!", "한\x00글키-value!", "prefix 한글키!", "ordinary text"} {
		for step := 1; step <= len(text); step++ {
			mask := v.NewStreamMask()
			for at := 1; at <= len(text); at += step {
				mask(text[:at], false)
			}
			if got, want := mask(text, true), v.Redact(text); got != want {
				t.Fatalf("step=%d got=%q want=%q", step, got, want)
			}
		}
	}
}
