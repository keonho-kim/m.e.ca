// Purpose: Verify display resource accounting and release of retained text.
// Pattern: Feature-level behavior tests.
// Usage: go test ./internal/tui/viewport.
// Related: internal/tui/viewport/window.go, internal/tui/viewport/block_layout.go, internal/tui/viewport/viewport.go.
package viewport

import (
	"fmt"
	"runtime"
	"strings"
	"testing"
	"unsafe"
	"weak"
)

func TestDisplayResources(t *testing.T) {
	var view View
	var transcript Transcript
	var blocks []weak.Pointer[Block]
	var sources []weak.Pointer[byte]
	runtime.GC()
	var before, loaded, after runtime.MemStats
	runtime.ReadMemStats(&before)
	for cycle := range 12 {
		view = View{Follow: true}
		for n := range 300 {
			view.AppendBlock(Block{Text: fmt.Sprintf("## %d %d\n\n%s", cycle, n, strings.Repeat("**body** text.\n\n", 100)), Markdown: true})
		}
		transcript.Prepare(80, &view, nil)
		rows := transcript.Window(max(0, transcript.Count()-30), 30)
		if len(rows) != 30 {
			t.Fatal(len(rows))
		}
		retained := 0
		for i := range view.Blocks {
			if view.Blocks[i].layout.parsed != nil {
				retained++
			}
		}
		blocks = append(blocks, weak.Make(&view.Blocks[0]))
		sources = append(sources, weak.Make(unsafe.StringData(view.Blocks[len(view.Blocks)-1].Text)))
		if retained > 2 {
			t.Fatalf("%d offscreen parsed blocks retained", retained)
		}
	}
	runtime.GC()
	runtime.ReadMemStats(&loaded)
	runtime.KeepAlive(view)
	runtime.KeepAlive(transcript)
	view = View{}
	transcript = Transcript{}
	runtime.GC()
	runtime.ReadMemStats(&after)
	for cycle := range blocks {
		if blocks[cycle].Value() != nil || sources[cycle].Value() != nil {
			t.Fatalf("released transcript %d still owns blocks or source text", cycle)
		}
	}
	t.Logf("heap before=%d loaded=%d released=%d", before.HeapAlloc, loaded.HeapAlloc, after.HeapAlloc)
	if after.HeapAlloc > before.HeapAlloc+16*1024*1024 {
		t.Fatal("released transcripts retained more than 16MiB")
	}
}

func TestTrimReleasesText(t *testing.T) {
	v := View{Blocks: make([]Block, 1001), Follow: true}
	for i := range v.Blocks {
		v.Blocks[i] = Block{ID: i, Text: "held text"}
	}
	v.bound(true)
	retained := v.Blocks[:cap(v.Blocks)]
	for _, b := range retained[len(v.Blocks):] {
		if b.Text != "" {
			t.Fatal("removed output still retains text")
		}
	}
}
