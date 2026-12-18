// Purpose: Expose bounded delegation to the parent model only.
// Pattern: Request-scoped tool adapter.
// Usage: TUI, server and one-shot entry points choose Swarm for an enabled session.
// Related: internal/commands/teamrequest/delegation.go, cmd/meca/team.go.
package teamrequest

import (
	"context"
	"fmt"
	"slices"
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
	"github.com/keonho-kim/meca/internal/config"
	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	"github.com/keonho-kim/meca/internal/policy"
	"github.com/keonho-kim/meca/internal/skills/instruction"
	"github.com/keonho-kim/meca/internal/tools/workspacegate"
)

const maxAssignments = 48
const maxAttempts = 3

type coordinator struct {
	// mu protects assignments, admission and undelivered reports. publishing
	// serializes public progress, including events coming directly from peers.
	mu           sync.Mutex
	completed    []report
	changed      chan struct{}
	admitted     chan struct{}
	shutdown     context.CancelFunc
	stopped      chan struct{}
	pressureWait bool
	publishing   sync.Mutex
	receiving    [maxAssignments]time.Time
	submitted    int
	credit       bool
	pending      int
	done         chan completion
	children     sync.WaitGroup
	pressure     func() (bool, error)
	jobs         []job
	budget       atomic.Int64
	service      *Service
	base         agentrequest.Options
	gate         workspacegate.Gate
}

func (s *Service) Swarm(o agentrequest.Options) session.Request {
	maxCalls := o.Config.Loop.MaxModelCalls
	if maxCalls == 0 {
		maxCalls = run.DefaultLimits().MaxModelCalls
	}
	if o.Meter == nil {
		o.Meter = usage.New(time.Now())
	}
	limit := o.Config.SwarmConcurrency
	if limit < 1 || limit > config.MaxSwarmConcurrency {
		limit = config.DefaultSwarmConcurrency
	}
	o.Config.SwarmConcurrency = limit
	parent := &coordinator{service: s}
	parent.budget.Store(int64(maxCalls))
	o.AdmitModel = parent.admission(0)
	o.EncodingBudget = run.NewEncodingBudget()
	req := agentrequest.New(o)
	o.AdmitModel = parent.admission(1) // Leave the parent one reporting call.
	parent.base = o
	s.ClearAssignments()

	req.Runner.Delegation = parent
	req.Runner.DiscoverSkills = nil
	req.Runner.SkillReads = nil
	req.LoadPrompts = func() (prompt.Templates, error) {
		p := prompt.DefaultsFor(prompt.Swarm)
		var err error
		if s.LoadSwarm != nil {
			p, err = s.LoadSwarm()
		}
		p.System += fmt.Sprintf("\nConcurrent assignments: %d. Total including retries: %d.", limit, maxAssignments)
		return p, err
	}
	return req
}

func (c *coordinator) admission(reserve int64) func(context.Context, func()) (bool, error) {
	return func(ctx context.Context, _ func()) (bool, error) {
		if reserve == 0 && c.credit {
			c.credit = false
			return true, ctx.Err()
		}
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

type job struct {
	session, objective, mode, status string
	key                              [32]byte
	attempts                         int
	task                             assignment
	directory                        string
	predecessor                      int
	cancel                           context.CancelFunc
	report                           string
}

func (c *coordinator) Submitted() bool { return c.submitted > 0 }
func (c *coordinator) Ready() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.completed) > 0
}

func (c *coordinator) BindParent(ctx context.Context) (context.Context, func()) {
	return workspacegate.Fork(ctx, &c.gate)
}

func (c *coordinator) Pending() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.pending > 0 || len(c.completed) > 0
}
func (c *coordinator) free() int {
	return min(c.base.Config.SwarmConcurrency-c.pending, maxAssignments-c.submitted)
}

// Hold the next parent decision separately while children can still
// spend the shared budget. The last call always belongs to the final report.
func (c *coordinator) ReserveDecision() bool {
	for !c.credit {
		remaining := c.budget.Load()
		if remaining <= 1 {
			return false
		}
		c.credit = c.budget.CompareAndSwap(remaining, remaining-1)
	}
	return true
}
func (c *coordinator) CanInvestigate() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.Submitted() || c.budget.Load() <= 1 {
		return false
	}
	// A shared assignment can touch the common files. Wait until its report
	// before offering Code Mode, even when other, scoped children continue.
	for i := range c.jobs {
		if c.jobs[i].active() && c.jobs[i].task.shared {
			return false
		}
	}
	return true
}

func (c *coordinator) Definitions() []tool.Definition {
	c.mu.Lock()
	defer c.mu.Unlock()
	var tools []tool.Definition
	if c.free() > 0 {
		tools = append(tools, c.definition())
	}
	if c.pending > 0 || len(c.completed) > 0 {
		tools = append(tools, tool.Definition{Name: "wait", Native: true, Effect: policy.Command, Description: "Wait for the next completed reports without polling. Include a brief progress update in the assistant text when useful."},
			tool.Definition{Name: "stop", Native: true, Effect: policy.Command, Description: "Stop one pending assignment and await resource release. Existing changes remain.", Parameters: []tool.Parameter{{Name: "task", Required: true, Kind: tool.Integer, Min: 1, Max: len(c.jobs), Description: "One-based assignment number."}}})
	}
	return tools
}

func (c *coordinator) ForwardSkill(doc instruction.Document) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !slices.ContainsFunc(c.base.SkillReads, func(v instruction.Document) bool { return v.ID == doc.ID }) {
		c.base.SkillReads = append(c.base.SkillReads, doc)
	}
}

func (c *coordinator) CheckAnswer() error {
	if c.Submitted() {
		return nil
	}
	return &model.ToolCallError{Detail: diag.Text(diag.SwarmNeedsWork)}
}
