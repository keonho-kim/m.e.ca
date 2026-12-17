// Purpose: Exercise model-driven delegation, child isolation and durable accounting.
// Pattern: Deterministic local model integration.
// Usage: go test ./cmd/meca -run TestSwarm.
// Related: cmd/meca/team.go, internal/commands/teamrequest/assignments.go.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/keonho-kim/meca/internal/agent/model"
	"github.com/keonho-kim/meca/internal/agent/modeltest"
	"github.com/keonho-kim/meca/internal/agent/prompt"
	"github.com/keonho-kim/meca/internal/agent/record"
	"github.com/keonho-kim/meca/internal/agent/session"
	"github.com/keonho-kim/meca/internal/agent/tool"
	"github.com/keonho-kim/meca/internal/agent/work"
	"github.com/keonho-kim/meca/internal/commands/agentrequest"
	"github.com/keonho-kim/meca/internal/commands/teamrequest"
	"github.com/keonho-kim/meca/internal/config/credentials"
	"github.com/keonho-kim/meca/internal/provider/connection"
)

type swarmModel struct {
	recoverChild bool
	failedID     string
	team         *teamModel
	decisions    int
	progress     chan struct{}
}

func (g *swarmModel) Generate(ctx context.Context, r model.Request, emit func(model.Event) error) error {
	parent := strings.Contains(r.Messages[0].Content, "Swarm mode.")
	hasSkill := false
	for _, m := range r.Messages {
		if strings.Contains(m.Content, `"id":"meca:backend"`) {
			hasSkill = true
			break
		}
	}
	if parent == hasSkill {
		return fmt.Errorf("explicit skill delivery mismatch for parent=%t", parent)
	}
	if _, err := scriptedPeerName(r); err == nil {
		return g.team.Generate(ctx, r, emit)
	}
	e := model.Event{Done: true, Usage: &model.TokenUsage{Input: 10, Output: 1, Cost: new(0.125)}}
	last := r.Messages[len(r.Messages)-1]
	if parent {
		g.decisions++
		if !g.recoverChild && g.decisions >= 3 {
			return g.follow(last, e, emit)
		}
		switch g.decisions {
		case 1:
			e.Delta = "Premature answer"
			e.Streaming = true
		case 2:
			if g.recoverChild {
				e.Calls = []tool.Call{{Name: "delegate", ID: "work", Arguments: json.RawMessage(`{"tasks":[{"mode":"single","objective":"Check A"}]}`)}}
			} else {
				e.Calls = []tool.Call{{Name: "delegate", ID: "work", Arguments: json.RawMessage(`{"tasks":[{"mode":"single","objective":"Inspect"},{"mode":"single","objective":"Hold until cancelled"},{"mode":"single","objective":"Follow inspection","after":1}]}`)}}
			}
		case 3:
			var reports []struct {
				Status, Session string
				Failure         *struct{ Code string }
			}
			if err := json.Unmarshal([]byte(last.Content), &reports); err != nil || len(reports) == 0 {
				return fmt.Errorf("missing reports %.180s", last.Content)
			}
			if reports[0].Failure == nil || reports[0].Failure.Code == "" || reports[0].Session == "" {
				return fmt.Errorf("missing failure %.320s", last.Content)
			}
			g.failedID = reports[0].Session
			e.Calls = modeltest.Calls([]tool.Call{{Name: "execute_command", ID: "inspect", Arguments: json.RawMessage(`{"command":"pwd","reason":"Check workspace"}`)}})
		case 4:
			if last.Role != "tool" || strings.Contains(last.Content, "error") {
				return fmt.Errorf("inspection failed %.350s", last.Content)
			}
			e.Calls = []tool.Call{{Name: "delegate", ID: "resume", Arguments: json.RawMessage(fmt.Sprintf(`{"tasks":[{"mode":"single","objective":"Continue A","session":%q}]}`, g.failedID))}}
		default:
			if !strings.Contains(last.Content, g.failedID) || !strings.Contains(last.Content, "completed") {
				return fmt.Errorf("resume failed %.200s", last.Content)
			}
			e.Delta = "integrated"
		}
	} else {
		if g.recoverChild && g.failedID == "" {
			e.Calls = []tool.Call{{ID: fmt.Sprintf("invalid%d", len(r.Messages)), Name: "codemode", Arguments: json.RawMessage(`{}`)}}
			return emit(e)
		}

		history := fmt.Sprint(r.Messages)
		if strings.Contains(history, "Follow inspection") {
			if !strings.Contains(history, "checked") {
				return fmt.Errorf("missing prerequisite")
			}
			select {
			case <-g.progress:
			case <-ctx.Done():
				return ctx.Err()
			}
			e.Delta = "prerequisite verified"
			return emit(e)
		}
		if strings.Contains(history, "Handoff validation") && !strings.Contains(history, "Assignment #4") {
			return fmt.Errorf("missing handoff")
		}
		if strings.Contains(history, "Hold until cancelled") {
			<-ctx.Done()
			return ctx.Err()
		}
		e.Delta = "checked"
	}
	return emit(e)
}

func (g *swarmModel) follow(last model.Message, e model.Event, emit func(model.Event) error) error {
	call := func(name, arguments string) error {
		e.Calls = []tool.Call{{Name: name, ID: fmt.Sprintf("call%d", g.decisions), Arguments: json.RawMessage(arguments)}}
		return emit(e)
	}
	switch g.decisions {
	case 3:
		if !strings.Contains(last.Content, "checked") || !strings.Contains(last.Content, "running") {
			return fmt.Errorf("expected early report: %.300s", last.Content)
		}
		e.Delta = "Inspection complete. Waiting for verification."
		return emit(e)
	case 4:
		if !strings.Contains(last.Content, "prerequisite verified") {
			return fmt.Errorf("lost result during progress: %.240s", last.Content)
		}
		e.Delta = "Starting review."
		return call("delegate", `{"tasks":[{"mode":"team","objective":"Review","from":1}]}`)
	case 5:
		if !strings.Contains(last.Content, "completed") {
			return fmt.Errorf("missing team report: %.240s", last.Content)
		}
		return call("stop", `{"task":2}`)
	case 6:
		if !strings.Contains(last.Content, "cancelled") {
			return fmt.Errorf("did not stop child: %.240s", last.Content)
		}
		return call("delegate", `{"tasks":[{"mode":"single","objective":"Handoff validation","from":4}]}`)
	default:
		if !strings.Contains(last.Content, "checked") {
			return fmt.Errorf("missing follow-up: %.240s", last.Content)
		}
		e.Delta = "integrated"
		return emit(e)
	}
}

func TestSwarm(t *testing.T) {
	t.Run("native", func(t *testing.T) { runSwarm(t, false) })
	t.Run("inspect and resume a single failed child", func(t *testing.T) { runSwarm(t, true) })
}

func runSwarm(t *testing.T, recoverChild bool) {
	home, project := t.TempDir(), t.TempDir()
	cfg, state, catalog := runtimeFixture(t, home, true)
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	store, err := catalog.Create(ctx, project, project)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	vault := &credentials.Vault{State: state}
	service := teamService(store, home, state, vault, nil, nil, nil)
	local, err := service.NewTools(teamrequest.LocalOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer local.Close()
	if err := store.SetExecutionMode(ctx, work.Swarm); err != nil {
		t.Fatal(err)
	}
	if recoverChild {
		cfg.SwarmConcurrency = 1
	}
	ready := make(chan struct{})
	req := service.Swarm(agentrequest.Options{Runtime: agentrequest.Runtime{Tools: local, Skills: local.Skills(), Store: store, Session: store.Session(), Config: cfg, Selection: connection.Selection{Model: "test-model"}, Vault: vault, LoadPrompts: func() (prompt.Templates, error) { return prompt.Defaults(), nil }}, Text: "Audit #meca:backend", Generator: &swarmModel{progress: ready, recoverChild: recoverChild, team: &teamModel{steps: map[string]int{}}}})
	progress := false
	var summary *record.Statistics
	res, err := session.Execute(ctx, req, func(e record.Event) error {
		if e.Kind == "progress" && strings.Contains(e.Text, "Inspection complete") {
			if !progress {
				close(ready)
			}
			progress = true
		}
		if e.Kind == "stream" && e.Text == "Premature answer" {
			return fmt.Errorf("unverified answer escaped")
		}
		if e.Statistics != nil {
			summary = e.Statistics
		}
		return nil
	})
	if err != nil || res.Text != "integrated" {
		t.Fatal(res.Text, err, service.Assignments())
	}
	if !recoverChild {
		rows := service.Assignments()
		if !progress || len(rows) != 5 || rows[1].Status != "cancelled" || rows[3].SourceTask != 1 || rows[4].SourceTask != 4 {
			t.Fatal(rows, progress)
		}
	}
	usage, err := store.TokenUsage(ctx, store.Session().ID)
	if rows := service.Assignments(); recoverChild && (len(rows) != 1 || rows[0].Attempt != 2 || rows[0].Status != "completed") {
		t.Fatal(rows)
	}
	if err != nil || usage.Input <= 40 || summary == nil || summary.Usage == nil || !usage.Equal(*summary.Usage) || (!recoverChild && !usage.CostPartial) {
		t.Fatal("nested usage differs from stored session", usage, summary, err)
	}
	list, err := catalog.Conversations(ctx, project)
	if err != nil || len(list) != 1 {
		t.Fatal(list, err)
	}
}

func TestSwarmResumeReplacesUsageAndRejectsStaleCompletion(t *testing.T) {
	ctx := t.Context()
	_, _, sessions := runtimeFixture(t, t.TempDir(), false)
	project := t.TempDir()
	parent, err := sessions.Create(ctx, project, project)
	if err != nil {
		t.Fatal(err)
	}
	defer parent.Close()
	run := func(id string) (string, string) {
		child, lease, generation, err := parent.OpenSwarmChild(ctx, id, "single")
		if err != nil {
			t.Fatal(err)
		}
		id = child.Session().ID
		if err := child.Close(); err != nil {
			t.Fatal(err)
		}
		if err := lease.Close(); err != nil {
			t.Fatal(err)
		}
		return id, generation
	}
	id, first := run("")
	if err := parent.FinishSwarmChild(ctx, id, first, "cancelled", &model.TokenUsage{Input: 10}); err != nil {
		t.Fatal(err)
	}
	_, next := run(id)
	if err := parent.FinishSwarmChild(ctx, id, first, "completed", &model.TokenUsage{Input: 99}); err == nil {
		t.Fatal("accepted a stale report")
	}
	if err := parent.FinishSwarmChild(ctx, id, next, "completed", &model.TokenUsage{Input: 15}); err != nil {
		t.Fatal(err)
	}
	_, failed := run(id)
	if err := parent.FinishSwarmChild(ctx, id, failed, "failed", nil); err != nil {
		t.Fatal(err)
	}
	total, err := parent.TokenUsage(ctx, parent.Session().ID)
	if err != nil || total.Input != 15 {
		t.Fatal(total, err)
	}
}
