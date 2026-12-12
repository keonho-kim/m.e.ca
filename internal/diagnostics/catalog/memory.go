// Purpose: Own transient process-memory admission diagnostics.
// Pattern: Declarative diagnostic catalog.
// Usage: Reply memory admission reports one stable resource failure.
// Related: internal/processmemory/transient.go.
package catalog

const ReplyMemoryLimit Message = "aggregate in-flight model replies exceed their process byte budget"

const PayloadMemoryLimit Message = "selected originals exceed the available process payload budget"

const ProcessMemoryLimit Message = "process memory reservations exceed the configured budget; release inactive work or increase MECA_MEMORY_BUDGET_MIB"
const ProcessMemoryBudgetInvalid Message = "MECA_MEMORY_BUDGET_MIB must be an integer from 128 through 1048576"
