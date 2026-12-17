// Purpose: Expose immutable tool functions while keeping host bindings private.
// Pattern: JavaScript-to-JSON capability bridge.
// Usage: The serial driver drains pending promises outside JavaScript evaluation.
// Related: internal/tools/codemode/engine.go, internal/tools/codemode/contract.go.
package codemode

import (
	"context"
	"encoding/json"
	"time"

	toolapi "github.com/keonho-kim/meca/internal/agent/tool"
	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	faults "github.com/keonho-kim/meca/internal/diagnostics/fault"
	"modernc.org/quickjs"
)

type runtime struct {
	ctx         context.Context
	vm          *quickjs.VM
	tools       *quickjs.Value
	deliver     *quickjs.Value
	isToolError *quickjs.Value
	serialize   *quickjs.Value
	pending     []Call
	active      map[int]bool
	calls       int
	names       map[string]bool
	defs        []toolapi.Definition
	remaining   time.Duration
}

func (r *runtime) close() {
	for _, value := range []*quickjs.Value{r.serialize, r.deliver, r.isToolError, r.tools} {
		if value != nil {
			value.Free()
		}
	}
}

func (r *runtime) install(definitions []toolapi.Definition) error {
	type entry struct {
		Host, Name, Path string
		Options          bool     `json:",omitempty"`
		Keys             []string `json:",omitempty"`
	}
	exposed := make([]entry, 0, len(definitions))
	var skills, mcp bool
	r.names = make(map[string]bool, len(definitions))
	r.defs = definitions
	r.active = make(map[int]bool)
	for i := range definitions {
		f := primary(&definitions[i])
		d := &definitions[i]
		exposed = append(exposed, entry{d.Name, f.name, Reference(f.name), f.allowsOptions(), f.keys})
		if d.Native {
			skills = skills || d.Name == "list_skills"
			mcp = mcp || d.Name == "mcp"
		}
		r.names[d.Name] = true
	}
	if err := r.vm.RegisterHostFunc("__mecaLookup", lookup(definitions)); err != nil {
		return runtimeError(err)
	}
	if err := r.vm.RegisterHostFunc("__mecaCall", r.enqueue); err != nil {
		return runtimeError(err)
	}
	encoded, err := json.Marshal(exposed)
	if err != nil {
		return runtimeError(err)
	}
	return r.step(func() error {
		factory, err := bridgeFactory(r.vm)
		if err != nil {
			return err
		}
		defer factory.Free()
		controller, err := factory.CallValue(quickjs.UndefinedValue, string(encoded), skills, mcp, MaxResultBytes)
		if err != nil {
			return err
		}
		defer controller.Free()
		for _, binding := range []struct {
			name   string
			target **quickjs.Value
		}{{"tools", &r.tools}, {"deliver", &r.deliver}, {"isToolError", &r.isToolError}, {"serialize", &r.serialize}} {
			atom, err := r.vm.NewAtom(binding.name)
			if err != nil {
				return err
			}
			value, err := controller.GetPropertyValue(atom)
			if err != nil {
				return err
			}
			*binding.target = &value
		}
		return nil
	})
}

func (r *runtime) enqueue(args []any) (any, error) {
	if err := r.ctx.Err(); err != nil {
		return nil, err
	}
	if len(args) != 2 {
		return nil, faults.New(diag.InvalidArgument, diag.CodeInvalidBridge)
	}
	name, nameOK := args[0].(string)
	body, bodyOK := args[1].(string)
	if !nameOK || !bodyOK || len(body) == 0 || body[0] != '{' || len(body) > MaxArgumentBytes || !json.Valid([]byte(body)) {
		return nil, faults.New(diag.InvalidArgument, diag.CodeInvalidBridge)
	}
	if !r.names[name] {
		return nil, faults.New(diag.InvalidArgument, diag.CodeUnknownTool, name)
	}
	if r.calls >= MaxCalls || len(r.active) >= MaxPending {
		return nil, faults.New(diag.ResourceExhausted, diag.CodeResourceLimit, "tool calls")
	}
	r.calls++
	r.active[r.calls] = true
	r.pending = append(r.pending, Call{ID: r.calls, Name: name, Arguments: json.RawMessage(body)})
	return r.calls, nil
}
