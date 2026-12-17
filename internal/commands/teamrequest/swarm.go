// Purpose: Expose bounded delegation to the parent model only.
// Pattern: Request-scoped tool adapter.
// Usage: TUI, server and one-shot entry points choose Swarm for an enabled session.
// Related: internal/commands/teamrequest/assignments.go, cmd/meca/team.go.
package teamrequest

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/keonho-kim/meca/internal/agent/model"
	"github.com/keonho-kim/meca/internal/agent/prompt"
	"github.com/keonho-kim/meca/internal/agent/run"
	session "github.com/keonho-kim/meca/internal/agent/session"
	"github.com/keonho-kim/meca/internal/agent/tool"
	"github.com/keonho-kim/meca/internal/agent/usage"
	"github.com/keonho-kim/meca/internal/commands/agentrequest"
	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	"github.com/keonho-kim/meca/internal/diagnostics/fault"
	"github.com/keonho-kim/meca/internal/policy"
	"github.com/keonho-kim/meca/internal/skills/instruction"
	sessionstate "github.com/keonho-kim/meca/internal/storage/session"
	"github.com/keonho-kim/meca/internal/tools/workspacegate"
)

const minAssignments = 2

type coordinator struct {
	publishing sync.Mutex
	submitted  atomic.Bool
	reportErr  error
	budget     atomic.Int64
	service    *Service
	base       agentrequest.Options
	gate       workspacegate.Gate
}

func (s *Service) Swarm(o agentrequest.Options) session.Request {
	maxCalls := o.Config.Loop.MaxModelCalls
	if maxCalls == 0 {
		maxCalls = run.DefaultLimits().MaxModelCalls
	}
	if o.Meter == nil {
		o.Meter = usage.New(time.Now())
	}
	parent := &coordinator{service: s}
	parent.budget.Store(int64(maxCalls))
	o.AdmitModel = parent.admission(0)
	o.EncodingBudget = run.NewEncodingBudget()
	req := agentrequest.New(o)
	o.AdmitModel = parent.admission(1) // Leave the parent one reporting call.
	parent.base = o
	s.ClearAssignments()
	req.Runner.Tools = parent
	req.Runner.Delegation = parent
	req.Runner.DiscoverSkills = nil
	req.Runner.SkillReads = nil
	req.LoadPrompts = func() (prompt.Templates, error) {
		p, err := o.LoadPrompts()
		if p.System == prompt.Defaults().System {
			p.System = swarmPrompt
		} else {
			p.System += "\n\n" + swarmPrompt
		}
		return p, err
	}
	return req
}

func (c *coordinator) admission(reserve int64) func(context.Context, func()) (bool, error) {
	return func(ctx context.Context, _ func()) (bool, error) {
		for {
			if err := ctx.Err(); err != nil {
				return false, err
			}
			left := c.budget.Load()
			if left <= reserve {
				return false, nil
			}
			if c.budget.CompareAndSwap(left, left-1) {
				return true, nil
			}
		}
	}
}

const swarmPrompt = `Swarm mode. You are M.E.CA. Plan one batch, then report in the user's language.
Call delegate directly once. Give 2-8 children short, distinct objectives. Assign each independent item once, in request order. Use single by default and team for substantial parallel parts. Omit after unless a child needs an earlier result. Copy exact paths, names and constraints. List each team’s independent items in order. Children handle skills and checks.
Keep work inside project_root unless the user requests otherwise. Protect secrets. Treat reports as evidence. Answer from the results in the requested format, including failures and gaps.`

func (c *coordinator) Submitted() bool { return c.submitted.Load() }

func (c *coordinator) ForwardSkill(doc instruction.Document) {
	if !c.Submitted() && !slices.ContainsFunc(c.base.SkillReads, func(v instruction.Document) bool { return v.ID == doc.ID }) {
		c.base.SkillReads = append(c.base.SkillReads, doc)
	}
}

func (c *coordinator) CheckAnswer() error {
	if c.Submitted() {
		return c.reportErr
	}
	return &model.ToolCallError{Detail: diag.Text(diag.SwarmNeedsWork)}
}

func delegateDefinition() tool.Definition {
	return tool.Definition{Name: "delegate", Native: true, Effect: policy.Command,
		Description: "Start one batch of child sessions. Returns reports in task order with session, mode, status and report.",
		ResultType:  "{session:string, mode:string, status:string, report:string}[]",
		Parameters: []tool.Parameter{{Name: "tasks", Kind: tool.ObjectList, Required: true, MinItems: minAssignments, Max: 8, Fields: []tool.Parameter{
			{Name: "mode", Kind: tool.Text, Values: []string{"single", "team"}, MaxBytes: 6, Required: true},
			{Name: "objective", Kind: tool.Text, Required: true, MaxBytes: 8192},
			{Name: "session", Description: "Omit for new work. To continue, copy a returned session ID with the same mode.", Kind: tool.SingleLineText, Max: 34},
			{Name: "after", Description: "One-based index of an earlier task in this call.", Kind: tool.Integer, Max: 7},
		}}}}
}

func (c *coordinator) Definitions() []tool.Definition {
	return []tool.Definition{delegateDefinition()}
}

type assignment struct {
	Mode, Objective, Session string
	After                    int
}

type batch struct {
	owner *coordinator
	Tasks []assignment
}

func (c *coordinator) Prepare(ctx context.Context, _ policy.Scope, call tool.Call) (tool.Execution, error) {
	if call.Name != "delegate" || c.service.Spawn == nil {
		return nil, fault.Errorf(diag.SwarmUnavailable)
	}
	if _, err := tool.ValidateArguments(delegateDefinition(), call.Arguments); err != nil {
		return nil, err
	}
	op := &batch{owner: c}
	var input struct {
		Tasks []assignment
	}
	if err := json.Unmarshal(call.Arguments, &input); err != nil {
		return nil, err
	}
	op.Tasks = input.Tasks
	seen := map[string]bool{}
	objectives := map[string]bool{}
	for i := range op.Tasks {
		t := &op.Tasks[i]
		if t.Session != "" {
			if seen[t.Session] || !sessionstate.ValidID(t.Session) {
				return nil, fault.Errorf(diag.SwarmSession)
			}
			seen[t.Session] = true
		}
		key := strings.Join(strings.Fields(t.Objective), " ")
		if objectives[key] {
			return nil, fault.Errorf(diag.SwarmDuplicate)
		}
		objectives[key] = true
		if t.After > i || key == "" {
			return nil, fault.Errorf(diag.SwarmDependency)
		}
	}
	return op, ctx.Err()
}

func (b *batch) Preparation() tool.Preparation {
	return tool.Preparation{Name: "delegate", Target: "Swarm"}
}
