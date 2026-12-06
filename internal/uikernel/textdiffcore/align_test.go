package textdiffcore

import (
	"strings"
	"testing"
)

func TestAlignIgnoreWhitespace(t *testing.T) {
	t.Run("trivial passthrough", func(t *testing.T) {
		for _, pair := range [][2]string{
			{"", ""},
			{"", "new\n"},
			{"old\n", ""},
			{"same\nline\n", "same\nline\n"},
		} {
			gotOld, gotNew := AlignIgnoreWhitespace(pair[0], pair[1])
			if gotOld != pair[0] || gotNew != pair[1] {
				t.Errorf("AlignIgnoreWhitespace(%q, %q) = (%q, %q)", pair[0], pair[1], gotOld, gotNew)
			}
		}
	})

	t.Run("indentation and horizontal whitespace collapse", func(t *testing.T) {
		oldText := "  func\tfoo(a  int) {\r\n    return   a\n  }\n"
		newText := "func foo(a int) {\n\treturn a\n}\n"
		gotOld, gotNew := AlignIgnoreWhitespace(oldText, newText)
		if gotNew != newText {
			t.Fatalf("newText mutated: got %q, want %q", gotNew, newText)
		}
		if gotOld != newText {
			t.Fatalf("alignedOld = %q, want %q", gotOld, newText)
		}
	})

	t.Run("lookahead across inserted line", func(t *testing.T) {
		oldText := "  alpha := 1\n  beta := 2\n"
		newText := "alpha := 1\ninserted := 99\n\tbeta := 2\n"
		gotOld, gotNew := AlignIgnoreWhitespace(oldText, newText)
		wantOld := "alpha := 1\n\tbeta := 2\n"
		if gotOld != wantOld || gotNew != newText {
			t.Fatalf("got (%q, %q), want (%q, %q)", gotOld, gotNew, wantOld, newText)
		}
	})

	t.Run("preserves non-whitespace changes", func(t *testing.T) {
		oldText := "  alpha := 1\n  beta := 2\n"
		newText := "alpha := 1\nbeta := 3\n"
		gotOld, gotNew := AlignIgnoreWhitespace(oldText, newText)
		wantOld := "alpha := 1\n  beta := 2\n"
		if gotOld != wantOld || gotNew != newText {
			t.Fatalf("got (%q, %q), want (%q, %q)", gotOld, gotNew, wantOld, newText)
		}
	})

	t.Run("preserves newline between matched non-final old line and unterminated new line", func(t *testing.T) {
		oldText := "  first\n  removed\n"
		newText := "first"
		gotOld, gotNew := AlignIgnoreWhitespace(oldText, newText)
		wantOld := "first\n  removed\n"
		if gotOld != wantOld || gotNew != newText {
			t.Fatalf("got (%q, %q), want (%q, %q)", gotOld, gotNew, wantOld, newText)
		}
	})

	t.Run("large input lockstep fallback stays linear", func(t *testing.T) {
		n := alignMaxLookaheadLines + 5
		var oldB, newB, wantOldB strings.Builder
		// Out-of-lockstep prefix where bounded lookahead WOULD match "alpha 1"
		// across the inserted line and "beta 2" one line later, while linear
		// lockstep MUST preserve all three mismatched old lines verbatim.
		oldPrefix := []string{"  alpha  1\n", "  beta  2\n", "  gamma  3\n"}
		newPrefix := []string{"inserted := 99\n", "\talpha 1\n", "\tbeta 2\n"}
		for i := range oldPrefix {
			oldB.WriteString(oldPrefix[i])
			newB.WriteString(newPrefix[i])
			wantOldB.WriteString(oldPrefix[i])
		}
		for range n - len(oldPrefix) {
			oldB.WriteString("  item  value\n")
			newB.WriteString("\titem value\n")
			wantOldB.WriteString("\titem value\n")
		}
		gotOld, gotNew := AlignIgnoreWhitespace(oldB.String(), newB.String())
		if gotNew != newB.String() {
			t.Fatal("large lockstep fallback mutated newText")
		}
		if gotOld != wantOldB.String() {
			t.Fatalf("large input did not use linear lockstep fallback: prefix got %q, want %q",
				gotOld[:min(len(gotOld), 48)], wantOldB.String()[:min(len(wantOldB.String()), 48)])
		}
	})
}
