package prop

// Text is a reactive string reader for component Options.
// A nil Text represents the empty string "".
type Text = func() string

// Bool is a reactive boolean reader for component Options.
// A nil Bool represents false unless a component documents another default.
type Bool = func() bool

// IntValue accepts either a static int or a live func() int reader (such as
// sig.Get) for positional integer inputs on controls like badges, progress
// rings, and pagination bars.
type IntValue interface {
	int | func() int
}

// Str returns a constant Text reader yielding s.
// It returns nil when s == "" so unset and empty values share one zero path.
func Str(s string) Text {
	if s == "" {
		return nil
	}
	return func() string { return s }
}

// True reports true. Pass prop.True to enable a Bool option statically without
// allocating a closure.
func True() bool { return true }

// False reports false. Pass prop.False (or leave the field nil) to disable a
// Bool option statically without allocating a closure.
func False() bool { return false }

// Flag converts a plain Go bool value into a Bool reader without allocating a
// closure (true returns prop.True, false returns nil).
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

// BoolOr evaluates b, returning fallback when b is nil.
func BoolOr(b Bool, fallback bool) bool {
	if b == nil {
		return fallback
	}
	return b()
}

// Not returns a Bool reader inverting b. A nil b evaluates to true without
// allocating a closure.
func Not(b Bool) Bool {
	if b == nil {
		return True
	}
	return func() bool { return !b() }
}
