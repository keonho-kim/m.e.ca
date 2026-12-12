// Purpose: Count the complete generated catalog before allocating its model-facing description.
// Pattern: Counting sink over the same pure catalog encoder.
// Usage: Execution reserves context capacity before Definition builds a string.
// Related: internal/tools/codemode/catalog.go, internal/agent/run/context_catalog.go.
package codemode

import toolapi "github.com/keonho-kim/meca/internal/agent/tool"

type catalogWriter interface {
	Write([]byte) (int, error)
	WriteString(string) (int, error)
	WriteByte(byte) error
}
type catalogCount int64

func (c *catalogCount) Write(body []byte) (int, error) {
	*c += catalogCount(len(body))
	return len(body), nil
}
func (c *catalogCount) WriteString(text string) (int, error) {
	*c += catalogCount(len(text))
	return len(text), nil
}
func (c *catalogCount) WriteByte(byte) error { *c += 1; return nil }

func DefinitionBytes(tools []toolapi.Definition) int64 {
	var count catalogCount
	writeDefinition(&count, tools)
	return int64(count)
}
