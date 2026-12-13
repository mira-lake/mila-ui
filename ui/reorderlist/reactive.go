package reorderlist

import (
	"cmp"
	"reflect"
	"runtime"
	"unsafe"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

type revision[T any] struct {
	items []T
	gen   uint64
}

// A new publication may replace slot closures even when every ID is stable.
func revisions[T any](read func() []T, dynamic bool) func() *revision[T] {
	if !dynamic {
		return readers.Fixed(&revision[T]{items: read(), gen: 1})
	}
	var gen uint64
	m := ui.NewMemoFunc(func() *revision[T] {
		items := read()
		gen++
		return &revision[T]{items: items, gen: gen}
	}, nil)
	// The untracked first layout can precede an async source's first value.
	empty := &revision[T]{}
	return func() *revision[T] { return cmp.Or(m.Get(), empty) }
}

// sameFuncInstance reports whether a and b refer to the exact same Go function
// or closure instance (*runtime.funcval). Two closures allocated from the same
// function body with different captured environments return false while both
// remain reachable, whereas a copied reference to the same closure returns true.
func sameFuncInstance(a, b func()) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	pa := *(*uintptr)(unsafe.Pointer(&a))
	pb := *(*uintptr)(unsafe.Pointer(&b))
	runtime.KeepAlive(a)
	runtime.KeepAlive(b)
	return pa == pb
}

func funcCodePtr(fn func()) uintptr {
	if fn == nil {
		return 0
	}
	return reflect.ValueOf(fn).Pointer()
}

func sameSlotClosure(a, b func(), preserveSameCode bool) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	if sameFuncInstance(a, b) {
		return true
	}
	if preserveSameCode {
		return funcCodePtr(a) == funcCodePtr(b)
	}
	return false
}
