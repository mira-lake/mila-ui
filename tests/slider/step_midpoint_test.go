package slider_test

import (
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/slider"
)

func TestStepMidpoint(t *testing.T) {
	type pair = [2]float64

	for _, dir := range []ui.Direction{
		ui.LeftToRight, ui.RightToLeft,
	} {
		prefix, sign := "LTR/", float32(1)
		if dir == ui.RightToLeft {
			prefix, sign = "RTL/", -1
		}

		for _, tc := range []struct {
			name       string
			start, end float32
			want       pair
		}{
			{"low", 0, 40, pair{51, 51}},
			{"high", 2, 40, pair{50, 70}},
			{"tap", 1, 1, pair{50, 51}},
			{"increase", 1, 40, pair{50, 70}},
			{"decrease", 1, -40, pair{30, 51}},
		} {
			t.Run(prefix+tc.name, func(t *testing.T) {
				lo, hi := ui.NewSignal(50.), ui.NewSignal(51.)

				values := func() pair {
					return pair{lo.Peek(), hi.Peek()}
				}

				var changes []pair
				h := testkit.New(t, func() {
					slider.RangeSlider(lo, hi, 0, 100, slider.Options{
						Label: prop.Str("Usage"),
						Step:  1,
						OnChange: func() {
							changes = append(changes, values())
						},
					})
				}, testkit.WithSize(220, 100))

				h.SetLocale("en")
				h.SetDirection(dir)
				h.MustFocus("Usage maximum")

				get := func(s string) ui.AccessInfo {
					return h.MustAccessByRole(
						ui.RoleSlider, "Usage "+s,
					)
				}

				x0 := get("minimum").Bounds.Center().X
				x1 := get("maximum").Bounds.Center().X

				if x0 != 110 || x1 != 110+2*sign ||
					len(changes) != 0 {
					t.Fatalf(
						"precondition: centers=%g,%g changes=%v",
						x0, x1, changes,
					)
				}

				from := ui.Point{
					X: x0 + tc.start*sign,
					Y: 18,
				}
				to := ui.Point{
					X: x0 + tc.end*sign,
					Y: 18,
				}

				h.Press(from, 0)
				down, n := values(), len(changes)

				if from != to {
					h.MoveTo(to)
				}
				h.Release(to)

				lowFocus := get("minimum").Focused

				if down != (pair{50, 51}) ||
					n != 0 ||
					values() != tc.want {
					t.Errorf(
						"x=%g->%g press=%v n=%d final=%v lowFocus=%v changes=%v",
						from.X, to.X, down, n,
						values(), lowFocus, changes,
					)
				}
			})
		}
	}
}

func TestStepMidpointKeepsFocusedThumb(t *testing.T) {
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		for _, tc := range []struct{ low, width int }{{46, 220}, {50, 220}, {50, 2420}} {
			low, width := tc.low, tc.width
			for _, focus := range []string{"minimum", "maximum"} {
				t.Run(fmt.Sprintf("%v/%d/%d/%s", dir, width, low, focus), func(t *testing.T) {
					lo, hi := ui.NewSignal(float64(low)), ui.NewSignal(float64(low+1))
					changes := 0
					h := testkit.New(t, func() {
						slider.RangeSlider(lo, hi, 0, 100, slider.Options{Label: prop.Str("Usage"), Step: 1, OnChange: func() { changes++ }})
					}, testkit.WithSize(float32(width), 100), testkit.WithReduceMotion(true))
					h.SetLocale("en")
					h.SetDirection(dir)
					label := "Usage " + focus
					h.MustFocus(label)
					x := 10 + (float32(low)+.5)*float32(width-20)/100
					if dir == ui.RightToLeft {
						x = float32(width) - x
					}
					p := ui.Point{X: x, Y: 18}
					h.Press(p, 0)
					h.Advance(time.Second)
					want := low
					if focus == "maximum" {
						want++
					}
					if !h.MustAccessByRole(ui.RoleSlider, label).Focused || !h.HasText(strconv.Itoa(want)) {
						t.Errorf("held midpoint: expected focus on %s and bubble %d, texts=%v", label, want, h.Texts())
					}
					h.Release(p)
					h.Frame()
					if changes != 0 || !h.MustAccessByRole(ui.RoleSlider, label).Focused || lo.Peek() != float64(low) || hi.Peek() != float64(low+1) {
						t.Errorf("tap: values=%g..%g changes=%d, expected focus on %s", lo.Peek(), hi.Peek(), changes, label)
					}
				})
			}
		}
	}
}
