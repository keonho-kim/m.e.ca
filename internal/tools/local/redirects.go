// Purpose: Identify literal shell output paths for scheduling and Team ownership checks.
// Pattern: Conservative scheduling hint over a bounded POSIX syntax tree.
// Usage: ParallelBatch and prepared Team commands use these hints without narrowing workspace leases.
// Related: internal/tools/local/parallel.go, internal/tools/local/command_operation.go.
package local

import (
	"path/filepath"
	"strings"

	"mvdan.cc/sh/v3/syntax"

	"github.com/keonho-kim/meca/internal/agent/tool"
)

func (e *Executor) redirectWave(active, calls []tool.Call, maximum int) int {
	if len(active)+len(calls) < 2 {
		return maximum
	}
	var writes map[string]bool
	check := func(call tool.Call) bool {
		if call.Name != "execute_command" {
			return true
		}
		_, in, err := e.parsedCall(call)
		if err != nil {
			return true
		}
		paths, valid := e.literalOutputs(in.Command, false)
		if !valid {
			return false
		}
		for _, path := range paths {
			if writes[path] {
				return false
			}
		}
		if len(paths) > 0 && writes == nil {
			writes = map[string]bool{}
		}
		for _, path := range paths {
			writes[path] = true
		}
		return true
	}
	for _, call := range active {
		if !check(call) {
			return 0
		}
	}
	for i, call := range calls[:min(maximum, len(calls))] {
		if !check(call) {
			if len(active) == 0 && i == 0 {
				return 1
			}
			return i
		}
	}
	return maximum
}

// Compound scripts can change directories. Only use a single command for
// scope checks, while the scheduler can separate potentially conflicting waves.
func (e *Executor) literalOutputs(command string, simpleOnly bool) ([]string, bool) {
	if !strings.Contains(command, ">") {
		return nil, true
	}
	if len(command) > 64<<10 {
		return nil, false
	}
	tree, err := syntax.NewParser(syntax.Variant(syntax.LangPOSIX)).Parse(strings.NewReader(command), "")
	if err != nil {
		return nil, false
	}
	if simpleOnly {
		if len(tree.Stmts) != 1 {
			return nil, false
		}
		if _, simple := tree.Stmts[0].Cmd.(*syntax.CallExpr); !simple {
			return nil, false
		}
	}
	var paths []string
	valid := true
	syntax.Walk(tree, func(node syntax.Node) bool {
		if node == nil || !valid {
			return false
		}
		redirect, ok := node.(*syntax.Redirect)
		if !ok {
			return true
		}
		switch redirect.Op {
		case syntax.RdrOut, syntax.AppOut, syntax.RdrClob, syntax.RdrInOut:
			name := redirect.Word.Lit()
			if name == "" {
				valid = false
				return false
			}
			if name == "/dev/null" {
				return true
			}
			if !filepath.IsAbs(name) {
				name = filepath.Join(e.project, name)
			}
			paths = append(paths, filepath.Clean(name))
		}
		return true
	})
	return paths, valid
}
