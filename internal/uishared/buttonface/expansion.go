package buttonface

import (
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// ExpansionScope counts expanding buttons mounted synchronously in one action row.
type ExpansionScope struct {
	row             ExpansionRow
	context         *ui.Context
	mounted, active *ui.Signal[int]
	labels          []*expansionLabel
	grants          ui.Reader[[]bool]
	pointer         *ui.Signal[int]
}

// MyGo builds views on the UI thread. Restore the enclosing scope even when
// a nested build panics, and keep no references after the build returns.
var currentExpansion *ExpansionScope

// ExpansionRow anchors expanding actions at the same logical edge as their
// container. Width excludes fixed controls such as the details button.
type ExpansionRow struct {
	TowardStart bool
	Width       func() float32
	Gap         float32
	Hovered     func() bool
}

// WithExpansionScope collects buttons built by build in the current window.
func WithExpansionScope(row ExpansionRow, build func()) *ExpansionScope {
	scope := &ExpansionScope{row: row, context: ui.Current(), mounted: ui.NewSignal(0).OwnedWrite(), active: ui.NewSignal(0)}
	if row.Width != nil {
		scope.grants = readers.MemoFunc(scope.allocate, slices.Equal[[]bool])
	}
	if row.Hovered != nil {
		scope.pointer = ui.NewSignal(-1)
		readers.WatchBool(row.Hovered, func(in, _ bool) {
			if !in {
				scope.pointer.Set(-1)
			}
		})
	}
	outer := currentExpansion
	currentExpansion = scope
	defer func() { currentExpansion = outer }()
	build()
	return scope
}

// CurrentExpansion returns the synchronous action row, if any.
func CurrentExpansion() *ExpansionScope {
	if currentExpansion != nil && currentExpansion.context == ui.Current() {
		return currentExpansion
	}
	return nil
}

// TowardStart keeps the glyph on the trailing side of an end-aligned row.
func (s *ExpansionScope) TowardStart() bool { return s != nil && s.row.TowardStart }

type expansionLabel struct {
	icon    float32
	request *ui.Signal[float32]
}

// Budget reserves all resting icons first. Only requested labels consume
// extra room, starting at the anchored edge so a newly reached neighbor
// cannot evict the label that placed it under the pointer.
func (s *ExpansionScope) Budget(icon float32, extra func() float32, wanted func() bool) func() bool {
	if s == nil || s.grants == nil {
		return func() bool { return true }
	}
	index := len(s.labels)
	// The row can outlive a conditional button. Publish a value instead
	// of keeping the row memo subscribed to child-owned label readers.
	request := ui.NewSignal(float32(0))
	readers.WatchFloat32(func() float32 {
		if wanted() {
			return extra()
		}
		return 0
	}, func(w, _ float32) { request.Set(w) })
	s.labels = append(s.labels, &expansionLabel{icon, request})
	ui.OnCleanup(func() { s.labels[index] = nil })
	return func() bool {
		allowed := s.grants.Get()
		return index < len(allowed) && allowed[index]
	}
}

func (s *ExpansionScope) allocate() []bool {
	// RegisterExpansion invalidates this memo on mount and cleanup.
	space := s.row.Width() - float32(max(0, s.mounted.Get()-1))*s.row.Gap
	for _, label := range s.labels {
		if label != nil {
			space -= label.icon
		}
	}
	allowed := make([]bool, len(s.labels))
	for i := range s.labels {
		if s.row.TowardStart {
			i = len(s.labels) - 1 - i
		}
		label := s.labels[i]
		if label == nil {
			continue
		}
		if extra := label.request.Get(); extra <= space {
			allowed[i] = true
			space -= extra
		}
	}
	return allowed
}

// HoldHover keeps a revealed label in place when moving to an icon it
// displaced. Release it on the way back or on leaving the action row.
func (s *ExpansionScope) HoldHover(hovered func() bool) func() bool {
	if s == nil || s.pointer == nil {
		return hovered
	}
	index := len(s.labels)
	held := ui.NewSignal(false)
	readers.WatchBool(hovered, func(in, _ bool) {
		if in {
			s.pointer.Set(index)
			held.Set(true)
		}
	})
	readers.WatchInt(s.pointer.Get, func(i, _ int) {
		if i < 0 || (s.row.TowardStart && i > index) || (!s.row.TowardStart && i < index) {
			held.Set(false)
		}
	})
	return func() bool { return hovered() || held.Get() && s.row.Hovered() }
}

// State reports whether any buttons are registered and whether any are expanded.
func (s *ExpansionScope) State() (registered, expanded bool) {
	return s.mounted.Get() > 0, s.active.Get() > 0
}

// RegisterExpansion follows a button through its closing animation. Each
// active watch owns one count until its next transition or unmount.
func RegisterExpansion(expanded func() bool) {
	s := CurrentExpansion()
	if s == nil {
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
