// Purpose: Exercise Swarm resource admission, parent reporting and cancellation.
// Pattern: Controlled session lifecycle with a virtual clock.
// Usage: go test ./internal/commands/teamrequest.
// Related: internal/commands/teamrequest/schedule.go.
package teamrequest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/keonho-kim/meca/internal/agent/tool"
	"github.com/keonho-kim/meca/internal/config/credentials"
	"github.com/keonho-kim/meca/internal/policy"
)

func TestSwarmAdmission(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		started := make(chan string, 5)
		service := &Service{Spawn: func(ctx context.Context, _, mode string) (Worker, error) {
			started <- mode
			<-ctx.Done()
			return Worker{}, ctx.Err()
		}}
		c := &coordinator{service: service}
		c.base.Config.SwarmConcurrency = 5
		c.budget.Store(10)
		c.base.Vault = &credentials.Vault{}
		b := batch{owner: c, Tasks: []assignment{{Mode: "team"}, {Mode: "single"}, {Mode: "team"}, {Mode: "single"}, {Mode: "single"}}}
		for i := range b.Tasks {
			b.Tasks[i].slot = -1
		}
		recoverAt := time.Now().Add(time.Second)
		c.pressure = func() (bool, error) { return time.Now().Before(recoverAt), nil }
		done := make(chan error, 1)
		go func() { _, err := b.Execute(ctx); c.Close(); done <- err }()
		synctest.Wait()
		if len(started) != 1 || <-started != "team" || service.Assignments()[1].Phase != "memory" {
			t.Fatal(service.Assignments())
		}

		time.Sleep(time.Second)
		synctest.Wait()
		if len(started) != 4 || service.Assignments()[4].Status != "running" {
			t.Fatal(service.Assignments())
		}
		cancel()
		if err := <-done; err != context.Canceled {
			t.Fatal(err)
		}
		for _, a := range service.Assignments() {
			if a.Status != "cancelled" {
				t.Fatal(a)
			}
		}
	})
}

func TestChildrenLeaveOneCallForTheParent(t *testing.T) {
	c := &coordinator{}
	c.budget.Store(4)
	var workers sync.WaitGroup
	child := c.admission(1)
	parent := c.admission(0)
	for range 8 {
		workers.Go(func() { _, _ = child(t.Context(), nil) })
	}
	workers.Wait()
	if c.budget.Load() != 1 {
		t.Fatal("wrong remaining budget", c.budget.Load())
	}
	if ok, err := parent(t.Context(), nil); err != nil || !ok {
		t.Fatal("lost reporting call", err)
	}
	if ok, _ := parent(t.Context(), nil); ok {
		t.Fatal("shared budget exceeded")
	}
}

func TestSwarmReportsFailuresAndRejectsStaleDelegation(t *testing.T) {
	var starts atomic.Int32
	c := &coordinator{service: &Service{Spawn: func(context.Context, string, string) (Worker, error) {
		starts.Add(1)
		return Worker{}, errors.New("cannot open child")
	}}}
	c.base.Vault = &credentials.Vault{}
	c.base.Config.SwarmConcurrency = 2
	c.budget.Store(12)
	tasks := []assignment{{Mode: "single", Objective: "inspect", slot: -1}, {Mode: "single", Objective: "review", slot: -1}}
	first, second := batch{owner: c, Tasks: tasks}, batch{owner: c, Tasks: tasks}
	result, err := first.Execute(t.Context())
	if err != nil || !result.Started || c.CheckAnswer() != nil {
		t.Fatal("parent cannot report failures", err)
	}
	result, err = second.Execute(t.Context())
	if err == nil || result.Started || starts.Load() != 2 {
		t.Fatal("repeated delegation started children", err, starts.Load())
	}
}

func TestSwarmBatchLimitAndSelectiveRetry(t *testing.T) {
	c := &coordinator{service: &Service{Spawn: func(context.Context, string, string) (Worker, error) {
		return Worker{}, errors.New("cannot start")
	}}}
	c.base.Vault = &credentials.Vault{}
	c.base.Config.SwarmConcurrency = 16
	c.budget.Store(20)
	prepare := func(first, count int) (tool.Execution, error) {
		tasks := make([]map[string]string, count)
		for i := range tasks {
			tasks[i] = map[string]string{"mode": "single", "objective": fmt.Sprintf("inspect %d", first+i)}
		}
		body, err := json.Marshal(map[string]any{"tasks": tasks})
		if err != nil {
			t.Fatal(err)
		}
		return c.Prepare(t.Context(), policy.System, tool.Call{Name: "delegate", Arguments: body})
	}
	if _, err := prepare(1, 17); err == nil {
		t.Fatal("exceeded the configured limit")
	}
	submit := func(first, count int) {
		op, err := prepare(first, count)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := op.Execute(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	submit(1, 16)
	rows := c.service.Assignments()
	if len(rows) != 16 {
		t.Fatal(rows)
	}
	submit(2, 1)
	submit(17, 1)
	updated := c.service.Assignments()
	if len(updated) != 17 || updated[1].ID != rows[1].ID || updated[1].Attempt != 2 || updated[0] != rows[0] {
		t.Fatal(updated)
	}
	submit(18, 16)
	submit(34, 14)
	if _, err := prepare(48, 1); err == nil || c.CheckAnswer() != nil {
		t.Fatal("expected final report after bounded recovery")
	}
}
