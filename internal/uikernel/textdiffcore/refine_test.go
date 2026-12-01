package textdiffcore

import (
	"fmt"
	"slices"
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

func sandwichedChanges(groups int) []Segment {
	pieces := make([]Segment, 0, 3*groups-1)
	for i := range groups {
		if i > 0 {
			pieces = append(pieces, Segment{Kind: Equal, Text: " \t"})
		}
		pieces = append(pieces, Segment{Kind: Delete, Text: "甲"}, Segment{Kind: Insert, Text: "乙"})
	}
	return pieces
}

func TestRefinementCoalescesLongRuns(t *testing.T) {
	const groups = 400
	a := strings.Repeat("甲 \t", groups-1) + "甲"
	b := strings.Repeat("乙 \t", groups-1) + "乙"
	pieces := collapseSandwichedSpace(sandwichedChanges(groups))
	assignRuneRanges(pieces)
	const runes = 3*groups - 2
	want := []Segment{{Kind: Delete, Text: a, OldEnd: runes}, {Kind: Insert, Text: b, OldStart: runes, OldEnd: runes, NewEnd: runes}}
	if !slices.Equal(pieces, want) {
		t.Fatalf("collapsed changes = %+v, want %+v", pieces, want)
	}

	// Empty changes between equal pieces must still produce a single run.
	equal := make([]Segment, 0, 2*groups)
	for range groups {
		equal = append(equal, Segment{Kind: Equal, Text: "甲"}, Segment{Kind: Delete})
	}
	got := RefineWordSegments(equal)
	want = []Segment{{Kind: Equal, Text: strings.Repeat("甲", groups), OldEnd: groups, NewEnd: groups}}
	if got.Coarse || !slices.Equal(got.Segments, want) {
		t.Fatalf("refined equal run = %+v, want %+v", got, want)
	}
}

func BenchmarkCollapseSandwichedSpace(b *testing.B) {
	for _, groups := range []int{100, 400, 1600} {
		b.Run(fmt.Sprint(groups), func(b *testing.B) {
			pieces := sandwichedChanges(groups)
			b.ReportAllocs()
			for b.Loop() {
				collapseSandwichedSpace(pieces)
			}
		})
	}
}
