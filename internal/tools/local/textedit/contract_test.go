// Purpose: Verify source matching, disjoint ranges and newline preservation.
// Pattern: Feature-level behavior tests.
// Usage: go test ./internal/tools/local/textedit.
// Related: internal/tools/local/textedit/edit.go, internal/tools/local/textedit/ranges.go.
package textedit

import (
	"testing"

	faults "github.com/keonho-kim/meca/internal/diagnostics/fault"
)

func TestAmbiguousAndMissingSourceReturnSpecificFailures(t *testing.T) {
	for _, tc := range []struct{ source, old, code string }{
		{"aaaa", "aa", "ambiguous_text"},
		{"current", "previous", "text_not_found"},
	} {
		after, _, err := ReplaceMany("/source", []byte(tc.source), []Edit{{tc.old, "new"}}, "preserve")
		if err == nil || faults.FailureOf(err).Code != tc.code || after != nil {
			t.Fatalf("%+v: result=%q err=%v", tc, after, err)
		}
	}
}

func TestCRLFAndFinalNewlineRemainPreserved(t *testing.T) {
	after, _, err := ReplaceMany("/source", []byte("a\r\nb\r\n"), []Edit{{"b\r\n", "B\nC"}}, "preserve")
	if err != nil || string(after) != "a\r\nB\r\nC\r\n" {
		t.Fatalf("result=%q err=%v", after, err)
	}
	after, _, err = ReplaceMany("/source", []byte("abc"), []Edit{{"b", ""}}, "preserve")
	if err != nil || string(after) != "ac" {
		t.Fatalf("result=%q err=%v", after, err)
	}
}

func TestDisjointEditsUseOneOriginalAndReportShiftedLines(t *testing.T) {
	before := "a\nb\nc\nd\ne\n"
	edits := []Edit{{"d\n", "D\n"}, {"b\n", "B1\nB2\n"}}
	after, spans, err := ReplaceMany("/a", []byte(before), edits, "preserve")
	if err != nil || string(after) != "a\nB1\nB2\nc\nD\ne\n" || spans[0].NewStartLine != 5 || spans[1].NewEndLine != 3 {
		t.Fatalf("%q %+v %v", after, spans, err)
	}
	edits[0] = Edit{"b\nc\n", "x\n"}
	if after, _, err := ReplaceMany("/a", []byte(before), edits, "preserve"); err == nil || after != nil {
		t.Fatal("overlap returned a partial change")
	}
	edits[0] = Edit{"d\n", "D\n"}
	if after, _, err := ReplaceMany("/a", []byte("a\nb\nc\nDIFFERENT\ne\n"), edits, "preserve"); err == nil || after != nil {
		t.Fatal("stale range returned a partial change")
	}
}

func TestLiteralJoiningKeepsFinalLinePositions(t *testing.T) {
	before := "a\nb\nc\nd\n"
	after, spans, err := ReplaceMany("/a", []byte(before), []Edit{{"a\n", "A"}, {"c\n", "C"}}, "literal")
	if err != nil || string(after) != "Ab\nCd\n" || spans[0].NewEndLine != 1 || spans[1].NewStartLine != 2 {
		t.Fatalf("%q %+v %v", after, spans, err)
	}
}
