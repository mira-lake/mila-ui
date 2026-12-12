package reorderlist

import (
	"reflect"
	"runtime"
	"slices"
	"unsafe"

	"github.com/egoist/mygo/ui"
)

type versionedItems struct {
	items []Item
	gen   uint64
}

type versionedGroups struct {
	groups []Group
	gen    uint64
}

// itemListVal normalizes any ui.ListValue[Item] safely (handling nil pointers
// and closures without panics), clones every read so caller slice mutation in
// place can never alias our previous snapshot, and bumps gen only when the
// upstream source actually emits a new value.
func itemListVal[V ui.ListValue[Item]](v V) (read func() versionedItems, dyn bool) {
	var gen uint64
	switch x := any(v).(type) {
	case []Item:
		cp := slices.Clone(x)
		return func() versionedItems { return versionedItems{items: cp, gen: 1} }, false
	case func() []Item:
		if x == nil {
			return func() versionedItems { return versionedItems{gen: 1} }, false
		}
		m := ui.NewMemoFunc(func() versionedItems {
			gen++
			return versionedItems{items: slices.Clone(x()), gen: gen}
		}, nil)
		return m.Get, true
	case *ui.Signal[[]Item]:
		if x == nil {
			return func() versionedItems { return versionedItems{gen: 1} }, false
		}
		m := ui.NewMemoFunc(func() versionedItems {
			gen++
			return versionedItems{items: slices.Clone(x.Get()), gen: gen}
		}, nil)
		return m.Get, true
	case *ui.Memo[[]Item]:
		if x == nil {
			return func() versionedItems { return versionedItems{gen: 1} }, false
		}
		m := ui.NewMemoFunc(func() versionedItems {
			gen++
			return versionedItems{items: slices.Clone(x.Get()), gen: gen}
		}, nil)
		return m.Get, true
	case *ui.Async[[]Item]:
		if x == nil {
			return func() versionedItems { return versionedItems{gen: 1} }, false
		}
		m := ui.NewMemoFunc(func() versionedItems {
			gen++
			return versionedItems{items: slices.Clone(x.Get()), gen: gen}
		}, nil)
		return m.Get, true
	default:
		return func() versionedItems { return versionedItems{gen: 1} }, false
	}
}

// groupListVal normalizes any ui.ListValue[Group] safely, deep-clones groups
// and their item slices so caller mutations never alias our prior snapshot, and
// bumps gen only when the upstream source actually emits a new value.
func groupListVal[V ui.ListValue[Group]](v V) (read func() versionedGroups, dyn bool) {
	var gen uint64
	switch x := any(v).(type) {
	case []Group:
		cp := cloneGroups(x)
		return func() versionedGroups { return versionedGroups{groups: cp, gen: 1} }, false
	case func() []Group:
		if x == nil {
			return func() versionedGroups { return versionedGroups{gen: 1} }, false
		}
		m := ui.NewMemoFunc(func() versionedGroups {
			gen++
			return versionedGroups{groups: cloneGroups(x()), gen: gen}
		}, nil)
		return m.Get, true
	case *ui.Signal[[]Group]:
		if x == nil {
			return func() versionedGroups { return versionedGroups{gen: 1} }, false
		}
		m := ui.NewMemoFunc(func() versionedGroups {
			gen++
			return versionedGroups{groups: cloneGroups(x.Get()), gen: gen}
		}, nil)
		return m.Get, true
	case *ui.Memo[[]Group]:
		if x == nil {
			return func() versionedGroups { return versionedGroups{gen: 1} }, false
		}
		m := ui.NewMemoFunc(func() versionedGroups {
			gen++
			return versionedGroups{groups: cloneGroups(x.Get()), gen: gen}
		}, nil)
		return m.Get, true
	case *ui.Async[[]Group]:
		if x == nil {
			return func() versionedGroups { return versionedGroups{gen: 1} }, false
		}
		m := ui.NewMemoFunc(func() versionedGroups {
			gen++
			return versionedGroups{groups: cloneGroups(x.Get()), gen: gen}
		}, nil)
		return m.Get, true
	default:
		return func() versionedGroups { return versionedGroups{gen: 1} }, false
	}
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
