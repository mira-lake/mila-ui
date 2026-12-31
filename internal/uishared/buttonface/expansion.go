package buttonface

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// ExpansionScope counts expanding buttons mounted synchronously in one action row.
type ExpansionScope struct {
	row             ExpansionRow
	context         *ui.Context
	mounted, active *ui.Signal[int]
	addLabel        func(*expansionLabel) func() bool
	nextHover       int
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

// WithFloatingLabels keeps a conversation action and its neighbors on
// fixed targets, including buttons built earlier in the same row.
func WithFloatingLabels(build func()) {
	if scope := CurrentExpansion(); scope != nil {
		scope.floating.Set(true)
		build()
		return
	}
	// A standalone toggle has no registered row. Measure its parent without
	// adding an in-flow child or changing the button's hit area.
	container := ui.Box().Style(s.Position(s.Absolute), s.Insets(0)).IgnoreInput(true).AccessHidden(true)
	WithExpansionScope(ExpansionRow{Container: container, Floating: true}, build)
}

// CaptionSide keeps a label between its icon and the opposite edge of
// the visible row. Standalone toggles can use either side of their parent.
func (s *ExpansionScope) CaptionSide(icon ui.Rect, width float32, rtl bool) ui.Side {
	// The icon follows translations. Also track a resize at its fixed edge.
	container := s.row.Container
	_ = container.Size().Get()
	visible := container.Shown()
	if visible.Empty() {
		return 0
	}
	start := container.Bounds().X + visible.X
	left, right := icon.X-start, start+visible.W-icon.X-icon.W
	towardLeft := s.row.TowardStart != rtl
	if s.row.Width == nil && (towardLeft && left < width || !towardLeft && right < width) {
		towardLeft = !towardLeft
	}
	if towardLeft && left >= width {
		return ui.SideLeft
	}
	if !towardLeft && right >= width {
		return ui.SideRight
	}
	return 0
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
func (s *ExpansionScope) HoldHover(hovered, focused func() bool) (over func() bool, retain func(), current func() bool) {
	if s == nil || s.pointer == nil {
		return hovered, nil, readers.True
	}
	index := s.nextHover
	s.nextHover++
	held := ui.NewSignal(false)
	// A Tab press can move focus while the pointer stays on a neighbor.
	// Only the most recently reached action may paint over that neighbor.
	activate := func(in, _ bool) {
		if in {
			s.pointer.Set(index)
		}
	}
	readers.WatchBool(hovered, activate)
	readers.WatchBool(func() bool { return s.Floating() && focused() }, activate)
	current = func() bool { return !s.row.Hovered() || s.pointer.Get() == index }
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
