package quotapool

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
)

type selection struct {
	id         string
	pinned     bool
	resetAt    uint64
	key        metercore.RailSource
	generation uint64
}

var zeroSelection selection

// RailState retains selection and viewport for a single mounted rail.
// Use a separate state per window and rail. Its zero value is ready for use.
// Do not copy a state after first use.
type RailState struct {
	scroll    *ui.ScrollState
	selection *ui.Signal[*selection]
	core      metercore.RailSelection
}

func (st *RailState) value() *ui.Signal[*selection] {
	if st.selection == nil {
		st.selection = ui.NewSignal(&zeroSelection).OwnedWrite()
	}
	return st.selection
}

func (st *RailState) current() *selection {
	if sel := st.value().Get(); sel != nil {
		return sel
	}
	return &zeroSelection
}

func (st *RailState) peek() *selection {
	if sel := st.value().Peek(); sel != nil {
		return sel
	}
	return &zeroSelection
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
	return st.current().id
}

// Pinned reports reactively whether the card was selected or pinned by the host.
func (st *RailState) Pinned() bool {
	return st != nil && st.current().pinned
}

// Open selects and pins the pool currently addressed by id without refreshing.
func (st *RailState) Open(id string) { st.SetOpen(id, true) }

// SetOpen selects the current owner of a public ID, even after reassignment.
// An empty ID dismisses. Unpinned previews require OpenOnHover.
func (st *RailState) SetOpen(id string, pinned bool) { st.setOpen(id, pinned, false) }

func (st *RailState) setOpen(id string, pinned, reset bool) {
	if st == nil {
		return
	}
	cur := *st.peek()
	st.core.Open(&cur.id, &cur.pinned, id)
	cur.pinned = pinned && id != ""

	cur.key = st.core.OpenKey
	cur.generation++
	if reset {
		cur.resetAt = cur.generation
	} else if id != "" {
		cur.resetAt = 0
	}
	st.selection.Set(&cur)
}

// Dismiss closes the current detail card without invoking a host callback or
// freezing rail motion and scroll. Safe on a nil receiver and idempotent.
func (st *RailState) Dismiss() { st.SetOpen("", false) }

// Reset drops transient selection and hover/refresh timers, stops active or
// queued scroll at the last displayed position, and settles motion on this
// mount until a new selection while keeping the viewport and state reusable
// across remounts. Safe on a nil receiver and idempotent.
func (st *RailState) Reset() {
	if st != nil && st.scroll != nil {
		s := st.scroll
		s.ScrollTo(ui.Untrack(s.X), ui.Untrack(s.Y))
	}
	st.setOpen("", false, true)
}
