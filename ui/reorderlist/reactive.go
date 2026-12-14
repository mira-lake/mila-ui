package reorderlist

import (
	"cmp"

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
