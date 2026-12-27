package readers

import (
	"math"
	"reflect"

	"github.com/egoist/mygo/ui"
)

// Bool returns a live getter and an untracked initial sample.
func Bool[V ui.BoolValue](value V) (func() bool, bool, bool) {
	return boolSource(value, false)
}

// MemoBool shares one sample of a function input across reactive consumers.
func MemoBool[V ui.BoolValue](value V) (func() bool, bool, bool) {
	return boolSource(value, true)
}

func boolSource(value any, memo bool) (func() bool, bool, bool) {
	switch v := value.(type) {
	case func() bool:
		if v != nil && !memo {
			return v, true, UntrackValue(v)
		}
		return initialBool(false, v)
	case *ui.Signal[bool], *ui.Memo[bool], *ui.Async[bool]:
		r := v.(ui.Reader[bool])
		if !IsNil(r) {
			return r.Get, true, r.Peek()
		}
		return False, false, false
	default:
		return initialBool(reflect.ValueOf(v).Bool(), nil)
	}
}

// String returns a live getter and an untracked initial sample.
func String[V ui.StringValue](value V) (func() string, bool, string) {
	return stringSource(value, liveString)
}

// MemoString shares one sample of a function input across reactive consumers.
func MemoString[V ui.StringValue](value V) (func() string, bool, string) {
	return stringSource(value, cachedString)
}

// StringGetter binds text without reading the source during construction.
func StringGetter[V ui.StringValue](value V) func() string {
	read, _, _ := stringSource(value, deferredString)
	return read
}

type stringSampling uint8

const (
	liveString stringSampling = iota
	cachedString
	deferredString
)

func stringSource(value any, mode stringSampling) (func() string, bool, string) {
	switch v := value.(type) {
	case func() string:
		if mode == cachedString || v == nil {
			return InitialString("", v)
		}
		if mode == deferredString {
			return v, true, ""
		}
		return v, true, UntrackValue(v)
	case *ui.Signal[string], *ui.Memo[string], *ui.Async[string]:
		r := v.(ui.Reader[string])
		if IsNil(r) {
			return Empty, false, ""
		}
		if mode == deferredString {
			return r.Get, true, ""
		}
		return r.Get, true, r.Peek()
	default:
		return InitialString(reflect.ValueOf(v).String(), nil)
	}
}

// True, False, Empty and zeroFloat64 provide shared constant getters.
func True() bool           { return true }
func False() bool          { return false }
func Empty() string        { return "" }
func zeroFloat64() float64 { return 0 }

func fixedFloat64(v float64) func() float64 {
	if v == 0 && !math.Signbit(v) {
		return zeroFloat64
	}
	return Fixed(v)
}

func reflectFloat64(value any) float64 {
	if value == nil {
		return 0
	}
	rv := reflect.ValueOf(value)
	switch rv.Kind() {
	case reflect.Float32, reflect.Float64:
		return rv.Float()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return float64(rv.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return float64(rv.Uint())
	default:
		return 0
	}
}

// Float64 adapts a numeric scalar, defined numeric type, func() float64, or
// ui.Reader[float64] (such as a ui.FloatValue) into a live getter, dynamic
// flag, and untracked initial sample.
func Float64(value any) (func() float64, bool, float64) {
	switch v := value.(type) {
	case float64:
		return fixedFloat64(v), false, v
	case float32:
		f := float64(v)
		return fixedFloat64(f), false, f
	case int:
		f := float64(v)
		return fixedFloat64(f), false, f
	case func() float64:
		if v != nil {
			return v, true, UntrackValue(v)
		}
		return zeroFloat64, false, 0
	case ui.Reader[float64]:
		if !IsNil(v) {
			return v.Get, true, v.Peek()
		}
		return zeroFloat64, false, 0
	default:
		f := reflectFloat64(value)
		return fixedFloat64(f), false, f
	}
}

// MemoFloat64 adapts a numeric value into a live getter and dynamic flag,
// sharing one memoized evaluation across reactive consumers for func() float64.
func MemoFloat64(value any) (func() float64, bool) {
	switch v := value.(type) {
	case float64:
		return fixedFloat64(v), false
	case float32:
		return fixedFloat64(float64(v)), false
	case int:
		return fixedFloat64(float64(v)), false
	case func() float64:
		if v != nil {
			m := ui.NewMemo(v)
			return m.Get, true
		}
		return zeroFloat64, false
	case ui.Reader[float64]:
		if !IsNil(v) {
			return v.Get, true
		}
		return zeroFloat64, false
	default:
		return fixedFloat64(reflectFloat64(value)), false
	}
}

// initialBool avoids a capturing closure for either constant.
func initialBool(value bool, override func() bool) (func() bool, bool, bool) {
	if override != nil {
		m := Memo(override)
		return m.Get, true, m.Peek()
	}
	if value {
		return True, false, true
	}
	return False, false, false
}

// InitialString reuses a getter for the common empty default.
func InitialString(value string, override func() string) (func() string, bool, string) {
	if override != nil {
		m := Memo(override)
		return m.Get, true, m.Peek()
	}
	if value == "" {
		return Empty, false, ""
	}
	return Fixed(value), false, value
}
