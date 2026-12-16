// Purpose: Exercise Swarm resource admission, parent reporting and cancellation.
// Pattern: Controlled session lifecycle with a virtual clock.
// Usage: go test ./internal/commands/teamrequest.
// Related: internal/commands/teamrequest/schedule.go.
package teamrequest

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/keonho-kim/meca/internal/config/credentials"
)

func TestSwarmAdmission(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		started := make(chan string, 5)
		service := &Service{Spawn: func(ctx context.Context, _, mode, _ string) (Worker, error) {
			started <- mode
			<-ctx.Done()
			return Worker{}, ctx.Err()
		}}
		c := &coordinator{service: service}
		c.base.Vault = &credentials.Vault{}
		b := batch{owner: c, Tasks: []assignment{{Mode: "team"}, {Mode: "single"}, {Mode: "team"}, {Mode: "single"}, {Mode: "single"}}}
		b.publishBatch()
		recoverAt := time.Now().Add(time.Second)
		done := make(chan error, 1)
		go func() {
			done <- b.schedule(ctx, make([]report, len(b.Tasks)), func() (bool, error) { return time.Now().Before(recoverAt), nil })
		}()
		synctest.Wait()
		if len(started) != 1 || <-started != "team" || service.Assignments()[1].Phase != "memory" {
			t.Fatal(service.Assignments())
		}

		time.Sleep(time.Second)
		synctest.Wait()
		if len(started) != 3 || service.Assignments()[4].Status != "queued" {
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

func TestSwarmRejectsSecondBatchEvenWhenFirstFails(t *testing.T) {
	var starts atomic.Int32
	c := &coordinator{service: &Service{Spawn: func(context.Context, string, string, string) (Worker, error) {
		starts.Add(1)
		return Worker{}, errors.New("cannot open child")
	}}}
	c.base.Vault = &credentials.Vault{}
	tasks := []assignment{{Mode: "single", Objective: "inspect"}, {Mode: "single", Objective: "review"}}
	first, second := batch{owner: c, Tasks: tasks}, batch{owner: c, Tasks: tasks}
	result, err := first.Execute(t.Context())
	if err != nil || !result.Started || c.CheckAnswer() == nil {
		t.Fatal("failed batch reported success", err)
	}
	result, err = second.Execute(t.Context())
	if err == nil || result.Started || starts.Load() != 2 {
		t.Fatal("repeated delegation started children", err, starts.Load())
	}
}
