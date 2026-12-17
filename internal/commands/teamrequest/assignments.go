// Purpose: Own child lifetimes, resource leases and bounded reports.
// Pattern: Request-scoped execution with ordered results.
// Usage: Only the Swarm parent exposes batch.Execute.
// Related: internal/commands/teamrequest/schedule.go, cmd/meca/team.go.
package teamrequest

import (
	"context"
	"encoding/json"
	"errors"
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
	"github.com/keonho-kim/meca/internal/processmemory"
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
	Session string `json:"session"`
	Mode    string `json:"mode"`
	Status  string `json:"status"`
	Report  string `json:"report"`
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
	// Several calls can be prepared together. Only one may start child sessions.
	if !b.owner.submitted.CompareAndSwap(false, true) {
		return tool.Result{}, fault.New(diag.FailedPrecondition, diag.SwarmBusy)
	}
	shareSkillPreview(ctx, &b.owner.base)
	b.publishBatch()
	results := make([]report, len(b.Tasks))
	if err := b.schedule(ctx, results, processmemory.Pressure); err != nil {
		return tool.Result{Started: true}, err
	}
	started, completed := 0, 0
	for _, r := range results {
		if r.Session != "" {
			started++
		}
		if r.Status == "completed" {
			completed++
		}
	}
	if started < minAssignments {
		b.owner.reportErr = fault.New(diag.FailedPrecondition, diag.SwarmIncomplete)
	} else if completed == 0 {
		b.owner.reportErr = fault.New(diag.FailedPrecondition, diag.SwarmNoReports, len(results))
	}
	data, err := json.Marshal(results)
	return tool.Result{Started: true, Content: data, Summary: "Swarm reports"}, err
}

func (c *coordinator) executeChild(ctx context.Context, i int, t assignment, out *report) (err error) {
	if err := ctx.Err(); err != nil {
		return err
	}
	ctx, release := workspacegate.Fork(ctx, &c.gate)
	defer release()
	o := c.base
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
		err = errors.Join(err, w.Finish(out.Status))
	}()
	o.Meter = c.base.Meter.Child()
	out.Session = w.Session.ID
	ctx = host.PeerScope(ctx, w.Session.ID, w.Session.ID)
	o.Session, o.Store, o.Text = w.Session, w.Store, t.Objective
	o.Images, o.PollSteering, o.SteeringReady = nil, nil, nil
	o.ModelWaiting = func() { c.phase(i, "waiting", "", "") }
	emit := func(e record.Event) error { c.observe(i, e); return ctx.Err() }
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
		defer func() { err = errors.Join(err, local.Close()) }()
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
