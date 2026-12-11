package annotationcore

import (
	"errors"
	"math"
	"slices"
	"testing"
)

func TestStateLifecycleCRUDAndFeedback(t *testing.T) {
	d1, err := NewDocument("doc", "v1", []ParagraphSpec{
		{ID: "p1", Spans: []SpanSpec{{Text: "Alpha beta"}}},
		{ID: "p2", Spans: []SpanSpec{{Text: "Gamma delta"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	d2, err := NewDocument("doc", "v2", []ParagraphSpec{
		{ID: "p1", Spans: []SpanSpec{{Text: "Alpha beta"}}},
	})
	if err != nil {
		t.Fatal(err)
	}

	var s State
	// Unbound Select failures must not bind document.
	if err := s.Select(nil, Range{}); err == nil {
		t.Fatal("Select(nil) succeeded")
	}
	if err := s.Select(d1, Range{Start: Position{"p1", 0}, End: Position{"p1", 99}}); err == nil {
		t.Fatal("invalid Select succeeded")
	}
	if s.SameDocument(d1) {
		t.Fatal("failed Select bound document")
	}

	// Collect without selection fails.
	if _, err := s.Collect("text"); err == nil {
		t.Fatal("Collect without selection succeeded")
	}

	// Valid Select binds document and arms open+focusInput.
	if err := s.Select(d1, Range{Start: Position{"p1", 0}, End: Position{"p1", 5}}); err != nil {
		t.Fatal(err)
	}
	if !s.SameDocument(d1) || !s.HasOpenSelection() || !*s.OpenPtr() {
		t.Fatal("Select did not bind or open selection")
	}
	if !s.ConsumeFocusInput() || s.ConsumeFocusInput() {
		t.Fatal("ConsumeFocusInput was not strictly one-shot")
	}
	s.ClearFocusInput()

	// Select against different revision returns ErrDocumentChanged.
	if err := s.Select(d2, Range{Start: Position{"p1", 0}, End: Position{"p1", 5}}); !errors.Is(err, ErrDocumentChanged) {
		t.Fatalf("Select on changed doc = %v, want ErrDocumentChanged", err)
	}

	// Failed Collect keeps selection open and does not advance serial.
	if _, err := s.Collect("   \n"); err == nil || !s.HasOpenSelection() {
		t.Fatal("blank Collect succeeded or closed selection")
	}
	if _, err := s.Collect("\xff"); err == nil || !s.HasOpenSelection() {
		t.Fatal("invalid UTF-8 Collect succeeded")
	}

	// Successful Collect closes selection and creates note #1.
	n1, err := s.Collect("First note")
	if err != nil || n1.ID != 1 || s.HasOpenSelection() {
		t.Fatalf("Collect = (%+v, %v), open=%v", n1, err, s.HasOpenSelection())
	}

	// Stable record address across document-order insertion and sorting.
	rec1Addr := s.NoteRecords()[0]
	n2, err := s.Add(Range{Start: Position{"p2", 0}, End: Position{"p2", 5}}, "Second")
	if err != nil {
		t.Fatal(err)
	}
	n0, err := s.Add(Range{Start: Position{"p1", 0}, End: Position{"p1", 3}}, "Earlier")
	if err != nil {
		t.Fatal(err)
	}
	n1Tie, err := s.Add(Range{Start: Position{"p1", 0}, End: Position{"p1", 5}}, "Tie")
	if err != nil {
		t.Fatal(err)
	}
	wantOrder := []uint64{n0.ID, n1.ID, n1Tie.ID, n2.ID}
	gotNotes := s.Notes()
	for i, id := range wantOrder {
		if gotNotes[i].ID != id {
			t.Fatalf("order[%d] = %d, want %d (all=%+v)", i, gotNotes[i].ID, id, gotNotes)
		}
	}
	if s.NoteRecords()[1] != rec1Addr {
		t.Fatal("NoteRecord pointer address changed across sort")
	}

	// NoteByID, Update, ToggleExpanded, BeginEditing, FinishEditing.
	if got, ok := s.NoteByID(n1.ID); !ok || got.Comment != "First note" {
		t.Fatalf("NoteByID(%d) = (%+v, %v)", n1.ID, got, ok)
	}
	if _, ok := s.NoteByID(999); ok {
		t.Fatal("NoteByID(999) found")
	}
	if s.Update(n1.ID, "\xff") || s.Update(999, "ok") {
		t.Fatal("invalid Update succeeded")
	}
	if !s.Update(n1.ID, "") {
		t.Fatal("blank Update rejected")
	}
	if !s.ToggleExpanded(n1.ID) || !rec1Addr.Expanded || s.ToggleExpanded(999) {
		t.Fatal("ToggleExpanded failed")
	}
	if s.BeginEditing(999) || !s.BeginEditing(n1.ID) || s.EditingID() != n1.ID || s.SelectedID() != n1.ID {
		t.Fatal("BeginEditing state mismatch")
	}
	if prev := s.FinishEditing(); prev != n1.ID || s.EditingID() != 0 {
		t.Fatalf("FinishEditing = %d, editing=%d", prev, s.EditingID())
	}

	// Feedback omits blank comment, rejects changed doc, rejects all-blank.
	if !s.HasSubmittableFeedback("") {
		t.Fatal("HasSubmittableFeedback false with nonblank notes")
	}
	fb, err := s.Feedback(d1, "Overall")
	if err != nil || len(fb.Notes) != 3 || fb.Message != "Overall" {
		t.Fatalf("Feedback = (%+v, %v)", fb, err)
	}
	if _, err := s.Feedback(d2, "Overall"); !errors.Is(err, ErrDocumentChanged) {
		t.Fatalf("changed-doc Feedback = %v", err)
	}

	// Remove clears matching selected/editing/location and preserves others.
	s.BeginEditing(n1.ID)
	s.LocateSource(n1.ID)
	if !s.Remove(n1.ID) || s.Remove(n1.ID) {
		t.Fatal("Remove return value wrong")
	}
	if s.SelectedID() != 0 || s.EditingID() != 0 || s.MatchesLocation(n1.ID, true) {
		t.Fatal("Remove did not clear selected/editing/location")
	}

	// Notice & capture & diff view mode helpers.
	if s.ShouldShowReviewNotice(d1) {
		t.Fatal("ShouldShowReviewNotice true on same document")
	}
	if !s.ShouldShowReviewNotice(d2) {
		t.Fatal("ShouldShowReviewNotice false on changed document with hidden reader")
	}
	if !s.SetReaderNoticeVisible(true) || s.SetReaderNoticeVisible(true) {
		t.Fatal("SetReaderNoticeVisible rising edge wrong")
	}
	if s.ShouldShowReviewNotice(d2) {
		t.Fatal("ShouldShowReviewNotice true while reader owns notice")
	}
	s.UnmountReader()
	if !s.ShouldShowReviewNotice(d2) {
		t.Fatal("UnmountReader did not release reader notice ownership")
	}

	s.RequestCapture()
	if !s.TakeCapture() || s.TakeCapture() {
		t.Fatal("RequestCapture/TakeCapture not one-shot")
	}

	if s.IsDiffView() {
		t.Fatal("initial IsDiffView should be false")
	}
	modePtr := s.DiffViewModePtr()
	if *modePtr != DiffViewDocument {
		t.Fatalf("default diff view = %q", *modePtr)
	}
	*modePtr = DiffViewDiff
	if !s.IsDiffView() {
		t.Fatal("IsDiffView false after switching to diff")
	}

	// Reset clears all notes/mode/state but preserves monotonic serial.
	s.Reset(d1)
	if s.Notes() != nil || s.HasSubmittableFeedback("  ") || s.IsDiffView() {
		t.Fatal("Reset did not clear state")
	}
	if !s.HasSubmittableFeedback("Message only") {
		t.Fatal("HasSubmittableFeedback false with overall message")
	}
	if _, err := s.Feedback(d1, "   "); err == nil {
		t.Fatal("empty Feedback accepted")
	}
	nAfter, err := s.Add(Range{Start: Position{"p1", 0}, End: Position{"p1", 5}}, "After reset")
	if err != nil || nAfter.ID <= n1Tie.ID {
		t.Fatalf("Reset reused serial: got %d, prev max %d", nAfter.ID, n1Tie.ID)
	}
	s.Reset(nil)
	if s.SameDocument(d1) || s.ParagraphRuns(0) != nil {
		t.Fatal("Reset(nil) did not unbind")
	}
}

func TestLocationAndHighlightClickState(t *testing.T) {
	d, err := NewDocument("doc", "v1", []ParagraphSpec{
		{ID: "p1", Spans: []SpanSpec{{Text: "Alpha beta gamma"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var s State
	s.Reset(d)
	n1, _ := s.Add(Range{Start: Position{"p1", 0}, End: Position{"p1", 16}}, "Outer")
	n2, _ := s.Add(Range{Start: Position{"p1", 0}, End: Position{"p1", 5}}, "Inner")

	// Unknown note location fails.
	if s.LocateSource(999) || s.LocateNote(999) {
		t.Fatal("Locate succeeded for unknown ID")
	}

	// Two-phase placement: DrawOver marks placed, next build consumes.
	if !s.LocateSource(n1.ID) || !s.MatchesLocation(n1.ID, true) || s.MatchesLocation(n1.ID, false) {
		t.Fatal("LocateSource did not arm location")
	}
	if s.ConsumeLocationIfPlaced(n1.ID, true, true) {
		t.Fatal("unplaced location consumed prematurely")
	}
	tok := s.BeginLocationPlacement()
	if !s.MarkLocationPlaced(tok) {
		t.Fatal("MarkLocationPlaced rejected matching token")
	}
	if s.MarkLocationPlaced(tok) {
		t.Fatal("MarkLocationPlaced accepted duplicate mark")
	}
	if s.ConsumeLocationIfPlaced(n1.ID, true, false) {
		t.Fatal("location consumed with zero bounds")
	}
	if !s.ConsumeLocationIfPlaced(n1.ID, true, true) {
		t.Fatal("placed location not consumed")
	}
	if s.MatchesLocation(n1.ID, true) {
		t.Fatal("consumed location remained active")
	}

	// Superseded token is rejected.
	s.LocateNote(n1.ID)
	staleTok := s.BeginLocationPlacement()
	s.LocateNote(n2.ID)
	if s.MarkLocationPlaced(staleTok) {
		t.Fatal("stale placement token marked new location")
	}

	// Highlight click slop and cancellation.
	s.BeginClick(10, 20)
	s.ArmClick([]uint64{n2.ID, n1.ID})
	s.EndClick(14, 20, false) // dx=4, dy=0 -> 16 <= 16 (accepted)
	got := s.TakeReadyClick()
	if !slices.Equal(got, []uint64{n2.ID, n1.ID}) || s.TakeReadyClick() != nil {
		t.Fatalf("TakeReadyClick = %v", got)
	}

	// Exceeding slop radius, canceled, ClearClick, and NaN do not emit ready clicks.
	s.BeginClick(10, 20)
	s.ArmClick([]uint64{n2.ID})
	s.EndClick(14.1, 20, false)
	if s.TakeReadyClick() != nil {
		t.Fatal("drag outside slop emitted click")
	}
	s.BeginClick(10, 20)
	s.ArmClick([]uint64{n2.ID})
	s.EndClick(10, 20, true)
	if s.TakeReadyClick() != nil {
		t.Fatal("canceled click emitted ready")
	}
	s.BeginClick(10, 20)
	s.ArmClick([]uint64{n2.ID})
	s.ClearClick()
	s.EndClick(10, 20, false)
	if s.TakeReadyClick() != nil {
		t.Fatal("cleared click emitted ready")
	}
	s.BeginClick(float32(math.NaN()), 20)
	s.ArmClick([]uint64{n2.ID})
	s.EndClick(10, 20, false)
	if s.TakeReadyClick() != nil {
		t.Fatal("NaN click origin emitted ready")
	}

	// PickNoteClick cycles through live IDs and skips removed IDs.
	s.LocateNote(n1.ID) // selected = n1
	candidates := []uint64{999, n2.ID, 888, n1.ID}
	if pick := s.PickNoteClick(candidates); pick != n2.ID {
		t.Fatalf("wrap pick = %d, want %d", pick, n2.ID)
	}
	s.LocateNote(n2.ID) // selected = n2
	if pick := s.PickNoteClick(candidates); pick != n1.ID {
		t.Fatalf("next pick = %d, want %d", pick, n1.ID)
	}
	if pick := s.PickNoteClick([]uint64{888, 999}); pick != 0 {
		t.Fatalf("all-missing pick = %d, want 0", pick)
	}
	if pick := s.PickNoteClick(nil); pick != 0 {
		t.Fatalf("empty candidates pick = %d, want 0", pick)
	}
}

func TestPickNoteClickLargeOverlapWithRemovedAndUnknownIDs(t *testing.T) {
	d, err := NewDocument("doc", "v1", []ParagraphSpec{
		{ID: "p1", Spans: []SpanSpec{{Text: "01234567890123456789"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var s State
	s.Reset(d)

	const total = 200
	added := make([]uint64, 0, total)
	for i := range total {
		n, err := s.Add(Range{Start: Position{"p1", 0}, End: Position{"p1", 10}}, "overlap")
		if err != nil {
			t.Fatalf("add %d: %v", i, err)
		}
		added = append(added, n.ID)
	}
	// Remove every even-indexed note so half the candidates become stale.
	liveExpected := make([]uint64, 0, total/2)
	for i, id := range added {
		if i%2 == 0 {
			if !s.Remove(id) {
				t.Fatalf("remove %d failed", id)
			}
		} else {
			liveExpected = append(liveExpected, id)
		}
	}
	// Interleave unknown IDs, removed IDs, and live IDs in candidate order.
	candidates := make([]uint64, 0, total+50)
	for i, id := range added {
		if i%4 == 0 {
			candidates = append(candidates, uint64(900000+i))
		}
		candidates = append(candidates, id)
	}

	// Unselected (or selected not in candidates) picks first live candidate.
	s.LocateNote(liveExpected[0])
	if got := s.PickNoteClick(candidates); got != liveExpected[1] {
		t.Fatalf("after first live (%d) picked %d, want %d", liveExpected[0], got, liveExpected[1])
	}
	// Middle live note advances to the next live note, skipping removed and unknown IDs.
	mid := len(liveExpected) / 2
	s.LocateNote(liveExpected[mid])
	if got := s.PickNoteClick(candidates); got != liveExpected[mid+1] {
		t.Fatalf("after mid live (%d) picked %d, want %d", liveExpected[mid], got, liveExpected[mid+1])
	}
	// Last live note wraps around to the first live note.
	s.LocateNote(liveExpected[len(liveExpected)-1])
	if got := s.PickNoteClick(candidates); got != liveExpected[0] {
		t.Fatalf("after last live picked %d, want wrap to %d", got, liveExpected[0])
	}
	// Empty note set returns 0 immediately.
	s.Reset(d)
	if got := s.PickNoteClick(candidates); got != 0 {
		t.Fatalf("empty state picked %d, want 0", got)
	}
}

func TestAlignRevision(t *testing.T) {
	oldDoc, _ := NewDocument("plan", "v1", []ParagraphSpec{
		{ID: "keep1", Heading: 1, Spans: []SpanSpec{{Text: "Title"}}},
		{ID: "rem1", Spans: []SpanSpec{{Text: "Gone before keep2"}}},
		{ID: "moved", Spans: []SpanSpec{{Text: "Moved down"}}},
		{ID: "keep2", Spans: []SpanSpec{{Text: "Old body"}}},
		{ID: "rem2", Spans: []SpanSpec{{Text: "Trailing removed"}}},
	})
	newDoc, _ := NewDocument("plan", "v2", []ParagraphSpec{
		{ID: "keep1", Heading: 1, Spans: []SpanSpec{{Text: "Title"}}},
		{ID: "add1", Spans: []SpanSpec{{Text: "Inserted"}}},
		{ID: "keep2", Spans: []SpanSpec{{Text: "New body"}}},
		{ID: "moved", Spans: []SpanSpec{{Text: "Moved down"}}},
	})

	if rows := AlignRevision(nil, newDoc, nil); len(rows) != 0 {
		t.Fatalf("AlignRevision(nil, new) = %+v", rows)
	}
	if rows := AlignRevision(oldDoc, nil, nil); len(rows) != 0 {
		t.Fatalf("AlignRevision(old, nil) = %+v", rows)
	}

	rows := AlignRevision(oldDoc, newDoc, nil)
	type summary struct {
		kind   DiffRowKind
		id     string
		oldIdx int
		newIdx int
	}
	want := []summary{
		{DiffUnchanged, "keep1", 0, 0},
		{DiffAdded, "add1", -1, 1},
		{DiffRemoved, "rem1", 1, -1},
		{DiffChanged, "keep2", 3, 2},
		{DiffUnchanged, "moved", 2, 3},
		{DiffRemoved, "rem2", 4, -1},
	}
	if len(rows) != len(want) {
		t.Fatalf("len(rows) = %d, want %d: %+v", len(rows), len(want), rows)
	}
	for i, w := range want {
		r := rows[i]
		if r.Kind != w.kind || r.ParagraphID != w.id || r.OldIndex != w.oldIdx || r.NewIndex != w.newIdx {
			t.Fatalf("row[%d] = %+v, want %+v", i, r, w)
		}
	}
}

func TestAlignRevisionClearsStaleScratchOnShorterReuseAndNil(t *testing.T) {
	longOld, _ := NewDocument("plan", "v1", []ParagraphSpec{
		{ID: "p0", Spans: []SpanSpec{{Text: "old zero"}}},
		{ID: "p1", Spans: []SpanSpec{{Text: "old one"}}},
		{ID: "p2", Spans: []SpanSpec{{Text: "old two"}}},
		{ID: "p3", Spans: []SpanSpec{{Text: "old three"}}},
		{ID: "p4", Spans: []SpanSpec{{Text: "old four"}}},
	})
	longNew, _ := NewDocument("plan", "v2", []ParagraphSpec{
		{ID: "p0", Spans: []SpanSpec{{Text: "new zero"}}},
		{ID: "p1", Spans: []SpanSpec{{Text: "new one"}}},
		{ID: "p2", Spans: []SpanSpec{{Text: "new two"}}},
		{ID: "p3", Spans: []SpanSpec{{Text: "new three"}}},
		{ID: "p4", Spans: []SpanSpec{{Text: "new four"}}},
	})
	shortDoc, _ := NewDocument("plan", "v3", []ParagraphSpec{
		{ID: "only", Spans: []SpanSpec{{Text: "short"}}},
	})

	scratch := make([]DiffRow, 0, 8)
	first := AlignRevision(longOld, longNew, scratch)
	if len(first) != 5 {
		t.Fatalf("len(first) = %d, want 5", len(first))
	}
	prevCap := cap(first)

	// Shorter reuse must preserve scratch capacity while zeroing all tail slots.
	shorter := AlignRevision(shortDoc, shortDoc, first)
	if len(shorter) != 1 || cap(shorter) != prevCap {
		t.Fatalf("shorter len/cap = %d/%d, want 1/%d", len(shorter), cap(shorter), prevCap)
	}
	full := shorter[:cap(shorter)]
	for i := 1; i < len(full); i++ {
		if full[i] != (DiffRow{}) {
			t.Fatalf("stale tail slot %d not zeroed after shorter reuse: %+v", i, full[i])
		}
	}

	// Nil-document early-return path must also clear every slot while keeping capacity.
	empty := AlignRevision(nil, shortDoc, shorter)
	if len(empty) != 0 || cap(empty) != prevCap {
		t.Fatalf("nil-old len/cap = %d/%d, want 0/%d", len(empty), cap(empty), prevCap)
	}
	for i, row := range empty[:cap(empty)] {
		if row != (DiffRow{}) {
			t.Fatalf("stale slot %d retained after AlignRevision(nil, doc): %+v", i, row)
		}
	}
}

func TestCommentInputCompositionGating(t *testing.T) {
	t.Run("direct_native_mark_resolution", func(t *testing.T) {
		var in CommentInput
		f1 := in.BeginFrame(true, false)
		f1.RecordKeyDown(ChordCtrlEnter)
		// Direct text client becomes composing without surface event.
		f2 := in.BeginFrame(true, true)
		if f2.TakeShortcut(ChordCtrlEnter) {
			t.Fatal("direct native composition did not suppress shortcut")
		}
	})

	t.Run("keydown_before_compose_preserved", func(t *testing.T) {
		var in CommentInput
		f1 := in.BeginFrame(true, false)
		f1.RecordKeyDown(ChordEscape)
		f1.RecordCompose("中文")
		if !f1.Composing() {
			t.Fatal("Composing() false after RecordCompose")
		}
		f2 := in.BeginFrame(true, true)
		if !f2.TakeShortcut(ChordEscape) {
			t.Fatal("later compose invalidated earlier Escape press")
		}
	})

	t.Run("candidate_key_then_commit_then_shortcut_in_one_batch", func(t *testing.T) {
		var in CommentInput
		f1 := in.BeginFrame(true, true)
		f1.RecordKeyDown(ChordCtrlEnter)
		f1.RecordText()
		if f1.Composing() {
			t.Fatal("Composing() still true after RecordText")
		}
		f1.RecordKeyDown(ChordSuperEnter)

		f2 := in.BeginFrame(true, false)
		if f2.TakeShortcut(ChordCtrlEnter) {
			t.Fatal("candidate key during composition confirmed")
		}
		if !f2.TakeShortcut(ChordSuperEnter) {
			t.Fatal("post-commit shortcut in same batch was dropped")
		}
		// Missing chord returns false.
		if f2.TakeShortcut(ChordEscape) {
			t.Fatal("unrecorded Escape matched")
		}
	})

	t.Run("unfocused_clears_deferred_and_drag_cancel_escape", func(t *testing.T) {
		var in CommentInput
		f1 := in.BeginFrame(true, false)
		f1.RecordKeyDown(ChordEscape) // Consumed by SDK drag cancel, never routed to TakeShortcut.
		f2 := in.BeginFrame(true, false)
		f2.RecordKeyDown(ChordCtrlEnter)
		f2.RecordCompose("中")
		f3 := in.BeginFrame(true, true)
		if !f3.TakeShortcut(ChordCtrlEnter) {
			t.Fatal("drag-cancel Escape interfered with subsequent shortcut")
		}

		// Defer one key, then lose focus before it routes.
		f4 := in.BeginFrame(true, false)
		f4.RecordKeyDown(ChordCtrlEnter)
		f4.RecordKeyDown(ChordEscape)
		f5 := in.BeginFrame(true, false)
		if !f5.TakeShortcut(ChordCtrlEnter) {
			t.Fatal("first shortcut failed")
		}
		f6 := in.BeginFrame(false, false)
		if f6.TakeShortcut(ChordEscape) {
			t.Fatal("unfocused frame retained deferred shortcut")
		}
	})

	t.Run("pointer_press_mark_and_keyboard_click", func(t *testing.T) {
		var in CommentInput
		// Commit while pointer is pressed keeps press-time composing mark.
		f1 := in.BeginFrame(true, true)
		f1.PointerDown()
		f1.RecordText()
		f1.PointerUp(false)
		f2 := in.BeginFrame(true, false)
		if f2.AllowClick(false) {
			t.Fatal("click started during composition was allowed after commit")
		}

		// Canceled pointer up falls back to keyboard/a11y currentComposing.
		f3 := in.BeginFrame(true, true)
		f3.PointerDown()
		f3.PointerUp(true)
		f4 := in.BeginFrame(true, false)
		if !f4.AllowClick(false) {
			t.Fatal("keyboard activation blocked after canceled pointer press")
		}
		if f4.AllowClick(true) {
			t.Fatal("keyboard activation allowed while composing")
		}
	})
}
