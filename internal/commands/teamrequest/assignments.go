// Purpose: Own child lifetimes, resource leases and bounded reports.
// Pattern: Request-scoped execution with ordered results.
// Usage: Only the Swarm parent exposes batch.Execute.
// Related: internal/commands/teamrequest/schedule.go, cmd/meca/team.go.
package teamrequest

import (
	"context"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/keonho-kim/meca/internal/agent/record"
	session "github.com/keonho-kim/meca/internal/agent/session"
	"github.com/keonho-kim/meca/internal/agent/tool"
	"github.com/keonho-kim/meca/internal/commands/agentrequest"
	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	"github.com/keonho-kim/meca/internal/diagnostics/fault"
	"github.com/keonho-kim/meca/internal/host"
	sessionstate "github.com/keonho-kim/meca/internal/storage/session"
	"github.com/keonho-kim/meca/internal/tools/workspacegate"
)

type Worker struct {
	Store   Store
	Session sessionstate.Session
	Service *Service
	Finish  func(string) error
}

type report struct {
	Task     int      `json:"task"`
	Session  string   `json:"session"`
	Mode     string   `json:"mode"`
	Status   string   `json:"status"`
	Report   string   `json:"report"`
	Failure  *failure `json:"failure,omitempty"`
	Warning  string   `json:"warning,omitempty"`
	evidence failure
	paths    []string
}

func brief(text string, n int) string {
	if len(text) <= n {
		return text
	}
	for !utf8.RuneStart(text[n]) {
		n--
	}
	return strings.Clone(text[:n]) + "…"
}

func (b *batch) Execute(ctx context.Context) (tool.Result, error) {
	if err := ctx.Err(); err != nil {
		return tool.Result{}, err
	}
	// Native calls run serially. Reject a stale operation even if it was prepared twice.
	c := b.owner
	if b.round != c.submitted || len(b.Tasks) > c.free() {
		return tool.Result{}, fault.New(diag.FailedPrecondition, diag.SwarmBusy)
	}
	shareSkillPreview(ctx, &c.base)
	if c.done == nil {
		c.done = make(chan completion, c.base.Config.SwarmConcurrency)
	}
	c.submitted += len(b.Tasks)
	b.publishBatch()
	return c.collect(ctx, -1)
}

func (c *coordinator) executeChild(ctx context.Context, o agentrequest.Options, i int, t assignment, out *report) (err error) {
	if err := ctx.Err(); err != nil {
		return err
	}
	ctx, release := workspacegate.Fork(ctx, &c.gate)
	defer release()
	// A Team may append skills named in its own objective.
	o.SkillReads = slices.Clip(o.SkillReads)
	w, err := c.service.Spawn(ctx, t.Session, t.Mode)
	if err != nil {
		return err
	}
	defer func() {
		if ctx.Err() != nil {
			out.Status = "cancelled"
		} else if err != nil {
			out.Status = "failed"
		}
		if finishErr := w.Finish(out.Status); finishErr != nil {
			out.Warning = strings.TrimSpace(out.Warning + " Session finalization: " + c.caption(fault.PublicMessage(finishErr, o.Vault.Redact), 200))
		}
	}()
	o.Meter = c.base.Meter.Child()
	out.Session = w.Session.ID
	ctx = host.PeerScope(ctx, w.Session.ID, w.Session.ID)
	o.Session, o.Store, o.Text = w.Session, w.Store, t.Objective
	o.Images, o.PollSteering, o.SteeringReady = nil, nil, nil
	o.ModelWaiting = func() { c.phase(i, "waiting", "", "") }
	emit := func(e record.Event) error {
		out.observe(e, c)
		c.observe(i, e)
		return ctx.Err()
	}
	var text string
	var status record.Status
	if t.Mode == "team" {
		res, cause := w.Service.run(ctx, o, emit, func(peer string, source commandSource) {
			c.service.track(w.Session.ID+"/"+peer, source)
		})
		text, status, err = res.Text, res.Status, cause
	} else {
		local, cause := w.Service.NewTools(LocalOptions{Host: o.Host, Skills: o.Skills, Images: make(chan struct{}, 1)})
		if cause != nil {
			return cause
		}
		defer func() {
			if closeErr := local.Close(); closeErr != nil {
				out.Warning = "Tool cleanup: " + c.caption(fault.PublicMessage(closeErr, o.Vault.Redact), 200)
			}
		}()
		c.service.track(w.Session.ID, local)
		defer c.service.track(w.Session.ID, nil)
		o.Tools = local
		res, cause := session.Execute(ctx, agentrequest.New(o), emit)
		text, status, err = res.Text, res.Status, cause
	}
	if status == record.Answered && err == nil {
		out.Status = "completed"
	}
	out.Report = brief(o.Vault.Redact(text), 8192)
	return err
}
