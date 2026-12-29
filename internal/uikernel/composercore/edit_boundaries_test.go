package composercore

import (
	"math"
	"slices"
	"strings"
	"testing"
)

func TestReconcileFreeOccurrences(t *testing.T) {
	ref := func(id string, kind TriggerKind, token string, at int) TrackedRef {
		return TrackedRef{ID: id, Trigger: kind, Token: token, ByteStart: at, ByteEnd: at + len(token)}
	}
	pair := []TrackedRef{ref("a", TriggerAttachment, "aa", 0), ref("b", TriggerAttachment, "aa", 2)}
	long := ref("long", TriggerMention, "@a.go", 0)
	for _, tc := range []struct {
		name, text string
		refs       []TrackedRef
		ids        []string
		starts     []int
	}{
		{"overlapping entities", "#a #a #a", []TrackedRef{ref("a", TriggerEntity, "#a #a", 0), ref("b", TriggerEntity, "#a #a", 6)}, nil, nil},
		{"overlapping attachments", "aaa", pair, nil, nil},
		{"adjacent attachments", "aaaa", pair, []string{"a", "b"}, []int{0, 2}},
		{"replaceable first", "aaa aa", pair, nil, nil},
		{"replaceable last", "aa aaa", pair, nil, nil},
		{"nearest overlapping match", "界界界", []TrackedRef{ref("a", TriggerAttachment, "界界", 3)}, []string{"a"}, []int{3}},
		{"overlapping tie", "ababa", []TrackedRef{ref("a", TriggerAttachment, "aba", 1)}, []string{"a"}, []int{0}},
		{"ambiguous placements", "aaaaa", pair, nil, nil},
		{"interleaved old positions", "x @x", []TrackedRef{ref("a", TriggerAttachment, "x", 0), ref("m", TriggerMention, "@x", 2), ref("b", TriggerAttachment, "x", 5)}, []string{"m"}, []int{2}},
		{"long first", "@a.go", []TrackedRef{long, ref("short", TriggerAttachment, "@a", 10)}, []string{"long"}, []int{0}},
		{"earlier position", "@a.go", []TrackedRef{ref("later", TriggerAttachment, "@a.go", 10), long}, []string{"long"}, []int{0}},
		{"same position", "@a.go", []TrackedRef{long, ref("short", TriggerAttachment, "@a", 0)}, []string{"long"}, []int{0}},
		{"nearest free", "   @x x", []TrackedRef{ref("m", TriggerMention, "@x", 0), ref("a", TriggerAttachment, "x", 3)}, []string{"m", "a"}, []int{3, 6}},
		{"claimed before pairing", "@x x x", []TrackedRef{ref("m", TriggerMention, "@x", 0), ref("a", TriggerAttachment, "x", 3), ref("b", TriggerAttachment, "x", 5)}, []string{"m", "a", "b"}, []int{0, 3, 5}},
		{"minimum offset", "#x #x", []TrackedRef{ref("x", TriggerEntity, "#x", math.MinInt)}, []string{"x"}, []int{0}},
		{"extreme offset", "#x #x", []TrackedRef{ref("x", TriggerEntity, "#x", math.MinInt+1)}, []string{"x"}, []int{0}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := ReconcileRefs(tc.text, tc.refs)
			var ids []string
			var starts []int
			for _, r := range got {
				ids = append(ids, r.ID)
				starts = append(starts, r.ByteStart)
			}
			if !slices.Equal(ids, tc.ids) || !slices.Equal(starts, tc.starts) {
				t.Errorf("got %v at %v, want %v at %v", ids, starts, tc.ids, tc.starts)
			}
		})
	}
}

func TestDraftProjectionBeforeRefresh(t *testing.T) {
	var zero PillProjection
	if zero.DisplayToCanon(5) != 5 || zero.CanonToDisplay(5) != 5 {
		t.Error("uninitialized projection clipped the caret")
	}
	for _, p := range []PillProjection{zero, ProjectInlinePills("", nil), ProjectInlinePills("a", nil)} {
		if a, b := p.DisplaySelectionToCanon(5, 5); a != 5 || b != 5 {
			t.Errorf("native selection after typing hello over %q = %d,%d", p.Display, a, b)
		}
	}
	empty := ProjectInlinePills("", nil)
	if empty.DisplayToCanon(5) != 0 || empty.CanonToDisplay(5) != 0 {
		t.Error("empty projection point outside draft")
	}
}

func TestManualMentionPeriods(t *testing.T) {
	for _, text := range []string{"@foo..", "see @file.go... next", "@.."} {
		if spans := ComputeHighlights(text, nil, nil); len(spans) != 0 {
			t.Errorf("%q = %+v", text, spans)
		}
	}
	for text, want := range map[string]string{"@../a.go": "@../a.go", "@foo.": "@foo", "@f:..": "@f", "@f:C:\\work.": "@f:C:\\work"} {
		if spans := ComputeHighlights(text, nil, nil); len(spans) != 1 || spans[0].ByteEnd != len(want) {
			t.Errorf("%q = %+v, want %q", text, spans, want)
		}
	}
}

func TestLongASCIIFieldsReuseQuery(t *testing.T) {
	query := strings.Repeat("a", 4096) + "b"
	field := strings.Repeat("a", 8192) + "b"
	measure := func(keywords []string) float64 {
		item := Candidate{Label: field, Keywords: keywords}
		return testing.AllocsPerRun(3, func() { RankCandidates(1, func(int) Candidate { return item }, query, MatchOptions{}) })
	}
	one, many := measure(nil), measure([]string{field, field, field})
	t.Logf("one field %.0f allocations, four fields %.0f", one, many)
	if many != one {
		t.Error("allocations increased with candidate fields")
	}
}

func TestLongASCIIScoresAgreeWithRuneMatching(t *testing.T) {
	token := newMatchToken(strings.Repeat("a", 40) + "b")
	for _, field := range []string{token.text, token.text + "z", "x" + strings.ToUpper(token.text), "x" + token.text + "/" + token.text, strings.Repeat("a", 80) + "b", strings.Repeat("a-", 40) + "b", "missing"} {
		if got, want := scoreField(field, token), scoreRunes(field, token); got != want {
			t.Errorf("field %q: got %d, want %d", field, got, want)
		}
	}
}

func TestReplaceMultiplePills(t *testing.T) {
	for _, gap := range []string{"", " "} {
		text := "甲@x" + gap + "@y乙"
		refs := []TrackedRef{{Trigger: TriggerAttachment, Token: "@x", ByteStart: 3, ByteEnd: 5}, {Trigger: TriggerAttachment, Token: "@y", ByteStart: 5 + len(gap), ByteEnd: 7 + len(gap)}}
		p := ProjectInlinePills(text, ComputeHighlights(text, refs, nil))
		lo, hi := p.CanonSelectionToDisplay(1, 5+len(gap), refs)
		d := []rune(p.Display)
		for _, sel := range []int{-1, lo + 1} {
			edited := string(d[:lo]) + "z" + string(d[hi:])
			if got, a, b := p.DecodeDisplayEdit(edited, sel, sel); got != "甲z乙" || a != 2 || b != 2 {
				t.Errorf("%q at %d = %q [%d,%d]", text, sel, got, a, b)
			}
		}
	}
}

func TestTriggerIgnoresSplitRuneBounds(t *testing.T) {
	const text = "@界"
	for _, r := range []TrackedRef{{ByteStart: 2, ByteEnd: 3}, {ByteStart: 2, ByteEnd: 4}, {ByteStart: 1, ByteEnd: 3}} {
		if trig, ok := defaultParser.ParseTriggerWithRefs(text, 1, []TrackedRef{r}); !ok || trig.ReplaceByteEnd != len(text) || !ValidateTrigger(text, trig) {
			t.Errorf("%d:%d gives %+v", r.ByteStart, r.ByteEnd, trig)
		}
	}
}

func TestExternalAttachmentPlacement(t *testing.T) {
	for _, tc := range []struct {
		old, next   string
		caret, want int
	}{
		{"a[P]b", "long[P]new", -1, 4},
		{"[[P]]", "[P]]", -1, 0},
		{"[[P]", "[[[P]", -1, 2},
		{"a[P]b", "[P] [P]", -1, -1},
		{"a[P][P]", "[P]", -1, -1},
		{"a[P]b", "long[P]new", 4, -1},
	} {
		refs := []TrackedRef{{Trigger: TriggerAttachment, Token: "[P]", ByteStart: 1, ByteEnd: 4}}
		got := ReconcileRefsAfterEdit(tc.old, tc.next, tc.caret, refs)
		if tc.want < 0 && len(got) > 0 || tc.want >= 0 && (len(got) != 1 || got[0].ByteStart != tc.want) {
			t.Errorf("%q to %q at caret %d: %v, want offset %d", tc.old, tc.next, tc.caret, got, tc.want)
		}
	}
}
