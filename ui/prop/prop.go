package prop

import "math"

// Text is a reactive string reader for component Options.
// A nil Text represents the empty string "".
type Text = func() string

// Bool is a reactive boolean reader for component Options.
// A nil Bool represents false unless a component documents another default.
type Bool = func() bool

// Int is a reactive integer reader for component Options.
// A nil Int represents an unset option whose default is documented by the component.
type Int = func() int

// Float32 is a reactive 32-bit float reader for component Options.
// A nil Float32 represents an unset option whose default is documented by the component.
type Float32 = func() float32

// Float64 is a reactive 64-bit float reader for component Options.
// A nil Float64 represents an unset option whose default is documented by the component.
type Float64 = func() float64

// IntValue accepts either a static int or a live func() int reader (such as
// sig.Get) for positional integer inputs on controls like badges, progress
// rings, and pagination bars.
type IntValue interface {
	int | func() int
}

func zeroInt() int         { return 0 }
func zeroFloat32() float32 { return 0 }
func zeroFloat64() float64 { return 0 }

// Str returns a constant Text reader yielding s.
// It returns nil when s == "" so unset and empty values share one zero path.
func Str(s string) Text {
	if s == "" {
		return nil
	}
	return func() string { return s }
}

// IntVal returns a non-nil constant Int reader yielding v.
// Passing 0 returns a shared reader without allocating a closure, preserving
// the distinction between an explicit 0 and an unset nil option.
func IntVal(v int) Int {
	if v == 0 {
		return zeroInt
	}
	return func() int { return v }
}

// Float32Val returns a non-nil constant Float32 reader yielding v.
// Passing positive 0 returns a shared reader without allocating a closure,
// preserving the distinction between an explicit 0 and an unset nil option.
func Float32Val(v float32) Float32 {
	if v == 0 && !math.Signbit(float64(v)) {
		return zeroFloat32
	}
	return func() float32 { return v }
}

// Float64Val returns a non-nil constant Float64 reader yielding v.
// Passing positive 0 returns a shared reader without allocating a closure,
// preserving the distinction between an explicit 0 and an unset nil option.
func Float64Val(v float64) Float64 {
	if v == 0 && !math.Signbit(v) {
		return zeroFloat64
	}
	return func() float64 { return v }
}

// True reports true. Pass prop.True to enable a Bool option statically without
// allocating a closure.
func True() bool { return true }

// False reports false. Pass prop.False to disable a Bool option statically
// without allocating a closure. Unlike leaving the field nil (or passing
// Flag(false)), prop.False is non-nil and explicitly overrides options whose
// default is true (evaluated via BoolOr).
func False() bool { return false }

// Flag converts a plain Go bool value into a Bool reader without allocating a
// closure (true returns prop.True, false returns nil). Because false maps to
// nil, use prop.False instead of Flag(false) when overriding an option whose
// default is true via BoolOr.
func Flag(v bool) Bool {
	if v {
		return True
	}
	return nil
}

// ReadText evaluates t, returning "" when t is nil.
func ReadText(t Text) string {
	if t == nil {
		return ""
	}
	return t()
}

// TextOr evaluates t, returning fallback when t is nil or evaluates to "".
func TextOr(t Text, fallback string) string {
	if t != nil {
		if s := t(); s != "" {
			return s
		}
	}
	return fallback
}

// ReadBool evaluates b, returning false when b is nil.
func ReadBool(b Bool) bool {
	return b != nil && b()
}

// BoolOr evaluates b, returning fallback when b is nil. Passing prop.False
// yields false even when fallback is true, whereas nil (including Flag(false))
// yields fallback.
func BoolOr(b Bool, fallback bool) bool {
	if b == nil {
		return fallback
	}
	return b()
}

// ReadInt evaluates p, returning 0 when p is nil.
func ReadInt(p Int) int {
	if p == nil {
		return 0
	}
	return p()
}

// IntOr evaluates p, returning fallback when p is nil.
func IntOr(p Int, fallback int) int {
	if p == nil {
		return fallback
	}
	return p()
}

// ReadFloat32 evaluates p, returning 0 when p is nil.
func ReadFloat32(p Float32) float32 {
	if p == nil {
		return 0
	}
	return p()
}

// Float32Or evaluates p, returning fallback when p is nil.
func Float32Or(p Float32, fallback float32) float32 {
	if p == nil {
		return fallback
	}
	return p()
}

// ReadFloat64 evaluates p, returning 0 when p is nil.
func ReadFloat64(p Float64) float64 {
	if p == nil {
		return 0
	}
	return p()
}

// Float64Or evaluates p, returning fallback when p is nil.
func Float64Or(p Float64, fallback float64) float64 {
	if p == nil {
		return fallback
	}
	return p()
}

// Not returns a Bool reader inverting b. A nil b evaluates to true without
// allocating a closure.
func Not(b Bool) Bool {
	if b == nil {
		return True
	}
	return func() bool { return !b() }
}
