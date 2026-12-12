// Package readers checks optional reactive inputs without sampling them.
package readers

import (
	"reflect"

	"github.com/egoist/mygo/ui"
)

// IsNil reports whether r is absent, including a typed nil inside an interface.
// It does not read the value or subscribe the caller to changes.
func IsNil[T any](r ui.Reader[T]) bool {
	switch x := r.(type) {
	case nil:
		return true
	case *ui.Signal[T]:
		return x == nil
	case *ui.Memo[T]:
		return x == nil
	case *ui.Async[T]:
		return x == nil
	}
	return nilValue(r)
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
