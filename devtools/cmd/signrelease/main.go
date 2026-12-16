// Purpose: Sign verified distribution checksums without writing private key material to disk.
// Pattern: Release-only composition root.
// Usage: scripts/release/publish.sh invokes go -C devtools run ./cmd/signrelease.
// Related: .github/workflows/release.yml, internal/commands/upgrade/release.go.
package main

import (
	"log"
	"os"

	"aead.dev/minisign"
)

func main() {
	var public minisign.PublicKey
	if public.UnmarshalText([]byte(os.Getenv("MECA_RELEASE_PUBLIC_KEY"))) != nil {
		log.Fatal("invalid Minisign public key")
	}
	private, err := minisign.DecryptKey(os.Getenv("MECA_RELEASE_PASSWORD"), []byte(os.Getenv("MECA_RELEASE_PRIVATE_KEY")))
	if err != nil {
		log.Fatal("could not decrypt the release signing key")
	}
	data, err := os.ReadFile("../dist/checksums.txt")
	if err != nil {
		log.Fatal(err)
	}
	signature := minisign.Sign(private, data)
	if !minisign.Verify(public, data, signature) {
		log.Fatal("release signing key mismatch")
	}
	if err := os.WriteFile("../dist/checksums.txt.minisig", signature, 0600); err != nil {
		log.Fatal(err)
	}
}
