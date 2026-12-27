package diffviewer_test

import (
	"fmt"
	"math"
	"strings"
	"testing"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestEmptySideAnnotationHeightBoundsAndRecovery(t *testing.T) {
	newSrc := strings.Repeat("added line\n", 12)
	t.Run("fixed-height-guards-overflow-and-nonfinite", func(t *testing.T) {
		cases := []struct {
			name string
			anns []editor.DiffAnnotation
		}{
			{
				name: "many-normal-notes",
				anns: func() []editor.DiffAnnotation {
					out := make([]editor.DiffAnnotation, 8)
					for i := range out {
						out[i] = editor.DiffAnnotation{Side: editor.DiffOld, Line: 0, Height: 24, Key: fmt.Sprintf("n%d", i)}
					}
					return out
				}(),
			},
			{
				name: "two-max-float32",
				anns: []editor.DiffAnnotation{
					{Side: editor.DiffOld, Line: 0, Height: math.MaxFloat32, Key: "a"},
					{Side: editor.DiffOld, Line: 0, Height: math.MaxFloat32, Key: "b"},
				},
			},
			{
				name: "positive-inf",
				anns: []editor.DiffAnnotation{
					{Side: editor.DiffOld, Line: 0, Height: float32(math.Inf(1)), Key: "inf"},
				},
			},
			{
				name: "nan",
				anns: []editor.DiffAnnotation{
					{Side: editor.DiffOld, Line: 0, Height: float32(math.NaN()), Key: "nan"},
				},
			},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				d := editor.DiffState{
					Old:              editor.NewBuffer(""),
					New:              editor.NewBuffer(newSrc),
					Layout:           editor.DiffSplit,
					Annotations:      tc.anns,
					RenderAnnotation: func(a editor.DiffAnnotation) { ui.Text(fmt.Sprint(a.Key)) },
				}
				rev := ui.NewSignal(uint64(1))
				tt := tester(t, func() {
					diffviewer.DiffViewer(&d, diffviewer.Options{
						Height:     180,
						HideHeader: true,
						HideStatus: true,
						Revision:   rev.Get,
					})
				}, 640, 260)
				tt.Frame()
				tt.Frame()

				vh := d.ViewportHeight()
				if math.IsNaN(vh) || math.IsInf(vh, 0) || vh <= 0 {
					t.Fatalf("invalid code viewport height=%v", vh)
				}
				if vh < 40 {
					t.Fatalf("code viewport starved to %v DIPs in 180 DIP stage", vh)
				}
				repaints := 0
				for range 10 {
					if tt.FrameRequested() {
						repaints++
					}
					tt.Frame()
				}
				if repaints > 0 {
					t.Fatalf("continuous repaints while showing notes: %d/10", repaints)
				}

				// Recover to a normal single note and verify viewport and idle frames.
				d.Annotations = []editor.DiffAnnotation{{Side: editor.DiffOld, Line: 0, Height: 24, Key: "ok"}}
				rev.Set(2)
				tt.Frame()
				tt.Frame()
				vh = d.ViewportHeight()
				if math.IsNaN(vh) || math.IsInf(vh, 0) || math.Abs(vh-156) > 2 {
					t.Fatalf("recovered viewport height=%v, want ~156", vh)
				}
				repaints = 0
				for range 10 {
					if tt.FrameRequested() {
						repaints++
					}
					tt.Frame()
				}
				if repaints > 0 {
					t.Fatalf("continuous repaints after recovery: %d/10", repaints)
				}
			})
		}
	})

	t.Run("fit-content-preserves-natural-height", func(t *testing.T) {
		anns := make([]editor.DiffAnnotation, 8)
		for i := range anns {
			anns[i] = editor.DiffAnnotation{Side: editor.DiffOld, Line: 0, Height: 24, Key: fmt.Sprintf("f%d", i)}
		}
		var root ui.Element
		d := editor.DiffState{
			Old:              editor.NewBuffer(""),
			New:              editor.NewBuffer("one\ntwo\n"),
			Layout:           editor.DiffSplit,
			FitContent:       true,
			Annotations:      anns,
			RenderAnnotation: func(a editor.DiffAnnotation) { ui.Text(fmt.Sprint(a.Key)) },
		}
		tt := tester(t, func() {
			root = diffviewer.DiffViewer(&d, diffviewer.Options{
				Height:     180,
				HideHeader: true,
				HideStatus: true,
			})
		}, 640, 480)
		tt.Frame()
		tt.Frame()
		if root.Bounds().H < 8*24 {
			t.Fatalf("FitContent height=%v did not preserve natural note height >= %d", root.Bounds().H, 8*24)
		}
	})
}

func TestIgnoreWhitespaceInvalidatesStatsAndNavigation(t *testing.T) {
	t.Run("off-to-on-to-off", func(t *testing.T) {
		d := editor.DiffState{
			Old: editor.NewBuffer("x y\n"),
			New: editor.NewBuffer("xy\n"),
		}
		rev := ui.NewSignal(uint64(0))
		tt := tester(t, func() {
			diffviewer.DiffViewer(&d, diffviewer.Options{
				Controls: true,
				Height:   200,
				Revision: rev.Get,
			})
		}, 720, 320)
		tt.SetLocale("en")
		tt.Frame()

		if !tt.HasText("1 / 1") && !tt.HasText("0 / 1") {
			t.Fatalf("initial toolbar missing hunk count: %v", tt.Texts())
		}
		if tt.HasText("No changes") || tt.HasText("No text differences") {
			t.Fatalf("initial diff reported no changes: %v", tt.Texts())
		}

		// Enable IgnoreWhitespace without changing buffer pointers or versions.
		d.IgnoreWhitespace = true
		rev.Set(1)
		tt.Frame()
		tt.Frame()

		if !tt.HasText("No changes") || !tt.HasText("No text differences") {
			t.Fatalf("enabling IgnoreWhitespace left stale stats/nav: texts=%v", tt.Texts())
		}

		// Disable IgnoreWhitespace again.
		d.IgnoreWhitespace = false
		rev.Set(2)
		tt.Frame()
		tt.Frame()

		if tt.HasText("No changes") || tt.HasText("No text differences") {
			t.Fatalf("disabling IgnoreWhitespace stayed on no changes: texts=%v", tt.Texts())
		}
		if !tt.HasText("+1") || !tt.HasText("−1") {
			t.Fatalf("disabling IgnoreWhitespace did not restore +1/-1: texts=%v", tt.Texts())
		}
	})

	t.Run("initial-on-to-off", func(t *testing.T) {
		d := editor.DiffState{
			Old:              editor.NewBuffer("x y\n"),
			New:              editor.NewBuffer("xy\n"),
			IgnoreWhitespace: true,
		}
		rev := ui.NewSignal(uint64(0))
		tt := tester(t, func() {
			diffviewer.DiffViewer(&d, diffviewer.Options{
				Controls: true,
				Height:   200,
				Revision: rev.Get,
			})
		}, 720, 320)
		tt.SetLocale("en")
		tt.Frame()

		if !tt.HasText("No changes") || !tt.HasText("No text differences") {
			t.Fatalf("initial ignored whitespace should show no changes: %v", tt.Texts())
		}

		d.IgnoreWhitespace = false
		rev.Set(1)
		tt.Frame()
		tt.Frame()

		if tt.HasText("No changes") || tt.HasText("No text differences") {
			t.Fatalf("disabling IgnoreWhitespace kept stale no-changes view: %v", tt.Texts())
		}
	})
}

func TestLineSelectionDragCancelledOnLayoutSwitchAndRemount(t *testing.T) {
	body := "line 1\nline 2\nline 3\nline 4\nline 5\nline 6\n"

	runCase := func(t *testing.T, mode string) {
		var callbacks []editor.DiffLineRange
		d := editor.DiffState{
			Old:           editor.NewBuffer(body),
			New:           editor.NewBuffer(body),
			Layout:        editor.DiffSplit,
			LineSelection: true,
			OnLineSelection: func(r editor.DiffLineRange) {
				callbacks = append(callbacks, r)
			},
		}
		rev := ui.NewSignal(uint64(0))
		show := ui.NewSignal(true)
		replacement := ui.NewSignal(false)
		tt := tester(t, func() {
			mount := func() {
				diffviewer.DiffViewer(&d, diffviewer.Options{
					Height:     240,
					HideHeader: true,
					HideStatus: true,
					Revision:   rev.Get,
				})
			}
			ui.Show(show, mount)
			ui.Show(replacement, mount)
		}, 720, 320)
		tt.SetLocale("en")
		tt.Frame()

		paneName := "New text"
		side := editor.DiffNew
		if mode == "old-layout-switch" {
			paneName = "Old text"
			side = editor.DiffOld
		}
		pane, ok := tt.AccessByRole(ui.RoleTextField, paneName)
		if !ok {
			t.Fatalf("missing %s", paneName)
		}
		y0 := pane.Bounds.Y + float32(d.LineTop(side, 0)) + 8
		y2 := pane.Bounds.Y + float32(d.LineTop(side, 2)) + 8
		gx := pane.Bounds.X + 12

		tt.Press(ui.Point{X: gx, Y: y0}, 0)
		tt.MoveTo(ui.Point{X: gx, Y: y2})
		tt.Frame()
		if !d.DraggingLines() {
			t.Fatal("expected line drag to be active before transition")
		}

		switch mode {
		case "layout-switch", "old-layout-switch":
			d.Layout = editor.DiffUnified
			rev.Set(1)
			tt.Frame()
		case "late-cleanup":
			replacement.Set(true)
			tt.Frame()
			if d.DraggingLines() {
				t.Fatal("replacement inherited the old drag")
			}
			show.Set(false)
			tt.Frame()
		case "unmount-remount":
			show.Set(false)
			tt.Frame()
			if d.DraggingLines() {
				t.Fatal("unmounted viewer retained the drag")
			}
			show.Set(true)
			tt.Frame()
		}

		if d.DraggingLines() {
			t.Fatalf("%s: drag survived until release", mode)
		}

		tt.Release(ui.Point{X: gx, Y: y2})
		tt.Frame()
		if d.DraggingLines() {
			t.Fatalf("%s: DraggingLines remained true after release", mode)
		}

		focusNativeCode(t, tt, "New text")
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if _, hasSel := d.SelectedLines(); hasSel {
			t.Fatalf("%s: Escape did not clear line selection", mode)
		}

		beforeCB := len(callbacks)
		newPane, _ := tt.AccessByRole(ui.RoleTextField, "New text")
		y4 := newPane.Bounds.Y + float32(d.LineTop(editor.DiffNew, 4)) + 8
		tt.MoveTo(ui.Point{X: newPane.Bounds.X + 12, Y: y4})
		tt.Frame()
		if _, hasSel := d.SelectedLines(); hasSel || len(callbacks) != beforeCB {
			t.Fatalf("%s: mouse move without press altered selection (hasSel=%v, callbacks=%d->%d)", mode, hasSel, beforeCB, len(callbacks))
		}
	}

	for _, mode := range []string{"layout-switch", "old-layout-switch", "unmount-remount", "late-cleanup"} {
		t.Run(mode, func(t *testing.T) { runCase(t, mode) })
	}
}

func TestClassicSplitWordHighlightsFollowHorizontalScroll(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	longLine := strings.Repeat("W", 180)
	d := editor.DiffState{
		Old:        editor.NewBuffer("prefix alpha\n" + longLine + "\n"),
		New:        editor.NewBuffer("prefix bravo\n" + longLine + "\n"),
		Layout:     editor.DiffSplit,
		Indicators: editor.DiffClassic,
		Wrap:       false,
	}
	rev := ui.NewSignal(uint64(0))
	tt := tester(t, func() {
		theme.AdoptAppearance(app)
		diffviewer.DiffViewer(&d, diffviewer.Options{
			Height:     160,
			HideHeader: true,
			HideStatus: true,
			Revision:   rev.Get,
		})
	}, 640, 200)
	tt.Frame()

	newPane, ok := tt.AccessByRole(ui.RoleTextField, "New text")
	if !ok {
		t.Fatal("missing New text pane")
	}
	// Scroll New side horizontally so "prefix bravo" scrolls completely out of view.
	pt := ui.Point{X: newPane.Bounds.X + newPane.Bounds.W/2, Y: newPane.Bounds.Y + 28}
	tt.MoveTo(pt)
	tt.Scroll(pt, 240, 0)
	tt.Frame()
	if d.ScrollX(editor.DiffNew) < 150 {
		t.Fatalf("new side did not scroll horizontally: scrollX=%v", d.ScrollX(editor.DiffNew))
	}

	scrolledImg := tt.Image()

	// Disable inline word highlights as pixel control.
	d.Inline = editor.DiffInlineNone
	rev.Set(1)
	tt.Frame()
	plainImg := tt.Image()

	// Check row 0 across the entire New pane (from left edge to right edge):
	// since "prefix bravo" is scrolled off-screen to the left, no highlight
	// rectangle should remain anywhere on row 0 of New pane.
	y0 := int(newPane.Bounds.Y + float32(d.LineTop(editor.DiffNew, 0)) + 2)
	y1 := int(newPane.Bounds.Y + float32(d.LineTop(editor.DiffNew, 1)) - 2)
	x0 := int(newPane.Bounds.X)
	x1 := int(newPane.Bounds.X + newPane.Bounds.W)
	diffs := 0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if scrolledImg.RGBAAt(x, y) != plainImg.RGBAAt(x, y) {
				diffs++
			}
		}
	}
	if diffs > 0 {
		t.Fatalf("stale word highlight pixels remained after horizontal scroll: %d differing pixels on row 0", diffs)
	}
}

func TestReadOnlyPreviewRebindsAnnotationRenderer(t *testing.T) {
	t.Run("line-annotation-button-rebinds", func(t *testing.T) {
		firstClicks, secondClicks, builds := 0, 0, 0
		d := &editor.DiffState{
			Old: editor.NewBuffer("alpha\nbeta\n"),
			New: editor.NewBuffer("alpha\ngamma\n"),
			Annotations: []editor.DiffAnnotation{
				{Side: editor.DiffNew, Line: 1, Height: 30, Key: "keep"},
			},
			RenderAnnotation: func(editor.DiffAnnotation) {
				builds++
				ui.Button("Review action").OnClick(func() { firstClicks++ })
			},
		}
		rev := ui.NewSignal(uint64(0))
		tt := reducedTester(t, func() {
			diffviewer.ReadOnlyPreview(d, diffviewer.PreviewOptions{Height: 200, Revision: rev.Get})
		}, 640, 260)
		tt.Frame()

		if err := tt.Click("Review action"); err != nil {
			t.Fatal(err)
		}
		if firstClicks != 1 {
			t.Fatalf("initial annotation button clicks=%d, want 1", firstClicks)
		}

		// Unrelated revision must not rebuild the annotation.
		buildsBefore := builds
		rev.Set(1)
		tt.Frame()
		if builds != buildsBefore {
			t.Fatalf("unrelated revision rebuilt annotation: %d -> %d", buildsBefore, builds)
		}

		// Replace RenderAnnotation keeping the same annotation Key.
		d.RenderAnnotation = func(editor.DiffAnnotation) {
			builds++
			ui.Button("Review action").OnClick(func() { secondClicks++ })
		}
		rev.Set(2)
		tt.Frame()
		tt.Frame()

		if err := tt.Click("Review action"); err != nil {
			t.Fatal(err)
		}
		if firstClicks != 1 || secondClicks != 1 {
			t.Fatalf("rebound annotation button fired first=%d second=%d, want 1 and 1", firstClicks, secondClicks)
		}
	})

	t.Run("empty-side-annotation-rebinds", func(t *testing.T) {
		d := &editor.DiffState{
			Old: editor.NewBuffer(""),
			New: editor.NewBuffer("added\n"),
			Annotations: []editor.DiffAnnotation{
				{Side: editor.DiffOld, Line: 0, Height: 24, Key: "note"},
			},
			RenderAnnotation: func(editor.DiffAnnotation) {
				ui.Text("before")
			},
		}
		rev := ui.NewSignal(uint64(0))
		tt := reducedTester(t, func() {
			diffviewer.ReadOnlyPreview(d, diffviewer.PreviewOptions{Height: 200, Revision: rev.Get})
		}, 640, 260)
		tt.Frame()
		if !tt.HasText("before") {
			t.Fatalf("initial empty-side annotation missing: %v", tt.Texts())
		}

		d.RenderAnnotation = func(editor.DiffAnnotation) {
			ui.Text("after")
		}
		rev.Set(1)
		tt.Frame()
		tt.Frame()
		if !tt.HasText("after") || tt.HasText("before") {
			t.Fatalf("empty-side annotation kept old renderer: %v", tt.Texts())
		}
	})
}

func TestSplitPaneGeometryRespectsSideMin(t *testing.T) {
	d := editor.DiffState{
		Old:          editor.NewBuffer(""),
		New:          editor.NewBuffer("line 1\nline 2\n"),
		Layout:       editor.DiffSplit,
		SplitPercent: 90,
		SideMin:      320,
		Annotations:  []editor.DiffAnnotation{{Side: editor.DiffOld, Line: 0, Height: 24, Key: "note"}},
		RenderAnnotation: func(editor.DiffAnnotation) {
			ui.Box().Style(st.Size(st.Fill)).Label("side-min-note")
		},
	}
	rev := ui.NewSignal(uint64(0))
	tt := tester(t, func() {
		diffviewer.DiffViewer(&d, diffviewer.Options{
			Height:     200,
			HideHeader: true,
			HideStatus: true,
			Revision:   rev.Get,
		})
	}, 820, 260)
	check := func(step string) {
		t.Helper()
		tt.Frame()
		tt.Frame()
		oldPane, ok := tt.AccessByRole(ui.RoleTextField, "Old text")
		note, found := tt.AccessNamed("side-min-note")
		if !ok || !found {
			t.Fatalf("%s: missing pane(%v) or note(%v)", step, ok, found)
		}
		if math.Abs(float64(note.Bounds.W-oldPane.Bounds.W)) > 1.0 {
			t.Fatalf("%s: note width=%v differs from native old pane width=%v", step, note.Bounds.W, oldPane.Bounds.W)
		}
	}
	check("wide-820")
	tt.Resize(500, 260)
	check("narrow-500")
	tt.Resize(820, 260)
	check("restored-820")
	d.SideMin = 240
	rev.Set(1)
	check("updated-sidemin-240")
}

func TestFindKeepsPeerMatchVisibleOnReplaceExpand(t *testing.T) {
	for _, tc := range []struct{ name, first, last, query, option string }{
		{"whole", "needles", "needle", "needle", "Whole word"},
		{"language", "$needle", "needle", "needle", "Whole word"},
		{"ascii", "K", "K", "k", ""},
		{"anchor", "aa", "a", "^a", "Regular expression"},
		{"multiline", "a", "a", `a\nb`, "Regular expression"},
		{"end-of-text", "a", "a", `a\z`, "Regular expression"},
		{"after-fold", "other", "a", `\Aa`, "Regular expression"},
		{"before-fold", "a", "a", `a\n\z`, "Regular expression"},
		{"empty", "other", "za", "^|a$", "Regular expression"},
		{"selection", "other", "needle", "needle", "Find in selection"},
		{"long", strings.Repeat("x", 300000), "needle", "needle", ""},
		{"dense", "other", strings.Repeat("a ", 150000), "a", ""},
		{"chunks", "other", strings.Repeat("x", 300000) + " " + strings.Repeat("q", 5000), strings.Repeat("q", 5000), "Whole word"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			oldLines, newLines := make([]string, 20), make([]string, 20)
			for i := range oldLines {
				oldLines[i], newLines[i] = fmt.Sprintf("old %d", i), fmt.Sprintf("new %d", i)
			}
			oldLines[0], oldLines[9] = tc.first, tc.last
			height := float32(241)
			var status string
			fold := false
			switch tc.name {
			case "dense":
				status = "100,000 of 100,000"
			case "multiline":
				// Leave room for both lines before the replacement row opens.
				height += 20
				status = "2 of 2"
				oldLines[1], oldLines[10] = "b", "b"
			case "end-of-text":
				status = "1 of 1"
				oldLines, newLines = oldLines[:10], newLines[:10]
			case "after-fold":
				status, fold = "1 of 1", true
				oldLines[3] = "a"
				copy(newLines[7:9], oldLines[7:9])
			case "before-fold":
				status, fold = "1 of 1", true
				copy(newLines[10:], oldLines[10:])
			}
			d := editor.DiffState{
				Old:             editor.NewBuffer(strings.Join(oldLines, "\n")),
				New:             editor.NewBuffer(strings.Join(newLines, "\n")),
				Layout:          editor.DiffSplit,
				Editable:        true,
				ExpandUnchanged: !fold,
				ContextLines:    -1,
				NoCaretFind:     true,
			}
			d.Old.SetLanguage(editor.LanguageNamed("javascript"))
			tt := tester(t, func() {
				diffviewer.DiffViewer(&d, diffviewer.Options{Height: height})
			}, 640, 420)
			tt.SetLocale("en")
			tt.Frame()

			focusNativeCode(t, tt, "New text")
			tt.Key(ui.Cmd, ui.KeyF)
			tt.Type(tc.query)
			if tc.option != "" {
				if err := tt.Click(tc.option); err != nil {
					t.Fatal(err)
				}
			}
			tt.Frame()
			if err := tt.Focus("Find text"); err != nil {
				t.Fatal(err)
			}
			tt.Key(ui.Shift, ui.KeyEnter)
			tt.Frame()

			if status != "" && !tt.HasText(status) {
				t.Fatalf("missing native match status %q", status)
			}
			y0 := d.LineTop(editor.DiffOld, 9) - d.ScrollY()
			y1 := d.LineTop(editor.DiffOld, 10) - d.ScrollY()
			if y0 < 0 || y1 > d.ViewportHeight() || tc.name == "multiline" && d.ScrollY() != 0 {
				t.Fatalf("setup match not in viewport: %g..%g in %g", y0, y1, d.ViewportHeight())
			}

			if err := tt.Click("Find and replace"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			tt.Frame()

			y0 = d.LineTop(editor.DiffOld, 9) - d.ScrollY()
			y1 = d.LineTop(editor.DiffOld, 10) - d.ScrollY()
			if y0 < 0 || y1 > d.ViewportHeight() {
				t.Fatalf("expanding replace bar pushed peer match out of viewport: %g..%g in %g (scrollY=%g)", y0, y1, d.ViewportHeight(), d.ScrollY())
			}
		})
	}
}

func TestSplitDividerDragWithEmptySideNotesPreservesDividerFocusAndArrows(t *testing.T) {
	d := editor.DiffState{
		Old:              editor.NewBuffer(""),
		New:              editor.NewBuffer("line 1\nline 2\n"),
		Layout:           editor.DiffSplit,
		SplitPercent:     50,
		Annotations:      []editor.DiffAnnotation{{Side: editor.DiffOld, Line: 0, Height: 24, Key: "note"}},
		RenderAnnotation: func(editor.DiffAnnotation) { ui.Box().Style(st.Size(st.Fill)).Label("file note") },
	}
	rev := ui.NewSignal(uint64(0))
	tt := tester(t, func() {
		diffviewer.DiffViewer(&d, diffviewer.Options{
			Height:   200,
			Controls: true,
			Revision: rev.Get,
		})
	}, 720, 320)
	tt.SetLocale("en")
	tt.Frame()

	focusNativeCode(t, tt, "Old text")
	oldPane, _ := tt.AccessByRole(ui.RoleTextField, "Old text")
	from := ui.Point{X: oldPane.Bounds.X + oldPane.Bounds.W + .5, Y: oldPane.Bounds.Y + 30}
	to := ui.Point{X: from.X + 40, Y: from.Y}
	tt.Drag(from, to)
	tt.Frame()

	hasFocusedSplitter := false
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleSplitter && a.Focused {
			hasFocusedSplitter = true
			break
		}
	}
	if !hasFocusedSplitter {
		t.Fatal("dragging divider with empty-side notes left no accessible focused splitter")
	}

	before := d.SplitPercent
	tt.Key(0, ui.KeyLeft)
	tt.Frame()
	if d.SplitPercent >= before {
		t.Fatalf("Left arrow after drag did not move divider: %g -> %g", before, d.SplitPercent)
	}

	// Remove annotation while splitter holds focus: arrow keys must keep working.
	d.Annotations = nil
	rev.Set(1)
	tt.Frame()
	before = d.SplitPercent
	tt.Key(0, ui.KeyLeft)
	tt.Frame()
	if d.SplitPercent >= before {
		t.Fatalf("Left arrow failed after removing empty-side note: %g -> %g", before, d.SplitPercent)
	}

	// Native keyboard traversal through Old text -> Divider -> New text remains intact.
	focusNativeCode(t, tt, "Old text")
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if div, ok := tt.AccessByRole(ui.RoleSplitter, "Divider"); !ok || !div.Focused {
		t.Fatalf("Tab from Old text did not focus native Divider: %+v", div)
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if newPane, ok := tt.AccessByRole(ui.RoleTextField, "New text"); !ok || !newPane.Focused {
		t.Fatalf("Tab from native Divider did not focus New text: %+v", newPane)
	}
}

func TestFoldedLineJumpSurvivesUnrelatedRevision(t *testing.T) {
	var oldB, newB strings.Builder
	for i := range 220 {
		line := fmt.Sprintf("line %03d\n", i+1)
		switch {
		case i < 16:
			fmt.Fprintf(&oldB, "old head %02d\n", i+1)
			fmt.Fprintf(&newB, "new head %02d\n", i+1)
		case i == 219:
			oldB.WriteString("old tail\n")
			newB.WriteString("new tail\n")
		default:
			oldB.WriteString(line)
			newB.WriteString(line)
		}
	}
	d := editor.DiffState{
		Old:              editor.NewBuffer(oldB.String()),
		New:              editor.NewBuffer(newB.String()),
		Layout:           editor.DiffSplit,
		ContextLines:     3,
		NoCaretFind:      true,
		RenderAnnotation: func(editor.DiffAnnotation) { ui.Text("remote note") },
	}
	rev := ui.NewSignal(uint64(0))
	tt := tester(t, func() {
		diffviewer.DiffViewer(&d, diffviewer.Options{
			Height:   140,
			Revision: rev.Get,
		})
	}, 680, 320)
	tt.SetLocale("en")
	tt.Frame()

	focusNativeCode(t, tt, "New text")
	tt.Key(ui.Ctrl, ui.KeyG)
	tt.Type("145")
	tt.Key(0, ui.KeyEnter)

	// Unrelated revision adding a distant annotation before the next frame.
	d.Annotations = []editor.DiffAnnotation{{Side: editor.DiffNew, Line: 185, Height: 24, Key: "far"}}
	rev.Set(1)
	tt.Frame()
	tt.Frame()
	tt.Frame()

	if d.CursorPos().Line != 144 {
		t.Fatalf("cursor line=%d, want 144", d.CursorPos().Line)
	}
	top := d.LineTop(editor.DiffNew, 144) - d.ScrollY()
	if top < 0 || top >= d.ViewportHeight() {
		t.Fatalf("line 145 ended outside viewport after unrelated revision: top=%g viewport=%g", top, d.ViewportHeight())
	}
}

func TestStatisticsButtonOffscreenKeyboardCannotOpenPopover(t *testing.T) {
	for _, variant := range []diffviewer.StatsVariant{diffviewer.StatsBar, diffviewer.StatsCompact} {
		t.Run(fmt.Sprintf("variant=%d", variant), func(t *testing.T) {
			scroll := ui.NewScrollState()
			tt := tester(t, func() {
				ui.ScrollView().Style(st.Size(st.Fill)).Scrollbars(false).TrackScroll(scroll).Children(func() {
					diffviewer.DiffStats(diffviewer.DiffCounts{
						Added:   12,
						Deleted: 4,
						Status:  diffviewer.StatsComplete,
					}, diffviewer.DiffStatsOptions{
						Label:   prop.Str("Changes"),
						Variant: variant,
					})
					ui.Box().Style(st.Height(600), st.Shrink(0))
				})
			}, 300, 200)
			tt.SetLocale("en")
			tt.Frame()

			if err := tt.Focus("Changes"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()

			// Scroll trigger completely out of view while it retains focus.
			scroll.ScrollTo(0, scroll.MaxY())
			tt.Frame()
			tt.Frame()

			for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
				tt.Key(0, key)
				tt.Frame()
				if trigger, ok := tt.AccessByRole(ui.RoleButton, "Changes"); ok && trigger.Expanded {
					t.Fatalf("key %v opened hidden popover while trigger was scrolled offscreen", key)
				}
			}

			// Scroll back into view: popover must not magically appear.
			scroll.ScrollTo(0, 0)
			tt.Frame()
			tt.Frame()
			if trigger, ok := tt.AccessByRole(ui.RoleButton, "Changes"); !ok || trigger.Expanded {
				t.Fatalf("trigger expanded after scrolling back: %+v", trigger)
			}
			if _, ok := tt.AccessByRole(ui.RoleButton, "Copy exact counts"); ok {
				t.Fatal("popover appeared upon scrolling back into view")
			}
		})
	}
}

func TestHostCollapseAllRestoresScopeHint(t *testing.T) {
	var oldB, newB strings.Builder
	oldB.WriteString("package demo\n\nfunc targetScope() {\n")
	newB.WriteString("package demo\n\nfunc targetScope() {\n")
	oldB.WriteString("\toldFirst()\n")
	newB.WriteString("\tnewFirst()\n")
	for i := range 24 {
		line := fmt.Sprintf("\twork(%d)\n", i)
		oldB.WriteString(line)
		newB.WriteString(line)
	}
	oldB.WriteString("\toldLast()\n}\n")
	newB.WriteString("\tnewLast()\n}\n")

	d := editor.DiffState{
		Old:            editor.NewBuffer(oldB.String()),
		New:            editor.NewBuffer(newB.String()),
		Layout:         editor.DiffSplit,
		ContextLines:   2,
		ExpansionLines: 5,
	}
	rev := ui.NewSignal(uint64(0))
	tt := tester(t, func() {
		diffviewer.DiffViewer(&d, diffviewer.Options{
			Height:           320,
			ShowScopeContext: true,
			Revision:         rev.Get,
		})
	}, 720, 400)
	tt.SetLocale("en")
	tt.Frame()

	if !tt.HasText("func targetScope() {") {
		t.Fatalf("initial scope hint missing: %v", tt.Texts())
	}

	if err := tt.Click("Expand down"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if tt.HasText("func targetScope() {") {
		t.Fatalf("partially expanded gap should hide scope hint: %v", tt.Texts())
	}

	d.CollapseAll()
	rev.Set(1)
	tt.Frame()
	tt.Frame()
	if !tt.HasText("func targetScope() {") {
		t.Fatalf("host CollapseAll did not restore scope hint: %v", tt.Texts())
	}
}

func TestClearedHostFontRestoresThemeMonoFont(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	wantMono := app.Tokens().Typography.MonoFont
	d := editor.DiffState{
		Old:  editor.NewBuffer("alpha\n"),
		New:  editor.NewBuffer("beta\n"),
		Font: editor.Font{Family: "Explicit"},
	}
	rev := ui.NewSignal(uint64(0))
	tt := tester(t, func() {
		theme.AdoptAppearance(app)
		diffviewer.DiffViewer(&d, diffviewer.Options{
			Height:   180,
			Revision: rev.Get,
		})
	}, 640, 260)
	tt.Frame()
	if d.Font.Family != "Explicit" {
		t.Fatalf("explicit host font overwritten: %q", d.Font.Family)
	}

	d.Font.Family = ""
	rev.Set(1)
	tt.Frame()
	if d.Font.Family != wantMono {
		t.Fatalf("clearing host font left Family=%q, want theme mono font %q", d.Font.Family, wantMono)
	}
}

func TestFocusedEditableIdleRepaintsSkipHostReads(t *testing.T) {
	d := editor.DiffState{
		Old:      editor.NewBuffer("alpha\nbeta\ngamma\n"),
		New:      editor.NewBuffer("alpha\ndelta\ngamma\n"),
		Editable: true,
	}
	var revReads, layoutReads, editableReads int
	var root ui.Element
	tt := tester(t, func() {
		root = diffviewer.DiffViewer(&d, diffviewer.Options{
			Height: 200,
			Revision: func() uint64 {
				revReads++
				return 0
			},
			Layout: func() editor.DiffLayout {
				layoutReads++
				return editor.DiffSplit
			},
			Editable: func() bool {
				editableReads++
				return true
			},
		})
	}, 640, 280)
	tt.Frame()
	focusNativeCode(t, tt, "New text")
	tt.Frame()
	tt.Frame()

	revReads, layoutReads, editableReads = 0, 0, 0
	for range 10 {
		root.Repaint()
		tt.Frame()
	}
	if revReads != 0 || layoutReads != 0 || editableReads != 0 {
		t.Fatalf("focused editable idle repaints read host callbacks: revision=%d layout=%d editable=%d", revReads, layoutReads, editableReads)
	}
}

func TestFileNotesScrollToLast(t *testing.T) {
	for _, fit := range []bool{false, true} {
		t.Run(fmt.Sprint(fit), func(t *testing.T) {
			var first, last ui.Element
			clicked := false
			d := editor.DiffState{Old: editor.NewBuffer(""), New: editor.NewBuffer("new"), Layout: editor.DiffSplit, FitContent: fit}
			for i := range 8 {
				h := float32(24)
				if fit && i == 0 {
					h = 1 << 20
				}
				d.Annotations = append(d.Annotations, editor.DiffAnnotation{Side: editor.DiffOld, Height: h, Key: i})
			}
			d.RenderAnnotation = func(a editor.DiffAnnotation) {
				el := ui.Text(fmt.Sprint(a.Key)).Style(st.Width(st.Fill), st.Height(24))
				if a.Key == 0 {
					first = el
				}
				if a.Key == 7 {
					last = el.OnClick(func() { clicked = true })
				}
			}
			outer := ui.NewScrollState()
			tt := tester(t, func() {
				ui.ScrollView().Style(st.Size(st.Fill)).TrackScroll(outer).Children(func() {
					diffviewer.DiffViewer(&d, diffviewer.Options{Height: 180, HideHeader: true, HideStatus: true})
				})
			}, 640, 260)
			tt.Frame()
			tt.Frame()
			if fit {
				outer.ScrollTo(0, outer.MaxY())
				tt.Frame()
			}
			if !last.Shown().Empty() {
				t.Fatal("last note already visible before scrolling")
			}
			y := first.Bounds().Y + 10
			if fit {
				y = 180
			}
			tt.Scroll(ui.Point{X: 50, Y: y}, 0, 200)
			tt.Frame()
			r := last.Shown()
			if r.Empty() {
				t.Fatalf("last note not visible after scroll: %+v", last.Bounds())
			}
			if err := tt.Click("7"); err != nil {
				t.Fatal(err)
			}
			if !clicked {
				t.Fatal("last note did not receive click")
			}
		})
	}
}

func TestStatisticsDismissWhileAncestorHidden(t *testing.T) {
	for _, inactive := range []bool{false, true} {
		hidden := ui.NewSignal(false)
		tt := tester(t, func() {
			ui.Column().Hidden(hidden).Children(func() {
				diffviewer.DiffStats(diffviewer.DiffCounts{Added: 8, Status: diffviewer.StatsComplete}, diffviewer.DiffStatsOptions{Label: prop.Str("Changes"), Variant: diffviewer.StatsBar})
			})
		}, 300, 220)
		tt.SetLocale("en")
		if err := tt.Click("Changes"); err != nil {
			t.Fatal(err)
		}
		if trigger, _ := tt.AccessNamed("Changes"); !trigger.Expanded {
			t.Fatal("disclosure did not open")
		}
		hidden.Set(true)
		tt.Frame()
		if inactive {
			tt.SetWindowActive(false)
			tt.SetWindowActive(true)
		} else {
			tt.SetWindowHidden(true)
			tt.SetWindowHidden(false)
		}
		hidden.Set(false)
		tt.Frame()
		if trigger, ok := tt.AccessNamed("Changes"); !ok || trigger.Expanded {
			t.Errorf("inactive=%t: restored stale disclosure", inactive)
		}
	}
}

func TestFindSuspendsWhenOnlyNotesVisible(t *testing.T) {
	scroll := ui.NewScrollState()
	d := editor.DiffState{Old: editor.NewBuffer(""), New: editor.NewBuffer("new"), Layout: editor.DiffSplit,
		Annotations: []editor.DiffAnnotation{{Side: editor.DiffOld, Height: 80}}, RenderAnnotation: func(editor.DiffAnnotation) { ui.Text("note") }}
	tt := tester(t, func() {
		ui.ScrollView().Style(st.Size(st.Fill)).TrackScroll(scroll).Children(func() {
			diffviewer.DiffViewer(&d, diffviewer.Options{Height: 220, HideHeader: true, HideStatus: true})
			ui.Box().Style(st.Height(400), st.Shrink(0))
		})
	}, 640, 260)
	tt.SetLocale("en")
	tt.Frame()
	focusNativeCode(t, tt, "New text")
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Frame()
	if _, ok := tt.AccessNamed("Find text"); !ok {
		t.Fatal("find not open")
	}
	scroll.ScrollTo(0, 160)
	tt.Frame()
	tt.Frame()
	if _, ok := tt.AccessNamed("Find text"); ok {
		t.Fatal("find remained mounted after input scrolled away")
	}
}

func BenchmarkWrapAnnotationScroll(b *testing.B) {
	for _, count := range []int{10, 200} {
		b.Run(fmt.Sprint(count), func(b *testing.B) {
			var oldB, newB strings.Builder
			anns := make([]editor.DiffAnnotation, 0, 200)
			for i := range 200 {
				fmt.Fprintf(&oldB, "old wrapped content line %03d with enough words to wrap across multiple rows in split view\n", i)
				fmt.Fprintf(&newB, "new wrapped content line %03d with enough words to wrap across multiple rows in split view\n", i)
				anns = append(anns, editor.DiffAnnotation{Side: editor.DiffNew, Line: i, Height: 20, Key: i})
			}
			d := editor.DiffState{
				Old:              editor.NewBuffer(oldB.String()),
				New:              editor.NewBuffer(newB.String()),
				Layout:           editor.DiffSplit,
				Wrap:             true,
				Annotations:      anns[:count],
				RenderAnnotation: func(editor.DiffAnnotation) { ui.Text("note") },
			}

			tt := tester(b, func() {
				diffviewer.DiffViewer(&d, diffviewer.Options{
					Height:     240,
					HideHeader: true,
					HideStatus: true,
				})
			}, 640, 280)
			tt.Frame()
			tt.Frame()
			b.ReportAllocs()
			y := float64(40)
			for b.Loop() {
				d.SetScrollY(y)
				tt.Frame()
				if d.ScrollY() != y {
					b.Fatalf("scroll=%g, want %g", d.ScrollY(), y)
				}
				y = 40 - y
			}
		})
	}
}

func BenchmarkScopeHintEditLargeFile(b *testing.B) {
	for _, middle := range []int{500, 8000, 24000} {
		b.Run(fmt.Sprintf("lines=%d", middle), func(b *testing.B) {
			var oldB, newB strings.Builder
			oldB.WriteString("package large\n\nfunc run() {\n\toldHead()\n")
			newB.WriteString("package large\n\nfunc run() {\n\tnewHead()\n")
			for i := range middle {
				line := fmt.Sprintf("\tstep(%d)\n", i)
				oldB.WriteString(line)
				newB.WriteString(line)
			}
			oldB.WriteString("\toldTail()\n}\n")
			newB.WriteString("\tnewTail()\n}\n")

			d := editor.DiffState{
				Old:          editor.NewBuffer(oldB.String()),
				New:          editor.NewBuffer(newB.String()),
				Layout:       editor.DiffSplit,
				Editable:     true,
				ContextLines: 2,
			}
			tt := tester(b, func() {
				diffviewer.DiffViewer(&d, diffviewer.Options{
					Height:           260,
					HideHeader:       true,
					HideStatus:       true,
					ShowScopeContext: true,
				})
			}, 640, 300)
			tt.Frame()
			tt.Frame()
			toggle := false
			b.ReportAllocs()
			for b.Loop() {
				ch := "A"
				if toggle {
					ch = "B"
				}
				toggle = !toggle
				d.New.Edit(editor.Edit{Start: 0, End: 1, Text: ch})
				tt.Frame()
			}
		})
	}
}

func BenchmarkDiffStatsCountUpdate(b *testing.B) {
	for _, tc := range []struct {
		name    string
		variant diffviewer.StatsVariant
	}{
		{"bar-30", diffviewer.StatsBar},
		{"compact-30", diffviewer.StatsCompact},
	} {
		b.Run(tc.name, func(b *testing.B) {
			counts := ui.NewSignal(diffviewer.DiffCounts{Added: 100, Deleted: 40, Status: diffviewer.StatsComplete})
			tt := tester(b, func() {
				ui.Column().Children(func() {
					for range 30 {
						diffviewer.DiffStats(counts.Get, diffviewer.DiffStatsOptions{
							Label:   prop.Str("Changes"),
							Variant: tc.variant,
						})
					}
				})
			}, 340, 900)
			tt.SetLocale("en")
			tt.Frame()
			n := uint64(100)
			b.ReportAllocs()
			for b.Loop() {
				n++
				counts.Set(diffviewer.DiffCounts{Added: n, Deleted: 40, Status: diffviewer.StatsComplete})
				tt.Frame()
			}
		})
	}
}
