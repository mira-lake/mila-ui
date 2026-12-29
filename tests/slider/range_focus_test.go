package slider_test

import (
	"strconv"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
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
