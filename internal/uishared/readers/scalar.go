package readers

import (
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
		return InitialBool(false, v)
	case *ui.Signal[bool], *ui.Memo[bool], *ui.Async[bool]:
		r := v.(ui.Reader[bool])
		if !IsNil(r) {
			return r.Get, true, r.Peek()
		}
		return False, false, false
	default:
		return InitialBool(reflect.ValueOf(v).Bool(), nil)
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

// True, False and Empty provide shared constant getters.
func True() bool    { return true }
func False() bool   { return false }
func Empty() string { return "" }

// InitialBool avoids a capturing closure for either constant.
func InitialBool(value bool, override func() bool) (func() bool, bool, bool) {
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
