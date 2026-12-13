// Purpose: Verify portable skill discovery, explicit reads and confined reference access.
// Pattern: Filesystem contract tests.
// Usage: go test ./internal/skills.
// Related: internal/skills/reader.go, internal/skills/catalog.go, internal/skills/format.go.
package skills

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/keonho-kim/meca/internal/redaction"
	"github.com/keonho-kim/meca/internal/skills/instruction"
)

func skillFixture(t *testing.T) (*Reader, string, string) {
	t.Helper()
	project, home := t.TempDir(), t.TempDir()
	return New(project, home, Options{Redact: func(s string) string { return strings.ReplaceAll(s, "secret-value", "[redacted]") }, Check: func(string) error { return nil }}), project, home
}

func writeSkill(t *testing.T, root, name, description, body string) string {
	t.Helper()
	dir := filepath.Join(root, name)
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("---\nname: "+name+"\ndescription: "+description+"\n---\n"+body), 0600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestDiscoveryPriorityAndPortableReads(t *testing.T) {
	r, project, home := skillFixture(t)
	for _, root := range []string{filepath.Join(project, ".agents/skills"), filepath.Join(home, ".meca/skills"), filepath.Join(home, ".agents/skills")} {
		writeSkill(t, root, "review", "Review source", root+" secret-value")
	}
	page, err := r.List(context.Background(), "", 32)
	if err != nil || len(page.Items) != 3 {
		t.Fatalf("page=%+v err=%v", page, err)
	}
	doc, err := r.Load(context.Background(), instruction.Selector{ID: "review"}, true)
	if err != nil || doc.Source != "project" || strings.Contains(doc.Body, "secret-value") {
		t.Fatalf("doc=%+v err=%v", doc, err)
	}
	global, err := r.Load(context.Background(), instruction.Selector{ID: "meca:review"}, false)
	if err != nil || global.Source != "meca" || global.Revision == "" {
		t.Fatalf("doc=%+v err=%v", global, err)
	}
}

func TestInvalidSkillDoesNotHideValidSkills(t *testing.T) {
	r, project, _ := skillFixture(t)
	root := filepath.Join(project, ".agents/skills")
	writeSkill(t, root, "good", "Good skill", "Instructions")
	bad := writeSkill(t, root, "bad", "Bad skill", "Instructions")
	if err := os.WriteFile(filepath.Join(bad, "SKILL.md"), []byte("---\nname: bad\nname: bad\ndescription: duplicate\n---\nbody"), 0600); err != nil {
		t.Fatal(err)
	}
	page, err := r.List(context.Background(), "", 32)
	if err != nil || len(page.Items) != 1 || len(page.Diagnostics) != 1 {
		t.Fatalf("page=%+v err=%v", page, err)
	}
	if _, err := r.Load(context.Background(), instruction.Selector{ID: "project:bad"}, true); err == nil {
		t.Fatal("invalid explicitly selected skill accepted")
	}
}

func TestReferencesRejectEscapeAndRemainBounded(t *testing.T) {
	r, project, _ := skillFixture(t)
	dir := writeSkill(t, filepath.Join(project, ".agents/skills"), "read", "Read docs", "Use references")
	if err := os.WriteFile(filepath.Join(dir, "note.txt"), []byte(strings.Repeat("x", MaxResourceBytes+5)), 0600); err != nil {
		t.Fatal(err)
	}
	page, err := r.ReadFile(context.Background(), "project:read", "note.txt", 0, MaxResourceBytes, "")
	if err != nil || len(page.Text) != MaxResourceBytes || page.NextOffset != MaxResourceBytes {
		t.Fatalf("page=%+v err=%v", page, err)
	}
	outside := filepath.Join(t.TempDir(), "private.txt")
	if err := os.WriteFile(outside, []byte("never disclose"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "escape")); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"../SKILL.md", "escape", outside} {
		if _, err := r.ReadFile(context.Background(), "project:read", path, 0, 100, ""); err == nil {
			t.Fatalf("accepted %q", path)
		}
	}
}

func TestManualOnlyAndSelectorValidation(t *testing.T) {
	r, project, _ := skillFixture(t)
	dir := writeSkill(t, filepath.Join(project, ".agents/skills"), "manual", "Manual only", "Instructions")
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("---\nname: manual\ndescription: Manual only\ndisable-model-invocation: true\n---\nInstructions"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Load(context.Background(), instruction.Selector{ID: "manual"}, false); err == nil {
		t.Fatal("implicit manual-only load accepted")
	}
	if _, err := r.Load(context.Background(), instruction.Selector{Path: dir}, true); err != nil {
		t.Fatal(err)
	}
	for _, s := range []instruction.Selector{{}, {ID: "manual", Path: dir}, {ID: "project:../manual"}} {
		if _, err := r.Load(context.Background(), s, true); err == nil {
			t.Fatalf("accepted %+v", s)
		}
	}
}

func TestPathLoadedReferencesAndCanceledEmptyCatalog(t *testing.T) {
	r, _, _ := skillFixture(t)
	dir := writeSkill(t, t.TempDir(), "outside", "External instructions", "Use reference.txt")
	if err := os.WriteFile(filepath.Join(dir, "reference.txt"), []byte("external-reference"), 0600); err != nil {
		t.Fatal(err)
	}
	doc, err := r.Load(context.Background(), instruction.Selector{Path: dir}, true)
	if err != nil {
		t.Fatal(err)
	}
	file, err := r.ReadFile(context.Background(), doc.ID, "reference.txt", 0, 100, "")
	if err != nil || file.Text != "external-reference" {
		t.Fatal(file, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := r.List(ctx, "", 32); err == nil {
		t.Fatal("canceled empty discovery returned success")
	}
}

func TestDiscoveryDeduplicatesDirectoriesButPreservesResourceBases(t *testing.T) {
	r, project, home := skillFixture(t)
	projectRoot, globalRoot := filepath.Join(project, ".agents/skills"), filepath.Join(home, ".meca/skills")
	dir := writeSkill(t, projectRoot, "same", "Same description", "Same body")
	writeSkill(t, globalRoot, "same", "Same description", "Same body")
	if err := os.Symlink(dir, filepath.Join(globalRoot, "alias")); err != nil {
		t.Fatal(err)
	}
	page, err := r.List(context.Background(), "", 32)
	if err != nil || len(page.Items) != 2 {
		t.Fatalf("items=%+v err=%v", page.Items, err)
	}
}

func TestReferencePageRedactsCredentialsAcrossBothEdges(t *testing.T) {
	_, project, home := skillFixture(t)
	var registry redaction.Registry
	if err := registry.Remember("credential-canary"); err != nil {
		t.Fatal(err)
	}
	r := New(project, home, Options{Redact: registry.Redact, RedactRange: registry.RedactRange, Check: func(string) error { return nil }})
	dir := writeSkill(t, filepath.Join(project, ".agents/skills"), "pages", "Paged reference", "Read note.txt")
	if err := os.WriteFile(filepath.Join(dir, "note.txt"), []byte("AAAAAAcredential-canaryBBBB"), 0600); err != nil {
		t.Fatal(err)
	}
	revision := ""
	for offset := int64(0); ; {
		page, err := r.ReadFile(context.Background(), "project:pages", "note.txt", offset, 10, revision)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(page.Text, "cred") || strings.Contains(page.Text, "canary") {
			t.Fatalf("credential page leaked: %q", page.Text)
		}
		revision = page.Revision
		if page.NextOffset == 0 {
			break
		}
		if page.NextOffset <= offset {
			t.Fatal("page did not advance")
		}
		offset = page.NextOffset
	}
}

func TestModelCatalogPrioritizesProjectMetadataAndRefreshes(t *testing.T) {
	r, project, home := skillFixture(t)
	root := filepath.Join(project, ".agents/skills")
	manual := writeSkill(t, root, "manual", "private description", "private instructions")
	if err := os.WriteFile(filepath.Join(manual, "SKILL.md"), []byte("---\nname: manual\ndescription: private description\ndisable-model-invocation: true\n---\nprivate instructions"), 0600); err != nil {
		t.Fatal(err)
	}
	writeSkill(t, root, "review", "Inspect secret-value", "body-only-marker")
	writeSkill(t, filepath.Join(home, ".meca/skills"), "review", "Global review", "other body")
	preview := r.ModelCatalog(t.Context())
	first, second := strings.Index(preview, "project:review"), strings.Index(preview, "meca:review")
	if first < 0 || second <= first || !strings.Contains(preview, "Inspect [redacted]") ||
		strings.Contains(preview, "secret-value") || strings.Contains(preview, "body-only-marker") || strings.Contains(preview, "private") || strings.Contains(preview, "project:manual") {
		t.Fatal(preview)
	}
	for _, name := range []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j"} {
		writeSkill(t, root, name, strings.Repeat("업무", 120), "secret body")
	}
	preview = r.ModelCatalog(t.Context())
	if len(preview) > modelCatalogBytes || !strings.Contains(preview, "project:a") || strings.Contains(preview, "project:j") || strings.Contains(preview, "meca:review") {
		t.Fatal("new project guidance must fit the bounded preview", preview)
	}
	page, err := r.List(t.Context(), "", 32)
	if err != nil || len(page.Items) != 13 {
		t.Fatal("full catalog unavailable after preview", err, len(page.Items))
	}
}

func TestTopicChoosesOneAuthorizedGuideOrReturnsCandidates(t *testing.T) {
	reader, project, home := skillFixture(t)
	base := filepath.Join(home, ".meca", "skills")
	skill := writeSkill(t, base, "backend", "Engineering", "Guide")
	for name, body := range map[string]string{
		"architecture/scripts/terms.txt": "delivery deliveries\n",
		"backend/references/queue.md":    "# Queue delivery\n<!-- uses: work -->\n\nsecret-value",
		"backend/references/mail.md":     "# Mail delivery\n\nExample",
	} {
		path := filepath.Join(base, name)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	load := func(id string) instruction.Document {
		doc, err := reader.Load(t.Context(), instruction.Selector{ID: id}, false)
		if err != nil {
			t.Fatal(err)
		}
		return doc
	}
	doc := load("meca:backend")
	single := reader.ForTopic(t.Context(), doc, "queue deliveries")
	if single.Reference == nil || single.Reference.Path != "references/queue.md" || single.Reference.Revision == "" || single.Reference.Text != "# Queue delivery\n\n[redacted]" {
		t.Fatalf("unexpected attachment: %+v", single.Reference)
	}
	both := reader.ForTopic(t.Context(), doc, "delivery")
	if both.Reference != nil || len(both.Candidates) != 2 {
		t.Fatal("ambiguous topic must stay selectable", both)
	}
	if err := os.WriteFile(filepath.Join(skill, "references/queue.md"), []byte("# Queue delivery\n"+strings.Repeat("x", 9000)), 0600); err != nil {
		t.Fatal(err)
	}
	if large := reader.ForTopic(t.Context(), doc, "queue"); large.Reference != nil || len(large.Candidates) != 1 {
		t.Fatal("partial guide attached", large.Candidates)
	}
	writeSkill(t, filepath.Join(project, ".agents", "skills"), "backend", "Project", "Custom")
	if selection := reader.ForTopic(t.Context(), load("backend"), "mail"); selection.Reference != nil || len(selection.Candidates) != 0 {
		t.Fatal("project skill crossed sources")
	}
}
