// Purpose: Dispatch skill discovery and reads while preserving instruction provenance.
// Pattern: Tool adapter over a scoped skill reader.
// Usage: Local preparation binds the allowed root and shared decoder budget.
// Related: internal/tools/local/skills.go, internal/tools/vision/image.go, internal/skills/reader.go.
package skilltool

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	toolapi "github.com/keonho-kim/meca/internal/agent/tool"
	"github.com/keonho-kim/meca/internal/skills"
	"github.com/keonho-kim/meca/internal/skills/instruction"
	"github.com/keonho-kim/meca/internal/tools/local/catalog"
	"github.com/keonho-kim/meca/internal/tools/vision"
)

func Execute(ctx context.Context, reader *skills.Reader, spec catalog.Specification, input catalog.Arguments, images chan struct{}, visionEnabled bool) (result toolapi.Result, resultErr error) {
	var value any
	var err error
	switch spec.Name {
	case "list_skills":
		limit := 32
		if input.Limit != nil {
			limit = *input.Limit
		}
		value, err = reader.List(ctx, input.Cursor, limit)
	case "load_skill":
		var doc instruction.Document
		doc, err = reader.Load(ctx, instruction.Selector{ID: input.SkillID, Path: input.Path}, false)
		if err == nil {
			selected := reader.ForTopic(ctx, doc, input.Topic)
			if err := ctx.Err(); err != nil {
				return toolapi.Result{}, err
			}
			encoded, encodeErr := json.Marshal(selected)
			result := toolapi.Result{Content: encoded, Summary: "Read skill " + doc.Name, Skill: &doc}
			if ref := selected.Reference; ref != nil {
				result.SkillFile = &instruction.ReferenceRead{ID: doc.ID, Path: ref.Path, Revision: ref.Revision, Complete: true}
			}
			return result, encodeErr
		}
	case "read_skill_file":
		limit, offset := skills.MaxResourceBytes, 0
		if input.Limit != nil {
			limit = *input.Limit
		}
		if input.Offset != nil {
			offset = *input.Offset
		}
		file, openErr := reader.OpenFile(ctx, input.SkillID, input.Path)
		if openErr != nil {
			return toolapi.Result{}, openErr
		}
		defer func() { resultErr = errors.Join(resultErr, file.Close()) }()
		resource, readErr := file.ReadPage(ctx, int64(offset), limit, input.Revision)
		value, err = resource, readErr
		if err == nil && !resource.Binary {
			encoded, encodeErr := json.Marshal(resource)
			return toolapi.Result{Content: encoded, Summary: spec.Label, SkillFile: &instruction.ReferenceRead{ID: file.ID, Path: input.Path, Revision: resource.Revision, Offset: resource.Offset, Complete: resource.Offset == 0 && resource.NextOffset == 0}}, encodeErr
		}
		if err == nil && resource.Binary && strings.HasPrefix(resource.MediaType, "image/") && offset == 0 && visionEnabled {
			return vision.Skill(ctx, images, file, "skill:"+input.SkillID+"/"+input.Path)
		}
	}
	if err != nil {
		return toolapi.Result{}, err
	}
	encoded, err := json.Marshal(value)
	return toolapi.Result{Content: encoded, Summary: spec.Label}, err
}
