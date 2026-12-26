package annotation_test

import (
	"errors"
	"fmt"
	"runtime"
	"strings"
	"testing"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/annotation"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestFormattingMismatchResetDoesNotPanicOrMisstyle(t *testing.T) {
	single, err := annotation.NewDocument("doc", "v1", []annotation.Paragraph{
		{ID: "p1", Spans: []ui.Span{{Text: "Hello world"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	multi, err := annotation.NewDocument("doc", "v1", []annotation.Paragraph{
		{ID: "p1", Spans: []ui.Span{{Text: "Hello "}, {Text: "world", Style: s.FontWeight(700)}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	rebound, err := annotation.NewDocument("doc", "v1", []annotation.Paragraph{
		{ID: "p1", Spans: []ui.Span{{Text: "Hel", Style: s.Italic(true)}, {Text: "lo world"}}},
	})
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name      string
		displayed *annotation.Document
		resetTo   *annotation.Document
	}{
		{"single_to_multi", single, multi},
		{"multi_to_single", multi, single},
		{"same_count_shifted_boundary", multi, rebound},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var st annotation.State
			tt := testkit.New(t, func() {
				annotation.Reader(&st, tc.displayed, annotation.ReaderOptions{Embedded: true})
			}, testkit.WithSize(420, 320), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()

			st.Reset(tc.resetTo)
			tt.Frame()
			if _, err := st.Add(selected("p1", 0, 5), "Prefix note"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if !tt.HasText("Hello world") {
				t.Fatalf("paragraph text missing after formatting mismatch reset: %v", tt.Texts())
			}
		})
	}
}

func TestReviewBeforeReaderUnlocksSubmitOnFirstBinding(t *testing.T) {
	d := document(t, "v1")
	var st annotation.State
	showReader := ui.NewSignal(false)
	var latestErr error
	submits := 0

	tt := testkit.New(t, func() {
		ui.Effect(func() {
			_, latestErr = st.Feedback(d)
		})
		ui.Column().Style(s.Width(420), s.Gap(12)).Children(func() {
			ui.Show(showReader.Get, func() {
				annotation.Reader(&st, d, annotation.ReaderOptions{}).Key("reader")
			})
			annotation.Review(&st, d, annotation.ReviewOptions{
				OnSubmit: func(annotation.Feedback) { submits++ },
			}).Key("review")
		})
	}, testkit.WithSize(460, 720), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	st.SetMessage("Overall feedback written before reading")
	tt.Frame()
	if !errors.Is(latestErr, annotation.ErrDocumentChanged) {
		t.Fatalf("before binding, expected ErrDocumentChanged, got %v", latestErr)
	}

	showReader.Set(true)
	tt.Frame()
	tt.Frame()

	if latestErr != nil {
		t.Fatalf("Feedback effect stayed stale after Reader first binding: %v", latestErr)
	}
	if err := tt.Click("Submit feedback"); err != nil {
		t.Fatalf("click Submit feedback failed: %v", err)
	}
	tt.Frame()
	if submits != 1 {
		t.Fatalf("Submit feedback did not unlock after Reader first binding: submits=%d", submits)
	}
}

func TestResetNilAndZeroDocumentDoNotEnterConflictState(t *testing.T) {
	t.Run("ResetNil", func(t *testing.T) {
		d := document(t, "v1")
		var st annotation.State
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Width(420), s.Gap(12)).Children(func() {
				annotation.Reader(&st, d, annotation.ReaderOptions{}).Key("reader")
				annotation.Review(&st, d, annotation.ReviewOptions{}).Key("review")
			})
		}, testkit.WithSize(460, 720), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		st.Reset(nil)
		tt.Frame()
		if tt.HasText("Compare changes") || tt.HasText("New version") {
			t.Fatalf("Reset(nil) entered conflict UI: %v", tt.Texts())
		}
		if tt.HasText("The document changed. Notes still belong to their original version.") {
			t.Fatal("Reset(nil) showed changed-document notice")
		}
		if !tt.HasText("Same text.") {
			t.Fatal("Reset(nil) hid document paragraphs")
		}
	})

	t.Run("ZeroDocument", func(t *testing.T) {
		var st annotation.State
		zero := &annotation.Document{}
		tt := testkit.New(t, func() {
			annotation.Reader(&st, zero, annotation.ReaderOptions{})
		}, testkit.WithSize(420, 320), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()
		if tt.HasText("Compare changes") || tt.HasText("New version") {
			t.Fatalf("zero-value Document showed conflict UI: %v", tt.Texts())
		}
	})
}

func TestFloatingPopoverWidthFollowsReaderResize(t *testing.T) {
	d := document(t, "v1")
	var st annotation.State
	if err := st.Select(d, selected("first", 0, 4)); err != nil {
		t.Fatal(err)
	}
	readerW := ui.NewSignal[float32](520)

	tt := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Padding(12)).Children(func() {
			ui.Column().Style(s.Width(readerW.Get)).Children(func() {
				annotation.Reader(&st, d, annotation.ReaderOptions{})
			})
		})
	}, testkit.WithSize(800, 520), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	before, ok := tt.Find("Annotation comment")
	if !ok || before.W <= 0 {
		t.Fatalf("missing floating comment input before resize: ok=%v rect=%+v", ok, before)
	}

	// Shrink Reader width across the 480 compact threshold while keeping window width fixed.
	readerW.Set(225)
	tt.Frame()
	tt.Frame()

	after, ok := tt.Find("Annotation comment")
	if !ok {
		t.Fatal("missing floating comment input after resize")
	}
	if after.W > 225 {
		t.Fatalf("floating comment input exceeded shrunk Reader width 225: before.W=%.1f after.W=%.1f", before.W, after.W)
	}
}

func TestPointerGestureCapturesPressStateAcrossMutations(t *testing.T) {
	t.Run("ResetToSameTextV2MidDrag", func(t *testing.T) {
		v1 := document(t, "v1")
		v2 := document(t, "v2")
		docSig := ui.NewSignal(v1)
		var st annotation.State
		tt := testkit.New(t, func() {
			annotation.Reader(&st, docSig.Get, annotation.ReaderOptions{Embedded: true})
		}, testkit.WithSize(420, 480), testkit.WithReduceMotion(true))
		tt.SetLocale("en")

		r, ok := tt.Find("Same text.")
		if !ok {
			t.Fatal("missing paragraph")
		}
		start := ui.Point{X: r.X + 2, Y: r.Y + r.H/2}
		end := ui.Point{X: r.X + r.W - 2, Y: r.Y + r.H/2}
		tt.Press(start, 0)
		tt.MoveTo(end)
		docSig.Set(v2)
		st.Reset(v2)
		tt.Frame()
		tt.Release(end)
		tt.Frame()
		if st.HasSelection() {
			t.Fatal("drag started on v1 opened a selection on v2 after Reset")
		}
	})

	t.Run("CancelMidDrag", func(t *testing.T) {
		d := document(t, "v1")
		var st annotation.State
		if err := st.Select(d, selected("second", 0, 4)); err != nil {
			t.Fatal(err)
		}
		tt := testkit.New(t, func() {
			annotation.Reader(&st, d, annotation.ReaderOptions{Embedded: true})
		}, testkit.WithSize(420, 480), testkit.WithReduceMotion(true))
		tt.SetLocale("en")

		r, ok := tt.Find("Same text.")
		if !ok {
			t.Fatal("missing paragraph")
		}
		start := ui.Point{X: r.X + 2, Y: r.Y + r.H/2}
		end := ui.Point{X: r.X + r.W - 2, Y: r.Y + r.H/2}
		tt.Press(start, 0)
		tt.MoveTo(end)
		st.Cancel()
		tt.Frame()
		tt.Release(end)
		tt.Frame()
		if st.HasSelection() {
			t.Fatal("drag interrupted by Cancel reopened selection on release")
		}
	})

	t.Run("ReadOnlyClearedMidDrag", func(t *testing.T) {
		d := document(t, "v1")
		var st annotation.State
		readOnly := ui.NewSignal(true)
		tt := testkit.New(t, func() {
			annotation.Reader(&st, d, annotation.ReaderOptions{
				Embedded: true,
				ReadOnly: readOnly.Get,
			})
		}, testkit.WithSize(420, 480), testkit.WithReduceMotion(true))
		tt.SetLocale("en")

		r, ok := tt.Find("Same text.")
		if !ok {
			t.Fatal("missing paragraph")
		}
		start := ui.Point{X: r.X + 2, Y: r.Y + r.H/2}
		end := ui.Point{X: r.X + r.W - 2, Y: r.Y + r.H/2}
		tt.Press(start, 0)
		tt.MoveTo(end)
		readOnly.Set(false)
		tt.Frame()
		tt.Release(end)
		tt.Frame()
		if st.HasSelection() {
			t.Fatal("drag started while ReadOnly opened selection after ReadOnly cleared")
		}
	})
}

func TestTabMovesPastReaderWhenFloatingDraftIsOffscreen(t *testing.T) {
	paras := make([]annotation.Paragraph, 30)
	for i := range paras {
		paras[i] = annotation.Paragraph{
			ID:    fmt.Sprintf("p-%d", i),
			Spans: []ui.Span{{Text: fmt.Sprintf("Paragraph %d content line.", i)}},
		}
	}
	d, err := annotation.NewDocument("scroll-tab", "v1", paras)
	if err != nil {
		t.Fatal(err)
	}
	var st annotation.State
	if err := st.Select(d, selected("p-29", 0, 9)); err != nil {
		t.Fatal(err)
	}
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(420), s.Gap(8)).Children(func() {
			ui.ScrollView().Style(s.Width(s.Fill), s.Height(200)).Children(func() {
				annotation.Reader(&st, d, annotation.ReaderOptions{})
			})
			ui.Button("After Reader").Key("after-btn")
		})
	}, testkit.WithSize(460, 400), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	if err := tt.Click("Paragraph 0 content line."); err != nil {
		t.Fatal(err)
	}
	tt.Frame()

	reachedAfter := false
	for range 4 {
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		if tt.Focused("After Reader") {
			reachedAfter = true
			break
		}
	}
	if !reachedAfter {
		t.Fatal("Tab stayed trapped in Reader while floating draft anchor was offscreen")
	}
}

func TestUnavailableSelectionDoesNotStealFocusOnRecovery(t *testing.T) {
	for _, embedded := range []bool{false, true} {
		name := "floating"
		if embedded {
			name = "embedded"
		}
		t.Run(name, func(t *testing.T) {
			d := document(t, "v1")
			var st annotation.State
			readOnly := ui.NewSignal(true)
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Width(420), s.Gap(12)).Children(func() {
					ui.Button("Outside").Key("outside")
					annotation.Reader(&st, d, annotation.ReaderOptions{
						Embedded: embedded,
						ReadOnly: readOnly.Get,
					})
				})
			}, testkit.WithSize(460, 520), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			if err := tt.Click("Outside"); err != nil {
				t.Fatal(err)
			}
			if !tt.Focused("Outside") {
				t.Fatal("precondition: Outside not focused")
			}

			if err := st.Select(d, selected("first", 0, 4)); err != nil {
				t.Fatal(err)
			}
			tt.Frame()

			readOnly.Set(false)
			tt.Frame()
			tt.Frame()

			if !tt.Focused("Outside") {
				t.Fatalf("%s: selection prepared while ReadOnly stole focus from Outside upon recovery", name)
			}
		})
	}
}

func TestParagraphHitCacheReleasesSupersededDocuments(t *testing.T) {
	const count = 8
	makeSnap := func(idx int) *annotation.Document {
		paras := make([]annotation.Paragraph, count)
		for i := range paras {
			weight := s.Weight(400)
			if i == idx {
				weight = 700
			}
			paras[i] = annotation.Paragraph{
				ID:    fmt.Sprintf("p-%d", i),
				Spans: []ui.Span{{Text: fmt.Sprintf("Paragraph %d text", i), Style: s.FontWeight(weight)}},
			}
		}
		d, err := annotation.NewDocument("gc-doc", "v1", paras)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}

	first := makeSnap(0)
	docSig := ui.NewSignal(first)
	var st annotation.State
	st.Reset(first)
	for i := range count {
		if _, err := st.Add(selected(fmt.Sprintf("p-%d", i), 0, 9), fmt.Sprintf("Note %d", i)); err != nil {
			t.Fatal(err)
		}
	}

	tt := testkit.New(t, func() {
		annotation.Reader(&st, docSig.Get, annotation.ReaderOptions{Embedded: true})
	}, testkit.WithSize(460, 640), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	var weaks []weak.Pointer[annotation.Document]
	weaks = append(weaks, weak.Make(first))
	first = nil

	for i := range count {
		r, ok := tt.Find(fmt.Sprintf("Paragraph %d text", i))
		if !ok {
			t.Fatalf("paragraph %d missing", i)
		}
		tt.ClickAt(ui.Point{X: r.X + 8, Y: r.Y + r.H/2})
		tt.Frame()

		next := makeSnap((i + 1) % count)
		if i < count-1 {
			weaks = append(weaks, weak.Make(next))
		}
		docSig.Set(next)
		tt.Frame()
		next = nil
	}

	for range 5 {
		runtime.GC()
	}
	alive := 0
	for _, wp := range weaks {
		if wp.Value() != nil {
			alive++
		}
	}
	runtime.KeepAlive(tt)
	runtime.KeepAlive(&st)
	if alive != 0 {
		t.Fatalf("superseded documents retained by paragraph hit cache: alive=%d of %d", alive, len(weaks))
	}
}

func TestNewDocumentNormalizesEmptySpansAndRejectsOverLimitEarly(t *testing.T) {
	emptySpans := make([]ui.Span, 100000)
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	d, err := annotation.NewDocument("empty-spans", "v1", []annotation.Paragraph{
		{ID: "p1", Spans: emptySpans},
	})
	runtime.ReadMemStats(&after)
	if err != nil {
		t.Fatalf("empty spans failed: %v", err)
	}
	if delta := after.TotalAlloc - before.TotalAlloc; delta > 256*1024 {
		t.Fatalf("100k empty spans allocated %d bytes, want <= 256 KiB", delta)
	}
	_ = d

	overSpans := make([]ui.Span, 100000)
	overSpans[0] = ui.Span{Text: strings.Repeat("x", (256<<10)+1)}
	runtime.GC()
	runtime.ReadMemStats(&before)
	_, err = annotation.NewDocument("over-limit", "v1", []annotation.Paragraph{
		{ID: "p1", Spans: overSpans},
	})
	runtime.ReadMemStats(&after)
	if err == nil {
		t.Fatal("over-limit spans accepted")
	}
	if delta := after.TotalAlloc - before.TotalAlloc; delta > 256*1024 {
		t.Fatalf("over-limit spans allocated %d bytes before rejecting, want <= 256 KiB", delta)
	}
}

func TestDraftReplacementClearsPendingIMEComposition(t *testing.T) {
	for _, embedded := range []bool{false, true} {
		name := "floating"
		if embedded {
			name = "embedded"
		}
		t.Run(name, func(t *testing.T) {
			d := document(t, "v1")
			var st annotation.State
			if err := st.Select(d, selected("first", 0, 4)); err != nil {
				t.Fatal(err)
			}
			tt := testkit.New(t, func() {
				annotation.Reader(&st, d, annotation.ReaderOptions{Embedded: embedded})
			}, testkit.WithSize(460, 520), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()

			if !tt.Focused("Annotation comment") {
				t.Fatal("precondition: comment editor not focused")
			}
			// Start IME composition on empty draft without committing text.
			tt.Compose("中文", 2)

			// Replace draft with another range in the same paragraph.
			if err := st.Select(d, selected("first", 5, 10)); err != nil {
				t.Fatal(err)
			}
			tt.Frame()

			// Pressing Escape on the newly replaced draft must close it on the first press.
			tt.Key(0, ui.KeyEscape)
			tt.Frame()
			if st.HasSelection() {
				t.Fatalf("%s: stale IME composition blocked Escape on replaced draft", name)
			}
		})
	}
}

func TestProgrammaticMessageAndCommentUpdatesAvoidRedundantReactions(t *testing.T) {
	d := document(t, "v1")
	var st annotation.State
	st.Reset(d)
	note, err := st.Add(selected("first", 0, 4), "Initial")
	if err != nil {
		t.Fatal(err)
	}

	runs := 0
	tt := testkit.New(t, func() {
		ui.Effect(func() {
			_, _ = st.Feedback(d)
			runs++
		})
		annotation.Review(&st, d, annotation.ReviewOptions{})
	}, testkit.WithSize(420, 520), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	runs = 0
	st.SetMessage("hello")
	if runs != 1 {
		t.Fatalf("SetMessage triggered Feedback effect %d times, want 1", runs)
	}

	runs = 0
	st.SetMessage("hello")
	if runs != 0 {
		t.Fatalf("unchanged SetMessage triggered Feedback effect %d times, want 0", runs)
	}

	runs = 0
	if !st.Update(note.ID, "Updated") {
		t.Fatal("Update returned false")
	}
	if runs != 1 {
		t.Fatalf("Update triggered Feedback effect %d times, want 1", runs)
	}

	runs = 0
	if !st.Update(note.ID, "Updated") {
		t.Fatal("unchanged Update returned false")
	}
	if runs != 0 {
		t.Fatalf("unchanged Update triggered Feedback effect %d times, want 0", runs)
	}
}

func TestResetPublishesConsistentFinalState(t *testing.T) {
	d1 := document(t, "v1")
	d2 := document(t, "v2")
	var st annotation.State
	st.Reset(d1)
	if _, err := st.Add(selected("first", 0, 4), "Note on v1"); err != nil {
		t.Fatal(err)
	}
	if err := st.Select(d1, selected("second", 0, 4)); err != nil {
		t.Fatal(err)
	}
	st.SetDraft("Open draft")
	st.SetMessage("Overall message")

	type snap struct {
		msg       string
		noteCount int
		err       error
	}
	var observed []snap
	tt := testkit.New(t, func() {
		ui.Effect(func() {
			fb, err := st.Feedback(d1)
			observed = append(observed, snap{msg: st.Message(), noteCount: len(fb.Notes), err: err})
		})
		ui.Column().Style(s.Width(420), s.Gap(12)).Children(func() {
			annotation.Reader(&st, d1, annotation.ReaderOptions{Embedded: true})
			annotation.Review(&st, d1, annotation.ReviewOptions{})
		})
	}, testkit.WithSize(460, 720), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	observed = observed[:0]
	st.Reset(d2)
	for i, o := range observed {
		if !errors.Is(o.err, annotation.ErrDocumentChanged) || o.noteCount != 0 || o.msg != "" {
			t.Fatalf("Reset published inconsistent intermediate state at flush %d: %+v (all=%+v)", i, o, observed)
		}
	}
	if len(observed) > 2 {
		t.Fatalf("Reset caused %d feedback effect flushes, want <= 2", len(observed))
	}
}

func TestMultipleReviewsSharingStatePreserveActiveEditingAcrossSiblingUnmount(t *testing.T) {
	d := document(t, "v1")
	var st annotation.State
	st.Reset(d)
	if _, err := st.Add(selected("first", 0, 4), "Editable comment"); err != nil {
		t.Fatal(err)
	}
	showB := ui.NewSignal(true)
	showA := ui.NewSignal(true)
	hideB := ui.NewSignal(false)

	tt := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
			ui.Show(showA.Get, func() {
				ui.Column().Style(s.Width(320)).Children(func() {
					annotation.Review(&st, d, annotation.ReviewOptions{}).Key("review-a")
				})
			})
			ui.Show(showB.Get, func() {
				ui.Column().Style(s.Width(320)).Hidden(hideB).Children(func() {
					annotation.Review(&st, d, annotation.ReviewOptions{}).Key("review-b")
				})
			})
		})
	}, testkit.WithSize(720, 520), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	// Start editing in Review A (first matching "Annotation 1" button).
	if err := tt.Click("Annotation 1"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("Done") {
		t.Fatal("precondition: failed to enter inline editing")
	}

	// Unmounting sibling Review B must not cancel Review A's active inline editing.
	showB.Set(false)
	tt.Frame()
	if !tt.HasText("Done") {
		t.Fatal("unmounting sibling Review B canceled Review A's active inline editing")
	}

	// Re-mount Review B hidden, then unmount Review A -> editing must finish cleanly.
	hideB.Set(true)
	showB.Set(true)
	tt.Frame()
	showA.Set(false)
	tt.Frame()
	hideB.Set(false)
	tt.Frame()
	if tt.HasText("Done") {
		t.Fatal("unmounting editing Review A left stale inline editing active on Review B")
	}
}

func TestLargeRevisionDiffProgressesCleanlyAndReusesUnchangedRows(t *testing.T) {
	v1, v2, v3 := makeLargeDiffDocuments(t, 48)
	var st annotation.State
	st.Reset(v1)
	docSig := ui.NewSignal(v2)
	tt := testkit.New(t, func() {
		ui.ScrollView().Style(s.Width(680), s.Height(480)).Children(func() {
			annotation.Reader(&st, docSig.Get, annotation.ReaderOptions{})
		})
	}, testkit.WithSize(720, 520), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	if err := tt.Click("Compare changes"); err != nil {
		t.Fatal(err)
	}
	// Advance until all incremental diff chunks settle.
	frames := 0
	for range 120 {
		if !tt.FrameRequested() {
			break
		}
		tt.Frame()
		frames++
	}
	if tt.FrameRequested() {
		t.Fatalf("large revision diff did not settle after %d frames", frames)
	}
	tt.AssertZeroIdleRepaints(6)

	// Switching to v3 with identical paragraph texts must settle immediately without redoing work.
	docSig.Set(v3)
	tt.Frame()
	tt.AssertZeroIdleRepaints(6)
}
