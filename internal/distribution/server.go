//go:build server

// Purpose: Select the API-only executable at compilation.
// Pattern: Build constraint selection.
// Usage: Go includes this constant for the server release build.
// Related: internal/distribution/variants.go, .goreleaser.yaml.
package distribution

const Name = Server
