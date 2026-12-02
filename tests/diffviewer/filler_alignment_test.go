package diffviewer_test

import (
	"fmt"
	"math"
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
