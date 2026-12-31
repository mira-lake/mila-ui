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
	addLabel        func(*expansionLabel) func() bool
	addButton       func(ui.Element) int
	buttons         func() []ui.Element
	pointer         *ui.Signal[int]
	floating        *ui.Signal[bool]
}

// MyGo builds views on the UI thread. Restore the enclosing scope even when
// a nested build panics, and keep no references after the build returns.
var currentExpansion *ExpansionScope

// ExpansionRow anchors expanding actions at the same logical edge as their
// container. Width excludes fixed controls outside the row, such as the
// details button. ContentWidth measures the row including custom actions.
type ExpansionRow struct {
	Container    ui.Element
	TowardStart  bool
	Floating     bool
	Width        func() float32
	ContentWidth func() float32
	Gap          float32
	Hovered      func() bool
}

// WithExpansionScope collects buttons built by build in the current window.
func WithExpansionScope(row ExpansionRow, build func()) *ExpansionScope {
	scope := &ExpansionScope{row: row, context: ui.Current(), mounted: ui.NewSignal(0).OwnedWrite(), active: ui.NewSignal(0)}
	scope.floating = ui.NewSignal(row.Floating).OwnedWrite()
	if row.Width != nil {
		scope.addLabel = labelBudget(row, scope.mounted, scope.active)
	}
	// Keep the row's button slots local to this build. Conditional buttons
	// release their elements without shifting their neighbors' hover indices.
	var buttons []ui.Element
	scope.buttons = func() []ui.Element { return buttons }
	if row.Hovered != nil {
		scope.addButton = func(button ui.Element) int {
			index := len(buttons)
			buttons = append(buttons, button)
			ui.OnCleanup(func() { buttons[index] = ui.Element{} })
			return index
		}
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

// WithFloatingLabels keeps a conversation action and its neighbors on
// fixed targets, including buttons built earlier in the same row.
func WithFloatingLabels(build func()) {
	if scope := CurrentExpansion(); scope != nil {
		scope.floating.Set(true)
		build()
		return
	}
	WithExpansionScope(ExpansionRow{Floating: true}, build)
}

// Standalone reports whether the button can use either side up to its
// surrounding clip, without a message row constraining the direction.
func (s *ExpansionScope) Standalone() bool { return !s.row.Container.Valid() }

// CaptionWidth extends an inward label to the far edge of any button it
// would otherwise cut in half. A zero width requests the tooltip.
func (s *ExpansionScope) CaptionWidth(icon ui.Rect, width float32, left bool) float32 {
	row := s.row.Container
	_ = row.Size().Get()
	visible := row.Shown()
	if visible.Empty() {
		return 0
	}
	start := row.Bounds().X + visible.X
	room := start + visible.W - icon.X - icon.W
	if left {
		room = icon.X - start
	}
	for _, button := range s.buttons() {
		r := button.Bounds()
		if r.Empty() || r.Y >= icon.Y+icon.H || r.Y+r.H <= icon.Y {
			continue
		}
		gap := r.X - icon.X - icon.W
		if left {
			gap = icon.X - r.X - r.W
		}
		if gap >= 0 && gap < width {
			// Carry the rounded edge into the gap so its antialiasing
			// does not blend with the neighboring outline.
			far := gap + r.W
			if far > room {
				return 0
			}
			width = max(width, min(room, far+s.row.Gap))
		}
	}
	if width > room {
		return 0
	}
	return width
}

// Floating reports whether labels are painted outside the row's layout.
func (s *ExpansionScope) Floating() bool { return s != nil && s.floating.Get() }

// ShowReceipt lets a copy result linger without covering the next action.
func (s *ExpansionScope) ShowReceipt(button ui.Element) bool {
	return (s.row.Hovered == nil || !s.row.Hovered()) && (button.Focused() || !s.row.Container.FocusWithin())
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
	if s == nil || s.addLabel == nil {
		return func() bool { return true }
	}
	// The row can outlive a conditional button. Publish a value instead
	// of keeping the row memo subscribed to child-owned label readers.
	request := ui.NewSignal(float32(0))
	readers.WatchFloat32(func() float32 {
		if wanted() {
			return extra()
		}
		return 0
	}, func(w, _ float32) { request.Set(w) })
	allowed := s.addLabel(&expansionLabel{icon, request})
	// A zero-width request from the previous frame is not a grant for a
	// newly hovered label. Keep the closing animation available on exit.
	return func() bool { return !wanted() || request.Get() > 0 && allowed() }
}

// labelBudget owns one row's reservations. Only buttons built in that
// row register a slot, which they release when their subtree unmounts.
func labelBudget(row ExpansionRow, mounted, active ui.Reader[int]) func(*expansionLabel) func() bool {
	// A mixed row may contain extra gaps and non-expanding actions. Freeze
	// its resting width while labels animate to avoid measuring our own growth.
	rest := ui.NewSignal(float32(0))
	if row.ContentWidth != nil {
		readers.WatchFloat32(func() float32 {
			if active.Get() > 0 {
				return rest.Peek()
			}
			return row.ContentWidth()
		}, func(w, _ float32) { rest.Set(w) })
	}
	var labels []*expansionLabel
	grants := readers.MemoFunc(func() []bool {
		icons := float32(max(0, mounted.Get()-1)) * row.Gap
		for _, label := range labels {
			if label != nil {
				icons += label.icon
			}
		}
		return allocateLabels(labels, row.Width()-max(icons, rest.Get()), row.TowardStart)
	}, slices.Equal[[]bool])
	return func(label *expansionLabel) func() bool {
		index := len(labels)
		labels = append(labels, label)
		ui.OnCleanup(func() { labels[index] = nil })
		return func() bool {
			allowed := grants.Get()
			return index < len(allowed) && allowed[index]
		}
	}
}

func allocateLabels(labels []*expansionLabel, space float32, towardStart bool) []bool {
	allowed := make([]bool, len(labels))
	for i := range labels {
		if towardStart {
			i = len(labels) - 1 - i
		}
		label := labels[i]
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
func (s *ExpansionScope) HoldHover(button ui.Element, hovered func() bool) (over func() bool, retain func(), current func() bool) {
	if s == nil || s.pointer == nil {
		return hovered, nil, readers.True
	}
	index := s.addButton(button)
	held := ui.NewSignal(false)
	// A Tab press can move focus while the pointer stays on a neighbor.
	// Only the most recently reached action may paint over that neighbor.
	activate := func(in, _ bool) {
		if in {
			s.pointer.Set(index)
		}
	}
	readers.WatchBool(hovered, activate)
	readers.WatchBool(func() bool { return s.Floating() && button.FocusVisible() }, activate)
	current = func() bool {
		i := s.pointer.Get()
		return !s.row.Hovered() || i == index || hovered() && (i < 0 || !s.buttons()[i].FocusVisible())
	}
	readers.WatchInt(s.pointer.Get, func(i, _ int) {
		if i < 0 || (s.row.TowardStart && i > index) || (!s.row.TowardStart && i < index) {
			held.Set(false)
		}
	})
	return func() bool { return hovered() || held.Get() && s.row.Hovered() }, func() { held.Set(true) }, current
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
