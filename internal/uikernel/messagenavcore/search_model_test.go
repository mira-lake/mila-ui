package messagenavcore

import (
	"encoding/json"
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type testEntries []Entry

func (e *testEntries) EntryCount() int     { return len(*e) }
func (e *testEntries) EntryAt(i int) Entry { return (*e)[i] }

func projIDs(p *DirectoryProjection) []string {
	out := make([]string, p.EntryCount())
	for i := range out {
		out[i] = p.EntryAt(i).ID
	}
	return out
}

func TestModelPrefsAndFormatting(t *testing.T) {
	// Zero-value Prefs marshals to "{}" and round-trips cleanly.
	var zero Prefs
	raw, err := json.Marshal(zero)
	if err != nil || string(raw) != "{}" {
		t.Fatalf("marshal zero Prefs = (%s, %v)", raw, err)
	}
	in := Prefs{Pinned: true, IncludeReverted: true}
	raw, err = json.Marshal(in)
	if err != nil || string(raw) != `{"pinned":true,"include_reverted":true}` {
		t.Fatalf("marshal Prefs = (%s, %v)", raw, err)
	}
	var out Prefs
	if err := json.Unmarshal(raw, &out); err != nil || out != in {
		t.Fatalf("unmarshal Prefs = (%+v, %v)", out, err)
	}

	if updated, ch := TogglePinned(zero, false); ch || updated != zero {
		t.Fatal("TogglePinned unchanged reported changed")
	}
	if updated, ch := TogglePinned(zero, true); !ch || !updated.Pinned {
		t.Fatalf("TogglePinned(true) = (%+v, %v)", updated, ch)
	}
	if updated, ch := ToggleIncludeReverted(zero, false); ch || updated != zero {
		t.Fatal("ToggleIncludeReverted unchanged reported changed")
	}
	if updated, ch := ToggleIncludeReverted(zero, true); !ch || !updated.IncludeReverted {
		t.Fatalf("ToggleIncludeReverted(true) = (%+v, %v)", updated, ch)
	}

	// findIndexByID matches unique empty-string ID as well as non-empty IDs.
	entries := testEntries{{ID: ""}, {ID: "a"}, {ID: "b"}}
	if findIndexByID(nil, "a") != -1 || findIndexByID(&entries, "") != 0 || findIndexByID(&entries, "b") != 2 || findIndexByID(&entries, "c") != -1 {
		t.Fatal("findIndexByID mismatch")
	}
	if DefaultHeight(0) != 320 || DefaultHeight(-10) != 320 || DefaultHeight(float32(math.NaN())) != 320 || DefaultHeight(420) != 420 {
		t.Fatal("DefaultHeight mismatch")
	}
	if RowLabel("Turn 1", "Hello") != "Turn 1 · Hello" {
		t.Fatal("RowLabel mismatch")
	}
	if RowDescription("Turn 1", "Detail", "Reverted", false) != "Turn 1 · Detail" {
		t.Fatal("RowDescription non-reverted mismatch")
	}
	if RowDescription("Turn 1", "Detail", "Reverted", true) != "Turn 1 · Detail · Reverted" {
		t.Fatal("RowDescription reverted mismatch")
	}
	if TurnNumberText(0) != "—" || TurnNumberText(-3) != "—" || TurnNumberText(12) != "12" {
		t.Fatal("TurnNumberText mismatch")
	}
	if TurnNumberDigits(99) != 0 || TurnNumberDigits(100) != 3 || TurnNumberDigits(12345) != 5 {
		t.Fatal("TurnNumberDigits mismatch")
	}
}

func TestDirectoryProjectionSearchAndMutation(t *testing.T) {
	entries := testEntries{
		{ID: "a", Label: "İzmir K", Detail: "ÉTUDE", Meta: "Maße", Round: 4},
		{ID: "b", Label: "Index", Detail: "Note", Meta: "#004", Kind: KindChapter, Round: 19},
		{ID: "c", Label: "Closing", Meta: "Note", Kind: KindChapter, Round: 4},
	}
	var proj DirectoryProjection

	// Nil / empty catalog resets projection.
	var nilProj *DirectoryProjection
	if nilProj.EntryCount() != 0 {
		t.Fatal("nil DirectoryProjection should report 0 entries")
	}
	nilProj.Reset()
	if filt, mr := proj.Apply(nil, "note", true, false); filt || mr != 0 {
		t.Fatalf("nil Apply = (%v, %d)", filt, mr)
	}
	empty := testEntries{}
	if filt, mr := proj.Apply(&empty, "note", true, false); filt || mr != 0 {
		t.Fatalf("empty Apply = (%v, %d)", filt, mr)
	}

	// Unfiltered fast path computes maxRound only when numbered.
	if filt, mr := proj.Apply(&entries, "", true, false); filt || mr != 19 {
		t.Fatalf("unfiltered numbered Apply = (%v, %d)", filt, mr)
	}
	if filt, mr := proj.Apply(&entries, "", false, false); filt || mr != 0 {
		t.Fatalf("unfiltered non-numbered Apply = (%v, %d)", filt, mr)
	}

	// Unicode literal boundary query across Label/Detail/Meta.
	q := normalizeQuery("  İZMİR k\nétude\nMAẞE  ")
	filt, mr := proj.Apply(&entries, q, false, false)
	if !filt || !slices.Equal(projIDs(&proj), []string{"a"}) || mr != 4 {
		t.Fatalf("unicode Apply = (%v, %v, %d)", filt, projIDs(&proj), mr)
	}
	// Cache hit on unchanged input.
	filt2, mr2 := proj.Apply(&entries, q, false, false)
	if !filt2 || !slices.Equal(projIDs(&proj), []string{"a"}) || mr2 != 4 {
		t.Fatalf("cached Apply = (%v, %v, %d)", filt2, projIDs(&proj), mr2)
	}

	// Numbered round query (#004, +4, invalid/overflow) + chapter-only switch.
	if n, ok := QueryRound("+4"); !ok || n != 4 {
		t.Fatalf("QueryRound(+4) = (%d, %v)", n, ok)
	}
	if _, ok := QueryRound("+"); ok {
		t.Fatal("QueryRound(+) should fail")
	}
	if _, ok := QueryRound("99999999999999999999999999999"); ok {
		t.Fatal("QueryRound(overflow) should fail")
	}
	filt, mr = proj.Apply(&entries, "#004", true, false)
	if !filt || !slices.Equal(projIDs(&proj), []string{"a", "c"}) || mr != 4 {
		t.Fatalf("round #004 Apply = (%v, %v, %d)", filt, projIDs(&proj), mr)
	}
	filt, mr = proj.Apply(&entries, "#004", true, true)
	if !filt || !slices.Equal(projIDs(&proj), []string{"c"}) || mr != 4 {
		t.Fatalf("round #004 chapters Apply = (%v, %v, %d)", filt, projIDs(&proj), mr)
	}

	// Snapshot stays insulated when caller mutates slice after Apply.
	entries[0], entries[2] = entries[2], entries[0]
	if proj.EntryAt(0).ID != "c" {
		t.Fatalf("snapshot mutated with caller slice: got %q", proj.EntryAt(0).ID)
	}
	entries[0], entries[2] = entries[2], entries[0]

	// In-place mutation invalidates only edited entry's cached folded string.
	entries[2].Round = 83
	entries[1].Detail = "updated"
	filt, mr = proj.Apply(&entries, "updated", false, true)
	if !filt || !slices.Equal(projIDs(&proj), []string{"b"}) || mr != 19 {
		t.Fatalf("in-place mutation Apply = (%v, %v, %d)", filt, projIDs(&proj), mr)
	}

	// Chapter-only with empty query clears folded cache.
	filt, mr = proj.Apply(&entries, "", false, true)
	if !filt || !slices.Equal(projIDs(&proj), []string{"b", "c"}) || mr != 83 || proj.source.folded != nil {
		t.Fatalf("chapters-only Apply = (%v, %v, %d, folded=%v)", filt, projIDs(&proj), mr, proj.source.folded)
	}

	// Shrink from large to small exercises cap(rows)/2 > n branch.
	big := make(testEntries, 64)
	for i := range big {
		big[i] = Entry{ID: strconv.Itoa(i), Label: "Match", Round: i + 1}
	}
	filt, _ = proj.Apply(&big, "match", true, false)
	if !filt || proj.EntryCount() != 64 {
		t.Fatalf("big Apply len = %d", proj.EntryCount())
	}
	small := big[:2]
	filt, _ = proj.Apply(&small, "match", true, false)
	if !filt || proj.EntryCount() != 2 {
		t.Fatalf("shrunk Apply len = %d", proj.EntryCount())
	}
	// Moderate shrink exercises default clear(rows[n:]) branch.
	med := make(testEntries, 6)
	copy(med, big[:6])
	proj.Apply(&med, "match", false, false)
	med5 := med[:5]
	proj.Apply(&med5, "match", false, false)
	if proj.EntryCount() != 5 {
		t.Fatalf("med5 Apply len = %d", proj.EntryCount())
	}

	proj.Reset()
}

func TestExcerptHighlightSpansLinearAndScratchCap(t *testing.T) {
	if SourceText("Alpha", "Beta detail", "") != "Alpha" {
		t.Fatal("empty query should keep label")
	}
	if SourceText("Alpha", "Beta detail", "alpha") != "Alpha" {
		t.Fatal("label match should keep label")
	}
	if SourceText("Alpha", "Beta detail", "beta") != "Beta detail" {
		t.Fatal("detail-only match should return detail")
	}

	var scratch TextScratch
	// Turkish dotted capital I preserves exact rune slicing and highlight byte bounds.
	const dotted = "İİİİİİİİİİ/İnput"
	disp, spans := ExcerptHighlightSpans(dotted, "input", &scratch)
	if disp != "…İİİİİİİ/İnput" || len(spans) != 2 || disp[spans[0].Start:spans[0].End] != "…İİİİİİİ/" || spans[0].Matched || disp[spans[1].Start:spans[1].End] != "İnput" || !spans[1].Matched {
		t.Fatalf("ExcerptHighlightSpans(dotted) = (%q, %+v)", disp, spans)
	}
	if d, sp := ExcerptHighlightSpans(dotted, "", &scratch); d != dotted || len(sp) != 1 || sp[0].Matched {
		t.Fatalf("empty query = (%q, %+v)", d, sp)
	}
	if d, _ := ExcerptHighlightSpans("short input", "input", &scratch); d != "short input" {
		t.Fatalf("Excerpt near start = %q", d)
	}
	if d, sp := ExcerptHighlightSpans("no match here", "xyz", &scratch); d != "no match here" || len(sp) != 1 || sp[0].Matched {
		t.Fatalf("Excerpt miss = (%q, %+v)", d, sp)
	}
	if d, _ := ExcerptHighlightSpans("hi", "longerthanhi", &scratch); d != "hi" {
		t.Fatalf("Excerpt longer query = %q", d)
	}

	// HighlightSpans on multi-byte case-length-changing runes (İ and K) with multiple matches.
	const multi = "中文 İSTANBUL Kelvin İSTANBUL!"
	spans = HighlightSpans(multi, "istanbul", &scratch)
	spansNil := HighlightSpans(multi, "istanbul", nil)
	if !slices.Equal(spans, spansNil) || len(spans) != 5 {
		t.Fatalf("HighlightSpans mismatch: %+v vs %+v", spans, spansNil)
	}
	if multi[spans[0].Start:spans[0].End] != "中文 " || spans[0].Matched ||
		multi[spans[1].Start:spans[1].End] != "İSTANBUL" || !spans[1].Matched ||
		multi[spans[2].Start:spans[2].End] != " Kelvin " || spans[2].Matched ||
		multi[spans[3].Start:spans[3].End] != "İSTANBUL" || !spans[3].Matched ||
		multi[spans[4].Start:spans[4].End] != "!" || spans[4].Matched {
		t.Fatalf("unexpected HighlightSpans slices: %+v", spans)
	}
	if HighlightSpans("", "a", &scratch) != nil {
		t.Fatal("empty text should return nil spans")
	}

	// Pathological worst-case O(N*M) input ('aaa...b' with half-length 'aaa...b')
	// must complete in linear time AND must NOT pin oversized arrays on TextScratch.
	pathText := strings.Repeat("a", 50000) + "b"
	pathQuery := strings.Repeat("a", 25000) + "b"
	pDisp, pSpans := ExcerptHighlightSpans(pathText, pathQuery, &scratch)
	if !strings.HasPrefix(pDisp, "…aaaaaaaa") || len(pSpans) != 2 || !pSpans[1].Matched || pDisp[pSpans[1].Start:pSpans[1].End] != pathQuery {
		t.Fatalf("pathological excerpt mismatch: len=%d spans=%+v", len(pDisp), pSpans)
	}
	// Clearing query afterwards skips foldText; TextScratch must still stay capped!
	_, _ = ExcerptHighlightSpans("short", "", &scratch)
	if cap(scratch.foldedBytes) > maxTextScratchBytes ||
		cap(scratch.foldedOffsets) > maxTextScratchRunes+1 ||
		cap(scratch.origOffsets) > maxTextScratchRunes+1 ||
		cap(scratch.needleBytes) > maxTextScratchBytes ||
		cap(scratch.spans) > maxTextScratchRunes {
		t.Fatalf("oversized input pinned TextScratch: foldedBytes=%d foldedOffsets=%d origOffsets=%d needleBytes=%d spans=%d",
			cap(scratch.foldedBytes), cap(scratch.foldedOffsets), cap(scratch.origOffsets), cap(scratch.needleBytes), cap(scratch.spans))
	}

	scratch.Reset()
	var nilScratch *TextScratch
	nilScratch.Reset()
}

func TestExcerptHighlightSpansFitWidthsAndMultibyte(t *testing.T) {
	var scratch TextScratch
	maxRuneFits := func(limit int) func(bool, string, string, bool) bool {
		return func(prefix bool, lead, match string, hasTail bool) bool {
			n := len([]rune(lead)) + len([]rune(match))
			if prefix {
				n++
			}
			if hasTail {
				n++
			}
			return n <= limit
		}
	}

	// Short title with plenty of room must not be trimmed on the left.
	const shortTitle = "Finding a narrative thread"
	disp, spans := ExcerptHighlightSpansFit(shortTitle, "narrative", &scratch, maxRuneFits(40))
	if disp != shortTitle || len(spans) != 3 ||
		disp[spans[0].Start:spans[0].End] != "Finding a " || spans[0].Matched ||
		disp[spans[1].Start:spans[1].End] != "narrative" || !spans[1].Matched ||
		disp[spans[2].Start:spans[2].End] != " thread" || spans[2].Matched {
		t.Fatalf("wide short title = (%q, %+v)", disp, spans)
	}

	// Narrower width where untrimmed prefix overflows keeps up to 8 leading runes.
	disp, spans = ExcerptHighlightSpansFit(shortTitle, "narrative", &scratch, maxRuneFits(19))
	if disp != "…nding a narrative thread" || len(spans) != 3 ||
		disp[spans[1].Start:spans[1].End] != "narrative" || !spans[1].Matched {
		t.Fatalf("medium narrow title = (%q, %+v)", disp, spans)
	}

	// Tight width where 8 leading runes overflow shrinks lead to fit the match.
	disp, spans = ExcerptHighlightSpansFit(shortTitle, "narrative", &scratch, maxRuneFits(14))
	if disp != "… a narrative thread" || len(spans) != 3 ||
		disp[spans[1].Start:spans[1].End] != "narrative" || !spans[1].Matched {
		t.Fatalf("tight narrow title = (%q, %+v)", disp, spans)
	}

	// When even "…" + match + tail ellipsis overflows, drop leading "…" so it
	// never squeezes out the match itself.
	disp, spans = ExcerptHighlightSpansFit(shortTitle, "narrative", &scratch, maxRuneFits(10))
	if disp != "narrative thread" || len(spans) != 2 ||
		disp[spans[0].Start:spans[0].End] != "narrative" || !spans[0].Matched ||
		disp[spans[1].Start:spans[1].End] != " thread" || spans[1].Matched {
		t.Fatalf("ultra-narrow title = (%q, %+v)", disp, spans)
	}

	// Proportional glyph widths: narrow leading rune ('i'=4) vs ellipsis ('…'=11)
	// vs wide leading rune ('W'=14) with trailing tail ("WWWW...").
	propFits := func(limit int) func(bool, string, string, bool) bool {
		widthOf := func(s string) int {
			w := 0
			for _, r := range s {
				switch r {
				case 'i':
					w += 4
				case 'X':
					w += 9
				case '…':
					w += 11
				default:
					w += 14
				}
			}
			return w
		}
		return func(prefix bool, lead, match string, hasTail bool) bool {
			w := widthOf(lead) + widthOf(match)
			if prefix {
				w += widthOf("…")
			}
			if hasTail {
				w += widthOf("…")
			}
			return w <= limit
		}
	}
	const ixLongTail = "iXWWWWWWWWWWWWWWWW"
	// Width 25 fits "iX…" (24) while "…X…" (31) overflows: must stay untrimmed.
	disp, spans = ExcerptHighlightSpansFit(ixLongTail, "X", &scratch, propFits(25))
	if disp != ixLongTail || len(spans) != 3 || disp[spans[1].Start:spans[1].End] != "X" || !spans[1].Matched {
		t.Fatalf("iX between iX… and …X… = (%q, %+v)", disp, spans)
	}
	const wxLongTail = "WXWWWWWWWWWWWWWWWW"
	// Width 32 overflows "WX…" (34) but fits "…X…" (31): trims with "…".
	disp, spans = ExcerptHighlightSpansFit(wxLongTail, "X", &scratch, propFits(32))
	if disp != "…XWWWWWWWWWWWWWWWW" || len(spans) != 3 || disp[spans[1].Start:spans[1].End] != "X" || !spans[1].Matched {
		t.Fatalf("WX fitting …X… = (%q, %+v)", disp, spans)
	}
	// Width 22 overflows "…X…" (31) but fits "X…" (20): omits leading "…" to keep X visible.
	disp, spans = ExcerptHighlightSpansFit(wxLongTail, "X", &scratch, propFits(22))
	if disp != "XWWWWWWWWWWWWWWWW" || len(spans) != 2 || disp[spans[0].Start:spans[0].End] != "X" || !spans[0].Matched {
		t.Fatalf("WX tighter than …X… = (%q, %+v)", disp, spans)
	}

	// Multi-byte CJK and Turkish dotted-I preserve exact UTF-8 byte ranges in wide, trimmed, and tight modes.
	const cjk = "在京都五日行程里寻找一条清晰的叙事线索并整理叙事笔记"
	disp, spans = ExcerptHighlightSpansFit(cjk, "叙事", &scratch, maxRuneFits(30))
	if disp != cjk || len(spans) != 5 ||
		disp[spans[1].Start:spans[1].End] != "叙事" || !spans[1].Matched ||
		disp[spans[3].Start:spans[3].End] != "叙事" || !spans[3].Matched {
		t.Fatalf("wide CJK = (%q, %+v)", disp, spans)
	}
	disp, spans = ExcerptHighlightSpansFit(cjk, "叙事", &scratch, maxRuneFits(12))
	if disp != "…里寻找一条清晰的叙事线索并整理叙事笔记" || len(spans) != 5 ||
		disp[spans[1].Start:spans[1].End] != "叙事" || !spans[1].Matched ||
		disp[spans[3].Start:spans[3].End] != "叙事" || !spans[3].Matched {
		t.Fatalf("narrow CJK = (%q, %+v)", disp, spans)
	}
	disp, spans = ExcerptHighlightSpansFit(cjk, "叙事", &scratch, maxRuneFits(3))
	if disp != "叙事线索并整理叙事笔记" || len(spans) != 4 ||
		disp[spans[0].Start:spans[0].End] != "叙事" || !spans[0].Matched ||
		disp[spans[2].Start:spans[2].End] != "叙事" || !spans[2].Matched {
		t.Fatalf("ultra-narrow CJK = (%q, %+v)", disp, spans)
	}

	const dotted = "İİİİİİİİİİ/İnput"
	disp, spans = ExcerptHighlightSpansFit(dotted, "input", &scratch, maxRuneFits(24))
	if disp != dotted || len(spans) != 2 || disp[spans[1].Start:spans[1].End] != "İnput" || !spans[1].Matched {
		t.Fatalf("wide dotted-I = (%q, %+v)", disp, spans)
	}
	disp, spans = ExcerptHighlightSpansFit(dotted, "input", &scratch, maxRuneFits(14))
	if disp != "…İİİİİİİ/İnput" || len(spans) != 2 || disp[spans[1].Start:spans[1].End] != "İnput" || !spans[1].Matched {
		t.Fatalf("narrow dotted-I = (%q, %+v)", disp, spans)
	}

	// Nil fits callback matches ExcerptHighlightSpans identically. Clone expected
	// spans before reusing scratch so both slices do not alias the same backing array.
	wantDisp, wantSpans := ExcerptHighlightSpans(shortTitle, "narrative", &scratch)
	wantSpans = slices.Clone(wantSpans)
	gotDisp, gotSpans := ExcerptHighlightSpansFit(shortTitle, "narrative", &scratch, nil)
	if gotDisp != wantDisp || !slices.Equal(gotSpans, wantSpans) {
		t.Fatalf("nil fits = (%q, %+v), want (%q, %+v)", gotDisp, gotSpans, wantDisp, wantSpans)
	}

	// Match at index 0 never invokes fits or prefixes ellipsis.
	calls := 0
	disp, spans = ExcerptHighlightSpansFit("Narrative at start of a long prompt", "narrative", &scratch, func(bool, string, string, bool) bool {
		calls++
		return false
	})
	if calls != 0 || disp != "Narrative at start of a long prompt" || len(spans) != 2 || !spans[0].Matched {
		t.Fatalf("start match = (calls=%d, %q, %+v)", calls, disp, spans)
	}
}

func TestSteadyStateZeroAllocations(t *testing.T) {
	entries := make(testEntries, 1000)
	for i := range entries {
		entries[i] = Entry{
			ID:     strconv.Itoa(i),
			Label:  "Source prompt " + strconv.Itoa(i),
			Detail: "Conversation notes for item",
			Meta:   "Turn",
			Round:  i + 1,
		}
	}
	var proj DirectoryProjection
	var scratch TextScratch
	// Warm up folded cache & scratch.
	proj.Apply(&entries, "notes", true, false)
	proj.Apply(&entries, "absent", true, false)
	_, _ = ExcerptHighlightSpans("Short notes for item", "notes", &scratch)

	toggle := false
	allocs := testing.AllocsPerRun(200, func() {
		toggle = !toggle
		q := "notes"
		if toggle {
			q = "absent"
		}
		_, _ = proj.Apply(&entries, q, true, false)
		_, _ = ExcerptHighlightSpans("Short notes for item", "notes", &scratch)
	})
	if allocs > 0 {
		t.Fatalf("steady-state messagenavcore query/highlight allocated %.2f allocs/run, want 0", allocs)
	}
}

func TestSourceTextZeroAlloc(t *testing.T) {
	if got := SourceText("Primary Heading", "Detailed Notes Here", "notes"); got != "Detailed Notes Here" {
		t.Fatalf("SourceText detail hit = %q", got)
	}
	if got := SourceText("Primary Heading", "Detailed Notes Here", "heading"); got != "Primary Heading" {
		t.Fatalf("SourceText label hit = %q", got)
	}
	allocs := testing.AllocsPerRun(100, func() {
		_ = SourceText("Primary Heading", "Detailed Notes Here", "notes")
		_ = SourceText("Primary Heading", "Detailed Notes Here", "heading")
	})
	if allocs != 0 {
		t.Fatalf("SourceText allocated %.1f times/op, want 0", allocs)
	}
}
