// Purpose: Freeze recursive directory targets and their existing identities before execution.
// Pattern: Filesystem preparation adapter.
// Usage: Prepare and parallel scheduling share directoryTargets.
// Related: internal/tools/local/directory_execution.go, internal/tools/local/paths.go.
package local

import (
	"errors"

	"os"
	"path/filepath"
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
func (e *Executor) directoryTargets(scope policy.Scope, paths []string) ([]directoryTarget, error) {
	dirs, _, err := e.planDirectories(scope, paths)
	return dirs, err
}

func (e *Executor) planDirectories(scope policy.Scope, paths []string) (dirs []directoryTarget, requested []target, err error) {
	if err := e.boundary.Check(); err != nil {
		return nil, nil, err
	}
	defer func() { err = errors.Join(err, e.boundary.Check()) }()
	return e.collectDirectories(scope, paths)
}

// The planning owner checks the project at both ends. Each individual path is
// still canonicalized so aliases and private paths never use a cached decision.
func (e *Executor) collectDirectories(scope policy.Scope, paths []string) ([]directoryTarget, []target, error) {
	var dirs []directoryTarget
	var requested []target
	seen := map[string]bool{}
	var visit func(target) error
	visit = func(t target) error {
		if seen[t.absolute] {
			return nil
		}
		info, err := t.root.Stat(t.relative)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		if err == nil && !info.IsDir() {
			return faults.Errorf(diagcatalog.LocalDirectoryPathIsAFile, t.absolute)
		}
		if info == nil {
			parent, err := e.resolveTarget(scope, filepath.Dir(t.absolute))
			if err != nil {
				return err
			}
			if err := visit(parent); err != nil {
				return err
			}
		}
		if len(dirs) >= 64 {
			return faults.Errorf(diagcatalog.LocalDirectoryOperationExceedsTargetsIncludingParents)
		}
		seen[t.absolute] = true
		dirs = append(dirs, directoryTarget{t, info})
		return nil
	}
	for _, path := range paths {
		if strings.TrimSpace(path) == "" || strings.ContainsAny(path, "\r\n") {
			return nil, nil, faults.Errorf(diagcatalog.LocalEachDirectoryPathMustBeOneNonempty)
		}
		t, err := e.resolveTarget(scope, path)
		if err != nil {
			return nil, nil, err
		}
		if err := visit(t); err != nil {
			return nil, nil, err
		}
		requested = append(requested, t)
	}
	return dirs, requested, nil
}

func (op *directoryOperation) prepareDirectories() error {
	dirs, requested, err := op.executor.planDirectories(op.scope, op.input.Paths)
	if err != nil {
		return err
	}
	op.directories = dirs
	for _, target := range requested {
		op.directoryPaths = append(op.directoryPaths, target.absolute)
	}
	var names []string
	for _, dir := range dirs {
		if dir.info != nil {
			continue
		}
		names = append(names, dir.target.absolute)
	}
	op.preparation.Target = strings.Join(op.input.Paths, ", ")
	op.preparation.Preview = "Create directories (including missing parents):\n" + strings.Join(names, "\n")
	if len(names) == 0 {
		op.preparation.Preview = "All requested directories already exist."
	}
	op.preparation.Paths = names
	return nil
}
