// Purpose: Build deterministic code-mode model calls for cross-layer integration fixtures.
// Pattern: Test fixture builder, imported only by tests.
// Usage: Runtime, transport, terminal and team tests describe the host operations their scripted model requests.
// Related: internal/agent/tool/call.go, internal/agent/run/codemode_test.go.
package modeltest

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/keonho-kim/meca/internal/agent/tool"
)

func Calls(calls []tool.Call) []tool.Call {
	if len(calls) == 0 {
		return nil
	}
	parts := make([]string, len(calls))
	for i, call := range calls {
		parts[i] = expression(call)
	}
	code := "return await " + parts[0] + ";"
	if len(parts) > 1 {
		code = "return await Promise.all([" + strings.Join(parts, ",") + "]);"
	}
	body, _ := json.Marshal(map[string]string{"code": code})
	return []tool.Call{{ID: calls[0].ID, Name: "codemode", Arguments: body}}
}

// Fixtures describe the host operation; the simulated model uses its public signature.
func expression(call tool.Call) string {
	var name string
	var fields []string
	switch call.Name {
	case "write_file":
		name, fields = "write", []string{"path", "content"}
	case "read_file":
		name, fields = "read", []string{"path"}
	case "list_directory":
		name, fields = "list", []string{"path"}
	case "edit_file":
		name, fields = "edit", []string{"path", "old_text", "new_text"}
	case "execute_command":
		name, fields = "shell", []string{"command", "stdin"}
	case "load_skill":
		name, fields = call.Name, []string{"skill", "topic"}
	case "read_skill_file":
		name, fields = call.Name, []string{"id", "path"}
	case "create_directory":
		name, fields = "create_directory", []string{"path"}
	default:
		return fmt.Sprintf("tools[%q](%s)", call.Name, call.Arguments)
	}
	var args map[string]json.RawMessage
	if err := json.Unmarshal(call.Arguments, &args); err != nil {
		panic(err)
	}
	var values []string
	for _, key := range fields {
		v := string(args[key])
		if v == "" {
			v = "undefined"
		}
		values = append(values, v)
		delete(args, key)
	}
	if len(args) > 0 {
		options, _ := json.Marshal(args)
		values = append(values, string(options))
	}
	return "tools." + name + "(" + strings.Join(values, ",") + ")"
}
