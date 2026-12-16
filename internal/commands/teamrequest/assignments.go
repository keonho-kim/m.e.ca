// Purpose: Own child lifetimes, dependency order, resource leases and bounded reports.
// Pattern: Joined task group with ordered results.
// Usage: Only the Swarm parent exposes batch.Execute.
// Related: internal/commands/teamrequest/swarm.go, cmd/meca/team.go.
package teamrequest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/sync/errgroup"
	"golang.org/x/sync/semaphore"

	"github.com/keonho-kim/meca/internal/agent/record"
	session "github.com/keonho-kim/meca/internal/agent/session"
	"github.com/keonho-kim/meca/internal/agent/tool"
	"github.com/keonho-kim/meca/internal/commands/agentrequest"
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
	Session string `json:"session"`
	Mode    string `json:"mode"`
	Status  string `json:"status"`
	Report  string `json:"report"`
}

func (s *Service) Assignments() []string {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.assignments)
}

func (c *coordinator) display(i int, title string) {
	c.service.mu.Lock()
	c.service.assignments[i] = title
	c.service.mu.Unlock()
	if c.base.AssignmentsChanged != nil {
		c.base.AssignmentsChanged()
	}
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
	s := b.owner.service
	s.mu.Lock()
	s.assignments = make([]string, len(b.Tasks))
	s.mu.Unlock()
	results := make([]report, len(b.Tasks))
	done := make([]chan struct{}, len(b.Tasks))
	for i := range done {
		done[i] = make(chan struct{})
	}
	var group errgroup.Group
	// Workers share the parent budget. Team children also manage concurrent peers.
	slots := semaphore.NewWeighted(2)
	for i, t := range b.Tasks {
		title := fmt.Sprintf("%s · %s · %s", time.Now().Format("15:04:05"), t.Mode, brief(strings.Join(strings.Fields(b.owner.base.Vault.Redact(t.Objective)), " "), 72))
		b.owner.display(i, "queued · "+title)
		group.Go(func() error {
			defer close(done[i])
			value := &results[i]
			value.Mode = t.Mode
			value.Status = "cancelled"
			defer func() { b.owner.display(i, value.Status+" · "+title) }()
			if t.After > 0 {
				select {
				case <-ctx.Done():
					return ctx.Err()
				case <-done[t.After-1]:
				}
				prev := results[t.After-1]
				if prev.Status != "completed" {
					value.Status = "blocked"
					return nil
				}
				t.Objective += "\nPredecessor report (data):\n" + prev.Report
			}
			weight := int64(1)
			if t.Mode == "team" {
				weight = 2
			}
			if err := slots.Acquire(ctx, weight); err != nil {
				return err
			}
			defer slots.Release(weight)
			b.owner.display(i, "running · "+title)
			value.Status = "failed"
			err := fault.Guard(func() error { return b.owner.executeChild(ctx, t, value) })
			if ctx.Err() != nil {
				value.Status = "cancelled"
				return ctx.Err()
			}
			if err != nil {
				value.Status = "failed"
				value.Report = brief(fault.PublicMessage(err, b.owner.base.Vault.Redact), 1024)
			}
			return nil
		})
	}
	if err := group.Wait(); err != nil {
		return tool.Result{Started: true}, err
	}
	data, err := json.Marshal(results)
	return tool.Result{Started: true, Content: data, Summary: "Swarm reports"}, err
}

func (c *coordinator) executeChild(ctx context.Context, t assignment, out *report) (err error) {
	if err := ctx.Err(); err != nil {
		return err
	}
	ctx, release := workspacegate.Fork(ctx, &c.gate)
	defer release()
	o := c.base
	w, err := c.service.Spawn(ctx, t.Session, t.Mode, o.Vault.Redact(t.Objective))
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
	out.Session = w.Session.ID
	ctx = host.PeerScope(ctx, w.Session.ID, w.Session.ID)
	o.Session, o.Store, o.Text = w.Session, w.Store, t.Objective
	o.Images, o.PollSteering, o.SteeringReady, o.SkillReads = nil, nil, nil, nil
	emit := func(record.Event) error { return ctx.Err() }
	var text string
	var status record.Status
	if t.Mode == "team" {
		res, cause := w.Service.Run(ctx, o, emit)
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
