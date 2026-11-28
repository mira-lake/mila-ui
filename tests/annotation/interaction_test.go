package annotation_test

import (
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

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
		if !tt.Focused("Annotation comment") {
			t.Fatal("selection did not auto-focus the comment input")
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
		if !tt.Focused("Annotation comment") {
			t.Fatal("keyboard selection did not auto-focus the comment input")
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
	readOnly := false
	hostShortcuts := 0
	var s annotation.State
	s.Select(original, selected("first", 0, 4))
	s.Draft = "Uncollected current opinion"
	tt := ui.NewTester(func(c *ui.Context) {
		c.OnShortcut(ui.Ctrl, ui.KeyK, func() { hostShortcuts++ })
		annotation.Reader(c, &s, shown, annotation.ReaderOptions{Embedded: true, ReadOnly: readOnly, ReduceMotion: true})
	}, 420, 900)
	tt.SetLocale("en")
	shown = document(t, "v2")
	tt.Frame()
	if err := tt.Click("Same text."); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Key(0, ui.KeyTab)
	if err := tt.Click("Same text."); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyK)
	if hostShortcuts != 1 {
		t.Fatal("changed reader intercepted the host shortcut")
	}
	if s.Draft != "Uncollected current opinion" {
		t.Fatal("a changed source's shortcut changed the hidden draft")
	}
	shown = original
	readOnly = true
	tt.Frame()
	if err := tt.Click("Same text."); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyK)
	if hostShortcuts != 2 {
		t.Fatal("read-only reader intercepted the host shortcut")
	}
	readOnly = false
	tt.Frame()
	if _, ok := tt.Find("Annotation comment"); !ok || tt.Focused("Annotation comment") {
		t.Fatal("returning lost the draft input or consumed hidden focus")
	}
}

func TestReviewBeforeReaderKeepsOverallFeedbackOnFirstBinding(t *testing.T) {
	d := document(t, "v1")
	var s annotation.State
	showReader := false
	tt := ui.NewTester(func(c *ui.Context) {
		if showReader {
			annotation.Reader(c.Key("reader"), &s, d, annotation.ReaderOptions{ReduceMotion: true})
		}
		annotation.Review(c.Key("review"), &s, d, annotation.ReviewOptions{ReduceMotion: true})
	}, 420, 900)
	tt.SetLocale("en")
	tt.Key(0, ui.KeyTab)
	tt.Type("Overall feedback written before reading")
	if s.Message != "Overall feedback written before reading" {
		t.Fatalf("could not enter feedback in the review: %q", s.Message)
	}
	showReader = true
	tt.Frame()
	f, err := s.Feedback(d)
	if err != nil || f.Message != "Overall feedback written before reading" {
		t.Fatalf("mounting the reader lost typed feedback: %+v, %v", f, err)
	}
}

func TestReviewLocationWaitsForOriginalSource(t *testing.T) {
	original := document(t, "v1")
	shown := document(t, "v2")
	var s annotation.State
	s.Reset(original)
	note, err := s.Add(selected("first", 0, 4), "Current comment")
	if err != nil {
		t.Fatal(err)
	}
	showReview := false
	tt := ui.NewTester(func(c *ui.Context) {
		if showReview {
			annotation.Review(c.Key("review"), &s, shown, annotation.ReviewOptions{ReduceMotion: true})
		}
	}, 420, 900)
	tt.SetLocale("en")
	if !s.LocateNote(note.ID) {
		t.Fatal("location request missing")
	}
	showReview = true
	tt.Frame()
	if tt.Focused("Original quote") {
		t.Fatal("location focused a historical quote")
	}
	shown = original
	tt.Frame()
	if !tt.Focused("Locate source for annotation 1") {
		t.Fatal("historical review consumed the pending note location")
	}
}

func TestSelectionEscapeDuringIME(t *testing.T) {
	for _, embedded := range []bool{false, true} {
		d := document(t, "v1")
		var s annotation.State
		if err := s.Select(d, selected("first", 0, 4)); err != nil {
			t.Fatal(err)
		}
		tt := ui.NewTester(func(c *ui.Context) {
			annotation.Reader(c, &s, d, annotation.ReaderOptions{Embedded: embedded, ReduceMotion: true})
		}, 420, 900)
		tt.SetLocale("en")
		if err := tt.Click("Annotation comment"); err != nil {
			t.Fatal(err)
		}
		tt.Type("Draft")
		tt.Compose("中文", 2)
		tt.Key(0, ui.KeyEscape)
		if !tt.Focused("Annotation comment") || s.Draft != "Draft" {
			t.Fatalf("IME Escape closed or changed annotation draft (embedded=%v): %q", embedded, s.Draft)
		}
	}
}

func TestSelectionDragCanEndInParagraphGap(t *testing.T) {
	d := document(t, "v1")
	var s annotation.State
	tt := ui.NewTester(func(c *ui.Context) {
		annotation.Reader(c, &s, d, annotation.ReaderOptions{Embedded: true, ReduceMotion: true})
	}, 420, 900)
	tt.SetLocale("en")
	first, ok := tt.Find("Same text.")
	if !ok {
		t.Fatal("source missing")
	}
	x, y := first.X+1, first.Y+first.H/2
	tt.Press(x, y)
	tt.Move(first.X+first.W-1, y)
	tt.Release(first.X+first.W-1, first.Y+first.H+5)
	if _, ok := tt.Find("Annotation comment"); !ok {
		t.Fatalf("selection input missing after releasing in paragraph gap: %v", tt.Texts())
	}
}

func TestCopyContextMenuDoesNotOpenSelectionDraft(t *testing.T) {
	d := document(t, "v1")
	var s annotation.State
	tt := ui.NewTester(func(c *ui.Context) {
		annotation.Reader(c, &s, d, annotation.ReaderOptions{Embedded: true, ReduceMotion: true})
	}, 420, 900)
	tt.SetLocale("en")
	if err := tt.Click("Same text."); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	if err := tt.RightClick("Same text."); err != nil {
		t.Fatal(err)
	}
	if _, ok := tt.Find("Annotation comment"); ok {
		t.Fatal("opening source copy menu also opened a draft")
	}
}

func TestNativeUnicodeSelectionSurvivesFormattingSnapshot(t *testing.T) {
	d := document(t, "v1")
	var s annotation.State
	tt := ui.NewTester(func(c *ui.Context) {
		annotation.Reader(c, &s, d, annotation.ReaderOptions{Embedded: true, ReduceMotion: true})
	}, 420, 900)
	tt.SetLocale("en")
	if err := tt.Click("Same text."); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Key(ui.Ctrl, ui.KeyK)
	if err := tt.Click("Annotation comment"); err != nil {
		t.Fatal(err)
	}
	tt.Type("保留 👩‍💻")
	var err error
	d, err = annotation.NewDocument("document", "v1", []annotation.Paragraph{
		{ID: "first", Heading: 2, Spans: []ui.Span{{Text: "Same text."}}},
		{ID: "second", Spans: []ui.Span{{Text: "Same text. 中文 ", Italic: true}, {Text: "e\u0301 👩‍💻\r\n"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.Focused("Annotation comment") || s.Draft != "保留 👩‍💻" {
		t.Fatalf("formatting update disturbed the active draft: %q", s.Draft)
	}
	tt.Key(ui.Ctrl, ui.KeyEnter)
	f, err := s.Feedback(d)
	if err != nil || len(f.Notes) != 1 || f.Notes[0].Comment != "保留 👩‍💻" ||
		f.Notes[0].Quote != "Same text.\n\nSame text. 中文 e\u0301 👩‍💻\r\n" {
		t.Fatalf("wrong exact feedback against the equivalent snapshot: %+v, %v", f, err)
	}
}

func TestPendingAnnotationLocationWaitsForUsableSurface(t *testing.T) {
	for _, target := range []string{"Open annotation 1", "Locate source for annotation 1"} {
		t.Run(target, func(t *testing.T) {
			for _, unavailable := range []string{"hidden", "hiding", "disabled"} {
				t.Run(unavailable, func(t *testing.T) {
					d := document(t, "v1")
					var state annotation.State
					state.Reset(d)
					note, err := state.Add(selected("first", 0, 4), "A note")
					if err != nil {
						t.Fatal(err)
					}
					blocked := unavailable != "hiding"
					tt := ui.NewTester(func(c *ui.Context) {
						ui.Button(c.Key("outside"), "Outside")
						ui.Column(c.Key("route")).Hidden(blocked && unavailable != "disabled").Disabled(blocked && unavailable == "disabled").Children(func() {
							if target == "Open annotation 1" {
								annotation.Reader(c.Key("reader"), &state, d, annotation.ReaderOptions{})
							} else {
								annotation.Review(c.Key("review"), &state, d, annotation.ReviewOptions{})
							}
						})
					}, 420, 550)
					tt.SetLocale("en")
					if err := tt.Click("Outside"); err != nil {
						t.Fatal(err)
					}
					blocked = true
					if target == "Open annotation 1" {
						state.LocateSource(note.ID)
					} else {
						state.LocateNote(note.ID)
					}
					tt.Frame()
					if !tt.Focused("Outside") {
						t.Fatal("unavailable annotation surface took focus")
					}
					blocked = false
					tt.Frame()
					tt.Frame()
					if !tt.Focused(target) {
						t.Fatal("location did not reach the annotation when the surface became usable")
					}
				})
			}
		})
	}
}

func TestReviewOwnerReplacementDoesNotCarryNativeFocus(t *testing.T) {
	d := document(t, "v1")
	var first, second annotation.State
	for _, state := range []*annotation.State{&first, &second} {
		state.Reset(d)
		if _, err := state.Add(selected("first", 0, 4), "Original note"); err != nil {
			t.Fatal(err)
		}
	}
	shown := &second
	tt := ui.NewTester(func(c *ui.Context) {
		annotation.Review(c.Key("review"), shown, d, annotation.ReviewOptions{})
	}, 420, 450)
	tt.SetLocale("en")
	if err := tt.Click("Annotation 1"); err != nil {
		t.Fatal(err)
	}
	shown = &first
	tt.Frame()
	if err := tt.Click("Annotation 1"); err != nil {
		t.Fatal(err)
	}
	tt.Type(" updated")
	shown = &second
	tt.Frame()
	if tt.Focused("Annotation 1") {
		t.Fatal("the replacement review inherited the first owner's focus")
	}
	shown = &first
	tt.Frame()
	if tt.Focused("Annotation 1") {
		t.Fatal("the remounted review reclaimed focus without activation")
	}
	if first.Notes()[0].Comment == second.Notes()[0].Comment {
		t.Fatal("the first owner's native text update did not stay isolated")
	}
}

func TestReviewWindowHideFinishesInlineEditing(t *testing.T) {
	d := document(t, "v1")
	var state annotation.State
	state.Reset(d)
	if _, err := state.Add(selected("first", 0, 4), "Original comment"); err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(func(c *ui.Context) {
		annotation.Review(c, &state, d, annotation.ReviewOptions{})
	}, 420, 450)
	tt.SetLocale("en")
	if err := tt.Click("Annotation 1"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("Changed comment")
	tt.SetWindowHidden(true)
	tt.SetWindowHidden(false)
	if tt.HasText("Done") || tt.Focused("Annotation 1") {
		t.Fatal("window hide retained an active inline edit or focus")
	}
	if got := state.Notes()[0].Comment; got != "Changed comment" {
		t.Fatalf("window hide changed committed comment: %q", got)
	}
}

func TestReviewDiscardsClickForNoteRemovedDuringBuild(t *testing.T) {
	d := document(t, "v1")
	var state annotation.State
	state.Reset(d)
	first, err := state.Add(selected("first", 0, 4), "First comment")
	if err != nil {
		t.Fatal(err)
	}
	second, err := state.Add(selected("second", 0, 4), "Second comment")
	if err != nil {
		t.Fatal(err)
	}
	var located []uint64
	remove := false
	tt := ui.NewTester(func(c *ui.Context) {
		annotation.Review(c, &state, d, annotation.ReviewOptions{
			OnLocate: func(note annotation.Note) { located = append(located, note.ID) },
		})
		if remove {
			remove = false
			state.Remove(first.ID)
		}
	}, 420, 650)
	tt.SetLocale("en")
	box, ok := tt.Find("Locate source for annotation 1")
	if !ok {
		t.Fatal("first quote button missing")
	}
	x, y := box.X+box.W/2, box.Y+box.H/2
	tt.Press(x, y)
	remove = true
	tt.Release(x, y)
	notes := state.Notes()
	if len(located) != 0 || len(notes) != 1 || notes[0].ID != second.ID {
		t.Fatalf("retired click reached another note: located=%v, notes=%+v", located, notes)
	}
}

func TestReviewSourceReplacementFinishesActiveComposition(t *testing.T) {
	current := document(t, "v1")
	var state annotation.State
	state.Reset(current)
	if _, err := state.Add(selected("first", 0, 4), "Original comment"); err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(func(c *ui.Context) {
		annotation.Review(c, &state, current, annotation.ReviewOptions{})
	}, 420, 450)
	tt.SetLocale("en")
	if err := tt.Click("Annotation 1"); err != nil {
		t.Fatal(err)
	}
	tt.Type(" added")
	committed := state.Notes()[0].Comment
	tt.Compose("注釈", 1)
	current = document(t, "v2")
	tt.Frame()
	if tt.HasText("Done") || tt.Focused("Annotation 1") {
		t.Fatal("replacement source retained the previous active edit")
	}
	if got := state.Notes()[0].Comment; got != committed {
		t.Fatalf("source change altered committed comment: got %q, want %q", got, committed)
	}
	if err := tt.Click("Annotation 1"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEscape)
	if tt.HasText("Done") {
		t.Fatal("new historical edit inherited obsolete IME state")
	}
}

func TestReviewHiddenRouteFinishesInlineEditing(t *testing.T) {
	d := document(t, "v1")
	var state annotation.State
	state.Reset(d)
	if _, err := state.Add(selected("first", 0, 4), "Original comment"); err != nil {
		t.Fatal(err)
	}
	hidden := false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c.Key("route")).Hidden(hidden).Children(func() {
			annotation.Review(c, &state, d, annotation.ReviewOptions{})
		})
	}, 420, 450)
	tt.SetLocale("en")
	if err := tt.Click("Annotation 1"); err != nil {
		t.Fatal(err)
	}
	tt.Type(" added")
	hidden = true
	tt.Frame()
	hidden = false
	tt.Frame()
	if tt.HasText("Done") || tt.Focused("Annotation 1") {
		t.Fatal("hidden route retained its active inline edit or focus")
	}
	if got := state.Notes()[0].Comment; got == "Original comment" {
		t.Fatal("retiring the edit lost committed text")
	}
}

func TestFloatingDraftSuspendsWhileReaderIsUnavailable(t *testing.T) {
	for _, hide := range []bool{false, true} {
		d := document(t, "v1")
		var s annotation.State
		unavailable := false
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Width(360).Disabled(unavailable && !hide).Hidden(unavailable && hide).Children(func() {
				annotation.Reader(c, &s, d, annotation.ReaderOptions{ReduceMotion: true})
			})
		}, 400, 400)
		tt.SetLocale("en")
		if err := s.Select(d, selected("first", 0, 9)); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if err := tt.Click("Annotation comment"); err != nil {
			t.Fatal(err)
		}
		tt.Type("Retain my draft")
		unavailable = true
		tt.Frame()
		if _, ok := tt.Find("Annotation comment"); ok {
			t.Fatalf("unavailable reader kept an interactive floating editor (hidden=%v)", hide)
		}
		tt.Type("Discard this keystroke")
		tt.Key(ui.Ctrl, ui.KeyEnter)
		if len(s.Notes()) != 0 || s.Draft != "Retain my draft" {
			t.Fatalf("unavailable reader changed annotations: draft=%q notes=%v", s.Draft, s.Notes())
		}
		unavailable = false
		tt.Frame()
		if err := tt.Click("Annotation comment"); err != nil {
			t.Fatal(err)
		}
		tt.Key(ui.Ctrl, ui.KeyEnter)
		if notes := s.Notes(); len(notes) != 1 || notes[0].Comment != "Retain my draft" {
			t.Fatalf("restored draft could not be collected: %v", notes)
		}
	}
}

func TestAnnotationInvalidTypographyUsesDefaults(t *testing.T) {
	d := document(t, "v1")
	var s annotation.State
	var size float32
	tt := ui.NewTester(func(c *ui.Context) {
		annotation.Reader(c, &s, d, annotation.ReaderOptions{FontSize: size, LineHeight: size})
	}, 400, 400)
	baseline, ok := tt.Find("Same text.")
	if !ok {
		t.Fatal("default source text missing")
	}
	for _, size = range []float32{float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))} {
		tt.Frame()
		got, ok := tt.Find("Same text.")
		if !ok || got != baseline {
			t.Fatalf("measurement %v produced %+v, default bounds %+v", size, got, baseline)
		}
	}
}

func TestHighlightClickLocatesAndCyclesWithoutBlockingDrag(t *testing.T) {
	d, err := annotation.NewDocument("doc", "v1", []annotation.Paragraph{
		{ID: "first", Spans: []ui.Span{{Text: "Alpha beta gamma"}}},
		{ID: "second", Spans: []ui.Span{{Text: "Delta epsilon"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var s annotation.State
	s.Reset(d)
	outer, err := s.Add(selected("first", 0, 16), "Outer note")
	if err != nil {
		t.Fatal(err)
	}
	inner, err := s.Add(selected("first", 0, 5), "Inner note")
	if err != nil {
		t.Fatal(err)
	}
	single, err := s.Add(selected("second", 0, 5), "Single note")
	if err != nil {
		t.Fatal(err)
	}
	var located []uint64
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(420).Padding(12).Gap(16).Children(func() {
			annotation.Reader(c.Key("reader"), &s, d, annotation.ReaderOptions{
				Embedded:     true,
				ReduceMotion: true,
				OnLocate:     func(n annotation.Note) { located = append(located, n.ID) },
			})
			annotation.Review(c.Key("review"), &s, d, annotation.ReviewOptions{ReduceMotion: true})
		})
	}, 460, 900)
	tt.SetLocale("en")

	// Single annotated run click locates that note directly.
	second, ok := tt.Find("Delta epsilon")
	if !ok {
		t.Fatalf("second paragraph missing: %v", tt.Texts())
	}
	tt.ClickAt(second.X+10, second.Y+second.H/2)
	tt.Frame()
	if len(located) != 1 || located[0] != single.ID {
		t.Fatalf("single highlight click located %v, want [%d]", located, single.ID)
	}

	// Overlapping run click prefers shortest/innermost note first, then cycles.
	first, ok := tt.Find("Alpha beta gamma")
	if !ok {
		t.Fatalf("first paragraph missing: %v", tt.Texts())
	}
	cx, cy := first.X+10, first.Y+first.H/2
	tt.ClickAt(cx, cy)
	tt.Frame()
	tt.Advance(time.Second)
	tt.ClickAt(cx, cy)
	tt.Frame()
	tt.Advance(time.Second)
	tt.ClickAt(cx, cy)
	tt.Frame()
	want := []uint64{single.ID, inner.ID, outer.ID, inner.ID}
	if len(located) != len(want) {
		t.Fatalf("highlight clicks located %v, want %v", located, want)
	}
	for i := range want {
		if located[i] != want[i] {
			t.Fatalf("highlight click %d located %d, want %d (all=%v)", i, located[i], want[i], located)
		}
	}

	// Drag-selecting across an annotated paragraph still opens and focuses the comment input.
	tt.Press(first.X+1, first.Y+first.H/2)
	tt.Move(first.X+80, first.Y+first.H/2)
	tt.Release(first.X+80, first.Y+first.H/2)
	if _, ok := tt.Find("Annotation comment"); !ok || !tt.Focused("Annotation comment") {
		t.Fatal("dragging across an annotated run did not open and focus the comment input")
	}
}

func TestChangedSourceDiffToggleAndMergedNotice(t *testing.T) {
	v1, err := annotation.NewDocument("plan", "v1", []annotation.Paragraph{
		{ID: "title", Heading: 2, Spans: []ui.Span{{Text: "Release plan"}}},
		{ID: "body", Spans: []ui.Span{{Text: "Ship to beta next Monday."}}},
		{ID: "removed", Spans: []ui.Span{{Text: "Legacy step."}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	v2, err := annotation.NewDocument("plan", "v2", []annotation.Paragraph{
		{ID: "title", Heading: 2, Spans: []ui.Span{{Text: "Release plan"}}},
		{ID: "body", Spans: []ui.Span{{Text: "Ship to all teams on Friday."}}},
		{ID: "added", Spans: []ui.Span{{Text: "Verify metrics after launch."}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var s annotation.State
	s.Reset(v1)
	if _, err := s.Add(selected("body", 0, 12), "Confirm rollout date"); err != nil {
		t.Fatal(err)
	}
	shown := v1
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(420).Padding(12).Gap(16).Children(func() {
			annotation.Reader(c.Key("reader"), &s, shown, annotation.ReaderOptions{ReduceMotion: true})
			annotation.Review(c.Key("review"), &s, shown, annotation.ReviewOptions{ReduceMotion: true})
		})
	}, 460, 900)
	tt.SetLocale("en")

	shown = v2
	tt.Frame()

	// Notice is merged (shown once in Reader, not duplicated in Review).
	noticeText := "The document changed. Notes still belong to their original version."
	notices := 0
	for _, txt := range tt.Texts() {
		if txt == noticeText {
			notices++
		}
	}
	if notices != 1 {
		t.Fatalf("expected 1 merged changed-source notice, got %d", notices)
	}
	// Default view shows new version without deletion markers, while retaining old note cards.
	if !tt.HasText("Ship to all teams on Friday.") || !tt.HasText("Confirm rollout date") {
		t.Fatal("new version view missing updated text or retained note")
	}
	if _, ok := tt.AccessByRole(ui.RoleDeletion, "beta"); ok {
		t.Fatal("default new-version view should not render diff deletions")
	}

	// Switch to Compare changes (Diff) view.
	if err := tt.Click("Compare changes"); err != nil {
		t.Fatal(err)
	}
	if _, ok := tt.AccessByRole(ui.RoleDeletion, "Legacy step."); !ok {
		t.Fatal("diff view did not show removed paragraph deletion")
	}
	if _, ok := tt.AccessByRole(ui.RoleInsertion, "Verify metrics after launch."); !ok {
		t.Fatal("diff view did not show added paragraph insertion")
	}
	if !tt.HasText("Confirm rollout date") {
		t.Fatal("diff view lost retained original-version note card")
	}

	// Switch back to New version.
	if err := tt.Click("New version"); err != nil {
		t.Fatal(err)
	}
	if _, ok := tt.AccessByRole(ui.RoleDeletion, "Legacy step."); ok {
		t.Fatal("switching back to new version kept diff deletions")
	}
}

func TestFloatingMidParagraphSelectionAutoFocusesInScrollContainer(t *testing.T) {
	d, err := annotation.NewDocument("doc", "v1", []annotation.Paragraph{
		{ID: "first", Spans: []ui.Span{{Text: "Alpha beta gamma delta"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var s annotation.State
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Scroll(c.Key("page")).FillWidth().Height(400).Children(func() {
			ui.Column(c).Width(360).Padding(12).Children(func() {
				annotation.Reader(c.Key("reader"), &s, d, annotation.ReaderOptions{ReduceMotion: true})
			})
		})
	}, 420, 480)
	tt.SetLocale("en")
	if err := s.Select(d, selected("first", 6, 10)); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	if !tt.Focused("Annotation comment") {
		t.Fatal("mid-paragraph floating selection in a scroll container did not auto-focus the comment input")
	}
	tt.Type("Direct input")
	if s.Draft != "Direct input" {
		t.Fatalf("typing immediately after mid-paragraph selection produced %q", s.Draft)
	}
}

func TestHighlightClickSafeOnSyncResetAndPostDisable(t *testing.T) {
	d, err := annotation.NewDocument("doc", "v1", []annotation.Paragraph{
		{ID: "first", Spans: []ui.Span{{Text: "Alpha beta gamma"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var s annotation.State
	s.Reset(d)
	if _, err := s.Add(selected("first", 0, 5), "First note"); err != nil {
		t.Fatal(err)
	}
	disabledAfter := true
	located := 0
	tt := ui.NewTester(func(c *ui.Context) {
		r := annotation.Reader(c.Key("reader"), &s, d, annotation.ReaderOptions{
			ReduceMotion: true,
			OnLocate: func(annotation.Note) {
				located++
				s.Reset(nil)
			},
		})
		if disabledAfter {
			r.Disabled(true)
		}
	}, 420, 400)
	tt.SetLocale("en")
	first, ok := tt.Find("Alpha beta gamma")
	if !ok {
		t.Fatal("missing paragraph")
	}
	// Disabled applied after Reader() returns must block highlight click delivery.
	tt.ClickAt(first.X+10, first.Y+first.H/2)
	tt.Frame()
	if located != 0 {
		t.Fatalf("post-build Disabled reader still delivered highlight click: %d", located)
	}
	// Enabling and resetting synchronously inside OnLocate must not panic.
	disabledAfter = false
	tt.Frame()
	tt.Advance(time.Second)
	tt.ClickAt(first.X+10, first.Y+first.H/2)
	tt.Frame()
	if located != 1 || len(s.Notes()) != 0 {
		t.Fatalf("sync Reset inside OnLocate failed: located=%d notes=%d", located, len(s.Notes()))
	}
}

func TestWrappedHighlightPrefixDoesNotFalseHit(t *testing.T) {
	const wrappedText = "Prefix words before a wrapped highlighted passage that spans two lines and ends cleanly."
	d, err := annotation.NewDocument("doc", "v1", []annotation.Paragraph{
		{ID: "first", Spans: []ui.Span{{Text: wrappedText}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var s annotation.State
	s.Reset(d)
	// Annotate only the middle portion that starts mid-line-1 and wraps onto line 2.
	if _, err := s.Add(selected("first", 20, 65), "Wrapped note"); err != nil {
		t.Fatal(err)
	}
	located := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(240).Padding(12).Children(func() {
			annotation.Reader(c.Key("reader"), &s, d, annotation.ReaderOptions{
				ReduceMotion: true,
				OnLocate:     func(annotation.Note) { located++ },
			})
		})
	}, 280, 480)
	tt.SetLocale("en")
	p, ok := tt.Find(wrappedText)
	if !ok {
		t.Fatal("missing wrapped paragraph")
	}
	// Clicking the unhighlighted prefix at top-left of line 1 must not hit the wrapped span.
	tt.ClickAt(p.X+6, p.Y+6)
	tt.Frame()
	if located != 0 {
		t.Fatalf("unhighlighted prefix on line 1 triggered wrapped highlight click: %d", located)
	}
}

func TestHiddenOrNilReaderKeepsReviewSourceChangeNotice(t *testing.T) {
	v1 := document(t, "v1")
	v2 := document(t, "v2")
	var s annotation.State
	s.Reset(v1)
	if _, err := s.Add(selected("first", 0, 4), "Keep this"); err != nil {
		t.Fatal(err)
	}
	hideReader := true
	var readerDoc *annotation.Document = v2
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(420).Children(func() {
			ui.Column(c.Key("reader-wrap")).Hidden(hideReader).Children(func() {
				annotation.Reader(c.Key("reader"), &s, readerDoc, annotation.ReaderOptions{ReduceMotion: true})
			})
			annotation.Review(c.Key("review"), &s, v2, annotation.ReviewOptions{ReduceMotion: true})
		})
	}, 460, 800)
	tt.SetLocale("en")
	noticeText := "The document changed. Notes still belong to their original version."
	if !tt.HasText(noticeText) {
		t.Fatal("hidden Reader suppressed visible Review source-change notice")
	}
	hideReader = false
	readerDoc = nil
	tt.Frame()
	if !tt.HasText(noticeText) {
		t.Fatal("nil-document Reader suppressed visible Review source-change notice")
	}
}
