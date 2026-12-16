// Purpose: Expose bounded delegation to the parent model only.
// Pattern: Request-scoped tool adapter.
// Usage: TUI, server and one-shot entry points choose Swarm for an enabled session.
// Related: internal/commands/teamrequest/assignments.go, cmd/meca/team.go.
package teamrequest

import (
	"context"
	"encoding/json"
	"strings"
	"sync/atomic"

	"github.com/keonho-kim/meca/internal/agent/prompt"
	"github.com/keonho-kim/meca/internal/agent/run"
	session "github.com/keonho-kim/meca/internal/agent/session"
	"github.com/keonho-kim/meca/internal/agent/tool"
	"github.com/keonho-kim/meca/internal/commands/agentrequest"
	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	"github.com/keonho-kim/meca/internal/diagnostics/fault"
	"github.com/keonho-kim/meca/internal/policy"
	"github.com/keonho-kim/meca/internal/tools/workspacegate"
)

type coordinator struct {
	service *Service
	base    agentrequest.Options
	gate    workspacegate.Gate
}

func (s *Service) Swarm(o agentrequest.Options) session.Request {
	maxCalls := o.Config.Loop.MaxModelCalls
	if maxCalls == 0 {
		maxCalls = run.DefaultLimits().MaxModelCalls
	}
	var calls atomic.Int64
	o.AdmitModel = func(ctx context.Context) (bool, error) { return calls.Add(1) <= int64(maxCalls), ctx.Err() }
	req := agentrequest.New(o)
	s.mu.Lock()
	s.assignments = nil
	s.mu.Unlock()
	req.Runner.Tools = &coordinator{service: s, base: o}
	req.LoadPrompts = func() (prompt.Templates, error) {
		p, err := o.LoadPrompts()
		p.System += "\nSwarm mode. Coordinate the user’s work with tools.delegate. Use single for focused work and team for complex, divisible work. Group independent jobs. Pass explicit requirements and file ownership. Wait for reports before dependent work. Inspect failures and partial changes before any retry. Summarize results for the user. Answer conversational questions directly."
		return p, err
	}
	return req
}

func delegateDefinition() tool.Definition {
	return tool.Definition{Name: "delegate", Native: true, Effect: policy.Command,
		Description: "Run 1-8 private sessions and return ordered reports. after is an optional one-based earlier task number. Provide session to continue a previous child in its original mode. Return await tools.delegate({tasks:[{mode:'single',objective:'Inspect tests'}]}).",
		ResultType:  "{session:string, mode:string, status:string, report:string}[]",
		Parameters: []tool.Parameter{{Name: "tasks", Kind: tool.ObjectList, Required: true, Max: 8, Fields: []tool.Parameter{
			{Name: "mode", Kind: tool.Text, Values: []string{"single", "team"}, MaxBytes: 6, Required: true},
			{Name: "objective", Kind: tool.Text, Required: true, MaxBytes: 8192},
			{Name: "session", Kind: tool.SingleLineText, Max: 34},
			{Name: "after", Kind: tool.Integer, Max: 7},
		}}}}
}

func (c *coordinator) Definitions() []tool.Definition {
	defs := []tool.Definition{delegateDefinition()}
	for _, d := range c.base.Tools.Definitions() {
		if parentSkill(d.Name) && d.Native {
			defs = append(defs, d)
		}
	}
	return defs
}

func parentSkill(name string) bool {
	return name == "list_skills" || name == "load_skill" || name == "read_skill_file"
}

type assignment struct {
	Mode, Objective, Session string
	After                    int
}

type batch struct {
	owner *coordinator
	Tasks []assignment
}

func (c *coordinator) Prepare(ctx context.Context, scope policy.Scope, call tool.Call) (tool.Execution, error) {
	if parentSkill(call.Name) {
		return c.base.Tools.Prepare(ctx, scope, call)
	}
	if call.Name != "delegate" || c.service.Spawn == nil {
		return nil, fault.Errorf(diag.SwarmUnavailable)
	}
	if _, err := tool.ValidateArguments(delegateDefinition(), call.Arguments); err != nil {
		return nil, err
	}
	op := &batch{owner: c}
	var input struct{ Tasks []assignment }
	if err := json.Unmarshal(call.Arguments, &input); err != nil {
		return nil, err
	}
	op.Tasks = input.Tasks
	seen := map[string]bool{}
	for i, t := range op.Tasks {
		if t.Session != "" {
			if seen[t.Session] {
				return nil, fault.Errorf(diag.SwarmStale)
			}
			seen[t.Session] = true
		}
		if t.After > i || strings.TrimSpace(t.Objective) == "" {
			return nil, fault.Errorf(diag.SwarmDependency)
		}
	}
	return op, ctx.Err()
}

func (b *batch) Preparation() tool.Preparation {
	return tool.Preparation{Name: "delegate", Target: "Swarm"}
}
