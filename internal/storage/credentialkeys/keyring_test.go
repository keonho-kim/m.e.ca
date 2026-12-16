// Purpose: Verify wrapped keys survive reopen and missing keyring material is never recreated.
// Pattern: Isolated credential adapter integration.
// Usage: go test ./internal/storage/credentialkeys.
// Related: internal/storage/credentialkeys/keyring.go.
package credentialkeys

import (
	"crypto/rand"
	"encoding/base64"
	"testing"

	"github.com/zalando/go-keyring"
)

func TestKeyringReopen(t *testing.T) {
	keyring.MockInit()
	defer keyring.MockRestore()
	s := Store{Directory: t.TempDir(), Keyring: true}
	ref, value := "encryption_"+rand.Text(), base64.StdEncoding.EncodeToString(make([]byte, 32))
	if err := s.Set(t.Context(), ref, value); err != nil {
		t.Fatal(err)
	}
	s.Keyring = false
	if got, err := s.Get(t.Context(), ref); err != nil || got != value {
		t.Fatal(err)
	}
	keyring.MockInit()
	if _, err := s.Get(t.Context(), ref); err == nil {
		t.Fatal("opened without private key")
	}
	if err := s.Set(t.Context(), "encryption_"+rand.Text(), value); err == nil {
		t.Fatal("fell back to local storage")
	}
}
