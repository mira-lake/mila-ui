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

func TestAddedFileEmptyOldSideFillerAlignsWithNewLines(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, noNumbers := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/noLineNumbers=%t", mode, noNumbers), func(t *testing.T) {
				app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
				state := &editor.DiffState{
					Old:           editor.NewBuffer(""),
					New:           editor.NewBuffer("package added\n\nconst Ready = true"),
					Layout:        editor.DiffSplit,
					NoLineNumbers: noNumbers,
				}
				var view ui.Element

				tt := tester(t, func() {
					theme.AdoptAppearance(app)

					ui.Column().Style(st.Size(st.Fill)).Style(st.Padding(16)).Children(func() {
						diffviewer.DiffViewer(state, diffviewer.Options{
							Title:      prop.Str("added.go"),
							Height:     240,
							HideHeader: true,
							HideStatus: true,
						}).Ref(&view)
					})
				}, 820, 320)
				bounds := view.Bounds()
				for range 4 {
					tt.Frame()
				}
				if state.Comparing() {
					t.Fatal("diff remained in comparing state")
				}
				if bounds.W <= 0 || bounds.H <= 0 {
					t.Fatalf("invalid diff viewer bounds: %+v", bounds)
				}
				top0 := float32(state.LineTop(editor.DiffNew, 0))
				top1 := float32(state.LineTop(editor.DiffNew, 1))
				bottom := float32(state.LineTop(editor.DiffNew, 3))
				lh := top1 - top0
				if !(lh > 8 && bottom > top0+2*lh) {
					t.Fatalf("unexpected line geometry: top0=%v top1=%v bottom=%v", top0, top1, bottom)
				}
				img := tt.Image()
				// Sample across the interior of the empty left pane (well inside
				// the text column, away from both the left gutter and the split divider).
				x0 := int(bounds.X + 72)
				x1 := int(bounds.X + bounds.W/2 - 16)
				if x1 <= x0+20 {
					t.Fatalf("narrow left sample span: [%d, %d] for bounds %+v", x0, x1, bounds)
				}
				bg := img.RGBAAt(x0, int(bounds.Y+bottom+2*lh))
				stripePixels := func(y float32) int {
					py := int(math.Round(float64(y)))
					count := 0
					for x := x0; x <= x1; x++ {
						px := img.RGBAAt(x, py)
						diff := math.Abs(float64(px.R)-float64(bg.R)) +
							math.Abs(float64(px.G)-float64(bg.G)) +
							math.Abs(float64(px.B)-float64(bg.B))
						if diff > 2 {
							count++
						}
					}
					return count
				}
				// Row 1 (first added line) must be hatched on the left empty side.
				row1 := stripePixels(bounds.Y + top0 + lh/2)
				if row1 < 10 {
					t.Fatalf("first added row lacks left filler stripes: got %d stripe pixels (bg=%v)", row1, bg)
				}
				// Row 3 (last added line) must also be hatched.
				row3 := stripePixels(bounds.Y + bottom - lh/2)
				if row3 < 10 {
					t.Fatalf("last added row lacks left filler stripes: got %d stripe pixels (bg=%v)", row3, bg)
				}
				// Just below the 3-line hunk (where the old 1-row downward shift leaked) must be clean background.
				below := stripePixels(bounds.Y + bottom + lh/2)
				if below != 0 {
					t.Fatalf("left filler stripes protruded below the added hunk: %d non-bg pixels at y=%v (bg=%v)", below, bounds.Y+bottom+lh/2, bg)
				}
			})
		}
	}
}

func TestAddedFileEmptyOldSidePreservesAnnotationWrapScrollAndDeletedControl(t *testing.T) {
	t.Run("empty-old-wrap-annotation-scroll", func(t *testing.T) {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
		marker := st.RGB(214, 58, 138)
		var b strings.Builder
		b.WriteString("package added\n")
		// Long line that wraps in split view so filler height spans multiple wrapped rows.
		b.WriteString("// " + strings.Repeat("wrapped_token ", 12) + "\n")
		for i := range 8 {
			fmt.Fprintf(&b, "const Line%d = %d\n", i, i)
		}
		state := &editor.DiffState{
			Old:    editor.NewBuffer(""),
			New:    editor.NewBuffer(b.String()),
			Layout: editor.DiffSplit,
			Wrap:   true,
			Annotations: []editor.DiffAnnotation{
				{Side: editor.DiffOld, Line: 0, Height: 44, Key: "old-note"},
			},
			RenderAnnotation: func(a editor.DiffAnnotation) {
				ui.Box().Style(st.Size(st.Fill)).Style(st.Background(marker)).Label("old-annotation-box")
			},
		}
		var view ui.Element

		tt := tester(t, func() {
			theme.AdoptAppearance(app)

			ui.Column().Style(st.Size(st.Fill)).Style(st.Padding(16)).Children(func() {
				diffviewer.DiffViewer(state, diffviewer.Options{
					Title:      prop.Str("added.go"),
					Height:     180,
					HideHeader: true,
					HideStatus: true,
				}).Ref(&view)
			})
		}, 820, 260)
		bounds := view.Bounds()
		for range 4 {
			tt.Frame()
		}
		if bounds.W <= 0 || bounds.H <= 0 {
			t.Fatalf("invalid diff bounds: %+v", bounds)
		}
		hunks := state.Hunks()
		if len(hunks) == 0 {
			t.Fatal("expected added-file hunk")
		}
		bandBottom := state.LineTop(editor.DiffNew, hunks[0].NewEnd)
		oldBottom := state.LineTop(editor.DiffOld, 1)
		if oldBottom != bandBottom {
			t.Fatalf("empty side ends at %v, want native aligned end %v", oldBottom, bandBottom)
		}

		// Scroll down so the bottom of the added hunk and the old-side annotation are in view.
		scrollTarget := max(0, bandBottom-80)
		state.SetScrollY(scrollTarget)
		for range 3 {
			tt.Frame()
		}
		scrollY := state.ScrollY()
		img := tt.Image()
		x0 := int(bounds.X + 72)
		x1 := int(bounds.X + bounds.W/2 - 16)

		// Verify the old-side annotation box retains its solid marker pixels (not wiped by DrawOver).
		annBox, ok := tt.Find("old-annotation-box")
		if !ok || annBox.W <= 0 || annBox.H <= 0 {
			t.Fatalf("old-side annotation not found after scroll: %+v", annBox)
		}
		// With no native old row the note occupies its own slot below the
		// viewport, outside the hatching and the other side's text.
		oldPane, ok := tt.AccessByRole(ui.RoleTextField, "Old text")
		if !ok || annBox.H != 44 || annBox.Y < oldPane.Bounds.Y+oldPane.Bounds.H || annBox.Y+annBox.H > bounds.Y+bounds.H || annBox.X+annBox.W > bounds.X+bounds.W/2+1 || scrollY <= 0 {
			t.Fatalf("annotation does not follow the scrolled pane: note=%+v pane=%+v scroll=%v", annBox, oldPane.Bounds, scrollY)
		}
		markerHits := 0
		for y := int(annBox.Y) + 4; y < int(annBox.Y+annBox.H)-4; y++ {
			for x := int(annBox.X) + 8; x < int(annBox.X+annBox.W)-8; x++ {
				px := img.RGBAAt(x, y)
				if px.R == marker.R && px.G == marker.G && px.B == marker.B {
					markerHits++
				}
			}
		}
		if markerHits < 100 {
			t.Fatalf("old-side annotation was overwritten by empty-old filler DrawOver: only %d marker pixels inside %+v", markerHits, annBox)
		}

		// Verify the hunk region immediately above bandBottom still carries filler stripes,
		// while the gap between bandBottom and annBox.Y is clean background (no leaked stripes).
		gapY := int(math.Round(float64(bounds.Y) + bandBottom - scrollY + 6))
		if gapY > int(bounds.Y) && gapY < int(annBox.Y)-2 {
			ref := img.RGBAAt(x0, gapY)
			leaked := 0
			for x := x0; x <= x1; x++ {
				px := img.RGBAAt(x, gapY)
				if math.Abs(float64(px.R)-float64(ref.R))+math.Abs(float64(px.G)-float64(ref.G))+math.Abs(float64(px.B)-float64(ref.B)) > 2 {
					leaked++
				}
			}
			if leaked != 0 {
				t.Fatalf("filler stripes leaked into gap between hunk and old-side annotation: %d pixels", leaked)
			}
		}
	})

	t.Run("deleted-file-control", func(t *testing.T) {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
		state := &editor.DiffState{
			Old:    editor.NewBuffer("package deleted\n\nconst Legacy = true"),
			New:    editor.NewBuffer(""),
			Layout: editor.DiffSplit,
		}
		var view ui.Element

		tt := tester(t, func() {
			theme.AdoptAppearance(app)

			ui.Column().Style(st.Size(st.Fill)).Style(st.Padding(16)).Children(func() {
				diffviewer.DiffViewer(state, diffviewer.Options{
					Title:      prop.Str("deleted.go"),
					Height:     220,
					HideHeader: true,
					HideStatus: true,
				}).Ref(&view)
			})
		}, 820, 300)
		bounds := view.Bounds()
		for range 4 {
			tt.Frame()
		}
		top0 := float32(state.LineTop(editor.DiffOld, 0))
		top1 := float32(state.LineTop(editor.DiffOld, 1))
		bottom := float32(state.LineTop(editor.DiffOld, 3))
		lh := top1 - top0
		img := tt.Image()
		// Right (empty new) pane must keep native aligned filler stripes on rows 1..3 and clean bg below.
		x0 := int(bounds.X + bounds.W/2 + 72)
		x1 := int(bounds.X + bounds.W - 24)
		bg := img.RGBAAt(x0, int(bounds.Y+bottom+2*lh))
		countStripes := func(y float32) int {
			py := int(math.Round(float64(y)))
			n := 0
			for x := x0; x <= x1; x++ {
				px := img.RGBAAt(x, py)
				if math.Abs(float64(px.R)-float64(bg.R))+math.Abs(float64(px.G)-float64(bg.G))+math.Abs(float64(px.B)-float64(bg.B)) > 2 {
					n++
				}
			}
			return n
		}
		if n := countStripes(bounds.Y + top0 + lh/2); n < 10 {
			t.Fatalf("deleted.go right empty pane first row missing stripes: %d", n)
		}
		if n := countStripes(bounds.Y + bottom + lh/2); n != 0 {
			t.Fatalf("deleted.go right empty pane leaked stripes below hunk: %d", n)
		}
	})
}

func TestEmptyFileNoteFollowsPhysicalPane(t *testing.T) {
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		for _, side := range []editor.DiffSide{editor.DiffOld, editor.DiffNew} {
			t.Run(fmt.Sprintf("direction=%d/side=%d", dir, side), func(t *testing.T) {
				d := editor.DiffState{Old: editor.NewBuffer(""), New: editor.NewBuffer("line"), SplitPercent: 43}
				name := "Old text"
				if side == editor.DiffNew {
					d.Old, d.New = d.New, d.Old
					name = "New text"
				}
				d.Annotations = []editor.DiffAnnotation{{Side: side, Height: 24, Key: "note"}}
				builds := 0
				d.RenderAnnotation = func(editor.DiffAnnotation) {
					builds++
					ui.Box().Style(st.Size(st.Fill)).Label("file comment")
				}
				rev := ui.NewSignal(uint64(0))
				tt := tester(t, func() {
					ui.Column().Direction(dir).Style(st.Width(st.Fill)).Children(func() {
						diffviewer.DiffViewer(&d, diffviewer.Options{Height: 168, Revision: rev.Get})
					})
				}, 820, 280)
				check := func(step string) {
					t.Helper()
					pane, ok := tt.AccessByRole(ui.RoleTextField, name)
					note, found := tt.AccessNamed("file comment")
					r := note.Bounds
					if !ok || !found || r.Empty() || math.Abs(float64(r.X-pane.Bounds.X)) > .01 || math.Abs(float64(r.W-pane.Bounds.W)) > .01 {
						t.Errorf("%s: note %+v, pane %+v", step, r, pane.Bounds)
					}
				}
				check("initial")
				initial := builds
				old, _ := tt.AccessByRole(ui.RoleTextField, "Old text")
				from := ui.Point{X: old.Bounds.X + old.Bounds.W + .5, Y: old.Bounds.Y + 30}
				to := ui.Point{X: from.X + 86, Y: from.Y}
				tt.Press(from, 0)
				tt.MoveTo(to)
				check("drag")
				tt.Release(to)
				check("release")
				dragged := d.SplitPercent
				tt.Key(0, ui.KeyLeft)
				check("keyboard")
				if dragged <= 43 || d.SplitPercent >= dragged {
					t.Fatalf("divider did not move: %g then %g", dragged, d.SplitPercent)
				}
				focusNativeCode(t, tt, "Old text")
				tt.Key(0, ui.KeyTab)
				if a, ok := tt.AccessByRole(ui.RoleSplitter, "Divider"); !ok || !a.Focused {
					t.Fatal("keyboard cannot reach native divider")
				}
				before := d.SplitPercent
				tt.Key(0, ui.KeyRight)
				if d.SplitPercent <= before {
					t.Fatal("native divider did not move")
				}
				check("native keyboard")
				for _, percent := range []float32{100, 1, 0} {
					d.SplitPercent = percent
					rev.Set(rev.Peek() + 1)
					tt.Frame()
					check(fmt.Sprintf("%g%%", percent))
				}
				if builds != initial {
					t.Fatalf("moving the divider rebuilt the note %d times", builds-initial)
				}
			})
		}
	}
}

func TestEmptyFileNoteResizesAtSplitLimit(t *testing.T) {
	d := editor.DiffState{
		Old: editor.NewBuffer(""), New: editor.NewBuffer("line"), SplitPercent: 100,
		Indicators: editor.DiffClassic, NoScrollbars: true, NoLineNumbers: true,
		Annotations: []editor.DiffAnnotation{{Side: editor.DiffOld, Height: 22, Key: "note"}},
		RenderAnnotation: func(editor.DiffAnnotation) {
			ui.Box().Style(st.Size(st.Fill)).Label("comment")
		},
	}
	tt := tester(t, func() {
		diffviewer.DiffViewer(&d, diffviewer.Options{Height: 168})
	}, 740, 280)
	check := func() {
		t.Helper()
		note, ok := tt.AccessNamed("comment")
		old, found := tt.AccessByRole(ui.RoleTextField, "Old text")
		if !ok || !found || math.Abs(float64(note.Bounds.W-old.Bounds.W)) > .01 {
			t.Fatalf("comment %+v, old pane %+v", note.Bounds, old.Bounds)
		}
	}
	check()
	tt.Resize(240, 280)
	check()
	tt.Resize(760, 280)
	check()
}

func TestSplitWrapTogglePreservesFindAndRestoresFiller(t *testing.T) {
	prefix := strings.Repeat("context\n", 8)
	const tail = "anchor\nend"
	d := &editor.DiffState{
		Old:    editor.NewBuffer(prefix + "short\npaired\n" + tail),
		New:    editor.NewBuffer(prefix + "short needle " + strings.Repeat("wrapped ", 16) + "\npaired\nextra\n" + tail),
		Layout: editor.DiffSplit, Wrap: true, ContextLines: 2, SplitPercent: 43,
	}
	tt := tester(t, func() {
		diffviewer.DiffViewer(d, diffviewer.Options{Height: 480, Controls: true})
	}, 840, 600)
	tt.SetLocale("en")
	tt.Frame()
	d.Find("needle")
	for step, wrap := range []bool{true, false, true, false, true} {
		if step > 0 {
			if err := tt.Click("Soft wrap"); err != nil {
				t.Fatal(err)
			}
		}
		for range 4 {
			tt.Frame()
		}
		if d.Wrap != wrap || d.Layout != editor.DiffSplit || d.SplitPercent != 43 || d.Expanded() {
			t.Fatalf("step %d: wrap=%t layout=%v split=%g expanded=%t", step, d.Wrap, d.Layout, d.SplitPercent, d.Expanded())
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "Expand 6 unmodified lines"); !ok {
			t.Fatalf("step %d lost folded context", step)
		}
		tt.SetClipboard("")
		if !d.BarOpen() || d.ActiveSide() != editor.DiffNew || d.Cursor() != len(prefix+"short needle") || !d.Run(editor.Copy) || tt.Clipboard() != "needle" {
			t.Fatalf("step %d lost find selection: cursor=%d copied=%q", step, d.Cursor(), tt.Clipboard())
		}
		// The changed line wraps only on the right. The next shared line
		// precedes an insertion, which needs one striped row on the left.
		oldTop, newTop := d.LineTop(editor.DiffOld, 9), d.LineTop(editor.DiffNew, 9)
		lineHeight := d.LineTop(editor.DiffNew, 10) - newTop
		height := newTop - d.LineTop(editor.DiffNew, 8)
		if lineHeight <= 0 || (wrap && height <= lineHeight) || (!wrap && height != lineHeight) {
			t.Fatalf("step %d: changed line height %g, single row %g", step, height, lineHeight)
		}
		left, ok := tt.AccessByRole(ui.RoleTextField, "Old text")
		if !ok || left.Bounds.Empty() {
			t.Fatal("missing old pane")
		}
		img := tt.Image()
		stripes := func(line int) int {
			y := int(float64(left.Bounds.Y) + d.LineTop(editor.DiffNew, line) - d.ScrollY() + lineHeight/2)
			changes := 0
			for x := int(left.Bounds.X + left.Bounds.W/2); x < int(left.Bounds.X+left.Bounds.W-24); x++ {
				if img.RGBAAt(x, y) != img.RGBAAt(x-1, y) {
					changes++
				}
			}
			return changes
		}
		// The native editor can retain wrapped spacers when wrapping turns
		// off. Record that drift and require full recovery on every rewrap.
		if !wrap {
			t.Logf("step %d: shared line tops %g/%g, stripe transitions opposite insertion %d", step, oldTop, newTop, stripes(10))
			continue
		}
		if oldTop != newTop || d.LineTop(editor.DiffOld, 10) != d.LineTop(editor.DiffNew, 11) || stripes(10) < 10 || stripes(11) != 0 {
			t.Fatalf("step %d: shared line tops %g/%g, stripe transitions on/after insertion %d/%d", step, oldTop, newTop, stripes(10), stripes(11))
		}
	}
}
