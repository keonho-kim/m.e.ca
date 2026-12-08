// Purpose: Compose identical agent requests from configured settings and a selected session/model.
// Pattern: Application factory with explicit consumer-owned I/O contracts.
// Usage: TUI task submission and cmd/meca headless submission call New.
// Related: internal/agent/session/request.go, internal/tui/session/tasks.go, cmd/meca/headless.go.
package agentrequest

import (
	"context"

	"github.com/keonho-kim/meca/internal/agent/media"
	"github.com/keonho-kim/meca/internal/agent/memory"
	modelapi "github.com/keonho-kim/meca/internal/agent/model"
	"github.com/keonho-kim/meca/internal/agent/prompt"
	"github.com/keonho-kim/meca/internal/agent/run"
	agentsession "github.com/keonho-kim/meca/internal/agent/session"
	toolapi "github.com/keonho-kim/meca/internal/agent/tool"
	"github.com/keonho-kim/meca/internal/config"
	"github.com/keonho-kim/meca/internal/config/credentials"
	"github.com/keonho-kim/meca/internal/host"
	"github.com/keonho-kim/meca/internal/policy"
	"github.com/keonho-kim/meca/internal/provider/connection"
	"github.com/keonho-kim/meca/internal/skills"
	"github.com/keonho-kim/meca/internal/skills/instruction"
	sessionstate "github.com/keonho-kim/meca/internal/storage/session"
)

type Tools interface {
	toolapi.Executor
	ProjectInstructions(context.Context) (string, error)
}

type Runtime struct {
	Config      config.Config
	Selection   connection.Selection
	Session     sessionstate.Session
	Tools       Tools
	Skills      *skills.Reader
	Store       agentsession.Store
	Vault       *credentials.Vault
	LoadPrompts func() (prompt.Templates, error)
}

type Options struct {
	Host       *host.Context
	SkillReads []instruction.Document
	Generator  modelapi.Generator
	Runtime
	PollSteering  func() []string
	SteeringReady <-chan struct{}
	Text          string
	Images        []media.Image
	CompactOnly   bool
}

func New(options Options) agentsession.Request {
	selected := options.Selection
	window := options.Config.ContextLength
	if selected.Details != nil && selected.Details.ContextWindow > 0 {
		window = connection.EffectiveContextLength(window, selected.Details.ContextWindow)
	}
	parameters := options.Config.InferenceSettings()
	var thinking *bool
	if selected.Thinking != nil {
		value := *selected.Thinking
		thinking = &value
	}
	runner := run.Runner{
		Images:     options.Images,
		SkillReads: options.SkillReads,
		ImageInput: selected.Details != nil && selected.Details.ImageInput.Supported(),
		Generator:  options.Generator, Tools: options.Tools, Journal: options.Store,
		Session: options.Session.ID, ProjectRoot: options.Session.ProjectRoot,
		Model: selected.Model, Provider: selected.Connection.ID,
		Thinking: thinking, ThinkingSupported: selected.ThinkingSupported, ReasoningEffort: selected.Effort(),
		Settings: policy.Settings{Scope: policy.System, Permission: options.Config.Permission}, Limits: options.Config.Loop, Inference: &parameters,
		Redact: options.Vault.Redact, RedactRange: options.Vault.RedactRange, RedactionVersion: options.Vault.RedactionVersion,
		NewStreamMask: options.Vault.NewStreamMask, PollSteering: options.PollSteering,
	}
	if reader, ok := options.Store.(memory.Reader); ok {
		runner.MemoryReader = reader
	}
	if options.Skills != nil {
		runner.Skills = options.Skills
	}
	instructions := options.Tools.ProjectInstructions
	if options.Host != nil {
		original := instructions
		note := host.Instructions(*options.Host)
		instructions = func(ctx context.Context) (string, error) {
			value, err := original(ctx)
			return value + note, err
		}
	}
	return agentsession.Request{
		Runner: runner, Store: options.Store, Text: options.Text, ContextWindow: window,
		Compaction: options.Config.Compaction.Settings, LoadPrompts: options.LoadPrompts,
		CompactOnly: options.CompactOnly, ProjectInstructions: instructions,
	}
}
