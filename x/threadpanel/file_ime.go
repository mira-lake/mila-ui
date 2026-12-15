package threadpanel

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

type fileEdits struct {
	lastCodeBuf      *editor.Buffer
	lastCodeVer      uint64
	marked           *fileComposition
	composeEndGen    uint64
	onCompositionEnd func()
}

// deferredLocale tracks c.Locale() without setting langInBody and defers
// publishing locale updates while an IME composition is active on this editor.
func (e *fileEdits) deferredLocale(c *ui.Context) *ui.Signal[string] {
	cur := ui.Untrack(func() string { return c.Locale() })
	applied := ui.NewSignal(cur).OwnedWrite()
	pending := cur
	alive := true
	readers.WatchString(func() string { return c.Locale() }, func(next, _ string) {
		pending = next
		if alive && e.marked == nil && applied.Peek() != next {
			applied.Set(next)
		}
	})
	e.composeEndGen++
	gen := e.composeEndGen
	e.onCompositionEnd = func() {
		if alive && e.marked == nil && applied.Peek() != pending {
			applied.Set(pending)
		}
	}
	ui.OnCleanup(func() {
		alive = false
		if e.composeEndGen == gen {
			e.onCompositionEnd = nil
		}
	})
	return applied
}

// Source editors store provisional text in the live buffer. Snapshot keeps
// the original text without copying it on every input method update.
type fileComposition struct {
	buffer  *editor.Buffer
	before  editor.Snapshot
	version uint64
	ending  bool
}

func (e *fileEdits) discardComposition() {
	if m := e.marked; m != nil {
		// A detached native editor leaves one composition undo step.
		// Repeating the same marked text can leave the version unchanged.
		// An undo immediately before unmount already removed the mark.
		if v := m.buffer.Version(); !m.ending && v != m.before.Version() && (v == m.version || v == m.version+1) && !m.buffer.CanRedo() {
			m.buffer.Undo()
		}
		if e.lastCodeBuf == m.buffer {
			e.lastCodeVer = m.buffer.Version()
		}
		e.marked = nil
	}
}

// A native client can unmark the current text without changing its version.
// Observe both the client's events and focus leaving the editor. Capture runs
// before the edit, so read the final snapshot only after the event completes.
func (e *fileEdits) watchComposition(st *editor.State, handle ui.Element, cancelSave func(), finish func(bool)) {
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() {
		alive = false
		handle = ui.Element{}
	})
	// Refresh can attach a new view of this buffer before cleanup of the old one.
	owner := mount.Bind(e, func(*fileEdits) {
		// The Markdown host also owns a rich editor. Only release focus
		// for the native source input this observer is watching.
		if st.Focused() {
			retireEditor(handle)
		}
	})
	queued := false
	end := func() {
		if !alive {
			return
		}
		m := e.marked
		if m == nil || m.buffer != st.Buffer || owner.Owner() != e {
			return
		}
		m.ending = true
		if queued {
			return
		}
		queued = true
		c.Post(func() {
			queued = false
			if !alive || owner.Owner() != e || e.marked != m || !m.ending || st.Buffer != m.buffer {
				return
			}
			e.marked = nil
			current := m.buffer.Snapshot()
			// An empty composition can cancel a mark or commit a replacement
			// of the same length. A cancellation can still resume a pending save.
			finish(current.Len() != m.before.Len() || current.String() != m.before.String())
			if e.marked == nil && e.onCompositionEnd != nil {
				e.onCompositionEnd()
			}
		})
	}
	if m := e.marked; m != nil && m.ending {
		end()
	}
	handle.OnFocusLeave(end).ObserveInput(func(ev ui.InputEvent) {
		if !alive || owner.Owner() != e {
			return
		}
		if ev.Kind == ui.InputText || ev.Kind == ui.InputCompose && ev.Text == "" {
			end()
			return
		}
		if ev.Kind != ui.InputCompose || !st.Focused() || st.ReadOnly || st.Buffer == nil {
			return
		}
		if e.marked == nil || e.marked.buffer != st.Buffer {
			e.marked = &fileComposition{buffer: st.Buffer, before: st.Buffer.Snapshot()}
			cancelSave()
		}
		e.marked.ending = false
		e.marked.version = st.Buffer.Version()
	})
}

func (e *fileEdits) watchCode(st *editor.State, handle ui.Element, cancelSave func(), changed func(*editor.Buffer, bool)) {
	buf := st.Buffer
	alive := true
	ui.OnCleanup(func() { alive = false })
	publish := func(edited bool) {
		if !alive || st.Buffer != buf || e.marked != nil {
			return
		}
		v := buf.Version()
		if e.lastCodeBuf == buf && e.lastCodeVer == v {
			return
		}
		e.lastCodeBuf, e.lastCodeVer = buf, v
		changed(buf, edited)
	}
	e.watchComposition(st, handle, cancelSave, publish)
	ui.Watch(st.Version, func(_, _ uint64) { publish(true) })
}
