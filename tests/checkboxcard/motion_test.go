package checkboxcard_test

import (
	"bytes"
	"fmt"
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/checkboxcard"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func rgbDist(a color.RGBA, b ui.Color) int {
	abs := func(v int) int {
		if v < 0 {
			return -v
		}
		return v
	}
	return abs(int(a.R)-int(b.R)) + abs(int(a.G)-int(b.G)) + abs(int(a.B)-int(b.B))
}

func TestCheckboxCardsCornerMarkSwellsAndTracesCheckStroke(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tok := app.Tokens()
			checked := false
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, app)
				ui.Column(c).Fill().Padding(20).Background(tok.Surface.Canvas).Children(func() {
					checkboxcard.CheckboxCards(c.Key("cards"), []checkboxcard.Option{
						{ID: "alerts", Label: "Alerts", Description: "Instant delivery.", Checked: &checked},
					}, checkboxcard.Options{Label: "Channels", Layout: checkboxcard.List})
				})
			}, 360, 140)

			restBounds := access(t, tt, "Alerts").Bounds
			// Corner checkbox sits inside card border (1) + padding (16) + top margin (2).
			boxX, boxY := restBounds.X+17, restBounds.Y+19

			// Press on card expands the corner mark outward above its resting 18x18 rect
			// without changing card layout bounds.
			x, y := restBounds.X+restBounds.W/2, restBounds.Y+restBounds.H/2
			tt.Press(x, y)
			tt.Advance(90 * time.Millisecond)
			if got := access(t, tt, "Alerts").Bounds; got != restBounds {
				t.Fatalf("press shifted card bounds: %+v -> %+v", restBounds, got)
			}
			pressImg := tt.Image()
			aboveBox := pressImg.RGBAAt(int(boxX+9), int(boxY-1))
			cardSurface := pressImg.RGBAAt(int(boxX+60), int(boxY-1))
			if aboveBox == cardSurface {
				t.Fatalf("mode %s expected swollen corner mark border above resting box at (%d,%d), still card surface %v",
					mode, int(boxX+9), int(boxY-1), aboveBox)
			}

			// Release toggles checked: checkmark stroke draws progressively from vertex to tip.
			tt.Release(x, y)
			if !checked {
				t.Fatal("release did not check card")
			}
			tt.Advance(35 * time.Millisecond)
			earlyImg := tt.Image()
			tt.Advance(time.Second)
			settledImg := tt.Image()
			if tt.FramePending() {
				t.Fatalf("mode %s card kept animating after settle", mode)
			}

			markInk := tok.Action.OnPrimary
			if mode == theme.AppearanceBlack {
				markInk = tok.Surface.Canvas
			}
			minPatchDist := func(img interface{ RGBAAt(x, y int) color.RGBA }, cx, cy int) int {
				best := 999
				for dy := -1; dy <= 1; dy++ {
					for dx := -1; dx <= 1; dx++ {
						if d := rgbDist(img.RGBAAt(cx+dx, cy+dy), markInk); d < best {
							best = d
						}
					}
				}
				return best
			}
			// Vertex (0.42, 0.68) and upper-right stroke arm (0.72, 0.37) inside the 18x18 box.
			vx, vy := int(boxX+18*0.42+0.5), int(boxY+18*0.68+0.5)
			tx, ty := int(boxX+18*0.72+0.5), int(boxY+18*0.37+0.5)
			earlyTip := minPatchDist(earlyImg, tx, ty)
			settledTip := minPatchDist(settledImg, tx, ty)
			settledVertex := minPatchDist(settledImg, vx, vy)
			if earlyTip <= settledTip+80 {
				t.Fatalf("mode %s checkmark tip painted immediately instead of tracing progressively: earlyDist=%d settledDist=%d",
					mode, earlyTip, settledTip)
			}
			if settledVertex > 45 || settledTip > 45 {
				t.Fatalf("mode %s settled checkmark missing mark ink: vertexDist=%d tipDist=%d",
					mode, settledVertex, settledTip)
			}

			// Toggle back off: retracts smoothly and settles cleanly.
			click(t, tt, "Alerts")
			tt.Advance(45 * time.Millisecond)
			midOut := bytes.Clone(tt.Image().Pix)
			tt.Advance(time.Second)
			if checked || bytes.Equal(midOut, tt.Image().Pix) || tt.FramePending() {
				t.Fatalf("mode %s check-out did not retract cleanly and settle", mode)
			}
		})
	}
}

func TestCheckboxCardsDisabledAndLateDisabledSnapOuterAndCorner(t *testing.T) {
	// Explicit per-card disablement on the same frame as a host value change schedules zero frames.
	checked, optDisabled, lateDisabled := false, false, false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(16).Children(func() {
			checkboxcard.CheckboxCards(c.Key("cards"), []checkboxcard.Option{
				{ID: "a", Label: "Alpha", Checked: &checked, Disabled: optDisabled},
			}, checkboxcard.Options{Label: "Channels", Layout: checkboxcard.List}).Disabled(lateDisabled)
		})
	}, 320, 140)

	optDisabled, checked = true, true
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("simultaneous option disable and checked update scheduled outer card frames")
	}

	// Re-enable, settle, then test chained late disablement on the group.
	optDisabled = false
	tt.Frame()
	tt.Advance(time.Second)

	lateDisabled, checked = true, false
	tt.Frame()
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("late-disabled CheckboxCards kept requesting frames")
	}
	checked = true
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("subsequent checked update while late-disabled scheduled frames")
	}
}
