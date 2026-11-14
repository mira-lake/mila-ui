package annotation_test

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/annotation"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPointerCollectionIMEAndFeedback(t *testing.T) {
	for _, embedded := range []bool{false, true} {
		d := document(t, "v1")
		var s annotation.State
		submissions := 0
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(embedded))
			ui.Column(c).Width(360).Padding(12).Children(func() {
				annotation.Reader(c.Key("reader"), &s, d, annotation.ReaderOptions{Embedded: embedded, ReduceMotion: true})
				annotation.Review(c.Key("review"), &s, d, annotation.ReviewOptions{OnSubmit: func(f annotation.Feedback) {
					submissions++
					if len(f.Notes) != 1 || f.Notes[0].Comment != "Keep the meaning." {
						t.Fatalf("wrong submitted feedback: %+v", f)
					}
				}})
			})
		}, 390, 850)
		tt.SetLocale("en")
		r, ok := tt.Find("Same text.")
		if !ok {
			t.Fatal("source missing")
		}
		tt.Press(r.X+1, r.Y+r.H/2)
		tt.Move(r.X+r.W-1, r.Y+r.H/2)
		tt.Release(r.X+r.W-1, r.Y+r.H/2)
		if _, ok := tt.Find("Annotation comment"); !ok {
			t.Fatalf("selection input missing: %v", tt.Texts())
		}
		if tt.Focused("Annotation comment") {
			t.Fatal("selection stole focus from document")
		}
		if err := tt.Click("Annotation comment"); err != nil {
			t.Fatal(err)
		}
		tt.Compose("中文", 2)
		tt.Key(ui.Ctrl, ui.KeyEnter)
		if len(s.Notes()) != 0 {
			t.Fatal("IME confirmation collected a note")
		}
		tt.Compose("", 0)
		tt.Type("Keep the meaning.")
		tt.Key(ui.Ctrl, ui.KeyEnter)
		if len(s.Notes()) != 1 || submissions != 0 {
			t.Fatal("collection did not retain locally")
		}
		if err := tt.Click("Submit feedback"); err != nil {
			t.Fatal(err)
		}
		if submissions != 1 || len(s.Notes()) != 1 {
			t.Fatal("submit cleared current comments or did not submit")
		}
		if dir := os.Getenv("MILA_EVIDENCE"); dir != "" {
			name := "annotation-floating-light.png"
			if embedded {
				name = "annotation-embedded-dark.png"
			}
			f, err := os.Create(filepath.Join(dir, name))
			if err != nil {
				t.Fatal(err)
			}
			err = png.Encode(f, tt.Image())
			closeErr := f.Close()
			if err != nil {
				t.Fatal(err)
			}
			if closeErr != nil {
				t.Fatal(closeErr)
			}
		}
	}
}

func TestNumbersDoNotChangeCopyAndSourceConflictKeepsNotes(t *testing.T) {
	d := document(t, "v1")
	var s annotation.State
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(380).Children(func() {
			annotation.Reader(c.Key("reader"), &s, d, annotation.ReaderOptions{ReduceMotion: true})
			annotation.Review(c.Key("review"), &s, d, annotation.ReviewOptions{OnSubmit: func(annotation.Feedback) { t.Fatal("stale feedback submitted") }})
		})
	}, 420, 850)
	tt.SetLocale("en")
	if err := tt.Click("Same text."); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Key(ui.Ctrl, ui.KeyC)
	before := tt.Clipboard()
	first, err := s.Add(selected("first", 0, 9), "Keep this")
	if err != nil {
		t.Fatal(err)
	}
	second, err := s.Add(selected("first", 5, 10), "Change this")
	if err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Same text."); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Key(ui.Ctrl, ui.KeyC)
	if before == "" || tt.Clipboard() != before {
		t.Fatalf("markers changed copied source: %q -> %q", before, tt.Clipboard())
	}
	if !s.LocateSource(second.ID) || !s.LocateNote(first.ID) {
		t.Fatal("location request missing")
	}
	tt.Frame()
	if !s.Remove(first.ID) || len(s.Notes()) != 1 {
		t.Fatal("overlap removal lost the other note")
	}
	d = document(t, "v2")
	tt.Frame()
	if len(s.Notes()) != 1 || s.Notes()[0].Comment != "Change this" {
		t.Fatal("new source discarded old note")
	}
	_ = tt.Click("Submit feedback") // A disabled native action cannot submit.
	if len(s.Notes()) != 1 {
		t.Fatal("source conflict mutated notes")
	}
}

func TestBidirectionalLocationEditingRemovalAndReturn(t *testing.T) {
	d := document(t, "v1")
	var s annotation.State
	s.Reset(d)
	first, err := s.Add(selected("first", 0, 9), "Change this")
	if err != nil {
		t.Fatal(err)
	}
	second, err := s.Add(selected("second", 0, 10), "Keep this")
	if err != nil {
		t.Fatal(err)
	}
	showReader := true
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(380).Children(func() {
			if showReader {
				ui.Scroll(c.Key("reading")).Height(150).Children(func() {
					annotation.Reader(c.Key("reader"), &s, d, annotation.ReaderOptions{ReduceMotion: true})
				})
			}
			ui.Scroll(c.Key("reviewing")).Height(500).Children(func() {
				annotation.Review(c.Key("review"), &s, d, annotation.ReviewOptions{})
			})
		})
	}, 420, 700)
	tt.SetLocale("en")
	if err := tt.Click("Open annotation 1"); err != nil {
		t.Fatal(err)
	}
	if !tt.Focused("Locate source for annotation 1") {
		t.Fatal("source marker did not focus its review quote")
	}
	if err := tt.Click("Locate source for annotation 2"); err != nil {
		t.Fatal(err)
	}
	if !tt.Focused("Open annotation 2") {
		t.Fatal("review quote did not focus its source marker")
	}
	if err := tt.Click("Annotation 1"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("Edited current note.")
	if s.Notes()[0].Comment != "Edited current note." {
		t.Fatal("native edit did not update the current comment")
	}
	if err := tt.Click("Remove annotation"); err != nil {
		t.Fatal(err)
	}
	if len(s.Notes()) != 1 || s.Notes()[0].ID != second.ID || s.Notes()[0].ID == first.ID {
		t.Fatal("remove deleted the wrong note")
	}
	showReader = false
	tt.Frame()
	if !s.LocateSource(second.ID) {
		t.Fatal("hidden source lost note identity")
	}
	tt.Frame()
	showReader = true
	tt.Frame()
	if !tt.Focused("Open annotation 1") || s.Notes()[0].Comment != "Keep this" {
		t.Fatal("return lost source location or current comment")
	}
}

func TestKeyboardSelectionTabAndEscape(t *testing.T) {
	for _, embedded := range []bool{false, true} {
		d := document(t, "v1")
		var s annotation.State
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Width(360).Children(func() {
				annotation.Reader(c.Key("reader"), &s, d, annotation.ReaderOptions{Embedded: embedded, ReduceMotion: true})
				annotation.Review(c.Key("review"), &s, d, annotation.ReviewOptions{})
			})
		}, 390, 850)
		tt.SetLocale("en")
		if err := tt.Click("Same text."); err != nil {
			t.Fatal(err)
		}
		tt.Key(ui.Ctrl, ui.KeyA)
		tt.Key(ui.Ctrl, ui.KeyK)
		if _, ok := tt.Find("Annotation comment"); !ok {
			t.Fatal("keyboard selection did not open its input")
		}
		if tt.Focused("Annotation comment") {
			t.Fatal("selection stole focus")
		}
		tt.Key(0, ui.KeyTab)
		if !tt.Focused("Annotation comment") {
			t.Fatal("Tab did not enter the selection input")
		}
		tt.Key(0, ui.KeyEscape)
		if _, ok := tt.Find("Annotation comment"); ok || len(s.Notes()) != 0 {
			t.Fatal("Escape did not cancel just the uncollected selection")
		}
	}
}

func TestSourceReplacementPreservesUncollectedDraft(t *testing.T) {
	original := document(t, "v1")
	shown := original
	var s annotation.State
	s.Reset(original)
	if err := s.Select(original, selected("first", 0, 4)); err != nil {
		t.Fatal(err)
	}
	s.Draft = "Current uncollected opinion"
	tt := ui.NewTester(func(c *ui.Context) {
		annotation.Reader(c, &s, shown, annotation.ReaderOptions{Embedded: true, ReduceMotion: true})
	}, 420, 600)
	tt.SetLocale("en")
	shown = document(t, "v2")
	tt.Frame()
	if s.Draft != "Current uncollected opinion" {
		t.Fatal("showing another version deleted the current source's draft")
	}
	if _, ok := tt.Find("Annotation comment"); ok {
		t.Fatal("old selection input attached to the new document")
	}
	shown = original
	tt.Frame()
	if _, ok := tt.Find("Annotation comment"); !ok || s.Draft != "Current uncollected opinion" {
		t.Fatal("returning to the original source lost the current draft")
	}
	if _, err := s.Collect(); err != nil || s.Notes()[0].Quote != "Same" {
		t.Fatal("restored draft collected against the wrong source")
	}
}

func TestPreparedSelectionHasUsableFloatingInputOnFirstMount(t *testing.T) {
	d := document(t, "v1")
	var s annotation.State
	if err := s.Select(d, selected("first", 0, 4)); err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(350).Padding(12).Children(func() { annotation.Reader(c, &s, d, annotation.ReaderOptions{ReduceMotion: true}) })
	}, 390, 620)
	tt.SetLocale("en")
	r, ok := tt.Find("Annotation comment")
	if !ok || r.W < 180 || r.X < 0 || r.X+r.W > 390 || r.Y < 0 || r.Y+r.H > 620 {
		t.Fatalf("unusable first-mount popup: %v", r)
	}
}

func TestMarkerTabWhileSelectionDraftIsOpen(t *testing.T) {
	d, err := annotation.NewDocument("id", "v1", []annotation.Paragraph{
		{ID: "a", Spans: []ui.Span{{Text: "Alpha sentence."}}},
		{ID: "b", Spans: []ui.Span{{Text: "Beta sentence."}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var s annotation.State
	s.Reset(d)
	first, _ := s.Add(annotation.Range{Start: annotation.Position{Paragraph: "a", Offset: 0}, End: annotation.Position{Paragraph: "a", Offset: 5}}, "First")
	s.Add(annotation.Range{Start: annotation.Position{Paragraph: "b", Offset: 0}, End: annotation.Position{Paragraph: "b", Offset: 4}}, "Second")
	s.Select(d, annotation.Range{Start: annotation.Position{Paragraph: "a", Offset: 0}, End: annotation.Position{Paragraph: "a", Offset: 5}})
	s.Draft = "Uncollected current opinion"
	tt := ui.NewTester(func(c *ui.Context) {
		annotation.Reader(c, &s, d, annotation.ReaderOptions{Embedded: true, ReduceMotion: true})
	}, 420, 900)
	tt.SetLocale("en")
	s.LocateSource(first.ID)
	tt.Frame()
	if !tt.Focused("Open annotation 1") {
		t.Fatal("source location did not focus first marker")
	}
	tt.Key(0, ui.KeyTab)
	if tt.Focused("Annotation comment") {
		t.Fatal("marker Tab was intercepted by the selection-to-editor shortcut")
	}
	if s.Draft != "Uncollected current opinion" {
		t.Fatal("traversing markers changed current draft")
	}
}

func TestChangedSourceShortcutsLeaveHiddenDraftIntact(t *testing.T) {
	original := document(t, "v1")
	shown := original
	var s annotation.State
	s.Select(original, selected("first", 0, 4))
	s.Draft = "Uncollected current opinion"
	tt := ui.NewTester(func(c *ui.Context) {
		annotation.Reader(c, &s, shown, annotation.ReaderOptions{Embedded: true, ReduceMotion: true})
	}, 420, 900)
	tt.SetLocale("en")
	shown = document(t, "v2")
	tt.Frame()
	if err := tt.Click("Same text."); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Key(0, ui.KeyTab)
	if s.Draft != "Uncollected current opinion" {
		t.Fatal("a changed source's shortcut changed the hidden draft")
	}
	shown = original
	tt.Frame()
	if _, ok := tt.Find("Annotation comment"); !ok || tt.Focused("Annotation comment") {
		t.Fatal("returning lost the draft input or consumed hidden focus")
	}
}
