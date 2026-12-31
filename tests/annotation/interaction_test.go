package annotation_test

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/annotation"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPointerCollectionIMEAndFeedback(t *testing.T) {
	for _, embedded := range []bool{false, true} {
		d := document(t, "v1")
		var st annotation.State
		submissions := 0
		mode := theme.AppearanceLight
		if embedded {
			mode = theme.AppearanceDark
		}
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Width(360), s.Padding(12)).Children(func() {
				annotation.Reader(&st, d, annotation.ReaderOptions{Embedded: embedded}).Key("reader")
				annotation.Review(&st, d, annotation.ReviewOptions{OnSubmit: func(f annotation.Feedback) {
					submissions++
					if len(f.Notes) != 1 || f.Notes[0].Comment != "Keep the meaning." {
						t.Fatalf("wrong submitted feedback: %+v", f)
					}
				}}).Key("review")
			})
		}, testkit.WithSize(390, 850), testkit.WithMode(mode), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		r, ok := tt.Find("Same text.")
		if !ok {
			t.Fatal("source missing")
		}
		tt.Press(ui.Point{X: r.X + 1, Y: r.Y + r.H/2}, 0)
		tt.MoveTo(ui.Point{X: r.X + r.W - 1, Y: r.Y + r.H/2})
		tt.Release(ui.Point{X: r.X + r.W - 1, Y: r.Y + r.H/2})
		if _, ok := tt.Find("Annotation comment"); !ok {
			t.Fatalf("selection input missing (embedded=%v): %v", embedded, tt.Texts())
		}
		if !tt.Focused("Annotation comment") {
			t.Fatalf("selection did not auto-focus the comment input (embedded=%v)", embedded)
		}
		tt.Compose("中文", 2)
		tt.Key(ui.Ctrl, ui.KeyEnter)
		if len(st.Notes()) != 0 {
			t.Fatal("IME confirmation collected a note")
		}
		tt.Compose("", 0)
		tt.Type("Keep the meaning.")
		tt.Key(ui.Ctrl, ui.KeyEnter)
		if len(st.Notes()) != 1 || submissions != 0 {
			t.Fatal("collection did not retain locally")
		}
		if err := tt.Click("Submit feedback"); err != nil {
			t.Fatal(err)
		}
		if submissions != 1 || len(st.Notes()) != 1 {
			t.Fatal("submit cleared current comments or did not submit")
		}
	}
}

func TestNumbersDoNotChangeCopyAndSourceConflictKeepsNotes(t *testing.T) {
	d1 := document(t, "v1")
	docSig := ui.NewSignal(d1)
	var st annotation.State
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(380)).Children(func() {
			annotation.Reader(&st, docSig.Get, annotation.ReaderOptions{}).Key("reader")
			annotation.Review(&st, docSig.Get, annotation.ReviewOptions{
				OnSubmit: func(annotation.Feedback) { t.Fatal("stale feedback submitted") },
			}).Key("review")
		})
	}, testkit.WithSize(420, 850), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	if err := tt.Click("Same text."); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Key(ui.Ctrl, ui.KeyC)
	before := tt.Clipboard()
	first, err := st.Add(selected("first", 0, 9), "Keep this")
	if err != nil {
		t.Fatal(err)
	}
	second, err := st.Add(selected("first", 5, 10), "Change this")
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
	if !st.LocateSource(second.ID) || !st.LocateNote(first.ID) {
		t.Fatal("location request missing")
	}
	tt.Frame()
	if !st.Remove(first.ID) || len(st.Notes()) != 1 {
		t.Fatal("overlap removal lost the other note")
	}
	docSig.Set(document(t, "v2"))
	tt.Frame()
	if len(st.Notes()) != 1 || st.Notes()[0].Comment != "Change this" {
		t.Fatal("new source discarded old note")
	}
	_ = tt.Click("Submit feedback") // A disabled native action cannot submit.
	if len(st.Notes()) != 1 {
		t.Fatal("source conflict mutated notes")
	}
}

func TestBidirectionalLocationEditingRemovalAndReturn(t *testing.T) {
	d := document(t, "v1")
	var st annotation.State
	st.Reset(d)
	first, err := st.Add(selected("first", 0, 9), "Change this")
	if err != nil {
		t.Fatal(err)
	}
	second, err := st.Add(selected("second", 0, 10), "Keep this")
	if err != nil {
		t.Fatal(err)
	}
	showReader := ui.NewSignal(true)
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(380)).Children(func() {
			ui.Show(showReader.Get, func() {
				ui.ScrollView().Key("reading").Style(s.Height(150)).Children(func() {
					annotation.Reader(&st, d, annotation.ReaderOptions{}).Key("reader")
				})
			})
			ui.ScrollView().Key("reviewing").Style(s.Height(500)).Children(func() {
				annotation.Review(&st, d, annotation.ReviewOptions{}).Key("review")
			})
		})
	}, testkit.WithSize(420, 700))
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
	if st.Notes()[0].Comment != "Edited current note." {
		t.Fatal("native edit did not update the current comment")
	}
	if err := tt.Click("Remove annotation"); err != nil {
		t.Fatal(err)
	}
	if len(st.Notes()) != 1 || st.Notes()[0].ID != second.ID || st.Notes()[0].ID == first.ID {
		t.Fatal("remove deleted the wrong note")
	}
	showReader.Set(false)
	tt.Frame()
	if !st.LocateSource(second.ID) {
		t.Fatal("hidden source lost note identity")
	}
	tt.Frame()
	showReader.Set(true)
	tt.Frame()
	if !tt.Focused("Open annotation 1") || st.Notes()[0].Comment != "Keep this" {
		t.Fatal("return lost source location or current comment")
	}
}

func TestKeyboardSelectionTabAndEscape(t *testing.T) {
	for _, embedded := range []bool{false, true} {
		d := document(t, "v1")
		var st annotation.State
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Width(360)).Children(func() {
				annotation.Reader(&st, d, annotation.ReaderOptions{Embedded: embedded}).Key("reader")
				annotation.Review(&st, d, annotation.ReviewOptions{}).Key("review")
			})
		}, testkit.WithSize(390, 850), testkit.WithReduceMotion(true))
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
		if _, ok := tt.Find("Annotation comment"); ok || len(st.Notes()) != 0 {
			t.Fatal("Escape did not cancel just the uncollected selection")
		}
	}
}

func TestSourceReplacementPreservesUncollectedDraft(t *testing.T) {
	original := document(t, "v1")
	shown := ui.NewSignal(original)
	var st annotation.State
	st.Reset(original)
	if err := st.Select(original, selected("first", 0, 4)); err != nil {
		t.Fatal(err)
	}
	st.SetDraft("Current uncollected opinion")
	tt := testkit.New(t, func() {
		annotation.Reader(&st, shown.Get, annotation.ReaderOptions{
			Embedded: true,
		})
	}, testkit.WithSize(420, 600), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	shown.Set(document(t, "v2"))
	tt.Frame()
	if st.Draft() != "Current uncollected opinion" {
		t.Fatal("showing another version deleted the current source's draft")
	}
	if _, ok := tt.Find("Annotation comment"); ok {
		t.Fatal("old selection input attached to the new document")
	}
	shown.Set(original)
	tt.Frame()
	if _, ok := tt.Find("Annotation comment"); !ok || st.Draft() != "Current uncollected opinion" {
		t.Fatal("returning to the original source lost the current draft")
	}
	if _, err := st.Collect(); err != nil || st.Notes()[0].Quote != "Same" {
		t.Fatal("restored draft collected against the wrong source")
	}
}

func TestPreparedSelectionHasUsableFloatingInputOnFirstMount(t *testing.T) {
	d := document(t, "v1")
	var st annotation.State
	if err := st.Select(d, selected("first", 0, 4)); err != nil {
		t.Fatal(err)
	}
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(350), s.Padding(12)).Children(func() {
			annotation.Reader(&st, d, annotation.ReaderOptions{})
		})
	}, testkit.WithSize(390, 620), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	r, ok := tt.Find("Annotation comment")
	if !ok || r.W < 180 || r.X < 0 || r.X+r.W > 390 || r.Y < 0 || r.Y+r.H > 620 {
		t.Fatalf("unusable first-mount popup: ok=%v rect=%v", ok, r)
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
	var st annotation.State
	st.Reset(d)
	first, _ := st.Add(annotation.Range{Start: annotation.Position{Paragraph: "a", Offset: 0}, End: annotation.Position{Paragraph: "a", Offset: 5}}, "First")
	_, _ = st.Add(annotation.Range{Start: annotation.Position{Paragraph: "b", Offset: 0}, End: annotation.Position{Paragraph: "b", Offset: 4}}, "Second")
	_ = st.Select(d, annotation.Range{Start: annotation.Position{Paragraph: "a", Offset: 0}, End: annotation.Position{Paragraph: "a", Offset: 5}})
	st.SetDraft("Uncollected current opinion")
	tt := testkit.New(t, func() {
		annotation.Reader(&st, d, annotation.ReaderOptions{Embedded: true})
	}, testkit.WithSize(420, 900), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	st.LocateSource(first.ID)
	tt.Frame()
	if !tt.Focused("Open annotation 1") {
		t.Fatal("source location did not focus first marker")
	}
	tt.Key(0, ui.KeyTab)
	if tt.Focused("Annotation comment") {
		t.Fatal("marker Tab was intercepted by the selection-to-editor shortcut")
	}
	if st.Draft() != "Uncollected current opinion" {
		t.Fatal("traversing markers changed current draft")
	}
}

func TestChangedSourceShortcutsLeaveHiddenDraftIntact(t *testing.T) {
	original := document(t, "v1")
	shown := ui.NewSignal(original)
	readOnly := ui.NewSignal(false)
	hostShortcuts := 0
	var st annotation.State
	_ = st.Select(original, selected("first", 0, 4))
	st.SetDraft("Uncollected current opinion")
	tt := testkit.New(t, func() {
		ui.Shortcut(ui.Ctrl, ui.KeyK, func() { hostShortcuts++ })
		annotation.Reader(&st, shown.Get, annotation.ReaderOptions{
			Embedded: true,
			ReadOnly: readOnly.Get,
		})
	}, testkit.WithSize(420, 900), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	shown.Set(document(t, "v2"))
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
		t.Fatalf("changed reader intercepted the host shortcut: got %d", hostShortcuts)
	}
	if st.Draft() != "Uncollected current opinion" {
		t.Fatal("a changed source's shortcut changed the hidden draft")
	}
	shown.Set(original)
	readOnly.Set(true)
	tt.Frame()
	if err := tt.Click("Same text."); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyK)
	if hostShortcuts != 2 {
		t.Fatalf("read-only reader intercepted the host shortcut: got %d", hostShortcuts)
	}
	readOnly.Set(false)
	tt.Frame()
	if _, ok := tt.Find("Annotation comment"); !ok || tt.Focused("Annotation comment") {
		t.Fatal("returning lost the draft input or consumed hidden focus")
	}
}

func TestReviewBeforeReaderKeepsOverallFeedbackOnFirstBinding(t *testing.T) {
	d := document(t, "v1")
	var st annotation.State
	showReader := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			ui.Show(showReader.Get, func() {
				annotation.Reader(&st, d, annotation.ReaderOptions{}).Key("reader")
			})
			annotation.Review(&st, d, annotation.ReviewOptions{}).Key("review")
		})
	}, testkit.WithSize(420, 900), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Key(0, ui.KeyTab)
	tt.Type("Overall feedback written before reading")
	if st.Message() != "Overall feedback written before reading" {
		t.Fatalf("could not enter feedback in the review: %q", st.Message())
	}
	showReader.Set(true)
	tt.Frame()
	f, err := st.Feedback(d)
	if err != nil || f.Message != "Overall feedback written before reading" {
		t.Fatalf("mounting the reader lost typed feedback: %+v, %v", f, err)
	}
}

func TestReviewLocationWaitsForOriginalSource(t *testing.T) {
	original := document(t, "v1")
	shown := ui.NewSignal(document(t, "v2"))
	var st annotation.State
	st.Reset(original)
	note, err := st.Add(selected("first", 0, 4), "Current comment")
	if err != nil {
		t.Fatal(err)
	}
	showReview := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		ui.Show(showReview.Get, func() {
			annotation.Review(&st, shown.Get, annotation.ReviewOptions{}).Key("review")
		})
	}, testkit.WithSize(420, 900), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	if !st.LocateNote(note.ID) {
		t.Fatal("location request missing")
	}
	showReview.Set(true)
	tt.Frame()
	if !tt.HasText("Annotations on the original") {
		t.Fatal("review did not identify the source of historical notes")
	}
	if tt.Focused("Original quote") {
		t.Fatal("location focused a historical quote")
	}
	shown.Set(original)
	tt.Frame()
	if !tt.HasText("Annotations") || tt.HasText("Annotations on the original") {
		t.Fatal("review retained the historical heading after restoring the source")
	}
	if !tt.Focused("Locate source for annotation 1") {
		t.Fatal("historical review consumed the pending note location")
	}
}

func TestSelectionEscapeDuringIME(t *testing.T) {
	for _, embedded := range []bool{false, true} {
		d := document(t, "v1")
		var st annotation.State
		if err := st.Select(d, selected("first", 0, 4)); err != nil {
			t.Fatal(err)
		}
		tt := testkit.New(t, func() {
			annotation.Reader(&st, d, annotation.ReaderOptions{Embedded: embedded})
		}, testkit.WithSize(420, 900), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		if err := tt.Click("Annotation comment"); err != nil {
			t.Fatal(err)
		}
		tt.Type("Draft")
		tt.Compose("中文", 2)
		tt.Key(0, ui.KeyEscape)
		if !tt.Focused("Annotation comment") || st.Draft() != "Draft" {
			t.Fatalf("IME Escape closed or changed annotation draft (embedded=%v): %q", embedded, st.Draft())
		}
	}
}

func TestSelectionDragCanEndInParagraphGap(t *testing.T) {
	d := document(t, "v1")
	var st annotation.State
	tt := testkit.New(t, func() {
		annotation.Reader(&st, d, annotation.ReaderOptions{Embedded: true})
	}, testkit.WithSize(420, 900), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	first, ok := tt.Find("Same text.")
	if !ok {
		t.Fatal("source missing")
	}
	pt := ui.Point{X: first.X + 1, Y: first.Y + first.H/2}
	tt.Press(pt, 0)
	tt.MoveTo(ui.Point{X: first.X + first.W - 1, Y: pt.Y})
	tt.Release(ui.Point{X: first.X + first.W - 1, Y: first.Y + first.H + 5})
	if _, ok := tt.Find("Annotation comment"); !ok {
		t.Fatalf("selection input missing after releasing in paragraph gap: %v", tt.Texts())
	}
}

func TestCopyContextMenuDoesNotOpenSelectionDraft(t *testing.T) {
	d := document(t, "v1")
	var st annotation.State
	tt := testkit.New(t, func() {
		annotation.Reader(&st, d, annotation.ReaderOptions{Embedded: true})
	}, testkit.WithSize(420, 900), testkit.WithReduceMotion(true))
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
	d1 := document(t, "v1")
	docSig := ui.NewSignal(d1)
	var st annotation.State
	tt := testkit.New(t, func() {
		annotation.Reader(&st, docSig.Get, annotation.ReaderOptions{
			Embedded: true,
		})
	}, testkit.WithSize(420, 900), testkit.WithReduceMotion(true))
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
	d2, err := annotation.NewDocument("document", "v1", []annotation.Paragraph{
		{ID: "first", Heading: 2, Spans: []ui.Span{{Text: "Same text."}}},
		{ID: "second", Spans: []ui.Span{{Text: "Same text. 中文 ", Style: s.Italic(true)}, {Text: "e\u0301 👩‍💻\r\n"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	docSig.Set(d2)
	tt.Frame()
	if !tt.Focused("Annotation comment") || st.Draft() != "保留 👩‍💻" {
		t.Fatalf("formatting update disturbed the active draft: %q", st.Draft())
	}
	tt.Key(ui.Ctrl, ui.KeyEnter)
	f, err := st.Feedback(d2)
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
					blocked := ui.NewSignal(unavailable != "hiding")
					tt := testkit.New(t, func() {
						ui.Column().Style(s.Width(s.Fill)).Children(func() {
							ui.Button("Outside").Key("outside")
							ui.Column().
								Key("route").
								Hidden(func() bool { return blocked.Get() && unavailable != "disabled" }).
								Disabled(func() bool { return blocked.Get() && unavailable == "disabled" }).
								Children(func() {
									if target == "Open annotation 1" {
										annotation.Reader(&state, d, annotation.ReaderOptions{}).Key("reader")
									} else {
										annotation.Review(&state, d, annotation.ReviewOptions{}).Key("review")
									}
								})
						})
					}, testkit.WithSize(420, 550))
					tt.SetLocale("en")
					if err := tt.Click("Outside"); err != nil {
						t.Fatal(err)
					}
					blocked.Set(true)
					if target == "Open annotation 1" {
						state.LocateSource(note.ID)
					} else {
						state.LocateNote(note.ID)
					}
					tt.Frame()
					if !tt.Focused("Outside") {
						t.Fatal("unavailable annotation surface took focus")
					}
					blocked.Set(false)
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
	shown := ui.NewSignal(&second)
	tt := testkit.New(t, func() {
		ui.DynamicOn(shown.Get, func(st *annotation.State) {
			annotation.Review(st, d, annotation.ReviewOptions{}).Key("review")
		})
	}, testkit.WithSize(420, 450))
	tt.SetLocale("en")
	if err := tt.Click("Annotation 1"); err != nil {
		t.Fatal(err)
	}
	shown.Set(&first)
	tt.Frame()
	if err := tt.Click("Annotation 1"); err != nil {
		t.Fatal(err)
	}
	tt.Type(" updated")
	shown.Set(&second)
	tt.Frame()
	if tt.Focused("Annotation 1") {
		t.Fatal("the replacement review inherited the first owner's focus")
	}
	shown.Set(&first)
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
	tt := testkit.New(t, func() {
		annotation.Review(&state, d, annotation.ReviewOptions{})
	}, testkit.WithSize(420, 450))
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

func TestReviewDiscardsClickForNoteRemovedBeforeRelease(t *testing.T) {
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
	tt := testkit.New(t, func() {
		annotation.Review(&state, d, annotation.ReviewOptions{
			OnLocate: func(note annotation.Note) { located = append(located, note.ID) },
		})
	}, testkit.WithSize(420, 650))
	tt.SetLocale("en")
	box, ok := tt.Find("Locate source for annotation 1")
	if !ok {
		t.Fatal("first quote button missing")
	}
	pt := ui.Point{X: box.X + box.W/2, Y: box.Y + box.H/2}
	tt.Press(pt, 0)
	state.Remove(first.ID)
	tt.Frame()
	tt.Release(pt)
	notes := state.Notes()
	if len(located) != 0 || len(notes) != 1 || notes[0].ID != second.ID {
		t.Fatalf("retired click reached another note: located=%v, notes=%+v", located, notes)
	}
}

func TestReviewSourceReplacementFinishesActiveComposition(t *testing.T) {
	d1 := document(t, "v1")
	current := ui.NewSignal(d1)
	var state annotation.State
	state.Reset(d1)
	if _, err := state.Add(selected("first", 0, 4), "Original comment"); err != nil {
		t.Fatal(err)
	}
	tt := testkit.New(t, func() {
		annotation.Review(&state, current.Get, annotation.ReviewOptions{})
	}, testkit.WithSize(420, 450))
	tt.SetLocale("en")
	if err := tt.Click("Annotation 1"); err != nil {
		t.Fatal(err)
	}
	tt.Type(" added")
	committed := state.Notes()[0].Comment
	tt.Compose("注釈", 1)
	current.Set(document(t, "v2"))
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
	hidden := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		ui.Column().Key("route").Hidden(hidden).Children(func() {
			annotation.Review(&state, d, annotation.ReviewOptions{})
		})
	}, testkit.WithSize(420, 450))
	tt.SetLocale("en")
	if err := tt.Click("Annotation 1"); err != nil {
		t.Fatal(err)
	}
	tt.Type(" added")
	hidden.Set(true)
	tt.Frame()
	hidden.Set(false)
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
		var st annotation.State
		unavailable := ui.NewSignal(false)
		tt := testkit.New(t, func() {
			ui.Column().
				Style(s.Width(360)).
				Disabled(func() bool { return unavailable.Get() && !hide }).
				Hidden(func() bool { return unavailable.Get() && hide }).
				Children(func() {
					annotation.Reader(&st, d, annotation.ReaderOptions{})
				})
		}, testkit.WithSize(400, 400), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		if err := st.Select(d, selected("first", 0, 9)); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if err := tt.Click("Annotation comment"); err != nil {
			t.Fatal(err)
		}
		tt.Type("Retain my draft")
		unavailable.Set(true)
		tt.SettleFrames(2)
		if _, ok := tt.Find("Annotation comment"); ok {
			t.Fatalf("unavailable reader kept an interactive floating editor (hidden=%v)", hide)
		}
		tt.Type("Discard this keystroke")
		tt.Key(ui.Ctrl, ui.KeyEnter)
		if len(st.Notes()) != 0 || st.Draft() != "Retain my draft" {
			t.Fatalf("unavailable reader changed annotations: draft=%q notes=%v", st.Draft(), st.Notes())
		}
		unavailable.Set(false)
		tt.SettleFrames(2)
		if err := tt.Click("Annotation comment"); err != nil {
			t.Fatal(err)
		}
		tt.Key(ui.Ctrl, ui.KeyEnter)
		if notes := st.Notes(); len(notes) != 1 || notes[0].Comment != "Retain my draft" {
			t.Fatalf("restored draft could not be collected: %v", notes)
		}
	}
}

func TestAnnotationInvalidTypographyUsesDefaults(t *testing.T) {
	d := document(t, "v1")
	var st annotation.State
	tt := testkit.New(t, func() {
		annotation.Reader(&st, d, annotation.ReaderOptions{})
	}, testkit.WithSize(400, 400))
	baseline, ok := tt.Find("Same text.")
	if !ok {
		t.Fatal("default source text missing")
	}
	for _, bad := range []float32{float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))} {
		var badState annotation.State
		btt := testkit.New(t, func() {
			annotation.Reader(&badState, d, annotation.ReaderOptions{
				FontSize:   bad,
				LineHeight: bad,
			})
		}, testkit.WithSize(400, 400))
		got, ok := btt.Find("Same text.")
		if !ok || got != baseline {
			t.Fatalf("measurement %v produced %+v, default bounds %+v", bad, got, baseline)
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
	var st annotation.State
	st.Reset(d)
	outer, err := st.Add(selected("first", 0, 16), "Outer note")
	if err != nil {
		t.Fatal(err)
	}
	inner, err := st.Add(selected("first", 0, 5), "Inner note")
	if err != nil {
		t.Fatal(err)
	}
	single, err := st.Add(selected("second", 0, 5), "Single note")
	if err != nil {
		t.Fatal(err)
	}
	var located []uint64
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(420), s.Padding(12), s.Gap(16)).Children(func() {
			annotation.Reader(&st, d, annotation.ReaderOptions{
				Embedded: true,
				OnLocate: func(n annotation.Note) { located = append(located, n.ID) },
			}).Key("reader")
			annotation.Review(&st, d, annotation.ReviewOptions{}).Key("review")
		})
	}, testkit.WithSize(460, 900), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	// Single annotated run click locates that note directly.
	second, ok := tt.Find("Delta epsilon")
	if !ok {
		t.Fatalf("second paragraph missing: %v", tt.Texts())
	}
	tt.ClickAt(ui.Point{X: second.X + 10, Y: second.Y + second.H/2})
	tt.Frame()
	if len(located) != 1 || located[0] != single.ID {
		t.Fatalf("single highlight click located %v, want [%d]", located, single.ID)
	}

	// Overlapping run click prefers shortest/innermost note first, then cycles.
	first, ok := tt.Find("Alpha beta gamma")
	if !ok {
		t.Fatalf("first paragraph missing: %v", tt.Texts())
	}
	pt := ui.Point{X: first.X + 10, Y: first.Y + first.H/2}
	tt.ClickAt(pt)
	tt.Frame()
	tt.Advance(time.Second)
	tt.ClickAt(pt)
	tt.Frame()
	tt.Advance(time.Second)
	tt.ClickAt(pt)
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
	tt.Press(ui.Point{X: first.X + 1, Y: first.Y + first.H/2}, 0)
	tt.MoveTo(ui.Point{X: first.X + 80, Y: first.Y + first.H/2})
	tt.Release(ui.Point{X: first.X + 80, Y: first.Y + first.H/2})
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
	var st annotation.State
	st.Reset(v1)
	if _, err := st.Add(selected("body", 0, 12), "Confirm rollout date"); err != nil {
		t.Fatal(err)
	}
	shown := ui.NewSignal(v1)
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(420), s.Padding(12), s.Gap(16)).Children(func() {
			annotation.Reader(&st, shown.Get, annotation.ReaderOptions{}).Key("reader")
			annotation.Review(&st, shown.Get, annotation.ReviewOptions{}).Key("review")
		})
	}, testkit.WithSize(460, 900), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	shown.Set(v2)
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
	var st annotation.State
	tt := testkit.New(t, func() {
		ui.ScrollView().Key("page").Style(s.Width(s.Fill), s.Height(400)).Children(func() {
			ui.Column().Style(s.Width(360), s.Padding(12)).Children(func() {
				annotation.Reader(&st, d, annotation.ReaderOptions{}).Key("reader")
			})
		})
	}, testkit.WithSize(420, 480), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	if err := st.Select(d, selected("first", 6, 10)); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	if !tt.Focused("Annotation comment") {
		t.Fatal("mid-paragraph floating selection in a scroll container did not auto-focus the comment input")
	}
	tt.Type("Direct input")
	if st.Draft() != "Direct input" {
		t.Fatalf("typing immediately after mid-paragraph selection produced %q", st.Draft())
	}
}

func TestHighlightClickSafeOnSyncResetAndPostDisable(t *testing.T) {
	d, err := annotation.NewDocument("doc", "v1", []annotation.Paragraph{
		{ID: "first", Spans: []ui.Span{{Text: "Alpha beta gamma"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var st annotation.State
	st.Reset(d)
	if _, err := st.Add(selected("first", 0, 5), "First note"); err != nil {
		t.Fatal(err)
	}
	disabledAfter := ui.NewSignal(true)
	located := 0
	tt := testkit.New(t, func() {
		annotation.Reader(&st, d, annotation.ReaderOptions{
			OnLocate: func(annotation.Note) {
				located++
				st.Reset(nil)
			},
		}).Key("reader").Disabled(disabledAfter)
	}, testkit.WithSize(420, 400), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	first, ok := tt.Find("Alpha beta gamma")
	if !ok {
		t.Fatal("missing paragraph")
	}
	// Disabled applied after Reader() returns must block highlight click delivery.
	tt.ClickAt(ui.Point{X: first.X + 10, Y: first.Y + first.H/2})
	tt.Frame()
	if located != 0 {
		t.Fatalf("post-build Disabled reader still delivered highlight click: %d", located)
	}
	// Enabling and resetting synchronously inside OnLocate must not panic.
	disabledAfter.Set(false)
	tt.Frame()
	tt.Advance(time.Second)
	tt.ClickAt(ui.Point{X: first.X + 10, Y: first.Y + first.H/2})
	tt.Frame()
	if located != 1 || len(st.Notes()) != 0 {
		t.Fatalf("sync Reset inside OnLocate failed: located=%d notes=%d", located, len(st.Notes()))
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
	var st annotation.State
	st.Reset(d)
	// Annotate only the middle portion that starts mid-line-1 and wraps onto line 2.
	if _, err := st.Add(selected("first", 20, 65), "Wrapped note"); err != nil {
		t.Fatal(err)
	}
	located := 0
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(240), s.Padding(12)).Children(func() {
			annotation.Reader(&st, d, annotation.ReaderOptions{
				OnLocate: func(annotation.Note) { located++ },
			})
		})
	}, testkit.WithSize(280, 480), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	p, ok := tt.Find(wrappedText)
	if !ok {
		t.Fatal("missing wrapped paragraph")
	}
	// Clicking the unhighlighted prefix at top-left of line 1 must not hit the wrapped span.
	tt.ClickAt(ui.Point{X: p.X + 6, Y: p.Y + 6})
	tt.Frame()
	if located != 0 {
		t.Fatalf("unhighlighted prefix on line 1 triggered wrapped highlight click: %d", located)
	}
}

func TestHiddenOrNilReaderKeepsReviewSourceChangeNotice(t *testing.T) {
	v1 := document(t, "v1")
	v2 := document(t, "v2")
	var st annotation.State
	st.Reset(v1)
	if _, err := st.Add(selected("first", 0, 4), "Keep this"); err != nil {
		t.Fatal(err)
	}
	hideReader := ui.NewSignal(true)
	readerDoc := ui.NewSignal(v2)
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(420)).Children(func() {
			ui.Column().Key("reader-wrap").Hidden(hideReader).Children(func() {
				annotation.Reader(&st, readerDoc.Get, annotation.ReaderOptions{}).Key("reader")
			})
			annotation.Review(&st, v2, annotation.ReviewOptions{}).Key("review")
		})
	}, testkit.WithSize(460, 800), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	noticeText := "The document changed. Notes still belong to their original version."
	if !tt.HasText(noticeText) {
		t.Fatal("hidden Reader suppressed visible Review source-change notice")
	}
	hideReader.Set(false)
	readerDoc.Set(nil)
	tt.Frame()
	if !tt.HasText(noticeText) {
		t.Fatal("nil-document Reader suppressed visible Review source-change notice")
	}
}

func TestFloatingDraftTabReachesActions(t *testing.T) {
	d := document(t, "v1")
	var st annotation.State
	st.Reset(d)
	if err := st.Select(d, selected("first", 0, 4)); err != nil {
		t.Fatal(err)
	}
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			ui.Button("Outside")
			annotation.Reader(&st, d, annotation.ReaderOptions{})
		})
	}, testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(3)
	h.Type("comment")
	for _, name := range []string{"Cancel", "Add annotation"} {
		h.Key(0, ui.KeyTab)
		h.SettleFrames(2)
		if !h.Focused(name) {
			t.Fatalf("expected Tab to focus %q", name)
		}
	}
}
