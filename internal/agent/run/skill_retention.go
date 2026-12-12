// Purpose: Retain only current skill and reference versions under one request byte limit.
// Pattern: Request-owned instruction evidence index.
// Usage: Explicit reads and successful native reads update this index after persistence.
// Related: internal/agent/run/skills.go, internal/agent/context/skill_reads.go.
package run

import (
	"path/filepath"
	"strconv"
	"strings"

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

func (s *execution) checkInstruction(key, discardPrefix string, message modelapi.Message) error {
	bytes := s.context.skillReadBytes + message.ContextBytes()
	for i, old := range s.context.skillReadKeys {
		if old == key || discardPrefix != "" && strings.HasPrefix(old, discardPrefix) {
			bytes -= s.context.skillReads[i].ContextBytes()
		}
	}
	if bytes > maxSkillReadBytes {
		return faults.New(diagcatalog.ResourceExhausted, diagcatalog.SkillsInstructionBudget)
	}
	return nil
}

func (s *execution) checkSkillResult(call toolapi.Call, result toolapi.Result) error {
	if result.Skill == nil && result.SkillFile == nil {
		return nil
	}
	message := modelapi.Message{Content: s.runner.Redact(string(result.Content)), ToolCallID: call.ID, ToolName: call.Name}
	if result.Skill != nil {
		return s.checkInstruction("skill:"+result.Skill.ID, "", message)
	}
	if read := result.SkillFile; read != nil {
		base, discard := referenceKey(*read), ""
		if old := s.context.skillFileVersions[base]; old != "" && old != read.Revision {
			discard = base
		}
		return s.checkInstruction(base+strconv.FormatInt(read.Offset, 10), discard, message)
	}
	return nil
}

func (s *execution) retainInstruction(key, revision string, message modelapi.Message) error {
	if s.context.skillReadIndex == nil {
		s.context.skillReadIndex = make(map[string]int)
		s.context.skillReadRevisions = make(map[string]string)
	}
	previous := 0
	if index, ok := s.context.skillReadIndex[key]; ok {
		previous = s.context.skillReads[index].ContextBytes()
	}
	if s.context.skillReadBytes-previous+message.ContextBytes() > maxSkillReadBytes {
		return faults.New(diagcatalog.ResourceExhausted, diagcatalog.SkillsInstructionBudget)
	}
	s.context.skillReadBytes += message.ContextBytes() - previous
	s.context.skillReadRevisions[key] = revision
	if index, ok := s.context.skillReadIndex[key]; ok {
		s.context.skillReads[index] = message
		return nil
	}
	s.context.skillReadIndex[key] = len(s.context.skillReads)
	s.context.skillReadKeys = append(s.context.skillReadKeys, key)
	s.context.skillReads = append(s.context.skillReads, message)
	return nil
}

func (s *execution) retainSkillRead(doc instruction.Document, message modelapi.Message) error {
	return s.retainInstruction("skill:"+doc.ID, doc.Revision, message)
}

func (s *execution) retainSkillReference(read instruction.ReferenceRead, message modelapi.Message) error {
	base := referenceKey(read)
	if s.context.skillFileVersions == nil {
		s.context.skillFileVersions = make(map[string]string)
	}
	if previous := s.context.skillFileVersions[base]; previous != "" && previous != read.Revision {
		s.forgetInstructions(base)
	}
	s.context.skillFileVersions[base] = read.Revision
	return s.retainInstruction(base+strconv.FormatInt(read.Offset, 10), read.Revision, message)
}

func (s *execution) forgetInstructions(prefix string) {
	old, keys := s.context.skillReads, s.context.skillReadKeys
	kept, keptKeys := old[:0], keys[:0]
	for i, key := range keys {
		if strings.HasPrefix(key, prefix) {
			s.context.skillReadBytes -= old[i].ContextBytes()
			delete(s.context.skillReadIndex, key)
			delete(s.context.skillReadRevisions, key)
			continue
		}
		s.context.skillReadIndex[key] = len(kept)
		kept = append(kept, old[i])
		keptKeys = append(keptKeys, key)
	}
	clear(old[len(kept):])
	clear(keys[len(keptKeys):])
	s.context.skillReads, s.context.skillReadKeys = kept, keptKeys
}
