// Package sliderface shares interaction and painting primitives for slider controls.
package sliderface

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/slidercore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ObserveLayoutDisabled attaches a passive zero-size layout leaf that reports
// el's effective disabled state after layout without replacing Draw.
func ObserveLayoutDisabled(el ui.Element) ui.Reader[bool] {
	if leaf, ok := paintutil.PassiveLeaf(el, paintutil.WatchDisabledStyle); ok {
		sz := leaf.Size()
		return ui.NewMemo(func() bool {
			return sz.Get().Width > 0
		})
	}
	return ui.NewSignal(false)
}

// ObserveControlDisabled attaches both a layout-convergent reactive disabled
// reader and a synchronous disabled probe (covering zero-frame ancestor
// disables before pointer or key input).
func ObserveControlDisabled(el ui.Element) (ui.Reader[bool], func() bool) {
	reader := ObserveLayoutDisabled(el)
	probe := paintutil.DisabledProbe(el)
	isDisabled := func() bool {
		return paintutil.DisabledNow(el, probe)
	}
	return reader, isDisabled
}

func BindPropLabel(el ui.Element, label prop.Text) {
	if label != nil {
		el.Label(ui.NewMemo(label).Get)
	}
}

// PointerLocal maps ev.Window into el's local coordinates via
// paintutil.PointerLocal, falling back to directional saturation for extreme
// synthetic coordinates (>1e6 DIP or overflowed inverse transforms) so drags
// clamp cleanly to endpoints without NaN propagation.
func PointerLocal(el ui.Element, ev ui.PointerEvent) (lx, ly float32, ok bool) {
	if pt, valid := paintutil.PointerLocal(el, ev); valid {
		return pt.X, pt.Y, true
	}
	const far float32 = 1e9
	clamp := func(v, fallback float32) float32 {
		if slidercore.IsFinite32(v) && v >= -far && v <= far {
			return v
		}
		if math.IsInf(float64(v), 1) || (!math.IsNaN(float64(fallback)) && fallback > 0) {
			return far
		}
		if math.IsInf(float64(v), -1) || (!math.IsNaN(float64(fallback)) && fallback < 0) {
			return -far
		}
		return 0
	}
	if el.Valid() {
		if x, y, valid := el.WindowToLocal(ev.Window.X, ev.Window.Y); valid {
			return clamp(x, ev.Window.X), clamp(y, ev.Window.Y), true
		}
	}
	return clamp(ev.X, ev.Window.X), clamp(ev.Y, ev.Window.Y), true
}

func KeyAction(key ui.Key, rtl bool) (slidercore.KeyAction, bool) {
	if rtl {
		switch key {
		case ui.KeyLeft:
			key = ui.KeyRight
		case ui.KeyRight:
			key = ui.KeyLeft
		}
	}
	switch key {
	case ui.KeyLeft, ui.KeyDown:
		return slidercore.KeyStepBack, true
	case ui.KeyRight, ui.KeyUp:
		return slidercore.KeyStepForward, true
	case ui.KeyPageDown:
		return slidercore.KeyPageBack, true
	case ui.KeyPageUp:
		return slidercore.KeyPageForward, true
	case ui.KeyHome:
		return slidercore.KeyHome, true
	case ui.KeyEnd:
		return slidercore.KeyEnd, true
	default:
		return 0, false
	}
}

func ToStyleAlign(a slidercore.Align) s.Alignment {
	switch a {
	case slidercore.AlignStart:
		return s.Start
	case slidercore.AlignEnd:
		return s.End
	default:
		return s.Center
	}
}

func HashMix(h, v uint64) uint64 {
	h ^= v
	h *= 1099511628211
	return h
}

func HashBoolBits(flags ...bool) uint64 {
	var bits uint64
	for i, flag := range flags {
		if flag {
			bits |= 1 << uint(i)
		}
	}
	return bits
}

func ToCoreRect(r ui.Rect) slidercore.Rect {
	return slidercore.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H}
}

func FromCoreRect(r slidercore.Rect) ui.Rect {
	return ui.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H}
}

// PaintFocus follows the native outer ring geometry at the painted
// thumb or track bounds rather than the enclosing slider hit box.
func PaintFocus(p *ui.Painter, r ui.Rect, radius float32, focus theme.FocusTokens) {
	ring, ringRadius, width, ok := slidercore.FocusRingGeometry(ToCoreRect(r), radius, focus.Offset, focus.Width, theme.BorderWidthStrong)
	if ok {
		p.Border(FromCoreRect(ring), focus.Ring, width, ringRadius)
	}
}
