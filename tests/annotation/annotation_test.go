package annotation_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/annotation"
)

func document(t *testing.T, revision string) *annotation.Document {
	t.Helper()
	d, err := annotation.NewDocument("document", revision, []annotation.Paragraph{
		{ID: "first", Spans: []ui.Span{{Text: "Same "}, {Text: "text.", Weight: 600}}},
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
	var s annotation.State
	s.Reset(d)
	note, err := s.Add(selected("second", 0, 10), "Keep this passage.")
	if err != nil || note.Quote != "Same text." || note.Range.Start.Paragraph != "second" {
		t.Fatalf("wrong repeated occurrence: %+v, %v", note, err)
	}
	notes := s.Notes()
	notes[0].Comment = "mutated"
	if s.Notes()[0].Comment != "Keep this passage." {
		t.Fatal("notes exposed mutable state")
	}
	s.Message = "Overall opinion"
	feedback, err := s.Feedback(d)
	if err != nil || feedback.DocumentID != "document" || feedback.Revision != "v1" || len(feedback.Notes) != 1 {
		t.Fatalf("bad feedback: %+v, %v", feedback, err)
	}
	feedback.Notes[0].Comment = "detached"
	if !s.Update(note.ID, "") {
		t.Fatal("could not edit comment")
	}
	feedback, err = s.Feedback(d)
	if err != nil || len(feedback.Notes) != 0 || s.Notes()[0].Comment != "" {
		t.Fatal("blank editing comment was lost or sent")
	}
	s.Message = ""
	if _, err = s.Feedback(d); err == nil {
		t.Fatal("blank feedback submitted")
	}
	if !s.Remove(note.ID) || s.Remove(note.ID) || s.Notes() != nil {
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
	var s annotation.State
	s.Reset(d)
	if err := s.Select(d, r); err != nil {
		t.Fatal(err)
	}
	s.Draft = "Change the second occurrence."
	note, err := s.Collect()
	if err != nil || note.Quote != quote || s.Draft != "" {
		t.Fatal("selection did not collect")
	}
	if _, err := s.Feedback(document(t, "v2")); !errors.Is(err, annotation.ErrDocumentChanged) {
		t.Fatal("notes attached to a new revision")
	}
	changed, err := annotation.NewDocument("document", "v1", []annotation.Paragraph{{ID: "first", Spans: []ui.Span{{Text: "Different source"}}}})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Select(changed, selected("first", 0, 4)); !errors.Is(err, annotation.ErrDocumentChanged) {
		t.Fatal("same revision with changed content bypassed validation")
	}
	if len(s.Notes()) != 1 {
		t.Fatal("source conflict discarded previous notes")
	}
	s.Reset(document(t, "v2"))
	newNote, err := s.Add(selected("first", 0, 4), "New note")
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
	var s annotation.State
	s.Reset(d)
	for _, r := range []annotation.Range{selected("unknown", 0, 1), selected("p", -1, 2), selected("p", 1, 1), selected("p", 0, 9)} {
		if _, err := s.Add(r, "comment"); err == nil {
			t.Fatal("invalid selection accepted")
		}
	}
	if _, err := s.Add(selected("p", 0, 3), "  \n"); err == nil {
		t.Fatal("blank comment accepted")
	}
}

func TestFailedCollectionKeepsSelectionDraftAndIdentity(t *testing.T) {
	d := document(t, "v1")
	var s annotation.State
	if err := s.Select(d, selected("first", 0, 4)); err != nil {
		t.Fatal(err)
	}
	s.Draft = "  \n"
	if _, err := s.Collect(); err == nil || s.Draft != "  \n" || len(s.Notes()) != 0 {
		t.Fatal("invalid collection changed the current draft or notes")
	}
	s.Draft = "A corrected current opinion"
	note, err := s.Collect()
	if err != nil || note.ID != 1 || note.Quote != "Same" || s.Draft != "" {
		t.Fatalf("failed collection lost selection/identity: %+v %v", note, err)
	}
}

func TestCrossEmptyParagraphsAndSpanBoundariesPreserveQuoteAndCopy(t *testing.T) {
	d, err := annotation.NewDocument("sample", "v1", []annotation.Paragraph{
		{ID: "a", Spans: []ui.Span{{Text: "A"}, {Text: ""}, {Text: "👩‍💻", Weight: 600}, {Text: ""}}},
		{ID: "empty"},
		{ID: "b", Spans: []ui.Span{{Text: "中文 xyz", Italic: true}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var s annotation.State
	tt := ui.NewTester(func(c *ui.Context) { annotation.Reader(c, &s, d, annotation.ReaderOptions{ReduceMotion: true}) }, 420, 900)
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
	note, err := s.Add(r, "Cross empty paragraph")
	if err != nil || note.Quote != "👩‍💻\n\n\n\n中文" {
		t.Fatalf("wrong quote: %q %v", note.Quote, err)
	}
	tt.Frame()
	if after := copySource(); before == "" || after != before {
		t.Fatalf("annotation changed native copy: %q -> %q", before, after)
	}
}

func TestInitialSelectionDoesNotDiscardFeedbackOrBindOnFailure(t *testing.T) {
	var s annotation.State
	s.Message = "Overall feedback written before selecting"
	if err := s.Select(document(t, "v1"), selected("first", 0, 99)); err == nil {
		t.Fatal("accepted an invalid range")
	}
	d := document(t, "v2")
	if err := s.Select(d, selected("first", 0, 4)); err != nil {
		t.Fatalf("failed selection bound the state to another revision: %v", err)
	}
	f, err := s.Feedback(d)
	if err != nil || f.Message != "Overall feedback written before selecting" {
		t.Fatalf("binding lost the existing feedback: %+v, %v", f, err)
	}
}

func TestRepeatedNoteReplacementKeepsWindowHandlesBounded(t *testing.T) {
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
	var registered int
	tt := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		annotation.Reader(c.Key("reader"), &state, d, annotation.ReaderOptions{})
		annotation.Review(c.Key("review"), &state, d, annotation.ReviewOptions{})
		registered = testkit.RegisteredRefs(t, c)
	}, 640, 580)
	tt.Frame()
	want := registered
	for i := range 10 {
		if !state.Remove(note) {
			t.Fatal("could not remove the preceding note")
		}
		note = addNote(fmt.Sprintf("Comment %d", i))
		tt.Frame()
		if registered != want {
			t.Fatalf("replacement %d registered %d handles, want %d", i, registered, want)
		}
	}
}

func TestNilStateConsumesPendingKeyTeardownAndAvoidsFlexGap(t *testing.T) {
	t.Run("Reader", func(t *testing.T) {
		d1 := document(t, "v1")
		d2 := document(t, "v2")
		var state annotation.State
		state.Reset(d1)
		if _, err := state.Add(selected("first", 0, 4), "Note on v1"); err != nil {
			t.Fatal(err)
		}
		active := &state
		var colBounds, sibBounds ui.Rect
		var gotValid bool
		sibMounts := 0
		tt := ui.NewTester(func(c *ui.Context) {
			c.DisableAnimations()
			ui.Column(c).FillWidth().Gap(12).Children(func() {
				col := ui.Column(c.Key("host-col")).FillWidth().Gap(20)
				col.Children(func() {
					gotEl := annotation.Reader(c.Key("reader"), active, d2, annotation.ReaderOptions{ReduceMotion: true})
					gotValid = gotEl.Valid()
					sib := ui.Box(c).FillWidth().Height(24)
					ui.Local(sib, "mount-counter", func() int {
						sibMounts++
						return sibMounts
					})
					sibBounds = sib.Bounds()
				})
				colBounds = col.Bounds()
				annotation.Review(c.Key("review"), &state, d2, annotation.ReviewOptions{ReduceMotion: true})
			})
		}, 640, 520)
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()
		if sibMounts != 1 {
			t.Fatalf("frame 1: sibMounts=%d, want 1", sibMounts)
		}
		// While Reader is mounted on d2, Reader owns the source-change notice so
		// Review suppresses its own duplicate notice; switching Reader state to nil
		// must retire unmountReader immediately, avoiding flex gap and sibling remount.
		active = nil
		tt.Frame()
		tt.Frame()
		if gotValid {
			t.Fatal("nil Reader state returned a valid element")
		}
		if sibMounts != 1 {
			t.Fatalf("nil Reader leaked pending key and remounted unkeyed sibling: mounts=%d", sibMounts)
		}
		if sibBounds.Y != colBounds.Y {
			t.Fatalf("nil Reader added flex gap above sibling: sib.Y=%v col.Y=%v", sibBounds.Y, colBounds.Y)
		}
		if !tt.HasText("The document changed. Notes still belong to their original version.") {
			t.Fatal("nil Reader did not immediately retire previous state via unmountReader")
		}
		// Restore active state and confirm sibling still did not remount.
		active = &state
		tt.Frame()
		tt.Frame()
		if sibMounts != 1 {
			t.Fatalf("restored Reader remounted unkeyed sibling: mounts=%d", sibMounts)
		}
		if !gotValid {
			t.Fatal("restored Reader returned invalid element")
		}
	})

	t.Run("Review", func(t *testing.T) {
		d := document(t, "v1")
		var state annotation.State
		state.Reset(d)
		if _, err := state.Add(selected("first", 0, 4), "Editable comment"); err != nil {
			t.Fatal(err)
		}
		active := &state
		var colBounds, sibBounds ui.Rect
		var gotValid bool
		sibMounts := 0
		tt := ui.NewTester(func(c *ui.Context) {
			c.DisableAnimations()
			col := ui.Column(c.Key("host-col")).FillWidth().Gap(20)
			col.Children(func() {
				gotEl := annotation.Review(c.Key("review"), active, d, annotation.ReviewOptions{ReduceMotion: true})
				gotValid = gotEl.Valid()
				sib := ui.Box(c).FillWidth().Height(24)
				ui.Local(sib, "mount-counter", func() int {
					sibMounts++
					return sibMounts
				})
				sibBounds = sib.Bounds()
			})
			colBounds = col.Bounds()
		}, 640, 480)
		tt.SetLocale("en")
		tt.Frame()
		if err := tt.Click("Annotation 1"); err != nil {
			t.Fatalf("click Annotation 1: %v", err)
		}
		tt.Frame()
		if !tt.HasText("Done") {
			t.Fatal("expected inline editing to be open before setting state to nil")
		}

		active = nil
		tt.Frame()
		tt.Frame()
		if gotValid {
			t.Fatal("nil Review state returned a valid element")
		}
		if sibMounts != 1 {
			t.Fatalf("nil Review leaked pending key and remounted unkeyed sibling: mounts=%d", sibMounts)
		}
		if sibBounds.Y != colBounds.Y {
			t.Fatalf("nil Review added flex gap above sibling: sib.Y=%v col.Y=%v", sibBounds.Y, colBounds.Y)
		}

		// Restoring state must show editing was finished when state went nil.
		active = &state
		tt.Frame()
		tt.Frame()
		if sibMounts != 1 {
			t.Fatalf("restored Review remounted unkeyed sibling: mounts=%d", sibMounts)
		}
		if !gotValid {
			t.Fatal("restored Review returned invalid element")
		}
		if tt.HasText("Done") {
			t.Fatal("nil Review did not retire inline editing via finishEditing")
		}
	})
}
