package slider_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/slider"
)

func TestRangeSliderAccessibleBounds(t *testing.T) {
	lo, hi := ui.NewSignal(3.0), ui.NewSignal(7.0)
	h := testkit.New(t, func() {
		slider.RangeSlider(lo, hi, 0, 10, slider.Options{Step: 1})
	})

	h.Key(0, ui.KeyTab)
	focused := func() ui.AccessInfo {
		for _, a := range h.AccessAll() {
			if a.Focused && a.Role == ui.RoleSlider {
				return a
			}
		}
		t.Fatal("missing focused slider")
		return ui.AccessInfo{}
	}

	h.Key(0, ui.KeyEnd)
	a := focused()
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyHome)
	b := focused()

	if lo.Peek() != 7 || hi.Peek() != 7 || a.Min != 0 || b.Max != 10 || a.Max != hi.Peek() || b.Min != lo.Peek() {
		t.Fatalf("range slider a11y bounds mismatch: lo.max=%v (want %v) hi.min=%v (want %v)", a.Max, hi.Peek(), b.Min, lo.Peek())
	}
}

func TestRangeSliderAccessibleBoundsDuringDrag(t *testing.T) {
	for _, value := range []float64{0, 50, 100} {
		lo, hi := ui.NewSignal(value), ui.NewSignal(value)
		changes := 0
		h := testkit.New(t, func() {
			slider.RangeSlider(lo, hi, 0, 100, slider.Options{Label: prop.Str("Budget"), Step: 5, OnChange: func() { changes++ }})
		}, testkit.WithSize(300, 100), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()
		check := func() {
			t.Helper()
			a := sliderAccess(t, h, ui.RoleSlider, "Budget minimum")
			b := sliderAccess(t, h, ui.RoleSlider, "Budget maximum")
			if a.Min != 0 || a.Max != hi.Peek() || b.Min != lo.Peek() || b.Max != 100 || a.Now != lo.Peek() || b.Now != hi.Peek() || a.Now > b.Now {
				t.Fatalf("values %v..%v, lower [%v,%v] at %v, upper [%v,%v] at %v", lo.Peek(), hi.Peek(), a.Min, a.Max, a.Now, b.Min, b.Max, b.Now)
			}
		}
		check()
		p := sliderAccess(t, h, ui.RoleSlider, "Budget minimum").Bounds.Center()
		dx := float32(42)
		if value == 100 {
			dx = -dx
		}
		pressXY(h, p.X, p.Y)
		moveXY(h, p.X+dx, p.Y)
		check()
		releaseXY(h, p.X+dx, p.Y)
		check()
		if changes != 1 || lo.Peek() >= hi.Peek() {
			t.Fatalf("drag from %v gave %v..%v with %d changes", value, lo.Peek(), hi.Peek(), changes)
		}
	}
}
