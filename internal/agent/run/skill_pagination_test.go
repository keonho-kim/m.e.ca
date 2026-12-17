// Purpose: Exercise typed skill discovery, path loading and versioned reference pagination.
// Pattern: Runtime integration test using real local tools and scripted model decisions.
// Usage: go test ./internal/agent/run -run TestSkillDiscoveryAndReferencePaging.
// Related: internal/tools/local/catalog/skills.go, internal/tools/local/skills.go, internal/skills/resources.go.
package run

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	runrecord "github.com/keonho-kim/meca/internal/agent/record"
	"github.com/keonho-kim/meca/internal/tools/local"
)

func skillDeliveryTools(t *testing.T) (*local.Executor, string) {
	t.Helper()
	project, home := t.TempDir(), t.TempDir()
	tools, err := local.NewExecutor(project, home, filepath.Join(home, ".meca"), func(s string) string { return s }, local.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := tools.Close(); err != nil {
			t.Error(err)
		}
	})
	return tools, project
}

func TestSkillDiscoveryAndReferencePaging(t *testing.T) {
	tools, project := skillDeliveryTools(t)
	dir := filepath.Join(project, ".agents", "skills", "guide")
	if err := os.MkdirAll(filepath.Join(dir, "references"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("---\nname: guide\ndescription: Inspect reference guidance\n---\nRead references/guide.txt before work."), 0600); err != nil {
		t.Fatal(err)
	}
	const original = "First reference. Remaining guidance."
	if err := os.WriteFile(filepath.Join(dir, "references", "guide.txt"), []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	g := &generator{replies: []string{codeCall(`
		const page = await tools.list_skills();
		if (page.items[0].name !== "guide") throw Error("missing skill");
		const [doc, files] = await Promise.all([
			tools.load_skill(` + strconv.Quote(dir) + `), tools.list(),
			tools.write("note","saved"), tools.shell("printf checked")
		]);
		const path = "references/guide.txt";
		const first = await tools.read_skill_file(doc.id, path, {limit:8});
		const next = await tools.read_skill_file(doc.id, path, {offset:first.next_offset, revision:first.revision});
		if (first.next_offset !== 8 || next.next_offset || first.revision !== next.revision) throw Error("invalid page");
		return {doc, text:first.text! + next.text!, status:files.status};
	`), "done"}}
	r := fixture(g, &executor{}, &journal{})
	r.Tools, r.ProjectRoot = tools, project
	var reported bool
	result, err := r.Run(t.Context(), "Review the available reference guidance", func(e runrecord.Event) error {
		if e.Skill != nil {
			reported = true
			if strings.Contains(e.Text, "Read references/guide.txt before work.") {
				t.Fatal("instruction leaked into notification")
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if !reported || result.Status != runrecord.Answered || result.HadToolFailure || len(g.requests) != 2 {
		t.Fatal("incomplete skill workflow", result.Status)
	}
	report := latestCodeOutput(g.requests[1])
	if strings.Count(report, "Read references/guide.txt before work.") != 1 || !strings.Contains(report, original) {
		t.Fatal("skill or reference omitted or duplicated", report)
	}
	if data, err := os.ReadFile(filepath.Join(project, "note")); err != nil || string(data) != "saved" {
		t.Fatal("submitted write did not finish", err)
	}
}
