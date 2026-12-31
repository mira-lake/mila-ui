package slider_test

import (
	"strconv"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/slider"
)

func TestRangeTapPreservesBlurCommit(t *testing.T) {
	lo, hi := ui.NewSignal(20.0), ui.NewSignal(80.0)
	draft := ui.NewSignal("80")
	var bar ui.Element
	var trace []float64

	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			ui.TextInput(draft).Label("Upper").OnFocus(func(on bool) {
				if !on {
					x, err := strconv.ParseFloat(draft.Peek(), 64)
					if err != nil {
						t.Fatal(err)
					}
					hi.Set(x)
					trace = append(trace, hi.Peek())
				}
			})
			bar = slider.RangeSlider(lo, hi, 0, 100, slider.Options{
				Step: 1,
				OnChange: func() {
					trace = append(trace, hi.Peek())
				},
			})
		})
	}, testkit.WithSize(360, 200))

	h.MustClick("Upper")
	h.Key(ui.Cmd, ui.KeyA)
	h.Type("90")

	b := bar.LayoutBounds()
	p := ui.Point{X: b.X + 0.4*b.W, Y: b.Center().Y}
	h.FingerDown(p)
	h.FingerUp(p)

	if hi.Peek() != 90 || lo.Peek() <= 20 || len(trace) != 2 || trace[1] != 90 {
		t.Fatalf("range [%g,%g], upper trace %v",
			lo.Peek(), hi.Peek(), trace)
	}
}

func TestRangeDragAfterDraft(t *testing.T) {
	for _, kind := range []string{"thumb", "adjacent", "disable"} {
		t.Run(kind, func(t *testing.T) {
			lo, hi := ui.NewSignal(20.), ui.NewSignal(80.)
			if kind == "adjacent" {
				lo.Set(50)
				hi.Set(51)
			}
			off := ui.NewSignal(false)
			var bar ui.Element
			changes := 0
			draft := ui.NewSignal(strconv.FormatFloat(hi.Peek(), 'f', -1, 64))
			h := testkit.New(t, func() {
				ui.Column().Children(func() {
					ui.TextInput(draft).Label("Upper").OnFocus(func(on bool) {
						if !on {
							value, err := strconv.ParseFloat(draft.Peek(), 64)
							if err != nil {
								t.Fatal(err)
							}
							hi.Set(value)
							off.Set(kind == "disable")
						}
					})
					bar = slider.RangeSlider(lo, hi, 0, 100, slider.Options{Step: 1, OnChange: func() { changes++ }}).Disabled(off)
				})
			}, testkit.WithSize(420, 200), testkit.WithReduceMotion(true))
			h.MustFocus("Upper")
			h.Key(ui.Cmd, ui.KeyA)
			h.Type("90")
			b := bar.LayoutBounds()
			at := func(v float32) ui.Point { return ui.Point{X: b.X + 10 + (b.W-20)*v/100, Y: b.Center().Y} }
			switch kind {
			case "disable":
				h.FingerDown(at(40))
				h.FingerUp(at(40))
			case "adjacent":
				h.Drag(at(50.5), at(35))
			default:
				h.Drag(at(20), at(45))
			}
			want := map[string]float64{"thumb": 45, "adjacent": 35, "disable": 20}[kind]
			if lo.Peek() != want || hi.Peek() != 90 || (changes == 0) != (kind == "disable") {
				t.Fatalf("[%g,%g] changes=%d", lo.Peek(), hi.Peek(), changes)
			}
		})
	}
}

func TestRangeGrabFollowsBlurCommit(t *testing.T) {
	lo, hi := ui.NewSignal(50.), ui.NewSignal(90.)
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			ui.TextInput(ui.NewSignal("20")).Label("Draft").OnFocus(func(in bool) {
				if !in {
					lo.Set(20)
				}
			})
			slider.RangeSlider(lo, hi, 0, 100, slider.Options{Step: 1, Label: prop.Str("Level")})
		})
	}, testkit.WithSize(120, 160), testkit.WithReduceMotion(true))
	h.MustFocus("Draft")
	x, y := sliderPoint(sliderAccess(t, h, ui.RoleGroup, "Level"), .5)
	pressXY(h, x+4, y)
	if lo.Peek() != 20 {
		t.Errorf("press lost committed value: %g", lo.Peek())
	}
	moveXY(h, x+5, y)
	releaseXY(h, x+5, y)
	if lo.Peek() != 21 || hi.Peek() != 90 {
		t.Errorf("one pixel after commit: %g..%g", lo.Peek(), hi.Peek())
	}
}

func TestRangeGrabBeforeHostNormalization(t *testing.T) {
	lo, hi := ui.NewSignal(30.), ui.NewSignal(80.)
	h := testkit.New(t, func() {
		slider.RangeSlider(lo, hi, 0, 100, slider.Options{Step: 1, Label: prop.Str("Level")})
	}, testkit.WithSize(320, 100))
	x, y := sliderPoint(sliderAccess(t, h, ui.RoleGroup, "Level"), .3)
	lo.Set(80)
	hi.Set(30)
	pressXY(h, x+6, y)
	releaseXY(h, x+6, y)
	h.SettleFrames(3)
	if lo.Peek() != 30 || hi.Peek() != 80 {
		t.Errorf("grab moved displayed range: %g..%g", lo.Peek(), hi.Peek())
	}
}
