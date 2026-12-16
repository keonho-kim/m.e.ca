// Purpose: Keep commands writing the same literal shell redirection in separate waves.
// Pattern: Conservative scheduling hint over a bounded POSIX syntax tree.
// Usage: ParallelBatch uses these hints without narrowing unrestricted command leases.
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
		if err != nil || !strings.Contains(in.Command, ">") {
			return true
		}
		if len(in.Command) > 64<<10 {
			return false
		}
		tree, err := syntax.NewParser(syntax.Variant(syntax.LangPOSIX)).Parse(strings.NewReader(in.Command), "")
		if err != nil {
			return false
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
