// Purpose: Verify composed JavaScript and TypeScript calls, isolation and bounded execution.
// Pattern: Functional tests with deterministic host tool callbacks.
// Usage: go test ./internal/tools/codemode.
// Related: internal/tools/codemode/engine.go, internal/tools/codemode/transform.go.
package codemode

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	toolapi "github.com/keonho-kim/meca/internal/agent/tool"
)

func TestTypeScriptComposesAndFiltersToolResults(t *testing.T) {
	var seen []string
	result, err := Run(t.Context(), `
		const items: number[] = await tools.list({});
		const selected: number[] = [];
		for (const id of items) {
			const item = await tools.read({id});
			if (item.active) selected.push(id);
		}
		return selected;
	`, []toolapi.Definition{{Name: "list"}, {Name: "read"}}, replyScript(func(_ context.Context, calls []Call) ([]Reply, error) {
		if len(calls) != 1 {
			t.Fatalf("dependent calls were batched: %+v", calls)
		}
		c := calls[0]
		seen = append(seen, c.Name)
		if c.Name == "list" {
			return []Reply{{Value: json.RawMessage(`[1,2,3]`)}}, nil
		}
		return []Reply{{Value: json.RawMessage(`{"active":` + map[bool]string{true: "true", false: "false"}[string(c.Arguments) == `{"id":2}`] + `}`)}}, nil
	}))
	if err != nil || string(result.Value) != `[2]` || strings.Join(seen, ",") != "list,read,read,read" {
		t.Fatalf("result=%s calls=%v err=%v", result.Value, seen, err)
	}
}

func TestPromisesBatchIndependentCallsAndFreezeArguments(t *testing.T) {
	result, err := Run(t.Context(), `
		const args = {id: 1};
		const a = tools.read(args); args.id = 9;
		const b = tools.read({id: 2});
		return await Promise.all([a, b]);
	`, []toolapi.Definition{{Name: "read"}}, replyScript(func(_ context.Context, calls []Call) ([]Reply, error) {
		if len(calls) != 2 || string(calls[0].Arguments) != `{"id":1}` || string(calls[1].Arguments) != `{"id":2}` {
			t.Fatalf("calls=%+v", calls)
		}
		return []Reply{{Value: json.RawMessage(`1`)}, {Value: json.RawMessage(`2`)}}, nil
	}))
	if err != nil || string(result.Value) != `[1,2]` {
		t.Fatalf("%s %v", result.Value, err)
	}
}

func TestReturnValueDistinguishesUndefinedFromJSONValues(t *testing.T) {
	for _, test := range []struct {
		code, value string
		defined     bool
	}{
		{`const value = 5;`, "null", false},
		{`return undefined;`, "null", false},
		{`return ({value: 5}).missing;`, "null", false},
		{`return null;`, "null", true},
		{`return false;`, "false", true},
		{`return {};`, "{}", true},
	} {
		t.Run(test.code, func(t *testing.T) {
			result, err := Run(t.Context(), test.code, nil, nil)
			if err != nil || result.Defined != test.defined || string(result.Value) != test.value {
				t.Fatalf("result=%+v err=%v", result, err)
			}
		})
	}
}

func TestToolFailureCanBeHandledButHostTerminationCannot(t *testing.T) {
	result, err := Run(t.Context(), `try { await tools.read({}); } catch (e) { return e.output; }`, []toolapi.Definition{{Name: "read"}}, replyScript(func(context.Context, []Call) ([]Reply, error) {
		return []Reply{{Value: json.RawMessage(`{"partial":true}`), Error: "read failed"}}, nil
	}))
	if err != nil || string(result.Value) != `{"partial":true}` {
		t.Fatalf("%s %v", result.Value, err)
	}
	stopped := errors.New("host execution stopped")
	calls := 0
	_, err = Run(t.Context(), `try { await tools.read({}); } catch {} await tools.read({}); return true;`, []toolapi.Definition{{Name: "read"}}, replyScript(func(context.Context, []Call) ([]Reply, error) {
		calls++
		return nil, stopped
	}))
	if !errors.Is(err, stopped) || calls != 1 {
		t.Fatalf("calls=%d err=%v", calls, err)
	}
}

func TestInvalidOrUnawaitedProgramsDoNotExecuteTools(t *testing.T) {
	for _, code := range []string{
		`const = ; await tools.read({});`,
		`await tools.read({}); const = ;`,
		`tools.read({}); return 1;`,
		`await new Promise(() => {});`,
		`await tools.read({value: 1n});`,
	} {
		t.Run(code, func(t *testing.T) {
			_, err := Run(t.Context(), code, []toolapi.Definition{{Name: "read"}}, replyScript(func(context.Context, []Call) ([]Reply, error) { t.Fatal("unexpected effect"); return nil, nil }))
			if err == nil {
				t.Fatal("invalid program succeeded")
			}
		})
	}
}

func TestRuntimeFailureRetainsOneCompletedHostCall(t *testing.T) {
	committed := 0
	result, err := Run(t.Context(), `await tools.write({value:1}); throw new Error("after write");`, []toolapi.Definition{{Name: "write"}}, replyScript(func(context.Context, []Call) ([]Reply, error) {
		committed++
		return []Reply{{Value: json.RawMessage(`{"changed":true}`)}}, nil
	}))
	if err == nil || !strings.Contains(err.Error(), "after write") || committed != 1 || result.Calls != 1 {
		t.Fatalf("committed=%d calls=%d error=%v", committed, result.Calls, err)
	}
}

func TestUnboundToolFeedbackRespectsAvailableCapabilities(t *testing.T) {
	defs := []toolapi.Definition{{Name: "load_skill"}}
	for _, tc := range []struct{ code, hint string }{
		{`return await load_skill({id:"meca:backend"})`, "tools.load_skill("},
		{`return describe("load_skill")`, "catalog.describe"},
		{`return await write_file({})`, ""},
	} {
		result, err := Run(t.Context(), tc.code, defs, nil)
		if err == nil || result.Calls != 0 || !strings.Contains(err.Error(), "ReferenceError") ||
			!strings.Contains(err.Error(), tc.hint) || strings.Contains(err.Error(), "tools.write_file") {
			t.Fatalf("%s: calls=%d error=%v", tc.code, result.Calls, err)
		}
	}
}

func TestRuntimeHasNoAmbientHostCapabilities(t *testing.T) {
	result, err := Run(t.Context(), `return [typeof process, typeof require, typeof fetch, typeof std, typeof os, typeof console];`, nil, nil)
	if err != nil || string(result.Value) != `["undefined","undefined","undefined","undefined","undefined","undefined"]` {
		t.Fatalf("%s %v", result.Value, err)
	}
	if _, err := Run(t.Context(), `return await import("std");`, nil, nil); err == nil {
		t.Fatal("host module loader was exposed")
	}
}

func TestRuntimeCancellationAndResourceLimits(t *testing.T) {
	t.Run("cancellation", func(t *testing.T) {
		for _, code := range []string{`while (true) {}`, `while (true) { await Promise.resolve(); }`} {
			ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
			_, err := Run(ctx, code, nil, nil)
			cancel()
			if !errors.Is(err, context.DeadlineExceeded) {
				t.Fatalf("%v", err)
			}
		}
	})
	for name, code := range map[string]string{
		"memory": `const arrays = []; while(true) arrays.push(new Uint8Array(1024*1024));`,
		"stack":  `function f() { return f(); } return f();`,
		"output": `return "x".repeat(2*1024*1024);`,
	} {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			if _, err := Run(ctx, code, nil, nil); err == nil || errors.Is(err, context.DeadlineExceeded) {
				t.Fatal("resource limit was not enforced")
			}
		})
	}
}

func TestThrownMessagesAreBounded(t *testing.T) {
	_, err := Run(t.Context(), `throw new Error("detail".repeat(200000));`, nil, nil)
	if err == nil {
		t.Fatal("throw did not fail execution")
	}
	if len(err.Error()) > 20<<10 {
		t.Fatalf("unbounded thrown message: %d bytes", len(err.Error()))
	}
}
