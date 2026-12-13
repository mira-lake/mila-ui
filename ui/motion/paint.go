package motion

import (
	"reflect"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
)

func easeOutCubic(t float32) float32 {
	u := 1 - uimath.Clamp01(t)
	return 1 - u*u*u
}

type nonReflexiveKeySentinel struct{}

// normalizeReplayKey maps non-reflexive comparable keys (such as math.NaN() or
// a struct containing NaN) to a single canonical sentinel so repeated updates
// with the same invalid key do not restart motion.
func normalizeReplayKey(k any) any {
	if k != k {
		return nonReflexiveKeySentinel{}
	}
	return k
}

// intersectRect returns the overlap between a and b, or a zero-sized rect when
// they do not intersect.
func intersectRect(a, b ui.Rect) ui.Rect {
	x0 := max(a.X, b.X)
	y0 := max(a.Y, b.Y)
	x1 := min(a.X+a.W, b.X+b.W)
	y1 := min(a.Y+a.H, b.Y+b.H)
	if x1 <= x0 || y1 <= y0 {
		return ui.Rect{}
	}
	return ui.Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
}

func constZeroFloat() float64 { return 0 }
func constZeroColor() s.Color { return s.Color{} }

func floatSource(v any) (read func() float64, dynamic bool, initial float64) {
	switch x := v.(type) {
	case func() float64:
		if x == nil {
			return constZeroFloat, false, 0
		}
		return x, true, ui.Untrack(x)
	case ui.Reader[float64]:
		if !readers.IsNil(x) {
			return x.Get, true, x.Peek()
		}
		return constZeroFloat, false, 0
	}
	rv := reflect.ValueOf(v)
	var val float64
	switch rv.Kind() {
	case reflect.Float32, reflect.Float64:
		val = rv.Float()
	case reflect.Int:
		val = float64(rv.Int())
	}
	if val == 0 {
		return constZeroFloat, false, 0
	}
	return readers.Fixed(val), false, val
}

func colorSource(v any) (read func() s.Color, dynamic bool, initial s.Color) {
	switch x := v.(type) {
	case s.Color:
		if !x.IsSet() {
			return constZeroColor, false, s.Color{}
		}
		return func() s.Color { return x }, false, x
	case func() s.Color:
		if x == nil {
			return constZeroColor, false, s.Color{}
		}
		readers.Untrack(func() { initial = x() })
		return x, true, initial
	case ui.Reader[s.Color]:
		if !readers.IsNil(x) {
			return x.Get, true, x.Peek()
		}
	}
	return constZeroColor, false, s.Color{}
}

// Motion must see the disabled state during paint to stop a pending frame.
func mountDisabledProbe(host ui.Element, onSample func(disabled bool)) {
	if onSample == nil {
		return
	}
	probe, ok := paintutil.PassiveCanvas(host, paintutil.AnchorStyle)
	if !ok {
		return
	}
	alive := true
	ui.OnCleanup(func() { alive = false })
	probe.Draw(func(p *ui.Painter, _ ui.Rect) {
		if alive {
			onSample(p.Disabled())
		}
	})
}

type anyValueReader interface {
	Any() any
}

func replayKeySource(key any) (read func() any, dynamic bool, initial any) {
	switch x := key.(type) {
	case nil:
		return nil, false, nil
	case func() any:
		if x == nil {
			return nil, false, nil
		}
		fn := func() any { return normalizeReplayKey(x()) }
		readers.Untrack(func() { initial = fn() })
		return fn, true, initial
	case anyValueReader:
		if rv := reflect.ValueOf(x); rv.Kind() == reflect.Pointer && rv.IsNil() {
			return nil, false, nil
		}
		fn := func() any { return normalizeReplayKey(x.Any()) }
		readers.Untrack(func() { initial = fn() })
		return fn, true, initial
	default:
		return nil, false, normalizeReplayKey(key)
	}
}

func combineReduceSource(local bool, localFn func() bool) ui.Reader[bool] {
	if local {
		return Reduced(true)
	}
	if localFn != nil {
		return Reduced(localFn)
	}
	return Reduced(false)
}
