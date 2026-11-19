//go:build mila_enhanced

package slider_test

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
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
				low, high := tc.start, tc.start
				var changes [][2]float64
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(false))
					slider.RangeSlider(c, &low, &high, 0, 100, slider.SliderOptions{
						Label: "Budget", Step: 5, OnChange: func() { changes = append(changes, [2]float64{low, high}) },
					})
				}, 300, 100)
				tt.SetDirection(direction)
				minimum := sliderAccess(t, tt, ui.RoleSlider, "Budget minimum")
				group := sliderAccess(t, tt, ui.RoleGroup, "Budget")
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
					if got := [2]float64{low, high}; got != want || !slices.Equal(changes, wantChanges) {
						t.Fatalf("%s: got pair %v, callbacks %v; want pair %v, callbacks %v", label, got, changes, want, wantChanges)
					}
				}

				collapsed := [2]float64{tc.start, tc.start}
				tt.Press(x, y)
				check("press", collapsed)
				tt.Move(x, y+3)
				tt.Move(point(-tc.delta/15), y)
				check("vertical and sub-step movements", collapsed)
				if tc.start == 0 || tc.start == 100 {
					tt.Move(point(-tc.delta), y)
					check("outward movement at bound", collapsed)
				}
				tt.Move(point(tc.delta+math.Copysign(1, tc.delta)), y)
				check("first effective movement", first, first)
				if a := sliderAccess(t, tt, ui.RoleSlider, selected); !a.Focused {
					t.Fatalf("drag did not focus %q: %+v", selected, a)
				}
				tt.Move(point(tc.delta), y)
				check("same step", first, first)
				// Cross the original position. The selected thumb must clamp at
				// equality and stay selected while the pointer is outside the row.
				tt.Move(point(-tc.delta), y+80)
				check("reversal", collapsed, first, collapsed)
				tt.Move(point(-tc.delta), y)
				check("continued reversal", collapsed, first, collapsed)
				tt.Release(point(tc.delta/3), y)
				tt.Frame()
				check("release", final, first, collapsed, final)

				for i, name := range []string{"Budget minimum", "Budget maximum"} {
					a := sliderAccess(t, tt, ui.RoleSlider, name)
					if !a.Focusable || a.Focused != (name == selected) || a.Now != final[i] || a.Step != 5 || a.Min != 0 || a.Max != 100 {
						t.Fatalf("endpoint %q: %+v", name, a)
					}
				}
				tt.Key(nextTab, ui.KeyTab)
				other := "Budget minimum"
				if tc.delta < 0 {
					other = "Budget maximum"
				}
				if a := sliderAccess(t, tt, ui.RoleSlider, other); !a.Focused {
					t.Fatalf("Tab did not reach %q: %+v", other, a)
				}
				if tc.delta < 0 {
					tt.Key(0, ui.KeyHome)
					check("Home on high endpoint", [2]float64{final[0], final[0]}, first, collapsed, final, [2]float64{final[0], final[0]})
				} else {
					tt.Key(0, ui.KeyEnd)
					check("End on low endpoint", [2]float64{final[1], final[1]}, first, collapsed, final, [2]float64{final[1], final[1]})
				}
			})
		}
	}
}

func TestRangeSliderOverlapContinuousGrab(t *testing.T) {
	low, high, changes := 20.0, 20.0, 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		slider.RangeSlider(c, &low, &high, 0, 100, slider.SliderOptions{
			Label: "Budget", OnChange: func() { changes++ },
		})
	}, 300, 100)
	a := sliderAccess(t, tt, ui.RoleSlider, "Budget maximum")
	x, y := a.Bounds.X+a.Bounds.W*.75, a.Bounds.Y+a.Bounds.H/2
	tt.Press(x, y)
	tt.Move(x, y+3)
	if low != 20 || high != 20 || changes != 0 {
		t.Fatalf("off-center grab changed range: %g–%g, %d callbacks", low, high, changes)
	}
	if a := sliderAccess(t, tt, ui.RoleSlider, "Budget maximum"); !a.Focused {
		t.Fatal("press did not retain native pointer focus while awaiting movement")
	}
	tt.Move(x-1, y)
	if low >= 20 || high != 20 || changes != 1 {
		t.Fatalf("first leftward move did not select low thumb: %g–%g, %d callbacks", low, high, changes)
	}
	tt.CancelPress()
	low, high = 45, 85
	tt.Frame()
	tt.Move(x+5, y)
	tt.Advance(time.Second)
	if low != 45 || high != 85 || changes != 1 || tt.FramePending() {
		t.Fatalf("canceled capture interfered with host values or settling: %g–%g, callbacks=%d, pending=%t",
			low, high, changes, tt.FramePending())
	}
	if !sliderAccess(t, tt, ui.RoleSlider, "Budget minimum").Focused {
		t.Fatal("cancel or external value update moved the selected thumb's focus")
	}
	low, high = 20, 20
	tt.Frame()
	tt.Press(x, y)
	tt.Release(x+1, y)
	if low != 20 || high <= 20 || changes != 2 {
		t.Fatalf("new gesture did not select high on release: %g–%g, %d callbacks", low, high, changes)
	}
}
