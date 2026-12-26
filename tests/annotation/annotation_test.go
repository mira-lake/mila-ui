package annotation_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/annotation"
)

func document(t *testing.T, revision string) *annotation.Document {
	t.Helper()
	d, err := annotation.NewDocument("document", revision, []annotation.Paragraph{
		{ID: "first", Spans: []ui.Span{{Text: "Same "}, {Text: "text.", Style: s.FontWeight(600)}}},
		{ID: "second", Spans: []ui.Span{{Text: "Same text. 中文 e\u0301 👩‍💻\r\n"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func selected(paragraph string, from, to int) annotation.Range {
	return annotation.Range{Start: annotation.Position{Paragraph: paragraph, Offset: from}, End: annotation.Position{Paragraph: paragraph, Offset: to}}
}

func TestExactSourceAndDetachedFeedback(t *testing.T) {
	d := document(t, "v1")
	var st annotation.State
	st.Reset(d)
	note, err := st.Add(selected("second", 0, 10), "Keep this passage.")
	if err != nil || note.Quote != "Same text." || note.Range.Start.Paragraph != "second" {
		t.Fatalf("wrong repeated occurrence: %+v, %v", note, err)
	}
	notes := st.Notes()
	notes[0].Comment = "mutated"
	if st.Notes()[0].Comment != "Keep this passage." {
		t.Fatal("notes exposed mutable state")
	}
	st.SetMessage("Overall opinion")
	feedback, err := st.Feedback(d)
	if err != nil || feedback.DocumentID != "document" || feedback.Revision != "v1" || len(feedback.Notes) != 1 {
		t.Fatalf("bad feedback: %+v, %v", feedback, err)
	}
	feedback.Notes[0].Comment = "detached"
	if !st.Update(note.ID, "") {
		t.Fatal("could not edit comment")
	}
	feedback, err = st.Feedback(d)
	if err != nil || len(feedback.Notes) != 0 || st.Notes()[0].Comment != "" {
		t.Fatal("blank editing comment was lost or sent")
	}
	st.SetMessage("")
	if _, err = st.Feedback(d); err == nil {
		t.Fatal("blank feedback submitted")
	}
	if !st.Remove(note.ID) || st.Remove(note.ID) || st.Notes() != nil {
		t.Fatal("remove did not release one note")
	}
}

func TestCrossParagraphUnicodeAndVersionBinding(t *testing.T) {
	d := document(t, "v1")
	r := annotation.Range{Start: annotation.Position{Paragraph: "first", Offset: 5}, End: annotation.Position{Paragraph: "second", Offset: 12}}
	quote, err := d.Quote(r)
	if err != nil || quote != "text.\n\nSame text. 中" {
		t.Fatalf("wrong cross-paragraph quote: %q, %v", quote, err)
	}
	var st annotation.State
	st.Reset(d)
	if err := st.Select(d, r); err != nil {
		t.Fatal(err)
	}
	st.SetDraft("Change the second occurrence.")
	note, err := st.Collect()
	if err != nil || note.Quote != quote || st.Draft() != "" {
		t.Fatal("selection did not collect")
	}
	if _, err := st.Feedback(document(t, "v2")); !errors.Is(err, annotation.ErrDocumentChanged) {
		t.Fatal("notes attached to a new revision")
	}
	changed, err := annotation.NewDocument("document", "v1", []annotation.Paragraph{{ID: "first", Spans: []ui.Span{{Text: "Different source"}}}})
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Select(changed, selected("first", 0, 4)); !errors.Is(err, annotation.ErrDocumentChanged) {
		t.Fatal("same revision with changed content bypassed validation")
	}
	if len(st.Notes()) != 1 {
		t.Fatal("source conflict discarded previous notes")
	}
	st.Reset(document(t, "v2"))
	newNote, err := st.Add(selected("first", 0, 4), "New note")
	if err != nil || newNote.ID <= note.ID {
		t.Fatal("reset reused note identity")
	}
}

func TestDocumentSnapshotAndValidation(t *testing.T) {
	spans := []ui.Span{{Text: "Original"}}
	d, err := annotation.NewDocument("id", "v1", []annotation.Paragraph{{ID: "p", Spans: spans}})
	if err != nil {
		t.Fatal(err)
	}
	spans[0].Text = "mutated"
	if quote, err := d.Quote(selected("p", 0, 8)); err != nil || quote != "Original" {
		t.Fatal("document exposed caller span slice")
	}
	tooMany := make([]annotation.Paragraph, 513)
	for i := range tooMany {
		tooMany[i] = annotation.Paragraph{ID: fmt.Sprintf("p-%d", i), Spans: []ui.Span{{Text: "x"}}}
	}
	for _, paragraphs := range [][]annotation.Paragraph{
		nil, tooMany, {{ID: ""}}, {{ID: "p"}, {ID: "p"}}, {{ID: "p", Spans: []ui.Span{{Text: "\xff"}}}}, {{ID: "p", Spans: []ui.Span{{Text: strings.Repeat("x", (256<<10)+1)}}}},
	} {
		if _, err := annotation.NewDocument("id", "v1", paragraphs); err == nil {
			t.Fatal("invalid document accepted")
		}
	}
	huge := make([]annotation.Paragraph, 10000)
	if allocs := testing.AllocsPerRun(50, func() {
		if _, err := annotation.NewDocument("id", "v1", huge); err == nil {
			t.Fatal("over-limit paragraph slice accepted")
		}
	}); allocs > 2 {
		t.Fatalf("over-limit NewDocument allocated %v times/op, want <= 2", allocs)
	}
	var st annotation.State
	st.Reset(d)
	for _, r := range []annotation.Range{selected("unknown", 0, 1), selected("p", -1, 2), selected("p", 1, 1), selected("p", 0, 9)} {
		if _, err := st.Add(r, "comment"); err == nil {
			t.Fatal("invalid selection accepted")
		}
	}
	if _, err := st.Add(selected("p", 0, 3), "  \n"); err == nil {
		t.Fatal("blank comment accepted")
	}
}

func TestFailedCollectionKeepsSelectionDraftAndIdentity(t *testing.T) {
	d := document(t, "v1")
	var st annotation.State
	if err := st.Select(d, selected("first", 0, 4)); err != nil {
		t.Fatal(err)
	}
	st.SetDraft("  \n")
	if _, err := st.Collect(); err == nil || st.Draft() != "  \n" || len(st.Notes()) != 0 {
		t.Fatal("invalid collection changed the current draft or notes")
	}
	st.SetDraft("A corrected current opinion")
	note, err := st.Collect()
	if err != nil || note.ID != 1 || note.Quote != "Same" || st.Draft() != "" {
		t.Fatalf("failed collection lost selection/identity: %+v %v", note, err)
	}
}

func TestCrossEmptyParagraphsAndSpanBoundariesPreserveQuoteAndCopy(t *testing.T) {
	d, err := annotation.NewDocument("sample", "v1", []annotation.Paragraph{
		{ID: "a", Spans: []ui.Span{{Text: "A"}, {Text: ""}, {Text: "👩‍💻", Style: s.FontWeight(600)}, {Text: ""}}},
		{ID: "empty"},
		{ID: "b", Spans: []ui.Span{{Text: "中文 xyz", Style: s.Italic(true)}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var st annotation.State
	tt := testkit.New(t, func() {
		annotation.Reader(&st, d, annotation.ReaderOptions{})
	}, testkit.WithSize(420, 900), testkit.WithReduceMotion(true))
	copySource := func() string {
		t.Helper()
		if err := tt.Click("A👩‍💻"); err != nil {
			t.Fatal(err)
		}
		tt.Key(ui.Ctrl, ui.KeyA)
		tt.Key(ui.Ctrl, ui.KeyC)
		return tt.Clipboard()
	}
	before := copySource()
	r := annotation.Range{Start: annotation.Position{Paragraph: "a", Offset: 1}, End: annotation.Position{Paragraph: "b", Offset: 2}}
	note, err := st.Add(r, "Cross empty paragraph")
	if err != nil || note.Quote != "👩‍💻\n\n\n\n中文" {
		t.Fatalf("wrong quote: %q %v", note.Quote, err)
	}
	tt.Frame()
	if after := copySource(); before == "" || after != before {
		t.Fatalf("annotation changed native copy: %q -> %q", before, after)
	}
}

func TestInitialSelectionDoesNotDiscardFeedbackOrBindOnFailure(t *testing.T) {
	var st annotation.State
	st.SetMessage("Overall feedback written before selecting")
	if err := st.Select(document(t, "v1"), selected("first", 0, 99)); err == nil {
		t.Fatal("accepted an invalid range")
	}
	d := document(t, "v2")
	if err := st.Select(d, selected("first", 0, 4)); err != nil {
		t.Fatalf("failed selection bound the state to another revision: %v", err)
	}
	f, err := st.Feedback(d)
	if err != nil || f.Message != "Overall feedback written before selecting" {
		t.Fatalf("binding lost the existing feedback: %+v, %v", f, err)
	}
}

func TestRepeatedNoteReplacementKeepsBindingsBounded(t *testing.T) {
	d := document(t, "v1")
	var state annotation.State
	state.Reset(d)
	addNote := func(comment string) uint64 {
		t.Helper()
		n, err := state.Add(selected("first", 0, 4), comment)
		if err != nil {
			t.Fatal(err)
		}
		return n.ID
	}
	note := addNote("Initial comment")
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
			annotation.Reader(&state, d, annotation.ReaderOptions{}).Key("reader")
			annotation.Review(&state, d, annotation.ReviewOptions{}).Key("review")
		})
	}, testkit.WithSize(640, 580), testkit.WithReduceMotion(true))
	tt.Frame()
	baseNodes := len(tt.Access().Nodes)
	var firstDelta int
	for i := range 10 {
		beforeBindings := tt.Stats().Bindings
		if !state.Remove(note) {
			t.Fatal("could not remove the preceding note")
		}
		note = addNote(fmt.Sprintf("Comment %d", i))
		tt.Frame()
		if gotNodes := len(tt.Access().Nodes); gotNodes != baseNodes {
			t.Fatalf("replacement %d leaked live access nodes: got %d, want %d", i, gotNodes, baseNodes)
		}
		delta := tt.Stats().Bindings - beforeBindings
		if i == 0 {
			firstDelta = delta
		} else if delta > firstDelta+4 {
			t.Fatalf("replacement %d binding churn grew from %d to %d", i, firstDelta, delta)
		}
	}
}

func TestNilStateRetiresCleanlyAndAvoidsFlexGap(t *testing.T) {
	t.Run("StaticNil", func(t *testing.T) {
		d := document(t, "v1")
		var readerValid, reviewValid bool
		testkit.New(t, func() {
			readerValid = annotation.Reader(nil, d, annotation.ReaderOptions{}).Valid()
			reviewValid = annotation.Review(nil, d, annotation.ReviewOptions{}).Valid()
		}, testkit.WithSize(400, 300))
		if readerValid || reviewValid {
			t.Fatalf("static nil state returned valid element: reader=%t review=%t", readerValid, reviewValid)
		}
	})

	t.Run("Reader", func(t *testing.T) {
		d1 := document(t, "v1")
		d2 := document(t, "v2")
		var state annotation.State
		state.Reset(d1)
		if _, err := state.Add(selected("first", 0, 4), "Note on v1"); err != nil {
			t.Fatal(err)
		}
		active := ui.NewSignal[*annotation.State](&state)
		var colEl, sibEl ui.Element
		sibMounts := 0
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
				colEl = ui.Column().Key("host-col").Style(s.Width(s.Fill), s.Gap(20))
				colEl.Children(func() {
					ui.DynamicOn(active.Get, func(st *annotation.State) {
						annotation.Reader(st, d2, annotation.ReaderOptions{}).Key("reader")
					})
					sibMounts++
					sibEl = ui.Box().Style(s.Width(s.Fill), s.Height(24))
				})
				annotation.Review(&state, d2, annotation.ReviewOptions{}).Key("review")
			})
		}, testkit.WithSize(640, 520), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()
		if sibMounts != 1 {
			t.Fatalf("frame 1: sibMounts=%d, want 1", sibMounts)
		}
		// Switching Reader state to nil must immediately retire unmountReader,
		// avoid flex gap above sibling, and keep sibling mounted.
		active.Set(nil)
		tt.Frame()
		tt.Frame()
		if sibMounts != 1 {
			t.Fatalf("nil Reader remounted sibling: mounts=%d", sibMounts)
		}
		if sibEl.Bounds().Y != colEl.Bounds().Y {
			t.Fatalf("nil Reader added flex gap above sibling: sib.Y=%v col.Y=%v", sibEl.Bounds().Y, colEl.Bounds().Y)
		}
		if !tt.HasText("The document changed. Notes still belong to their original version.") {
			t.Fatal("nil Reader did not immediately retire previous state via unmountReader")
		}
		// Restore active state and confirm sibling still did not remount.
		active.Set(&state)
		tt.Frame()
		tt.Frame()
		if sibMounts != 1 {
			t.Fatalf("restored Reader remounted sibling: mounts=%d", sibMounts)
		}
	})

	t.Run("Review", func(t *testing.T) {
		d := document(t, "v1")
		var state annotation.State
		state.Reset(d)
		if _, err := state.Add(selected("first", 0, 4), "Editable comment"); err != nil {
			t.Fatal(err)
		}
		active := ui.NewSignal[*annotation.State](&state)
		var colEl, sibEl ui.Element
		sibMounts := 0
		tt := testkit.New(t, func() {
			colEl = ui.Column().Key("host-col").Style(s.Width(s.Fill), s.Gap(20))
			colEl.Children(func() {
				ui.DynamicOn(active.Get, func(st *annotation.State) {
					annotation.Review(st, d, annotation.ReviewOptions{}).Key("review")
				})
				sibMounts++
				sibEl = ui.Box().Style(s.Width(s.Fill), s.Height(24))
			})
		}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()
		if err := tt.Click("Annotation 1"); err != nil {
			t.Fatalf("click Annotation 1: %v", err)
		}
		tt.Frame()
		if !tt.HasText("Done") {
			t.Fatal("expected inline editing to be open before setting state to nil")
		}

		active.Set(nil)
		tt.Frame()
		tt.Frame()
		if sibMounts != 1 {
			t.Fatalf("nil Review remounted sibling: mounts=%d", sibMounts)
		}
		if sibEl.Bounds().Y != colEl.Bounds().Y {
			t.Fatalf("nil Review added flex gap above sibling: sib.Y=%v col.Y=%v", sibEl.Bounds().Y, colEl.Bounds().Y)
		}

		// Restoring state must show editing was finished when state went nil.
		active.Set(&state)
		tt.Frame()
		tt.Frame()
		if sibMounts != 1 {
			t.Fatalf("restored Review remounted sibling: mounts=%d", sibMounts)
		}
		if tt.HasText("Done") {
			t.Fatal("nil Review did not retire inline editing via finishEditing")
		}
	})
}

func TestSetMessageRepairsInvalidUTF8(t *testing.T) {
	var st annotation.State
	d := document(t, "v1")
	st.Reset(d)
	if _, err := st.Add(selected("first", 0, 4), "Keep this"); err != nil {
		t.Fatal(err)
	}
	st.SetMessage("前\xff\xfe中\x80后")
	const want = "前\uFFFD中\uFFFD后"
	if got := st.Message(); got != want {
		t.Errorf("Message = %q, want %q", got, want)
	}
	f, err := st.Feedback(d)
	if err != nil || f.Message != want || len(f.Notes) != 1 || f.Notes[0].Comment != "Keep this" {
		t.Fatalf("Feedback = %+v, %v", f, err)
	}
}
