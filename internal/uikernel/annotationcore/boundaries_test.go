package annotationcore

import (
	"strings"
	"testing"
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
	if _, ok := d.ResolveSelection([]SelectedSpan{a, b, c}); !ok {
		t.Error("rejected zero-width endpoints")
	}
}

func TestDocumentChecksRemainingSizeFirst(t *testing.T) {
	_, err := NewDocument("doc", "v1", []ParagraphSpec{{ID: "p", Spans: []SpanSpec{{Text: "x"}, {Text: strings.Repeat("a", MaxDocumentBytes-1) + "\xff"}}}})
	if err == nil || !strings.Contains(err.Error(), "256 KiB") {
		t.Errorf("size check error = %v", err)
	}
}
