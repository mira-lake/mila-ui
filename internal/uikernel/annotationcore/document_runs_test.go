package annotationcore

import (
	"crypto/sha256"
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
)

func sampleSpecs() []ParagraphSpec {
	return []ParagraphSpec{
		{
			ID:      "first",
			Heading: 2,
			Spans:   []SpanSpec{{Text: "Same "}, {Text: "text."}},
		},
		{
			ID:    "empty",
			Spans: nil,
		},
		{
			ID:    "second",
			Spans: []SpanSpec{{Text: "Same text. 中文 "}, {Text: ""}, {Text: "e\u0301 👩‍💻\r\n"}},
		},
	}
}

func TestNewDocumentValidationAndAnchoring(t *testing.T) {
	t.Run("nil_document_methods", func(t *testing.T) {
		var d *Document
		if d.ID() != "" || d.Revision() != "" || d.ParagraphCount() != 0 {
			t.Fatalf("nil document returned non-empty metadata")
		}
		if p := d.Paragraph(0); p.ID != "" || p.Text != "" {
			t.Fatalf("nil document Paragraph(0) = %+v", p)
		}
		if d.Same(nil) {
			t.Fatal("nil.Same(nil) must be false")
		}
		if _, err := d.Quote(Range{}); err == nil {
			t.Fatal("nil.Quote accepted empty range")
		}
		if _, ok := d.ResolveSelection([]SelectedSpan{{ParagraphID: "a", Found: true}}); ok {
			t.Fatal("nil.ResolveSelection accepted spans")
		}
	})

	t.Run("rejects_invalid_inputs", func(t *testing.T) {
		tooMany := make([]ParagraphSpec, MaxParagraphs+1)
		for i := range tooMany {
			tooMany[i] = ParagraphSpec{ID: fmt.Sprintf("p%d", i)}
		}
		cases := []struct {
			name string
			id   string
			rev  string
			ps   []ParagraphSpec
		}{
			{"empty_id", "", "v1", []ParagraphSpec{{ID: "a"}}},
			{"empty_rev", "doc", "", []ParagraphSpec{{ID: "a"}}},
			{"empty_paragraphs", "doc", "v1", nil},
			{"too_many_paragraphs", "doc", "v1", tooMany},
			{"empty_para_id", "doc", "v1", []ParagraphSpec{{ID: ""}}},
			{"duplicate_para_id", "doc", "v1", []ParagraphSpec{{ID: "p"}, {ID: "p"}}},
			{"negative_heading", "doc", "v1", []ParagraphSpec{{ID: "p", Heading: -1}}},
			{"heading_gt_6", "doc", "v1", []ParagraphSpec{{ID: "p", Heading: 7}}},
			{"invalid_utf8", "doc", "v1", []ParagraphSpec{{ID: "p", Spans: []SpanSpec{{Text: "\xff"}}}}},
			{"inline_object", "doc", "v1", []ParagraphSpec{{ID: "p", Spans: []SpanSpec{{Text: "ok", HasObject: true}}}}},
			{"over_256kib", "doc", "v1", []ParagraphSpec{{ID: "p", Spans: []SpanSpec{{Text: strings.Repeat("a", MaxDocumentBytes+1)}}}}},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				if _, err := NewDocument(tc.id, tc.rev, tc.ps); err == nil {
					t.Fatalf("expected error for %s", tc.name)
				}
			})
		}
	})

	t.Run("accepts_exact_limits_and_matches_reference_sha256", func(t *testing.T) {
		exact512 := make([]ParagraphSpec, MaxParagraphs)
		for i := range exact512 {
			exact512[i] = ParagraphSpec{ID: fmt.Sprintf("p%d", i), Heading: i % 7}
		}
		d512, err := NewDocument("doc", "v1", exact512)
		if err != nil || d512.ParagraphCount() != MaxParagraphs {
			t.Fatalf("512 paragraphs rejected: %v", err)
		}
		if d512.Paragraph(-1).ID != "" || d512.Paragraph(MaxParagraphs).ID != "" {
			t.Fatal("out-of-bounds Paragraph did not return zero value")
		}

		exact256k, err := NewDocument("doc", "v1", []ParagraphSpec{
			{ID: "big", Spans: []SpanSpec{{Text: strings.Repeat("x", MaxDocumentBytes)}}},
		})
		if err != nil || len(exact256k.Paragraph(0).Text) != MaxDocumentBytes {
			t.Fatalf("exact 256 KiB rejected: %v", err)
		}

		doc, err := NewDocument("doc", "v1", sampleSpecs())
		if err != nil {
			t.Fatal(err)
		}
		// Reference SHA-256 framing using fmt.Fprintf.
		h := sha256.New()
		for i := range doc.ParagraphCount() {
			p := doc.Paragraph(i)
			fmt.Fprintf(h, "%d:%s%d:%s", len(p.ID), p.ID, len(p.Text), p.Text)
		}
		var want [32]byte
		copy(want[:], h.Sum(nil))
		if doc.fingerprint != want {
			t.Fatalf("fingerprint mismatch: got %x, want %x", doc.fingerprint, want)
		}

		// Formatting-only span split preserves anchor identity.
		resplit, err := NewDocument("doc", "v1", []ParagraphSpec{
			{ID: "first", Heading: 1, Spans: []SpanSpec{{Text: "Same text."}}},
			{ID: "empty"},
			{ID: "second", Spans: []SpanSpec{{Text: "Same text. 中文 e\u0301 👩‍💻\r\n"}}},
		})
		if err != nil {
			t.Fatal(err)
		}
		if !doc.Same(resplit) {
			t.Fatal("formatting-only span split broke Same()")
		}

		// Length-prefix framing prevents concatenation collisions.
		a, _ := NewDocument("doc", "v1", []ParagraphSpec{{ID: "a", Spans: []SpanSpec{{Text: "bc"}}}})
		b, _ := NewDocument("doc", "v1", []ParagraphSpec{{ID: "ab", Spans: []SpanSpec{{Text: "c"}}}})
		if a.Same(b) {
			t.Fatal("length-prefixed SHA-256 allowed ID/text boundary collision")
		}
	})
}

func TestQuoteAndResolveSelection(t *testing.T) {
	doc, err := NewDocument("doc", "v1", sampleSpecs())
	if err != nil {
		t.Fatal(err)
	}
	if doc.ID() != "doc" || doc.Revision() != "v1" {
		t.Fatalf("metadata mismatch: %q %q", doc.ID(), doc.Revision())
	}

	// Single paragraph ASCII quote.
	q, err := doc.Quote(Range{Start: Position{"first", 0}, End: Position{"first", 4}})
	if err != nil || q != "Same" {
		t.Fatalf("ASCII quote = %q, %v", q, err)
	}
	// Single paragraph Unicode/CJK/ZWJ quote.
	q, err = doc.Quote(Range{Start: Position{"second", 11}, End: Position{"second", 18}})
	if err != nil || q != "中文 e\u0301 👩‍"[:len("中文 e\u0301 ")+len("👩")+len("\u200d")] {
		// Verify exact rune slice matches reference []rune.
		want := string([]rune(doc.Paragraph(2).Text)[11:18])
		if err != nil || q != want {
			t.Fatalf("Unicode quote = %q, want %q, err=%v", q, want, err)
		}
	}
	// Cross-paragraph quote across empty middle paragraph.
	q, err = doc.Quote(Range{Start: Position{"first", 5}, End: Position{"second", 13}})
	if err != nil || q != "text.\n\n\n\nSame text. 中文" {
		t.Fatalf("cross-paragraph quote = %q, %v", q, err)
	}
	// Whitespace-only single and cross-paragraph quotes rejected.
	if _, err := doc.Quote(Range{Start: Position{"first", 4}, End: Position{"first", 5}}); err == nil {
		t.Fatal("single-paragraph whitespace-only quote accepted")
	}
	if _, err := doc.Quote(Range{Start: Position{"first", 10}, End: Position{"empty", 0}}); err == nil {
		t.Fatal("cross-paragraph blank quote accepted")
	}
	// Out-of-bounds / inverted ranges rejected.
	for _, r := range []Range{
		{Start: Position{"missing", 0}, End: Position{"first", 1}},
		{Start: Position{"first", 0}, End: Position{"missing", 1}},
		{Start: Position{"second", 0}, End: Position{"first", 1}},
		{Start: Position{"first", -1}, End: Position{"first", 1}},
		{Start: Position{"first", 0}, End: Position{"first", 11}},
		{Start: Position{"first", 3}, End: Position{"first", 3}},
		{Start: Position{"first", 5}, End: Position{"first", 2}},
	} {
		if _, err := doc.Quote(r); err == nil {
			t.Fatalf("invalid range accepted: %+v", r)
		}
		if err := doc.validateNonBlank(r); err == nil {
			t.Fatalf("validateNonBlank accepted invalid range: %+v", r)
		}
	}

	// ResolveSelection valid & invalid cases.
	got, ok := doc.ResolveSelection([]SelectedSpan{
		{ParagraphID: "first", Found: true, Text: "Same text.", Start: 2, End: 10},
		{ParagraphID: "second", Found: true, Text: doc.Paragraph(2).Text, Start: 0, End: 4},
	})
	wantRange := Range{Start: Position{"first", 2}, End: Position{"second", 4}}
	if !ok || got != wantRange {
		t.Fatalf("ResolveSelection = (%+v, %v), want (%+v, true)", got, ok, wantRange)
	}
	for _, bad := range [][]SelectedSpan{
		nil,
		{{ParagraphID: "first", Found: false, Text: "Same text.", Start: 0, End: 4}},
		{{ParagraphID: "unknown", Found: true, Text: "Same text.", Start: 0, End: 4}},
		{{ParagraphID: "first", Found: true, Text: "Different", Start: 0, End: 4}},
		{
			{ParagraphID: "second", Found: true, Text: doc.Paragraph(2).Text, Start: 0, End: 4},
			{ParagraphID: "first", Found: true, Text: "Same text.", Start: 0, End: 4},
		},
		{
			{ParagraphID: "first", Found: true, Text: "Same text.", Start: 0, End: 4},
			{ParagraphID: "first", Found: true, Text: "Same text.", Start: 5, End: 8},
		},
	} {
		if _, ok := doc.ResolveSelection(bad); ok {
			t.Fatalf("ResolveSelection accepted invalid input: %+v", bad)
		}
	}
}

func TestTypographyHelpers(t *testing.T) {
	s, h := NormalizeTypography(18, 1.5)
	if s != 18 || h != 1.5 {
		t.Fatalf("valid typography altered: (%v, %v)", s, h)
	}
	for _, bad := range []float32{0, -1, float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))} {
		s, h = NormalizeTypography(bad, bad)
		if s != defaultFontSize || h != defaultLineHeight {
			t.Fatalf("bad typography %v -> (%v, %v)", bad, s, h)
		}
	}
	if got := HeadingFontSize(16, 0); got != 16 {
		t.Fatalf("heading 0 size = %v, want 16", got)
	}
	if got := HeadingFontSize(16, 1); got != 28 {
		t.Fatalf("heading 1 size = %v, want 28", got)
	}
	if got := HeadingFontSize(16, 6); got != 18 {
		t.Fatalf("heading 6 size = %v, want 18", got)
	}
}

func TestRunsOverlapLayeringDraftAndImmutability(t *testing.T) {
	doc, err := NewDocument("doc", "v1", []ParagraphSpec{
		{ID: "p0", Spans: []SpanSpec{{Text: "Alpha "}, {Text: ""}, {Text: "beta "}, {Text: "gamma"}}},
		{ID: "p1", Spans: []SpanSpec{{Text: "中文段落"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var s State
	s.Reset(doc)

	// Out-of-bounds queries return nil safely.
	if s.ParagraphRunsFor(doc, -1) != nil || s.ParagraphRunsFor(doc, 2) != nil || s.ParagraphMarkers(-1) != nil || s.ParagraphMarkers(2) != nil {
		t.Fatal("out-of-bounds paragraph query did not return nil")
	}

	outer, err := s.Add(Range{Start: Position{"p0", 0}, End: Position{"p0", 16}}, "Outer")
	if err != nil {
		t.Fatal(err)
	}
	inner, err := s.Add(Range{Start: Position{"p0", 6}, End: Position{"p0", 10}}, "Inner")
	if err != nil {
		t.Fatal(err)
	}
	tie, err := s.Add(Range{Start: Position{"p0", 6}, End: Position{"p0", 10}}, "Tie")
	if err != nil {
		t.Fatal(err)
	}

	runs := s.ParagraphRunsFor(doc, 0)
	var rebuilt strings.Builder
	var capturedNotes []uint64
	for _, r := range runs {
		rebuilt.WriteString(r.Text)
		if r.Text == "beta" {
			// Inner & tie (len 4) precede outer (len 16); tie preserves document order.
			want := []uint64{inner.ID, tie.ID, outer.ID}
			if !slices.Equal(r.Notes, want) {
				t.Fatalf("overlap run notes = %v, want %v", r.Notes, want)
			}
			capturedNotes = r.Notes
			if r.Emphasis(0) != RunOverlap {
				t.Fatalf("unselected overlap emphasis = %v", r.Emphasis(0))
			}
			if r.Emphasis(outer.ID) != RunSelected {
				t.Fatalf("selected overlap emphasis = %v", r.Emphasis(outer.ID))
			}
		}
	}
	if rebuilt.String() != doc.Paragraph(0).Text {
		t.Fatalf("concatenated runs = %q, want %q", rebuilt.String(), doc.Paragraph(0).Text)
	}

	// Single-note & plain/draft emphasis checks.
	if (TextRun{}).Emphasis(0) != RunPlain {
		t.Fatal("plain run wrong emphasis")
	}
	if (TextRun{Draft: true}).Emphasis(0) != RunDraft {
		t.Fatal("draft run wrong emphasis")
	}
	if (TextRun{Notes: []uint64{outer.ID}}).Emphasis(999) != RunNote {
		t.Fatal("single-note run wrong emphasis")
	}
	if (TextRun{Notes: []uint64{outer.ID}, Draft: true}).Emphasis(outer.ID) != RunSelected {
		t.Fatal("selected+draft run wrong emphasis")
	}

	// Select draft across paragraphs, swap formatting-only snapshot, verify draft survives.
	if err := s.Select(doc, Range{Start: Position{"p0", 3}, End: Position{"p1", 2}}); err != nil {
		t.Fatal(err)
	}
	formatted, err := NewDocument("doc", "v1", []ParagraphSpec{
		{ID: "p0", Spans: []SpanSpec{{Text: "Alpha beta gamma"}}},
		{ID: "p1", Spans: []SpanSpec{{Text: "中文"}, {Text: "段落"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !s.SyncDocument(formatted) {
		t.Fatal("formatting-only replacement treated as different document")
	}
	draftCount := 0
	for _, r := range s.ParagraphRunsFor(formatted, 1) {
		if r.Draft {
			draftCount++
			if r.SpanIndex != 0 || r.Text != "中文" {
				t.Fatalf("unexpected draft run after formatting swap: %+v", r)
			}
		}
	}
	if draftCount != 1 {
		t.Fatalf("expected 1 draft run on p1, got %d", draftCount)
	}

	// Subsequent rebuild must not mutate previously captured TextRun.Notes slice.
	savedSnapshot := slices.Clone(capturedNotes)
	if !s.Remove(inner.ID) {
		t.Fatal("remove failed")
	}
	if !slices.Equal(capturedNotes, savedSnapshot) {
		t.Fatalf("rebuild mutated previously published Notes slice: %v vs %v", capturedNotes, savedSnapshot)
	}

	// Move selection to p1 only (clears p0 draft), then cancel.
	if err := s.Select(formatted, Range{Start: Position{"p1", 0}, End: Position{"p1", 2}}); err != nil {
		t.Fatal(err)
	}
	for _, r := range s.ParagraphRunsFor(formatted, 0) {
		if r.Draft {
			t.Fatal("p0 kept stale draft after selection moved to p1")
		}
	}
	s.Cancel()
	for i := range formatted.ParagraphCount() {
		for _, r := range s.ParagraphRunsFor(formatted, i) {
			if r.Draft {
				t.Fatalf("paragraph %d kept draft after Cancel", i)
			}
		}
	}
}

func TestZeroAllocHotPaths(t *testing.T) {
	specs := make([]ParagraphSpec, 32)
	for i := range specs {
		specs[i] = ParagraphSpec{
			ID:    fmt.Sprintf("p-%d", i),
			Spans: []SpanSpec{{Text: "Keep the original meaning. "}, {Text: "Add a rollout date."}},
		}
	}
	d1, err := NewDocument("doc", "v1", specs)
	if err != nil {
		t.Fatal(err)
	}
	specs2 := slices.Clone(specs)
	specs2[1] = ParagraphSpec{ID: "p-1", Spans: []SpanSpec{{Text: "Updated text."}}}
	d2, err := NewDocument("doc", "v2", specs2)
	if err != nil {
		t.Fatal(err)
	}

	var s State
	s.Reset(d1)
	if _, err := s.Add(Range{Start: Position{"p-0", 0}, End: Position{"p-0", 4}}, "Note"); err != nil {
		t.Fatal(err)
	}

	r1 := Range{Start: Position{"p-0", 5}, End: Position{"p-0", 12}}
	r2 := Range{Start: Position{"p-31", 1}, End: Position{"p-31", 8}}
	// Warm up draft scratch buffers on both paragraphs.
	_ = s.Select(d1, r1)
	_ = s.Select(d1, r2)
	s.Cancel()

	allocs := testing.AllocsPerRun(100, func() {
		if err := s.Select(d1, r1); err != nil {
			t.Fatal(err)
		}
		if err := s.Select(d1, r2); err != nil {
			t.Fatal(err)
		}
		s.Cancel()
	})
	if allocs != 0 {
		t.Fatalf("Select/Cancel cycle allocated %v times/op, want 0", allocs)
	}

	// AlignRevision reuses caller scratch with zero heap allocations.
	scratch := make([]DiffRow, 0, 64)
	scratch = AlignRevision(d1, d2, scratch)
	alignAllocs := testing.AllocsPerRun(100, func() {
		scratch = AlignRevision(d1, d2, scratch)
	})
	if alignAllocs != 0 {
		t.Fatalf("AlignRevision with scratch allocated %v times/op, want 0", alignAllocs)
	}
}

func TestDraftSliceTailClearedOnShrinkAndCancel(t *testing.T) {
	doc, err := NewDocument("doc", "v1", []ParagraphSpec{
		{ID: "p0", Spans: []SpanSpec{{Text: "Alpha beta gamma delta"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var s State
	s.Reset(doc)
	if _, err := s.Add(Range{Start: Position{"p0", 0}, End: Position{"p0", 22}}, "outer"); err != nil {
		t.Fatal(err)
	}
	// Middle selection splits into 3 draft runs (len=3, cap>=3).
	if err := s.Select(doc, Range{Start: Position{"p0", 6}, End: Position{"p0", 10}}); err != nil {
		t.Fatal(err)
	}
	// Full-paragraph selection shrinks draft to 1 run while keeping cap>=3.
	if err := s.Select(doc, Range{Start: Position{"p0", 0}, End: Position{"p0", 22}}); err != nil {
		t.Fatal(err)
	}
	p := &s.runs[0]
	if cap(p.draft) <= len(p.draft) {
		t.Fatalf("expected spare draft capacity after shrink: len=%d cap=%d", len(p.draft), cap(p.draft))
	}
	for i := len(p.draft); i < cap(p.draft); i++ {
		tail := p.draft[:cap(p.draft)][i]
		if tail.Text != "" || tail.Notes != nil {
			t.Fatalf("shrunk draft tail[%d] retained references: %+v", i, tail)
		}
	}
	s.Cancel()
	for i, slot := range p.draft[:cap(p.draft)] {
		if slot.Text != "" || slot.Notes != nil {
			t.Fatalf("canceled draft slot[%d] retained references: %+v", i, slot)
		}
	}
}

func TestSweep1000DisjointNotesAndOverlapOrdering(t *testing.T) {
	// 1,000 disjoint 2-rune notes separated by single spaces in one paragraph (3,000 runes).
	const noteCount = 1000
	var sb strings.Builder
	for range noteCount {
		sb.WriteString("ab ")
	}
	text := sb.String()
	doc, err := NewDocument("doc", "v1", []ParagraphSpec{
		{ID: "p0", Spans: []SpanSpec{{Text: text[:1500]}, {Text: text[1500:]}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var s State
	s.Reset(doc)
	ids := make([]uint64, noteCount)
	for i := range noteCount {
		start := i * 3
		n, err := s.Add(Range{Start: Position{"p0", start}, End: Position{"p0", start + 2}}, "note")
		if err != nil {
			t.Fatalf("add %d: %v", i, err)
		}
		ids[i] = n.ID
	}

	runs := s.ParagraphRunsFor(doc, 0)
	if len(runs) != noteCount*2 {
		t.Fatalf("disjoint run count = %d, want %d", len(runs), noteCount*2)
	}
	var joined strings.Builder
	annotatedRuns := 0
	for i, run := range runs {
		joined.WriteString(run.Text)
		if i%2 == 0 {
			annotatedRuns++
			if run.Text != "ab" || !slices.Equal(run.Notes, []uint64{ids[i/2]}) {
				t.Fatalf("run[%d] = %+v, want text %q note [%d]", i, run, "ab", ids[i/2])
			}
		} else if run.Text != " " || len(run.Notes) != 0 {
			t.Fatalf("gap run[%d] = %+v, want space with no notes", i, run)
		}
	}
	if joined.String() != text || annotatedRuns != noteCount {
		t.Fatalf("reconstructed text mismatch or annotatedRuns=%d", annotatedRuns)
	}
	markers := s.ParagraphMarkers(0)
	if len(markers) != noteCount {
		t.Fatalf("markers len = %d, want %d", len(markers), noteCount)
	}
	for i, m := range markers {
		if m != i {
			t.Fatalf("marker[%d] = %d, want %d", i, m, i)
		}
	}

	// Verify multi-start merge (len(covering)>0 && len(added)>1) and click cycling
	// against a brute-force oracle for mixed overlapping/touching/identical ranges.
	doc2, _ := NewDocument("doc", "v1", []ParagraphSpec{
		{ID: "p0", Spans: []SpanSpec{{Text: "0123456789ABCDEF"}}},
	})
	var s2 State
	s2.Reset(doc2)
	ranges := []Range{
		{Start: Position{"p0", 0}, End: Position{"p0", 16}}, // outer (len 16)
		{Start: Position{"p0", 0}, End: Position{"p0", 10}}, // mid-a (len 10)
		{Start: Position{"p0", 4}, End: Position{"p0", 14}}, // starts at 4, len 10
		{Start: Position{"p0", 4}, End: Position{"p0", 8}},  // starts at 4, len 4 (shorter than covering)
		{Start: Position{"p0", 4}, End: Position{"p0", 16}}, // starts at 4, len 12 (between 10 and 16)
		{Start: Position{"p0", 4}, End: Position{"p0", 8}},  // tie with len 4 at start 4
		{Start: Position{"p0", 8}, End: Position{"p0", 12}}, // touching boundary at 8 (single add)
	}
	for i, r := range ranges {
		if _, err := s2.Add(r, fmt.Sprintf("c%d", i)); err != nil {
			t.Fatal(err)
		}
	}
	recs := s2.NoteRecords()
	from := 0
	for _, run := range s2.ParagraphRunsFor(doc, 0) {
		var want []uint64
		type item struct {
			id      uint64
			runeLen int
			order   int
		}
		var cov []item
		for idx, rec := range recs {
			if rec.Range.Start.Offset <= from && rec.Range.End.Offset >= run.End {
				cov = append(cov, item{id: rec.ID, runeLen: rec.runeLen, order: idx})
			}
		}
		slices.SortFunc(cov, func(a, b item) int {
			if a.runeLen != b.runeLen {
				if a.runeLen < b.runeLen {
					return -1
				}
				return 1
			}
			return a.order - b.order
		})
		for _, c := range cov {
			want = append(want, c.id)
		}
		if !slices.Equal(run.Notes, want) {
			t.Fatalf("run [%d,%d) notes = %v, oracle = %v", from, run.End, run.Notes, want)
		}
		if len(run.Notes) > 1 {
			// Verify click cycling walks shortest-first order and wraps cleanly.
			s2.LocateNote(run.Notes[0])
			if next := s2.PickNoteClick(run.Notes); next != run.Notes[1] {
				t.Fatalf("click cycle on [%d,%d): got %d, want %d", from, run.End, next, run.Notes[1])
			}
		}
		from = run.End
	}
}

func BenchmarkRebuild1000DisjointNotesSingleParagraph(b *testing.B) {
	const noteCount = 1000
	var sb strings.Builder
	for range noteCount {
		sb.WriteString("ab ")
	}
	text := sb.String()
	docA, err := NewDocument("doc", "v1", []ParagraphSpec{
		{ID: "p0", Spans: []SpanSpec{{Text: text}}},
	})
	if err != nil {
		b.Fatal(err)
	}
	docB, err := NewDocument("doc", "v1", []ParagraphSpec{
		{ID: "p0", Spans: []SpanSpec{{Text: text[:1500]}, {Text: text[1500:]}}},
	})
	if err != nil {
		b.Fatal(err)
	}
	var s State
	s.Reset(docA)
	for i := range noteCount {
		start := i * 3
		if _, err := s.Add(Range{Start: Position{"p0", start}, End: Position{"p0", start + 2}}, "note"); err != nil {
			b.Fatal(err)
		}
	}
	cur, alt := docB, docA
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if !s.SyncDocument(cur) {
			b.Fatal("formatting swap failed")
		}
		cur, alt = alt, cur
	}
}

func TestParagraphRunsForAndDraftAnchorParagraph(t *testing.T) {
	single, err := NewDocument("doc", "v1", []ParagraphSpec{
		{ID: "p0", Spans: []SpanSpec{{Text: "Hello world"}}},
		{ID: "p1", Spans: []SpanSpec{{Text: "Body"}}},
		{ID: "p2", Spans: []SpanSpec{{Text: "Tail"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	multi, err := NewDocument("doc", "v1", []ParagraphSpec{
		{ID: "p0", Spans: []SpanSpec{{Text: "Hello "}, {Text: "world"}}},
		{ID: "p1", Spans: []SpanSpec{{Text: "Body"}}},
		{ID: "p2", Spans: []SpanSpec{{Text: "Tail"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	shifted, err := NewDocument("doc", "v1", []ParagraphSpec{
		{ID: "p0", Spans: []SpanSpec{{Text: "Hel"}, {Text: "lo world"}}},
		{ID: "p1", Spans: []SpanSpec{{Text: "Body"}}},
		{ID: "p2", Spans: []SpanSpec{{Text: "Tail"}}},
	})
	if err != nil {
		t.Fatal(err)
	}

	var st State
	if st.HasDocument() {
		t.Fatal("zero State reported HasDocument=true")
	}
	st.Reset(multi)
	if !st.HasDocument() {
		t.Fatal("bound State reported HasDocument=false")
	}
	if _, err := st.Add(Range{Start: Position{"p0", 0}, End: Position{"p0", 5}}, "note"); err != nil {
		t.Fatal(err)
	}
	if err := st.Select(multi, Range{Start: Position{"p0", 3}, End: Position{"p0", 8}}); err != nil {
		t.Fatal(err)
	}

	// Project multi-span state onto single-span display doc.
	for _, r := range st.ParagraphRunsFor(single, 0) {
		if r.SpanIndex != 0 {
			t.Fatalf("single-span projection produced out-of-range SpanIndex=%d (%+v)", r.SpanIndex, r)
		}
	}

	// Project single-span state onto multi-span and shifted display docs.
	st.Reset(single)
	if _, err := st.Add(Range{Start: Position{"p0", 0}, End: Position{"p0", 5}}, "note"); err != nil {
		t.Fatal(err)
	}
	shiftedRuns := st.ParagraphRunsFor(shifted, 0)
	if len(shiftedRuns) != 3 || shiftedRuns[0].SpanIndex != 0 || shiftedRuns[0].Text != "Hel" ||
		shiftedRuns[1].SpanIndex != 1 || shiftedRuns[1].Text != "lo" ||
		shiftedRuns[2].SpanIndex != 1 || shiftedRuns[2].Text != " world" {
		t.Fatalf("unexpected shifted projection runs: %+v", shiftedRuns)
	}

	// DraftAnchorParagraph skips trailing zero-width endpoint paragraphs.
	if st.DraftAnchorParagraph() != -1 {
		t.Fatalf("idle DraftAnchorParagraph = %d, want -1", st.DraftAnchorParagraph())
	}
	if err := st.Select(single, Range{Start: Position{"p0", 11}, End: Position{"p2", 0}}); err != nil {
		t.Fatal(err)
	}
	if got := st.DraftAnchorParagraph(); got != 1 {
		t.Fatalf("DraftAnchorParagraph with empty endpoints = %d, want 1", got)
	}
	st.Reset(nil)
	if st.HasDocument() {
		t.Fatal("Reset(nil) kept HasDocument=true")
	}
}
