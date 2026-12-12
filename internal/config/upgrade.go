// Purpose: Remove the retired execution setting during explicit installation or upgrade.
// Pattern: Validated atomic configuration migration.
// Usage: Install calls Upgrade while holding the exclusive application-state lease.
// Related: internal/config/config.go, internal/commands/install/install.go.
package config

import (
	"bytes"
	"errors"
	"io"
	"os"

	"github.com/keonho-kim/meca/internal/config/statefs"
	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	"github.com/keonho-kim/meca/internal/diagnostics/fault"
	"github.com/pelletier/go-toml/v2"
)

func Upgrade(root *os.Root) (err error) {
	info, err := root.Lstat(Filename)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fault.New(diag.InvalidArgument, diag.BootstrapConfigurationMustBeARegularFile)
	}
	file, err := root.Open(Filename)
	if err != nil {
		return err
	}
	body, readErr := io.ReadAll(io.LimitReader(file, maxConfigBytes+1))
	if err := errors.Join(readErr, file.Close()); err != nil {
		return err
	}
	if len(body) > maxConfigBytes {
		return fault.Errorf(diag.ConfigConfigurationExceedsMiB)
	}
	var fields map[string]any
	if err := toml.Unmarshal(body, &fields); err != nil {
		return fault.Errorf(diag.ConfigParseConfiguration, err)
	}
	if _, present := fields["permission"]; !present {
		return nil
	}
	delete(fields, "permission")
	candidate, err := toml.Marshal(fields)
	if err != nil {
		return err
	}
	configuration := Defaults()
	if err := toml.NewDecoder(bytes.NewReader(candidate)).DisallowUnknownFields().Decode(&configuration); err != nil {
		return fault.Errorf(diag.ConfigParseConfiguration, err)
	}
	if err := check(configuration); err != nil {
		return err
	}
	return statefs.Write(root.Name(), Filename, candidate)
}
