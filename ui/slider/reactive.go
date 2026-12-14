package slider

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/slidercore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/prop"
)

var disabledLayoutStyle = s.Of(s.Position(s.Absolute), s.Size(0), s.Disabled(s.Width(1)))

// observeLayoutDisabled attaches a passive zero-size layout leaf that reports
// el's effective disabled state after layout without replacing Draw.
func observeLayoutDisabled(el ui.Element) ui.Reader[bool] {
	if leaf, ok := paintutil.PassiveLeaf(el, disabledLayoutStyle); ok {
		sz := leaf.Size()
		return ui.NewMemo(func() bool {
			return sz.Get().Width > 0
		})
	}
	return ui.NewSignal(false)
}

// observeControlDisabled attaches both a layout-convergent reactive disabled
// reader and a synchronous disabled probe (covering zero-frame ancestor
// disables before pointer or key input).
func observeControlDisabled(el ui.Element) (ui.Reader[bool], func() bool) {
	reader := observeLayoutDisabled(el)
	probe := paintutil.DisabledProbe(el)
	isDisabled := func() bool {
		return paintutil.DisabledNow(el, probe)
	}
	return reader, isDisabled
}

func bindPropLabel(el ui.Element, label prop.Text) {
	if label != nil {
		el.Label(ui.NewMemo(label))
	}
}

// sliderPointerLocal maps ev.Window into el's local coordinates via
// paintutil.PointerLocal, falling back to directional saturation for extreme
// synthetic coordinates (>1e6 DIP or overflowed inverse transforms) so drags
// clamp cleanly to endpoints without NaN propagation.
func sliderPointerLocal(el ui.Element, ev ui.PointerEvent) (lx, ly float32, ok bool) {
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

func isSliderKey(k ui.Key, mods ui.Modifiers) bool {
	if mods != 0 {
		return false
	}
	switch k {
	case ui.KeyLeft, ui.KeyRight, ui.KeyUp, ui.KeyDown, ui.KeyPageUp, ui.KeyPageDown, ui.KeyHome, ui.KeyEnd:
		return true
	}
	return false
}

func isSliderStepKey(ev ui.InputEvent) bool {
	return ev.Kind == ui.InputKeyDown && isSliderKey(ev.Key, ev.Mods)
}

func sliderKeyAction(key ui.Key, rtl bool) (slidercore.KeyAction, bool) {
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

// singleApplyKey computes the next snapped value for a single-thumb slider
// keyboard action, handling NaN recovery and step quantization cleanly.
func singleApplyKey(cur, minVal, maxVal, step float64, action slidercore.KeyAction) (float64, bool) {
	if !slidercore.IsFinite64(minVal) || !slidercore.IsFinite64(maxVal) || maxVal <= minVal {
		return cur, false
	}
	if math.IsNaN(cur) {
		cur = minVal
	}
	keyStep, pageStep := slidercore.StepSizes(minVal, maxVal, step)
	var target float64
	switch action {
	case slidercore.KeyStepBack:
		target = cur - keyStep
	case slidercore.KeyStepForward:
		target = cur + keyStep
	case slidercore.KeyPageBack:
		target = cur - pageStep
	case slidercore.KeyPageForward:
		target = cur + pageStep
	case slidercore.KeyHome:
		target = minVal
	case slidercore.KeyEnd:
		target = maxVal
	default:
		return cur, false
	}
	next := slidercore.SnapValue(target, minVal, maxVal, step)
	if slidercore.SameFloat(next, cur) {
		return cur, false
	}
	return next, true
}

func valueAtTrackX(localX, width, inset float32, rtl bool, minVal, maxVal, step float64) float64 {
	f := slidercore.RangeRawFraction(localX, width, inset, rtl)
	if f < 0 {
		f = 0
	} else if f > 1 {
		f = 1
	}
	span := maxVal - minVal
	var raw float64
	if math.IsInf(span, 0) {
		half := maxVal*0.5 - minVal*0.5
		raw = minVal + float64(f)*half + float64(f)*half
	} else {
		raw = minVal + float64(f)*span
	}
	return slidercore.SnapValue(raw, minVal, maxVal, step)
}

func accessStepFor(minVal, maxVal, step float64) float64 {
	if step > 0 {
		return step
	}
	keyStep, _ := slidercore.StepSizes(minVal, maxVal, 0)
	return keyStep
}

func toStyleAlign(a slidercore.Align) s.Alignment {
	switch a {
	case slidercore.AlignStart:
		return s.Start
	case slidercore.AlignEnd:
		return s.End
	default:
		return s.Center
	}
}

func hashMix(h, v uint64) uint64 {
	h ^= v
	h *= 1099511628211
	return h
}

func hashFloat64(h uint64, v float64) uint64 {
	if math.IsNaN(v) {
		return hashMix(h, 0x7ff8000000000001)
	}
	if v == 0 {
		v = 0
	}
	return hashMix(h, math.Float64bits(v))
}

func hashBoolBits(flags ...bool) uint64 {
	var bits uint64
	for i, flag := range flags {
		if flag {
			bits |= 1 << uint(i)
		}
	}
	return bits
}

func hashColor(h uint64, c s.Color) uint64 {
	v := uint64(c.R) | uint64(c.G)<<8 | uint64(c.B)<<16 | uint64(c.A)<<24
	if c.IsSet() {
		v |= 1 << 32
	}
	return hashMix(h, v)
}
