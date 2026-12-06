// Purpose: Define approval-bound tool execution and observed outcomes.
// Pattern: Consumer-owned execution contract.
// Usage: Local adapters satisfy Executor and Execution; the task loop consumes them.
// Related: internal/tools/local/executor.go, internal/agent/run/execute.go, internal/skills/instruction/document.go.

package tool

import (
	"context"
	"encoding/json"

	"github.com/keonho-kim/meca/internal/agent/media"
	"github.com/keonho-kim/meca/internal/agent/team/source"
	faults "github.com/keonho-kim/meca/internal/diagnostics/fault"
	"github.com/keonho-kim/meca/internal/policy"
	"github.com/keonho-kim/meca/internal/skills/instruction"
)

type Approval struct {
	Reasons   []string
	Candidate *Candidate
	Command   *CommandApproval
	ID        string
	Name      string
	Target    string
	Preview   string
	Diff      bool
	Required  bool
	// UserRequired marks operations for explicit user review in Default mode.
	UserRequired bool
}

type CommandApproval struct {
	MutationTargets []string `json:"-"`
	Directory       string
	Findings        []CommandFinding
}

type CommandFinding struct {
	Command          string
	Reasons, Targets []string
}

type LineChange struct {
	OldStartLine, OldEndLine, NewStartLine, NewEndLine int
	Removed                                            bool
}

type FileChange struct {
	Lines                     []LineChange `json:",omitempty"`
	Action, Path, Destination string
	BeforeDigest, AfterDigest string
}
type Result struct {
	// Skill is the already-read instruction result, retained only for this request.
	SkillFile *instruction.ReferenceRead `json:"-"`
	Skill     *instruction.Document      `json:"-"`
	Source    *source.Public             `json:"source,omitempty"`
	// Depart closes a cooperative session after its native result is durable.
	Depart bool `json:"-"`
	Images []media.Image
	// Original captures are committed on events, never in small result archives.
	Capture  json.RawMessage `json:"-"`
	Versions map[string]string
	Target   string
	Started  bool
	// StartedKnown distinguishes an observed non-start from an uncertain external effect.
	StartedKnown bool `json:"-"`
	Failure      *faults.Failure
	Process      *ProcessOutcome
	Content      json.RawMessage
	Summary      string
	Failed       bool
	Changes      []FileChange
}

type Execution interface {
	Approval() Approval
	Execute(context.Context, bool) (Result, error)
}

type Executor interface {
	Definitions() []Definition
	Prepare(context.Context, policy.Settings, Call) (Execution, error)
}

// CallArgumentValidator can reuse decoding during argument-only admission.
type CallArgumentValidator interface {
	ValidateCallArguments(Call, Definition) error
}

// BatchPlan bounds effect execution separately from temporary candidate preparation.
type BatchPlan struct {
	Count                  int
	PreparationConcurrency int
}
