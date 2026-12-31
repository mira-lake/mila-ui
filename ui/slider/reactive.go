package slider

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/slidercore"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/sliderface"
)

// A stationary release only ends the drag. Its local coordinate can
// change when a live readout moves or resizes the track.
type dragPointer struct {
	last   ui.Point
	offset float32
}

func (p *dragPointer) sample(ev ui.PointerEvent) bool {
	if ev.Kind != ui.PointerPress && ev.Window == p.last {
		return false
	}
	p.last = ev.Window
	return true
}

// Keep the point grabbed on the thumb under the pointer. A press on the
// track outside the circle still seeks directly to that position.
func (p *dragPointer) grab(x, y, center, inset float32) bool {
	dx, dy := x-center, y-inset
	p.offset = 0
	if dx*dx+dy*dy > slidercore.PrecisionThumbRestR*slidercore.PrecisionThumbRestR {
		return false
	}
	p.offset = dx
	return true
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

// singleApplyKey computes the next snapped value for a single-thumb slider
// keyboard action, handling NaN recovery and step quantization cleanly.
func singleApplyKey(cur, minVal, maxVal, step float64, action slidercore.KeyAction) (float64, bool) {
	if !slidercore.IsFinite64(minVal) || !slidercore.IsFinite64(maxVal) || maxVal <= minVal {
		return cur, false
	}
	original := cur
	cur = finiteRangeNow(cur, minVal, maxVal)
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
	if slidercore.SameFloat(next, original) {
		return original, false
	}
	return next, true
}

func valueAtTrackX(localX, width, inset float32, rtl bool, minVal, maxVal, step float64) float64 {
	raw := slidercore.TrackValue(localX, width, inset, rtl, minVal, maxVal)
	return slidercore.SnapValue(raw, minVal, maxVal, step)
}

func accessStepFor(minVal, maxVal, step float64) float64 {
	if step > 0 {
		return step
	}
	keyStep, _ := slidercore.StepSizes(minVal, maxVal, 0)
	return keyStep
}

func hashFloat64(h uint64, v float64) uint64 {
	if math.IsNaN(v) {
		return sliderface.HashMix(h, 0x7ff8000000000001)
	}
	if v == 0 {
		v = 0
	}
	return sliderface.HashMix(h, math.Float64bits(v))
}

// watchTrackAvailability retires a drag when the track disappears or becomes disabled.
func watchTrackAvailability(el ui.Element, gate *overlay.AvailabilityGate, retire func()) {
	type trackState struct {
		Disabled, Hidden, InView, BeforeLayout bool
	}
	var current, previous trackState
	initialized := false
	readers.Watch(func() bool {
		a := gate.Get()
		current = trackState{
			Disabled: a.Disabled, Hidden: a.Hidden,
			InView: a.InView, BeforeLayout: a.BeforeLayout,
		}
		return current == previous
	}, func() {
		if current.Disabled || current.Hidden || (!current.BeforeLayout && !current.InView) {
			retire()
		}
		if initialized && current.Disabled != previous.Disabled && current.InView && !current.Hidden {
			el.Repaint()
		}
		previous = current
		initialized = true
	})
}

var pressWatchStyle = s.Of(s.Position(s.Absolute), s.Size(0))

// watchOtherPress leaves the control's OnPressOutside slot to the caller.
// The zero-size leaf sees every press after dispatch, including the one
// that started our drag. Mark that event in the primary press handler.
func watchOtherPress(control ui.Element, cancel func()) (markSelfPress func()) {
	leaf, ok := paintutil.PassiveLeaf(control, pressWatchStyle)
	if !ok {
		return func() {}
	}
	c := ui.Current()
	self := false
	clearSelf := func() { self = false }
	leaf.OnPressOutside(func() {
		if self {
			clearSelf()
			return
		}
		if leaf.Valid() {
			cancel()
		}
	})
	return func() {
		self = true
		c.Post(clearSelf)
	}
}
