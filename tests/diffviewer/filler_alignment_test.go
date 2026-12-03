package diffviewer_test

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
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
				var view ui.Handle
				var bounds ui.Rect
				tt := ui.NewTester(func(c *ui.Context) {
					theme.Adopt(c, app)
					bounds = view.Bounds(c)
					ui.Column(c).Fill().Padding(16).Children(func() {
						diffviewer.DiffViewer(c, state, diffviewer.Options{
							Title:      "added.go",
							Height:     240,
							HideHeader: true,
							HideStatus: true,
						}).Bind(&view)
					})
				}, 820, 320)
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
		marker := ui.RGB(214, 58, 138)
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
			RenderAnnotation: func(c *ui.Context, a editor.DiffAnnotation) {
				ui.Box(c).Fill().Background(marker).Label("old-annotation-box")
			},
		}
		var view ui.Handle
		var bounds ui.Rect
		tt := ui.NewTester(func(c *ui.Context) {
			theme.Adopt(c, app)
			bounds = view.Bounds(c)
			ui.Column(c).Fill().Padding(16).Children(func() {
				diffviewer.DiffViewer(c, state, diffviewer.Options{
					Title:      "added.go",
					Height:     180,
					HideHeader: true,
					HideStatus: true,
				}).Bind(&view)
			})
		}, 820, 260)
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
		if !(oldBottom > bandBottom) {
			t.Fatalf("expected oldBottom (%v) > bandBottom (%v)", oldBottom, bandBottom)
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
		var view ui.Handle
		var bounds ui.Rect
		tt := ui.NewTester(func(c *ui.Context) {
			theme.Adopt(c, app)
			bounds = view.Bounds(c)
			ui.Column(c).Fill().Padding(16).Children(func() {
				diffviewer.DiffViewer(c, state, diffviewer.Options{
					Title:      "deleted.go",
					Height:     220,
					HideHeader: true,
					HideStatus: true,
				}).Bind(&view)
			})
		}, 820, 300)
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
