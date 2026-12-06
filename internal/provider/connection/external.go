// Purpose: Identify secret-free external model selections independently of live connections.
// Pattern: Immutable model-selection value.
// Usage: Server selection, host registration and SQLite share stable external references.
// Related: internal/provider/selection/validate.go, internal/config/model.go.
package connection

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	"github.com/keonho-kim/meca/internal/diagnostics/fault"
)

type ExternalRef struct {
	App     string `json:"app" toml:"app"`
	Ref     string `json:"ref" toml:"ref"`
	Version string `json:"version" toml:"version"`
}

func ValidExternalID(value string) bool {
	return value != "" && len(value) <= 512 && utf8.ValidString(value) && !strings.ContainsFunc(value, unicode.IsControl)
}

func (r ExternalRef) Check() error {
	if !ValidExternalID(r.App) || !ValidExternalID(r.Ref) || !ValidExternalID(r.Version) {
		return fault.New(diag.InvalidArgument, diag.HostInvalid, "model reference")
	}
	return nil
}

func (r ExternalRef) Connection() Connection {
	digest := sha256.Sum256([]byte(r.App + "\x00" + r.Ref + "\x00" + r.Version))
	return Connection{ID: fmt.Sprintf("external_%x", digest[:12])}
}
