package chart

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
)

type areaInspection struct {
	x, y        float32
	known, over bool
}

// areaSelect uses native focus, shortcuts and nearest-X lookup. Unlike the
// SDK selector's relative-X tracking, layout movement is not pointer input,
// and a fresh press takes ownership back from keyboard inspection.
func areaSelect(c *ui.Context, area ui.Element, index *int, xs []float32, describe func(int) string) {
	area.Focusable()
	st := ui.Local(area, "mila.area.inspection", func() areaInspection { return areaInspection{} })
	n, before := len(xs), *index
	if *index >= n {
		*index = -1
	}
	keyboard := true
	switch {
	case area.Shortcut(0, ui.KeyRight):
		*index = min(n-1, *index+1)
	case area.Shortcut(0, ui.KeyLeft):
		if *index < 0 {
			*index = n
		}
		*index = max(0, *index-1)
	case area.Shortcut(0, ui.KeyHome):
		*index = 0
	case area.Shortcut(0, ui.KeyEnd):
		*index = n - 1
	case *index >= 0 && area.Shortcut(0, ui.KeyEscape):
		*index = -1
	default:
		keyboard = false
	}
	// A generic focusable element otherwise translates Space to Clicked.
	area.Shortcut(0, ui.KeySpace)
	x, y, over := area.PointerPosition()
	// Hit lookup uses the pointer's local axes. Movement is tracked in
	// window coordinates so a host transform does not imitate input.
	width := area.LayoutBounds().W
	wx, wy := area.LocalToWindow(x, y)
	moved := !st.known || math.Abs(float64(wx-st.x)) > 1e-3 || math.Abs(float64(wy-st.y)) > 1e-3
	if !keyboard {
		if over && width > 0 && (moved || area.Pressed() && area.PressedInside()) {
			*index = chart.Nearest(xs, x/width)
		} else if !over && st.over && moved {
			*index = -1
		}
	}
	st.x, st.y, st.known, st.over = wx, wy, true, over
	if *index >= 0 && *index < n {
		text := describe(*index)
		area.Value(text)
		if keyboard && *index != before {
			c.Announce(text)
		}
	}
}
