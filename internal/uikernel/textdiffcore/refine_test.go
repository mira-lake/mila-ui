package textdiffcore

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func verifyRefined(t *testing.T, a, b string) Result {
	t.Helper()
	base, err := Compare(a, b, true)
	if err != nil {
		t.Fatal(err)
	}
	r := RefineWordSegments(base.Segments)
	var old, next strings.Builder
	x, y := 0, 0
	for _, s := range r.Segments {
		if s.Text == "" || s.OldStart != x || s.NewStart != y {
			t.Fatalf("invalid refined segment: %+v", s)
		}
		if s.Kind != Insert {
			old.WriteString(s.Text)
			x += utf8.RuneCountInString(s.Text)
		}
		if s.Kind != Delete {
			next.WriteString(s.Text)
			y += utf8.RuneCountInString(s.Text)
		}
		if s.OldEnd != x || s.NewEnd != y {
			t.Fatalf("wrong refined offsets: %+v", s)
		}
	}
	if old.String() != a || next.String() != b {
		t.Fatalf("refined lost input: %q -> %q, segments=%+v", a, b, r)
	}
	return r
}

func TestRefineWordSegmentsPreservesPunctuationAndCollapsesSandwichedSpaces(t *testing.T) {
	// Appending a sentence keeps original sentence-ending punctuation unchanged.
	r := verifyRefined(t, "First sentence.", "First sentence. Second sentence.")
	if len(r.Segments) != 2 || r.Segments[0].Kind != Equal || r.Segments[0].Text != "First sentence." ||
		r.Segments[1].Kind != Insert || r.Segments[1].Text != " Second sentence." {
		t.Fatalf("unexpected sentence append refinement: %+v", r.Segments)
	}

	// Space-to-newline preserves the preceding word.
	r = verifyRefined(t, "alpha beta", "alpha\nbeta")
	if len(r.Segments) != 4 || r.Segments[0].Text != "alpha" || r.Segments[1].Kind != Delete || r.Segments[1].Text != " " ||
		r.Segments[2].Kind != Insert || r.Segments[2].Text != "\n" || r.Segments[3].Text != "beta" {
		t.Fatalf("unexpected whitespace-to-newline refinement: %+v", r.Segments)
	}

	// Multi-word rewrite does not fragment on a sandwiched horizontal space.
	r = verifyRefined(t, "We are really excited", "Starting next week")
	for _, s := range r.Segments {
		if s.Kind == Equal && strings.Trim(s.Text, " \t") == "" {
			t.Fatalf("refined word rewrite aligned only on horizontal space: %+v", r.Segments)
		}
	}
}
