// Purpose: Identify pending files in team read results.
// Pattern: Team-specific tool projection.
// Usage: localOperation adds a work number to a missing file.
// Related: internal/tools/team/local.go, internal/agent/team/wait_target.go.
package team

import (
	"bytes"
	"encoding/json"

	"github.com/keonho-kim/meca/internal/agent/tool"
)

func (e *Executor) annotateRead(result *tool.Result) error {
	if !bytes.Contains(result.Content, []byte(`"status":"missing"`)) {
		return nil
	}
	var body map[string]any
	if err := json.Unmarshal(result.Content, &body); err != nil {
		return err
	}
	path, ok := body["path"].(string)
	if !ok || body["status"] != "missing" {
		return nil
	}
	paths, err := e.canonicalPaths([]string{path}, false)
	if err != nil {
		return nil
	}
	member, ref := e.Peer.PendingFile(paths[0])
	if member == "" {
		return nil
	}
	body["status"], body["owner"], body["work_ref"] = "pending", member, ref
	result.Summary = "File pending"
	content, err := json.Marshal(body)
	if err == nil {
		result.Content = content
	}
	return err
}
