package checkboxcard_test

import (
	"bytes"
	"fmt"
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/checkboxcard"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func rgbDist(a color.RGBA, b s.Color) int {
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
			checked := ui.NewSignal(false)
			h := testkit.New(t, func() {
				tokens := theme.TokensOf()
				ui.Column().Style(
					s.Width(s.Fill), s.Height(s.Fill), s.Padding(20),
					s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
				).Children(func() {
					checkboxcard.CheckboxCards([]checkboxcard.Option{
						{ID: "alerts", Label: "Alerts", Description: "Instant delivery.", Checked: checked},
					}, checkboxcard.Options{Label: prop.Str("Channels"), Layout: checkboxcard.List})
				})
			}, testkit.WithSize(360, 140), testkit.WithMode(mode))

			tok := h.Tokens().Peek()
			restBounds := access(t, h, "Alerts").Bounds
			// Corner checkbox sits inside card border (1) + padding (16) + top margin (2).
			boxX, boxY := restBounds.X+17, restBounds.Y+19

			// Press on card expands the corner mark outward above its resting 18x18 rect
			// without changing card layout bounds.
			restImg := h.Image()
			restCardSurface := restImg.RGBAAt(int(boxX+60), int(boxY-2))
			for dy := 1; dy <= 3; dy++ {
				if px := restImg.RGBAAt(int(boxX+9), int(boxY)-dy); px != restCardSurface {
					t.Fatalf("mode %s resting pixel above box at (%d,%d) = %v, want card surface %v",
						mode, int(boxX+9), int(boxY)-dy, px, restCardSurface)
				}
			}
			pt := ui.Point{X: restBounds.X + restBounds.W/2, Y: restBounds.Y + restBounds.H/2}
			h.Press(pt, 0)
			h.Advance(90 * time.Millisecond)
			if got := access(t, h, "Alerts").Bounds; got != restBounds {
				t.Fatalf("press shifted card bounds: %+v -> %+v", restBounds, got)
			}
			pressImg := h.Image()
			cardSurface := pressImg.RGBAAt(int(boxX+60), int(boxY-2))
			swelledAbove := false
			for dy := 1; dy <= 3; dy++ {
				if pressImg.RGBAAt(int(boxX+9), int(boxY)-dy) != cardSurface {
					swelledAbove = true
					break
				}
			}
			if !swelledAbove {
				t.Fatalf("mode %s expected swollen corner mark border above resting box at x=%d y=%d..%d, still card surface %v",
					mode, int(boxX+9), int(boxY)-3, int(boxY)-1, cardSurface)
			}

			// Release toggles checked: checkmark stroke draws progressively from vertex to tip.
			h.Release(pt)
			if !checked.Peek() {
				t.Fatal("release did not check card")
			}
			h.Advance(35 * time.Millisecond)
			earlyImg := h.Image()
			h.Advance(time.Second)
			settledImg := h.Image()
			if h.FrameRequested() {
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
			click(t, h, "Alerts")
			h.Advance(45 * time.Millisecond)
			midOut := bytes.Clone(h.Image().Pix)
			h.Advance(time.Second)
			if checked.Peek() || bytes.Equal(midOut, h.Image().Pix) || h.FrameRequested() {
				t.Fatalf("mode %s check-out did not retract cleanly and settle", mode)
			}
		})
	}
}

func TestCheckboxCardsDisabledAndLateDisabledSnapOuterAndCorner(t *testing.T) {
	// Explicit per-card disablement on the same frame as a host value change schedules zero frames.
	checked := ui.NewSignal(false)
	optDisabled := ui.NewSignal(false)
	lateDisabled := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			checkboxcard.CheckboxCards(func() []checkboxcard.Option {
				return []checkboxcard.Option{
					{ID: "a", Label: "Alpha", Checked: checked, Disabled: optDisabled.Get()},
				}
			}, checkboxcard.Options{Label: prop.Str("Channels"), Layout: checkboxcard.List}).Disabled(lateDisabled.Get)
		})
	}, testkit.WithSize(320, 140))

	optDisabled.Set(true)
	checked.Set(true)
	h.Frame()
	if h.Animating() {
		t.Fatal("simultaneous option disable and checked update scheduled outer card frames")
	}
	h.Frame()
	if h.FrameRequested() {
		t.Fatal("simultaneous option disable and checked update did not stay idle")
	}

	// Re-enable, settle, then test chained late disablement on the group.
	optDisabled.Set(false)
	h.Frame()
	h.Advance(time.Second)

	lateDisabled.Set(true)
	checked.Set(false)
	h.Frame()
	h.Frame()
	if h.FrameRequested() {
		t.Fatal("late-disabled CheckboxCards kept requesting frames")
	}
	checked.Set(true)
	h.Frame()
	if h.FrameRequested() {
		t.Fatal("subsequent checked update while late-disabled scheduled frames")
	}
}
