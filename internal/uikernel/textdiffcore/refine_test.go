package textdiffcore

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func BenchmarkShiftPunctuation(b *testing.B) {
	for _, n := range []int{1, 16, 64} {
		b.Run(fmt.Sprintf("%dKiB", n), func(b *testing.B) {
			segs := []Segment{{Kind: Equal, Text: "L"}, {Kind: Insert, Text: strings.Repeat("a", n<<10)}, {Kind: Equal, Text: "R"}}
			for b.Loop() {
				shiftTrailingPunctuationInsertions(segs)
			}
		})
	}
}

func verifyRefined(t *testing.T, a, b string) Result {
	t.Helper()
	base, err := Compare(a, b, true)
	if err != nil {
		t.Fatal(err)
	}
	r := RefineWordSegments(base.Segments)
	verifySegments(t, a, b, r.Segments)
	return r
}

func TestPunctuationShiftRequiresMatchingGrapheme(t *testing.T) {
	for _, tc := range []struct{ insert, next, prefix string }{
		{"letters", ".", "L"}, {"! more", ".", "L"}, {".\u0301 more", ".\u0308", "L"},
		{".\u0301\nmore", ".\u0301", "L.\u0301"},
	} {
		r := RefineWordSegments([]Segment{{Kind: Equal, Text: "L"}, {Kind: Insert, Text: tc.insert}, {Kind: Equal, Text: tc.next}})
		verifySegments(t, "L"+tc.next, "L"+tc.insert+tc.next, r.Segments)
		if r.Segments[0].Text != tc.prefix {
			t.Errorf("insert %q before %q: equal prefix %q, want %q", tc.insert, tc.next, r.Segments[0].Text, tc.prefix)
		}
	}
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

func BenchmarkShiftPunctuationSentence(b *testing.B) {
	tail := "." + strings.Repeat("word ", 8192)
	for b.Loop() {
		segs := []Segment{{Kind: Equal, Text: "end"}, {Kind: Insert, Text: ". next"}, {Kind: Equal, Text: tail}}
		shiftTrailingPunctuationInsertions(segs)
	}
}

func TestFirstGraphemeMatchesFullSegmentation(t *testing.T) {
	// The final rune starts at byte 63 and crosses the probe boundary.
	cluster := strings.Repeat("👩\u200d", 9) + "🔬"
	if got := firstGrapheme(cluster + "x"); got != cluster {
		t.Fatalf("split joined grapheme: got %q, want %q", got, cluster)
	}
	for _, s := range []string{"a", "a\u0301", "1️⃣", "\r\n", strings.Repeat("👩‍", 48) + "🔬x", strings.Repeat("a\u0301", 8192), "." + strings.Repeat(" ", 65536)} {
		if got, want := firstGrapheme(s), segmentedFirst(s); got != want {
			t.Fatalf("got %q want %q", got, want)
		}
	}
}

func TestExhaustedBudgetSkipsDisjointEdges(t *testing.T) {
	old, next := "A"+strings.Repeat(" ", 1023), "B"+strings.Repeat("\t", 1023)
	var budget refinementBudget
	if n := testing.AllocsPerRun(10, func() {
		segs, coarse := budget.refineChangedPair(old, next)
		if !coarse || len(segs) != 2 || segs[0].Text != old || segs[1].Text != next {
			t.Fatal("lost coarse pair")
		}
	}); n > 1 {
		t.Errorf("disjoint coarse pair allocated %.1f objects", n)
	}
}
