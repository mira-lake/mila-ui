package quotapool

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
)

type selection struct {
	id         string
	pinned     bool
	closed     bool
	key        metercore.RailSource
	generation uint64
}

// RailState retains selection and viewport for a single mounted rail.
// Use a separate state per window and rail. Its zero value is ready for use.
// Do not copy a state after first use.
type RailState struct {
	scroll    *ui.ScrollState
	selection *ui.Signal[selection]
	core      metercore.RailSelection
}

func (st *RailState) value() *ui.Signal[selection] {
	if st.selection == nil {
		st.selection = ui.NewSignal(selection{}).OwnedWrite()
	}
	return st.selection
}

// Scroll returns the persistent native viewport, including before mount.
func (st *RailState) Scroll() *ui.ScrollState {
	if st == nil {
		return nil
	}
	if st.scroll == nil {
		st.scroll = ui.NewScrollState()
	}
	return st.scroll
}

// OpenID reads the current public ID reactively. It can change when an
// explicit ID claims an alias of an anonymous or duplicate pool.
func (st *RailState) OpenID() string {
	if st == nil {
		return ""
	}
	return st.value().Get().id
}

// Pinned reports reactively whether the card was selected or pinned by the host.
func (st *RailState) Pinned() bool {
	return st != nil && st.value().Get().pinned
}

// Open selects and pins the pool currently addressed by id without refreshing.
func (st *RailState) Open(id string) { st.SetOpen(id, true) }

// SetOpen selects the current owner of a public ID, even after reassignment.
// An empty ID dismisses. Unpinned previews require OpenOnHover.
func (st *RailState) SetOpen(id string, pinned bool) { st.setOpen(id, pinned, false) }

func (st *RailState) setOpen(id string, pinned, closed bool) {
	if st == nil {
		return
	}
	cur := st.value().Peek()
	st.core.Open(&cur.id, &cur.pinned, id)
	cur.pinned = pinned && id != ""
	cur.closed = closed
	cur.key = st.core.OpenKey
	cur.generation++
	st.selection.Set(cur)
}

// Dismiss closes the current card without invoking a host callback.
func (st *RailState) Dismiss() { st.SetOpen("", false) }

// Close drops transient selection and timers and settles motion on this
// mount until a new selection. An active or queued scroll stops at the
// last displayed position on the next layout. The viewport survives remounts.
func (st *RailState) Close() {
	if st != nil && st.scroll != nil {
		s := st.scroll
		s.ScrollTo(ui.Untrack(s.X), ui.Untrack(s.Y))
	}
	st.setOpen("", false, true)
}
