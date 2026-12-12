// Purpose: Verify protected values are detected inside nested JSON strings.
// Pattern: Secret-boundary tests.
// Usage: go test ./internal/redaction.
// Related: internal/redaction/protected.go, internal/redaction/json.go.
package redaction

import (
	"testing"
)

func TestCheckProtectedNestedStrings(t *testing.T) {
	vault := &Registry{}
	vault.Remember("provider-secret")
	for _, raw := range []string{
		`{"\u0070rovider-secret":"safe"}`,
		`{"arguments":"{\"path\":\"\\u0070rovider-secret\"}"}`,
		`{"opaque":"safe\u001bunsafe"}`,
	} {
		if err := CheckProtected([]byte(raw), vault.Redact); err == nil {
			t.Fatalf("protected JSON accepted: %s", raw)
		}
	}
	for _, raw := range []string{`{"number":9007199254740993,"text":"safe 日本語"}`, "opaque bytes", ""} {
		if err := CheckProtected([]byte(raw), vault.Redact); err != nil {
			t.Fatal(err)
		}
	}
}
