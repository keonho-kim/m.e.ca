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
	script    bool
	team      *teamModel
	decisions int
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
	e := model.Event{Done: true, Usage: &model.TokenUsage{Input: 10, Output: 1, Cost: new(0.001)}}
	last := r.Messages[len(r.Messages)-1]
	if parent {
		g.decisions++
		if g.decisions <= 3 && (len(r.Tools) != 2 || r.Tools[0].Name != "delegate" || r.Tools[1].Name != "codemode" || strings.Contains(r.Tools[1].Description, "load_skill")) {
			return fmt.Errorf("unexpected parent tool set")
		}
		switch g.decisions {
		case 1:
			e.Delta = "Premature answer"
			return emit(e)
		case 2:
			e.Calls = modeltest.Calls([]tool.Call{{Name: "delegate", ID: "one", Arguments: json.RawMessage(`{"tasks":[{"mode":"single","objective":"Too few"}]}`)}})
			if !g.script {
				e.Calls = append(e.Calls, tool.Call{ID: "extra", Name: "delegate", Arguments: json.RawMessage(`{"tasks":[{"mode":"single","objective":"First"},{"mode":"single","objective":"Second"}]}`)})
			}
			return emit(e)
		case 3:
			if last.Role != "tool" || (g.script && !strings.Contains(last.Content, "error")) || (!g.script && !strings.Contains(last.Content, `"executed":false`)) {
				return fmt.Errorf("expected delegation rejection: %.160s", last.Content)
			}
			body := json.RawMessage(`{"tasks":[{"mode":"single","objective":"Inspect"},{"mode":"team","objective":"Review"},{"mode":"single","objective":"Follow","after":1}]}`)
			e.Calls = []tool.Call{{Name: "delegate", ID: "work", Arguments: body}}
			if g.script {
				e.Calls = modeltest.Calls(e.Calls)
			}
		default:
			if len(r.Tools) != 0 {
				return fmt.Errorf("parent retained tools while reporting")
			}
			var reply struct {
				Result []struct{ Status, Session string }
			}
			var target any = &reply.Result
			if g.script {
				target = &reply
			}
			if err := json.Unmarshal([]byte(last.Content), target); err != nil || len(reply.Result) != 3 {
				return fmt.Errorf("invalid reports %.200s", last.Content)
			}
			for _, item := range reply.Result {
				if item.Status != "completed" || item.Session == "" {
					return fmt.Errorf("unexpected child status %s", item.Status)
				}
			}
			e.Delta = "integrated"
		}
	} else {
		if strings.Contains(last.Content, "Follow") && !strings.Contains(last.Content, "checked") {
			return fmt.Errorf("missing prerequisite")
		}
		e.Delta = "checked"
	}
	return emit(e)
}

func TestSwarm(t *testing.T) {
	t.Run("native", func(t *testing.T) { runSwarm(t, false) })
	t.Run("codemode", func(t *testing.T) { runSwarm(t, true) })
}

func runSwarm(t *testing.T, script bool) {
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
	req := service.Swarm(agentrequest.Options{Runtime: agentrequest.Runtime{Tools: local, Skills: local.Skills(), Store: store, Session: store.Session(), Config: cfg, Selection: connection.Selection{Model: "test-model"}, Vault: vault, LoadPrompts: func() (prompt.Templates, error) { return prompt.Defaults(), nil }}, Text: "Audit #meca:backend", Generator: &swarmModel{script: script, team: &teamModel{steps: map[string]int{}}}})
	var summary *record.Statistics
	res, err := session.Execute(ctx, req, func(e record.Event) error {
		if e.Statistics != nil {
			summary = e.Statistics
		}
		return nil
	})
	if err != nil || res.Text != "integrated" {
		t.Fatal(res.Text, err, service.Assignments())
	}
	usage, err := store.TokenUsage(ctx, store.Session().ID)
	if err != nil || usage.Input <= 40 || summary == nil || summary.Usage == nil || !usage.Equal(*summary.Usage) || !usage.CostPartial {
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
