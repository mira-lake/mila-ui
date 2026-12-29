package annotation_test

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/annotation"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDragSelectionBeyondScopeAndStaleClickIsolation(t *testing.T) {
	t.Run("DragReleaseOutsideScopeCapturesSelection", func(t *testing.T) {
		d := document(t, "v1")
		var st annotation.State
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(60)).Children(func() {
				annotation.Reader(&st, d, annotation.ReaderOptions{Embedded: true}).Key("reader")
			})
		}, testkit.WithSize(520, 480), testkit.WithReduceMotion(true))
		tt.SetLocale("en")

		r, ok := tt.Find("Same text.")
		if !ok {
			t.Fatal("source paragraph missing")
		}
		start := ui.Point{X: r.X + 2, Y: r.Y + r.H/2}
		outside := ui.Point{X: r.X + r.W + 48, Y: r.Y + r.H/2}
		tt.Press(start, 0)
		tt.MoveTo(outside)
		tt.Release(outside)
		tt.Frame()

		if !st.HasSelection() {
			t.Fatal("drag ending outside scope did not capture selection")
		}
		if _, ok := tt.Find("Annotation comment"); !ok {
			t.Fatal("comment input did not open after drag ending outside scope")
		}
	})

	t.Run("DragOutOfScopeClearsArmedHighlightClick", func(t *testing.T) {
		d, err := annotation.NewDocument("drag-click", "v1", []annotation.Paragraph{
			{ID: "first", Spans: []ui.Span{{Text: "Alpha beta gamma"}}},
			{ID: "second", Spans: []ui.Span{{Text: "Delta epsilon zeta"}}},
		})
		if err != nil {
			t.Fatal(err)
		}
		var st annotation.State
		st.Reset(d)
		if _, err := st.Add(selected("first", 0, 10), "Highlight note"); err != nil {
			t.Fatal(err)
		}
		locates := 0
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(60)).Children(func() {
				annotation.Reader(&st, d, annotation.ReaderOptions{
					Embedded: true,
					OnLocate: func(annotation.Note) { locates++ },
				}).Key("reader")
			})
		}, testkit.WithSize(520, 480), testkit.WithReduceMotion(true))
		tt.SetLocale("en")

		r1, ok := tt.Find("Alpha beta gamma")
		if !ok {
			t.Fatal("first paragraph missing")
		}
		r2, ok := tt.Find("Delta epsilon zeta")
		if !ok {
			t.Fatal("second paragraph missing")
		}
		pIn := ui.Point{X: r1.X + 1, Y: r1.Y + r1.H/2}
		pOut := ui.Point{X: r1.X - 40, Y: r1.Y + r1.H/2}
		for _, target := range []ui.Point{pIn, {X: r2.X + 1, Y: r2.Y + r2.H/2}} {
			// Press inside annotated run at offset 0, drag left outside scope (leaving
			// native selection empty) and release so neither scope nor paragraph sees
			// InputPointerUp. Re-arm before each target to verify both same-paragraph
			// and cross-paragraph isolation independently.
			tt.Press(pIn, 0)
			tt.MoveTo(pOut)
			tt.Release(pOut)
			tt.Frame()
			locates = 0

			tt.Press(pOut, 0)
			tt.MoveTo(target)
			tt.Release(target)
			tt.Frame()
			if locates != 0 {
				t.Fatalf("stale highlight click fired after releasing outside scope at %+v: locates=%d", target, locates)
			}
		}
	})

	t.Run("SecondaryButtonPressClearsArmedHighlightClick", func(t *testing.T) {
		d, err := annotation.NewDocument("right-click", "v1", []annotation.Paragraph{
			{ID: "first", Spans: []ui.Span{{Text: "Alpha beta gamma"}}},
		})
		if err != nil {
			t.Fatal(err)
		}
		var st annotation.State
		st.Reset(d)
		if _, err := st.Add(selected("first", 0, 10), "Highlight note"); err != nil {
			t.Fatal(err)
		}
		locates := 0
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Width(420), s.Padding(12)).Children(func() {
				annotation.Reader(&st, d, annotation.ReaderOptions{
					Embedded: true,
					OnLocate: func(annotation.Note) { locates++ },
				}).Key("reader")
			})
		}, testkit.WithSize(460, 400), testkit.WithReduceMotion(true))
		tt.SetLocale("en")

		r, ok := tt.Find("Alpha beta gamma")
		if !ok {
			t.Fatal("paragraph missing")
		}
		pt := ui.Point{X: r.X + 8, Y: r.Y + r.H/2}
		tt.PressButton(pt, 0, 1)
		tt.PressButton(pt, 1, 1)
		tt.ReleaseButton(pt, 0)
		tt.ReleaseButton(pt, 1)
		tt.Frame()

		if locates != 0 {
			t.Fatalf("secondary button press did not clear armed highlight click: locates=%d", locates)
		}
	})
}

func TestFloatingPopoverAllowsImmediateRedragSelection(t *testing.T) {
	paras := []annotation.Paragraph{
		{ID: "first", Spans: []ui.Span{{Text: "First paragraph sentence."}}},
		{ID: "p2", Spans: []ui.Span{{Text: "Filler paragraph two."}}},
		{ID: "p3", Spans: []ui.Span{{Text: "Filler paragraph three."}}},
		{ID: "p4", Spans: []ui.Span{{Text: "Filler paragraph four."}}},
		{ID: "p5", Spans: []ui.Span{{Text: "Filler paragraph five."}}},
		{ID: "second", Spans: []ui.Span{{Text: "Second paragraph sentence."}}},
	}
	d, err := annotation.NewDocument("redrag", "v1", paras)
	if err != nil {
		t.Fatal(err)
	}
	var st annotation.State
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(420), s.Padding(16)).Children(func() {
			annotation.Reader(&st, d, annotation.ReaderOptions{}).Key("reader")
		})
	}, testkit.WithSize(480, 720), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	r1, ok := tt.Find("First paragraph sentence.")
	if !ok {
		t.Fatal("first paragraph missing")
	}
	r2, ok := tt.Find("Second paragraph sentence.")
	if !ok {
		t.Fatal("second paragraph missing")
	}

	// Drag on the lower paragraph first so the popover opens below it and leaves
	// the top paragraph completely uncovered for an immediate re-drag.
	tt.Press(ui.Point{X: r2.X + 2, Y: r2.Y + r2.H/2}, 0)
	tt.MoveTo(ui.Point{X: r2.X + r2.W - 2, Y: r2.Y + r2.H/2})
	tt.Release(ui.Point{X: r2.X + r2.W - 2, Y: r2.Y + r2.H/2})
	tt.Frame()
	if !st.HasSelection() {
		t.Fatal("precondition: first drag did not open floating selection")
	}

	// Without pressing Escape, directly drag across the uncovered first paragraph.
	tt.Press(ui.Point{X: r1.X + 2, Y: r1.Y + r1.H/2}, 0)
	tt.MoveTo(ui.Point{X: r1.X + r1.W - 2, Y: r1.Y + r1.H/2})
	tt.Release(ui.Point{X: r1.X + r1.W - 2, Y: r1.Y + r1.H/2})
	tt.Frame()

	if !st.HasSelection() {
		t.Fatal("immediate re-drag while floating popover was open did not capture new selection")
	}
	if _, ok := tt.Find("Annotation comment"); !ok {
		t.Fatal("floating popover did not reopen for the newly dragged selection")
	}
	st.SetDraft("Replacement selection note")
	note, err := st.Collect()
	if err != nil {
		t.Fatalf("collect failed: %v", err)
	}
	if note.Range.Start.Paragraph != "first" {
		t.Fatalf("captured paragraph = %q, want %q", note.Range.Start.Paragraph, "first")
	}
}

func TestFloatingPopoverPreopenEarlyDismissDoesNotLatchClosed(t *testing.T) {
	d := document(t, "v1")
	var st annotation.State
	showReader := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(420), s.Padding(12), s.Gap(12)).Children(func() {
			ui.Button("Outside").Key("outside")
			ui.Show(showReader.Get, func() {
				annotation.Reader(&st, d, annotation.ReaderOptions{}).Key("reader")
			})
		})
	}, testkit.WithSize(480, 520), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	outsideRect, ok := tt.Find("Outside")
	if !ok {
		t.Fatal("outside button missing")
	}
	outsidePt := outsideRect.Center()

	if err := st.Select(d, selected("first", 0, 4)); err != nil {
		t.Fatal(err)
	}
	// Mount Reader with a preopened selection, then trigger an outside press
	// before Frame 1 layout settles CanAct().
	showReader.Set(true)
	tt.Press(outsidePt, 0)
	tt.Release(outsidePt)
	tt.Frame()
	tt.Frame()

	if !st.HasSelection() {
		t.Fatal("pre-CanAct outside press unexpectedly canceled open selection")
	}
	if _, ok := tt.Find("Annotation comment"); !ok {
		t.Fatal("refused early dismiss latched floating popover closed permanently")
	}

	// Replacing selection afterward must keep the floating popover visible too.
	if err := st.Select(d, selected("second", 0, 4)); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if _, ok := tt.Find("Annotation comment"); !ok {
		t.Fatal("floating popover remained latched closed after subsequent Select")
	}
}

func TestLateMountedReviewShowsNoticeWhenReaderHides(t *testing.T) {
	v1 := document(t, "v1")
	v2 := document(t, "v2")
	var st annotation.State
	st.Reset(v1)
	if _, err := st.Add(selected("first", 0, 4), "Keep note"); err != nil {
		t.Fatal(err)
	}

	hideReader := ui.NewSignal(false)
	showReview := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(420), s.Gap(12)).Children(func() {
			ui.Column().Key("reader-wrap").Hidden(hideReader).Children(func() {
				annotation.Reader(&st, v2, annotation.ReaderOptions{}).Key("reader")
			})
			ui.Show(showReview.Get, func() {
				annotation.Review(&st, v2, annotation.ReviewOptions{}).Key("review")
			})
		})
	}, testkit.WithSize(460, 760), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	noticeText := "The document changed. Notes still belong to their original version."
	if !tt.HasText(noticeText) {
		t.Fatal("precondition: Reader did not show changed-source notice")
	}

	// Mount Review after Reader has already claimed merged notice ownership.
	showReview.Set(true)
	tt.Frame()
	count := 0
	for _, txt := range tt.Texts() {
		if txt == noticeText {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("expected 1 merged notice with visible Reader + late Review, got %d", count)
	}

	// Hiding Reader must hand notice visibility over to Review.
	hideReader.Set(true)
	tt.Frame()
	if !tt.HasText(noticeText) {
		t.Fatal("hiding Reader lost changed-source notice in late-mounted Review")
	}
}

func TestReviewResetClearsOverallUndoHistoryAndIMEPreedit(t *testing.T) {
	t.Run("UndoDoesNotLeakAcrossReset", func(t *testing.T) {
		doc1 := document(t, "v1")
		doc2 := document(t, "v2")
		var st annotation.State
		st.Reset(doc1)
		tt := testkit.New(t, func() {
			annotation.Review(&st, doc1, annotation.ReviewOptions{}).Key("review")
		}, testkit.WithSize(460, 520), testkit.WithReduceMotion(true))
		tt.SetLocale("en")

		if err := tt.Click("Overall feedback"); err != nil {
			t.Fatal(err)
		}
		tt.Type("Confidential doc1")
		tt.Advance(2 * time.Second)
		tt.Type(" extra")
		if st.Message() != "Confidential doc1 extra" {
			t.Fatalf("precondition message = %q", st.Message())
		}

		st.Reset(doc2)
		tt.Frame()
		if st.Message() != "" {
			t.Fatalf("message after Reset = %q, want empty", st.Message())
		}

		if err := tt.Click("Overall feedback"); err != nil {
			t.Fatal(err)
		}
		tt.Key(ui.Ctrl, ui.KeyZ)
		tt.Frame()
		if st.Message() != "" {
			t.Fatalf("Ctrl+Z after Reset restored old document feedback: %q", st.Message())
		}
	})

	t.Run("EmptyMessageIMEPreeditClearedOnReset", func(t *testing.T) {
		doc1 := document(t, "v1")
		doc2 := document(t, "v2")
		docSig := ui.NewSignal(doc1)
		var st annotation.State
		st.Reset(doc1)
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Width(420), s.Gap(8)).Children(func() {
				ui.Button("Outside").Key("outside")
				annotation.Review(&st, docSig.Get, annotation.ReviewOptions{}).Key("review")
			})
		}, testkit.WithSize(460, 560), testkit.WithReduceMotion(true))
		tt.SetLocale("en")

		if err := tt.Click("Outside"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		overallRect, ok := tt.Find("Overall feedback")
		if !ok {
			t.Fatal("overall feedback field missing")
		}
		cleanPix := copyRectPixels(tt.Image(), overallRect)

		if err := tt.Click("Overall feedback"); err != nil {
			t.Fatal(err)
		}
		tt.Compose("中文预编辑", 5)
		tt.Frame()

		docSig.Set(doc2)
		st.Reset(doc2)
		tt.Frame()
		if err := tt.Click("Outside"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		afterRect, ok := tt.Find("Overall feedback")
		if !ok {
			t.Fatal("overall feedback field missing after Reset")
		}
		afterPix := copyRectPixels(tt.Image(), afterRect)
		if !bytes.Equal(cleanPix, afterPix) {
			t.Fatal("empty overall feedback kept stale IME preedit pixels after Reset")
		}
	})
}

func TestDraftReplacementClearsIMEVisualsHeightAndUndo(t *testing.T) {
	for _, embedded := range []bool{false, true} {
		name := "floating"
		if embedded {
			name = "embedded"
		}
		t.Run(name+"/IMEVisualsAndHeight", func(t *testing.T) {
			d := document(t, "v1")
			var st annotation.State
			if err := st.Select(d, selected("first", 0, 4)); err != nil {
				t.Fatal(err)
			}
			tt := testkit.New(t, func() {
				annotation.Reader(&st, d, annotation.ReaderOptions{Embedded: embedded})
			}, testkit.WithSize(460, 560), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()

			baseRect, ok := tt.Find("Annotation comment")
			if !ok || !tt.Focused("Annotation comment") {
				t.Fatalf("precondition: editor missing or unfocused: ok=%v", ok)
			}

			tt.Compose("第一行预编辑内容\n第二行预编辑内容\n第三行预编辑内容\n第四行预编辑内容", 20)
			tt.Frame()
			tallRect, ok := tt.Find("Annotation comment")
			if !ok {
				t.Fatal("editor missing during composition")
			}
			if tallRect.H <= baseRect.H {
				t.Fatalf("precondition: multiline preedit did not grow editor height: base=%.1f tall=%.1f", baseRect.H, tallRect.H)
			}

			// Replace selection within the same paragraph.
			if err := st.Select(d, selected("first", 5, 10)); err != nil {
				t.Fatal(err)
			}
			tt.Frame()

			afterRect, ok := tt.Find("Annotation comment")
			if !ok {
				t.Fatal("editor missing after selection replacement")
			}
			if !tt.Focused("Annotation comment") {
				t.Fatalf("%s: replaced editor lost focus (base=%+v after=%+v)", name, baseRect, afterRect)
			}
			if afterRect.H != baseRect.H {
				t.Fatalf("%s: editor height stayed expanded after replacing empty composing draft: after=%.1f want=%.1f", name, afterRect.H, baseRect.H)
			}
			// Compare rendered pixels against a freshly opened clean editor at the
			// same selection so floating popover position differences do not affect
			// the comparison.
			afterPix := copyRectPixels(tt.Image(), afterRect)
			st.Cancel()
			tt.Frame()
			if err := st.Select(d, selected("first", 5, 10)); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			cleanRect, ok := tt.Find("Annotation comment")
			if !ok {
				t.Fatal("editor missing on clean selection")
			}
			cleanPix := copyRectPixels(tt.Image(), cleanRect)
			if !bytes.Equal(cleanPix, afterPix) {
				t.Fatalf("%s: stale IME preedit glyphs remained painted after replacing empty draft (base=%+v after=%+v clean=%+v)", name, baseRect, afterRect, cleanRect)
			}
		})

		t.Run(name+"/UndoClearedOnReplacement", func(t *testing.T) {
			d := document(t, "v1")
			var st annotation.State
			if err := st.Select(d, selected("first", 0, 4)); err != nil {
				t.Fatal(err)
			}
			tt := testkit.New(t, func() {
				annotation.Reader(&st, d, annotation.ReaderOptions{Embedded: embedded})
			}, testkit.WithSize(460, 560), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()

			tt.Type("Draft 1")
			tt.Advance(2 * time.Second)
			tt.Type(" detail")
			if st.Draft() != "Draft 1 detail" {
				t.Fatalf("precondition draft = %q", st.Draft())
			}

			if err := st.Select(d, selected("first", 5, 10)); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			tt.Key(ui.Ctrl, ui.KeyZ)
			tt.Frame()
			if st.Draft() != "" {
				t.Fatalf("%s: Ctrl+Z after replacing selection restored previous draft %q", name, st.Draft())
			}
		})
	}
}

func TestHeadingDowngradeToBodyRestoresTextAccessRole(t *testing.T) {
	doc1, err := annotation.NewDocument("heading-doc", "v1", []annotation.Paragraph{
		{ID: "p1", Heading: 2, Spans: []ui.Span{{Text: "Overview"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	doc2, err := annotation.NewDocument("heading-doc", "v1", []annotation.Paragraph{
		{ID: "p1", Heading: 0, Spans: []ui.Span{{Text: "Overview"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	docSig := ui.NewSignal(doc1)
	var st annotation.State
	tt := testkit.New(t, func() {
		annotation.Reader(&st, docSig.Get, annotation.ReaderOptions{})
	}, testkit.WithSize(420, 320), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	headNode, ok := tt.AccessByRole(ui.RoleHeading, "Overview")
	if !ok || headNode.Level != 2 {
		t.Fatalf("precondition: heading node = %+v (ok=%v)", headNode, ok)
	}

	docSig.Set(doc2)
	tt.Frame()

	bodyNode, ok := tt.AccessByRole(ui.RoleText, "Overview")
	if !ok || bodyNode.Level != 0 {
		t.Fatalf("downgraded heading did not restore RoleText with Level 0: ok=%v node=%+v all=%+v", ok, bodyNode, tt.AccessAll())
	}
}

func TestInactiveWindowAndDisabledReaderKeepSingleMergedNotice(t *testing.T) {
	v1 := document(t, "v1")
	v2 := document(t, "v2")
	var st annotation.State
	st.Reset(v1)
	if _, err := st.Add(selected("first", 0, 4), "Keep note"); err != nil {
		t.Fatal(err)
	}
	disableReader := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(420), s.Gap(12)).Children(func() {
			annotation.Reader(&st, v2, annotation.ReaderOptions{}).Key("reader").Disabled(disableReader)
			annotation.Review(&st, v2, annotation.ReviewOptions{}).Key("review")
		})
	}, testkit.WithSize(460, 760), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	noticeText := "The document changed. Notes still belong to their original version."
	countNotices := func() int {
		n := 0
		for _, txt := range tt.Texts() {
			if txt == noticeText {
				n++
			}
		}
		return n
	}
	if n := countNotices(); n != 1 {
		t.Fatalf("precondition: expected 1 notice, got %d", n)
	}

	tt.SetWindowActive(false)
	tt.Frame()
	if n := countNotices(); n != 1 {
		t.Fatalf("unfocused window duplicated source-change notice: got %d", n)
	}

	tt.SetWindowActive(true)
	disableReader.Set(true)
	tt.Frame()
	tt.Frame()
	if n := countNotices(); n != 1 {
		t.Fatalf("disabled visible Reader duplicated source-change notice: got %d", n)
	}
}

func TestReaderScopeBorderFollowsScopedThemedSubtree(t *testing.T) {
	d := document(t, "v1")
	var st annotation.State
	lightTheme := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}).Theme
	blackApp := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	blackTheme := blackApp.Theme
	blackTok := blackApp.Tokens()
	themeSig := ui.NewSignal(lightTheme)

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
			ui.Themed(themeSig).Style(s.Width(s.Fill), s.Padding(12)).Children(func() {
				annotation.Reader(&st, d, annotation.ReaderOptions{}).Key("reader")
			})
		})
	}, testkit.WithSize(520, 320), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	themeSig.Set(blackTheme)
	tt.Frame()
	tt.Frame()

	hairline := color.RGBA{R: blackTok.Border.Hairline.R, G: blackTok.Border.Hairline.G, B: blackTok.Border.Hairline.B, A: 255}
	img := tt.Image()
	found := false
	for x := 40; x < 460; x++ {
		for y := 20; y <= 32; y++ {
			if img.RGBAAt(x, y) == hairline {
				found = true
				break
			}
		}
		if found {
			break
		}
	}
	if !found {
		t.Fatalf("Reader inside dynamically switched OLED ui.Themed subtree did not draw hairline frame border %v", hairline)
	}
}

func TestHighlightClickUnderScaledPoseUsesLayoutWidth(t *testing.T) {
	const lineText = "Leading words before highlighted target phrase."
	d, err := annotation.NewDocument("posed-hit", "v1", []annotation.Paragraph{
		{ID: "p1", Spans: []ui.Span{{Text: lineText}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var st annotation.State
	st.Reset(d)
	// At layout width 524 DIP this 47-char sentence fits cleanly on 1 line (~380 DIP),
	// whereas at halved Bounds().W = 262 DIP it wraps "highlighted target phrase." onto line 2.
	startOff := strings.Index(lineText, "highlighted")
	if _, err := st.Add(selected("p1", startOff, len(lineText)), "Right-half note"); err != nil {
		t.Fatal(err)
	}
	locates := 0
	tt := testkit.New(t, func() {
		ui.Box().Style(s.Width(640), s.Padding(20), s.Pose(s.Transform{ScaleX: 0.5, ScaleY: 0.5, OriginX: s.Frac(0), OriginY: s.Frac(0)})).Children(func() {
			annotation.Reader(&st, d, annotation.ReaderOptions{
				Embedded: true,
				OnLocate: func(annotation.Note) { locates++ },
			}).Key("reader")
		})
	}, testkit.WithSize(720, 420), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	r, ok := tt.Find(lineText)
	if !ok {
		t.Fatal("posed paragraph missing")
	}
	// Click near 55% across the visual (scaled) single-line box, directly on "highlighted target".
	pt := ui.Point{X: r.X + r.W*0.55, Y: r.Y + r.H/2}
	tt.ClickAt(pt)
	tt.Frame()
	if locates != 1 {
		t.Fatalf("highlight click under scaled Pose missed: locates=%d rect=%+v", locates, r)
	}
}

func TestMultipleReadersSharingStateKeepIndependentSlotsAndNotice(t *testing.T) {
	v1 := document(t, "v1")
	v2 := document(t, "v2")
	noticeText := "The document changed. Notes still belong to their original version."

	mountPair := func(t *testing.T, initialDoc *annotation.Document) (*annotation.State, *ui.Signal[bool], *ui.Signal[*annotation.Document], *ui.Element, *testkit.Harness) {
		t.Helper()
		var st annotation.State
		st.Reset(v1)
		if _, err := st.Add(selected("first", 0, 4), "Shared note"); err != nil {
			t.Fatal(err)
		}
		showB := ui.NewSignal(true)
		docSig := ui.NewSignal(initialDoc)
		var readerAEl ui.Element
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Width(420), s.Gap(12)).Children(func() {
				readerAEl = annotation.Reader(&st, docSig.Get, annotation.ReaderOptions{Embedded: true}).Key("reader-a")
				ui.Show(showB.Get, func() {
					annotation.Reader(&st, docSig.Get, annotation.ReaderOptions{Embedded: true}).Key("reader-b")
				})
				annotation.Review(&st, docSig.Get, annotation.ReviewOptions{}).Key("review")
			})
		}, testkit.WithSize(460, 960), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()
		return &st, showB, docSig, &readerAEl, tt
	}

	t.Run("UnmountSiblingKeepsSingleMergedNotice", func(t *testing.T) {
		_, showB, _, _, tt := mountPair(t, v2)
		showB.Set(false)
		tt.Frame()
		n := 0
		for _, txt := range tt.Texts() {
			if txt == noticeText {
				n++
			}
		}
		if n != 1 {
			t.Fatalf("unmounting sibling Reader B caused Review to duplicate notice: got %d", n)
		}
	})

	t.Run("UnmountSiblingKeepsFocusSlotsAndTab", func(t *testing.T) {
		st, showB, _, readerAEl, tt := mountPair(t, v1)
		if err := st.Select(v1, selected("first", 0, 4)); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		showB.Set(false)
		tt.Frame()

		if err := tt.Click("Annotation comment"); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if st.HasSelection() {
			t.Fatal("Escape did not cancel selection in remaining Reader A")
		}
		if !readerAEl.FocusWithin() {
			t.Fatal("unmounting sibling Reader B cleared Reader A's focus return slot")
		}

		// Re-open selection, click paragraph text to collapse native selection
		// without closing the draft, then press Tab to verify Reader A's editor
		// receives focus via its preserved editorSlot.
		if err := st.Select(v1, selected("first", 0, 4)); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if !tt.Focused("Annotation comment") {
			t.Fatal("remaining Reader A did not focus its draft editor")
		}
		if err := tt.Click("Same text."); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if !st.HasSelection() {
			t.Fatal("clicking paragraph text unexpectedly closed selection draft")
		}
		if tt.Focused("Annotation comment") {
			t.Fatal("precondition: editor remained focused after clicking paragraph text")
		}
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		if !tt.Focused("Annotation comment") {
			t.Fatal("Tab from remaining Reader A did not enter its draft editor")
		}
	})
}

func TestRevisionDiffUnchangedParagraphUsesScopedUIFont(t *testing.T) {
	const unchangedSample = "iiiiiiiiii iiiiiiiiii iiiiiiiiii iiiiiiiiii"
	v1, err := annotation.NewDocument("font-diff", "v1", []annotation.Paragraph{
		{ID: "same", Spans: []ui.Span{{Text: unchangedSample}}},
		{ID: "changed", Spans: []ui.Span{{Text: "old text"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	v2, err := annotation.NewDocument("font-diff", "v2", []annotation.Paragraph{
		{ID: "same", Spans: []ui.Span{{Text: unchangedSample}}},
		{ID: "changed", Spans: []ui.Span{{Text: "updated changed paragraph content"}}},
	})
	if err != nil {
		t.Fatal(err)
	}

	monoTok := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}).Tokens()
	monoTok.Typography.UIFont = "monospace"

	var st annotation.State
	st.Reset(v1)
	tt := testkit.New(t, func() {
		// Choose a width where 43 narrow 'i' characters fit on 1 line in proportional
		// sans-serif (~180 DIP) but wrap onto 2 lines in monospace (~410 DIP).
		theme.WithTokens(ui.NewSignal(&monoTok), func() {
			ui.Column().Style(s.Width(280)).Children(func() {
				annotation.Reader(&st, v2, annotation.ReaderOptions{}).Key("reader")
			})
		})
	}, testkit.WithSize(320, 480), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	// Normal document view renders `same` using monospace UIFont.
	docRect, ok := tt.Find(unchangedSample)
	if !ok {
		t.Fatal("normal view paragraph missing")
	}

	if err := tt.Click("Compare changes"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()

	// In Compare changes view, the unchanged `same` paragraph must also render
	// using monospace UIFont (identical glyphs and wrapped height).
	diffRect, ok := tt.Find(unchangedSample)
	if !ok {
		t.Fatal("unchanged paragraph missing in Compare changes view")
	}
	if diffRect.H != docRect.H {
		t.Fatalf("unchanged diff paragraph ignored scoped Typography.UIFont: diffH=%.1f docH=%.1f", diffRect.H, docRect.H)
	}
	// Compare rendered pixels inside the matching width/height box (ignoring the
	// 68-DIP right marker rail difference by comparing the common leading width).
	common := ui.Rect{X: docRect.X, Y: docRect.Y, W: min(docRect.W, diffRect.W), H: docRect.H}
	diffCommon := ui.Rect{X: diffRect.X, Y: diffRect.Y, W: min(docRect.W, diffRect.W), H: diffRect.H}
	diffPix := copyRectPixels(tt.Image(), diffCommon)
	if err := tt.Click("New version"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !bytes.Equal(diffPix, copyRectPixels(tt.Image(), common)) {
		t.Fatal("unchanged diff paragraph rendered with different font than normal document view")
	}
}

func TestRevisionDiffPausesChunkingWhileHiddenAndResumes(t *testing.T) {
	makeDoc := func(rev, prefix, tailTag string) *annotation.Document {
		paras := make([]annotation.Paragraph, 48)
		for i := range paras {
			var b strings.Builder
			for j := range 24 {
				fmt.Fprintf(&b, "%s%d节%d记录审核细则与发布排期安排以及灰度验收核对项。", prefix, i, j)
			}
			if i == 47 && tailTag != "" {
				b.WriteString(" ")
				b.WriteString(tailTag)
			}
			paras[i] = annotation.Paragraph{ID: fmt.Sprintf("p-%d", i), Spans: []ui.Span{{Text: b.String()}}}
		}
		d, err := annotation.NewDocument("hidden-diff", rev, paras)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}

	v1 := makeDoc("v1", "旧版段", "OLDTAILTAG")
	v2 := makeDoc("v2", "新版条", "NEWTAILTAG")
	var st annotation.State
	st.Reset(v1)
	hideReader := ui.NewSignal(false)

	tt := testkit.New(t, func() {
		ui.Column().Key("route").Hidden(hideReader).Children(func() {
			ui.ScrollView().Style(s.Width(680), s.Height(480)).Children(func() {
				annotation.Reader(&st, v2, annotation.ReaderOptions{})
			})
		})
	}, testkit.WithSize(720, 520), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	hasTailInsertion := func() bool {
		for _, node := range tt.AccessAll() {
			if node.Role == ui.RoleInsertion && strings.Contains(node.Name, "NEWTAILTAG") {
				return true
			}
		}
		return false
	}

	if err := tt.Click("Compare changes"); err != nil {
		t.Fatal(err)
	}
	if !tt.FrameRequested() {
		t.Fatal("precondition: expected pending diff chunks after Frame 1")
	}

	// Hiding the route must pause chunk scheduling even across multiple driven frames.
	hideReader.Set(true)
	for range 12 {
		tt.Frame()
		if tt.FrameRequested() {
			t.Fatal("hidden revision diff kept requesting frames while route was hidden")
		}
	}

	// Revealing the route must resume from pending (tail not computed while hidden)
	// and finish cleanly.
	hideReader.Set(false)
	tt.Frame()
	if hasTailInsertion() {
		t.Fatal("tail paragraph finished computing while route was hidden")
	}
	for range 120 {
		if !tt.FrameRequested() {
			break
		}
		tt.Frame()
	}
	if tt.FrameRequested() {
		t.Fatal("revealed revision diff did not settle")
	}
	if !hasTailInsertion() {
		t.Fatal("revealed revision diff did not finish tail paragraph")
	}
}

func TestOutOfScopeDragPreservesExistingDraftOnCancelAndRelease(t *testing.T) {
	for _, cancel := range []bool{true, false} {
		mode := "release"
		if cancel {
			mode = "cancel"
		}
		t.Run(mode, func(t *testing.T) {
			d, err := annotation.NewDocument("out-of-scope", "v1", []annotation.Paragraph{
				{ID: "first", Spans: []ui.Span{{Text: "Alpha beta gamma delta epsilon zeta eta theta iota kappa."}}},
				{ID: "second", Spans: []ui.Span{{Text: "Second paragraph body text."}}},
			})
			if err != nil {
				t.Fatal(err)
			}
			var st annotation.State
			if err := st.Select(d, selected("second", 0, 6)); err != nil {
				t.Fatal(err)
			}
			st.SetDraft("Keep this draft")

			var hostSawUp, hostSawCanceled bool
			tt := testkit.New(t, func() {
				ui.Current().Root().ObserveInput(func(ev ui.InputEvent) {
					if ev.Kind == ui.InputPointerUp {
						hostSawUp = true
						hostSawCanceled = ev.Canceled
					}
				})
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(60)).Children(func() {
					annotation.Reader(&st, d, annotation.ReaderOptions{Embedded: true}).Key("reader")
				})
			}, testkit.WithSize(520, 480), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()

			r, ok := tt.Find("Alpha beta gamma delta epsilon zeta eta theta iota kappa.")
			if !ok {
				t.Fatal("source paragraph missing")
			}
			start := ui.Point{X: r.X + 2, Y: r.Y + r.H/2}
			outside := ui.Point{X: r.X + r.W + 48, Y: r.Y + r.H/2}

			tt.Press(start, 0)
			tt.MoveTo(outside)
			hostSawUp, hostSawCanceled = false, false
			if cancel {
				tt.CancelPress()
			} else {
				tt.Release(outside)
			}
			tt.Frame()

			if !hostSawUp || hostSawCanceled != cancel {
				t.Fatalf("host Root().ObserveInput was clobbered: sawUp=%v sawCanceled=%v wantCanceled=%v", hostSawUp, hostSawCanceled, cancel)
			}
			if !st.HasSelection() || st.Draft() != "Keep this draft" {
				t.Fatalf("%s outside scope overwrote existing draft: hasSel=%v draft=%q", mode, st.HasSelection(), st.Draft())
			}

			// Native selection remains available for explicit Ctrl+K capture.
			tt.Key(ui.Ctrl, ui.KeyK)
			tt.Frame()
			if !st.HasSelection() || st.Draft() != "" {
				t.Fatalf("%s: explicit Ctrl+K did not adopt preserved selection: hasSel=%v draft=%q", mode, st.HasSelection(), st.Draft())
			}
		})
	}

	for _, mode := range []string{"cancel", "release", "mid_drag"} {
		t.Run("stale_in_scope_post/"+mode, func(t *testing.T) {
			d, err := annotation.NewDocument("out-of-scope-interleave", "v1", []annotation.Paragraph{
				{ID: "first", Spans: []ui.Span{{Text: "Alpha beta gamma delta epsilon zeta eta theta iota kappa."}}},
				{ID: "second", Spans: []ui.Span{{Text: "Second paragraph body text."}}},
			})
			if err != nil {
				t.Fatal(err)
			}
			var st annotation.State
			if err := st.Select(d, selected("second", 0, 6)); err != nil {
				t.Fatal(err)
			}
			st.SetDraft("Keep this draft")

			var (
				ctx          *ui.Context
				injectSecond bool
				start        ui.Point
				outside      ui.Point
				tt           *testkit.Harness
			)
			tt = testkit.New(t, func() {
				ctx = ui.Current()
				ctx.Root().ObserveInput(func(ev ui.InputEvent) {
					// Outer Root observer runs before scope's ObserveInput on the
					// first in-scope release, so this Post executes immediately
					// before the stale in-scope capture Post in the same batch.
					if injectSecond && ev.Kind == ui.InputPointerUp && ev.Button == 0 && !ev.Canceled {
						injectSecond = false
						ctx.Post(func() {
							tt.Press(start, 0)
							tt.MoveTo(outside)
							switch mode {
							case "cancel":
								tt.CancelPress()
							case "release":
								tt.Release(outside)
							}
						})
					}
				})
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(60)).Children(func() {
					annotation.Reader(&st, d, annotation.ReaderOptions{Embedded: true}).Key("reader")
				})
			}, testkit.WithSize(520, 480), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()

			r, ok := tt.Find("Alpha beta gamma delta epsilon zeta eta theta iota kappa.")
			if !ok {
				t.Fatal("source paragraph missing")
			}
			start = ui.Point{X: r.X + 2, Y: r.Y + r.H/2}
			outside = ui.Point{X: r.X + r.W + 48, Y: r.Y + r.H/2}

			// First gesture: zero-width in-scope click queues a non-lossless release
			// Post, preceded in the same batch by a second drag ending outside scope.
			tt.Press(start, 0)
			injectSecond = true
			tt.Release(start)
			tt.Frame()
			if mode == "mid_drag" {
				tt.CancelPress()
				tt.Frame()
			}

			if !st.HasSelection() || st.Draft() != "Keep this draft" {
				t.Fatalf("stale_in_scope_post/%s overwrote existing draft: hasSel=%v draft=%q", mode, st.HasSelection(), st.Draft())
			}
			note, err := st.Collect()
			if err != nil {
				t.Fatalf("Collect after preserved draft failed: %v", err)
			}
			if note.Range != selected("second", 0, 6) {
				t.Fatalf("stale_in_scope_post/%s replaced original range: got %+v, want second[0:6]", mode, note.Range)
			}

			// Verify ordinary in-scope drag-selection replacement still works.
			if err := st.Select(d, selected("second", 0, 6)); err != nil {
				t.Fatal(err)
			}
			st.SetDraft("Replaceable in-scope draft")
			tt.Frame()
			inScopeEnd := ui.Point{X: r.X + 90, Y: r.Y + r.H/2}
			tt.Press(start, 0)
			tt.MoveTo(inScopeEnd)
			tt.Release(inScopeEnd)
			tt.Frame()
			if !st.HasSelection() || st.Draft() != "" {
				t.Fatalf("normal in-scope drag did not replace draft: hasSel=%v draft=%q", st.HasSelection(), st.Draft())
			}
		})
	}

	for _, chord := range []struct {
		name string
		mods ui.Modifiers
	}{
		{"ctrl_k", ui.Ctrl},
		{"super_k", ui.Super},
	} {
		t.Run("mid_drag_shortcut/"+chord.name, func(t *testing.T) {
			d, err := annotation.NewDocument("mid-drag-k", "v1", []annotation.Paragraph{
				{ID: "first", Spans: []ui.Span{{Text: "Alpha beta gamma delta epsilon zeta eta theta iota kappa."}}},
				{ID: "second", Spans: []ui.Span{{Text: "Second paragraph body text."}}},
			})
			if err != nil {
				t.Fatal(err)
			}
			var st annotation.State
			if err := st.Select(d, selected("second", 0, 6)); err != nil {
				t.Fatal(err)
			}
			st.SetDraft("Keep this draft")

			tt := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(60)).Children(func() {
					annotation.Reader(&st, d, annotation.ReaderOptions{Embedded: true}).Key("reader")
				})
			}, testkit.WithSize(520, 480), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()

			r, ok := tt.Find("Alpha beta gamma delta epsilon zeta eta theta iota kappa.")
			if !ok {
				t.Fatal("source paragraph missing")
			}
			start := ui.Point{X: r.X + 2, Y: r.Y + r.H/2}
			outside := ui.Point{X: r.X + r.W + 48, Y: r.Y + r.H/2}

			// Start dragging and issue Ctrl/Super+K while pointer is still held.
			tt.Press(start, 0)
			tt.MoveTo(outside)
			tt.Key(chord.mods, ui.KeyK)
			tt.Frame()
			if !st.HasSelection() || st.Draft() != "Keep this draft" {
				t.Fatalf("mid-drag %s overwrote existing draft: hasSel=%v draft=%q", chord.name, st.HasSelection(), st.Draft())
			}

			// Canceling the drag leaves the existing draft intact.
			tt.CancelPress()
			tt.Frame()
			if !st.HasSelection() || st.Draft() != "Keep this draft" {
				t.Fatalf("cancel after mid-drag %s lost existing draft: hasSel=%v draft=%q", chord.name, st.HasSelection(), st.Draft())
			}

			// After the drag ends, explicit Ctrl/Super+K adopts the preserved selection.
			tt.Key(chord.mods, ui.KeyK)
			tt.Frame()
			if !st.HasSelection() || st.Draft() != "" {
				t.Fatalf("post-drag %s did not adopt preserved selection: hasSel=%v draft=%q", chord.name, st.HasSelection(), st.Draft())
			}
		})
	}
}

func TestCrossReaderDragCapturesOriginWithoutStealingOrLocate(t *testing.T) {
	d, err := annotation.NewDocument("cross-reader", "v1", []annotation.Paragraph{
		{ID: "p1", Spans: []ui.Span{{Text: "Alpha first paragraph."}}},
		{ID: "p2", Spans: []ui.Span{{Text: "Beta second paragraph."}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var st annotation.State
	st.Reset(d)
	if _, err := st.Add(selected("p2", 0, 11), "Existing note"); err != nil {
		t.Fatal(err)
	}

	locates := 0
	var readerA, readerB ui.Element
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(420), s.Gap(16)).Children(func() {
			readerA = annotation.Reader(&st, d, annotation.ReaderOptions{
				Embedded: true,
				OnLocate: func(annotation.Note) { locates++ },
			}).Key("reader-a")
			readerB = annotation.Reader(&st, d, annotation.ReaderOptions{
				Embedded: true,
				OnLocate: func(annotation.Note) { locates++ },
			}).Key("reader-b")
		})
	}, testkit.WithSize(460, 720), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	bA := readerA.Bounds()
	bB := readerB.Bounds()
	var rectA, rectB ui.Rect
	for _, n := range tt.AccessAll() {
		if n.Name == "Alpha first paragraph." && bA.Contains(n.Bounds.Center()) {
			rectA = n.Bounds
		}
		if n.Name == "Beta second paragraph." && bB.Contains(n.Bounds.Center()) {
			rectB = n.Bounds
		}
	}
	if rectA.W == 0 || rectB.W == 0 {
		t.Fatalf("missing reader paragraphs: rectA=%+v rectB=%+v", rectA, rectB)
	}

	start := ui.Point{X: rectA.X + 2, Y: rectA.Y + rectA.H/2}
	end := ui.Point{X: rectB.X + 12, Y: rectB.Y + rectB.H/2}
	tt.Press(start, 0)
	tt.MoveTo(end)
	tt.Release(end)
	tt.Frame()

	if !st.HasSelection() {
		t.Fatal("dragging from Reader A onto Reader B lost selection capture")
	}
	if locates != 0 {
		t.Fatalf("cross-reader drag triggered spurious OnLocate: locates=%d", locates)
	}
	st.SetDraft("Captured from A")
	note, err := st.Collect()
	if err != nil {
		t.Fatalf("Collect failed: %v", err)
	}
	if note.Range.Start.Paragraph != "p1" || !strings.Contains(note.Quote, "Alpha") {
		t.Fatalf("captured range = %+v quote=%q, want origin paragraph p1", note.Range, note.Quote)
	}
}

func TestNilDocumentReaderMountPreservesVisibleConflictNotice(t *testing.T) {
	v1 := document(t, "v1")
	v2 := document(t, "v2")
	var st annotation.State
	st.Reset(v1)
	if _, err := st.Add(selected("first", 0, 4), "Old note"); err != nil {
		t.Fatal(err)
	}
	hideA := ui.NewSignal(false)
	showNilB := ui.NewSignal(false)
	showReview := ui.NewSignal(false)

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(420), s.Gap(12)).Children(func() {
			ui.Column().Hidden(hideA).Children(func() {
				annotation.Reader(&st, v2, annotation.ReaderOptions{}).Key("reader-a")
			})
			ui.Show(showNilB.Get, func() {
				annotation.Reader(&st, (*annotation.Document)(nil), annotation.ReaderOptions{}).Key("reader-b")
			})
			ui.Show(showReview.Get, func() {
				annotation.Review(&st, v2, annotation.ReviewOptions{}).Key("review")
			})
		})
	}, testkit.WithSize(460, 720), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	noticeText := "The document changed. Notes still belong to their original version."
	countNotices := func() int {
		n := 0
		for _, txt := range tt.Texts() {
			if txt == noticeText {
				n++
			}
		}
		return n
	}

	if n := countNotices(); n != 1 {
		t.Fatalf("precondition: want 1 notice in Reader A, got %d", n)
	}

	showNilB.Set(true)
	tt.Frame()
	showReview.Set(true)
	tt.Frame()
	if n := countNotices(); n != 1 {
		t.Fatalf("mounting nil-document Reader B caused Review to duplicate conflict notice: got %d", n)
	}

	hideA.Set(true)
	tt.Frame()
	if n := countNotices(); n != 1 {
		t.Fatalf("hiding Reader A did not hand conflict notice to Review: got %d", n)
	}
}

func TestMultiReaderSelectionFocusOwnership(t *testing.T) {
	t.Run("ReadOnlySiblingDoesNotCancelExternalSelectFocus", func(t *testing.T) {
		d := document(t, "v1")
		var st annotation.State
		readOnlyB := ui.NewSignal(true)
		var readerA, readerB ui.Element
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Width(420), s.Gap(16)).Children(func() {
				readerB = annotation.Reader(&st, d, annotation.ReaderOptions{
					Embedded: true,
					ReadOnly: readOnlyB.Get,
				}).Key("reader-b")
				readerA = annotation.Reader(&st, d, annotation.ReaderOptions{
					Embedded: true,
				}).Key("reader-a")
			})
		}, testkit.WithSize(460, 760), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		if err := st.Select(d, selected("first", 0, 4)); err != nil {
			t.Fatal(err)
		}
		tt.Frame()

		if !readerA.FocusWithin() || readerB.FocusWithin() {
			t.Fatalf("ReadOnly sibling Reader B prevented focus in editable Reader A: inA=%v inB=%v", readerA.FocusWithin(), readerB.FocusWithin())
		}
		tt.Type("in-a")
		tt.Frame()
		if st.Draft() != "in-a" {
			t.Fatalf("editable Reader A draft editor did not receive keyboard input: draft=%q", st.Draft())
		}

		// Clearing ReadOnly on B afterwards must not steal focus away from A.
		readOnlyB.Set(false)
		tt.Frame()
		if !readerA.FocusWithin() || readerB.FocusWithin() {
			t.Fatalf("recovering Reader B stole focus from Reader A: inA=%v inB=%v", readerA.FocusWithin(), readerB.FocusWithin())
		}
	})

	t.Run("DragInSecondReaderFocusesInitiatingReader", func(t *testing.T) {
		d := document(t, "v1")
		var st annotation.State
		var readerA, readerB ui.Element
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Width(420), s.Gap(16)).Children(func() {
				readerA = annotation.Reader(&st, d, annotation.ReaderOptions{Embedded: true}).Key("reader-a")
				readerB = annotation.Reader(&st, d, annotation.ReaderOptions{Embedded: true}).Key("reader-b")
			})
		}, testkit.WithSize(460, 760), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		bB := readerB.Bounds()
		var rectB ui.Rect
		for _, n := range tt.AccessAll() {
			if n.Name == "Same text." && bB.Contains(n.Bounds.Center()) {
				rectB = n.Bounds
				break
			}
		}
		if rectB.W == 0 {
			t.Fatal("missing paragraph in Reader B")
		}
		start := ui.Point{X: rectB.X + 2, Y: rectB.Y + rectB.H/2}
		end := ui.Point{X: rectB.X + rectB.W - 4, Y: rectB.Y + rectB.H/2}
		tt.Press(start, 0)
		tt.MoveTo(end)
		tt.Release(end)
		tt.Frame()

		if !st.HasSelection() {
			t.Fatal("drag in Reader B did not open selection")
		}
		if !readerB.FocusWithin() || readerA.FocusWithin() {
			t.Fatalf("drag in Reader B focused wrong reader: inA=%v inB=%v", readerA.FocusWithin(), readerB.FocusWithin())
		}
		tt.Type("from-b")
		tt.Frame()
		if st.Draft() != "from-b" {
			t.Fatalf("drag in Reader B did not focus Reader B's draft editor: draft=%q", st.Draft())
		}
	})
}

func TestPointerDownBlurMutationBlocksSelectionCapture(t *testing.T) {
	for _, action := range []string{"reset", "select"} {
		t.Run(action, func(t *testing.T) {
			d := document(t, "v1")
			var st annotation.State
			st.Reset(d)
			var mutateOnBlur bool

			tt := testkit.New(t, func() {
				ui.Column().Style(s.Width(420), s.Gap(12)).Children(func() {
					ui.Button("Outside").Key("outside").OnFocus(func(on bool) {
						if !on && mutateOnBlur {
							mutateOnBlur = false
							if action == "reset" {
								st.Reset(d)
							} else {
								_ = st.Select(d, selected("second", 0, 6))
							}
						}
					})
					annotation.Reader(&st, d, annotation.ReaderOptions{Embedded: true}).Key("reader")
				})
			}, testkit.WithSize(460, 560), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()

			if err := tt.Click("Outside"); err != nil {
				t.Fatal(err)
			}
			if !tt.Focused("Outside") {
				t.Fatal("precondition: Outside not focused")
			}

			r, ok := tt.Find("Same text.")
			if !ok {
				t.Fatal("missing paragraph")
			}
			mutateOnBlur = true
			start := ui.Point{X: r.X + 2, Y: r.Y + r.H/2}
			end := ui.Point{X: r.X + 48, Y: r.Y + r.H/2}
			tt.Press(start, 0)
			tt.MoveTo(end)
			tt.Release(end)
			tt.Frame()

			if action == "reset" {
				if st.HasSelection() {
					t.Fatal("drag opened selection despite host OnFocus(false) calling State.Reset on same document")
				}
			} else {
				if !st.HasSelection() {
					t.Fatal("host OnFocus(false) selection disappeared")
				}
				st.SetDraft("Host selection")
				note, err := st.Collect()
				if err != nil {
					t.Fatalf("Collect failed: %v", err)
				}
				if note.Range.Start.Paragraph != "second" {
					t.Fatalf("drag overwrote host OnFocus(false) selection: got range %+v, want second", note.Range)
				}
			}
		})
	}
}

func TestMarkerFocusDoesNotTriggerSelectionCapture(t *testing.T) {
	d := document(t, "v1")
	var st annotation.State
	st.Reset(d)
	if _, err := st.Add(selected("first", 0, 4), "Existing note"); err != nil {
		t.Fatal(err)
	}
	tt := testkit.New(t, func() {
		annotation.Reader(&st, d, annotation.ReaderOptions{Embedded: true}).Key("reader")
	}, testkit.WithSize(460, 480), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	// Select text via drag, then press Escape so native selection remains while
	// draft closes, then click the margin marker and verify no draft opens.
	r, ok := tt.Find("Same text.")
	if !ok {
		t.Fatal("missing paragraph")
	}
	tt.Press(ui.Point{X: r.X + 2, Y: r.Y + r.H/2}, 0)
	tt.MoveTo(ui.Point{X: r.X + r.W - 4, Y: r.Y + r.H/2})
	tt.Release(ui.Point{X: r.X + r.W - 4, Y: r.Y + r.H/2})
	tt.Frame()
	if !st.HasSelection() {
		t.Fatal("precondition: drag did not capture")
	}
	st.Cancel()
	tt.Frame()

	if err := tt.Click("Open annotation 1"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if st.HasSelection() {
		t.Fatal("clicking margin marker reopened selection draft")
	}
}

func copyRectPixels(img *image.RGBA, r ui.Rect) []byte {
	b := img.Bounds()
	x0 := max(b.Min.X, int(r.X))
	y0 := max(b.Min.Y, int(r.Y))
	x1 := min(b.Max.X, int(r.X+r.W))
	y1 := min(b.Max.Y, int(r.Y+r.H))
	if x1 <= x0 || y1 <= y0 {
		return nil
	}
	out := make([]byte, 0, (x1-x0)*(y1-y0)*4)
	for y := y0; y < y1; y++ {
		off0 := img.PixOffset(x0, y)
		off1 := img.PixOffset(x1, y)
		out = append(out, img.Pix[off0:off1]...)
	}
	return out
}

func TestReaderLocalDirectionHighlight(t *testing.T) {
	d, err := annotation.NewDocument("short", "v1", []annotation.Paragraph{
		{ID: "first", Spans: []ui.Span{{Text: "Alpha beta"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var st annotation.State
	st.Reset(d)
	if _, err := st.Add(selected("first", 0, 10), "Note"); err != nil {
		t.Fatal(err)
	}
	locates := 0
	h := testkit.New(t, func() {
		annotation.Reader(&st, d, annotation.ReaderOptions{
			Embedded: true,
			OnLocate: func(annotation.Note) { locates++ },
		}).Direction(ui.RightToLeft)
	}, testkit.WithSize(520, 480))
	r, ok := h.Find("Alpha beta")
	if !ok {
		t.Fatal("missing paragraph")
	}
	h.ClickAt(ui.Point{X: r.X + 4, Y: r.Center().Y})
	if locates != 0 {
		t.Error("blank space activated the note")
	}
	locates = 0
	h.ClickAt(ui.Point{X: r.X + r.W - 4, Y: r.Center().Y})
	if locates != 1 {
		t.Errorf("highlight clicks = %d, want 1", locates)
	}
}
