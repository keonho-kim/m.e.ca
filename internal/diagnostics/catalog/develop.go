// Purpose: Own argument and execution failures for development guide search.
// Pattern: Central diagnostic catalog.
// Usage: Startup parses meca develop [--skill NAME] and the command adapter reports local search failures.
// Related: internal/commands/startup/parse.go, internal/commands/develop/search.go.
package catalog

const (
	BootstrapInvalidSkillManifest Message = "invalid or unsupported skills-manifest.json; restore the recorded installation manifest before upgrading"
	DevelopUsage                  Message = "usage: meca develop [--skill NAME] \"keywords\""
	DevelopSearchUnavailable      Message = "development search is unavailable at %q; run meca install (%w)"
	DevelopSearchFailed           Message = "development search failed: %w"
)
