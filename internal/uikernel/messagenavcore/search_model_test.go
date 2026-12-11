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
	if n, ok := queryRound("+4"); !ok || n != 4 {
		t.Fatalf("queryRound(+4) = (%d, %v)", n, ok)
	}
	if _, ok := queryRound("+"); ok {
		t.Fatal("queryRound(+) should fail")
	}
	if _, ok := queryRound("99999999999999999999999999999"); ok {
		t.Fatal("queryRound(overflow) should fail")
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
