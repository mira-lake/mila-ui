package slider_test

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestRangeSliderSeparatesOverlappingThumbs(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		for _, tc := range []struct {
			start, delta float64
		}{
			{20, -15},
			{20, 15},
			{100, -15},
			{0, 15},
		} {
			t.Run(fmt.Sprintf("rtl=%t/%g/%+g", direction == ui.RightToLeft, tc.start, tc.delta), func(t *testing.T) {
				low := ui.NewSignal(tc.start)
				high := ui.NewSignal(tc.start)
				var changes [][2]float64
				h := testkit.New(t, func() {
					slider.RangeSlider(low, high, 0, 100, slider.Options{
						Label:    prop.Str("Budget"),
						Step:     5,
						OnChange: func() { changes = append(changes, [2]float64{low.Peek(), high.Peek()}) },
					})
				}, testkit.WithSize(300, 100), testkit.WithMode(theme.AppearanceLight))
				h.SetLocale("en")
				h.SetDirection(direction)
				minimum := sliderAccess(t, h, ui.RoleSlider, "Budget minimum")
				group := sliderAccess(t, h, ui.RoleGroup, "Budget")
				x, y := minimum.Bounds.X+minimum.Bounds.W/2, minimum.Bounds.Y+minimum.Bounds.H/2
				scale := (group.Bounds.W - minimum.Bounds.W) / 100
				if direction == ui.RightToLeft {
					scale = -scale
				}
				point := func(delta float64) float32 { return x + scale*float32(delta) }
				selected := "Budget maximum"
				first, final := [2]float64{tc.start, tc.start + tc.delta}, [2]float64{tc.start, tc.start + tc.delta/3}
				nextTab := ui.Shift
				if tc.delta < 0 {
					selected = "Budget minimum"
					first, final = [2]float64{tc.start + tc.delta, tc.start}, [2]float64{tc.start + tc.delta/3, tc.start}
					nextTab = 0
				}
				check := func(label string, want [2]float64, wantChanges ...[2]float64) {
					t.Helper()
					if got := [2]float64{low.Peek(), high.Peek()}; got != want || !slices.Equal(changes, wantChanges) {
						t.Fatalf("%s: got pair %v, callbacks %v; want pair %v, callbacks %v", label, got, changes, want, wantChanges)
					}
				}

				collapsed := [2]float64{tc.start, tc.start}
				pressXY(h, x, y)
				check("press", collapsed)
				moveXY(h, x, y+3)
				moveXY(h, point(-tc.delta/15), y)
				check("vertical and sub-step movements", collapsed)
				if tc.start == 0 || tc.start == 100 {
					moveXY(h, point(-tc.delta), y)
					check("outward movement at bound", collapsed)
				}
				moveXY(h, point(tc.delta+math.Copysign(1, tc.delta)), y)
				check("first effective movement", first, first)
				if a := sliderAccess(t, h, ui.RoleSlider, selected); !a.Focused {
					t.Fatalf("drag did not focus %q: %+v", selected, a)
				}
				moveXY(h, point(tc.delta), y)
				check("same step", first, first)
				// Cross the original position. The selected thumb must clamp at
				// equality and stay selected while the pointer is outside the row.
				moveXY(h, point(-tc.delta), y+80)
				check("reversal", collapsed, first, collapsed)
				moveXY(h, point(-tc.delta), y)
				check("continued reversal", collapsed, first, collapsed)
				releaseXY(h, point(tc.delta/3), y)
				h.Frame()
				check("release", final, first, collapsed, final)

				bounds := [2][2]float64{{0, final[1]}, {final[0], 100}}
				for i, name := range []string{"Budget minimum", "Budget maximum"} {
					a := sliderAccess(t, h, ui.RoleSlider, name)
					if !a.Focusable || a.Focused != (name == selected) || a.Now != final[i] || a.Step != 5 || a.Min != bounds[i][0] || a.Max != bounds[i][1] {
						t.Fatalf("endpoint %q: %+v", name, a)
					}
				}
				h.Key(nextTab, ui.KeyTab)
				other := "Budget minimum"
				if tc.delta < 0 {
					other = "Budget maximum"
				}
				if a := sliderAccess(t, h, ui.RoleSlider, other); !a.Focused {
					t.Fatalf("Tab did not reach %q: %+v", other, a)
				}
				if tc.delta < 0 {
					h.Key(0, ui.KeyHome)
					check("Home on high endpoint", [2]float64{final[0], final[0]}, first, collapsed, final, [2]float64{final[0], final[0]})
				} else {
					h.Key(0, ui.KeyEnd)
					check("End on low endpoint", [2]float64{final[1], final[1]}, first, collapsed, final, [2]float64{final[1], final[1]})
				}
			})
		}
	}
}

func TestRangeSliderOverlapContinuousGrab(t *testing.T) {
	low := ui.NewSignal(20.0)
	high := ui.NewSignal(20.0)
	changes := 0
	h := testkit.New(t, func() {
		slider.RangeSlider(low, high, 0, 100, slider.Options{
			Label:    prop.Str("Budget"),
			OnChange: func() { changes++ },
		})
	}, testkit.WithSize(300, 100), testkit.WithMode(theme.AppearanceLight))
	h.SetLocale("en")
	a := sliderAccess(t, h, ui.RoleSlider, "Budget maximum")
	x, y := a.Bounds.X+a.Bounds.W*.75, a.Bounds.Y+a.Bounds.H/2
	pressXY(h, x, y)
	moveXY(h, x, y+3)
	if low.Peek() != 20 || high.Peek() != 20 || changes != 0 {
		t.Fatalf("off-center grab changed range: %g–%g, %d callbacks", low.Peek(), high.Peek(), changes)
	}
	if a := sliderAccess(t, h, ui.RoleSlider, "Budget maximum"); !a.Focused {
		t.Fatal("press did not retain native pointer focus while awaiting movement")
	}
	moveXY(h, x-1, y)
	if low.Peek() >= 20 || high.Peek() != 20 || changes != 1 {
		t.Fatalf("first leftward move did not select low thumb: %g–%g, %d callbacks", low.Peek(), high.Peek(), changes)
	}
	h.CancelPress()
	low.Set(45)
	high.Set(85)
	h.Frame()
	moveXY(h, x+5, y)
	h.Advance(time.Second)
	if low.Peek() != 45 || high.Peek() != 85 || changes != 1 || h.MotionPending() {
		t.Fatalf("canceled capture interfered with host values or settling: %g–%g, callbacks=%d, pending=%t",
			low.Peek(), high.Peek(), changes, h.MotionPending())
	}
	if !sliderAccess(t, h, ui.RoleSlider, "Budget minimum").Focused {
		t.Fatal("cancel or external value update moved the selected thumb's focus")
	}
	low.Set(20)
	high.Set(20)
	h.Frame()
	pressXY(h, x, y)
	releaseXY(h, x+1, y)
	if low.Peek() != 20 || high.Peek() <= 20 || changes != 2 {
		t.Fatalf("new gesture did not select high on release: %g–%g, %d callbacks", low.Peek(), high.Peek(), changes)
	}
}

func TestCloseThumbCentersKeepTheirValue(t *testing.T) {
	low, high := ui.NewSignal(50.0), ui.NewSignal(52.0)
	h := testkit.New(t, func() { slider.RangeSlider(low, high, 0, 100, slider.Options{Label: prop.Str("Budget"), Step: 1}) }, testkit.WithSize(300, 100))
	h.SetLocale("en")
	h.MustFocus("Budget minimum")
	h.ClickAt(sliderAccess(t, h, ui.RoleSlider, "Budget minimum").Bounds.Center())
	if high.Peek() != 52 || low.Peek() != 50 {
		t.Fatalf("click changed range to %g..%g", low.Peek(), high.Peek())
	}
}

func TestRangeNormalizedOverlapTap(t *testing.T) {
	for _, pair := range [][2]float64{{math.NaN(), 0}, {-10, -5}} {
		t.Run(fmt.Sprint(pair), func(t *testing.T) {
			low, high := ui.NewSignal(0.0), ui.NewSignal(0.0)
			h := testkit.New(t, func() {
				slider.RangeSlider(low, high, 0, 100, slider.Options{Label: prop.Str("Budget"), Step: 1})
			}, testkit.WithSize(300, 100))
			h.SetLocale("en")
			p := sliderAccess(t, h, ui.RoleSlider, "Budget minimum").Bounds.Center()
			p.X += 8
			low.Set(pair[0])
			high.Set(pair[1])
			h.ClickAt(p)
			h.SettleFrames(3)
			if high.Peek() != 0 || (low.Peek() != 0 && !math.IsNaN(low.Peek())) {
				t.Fatalf("stationary tap moved endpoints to %g, %g", low.Peek(), high.Peek())
			}
		})
	}
}
