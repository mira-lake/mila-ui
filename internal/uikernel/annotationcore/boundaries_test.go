package annotationcore

import (
	"strings"
	"testing"
	"unsafe"
)

func TestLocationTokensIdentifyRequests(t *testing.T) {
	var s State
	if s.MatchesLocation(0, false) || s.MarkLocationPlaced(LocationRequest{}) || s.ConsumeLocationIfPlaced(0, false, true) {
		t.Error("zero ID matched without a request")
	}
	s.Reset(formattedDoc(t, 2, 1))
	a := addRange(t, &s, "p", 0, 1)
	b := addRange(t, &s, "p", 1, 2)
	s.LocateNote(a)
	if s.MarkLocationPlaced(LocationRequest{ID: a}) {
		t.Error("accepted a target without a request generation")
	}
	for _, between := range []bool{false, true} {
		s.LocateNote(a)
		old := s.BeginLocationPlacement()
		if between {
			s.LocateNote(b)
		}
		s.LocateNote(a)
		if s.MarkLocationPlaced(old) {
			t.Errorf("accepted stale token with intervening request=%t", between)
		}
		if !s.MarkLocationPlaced(s.BeginLocationPlacement()) || !s.ConsumeLocationIfPlaced(a, false, true) {
			t.Error("current token failed")
		}
	}
}

func TestReaderUnmountClearsClickState(t *testing.T) {
	var s State
	s.BeginClick(1, 2)
	s.ArmClick([]uint64{1})
	s.EndClick(1, 2, false)
	s.UnmountReader()
	if len(s.TakeReadyClick()) != 0 {
		t.Error("ready click crossed reader unmount")
	}
}

func TestInitialDocumentModeUnchanged(t *testing.T) {
	for _, mode := range []string{"", DiffViewDocument} {
		var s State
		if s.SetDiffViewMode(mode) {
			t.Errorf("%q changed initial mode", mode)
		}
	}
}

func TestResolveSelectionContinuity(t *testing.T) {
	d, err := NewDocument("doc", "v1", []ParagraphSpec{
		{ID: "a", Spans: []SpanSpec{{Text: "字符"}}},
		{ID: "b", Spans: []SpanSpec{{Text: "b"}}},
		{ID: "c", Spans: []SpanSpec{{Text: "c"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	a := SelectedSpan{"a", true, "字符", 0, 2}
	b := SelectedSpan{"b", true, "b", 0, 1}
	c := SelectedSpan{"c", true, "c", 0, 1}
	for _, parts := range [][]SelectedSpan{
		{{"a", true, "字符", -1, 1}},
		{{"a", true, "字符", 1, 3}},
		{{"a", true, "字符", 2, 1}},
		{a, c},
		{{"a", true, "字符", 0, 1}, b},
		{a, {"b", true, "b", 1, 1}},
		{a, {"b", true, "b", 0, 0}, c},
	} {
		if _, ok := d.ResolveSelection(parts); ok {
			t.Errorf("accepted %+v", parts)
		}
	}
	a.Start = a.End
	c.End = 0
	trimmed, ok := d.ResolveSelection([]SelectedSpan{a, b, c})
	if !ok {
		t.Fatal("rejected zero-width endpoints")
	}
	wantTrimmed := Range{Start: Position{"b", 0}, End: Position{"b", 1}}
	if trimmed != wantTrimmed {
		t.Fatalf("ResolveSelection did not trim zero-width endpoints: got %+v, want %+v", trimmed, wantTrimmed)
	}
	if _, ok := d.ResolveSelection([]SelectedSpan{a, {ParagraphID: "b", Found: true, Text: "b", Start: 0, End: 0}}); ok {
		t.Error("accepted adjacent all-zero-width selection")
	}
	if _, ok := d.ResolveSelection([]SelectedSpan{{ParagraphID: "a", Found: true, Text: "字符", Start: 1, End: 1}}); ok {
		t.Error("accepted single zero-width span")
	}
}

func TestZeroWidthEndpointNoteAnchorsMarkerOnFirstCoveredParagraph(t *testing.T) {
	d, err := NewDocument("doc", "v1", []ParagraphSpec{
		{ID: "p0", Spans: []SpanSpec{{Text: "Hello world"}}},
		{ID: "p1", Spans: []SpanSpec{{Text: "Body"}}},
		{ID: "p2", Spans: []SpanSpec{{Text: "Tail"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var s State
	s.Reset(d)
	rng := Range{Start: Position{"p0", 11}, End: Position{"p2", 0}}
	if err := s.Select(d, rng); err != nil {
		t.Fatal(err)
	}
	if got := s.DraftAnchorParagraph(); got != 1 {
		t.Fatalf("DraftAnchorParagraph = %d, want 1", got)
	}
	note, err := s.Collect("Fix wording")
	if err != nil {
		t.Fatal(err)
	}
	if got := s.ParagraphMarkers(0); len(got) != 0 {
		t.Fatalf("unhighlighted p0 received markers %v, want empty", got)
	}
	if got := s.ParagraphMarkers(1); len(got) != 1 || s.NoteRecords()[got[0]].ID != note.ID {
		t.Fatalf("highlighted p1 markers = %v, want note %d", got, note.ID)
	}
	if got := s.ParagraphMarkers(2); len(got) != 0 {
		t.Fatalf("unhighlighted p2 received markers %v, want empty", got)
	}

	// Verify local edits on later paragraphs preserve crossing coverage for notes
	// whose marker sits after window.first.
	crossRng := Range{Start: Position{"p0", 11}, End: Position{"p2", 4}}
	crossNote, err := s.Add(crossRng, "Cross to tail")
	if err != nil {
		t.Fatal(err)
	}
	if got := s.ParagraphMarkers(0); len(got) != 0 {
		t.Fatalf("p0 markers after cross note = %v, want empty", got)
	}
	if got := s.ParagraphMarkers(1); len(got) != 2 {
		t.Fatalf("p1 markers after cross note = %v, want 2 markers", got)
	}
	localP2 := addRange(t, &s, "p2", 0, 2)
	runsP2 := s.ParagraphRunsFor(d, 2)
	if len(runsP2) == 0 || len(runsP2[0].Notes) != 2 || runsP2[0].Notes[0] != localP2 || runsP2[0].Notes[1] != crossNote.ID {
		t.Fatalf("local p2 edit lost crossing coverage from zero-width-start note: %+v", runsP2)
	}
}

func TestSingleParagraphQuoteDetachesFromDocumentBackingBuffer(t *testing.T) {
	big := "hello " + strings.Repeat("x", MaxDocumentBytes-6)
	d, err := NewDocument("doc", "v1", []ParagraphSpec{
		{ID: "p0", Spans: []SpanSpec{{Text: big}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	docText := d.Paragraph(0).Text
	base := uintptr(unsafe.Pointer(unsafe.StringData(docText)))
	limit := base + uintptr(len(docText))
	aliasesDoc := func(str string) bool {
		if str == "" {
			return false
		}
		p := uintptr(unsafe.Pointer(unsafe.StringData(str)))
		return p >= base && p < limit
	}

	var s State
	s.Reset(d)
	note, err := s.Add(Range{Start: Position{"p0", 0}, End: Position{"p0", 5}}, "detach")
	if err != nil {
		t.Fatal(err)
	}
	if aliasesDoc(note.Quote) {
		t.Fatal("single-paragraph Note.Quote still aliases full paragraph backing string")
	}
	if aliasesDoc(s.NoteRecords()[0].Preview) {
		t.Fatal("single-word NoteRecord.Preview still aliases full paragraph backing string")
	}
	fb, err := s.Feedback(d, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(fb.Notes) != 1 || aliasesDoc(fb.Notes[0].Quote) {
		t.Fatal("detached Feedback quote still aliases full paragraph backing string")
	}
}

func TestClearBeginAndCanceledEndClickDiscardStaleReadyClick(t *testing.T) {
	var s State

	// ClearClick discards an unconsumed ready click.
	s.BeginClick(10, 10)
	s.ArmClick([]uint64{1})
	s.EndClick(10, 10, false)
	s.ClearClick()
	if got := s.TakeReadyClick(); len(got) != 0 {
		t.Fatalf("ClearClick retained stale clickReady: %v", got)
	}

	// BeginClick discards an unconsumed ready click even if the next gesture cancels.
	s.BeginClick(10, 10)
	s.ArmClick([]uint64{1})
	s.EndClick(10, 10, false)
	s.BeginClick(50, 50)
	s.ArmClick([]uint64{2})
	s.EndClick(50, 50, true)
	if got := s.TakeReadyClick(); len(got) != 0 {
		t.Fatalf("BeginClick + canceled EndClick retained stale clickReady: %v", got)
	}

	// Drag beyond slop discards an unconsumed ready click.
	s.BeginClick(10, 10)
	s.ArmClick([]uint64{1})
	s.EndClick(10, 10, false)
	s.BeginClick(50, 50)
	s.ArmClick([]uint64{2})
	s.EndClick(80, 50, false)
	if got := s.TakeReadyClick(); len(got) != 0 {
		t.Fatalf("BeginClick + out-of-slop EndClick retained stale clickReady: %v", got)
	}
}

func TestSyncDocumentRejectsNilWhenUnbound(t *testing.T) {
	var s State
	if s.SyncDocument(nil) {
		t.Fatal("unbound SyncDocument(nil) = true, want false")
	}
	if s.HasDocument() {
		t.Fatal("unbound SyncDocument(nil) set HasDocument=true")
	}
}

func TestDocumentChecksRemainingSizeFirst(t *testing.T) {
	_, err := NewDocument("doc", "v1", []ParagraphSpec{{ID: "p", Spans: []SpanSpec{{Text: "x"}, {Text: strings.Repeat("a", MaxDocumentBytes-1) + "\xff"}}}})
	if err == nil || !strings.Contains(err.Error(), "256 KiB") {
		t.Errorf("size check error = %v", err)
	}
}

func TestSelectingAnotherNoteRetiresLocation(t *testing.T) {
	var s State
	s.Reset(formattedDoc(t, 3, 1))
	a := addRange(t, &s, "p", 0, 1)
	s.LocateSource(a)
	old := s.BeginLocationPlacement()
	b := addRange(t, &s, "p", 1, 2)
	if s.MarkLocationPlaced(old) {
		t.Error("adding a note kept old location")
	}
	s.LocateSource(a)
	s.MarkLocationPlaced(s.BeginLocationPlacement())
	if !s.BeginEditing(b) || s.ConsumeLocationIfPlaced(a, true, true) {
		t.Error("editing another note kept old location")
	}
}
