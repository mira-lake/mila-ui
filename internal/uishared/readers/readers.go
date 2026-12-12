// Package readers adapts optional values and reactive sources for components.
package readers

import (
	"reflect"

	"github.com/egoist/mygo/ui"
)

// IsNil reports whether r is absent, including a typed nil inside an interface.
// It does not read the value or subscribe the caller to changes.
func IsNil[T any](r ui.Reader[T]) bool {
	return r == nil || nilValue(r)
}

func nilValue(r any) bool {
	v := reflect.ValueOf(r)
	switch v.Kind() {
	case reflect.Pointer, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan:
		return v.IsNil()
	default:
		return false
	}
}

// Same treats absent readers as equivalent. For live readers it uses Go
// equality only when the values, including nested interfaces, support it.
func Same[T any](a, b ui.Reader[T]) bool {
	missingA, missingB := IsNil(a), IsNil(b)
	if missingA || missingB {
		return missingA && missingB
	}
	return reflect.ValueOf(a).Comparable() && reflect.ValueOf(b).Comparable() && a == b
}
