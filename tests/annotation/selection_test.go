package annotation_test

import (
	"bytes"
	"fmt"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/annotation"
)

func TestRepeatedSelectionReplacesTheFocusedDraft(t *testing.T) {
	d := document(t, "v1")
	var st annotation.State
	st.SetMessage("Overall feedback")
	tt := testkit.New(t, func() {
		annotation.Reader(&st, d, annotation.ReaderOptions{Embedded: true})
	}, testkit.WithSize(480, 600), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	selectText := func() {
		t.Helper()
		if err := st.Select(d, selected("first", 0, 4)); err != nil {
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
	if st.Draft() != "" || !tt.Focused("Annotation comment") {
		t.Fatal("selecting the same text did not clear the draft in the focused editor")
	}
	tt.Type("Replacement")
	if st.Draft() != "Replacement" {
		t.Fatalf("typing after reselecting produced %q", st.Draft())
	}
	tt.Key(0, ui.KeyEscape)
	if tt.HasText("Annotation comment") || st.Draft() != "" {
		t.Fatal("Escape kept the draft open")
	}
	selectText()
	if _, ok := tt.Find("Annotation comment"); !ok || !tt.Focused("Annotation comment") {
		t.Fatal("reselecting after Escape did not reopen and focus the editor")
	}
	st.Cancel()
	st.SetDraft("Uncollected input")
	st.Cancel()
	if st.Draft() != "" || st.Message() != "Overall feedback" || len(st.Notes()) != 0 {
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
	source[0].Spans = []ui.Span{{Text: "Résumé ", Style: s.FontWeight(700)}, {Text: "中文", Style: s.Italic(true)}}
	source[2].Spans = []ui.Span{{Text: "Another", Style: s.Underline(true)}, {Text: " passage", Style: s.FontWeight(600)}}
	styled, err := annotation.NewDocument("document", "v1", source)
	if err != nil {
		t.Fatal(err)
	}
	shown := ui.NewSignal(styled)
	var st annotation.State
	st.Reset(styled)
	across := annotation.Range{Start: annotation.Position{Paragraph: "first", Offset: 4}, End: annotation.Position{Paragraph: "last", Offset: 3}}
	if _, err := st.Add(across, "Across paragraphs"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.Add(selected("first", 2, 8), "Within the first paragraph"); err != nil {
		t.Fatal(err)
	}
	tt := testkit.New(t, func() {
		annotation.Reader(&st, shown.Get, annotation.ReaderOptions{
			Embedded: true,
		})
	}, testkit.WithSize(540, 600), testkit.WithReduceMotion(true))
	base := bytes.Clone(tt.Image().Pix)
	move := func(r annotation.Range) {
		t.Helper()
		if err := st.Select(shown.Peek(), r); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	last := selected("last", 1, 9)
	move(last)
	onLast := bytes.Clone(tt.Image().Pix)
	shown.Set(plain)
	tt.Frame()
	if bytes.Equal(onLast, tt.Image().Pix) {
		t.Fatal("replacing the styled source did not update the reader")
	}
	shown.Set(styled)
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
	st.Cancel()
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
	var st annotation.State
	st.Reset(d)
	add := func(r annotation.Range, comment string) annotation.Note {
		t.Helper()
		n, err := st.Add(r, comment)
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
	tt := testkit.New(t, func() {
		annotation.Reader(&st, d, annotation.ReaderOptions{Embedded: true})
	}, testkit.WithSize(720, 480), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	base := bytes.Clone(tt.Image().Pix)
	move := func(r annotation.Range) []byte {
		t.Helper()
		if err := st.Select(d, r); err != nil {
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
	st.Cancel()
	tt.Frame()
	if !bytes.Equal(base, tt.Image().Pix) {
		t.Fatal("cancel left a draft highlight on the source")
	}
	want := []annotation.Note{outer, first, second}
	f, err := st.Feedback(d)
	if err != nil || !slices.Equal(f.Notes, want) {
		t.Fatalf("feedback after moving the selection = %+v, %v", f, err)
	}
	for i, note := range want {
		if !st.LocateSource(note.ID) {
			t.Fatalf("note %d lost its source", note.ID)
		}
		tt.Frame()
		tt.Frame()
		label := fmt.Sprintf("Open annotation %d", i+1)
		markerNode, found := tt.AccessByRole(ui.RoleButton, label)
		marker := markerNode.Bounds
		source := "Aβ中D"
		if note.ID == outer.ID {
			source = "Start"
		}
		p, ok := tt.Find(source)
		if !found || !ok || !tt.Focused(label) || marker.Y >= p.Y+p.H || p.Y >= marker.Y+marker.H {
			t.Fatalf("note %d did not focus marker %q beside %q: found=%v ok=%v focused=%v marker=%+v p=%+v", note.ID, label, source, found, ok, tt.Focused(label), marker, p)
		}
	}
}
