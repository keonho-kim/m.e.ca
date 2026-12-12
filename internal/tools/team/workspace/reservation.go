// Purpose: Reject a prepared file operation if path aliases changed after workspace admission.
// Pattern: Execution-boundary Lease validation.
// Usage: The cooperative adapter checks the frozen candidate before retaining it for execution.
// Related: internal/tools/team/workspace/workspace.go, internal/tools/team/executor.go.
package workspace

import (
	faults "github.com/keonho-kim/meca/internal/diagnostics/fault"

	"os"

	diagcatalog "github.com/keonho-kim/meca/internal/diagnostics/catalog"
)

func (l *Lease) Check(paths []string, directories bool) error {
	if l == nil {
		return nil
	}
	w := l.workspace
	w.mu.Lock()
	held := w.writes[l]
	w.mu.Unlock()
	for _, key := range held {
		current := canonical(key.path)
		if current.path != key.path || key.info != nil && current.info != nil && !os.SameFile(key.info, current.info) {
			return changedReservation()
		}
	}
	for _, path := range paths {
		actual := canonical(path)
		covered := false
		for _, key := range held {
			if actual.path == key.path || directories && overlap(actual, key) {
				covered = true
				break
			}
		}
		if !covered {
			return changedReservation()
		}
	}
	return nil
}
func changedReservation() error {
	return &faults.Failure{Code: diagcatalog.StaleTarget, Detail: diagcatalog.Text(diagcatalog.WorkspaceTheFileTargetChangedWhileSharedAccess), Next: diagcatalog.Text(diagcatalog.WorkspaceInspectTheCurrentTargetAndResubmitThe)}
}
