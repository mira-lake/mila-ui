package slider

import (
	"math"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/slidercore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
)

func optFloat64(static float64, fn func() float64) (read func() float64, dynamic bool) {
	if fn != nil {
		m := ui.NewMemoFunc(fn, slidercore.SameFloat)
		return m.Get, true
	}
	return readers.Fixed(static), false
}

func optMarks(static []SliderMark, fn func() []SliderMark) (read func() []SliderMark, dynamic bool) {
	if fn != nil {
		m := ui.NewMemoFunc(func() *[]SliderMark {
			marks := slices.Clone(fn())
			return &marks
		}, func(a, b *[]SliderMark) bool { return slices.Equal(*a, *b) })
		return func() []SliderMark { return *m.Get() }, true
	}
	return readers.Fixed(slices.Clone(static)), false
}

func resolveFloatSignal(static *ui.Signal[float64], fn func() *ui.Signal[float64], fallbackVal float64) (read func() *ui.Signal[float64], dynamic bool, fallback *ui.Signal[float64]) {
	fallback = ui.NewSignal(fallbackVal).OwnedWrite()
	if fn != nil {
		// Dynamic source: nil maps to an isolated local fallback signal, never
		// back to static, so A -> nil -> A cleanly retires active gestures and
		// bubbles without mutating A.
		m := ui.NewMemo(func() *ui.Signal[float64] {
			if sig := fn(); sig != nil {
				return sig
			}
			return fallback
		})
		return m.Get, true, fallback
	}
	if static != nil {
		return func() *ui.Signal[float64] { return static }, false, fallback
	}
	return func() *ui.Signal[float64] { return fallback }, false, fallback
}

func resolveStringSignal(static *ui.Signal[string], fn func() *ui.Signal[string]) (read func() *ui.Signal[string], dynamic bool, fallback *ui.Signal[string]) {
	fallback = ui.NewSignal("").OwnedWrite()
	if fn != nil {
		m := ui.NewMemo(func() *ui.Signal[string] {
			if sig := fn(); sig != nil {
				return sig
			}
			return fallback
		})
		return m.Get, true, fallback
	}
	if static != nil {
		return func() *ui.Signal[string] { return static }, false, fallback
	}
	return func() *ui.Signal[string] { return fallback }, false, fallback
}

// applyConditionalDisabled binds Disabled onto el only when the component
// explicitly requests disabled state or a reactive DisabledFunc, never
// overwriting caller-chained Disabled(true) with a static false.
func applyConditionalDisabled(el ui.Element, static bool, fn func() bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		el.Disabled(m)
		return
	}
	if static {
		el.Disabled(true)
	}
}

func bindLabel(el ui.Element, static string, fn func() string) {
	if fn != nil {
		m := ui.NewMemo(fn)
		el.Label(m)
		return
	}
	if static != "" {
		el.Label(static)
	}
}

func observeSlider(host ui.Element, disabled func() bool) *paintutil.HostProbe {
	probe := paintutil.NewHostProbe(true, disabled, nil)
	probe.Attach(host)
	return probe
}

// ambientPacer schedules cancelable paint-only repaints matching a resolved
// motion.FramePace so pausing, hiding, clipping, disabling, or unmounting
// stops scheduled wakeups immediately without residual timers.
type ambientPacer struct {
	c      *ui.Context
	el     ui.Element
	alive  bool
	cancel func()
	dueAt  time.Time
	fire   func()
}

func newAmbientPacer(c *ui.Context, el ui.Element) *ambientPacer {
	ap := &ambientPacer{
		c:     c,
		el:    el,
		alive: true,
	}
	ap.fire = func() {
		ap.cancel = nil
		ap.dueAt = time.Time{}
		if ap.alive && ap.el.Valid() {
			ap.el.Repaint()
		}
	}
	ui.OnCleanup(func() {
		ap.alive = false
		ap.stop()
	})
	return ap
}

func (ap *ambientPacer) stop() {
	if ap.cancel != nil {
		ap.cancel()
		ap.cancel = nil
		ap.dueAt = time.Time{}
	}
}

func (ap *ambientPacer) request(p *ui.Painter, pace motion.FramePace) {
	if !ap.alive || p == nil {
		ap.stop()
		return
	}
	fps := pace.EffectiveFPS(p.Accelerated())
	if fps <= 0 {
		ap.stop()
		p.AnimationFrame()
		return
	}
	delay := motion.BoundedFrameDelay(fps, time.Hour)
	now := p.Now()
	at := now.Add(delay)
	if ap.cancel != nil && !at.Before(ap.dueAt) {
		return
	}
	ap.stop()
	ap.dueAt = at
	ap.cancel = ap.c.After(delay, ap.fire)
}

// pointerLocalPos maps ev.Window into el's layout box via WindowToLocal so
// dragging tracks 1:1 under scaled or transformed ancestors. Non-finite inverse
// results from extreme distant window coordinates saturate cleanly so sliders
// clamp to endpoints without NaN propagation.
func pointerLocalPos(el ui.Element, ev ui.PointerEvent) (lx, ly float32, ok bool) {
	if el.Valid() {
		x, y, valid := el.WindowToLocal(ev.Window.X, ev.Window.Y)
		if valid {
			if slidercore.IsFinite32(x) && slidercore.IsFinite32(y) {
				return x, y, true
			}
			// Extreme window coordinates (e.g., ±MaxFloat32 under a scale < 1)
			// can overflow float32 during inverse transform. Preserve direction.
			lx = sanitizeExtremeCoord(x, ev.Window.X)
			ly = sanitizeExtremeCoord(y, ev.Window.Y)
			return lx, ly, true
		}
	}
	return sanitizeExtremeCoord(ev.X, ev.Window.X), sanitizeExtremeCoord(ev.Y, ev.Window.Y), true
}

func sanitizeExtremeCoord(v, fallback float32) float32 {
	if slidercore.IsFinite32(v) {
		return v
	}
	const big = 1e9
	if math.IsInf(float64(v), 1) || (!math.IsNaN(float64(fallback)) && fallback > 0) {
		return big
	}
	if math.IsInf(float64(v), -1) || (!math.IsNaN(float64(fallback)) && fallback < 0) {
		return -big
	}
	return 0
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

func sameScale(minA, maxA, stepA, minB, maxB, stepB float64) bool {
	return slidercore.SameFloat(minA, minB) &&
		slidercore.SameFloat(maxA, maxB) &&
		slidercore.SameFloat(stepA, stepB)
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
