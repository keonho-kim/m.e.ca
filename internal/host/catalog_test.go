// Purpose: Verify catalog readers cannot mutate registered model and tool contracts.
// Pattern: Public snapshot ownership tests.
// Usage: go test -race ./internal/host -run TestCatalog.
// Related: internal/host/catalog.go, internal/host/catalog_fixture_test.go.
package host

import (
	"sync"
	"testing"

	"github.com/keonho-kim/meca/internal/provider/connection"
)

func TestCatalogSnapshotsOwnNestedValues(t *testing.T) {
	r, c := catalogFixture(t)
	_, first := r.Catalog()
	first.Models[0].Info.Reasoning.Levels[0] = "changed"
	*first.Models[0].Info.Reasoning.DefaultOn = true
	*first.Models[0].Info.ThoughtSummary = false
	first.Tools[0].Parameters[0].Fields[0].Values[0] = "changed"
	first.Tools[0].Parameters[0].Fields[0].Name = "changed"
	_, next := r.Catalog()
	info := next.Models[0].Info
	if info.Reasoning.Levels[0] != "low" || *info.Reasoning.DefaultOn || !*info.ThoughtSummary || next.Tools[0].Parameters[0].Fields[0].Values[0] != "a" || next.Tools[0].Parameters[0].Fields[0].Name != "name" {
		t.Fatal("a reader changed the registered catalog")
	}
	ref := connection.ExternalRef{App: c.App, Version: c.Version, Ref: "chat-0"}
	_, model, err := r.Model(ref)
	if err != nil {
		t.Fatal(err)
	}
	model.Info.Reasoning.Levels[0] = "changed"
	*model.Info.ThoughtSummary = false
	selected, err := r.Selection(ref)
	if err != nil || selected.Details.Reasoning.Levels[0] != "low" || !*selected.Details.ThoughtSummary {
		t.Fatal("a model lookup changed a later selection", selected, err)
	}
}

func TestCatalogReadersRemainIsolatedDuringReplacement(t *testing.T) {
	r, c := catalogFixture(t)
	var readers sync.WaitGroup
	for range 4 {
		readers.Go(func() {
			for range 32 {
				_, value := r.Catalog()
				if len(value.Models) > 0 {
					value.Models[0].Info.Reasoning.Levels[0] = "reader-owned"
				}
			}
		})
	}
	_, err := r.Register(Registration{Protocol: Protocol, App: c.App, Version: "v2", Replace: c.ID})
	readers.Wait()
	if err != nil || r.Current(c.ID) {
		t.Fatal("replacement retained the previous connection", err)
	}
	r.Close()
	current, value := r.Catalog()
	if current.ID != "" || len(value.Models) != 0 || len(value.Tools) != 0 || r.Current("") {
		t.Fatal("closed registry retained its catalog")
	}
}
