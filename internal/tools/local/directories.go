// Purpose: Freeze recursive directory targets and their existing identities before execution.
// Pattern: Filesystem preparation adapter.
// Usage: Prepare and parallel scheduling share directoryTargets.
// Related: internal/tools/local/directory_execution.go, internal/tools/local/paths.go.
package local

import (
	"errors"

	"os"
	"path/filepath"
	"slices"
	"strings"

	diagcatalog "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	faults "github.com/keonho-kim/meca/internal/diagnostics/fault"
	"github.com/keonho-kim/meca/internal/policy"
)

type directoryTarget struct {
	target target
	info   os.FileInfo
}

// Include existing ancestors for identity checks; missing ancestors also define
// the write footprint, preventing parallel calls from racing to create a parent.
func (e *Executor) directoryTargets(scope policy.Scope, path string) (dirs []directoryTarget, err error) {
	if err := e.boundary.Check(); err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, e.boundary.Check()) }()
	return e.collectDirectories(scope, path)
}

func (e *Executor) collectDirectories(scope policy.Scope, path string) ([]directoryTarget, error) {
	if strings.TrimSpace(path) == "" || strings.ContainsAny(path, "\r\n") {
		return nil, faults.Errorf(diagcatalog.LocalEachDirectoryPathMustBeOneNonempty)
	}
	var dirs []directoryTarget
	for len(dirs) < 64 {
		t, err := e.resolveTarget(scope, path)
		if err != nil {
			return nil, err
		}
		info, err := t.root.Stat(t.relative)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
		dirs = append(dirs, directoryTarget{t, info})
		if info != nil {
			if !info.IsDir() {
				return nil, faults.Errorf(diagcatalog.LocalDirectoryPathIsAFile, t.absolute)
			}
			slices.Reverse(dirs)
			return dirs, nil
		}
		path = filepath.Dir(t.absolute)
	}
	return nil, faults.Errorf(diagcatalog.LocalDirectoryOperationExceedsTargetsIncludingParents)
}

func (op *directoryOperation) prepareDirectories() error {
	dirs, err := op.executor.directoryTargets(op.scope, op.input.Path)
	if err != nil {
		return err
	}
	op.directories = dirs
	op.preparation.Target = op.input.Path
	op.preparation.Preview = "Directory already exists."
	if len(dirs) > 1 {
		names := make([]string, 0, len(dirs)-1)
		for _, dir := range dirs[1:] {
			names = append(names, dir.target.absolute)
		}
		op.preparation.Paths = names
		op.preparation.Preview = "Create directory and missing parents:\n" + strings.Join(names, "\n")
	}
	return nil
}
