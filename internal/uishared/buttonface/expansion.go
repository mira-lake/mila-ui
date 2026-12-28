package buttonface

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// ExpansionScope counts expanding buttons mounted synchronously in one action row.
type ExpansionScope struct {
	context         *ui.Context
	mounted, active *ui.Signal[int]
}

// MyGo builds views on the UI thread. Restore the enclosing scope even when
// a nested build panics, and keep no references after the build returns.
var currentExpansion *ExpansionScope

// WithExpansionScope collects buttons built by build in the current window.
func WithExpansionScope(build func()) *ExpansionScope {
	scope := &ExpansionScope{context: ui.Current(), mounted: ui.NewSignal(0).OwnedWrite(), active: ui.NewSignal(0)}
	outer := currentExpansion
	currentExpansion = scope
	defer func() { currentExpansion = outer }()
	build()
	return scope
}

// State reports whether any buttons are registered and whether any are expanded.
func (s *ExpansionScope) State() (registered, expanded bool) {
	return s.mounted.Get() > 0, s.active.Get() > 0
}

// RegisterExpansion follows a button through its closing animation. Each
// active watch owns one count until its next transition or unmount.
func RegisterExpansion(expanded func() bool) {
	s := currentExpansion
	if s == nil || s.context != ui.Current() {
		return
	}
	s.mounted.Set(s.mounted.Peek() + 1)
	ui.OnCleanup(func() { s.mounted.Set(s.mounted.Peek() - 1) })
	readers.WatchBool(expanded, func(active, _ bool) {
		if active {
			s.active.Set(s.active.Peek() + 1)
			ui.OnCleanup(func() { s.active.Set(s.active.Peek() - 1) })
		}
	})
}
