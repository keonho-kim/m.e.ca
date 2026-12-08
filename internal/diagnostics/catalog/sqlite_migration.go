// Purpose: Describe safe session migration failures without exposing stored content.
// Pattern: Declarative diagnostic catalog.
// Usage: SQLite migration scanning and application return classified errors.
// Related: internal/storage/sqlite/migration_scan.go, internal/storage/sqlite/migration_runner.go.
package catalog

const (
	SqliteMigrationPathMissing        Message = "no session migration from schema %d to %d"
	SqliteMigrationTargetInvalid      Message = "invalid session migration target: %s"
	SqliteMigrationVersionUnsupported Message = "session schema %d cannot migrate to %d; original preserved"
	SqliteMigrationIntegrityFailed    Message = "session integrity check failed before migration"
	SqliteMigrationFileFailed         Message = "session migration failed for %s: %w"
	SqliteMigrationRevisionInvalid    Message = "unknown or changed session schema revision: %s"
	SqliteMigrationRevisionRequired   Message = "session schema 29 needs meca upgrade before opening"
)
