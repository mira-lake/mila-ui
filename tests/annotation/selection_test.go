package annotation_test

import (
	"bytes"
	"fmt"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/annotation"
)

func TestRepeatedSelectionReplacesTheFocusedDraft(t *testing.T) {
	d := document(t, "v1")
	var s annotation.State
	s.Message = "Overall feedback"
	tt := ui.NewTester(func(c *ui.Context) {
		annotation.Reader(c, &s, d, annotation.ReaderOptions{Embedded: true, ReduceMotion: true})
	}, 480, 600)
	tt.SetLocale("en")
	selectText := func() {
		t.Helper()
		if err := s.Select(d, selected("first", 0, 4)); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	selectText()
	if err := tt.Click("Annotation comment"); err != nil {
		t.Fatal(err)
	}
	tt.Type("First draft")
	selectText()
	if s.Draft != "" || !tt.Focused("Annotation comment") {
		t.Fatal("selecting the same text did not clear the draft in the focused editor")
	}
	tt.Type("Replacement")
	if s.Draft != "Replacement" {
		t.Fatalf("typing after reselecting produced %q", s.Draft)
	}
	tt.Key(0, ui.KeyEscape)
	if tt.HasText("Annotation comment") || s.Draft != "" {
		t.Fatal("Escape kept the draft open")
	}
	selectText()
	if _, ok := tt.Find("Annotation comment"); !ok || tt.Focused("Annotation comment") {
		t.Fatal("reselecting after Escape did not reopen the editor with focus on the reader")
	}
	s.Cancel()
	s.Draft = "Uncollected input"
	s.Cancel()
	if s.Draft != "" || s.Message != "Overall feedback" || len(s.Notes()) != 0 {
		t.Fatal("cancel without a selection did not clear just the draft")
	}
}

func TestSelectionRestoresStyledOverlaps(t *testing.T) {
	source := []annotation.Paragraph{
		{ID: "first", Spans: []ui.Span{{Text: "Résumé 中文"}}},
		{ID: "blank"},
		{ID: "last", Spans: []ui.Span{{Text: "Another passage"}}},
	}
	plain, err := annotation.NewDocument("document", "v1", source)
	if err != nil {
		t.Fatal(err)
	}
	source[0].Spans = []ui.Span{{Text: "Résumé ", Weight: 700}, {Text: "中文", Italic: true}}
	source[2].Spans = []ui.Span{{Text: "Another", Underline: true}, {Text: " passage", Weight: 600}}
	styled, err := annotation.NewDocument("document", "v1", source)
	if err != nil {
		t.Fatal(err)
	}
	shown := styled
	var s annotation.State
	s.Reset(shown)
	across := annotation.Range{Start: annotation.Position{Paragraph: "first", Offset: 4}, End: annotation.Position{Paragraph: "last", Offset: 3}}
	if _, err := s.Add(across, "Across paragraphs"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Add(selected("first", 2, 8), "Within the first paragraph"); err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(func(c *ui.Context) {
		annotation.Reader(c, &s, shown, annotation.ReaderOptions{Embedded: true, ReduceMotion: true})
	}, 540, 600)
	base := bytes.Clone(tt.Image().Pix)
	move := func(r annotation.Range) {
		t.Helper()
		if err := s.Select(shown, r); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	last := selected("last", 1, 9)
	move(last)
	onLast := bytes.Clone(tt.Image().Pix)
	shown = plain
	tt.Frame()
	if bytes.Equal(onLast, tt.Image().Pix) {
		t.Fatal("replacing the styled source did not update the reader")
	}
	shown = styled
	tt.Frame()
	if !bytes.Equal(onLast, tt.Image().Pix) {
		t.Fatal("restoring the styled source changed the visible selection")
	}
	move(selected("first", 3, 8))
	move(across)
	move(last)
	if !bytes.Equal(onLast, tt.Image().Pix) {
		t.Fatal("moving the draft left a different highlight on the same source")
	}
	s.Cancel()
	tt.Frame()
	if !bytes.Equal(base, tt.Image().Pix) {
		t.Fatal("cancel did not restore the collected highlights and source styles")
	}
}

func TestZeroWidthSelectionEndpointsKeepSourceMarkers(t *testing.T) {
	d, err := annotation.NewDocument("document", "v1", []annotation.Paragraph{
		{ID: "first", Spans: []ui.Span{{Text: "Start"}}},
		{ID: "body", Spans: []ui.Span{{Text: "Aβ中D"}}},
		{ID: "last", Spans: []ui.Span{{Text: "End"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var s annotation.State
	s.Reset(d)
	add := func(r annotation.Range, comment string) annotation.Note {
		t.Helper()
		n, err := s.Add(r, comment)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	inner := selected("body", 1, 3)
	first := add(inner, "First comment")
	second := add(inner, "Second comment")
	between := annotation.Range{Start: annotation.Position{Paragraph: "first", Offset: 5}, End: annotation.Position{Paragraph: "last"}}
	outer := add(between, "Across paragraphs")
	tt := ui.NewTester(func(c *ui.Context) {
		annotation.Reader(c, &s, d, annotation.ReaderOptions{Embedded: true, ReduceMotion: true})
	}, 720, 480)
	tt.SetLocale("en")
	base := bytes.Clone(tt.Image().Pix)
	move := func(r annotation.Range) []byte {
		t.Helper()
		if err := s.Select(d, r); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		return tt.Image().Pix
	}
	body := bytes.Clone(move(selected("body", 0, 4)))
	wide := between
	wide.Start.Offset, wide.End.Offset = 3, 1
	all := bytes.Clone(move(wide))
	if bytes.Equal(all, body) {
		t.Fatal("extending the selection did not highlight the endpoint paragraphs")
	}
	if !bytes.Equal(move(between), body) {
		t.Fatal("the empty endpoints retained highlights outside the middle paragraph")
	}
	if !bytes.Equal(move(wide), all) {
		t.Fatal("extending the selection again did not restore the endpoint highlights")
	}
	s.Cancel()
	tt.Frame()
	if !bytes.Equal(base, tt.Image().Pix) {
		t.Fatal("cancel left a draft highlight on the source")
	}
	want := []annotation.Note{outer, first, second}
	f, err := s.Feedback(d)
	if err != nil || !slices.Equal(f.Notes, want) {
		t.Fatalf("feedback after moving the selection = %+v, %v", f, err)
	}
	for i, note := range want {
		if !s.LocateSource(note.ID) {
			t.Fatalf("note %d lost its source", note.ID)
		}
		tt.Frame()
		tt.Frame()
		label := fmt.Sprintf("Open annotation %d", i+1)
		marker, found := tt.Find(label)
		source := "Aβ中D"
		if note.ID == outer.ID {
			source = "Start"
		}
		p, ok := tt.Find(source)
		if !found || !ok || !tt.Focused(label) || marker.Y >= p.Y+p.H || p.Y >= marker.Y+marker.H {
			t.Fatalf("note %d did not focus marker %q beside %q", note.ID, label, source)
		}
	}
}
