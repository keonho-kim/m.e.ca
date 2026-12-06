// Purpose: Verify shared HTTP encoding negotiation handles explicit exclusions and malformed qualities.
// Pattern: Table-driven wire contract tests.
// Usage: go test ./internal/httpencoding; API replies and assets share these decisions.
// Related: internal/httpencoding/accept.go, internal/serverapi/http_compression.go, internal/webui/assets.go.
package httpencoding

import "testing"

func TestAccept(t *testing.T) {
	for _, sample := range []struct {
		header         string
		gzip, identity bool
	}{
		{"", false, true},
		{"gzip", true, true},
		{"GZIP", true, true},
		{"br, gzip;q=0.5", true, true},
		{"gzip;Q=0", false, true},
		{"identity;Q=0, gzip", true, false},
		{"*;q=0", false, false},
		{"*;q=1", true, true},
		{"gzip;q=0, *;q=1", false, true},
		{"identity;q=1, *;q=0", false, true},
		{"gzip;q=invalid", false, true},
		{"gzip;q=-1", false, true},
		{"gzip;q=2", false, true},
		{"*;q=NaN", false, false},
		{"gzip;unknown=yes;q=0.25", true, true},
	} {
		t.Run(sample.header, func(t *testing.T) {
			gzip, identity := Accept(sample.header)
			if gzip != sample.gzip || identity != sample.identity {
				t.Fatalf("gzip=%t identity=%t, want %t %t", gzip, identity, sample.gzip, sample.identity)
			}
		})
	}
}

func BenchmarkAccept(b *testing.B) {
	for _, header := range []string{"gzip", "gzip, deflate, br", "br;q=1, gzip;q=0.8, identity;q=0.1"} {
		b.Run(header, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				gzip, _ := Accept(header)
				if !gzip {
					b.Fatal("gzip was unexpectedly excluded")
				}
			}
		})
	}
}
