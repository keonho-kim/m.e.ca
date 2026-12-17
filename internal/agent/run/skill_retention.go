// Purpose: Retain only current skill and reference versions under one request byte limit.
// Pattern: Request-owned instruction evidence index.
// Usage: Explicit reads and successful native reads update this index after persistence.
// Related: internal/agent/run/skills.go, internal/agent/context/skill_reads.go.
package run

import (
	"encoding/json"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/keonho-kim/meca/internal/agent/media"
	modelapi "github.com/keonho-kim/meca/internal/agent/model"
	toolapi "github.com/keonho-kim/meca/internal/agent/tool"
	diagcatalog "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	faults "github.com/keonho-kim/meca/internal/diagnostics/fault"
	"github.com/keonho-kim/meca/internal/skills/instruction"
)

const maxSkillReadBytes = 8 << 20

func (s *execution) allowExplicitSkill(id string) {
	for _, existing := range s.context.explicitSkills {
		if existing == id {
			return
		}
	}
	s.context.explicitSkills = append(s.context.explicitSkills, id)
}

func referenceKey(read instruction.ReferenceRead) string {
	return "file:" + read.ID + "\x00" + filepath.Clean(read.Path) + "\x00"
}

type retainedSkills struct {
	messages []modelapi.Message
	keys     []string
	index    map[string]retainedPosition
	files    map[string]string
	bytes    int
}

type retainedPosition struct {
	at       int
	revision string
	complete bool
}

func (g *retainedSkills) afterReplacement(key, discard string, m modelapi.Message) int {
	size := g.bytes + m.ContextBytes()
	if discard == "" {
		if old, ok := g.index[key]; ok {
			size -= g.messages[old.at].ContextBytes()
		}
		return size
	}
	for i, old := range g.keys {
		if strings.HasPrefix(old, discard) {
			size -= g.messages[i].ContextBytes()
		}
	}
	return size
}

func (s *execution) checkInstruction(key, discard string, m modelapi.Message) error {
	if s.context.guidance.afterReplacement(key, discard, m) > maxSkillReadBytes {
		return faults.New(diagcatalog.ResourceExhausted, diagcatalog.SkillsInstructionBudget)
	}
	return nil
}

// Check all inputs for this decision before publishing any new result.
// A repeated skill can share a retained revision but still costs wire bytes.
func (s *execution) checkModelInput(call toolapi.Call, result *toolapi.Result) error {
	if s.code != nil && len(result.Images) > 0 {
		if err := media.CheckInput(append(s.code.images, result.Images...)); err != nil {
			return err
		}
	}
	if result.Skill == nil && result.SkillFile == nil {
		return nil
	}
	remaining := maxSkillReadBytes
	if s.code != nil {
		remaining -= s.code.skillBytes
	}
	g := &s.context.guidance
	m := modelapi.Message{Content: s.runner.Redact(string(result.Content)), ToolCallID: call.ID, ToolName: call.Name}
	if doc := result.Skill; doc != nil {
		if ref := result.SkillFile; ref != nil {
			old := g.index[referenceKey(*ref)+"0"]
			if old.complete && old.revision == ref.Revision || g.bytes+2*m.ContextBytes() > maxSkillReadBytes || len(m.Content) > remaining {
				body, err := json.Marshal(doc)
				if err != nil {
					return err
				}
				result.Content, result.SkillFile = body, nil
				m.Content = s.runner.Redact(string(body))
			}
		}
	}
	if len(m.Content) > remaining {
		return faults.New(diagcatalog.ResourceExhausted, diagcatalog.SkillsInstructionBudget)
	}
	if result.Skill != nil {
		return s.checkInstruction("skill:"+result.Skill.ID, "", m)
	}
	read := result.SkillFile
	base, discard := referenceKey(*read), ""
	if old := g.files[base]; old != "" && old != read.Revision {
		discard = base
	}
	return s.checkInstruction(base+strconv.FormatInt(read.Offset, 10), discard, m)
}

func (s *execution) retainInstruction(key, revision string, m modelapi.Message) error {
	g := &s.context.guidance
	size := g.afterReplacement(key, "", m)
	if size > maxSkillReadBytes {
		return faults.New(diagcatalog.ResourceExhausted, diagcatalog.SkillsInstructionBudget)
	}
	if g.index == nil {
		g.index = make(map[string]retainedPosition)
	}
	g.bytes = size
	at := len(g.messages)
	if old, ok := g.index[key]; ok {
		at = old.at
		g.messages[at] = m
	} else {
		g.keys = append(g.keys, key)
		g.messages = append(g.messages, m)
	}
	g.index[key] = retainedPosition{at: at, revision: revision}
	return nil
}

func (s *execution) retainSkillRead(doc instruction.Document, m modelapi.Message) error {
	return s.retainInstruction("skill:"+doc.ID, doc.Revision, m)
}

func (s *execution) retainSkillReference(read instruction.ReferenceRead, m modelapi.Message) error {
	g := &s.context.guidance
	base := referenceKey(read)
	if g.files == nil {
		g.files = make(map[string]string)
	}
	if prev := g.files[base]; prev != "" && prev != read.Revision {
		g.forget(base)
	}
	g.files[base] = read.Revision
	key := base + strconv.FormatInt(read.Offset, 10)
	if err := s.retainInstruction(key, read.Revision, m); err != nil {
		return err
	}
	pos := g.index[key]
	pos.complete = read.Complete
	g.index[key] = pos
	return nil
}

func (g *retainedSkills) forget(prefix string) {
	kept := 0
	for i, key := range g.keys {
		if strings.HasPrefix(key, prefix) {
			g.bytes -= g.messages[i].ContextBytes()
			delete(g.index, key)
			continue
		}
		entry := g.index[key]
		entry.at = kept
		g.index[key] = entry
		g.keys[kept], g.messages[kept] = key, g.messages[i]
		kept++
	}
	clear(g.keys[kept:])
	clear(g.messages[kept:])
	g.keys, g.messages = g.keys[:kept], g.messages[:kept]
}
