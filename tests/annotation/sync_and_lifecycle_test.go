package annotation_test

import (
	"bytes"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"testing"
	"unsafe"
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
			beforeReset := bytes.Clone(tt.Image().Pix)

			st.Reset(tc.resetTo)
			tt.Frame()
			afterReset := bytes.Clone(tt.Image().Pix)
			if !bytes.Equal(beforeReset, afterReset) {
				t.Fatalf("%s: Reset to same-text document with shifted spans altered displayed styling", tc.name)
			}
			if _, err := st.Add(selected("p1", 0, 5), "Prefix note"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if !tt.HasText("Hello world") {
				t.Fatalf("paragraph text missing after formatting mismatch reset: %v", tt.Texts())
			}
		})
	}

	// Verify distinct span colors stay anchored to displayed span boundaries
	// even when Reset installs a same-count shifted-boundary snapshot.
	t.Run("same_count_shifted_boundary_preserves_displayed_style_pixels", func(t *testing.T) {
		displayed, err := annotation.NewDocument("doc-color", "v1", []annotation.Paragraph{
			{ID: "p1", Spans: []ui.Span{
				{Text: "AAAAAAAA", Style: s.TextColor(s.RGB(210, 20, 20))},
				{Text: "BBBBBBBB", Style: s.TextColor(s.RGB(20, 90, 210))},
			}},
		})
		if err != nil {
			t.Fatal(err)
		}
		shifted, err := annotation.NewDocument("doc-color", "v1", []annotation.Paragraph{
			{ID: "p1", Spans: []ui.Span{
				{Text: "AA", Style: s.TextColor(s.RGB(20, 180, 20))},
				{Text: "AAAAAABBBBBBBB", Style: s.TextColor(s.RGB(180, 20, 180))},
			}},
		})
		if err != nil {
			t.Fatal(err)
		}
		var st annotation.State
		tt := testkit.New(t, func() {
			annotation.Reader(&st, displayed, annotation.ReaderOptions{Embedded: true})
		}, testkit.WithSize(420, 240), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()
		wantPixels := bytes.Clone(tt.Image().Pix)

		st.Reset(shifted)
		tt.Frame()
		if !bytes.Equal(wantPixels, tt.Image().Pix) {
			t.Fatal("same-count shifted-boundary Reset painted wrong span styles on displayed document")
		}
	})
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

	for _, variant := range []string{"UnmountBeforePostThenRemount", "RecoverBeforePostThenRemount"} {
		t.Run(variant, func(t *testing.T) {
			d := document(t, "v1")
			var st annotation.State
			readOnlyA := ui.NewSignal(true)
			showA := ui.NewSignal(true)
			showB := ui.NewSignal(false)
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Width(420), s.Gap(12)).Children(func() {
					ui.Button("Outside").Key("outside")
					ui.Show(showA.Get, func() {
						annotation.Reader(&st, d, annotation.ReaderOptions{
							Embedded: true,
							ReadOnly: readOnlyA.Get,
						}).Key("reader-a")
					})
					ui.Show(showB.Get, func() {
						annotation.Reader(&st, d, annotation.ReaderOptions{
							Embedded: true,
						}).Key("reader-b")
					})
				})
			}, testkit.WithSize(460, 560), testkit.WithReduceMotion(true))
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
			ui.Flush()

			if variant == "UnmountBeforePostThenRemount" {
				showA.Set(false)
				ui.Flush()
				tt.Frame()
			} else {
				readOnlyA.Set(false)
				ui.Flush()
				tt.Frame()
				showA.Set(false)
				tt.Frame()
			}

			showB.Set(true)
			tt.Frame()
			tt.Frame()

			if !tt.Focused("Outside") {
				t.Fatalf("%s: newly mounted editable Reader B stole focus from Outside", variant)
			}
		})
	}
}

func TestSameEventRecoveryAndSelectFocusesEditor(t *testing.T) {
	t.Run("ClearReadOnlyThenSelectInSameEvent", func(t *testing.T) {
		d := document(t, "v1")
		var st annotation.State
		readOnly := ui.NewSignal(true)
		var readerEl ui.Element
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Width(420), s.Gap(12)).Children(func() {
				ui.Button("Outside").Key("outside")
				ui.Button("Recover and select").Key("recover").OnClick(func() {
					readOnly.Set(false)
					_ = st.Select(d, selected("first", 0, 4))
				})
				readerEl = annotation.Reader(&st, d, annotation.ReaderOptions{
					Embedded: true,
					ReadOnly: readOnly.Get,
				}).Key("reader")
			})
		}, testkit.WithSize(460, 560), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		if err := tt.Click("Outside"); err != nil {
			t.Fatal(err)
		}
		if err := tt.Click("Recover and select"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if !readerEl.FocusWithin() {
			t.Fatal("same-event ReadOnly clear + Select did not focus Reader")
		}
		tt.Type("typed-after-recover")
		tt.Frame()
		if st.Draft() != "typed-after-recover" {
			t.Fatalf("same-event ReadOnly clear + Select lost editor focus: draft=%q", st.Draft())
		}
	})

	t.Run("ResetConflictThenSelectInSameEvent", func(t *testing.T) {
		v1 := document(t, "v1")
		v2 := document(t, "v2")
		var st annotation.State
		st.Reset(v1)
		var readerEl ui.Element
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Width(420), s.Gap(12)).Children(func() {
				ui.Button("Outside").Key("outside")
				ui.Button("Adopt and select").Key("adopt").OnClick(func() {
					st.Reset(v2)
					_ = st.Select(v2, selected("first", 0, 4))
				})
				readerEl = annotation.Reader(&st, v2, annotation.ReaderOptions{
					Embedded: true,
				}).Key("reader")
			})
		}, testkit.WithSize(460, 560), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		if err := tt.Click("Outside"); err != nil {
			t.Fatal(err)
		}
		if err := tt.Click("Adopt and select"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if !readerEl.FocusWithin() {
			t.Fatal("same-event Reset + Select from conflict did not focus Reader")
		}
		tt.Type("typed-after-reset")
		tt.Frame()
		if st.Draft() != "typed-after-reset" {
			t.Fatalf("same-event Reset + Select from conflict lost editor focus: draft=%q", st.Draft())
		}
	})

	t.Run("SwapAvailabilityAcrossTwoReadersInSameEvent", func(t *testing.T) {
		d := document(t, "v1")
		var st annotation.State
		readOnlyA := ui.NewSignal(false)
		readOnlyB := ui.NewSignal(true)
		var readerA, readerB ui.Element
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Width(420), s.Gap(12)).Children(func() {
				ui.Button("Switch and select").Key("switch").OnClick(func() {
					readOnlyA.Set(true)
					readOnlyB.Set(false)
					_ = st.Select(d, selected("first", 0, 4))
				})
				readerA = annotation.Reader(&st, d, annotation.ReaderOptions{
					Embedded: true,
					ReadOnly: readOnlyA.Get,
				}).Key("reader-a")
				readerB = annotation.Reader(&st, d, annotation.ReaderOptions{
					Embedded: true,
					ReadOnly: readOnlyB.Get,
				}).Key("reader-b")
			})
		}, testkit.WithSize(460, 760), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()
		if err := tt.Click("Switch and select"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if !readerB.FocusWithin() || readerA.FocusWithin() {
			t.Fatalf("same-event Reader availability swap focused wrong reader: inA=%v inB=%v", readerA.FocusWithin(), readerB.FocusWithin())
		}
		tt.Type("typed-in-b")
		tt.Frame()
		if st.Draft() != "typed-in-b" {
			t.Fatalf("same-event availability swap lost Reader B editor focus: draft=%q", st.Draft())
		}
	})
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
		draft  string
		msg    string
		notes  int
		d1Err  error
		d2Fb   annotation.Feedback
		d2Err  error
		hasSel bool
	}
	var observed []snap
	tt := testkit.New(t, func() {
		ui.Effect(func() {
			_, err1 := st.Feedback(d1)
			fb2, err2 := st.Feedback(d2)
			observed = append(observed, snap{
				draft:  st.Draft(),
				msg:    st.Message(),
				notes:  len(st.Notes()),
				d1Err:  err1,
				d2Fb:   fb2,
				d2Err:  err2,
				hasSel: st.HasSelection(),
			})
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
	if len(observed) != 1 {
		t.Fatalf("Reset caused %d effect flushes, want exactly 1 (observed=%+v)", len(observed), observed)
	}
	o := observed[0]
	if o.draft != "" || o.msg != "" || o.notes != 0 || o.hasSel {
		t.Fatalf("Reset published non-empty committed state: %+v", o)
	}
	if !errors.Is(o.d1Err, annotation.ErrDocumentChanged) {
		t.Fatalf("Reset did not reject old document feedback: %+v", o)
	}
	if o.d2Err == nil || o.d2Fb.Message != "" {
		t.Fatalf("Reset exposed new document with stale message: %+v", o)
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

	countRoleName := func(role ui.AccessRole, name string) int {
		n := 0
		for _, node := range tt.AccessAll() {
			if node.Role == role && node.Name == name && !node.Offscreen {
				n++
			}
		}
		return n
	}

	// Start editing in Review A (left column).
	var reviewABtn, reviewBBtn ui.AccessInfo
	for _, node := range tt.AccessAll() {
		if node.Role == ui.RoleButton && node.Name == "Annotation 1" {
			if node.Bounds.X < 320 {
				reviewABtn = node
			} else {
				reviewBBtn = node
			}
		}
	}
	if reviewABtn.Bounds.W == 0 || reviewBBtn.Bounds.W == 0 {
		t.Fatalf("missing both Review buttons: A=%+v B=%+v", reviewABtn, reviewBBtn)
	}

	tt.ClickAt(ui.Point{X: reviewABtn.Bounds.X + reviewABtn.Bounds.W/2, Y: reviewABtn.Bounds.Y + reviewABtn.Bounds.H/2})
	tt.Frame()
	if got := countRoleName(ui.RoleButton, "Done"); got != 1 {
		t.Fatalf("editing in Review A opened %d Done buttons, want 1", got)
	}
	if got := countRoleName(ui.RoleTextField, "Annotation 1"); got != 1 {
		t.Fatalf("editing in Review A opened %d comment editors, want 1", got)
	}
	// The focused editor must be inside Review A (left half), not Review B.
	var focusedEditor ui.AccessInfo
	for _, node := range tt.AccessAll() {
		if node.Role == ui.RoleTextField && node.Name == "Annotation 1" && node.Focused {
			focusedEditor = node
		}
	}
	if focusedEditor.Bounds.W == 0 || focusedEditor.Bounds.X >= 320 {
		t.Fatalf("Review A editing did not focus Review A's editor: %+v", focusedEditor)
	}

	// Done in Review A must finish cleanly even while writable Review B is mounted.
	if err := tt.Click("Done"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if tt.HasText("Done") {
		t.Fatal("Done in Review A did not finish inline editing while Review B was mounted")
	}

	// Re-open in Review A; unmounting sibling Review B must not cancel Review A's editing.
	tt.ClickAt(ui.Point{X: reviewABtn.Bounds.X + reviewABtn.Bounds.W/2, Y: reviewABtn.Bounds.Y + reviewABtn.Bounds.H/2})
	tt.Frame()
	if got := countRoleName(ui.RoleButton, "Done"); got != 1 {
		t.Fatalf("re-opening Review A opened %d Done buttons, want 1", got)
	}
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

func TestTwoReadersSharingStateAdvanceRevisionDiffsIndependently(t *testing.T) {
	makeDualDoc := func(rev, prefix, tailTag string) *annotation.Document {
		paras := make([]annotation.Paragraph, 24)
		for i := range paras {
			var b strings.Builder
			for j := range 24 {
				fmt.Fprintf(&b, "%s%d节%d记录审核细则与发布前验证记录以及上线前检查项。", prefix, i, j)
			}
			if i == 23 && tailTag != "" {
				b.WriteString(" ")
				b.WriteString(tailTag)
			}
			paras[i] = annotation.Paragraph{ID: fmt.Sprintf("p-%d", i), Spans: []ui.Span{{Text: b.String()}}}
		}
		d, err := annotation.NewDocument("dual-diff", rev, paras)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}

	v1 := makeDualDoc("v1", "旧版段", "ZXQOLDDUAL")
	v2 := makeDualDoc("v2", "新版条", "MRKREADERA")
	v3Distinct := makeDualDoc("v3", "三版项", "PLMREADERB")

	var st annotation.State
	st.Reset(v1)
	docA := ui.NewSignal(v2)
	docB := ui.NewSignal(v3Distinct)

	tt := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(8)).Children(func() {
			ui.ScrollView().Style(s.Width(340), s.Height(480)).Children(func() {
				annotation.Reader(&st, docA.Get, annotation.ReaderOptions{}).Key("reader-a")
			})
			ui.ScrollView().Style(s.Width(340), s.Height(480)).Children(func() {
				annotation.Reader(&st, docB.Get, annotation.ReaderOptions{}).Key("reader-b")
			})
		})
	}, testkit.WithSize(720, 520), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	// Switch to diff mode via Reader A; both Readers share State's diff view mode.
	if err := tt.Click("Compare changes"); err != nil {
		t.Fatal(err)
	}
	for range 120 {
		if !tt.FrameRequested() {
			break
		}
		tt.Frame()
	}
	if tt.FrameRequested() {
		t.Fatal("shared-State dual-Reader diffs did not settle")
	}

	// Both Readers must finish through their tail paragraph (p-23) independently.
	leftTailDel, rightTailDel, foundV2Tail, foundV3Tail := false, false, false, false
	for _, node := range tt.AccessAll() {
		if node.Role == ui.RoleDeletion && strings.Contains(node.Name, "ZXQOLDDUAL") {
			if node.Bounds.X < 350 {
				leftTailDel = true
			} else {
				rightTailDel = true
			}
		}
		if node.Role == ui.RoleInsertion && strings.Contains(node.Name, "MRKREADERA") {
			foundV2Tail = true
		}
		if node.Role == ui.RoleInsertion && strings.Contains(node.Name, "PLMREADERB") {
			foundV3Tail = true
		}
	}
	if !leftTailDel || !rightTailDel || !foundV2Tail || !foundV3Tail {
		t.Fatalf("dual Readers did not finish independently: leftDel=%t rightDel=%t v2=%t v3=%t",
			leftTailDel, rightTailDel, foundV2Tail, foundV3Tail)
	}
}

func TestLocateScrollsOffscreenTargetInSharedScrollViewBeforeFocusing(t *testing.T) {
	paras := make([]annotation.Paragraph, 32)
	for i := range paras {
		paras[i] = annotation.Paragraph{
			ID:    fmt.Sprintf("p-%d", i),
			Spans: []ui.Span{{Text: fmt.Sprintf("Paragraph %d text to push review well below the scroll fold.", i)}},
		}
	}
	d, err := annotation.NewDocument("scroll-locate", "v1", paras)
	if err != nil {
		t.Fatal(err)
	}
	var st annotation.State
	st.Reset(d)
	note, err := st.Add(selected("p-0", 0, 9), "Top paragraph comment")
	if err != nil {
		t.Fatal(err)
	}

	tt := testkit.New(t, func() {
		ui.ScrollView().Style(s.Width(420), s.Height(260)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(16), s.Padding(12)).Children(func() {
				annotation.Reader(&st, d, annotation.ReaderOptions{}).Key("reader")
				annotation.Review(&st, d, annotation.ReviewOptions{}).Key("review")
			})
		})
	}, testkit.WithSize(460, 300), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	// Confirm Review quote is initially completely offscreen.
	quoteInfo, ok := tt.AccessByRole(ui.RoleButton, "Locate source for annotation 1")
	if !ok || !quoteInfo.Offscreen {
		t.Fatalf("precondition: expected Review quote to start offscreen, got ok=%v info=%+v", ok, quoteInfo)
	}

	// Click marker 1 in Reader (LocateNote) -> must scroll Review into view and focus quote.
	if err := tt.Click("Open annotation 1"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	if !tt.Focused("Locate source for annotation 1") {
		t.Fatal("LocateNote did not scroll offscreen Review into view and focus its quote")
	}
	if body, ok := tt.AccessByRole(ui.RoleButton, "Annotation 1"); !ok || body.Offscreen || body.Bounds.Y+body.Bounds.H > 260 {
		t.Errorf("body outside viewport: %+v", body.Bounds)
	}

	// Now Reader marker 1 is scrolled offscreen above; LocateSource must scroll back up and focus it.
	if !st.LocateSource(note.ID) {
		t.Fatal("LocateSource returned false")
	}
	tt.Frame()
	tt.Frame()
	if !tt.Focused("Open annotation 1") {
		t.Fatal("LocateSource did not scroll offscreen Reader back into view and focus marker 1")
	}
}

func TestRevisionDiffRowReuseDoesNotPinSupersededDocuments(t *testing.T) {
	makeDoc := func(rev string, changedIdx int, marker string) *annotation.Document {
		paras := make([]annotation.Paragraph, 12)
		for i := range paras {
			var b strings.Builder
			for j := range 16 {
				if i == changedIdx {
					fmt.Fprintf(&b, "修订%s段落%d条目%d记录新的变更内容与发布核对要点。", marker, i, j)
				} else {
					fmt.Fprintf(&b, "固定段落%d条目%d记录跨版本保持一致的变更对比文本。", i, j)
				}
			}
			paras[i] = annotation.Paragraph{ID: fmt.Sprintf("p-%d", i), Spans: []ui.Span{{Text: b.String()}}}
		}
		d, err := annotation.NewDocument("gc-diff", rev, paras)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}

	v1 := makeDoc("v1", -1, "base")
	// Modify v1 base text so every paragraph is DiffChanged against v2..v6.
	baseParas := make([]annotation.Paragraph, 12)
	for i := range baseParas {
		var b strings.Builder
		for j := range 16 {
			fmt.Fprintf(&b, "原始基线段落%d条目%d保留旧版待替换审核说明内容。", i, j)
		}
		baseParas[i] = annotation.Paragraph{ID: fmt.Sprintf("p-%d", i), Spans: []ui.Span{{Text: b.String()}}}
	}
	var err error
	v1, err = annotation.NewDocument("gc-diff", "v1", baseParas)
	if err != nil {
		t.Fatal(err)
	}

	firstNext := makeDoc("v2", 0, "v2")
	docSig := ui.NewSignal(firstNext)
	var st annotation.State
	st.Reset(v1)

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
	settleDiff := func() {
		for range 80 {
			if !tt.FrameRequested() {
				break
			}
			tt.Frame()
		}
	}
	settleDiff()

	// Track the heap backing bytes of v2's p-0 text (which is replaced in v3
	// while v2's originally-pending tail rows p-6..p-11 remain reused across v3..v6).
	v2P0Quote, err := firstNext.Quote(selected("p-0", 0, 4))
	if err != nil {
		t.Fatal(err)
	}
	v2P0Weak := weak.Make(unsafe.StringData(v2P0Quote))
	v2P0Quote = ""
	firstNext = nil

	for step := 1; step <= 5; step++ {
		next := makeDoc(fmt.Sprintf("v%d", step+2), 0, fmt.Sprintf("v%d", step+2))
		docSig.Set(next)
		tt.Frame()
		settleDiff()
		next = nil
	}

	for range 6 {
		runtime.GC()
	}
	runtime.KeepAlive(tt)
	runtime.KeepAlive(&st)
	if v2P0Weak.Value() != nil {
		t.Fatal("superseded v2 row data / span buffer remained pinned by retained diff row closures")
	}
}

func TestLargeRevisionDiffProgressesCleanlyAndReusesUnchangedRows(t *testing.T) {
	makeDoc := func(rev, prefix, headTag, tailTag string) *annotation.Document {
		paras := make([]annotation.Paragraph, 48)
		for i := range paras {
			var b strings.Builder
			for j := range 24 {
				fmt.Fprintf(&b, "%s%d节%d记录审核细则与发布排期安排以及灰度验收核对项。", prefix, i, j)
			}
			if i == 0 && headTag != "" {
				b.WriteString(" ")
				b.WriteString(headTag)
			}
			if i == 47 && tailTag != "" {
				b.WriteString(" ")
				b.WriteString(tailTag)
			}
			paras[i] = annotation.Paragraph{ID: fmt.Sprintf("p-%d", i), Spans: []ui.Span{{Text: b.String()}}}
		}
		d, err := annotation.NewDocument("large-diff", rev, paras)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}

	v1 := makeDoc("v1", "旧版段", "ZXQOLDHEAD", "ZXQOLDTAIL")
	v2 := makeDoc("v2", "新版条", "MRKNEWHEAD", "MRKTAILTWO")
	v3Tail := makeDoc("v3", "新版条", "MRKNEWHEAD", "PLMTAILTHREE")
	v4SameHead := makeDoc("v4", "新版条", "MRKNEWHEAD", "WVNTAILFOUR")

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

	hasRoleContaining := func(role ui.AccessRole, substr string) bool {
		for _, node := range tt.AccessAll() {
			if node.Role == role && strings.Contains(node.Name, substr) {
				return true
			}
		}
		return false
	}

	if err := tt.Click("Compare changes"); err != nil {
		t.Fatal(err)
	}
	// Frame 1 must compute only the initial chunk: head row is compared while tail stays pending.
	if !hasRoleContaining(ui.RoleDeletion, "ZXQOLDHEAD") {
		t.Fatal("Frame 1 did not compare head paragraph p-0")
	}
	if hasRoleContaining(ui.RoleDeletion, "ZXQOLDTAIL") {
		t.Fatal("Frame 1 synchronously compared tail paragraph p-47 instead of deferring")
	}
	if !tt.FrameRequested() {
		t.Fatal("Frame 1 did not schedule subsequent frames for pending diff rows")
	}

	// Mid-flight revision switch: advance only 2 frames, then switch to v3Tail.
	tt.Frame()
	tt.Frame()
	docSig.Set(v3Tail)
	tt.Frame()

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
	if !hasRoleContaining(ui.RoleDeletion, "ZXQOLDTAIL") || !hasRoleContaining(ui.RoleInsertion, "PLMTAILTHREE") {
		t.Fatal("tail paragraph p-47 did not finish diffing with v3 update")
	}

	// Record mounted identity of unchanged changed-row p-0, then switch to v4SameHead.
	findNodeID := func(substr string) uint64 {
		for _, node := range tt.AccessAll() {
			if node.Role == ui.RoleDeletion && strings.Contains(node.Name, substr) {
				return node.ID
			}
		}
		return 0
	}
	p0BeforeID := findNodeID("ZXQOLDHEAD")
	if p0BeforeID == 0 {
		t.Fatal("missing p-0 deletion node before revision reuse check")
	}

	docSig.Set(v4SameHead)
	tt.Frame()
	for range 20 {
		if !tt.FrameRequested() {
			break
		}
		tt.Frame()
	}
	tt.AssertZeroIdleRepaints(6)
	p0AfterID := findNodeID("ZXQOLDHEAD")
	if p0AfterID != p0BeforeID {
		t.Fatalf("unchanged diff row p-0 was remounted across revision reuse: ID %d -> %d", p0BeforeID, p0AfterID)
	}
	if !hasRoleContaining(ui.RoleInsertion, "WVNTAILFOUR") {
		t.Fatal("updated tail paragraph p-47 did not reflect v4 text")
	}
}
