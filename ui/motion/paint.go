package motion

import (
	"reflect"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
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

func constEmptyString() string { return "" }
func constTrue() bool          { return true }
func constFalse() bool         { return false }
func constZeroFloat() float64  { return 0 }
func constZeroColor() s.Color  { return s.Color{} }

func stringSource[S ui.StringValue](v S) (read func() string, dynamic bool, initial string) {
	switch x := any(v).(type) {
	case string:
		if x == "" {
			return constEmptyString, false, ""
		}
		return func() string { return x }, false, x
	case func() string:
		if x == nil {
			return constEmptyString, false, ""
		}
		return x, true, ui.Untrack(x)
	case *ui.Signal[string]:
		if x == nil {
			return constEmptyString, false, ""
		}
		return x.Get, true, x.Peek()
	case *ui.Memo[string]:
		if x == nil {
			return constEmptyString, false, ""
		}
		return x.Get, true, x.Peek()
	case *ui.Async[string]:
		if x == nil {
			return constEmptyString, false, ""
		}
		return x.Get, true, x.Peek()
	default:
		val := reflect.ValueOf(v).String()
		if val == "" {
			return constEmptyString, false, ""
		}
		return func() string { return val }, false, val
	}
}

func boolSource[B ui.BoolValue](v B) (read func() bool, dynamic bool, initial bool) {
	switch x := any(v).(type) {
	case bool:
		if x {
			return constTrue, false, true
		}
		return constFalse, false, false
	case func() bool:
		if x == nil {
			return constFalse, false, false
		}
		return x, true, ui.Untrack(x)
	case *ui.Signal[bool]:
		if x == nil {
			return constFalse, false, false
		}
		return x.Get, true, x.Peek()
	case *ui.Memo[bool]:
		if x == nil {
			return constFalse, false, false
		}
		return x.Get, true, x.Peek()
	case *ui.Async[bool]:
		if x == nil {
			return constFalse, false, false
		}
		return x.Get, true, x.Peek()
	default:
		val := reflect.ValueOf(v).Bool()
		if val {
			return constTrue, false, true
		}
		return constFalse, false, false
	}
}

func floatSource[V ui.FloatValue](v V) (read func() float64, dynamic bool, initial float64) {
	switch x := any(v).(type) {
	case float64:
		if x == 0 {
			return constZeroFloat, false, 0
		}
		return func() float64 { return x }, false, x
	case float32:
		val := float64(x)
		if val == 0 {
			return constZeroFloat, false, 0
		}
		return func() float64 { return val }, false, val
	case int:
		val := float64(x)
		if val == 0 {
			return constZeroFloat, false, 0
		}
		return func() float64 { return val }, false, val
	case func() float64:
		if x == nil {
			return constZeroFloat, false, 0
		}
		return x, true, ui.Untrack(x)
	case *ui.Signal[float64]:
		if x == nil {
			return constZeroFloat, false, 0
		}
		return x.Get, true, x.Peek()
	case *ui.Memo[float64]:
		if x == nil {
			return constZeroFloat, false, 0
		}
		return x.Get, true, x.Peek()
	case *ui.Async[float64]:
		if x == nil {
			return constZeroFloat, false, 0
		}
		return x.Get, true, x.Peek()
	default:
		rv := reflect.ValueOf(v)
		switch rv.Kind() {
		case reflect.Float32, reflect.Float64:
			val := rv.Float()
			if val == 0 {
				return constZeroFloat, false, 0
			}
			return func() float64 { return val }, false, val
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			val := float64(rv.Int())
			if val == 0 {
				return constZeroFloat, false, 0
			}
			return func() float64 { return val }, false, val
		default:
			return constZeroFloat, false, 0
		}
	}
}

func colorSource[C s.ColorValue](v C) (read func() s.Color, dynamic bool, initial s.Color) {
	switch x := any(v).(type) {
	case s.Color:
		if !x.IsSet() {
			return constZeroColor, false, s.Color{}
		}
		return func() s.Color { return x }, false, x
	case func() s.Color:
		if x == nil {
			return constZeroColor, false, s.Color{}
		}
		return x, true, ui.Untrack(x)
	case *ui.Signal[s.Color]:
		if x == nil {
			return constZeroColor, false, s.Color{}
		}
		return x.Get, true, x.Peek()
	case *ui.Memo[s.Color]:
		if x == nil {
			return constZeroColor, false, s.Color{}
		}
		return x.Get, true, x.Peek()
	default:
		return constZeroColor, false, s.Color{}
	}
}

// mountDisabledProbe appends a dedicated 1x1 absolute pass-through observer
// inside host so paint-time Disabled state detection never overwrites host.Draw
// or gets overwritten by caller Draw callbacks.
func mountDisabledProbe(host ui.Element, onSample func(disabled bool)) {
	if !host.Valid() || onSample == nil {
		return
	}
	probeAlive := true
	ui.OnCleanup(func() { probeAlive = false })
	host.Children(func() {
		ui.Box().Style(
			s.Position(s.Absolute),
			s.Top(0), s.Left(0),
			s.Width(1), s.Height(1),
		).PassThrough(true).IgnoreInput(true).AccessHidden(true).Draw(func(p *ui.Painter, _ ui.Rect) {
			if !probeAlive {
				return
			}
			onSample(p.Disabled())
		})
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
		return fn, true, ui.Untrack(fn)
	case anyValueReader:
		if rv := reflect.ValueOf(x); rv.Kind() == reflect.Pointer && rv.IsNil() {
			return nil, false, nil
		}
		fn := func() any { return normalizeReplayKey(x.Any()) }
		return fn, true, ui.Untrack(fn)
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
