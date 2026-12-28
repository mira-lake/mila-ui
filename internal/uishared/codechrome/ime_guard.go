package codechrome

import (
	"reflect"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// ReleaseDetachedMark forgets a native composition left behind when a
// focused editor was removed without a blur. Call only after detachment.
// Keep the buffer, its history and all public options. The native state
// has no unmark operation after its input client leaves the window.
func ReleaseDetachedMark(st *editor.State) bool {
	if st == nil || st.Buffer == nil || !ui.Untrack(st.Composing) {
		return false
	}
	var clean editor.State
	src, dst := reflect.ValueOf(st).Elem(), reflect.ValueOf(&clean).Elem()
	for i := range dst.NumField() {
		if field := dst.Field(i); field.CanSet() {
			field.Set(src.Field(i))
		}
	}
	*st = clean
	return true
}

// CompositionGuard coordinates native editor IME composition tracking,
// deferred locale refreshes while preedit is active, and buffer version
// deduplication across view remounts. The zero value is ready to use.
type CompositionGuard struct {
	lastBuf          *editor.Buffer
	lastVer          uint64
	marked           *editorComposition
	composeEndGen    uint64
	onCompositionEnd func()
}

// Source editors store provisional text in the live buffer. Snapshot keeps
// the original text without copying it on every input method update.
type editorComposition struct {
	buffer  *editor.Buffer
	before  editor.Snapshot
	version uint64
	ending  bool
}

// Active reports whether an IME composition is currently active on the watched editor.
func (g *CompositionGuard) Active() bool {
	return g != nil && g.marked != nil
}

// BeforeComposition returns the committed source snapshot while the live
// buffer contains provisional input.
func (g *CompositionGuard) BeforeComposition() (editor.Snapshot, bool) {
	if !g.Active() {
		return editor.Snapshot{}, false
	}
	return g.marked.before, true
}

// Buffer returns the last observed editor buffer tracked by g.
func (g *CompositionGuard) Buffer() *editor.Buffer {
	if g == nil {
		return nil
	}
	return g.lastBuf
}

// ClearComposition clears any active composition marker without modifying the buffer.
func (g *CompositionGuard) ClearComposition() {
	if g == nil || g.marked == nil {
		return
	}
	g.marked = nil
	if g.onCompositionEnd != nil {
		g.onCompositionEnd()
	}
}

// SyncBuffer records buf and its current version as already observed without
// clearing active composition or deferred-locale callbacks.
func (g *CompositionGuard) SyncBuffer(buf *editor.Buffer) {
	if g == nil {
		return
	}
	g.lastBuf = buf
	if buf == nil {
		g.lastVer = 0
		return
	}
	g.lastVer = buf.Version()
}

// Reset clears composition and deferred-locale state while preserving the
// monotonic callback generation, and seeds the observed buffer snapshot from buf.
func (g *CompositionGuard) Reset(buf *editor.Buffer) {
	if g == nil {
		return
	}
	nextGen := g.composeEndGen + 1
	*g = CompositionGuard{composeEndGen: nextGen}
	g.SyncBuffer(buf)
}

// DeferredLocale tracks c.Locale() without marking the body locale-bound and
// defers publishing locale updates while an IME composition is active on g.
func (g *CompositionGuard) DeferredLocale(c *ui.Context) *ui.Signal[string] {
	if c == nil {
		c = ui.Current()
	}
	cur := ui.Untrack(func() string { return c.Locale() })
	applied := ui.NewSignal(cur).OwnedWrite()
	if g == nil {
		return applied
	}
	pending := cur
	alive := true
	readers.WatchString(func() string { return c.Locale() }, func(next, _ string) {
		pending = next
		if alive && g.marked == nil && applied.Peek() != next {
			applied.Set(next)
		}
	})
	g.composeEndGen++
	gen := g.composeEndGen
	g.onCompositionEnd = func() {
		if alive && g.marked == nil && applied.Peek() != pending {
			applied.Set(pending)
		}
	}
	ui.OnCleanup(func() {
		alive = false
		if g.composeEndGen == gen {
			g.onCompositionEnd = nil
		}
	})
	return applied
}

// DiscardComposition removes the uncommitted step and clears the mark.
// An owner with its own version tracking can supply its undo operation.
func (g *CompositionGuard) DiscardComposition(undo func(*editor.Buffer)) {
	if g == nil {
		return
	}
	if m := g.marked; m != nil {
		// A detached native editor leaves one composition undo step.
		// Repeating the same marked text can leave the version unchanged.
		// An undo immediately before unmount already removed the mark.
		if v := m.buffer.Version(); !m.ending && v != m.before.Version() && (v == m.version || v == m.version+1) && !m.buffer.CanRedo() {
			if undo != nil {
				undo(m.buffer)
			} else {
				m.buffer.Undo()
			}
		}
		if g.lastBuf == m.buffer {
			g.lastVer = m.buffer.Version()
		}
		g.marked = nil
		if g.onCompositionEnd != nil {
			g.onCompositionEnd()
		}
	}
}

// WatchReadOnly cancels an active mark when the editor stops accepting
// input. Undo through the live editor to restore all selections.
func (g *CompositionGuard) WatchReadOnly(st *editor.State, readOnly func() bool) {
	readers.WatchBool(func() bool { return st.Composing() && readOnly() }, func(ro, _ bool) {
		if !ro || !g.Active() || g.marked.buffer != st.Buffer {
			return
		}
		g.DiscardComposition(func(*editor.Buffer) {
			was := st.ReadOnly
			st.ReadOnly = false
			st.Run(editor.Undo)
			st.ReadOnly = was
			st.Refresh()
		})
		// Reconfirming identical text need not create an undo step.
		if ui.Untrack(st.Composing) {
			st.SetSelections(st.Selections()...)
		}
	})
}

// WatchComposition observes IME composition events and focus departure on
// handle for st. It invokes onStart once when a composition begins, retires
// focus from handle on unmount if not superseded, and calls onEnd with whether
// the committed text changed before flushing any deferred locale update.
func (g *CompositionGuard) WatchComposition(st *editor.State, handle ui.Element, onStart func(), onEnd func(edited bool)) {
	if g == nil || st == nil || !handle.Valid() {
		return
	}
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() {
		alive = false
		handle = ui.Element{}
	})
	// Refresh can attach a new view of this buffer before cleanup of the old one.
	owner := mount.Bind(g, func(*CompositionGuard) {
		// Only release focus for the native source input this observer is watching.
		if st.Focused() {
			retireEditorHandle(handle)
		}
	})
	var queued *editorComposition
	finish := func(m *editorComposition) {
		if !alive || owner.Owner() != g || g.marked != m || st.Buffer != m.buffer {
			return
		}
		g.marked = nil
		// An empty composition can cancel a mark or commit a replacement
		// of the same length. A cancellation can still resume deferred work.
		if onEnd != nil {
			onEnd(m.edited())
		}
		if g.marked == nil && g.onCompositionEnd != nil {
			g.onCompositionEnd()
		}
	}
	end := func() {
		m := g.marked
		if !alive || m == nil || m.buffer != st.Buffer || owner.Owner() != g || queued == m {
			return
		}
		m.ending = true
		queued = m
		c.Post(func() {
			if queued == m {
				queued = nil
				finish(m)
			}
		})
	}
	if m := g.marked; m != nil && m.ending {
		end()
	}
	handle.OnFocusLeave(end)
	// History and selection changes can clear a mark without blur or
	// a final composition event. Resume suspended work in that case too.
	readers.WatchBool(st.Composing, func(marked, was bool) {
		if was && !marked {
			end()
		}
	})
	mount.ObserveInput(handle, func(ev ui.InputEvent) {
		if !alive || owner.Owner() != g {
			return
		}
		if ev.Kind == ui.InputText || ev.Kind == ui.InputCompose && ev.Text == "" {
			end()
			return
		}
		if ev.Kind != ui.InputCompose || !st.Focused() || st.ReadOnly || st.Buffer == nil {
			return
		}
		// A new mark may arrive before the previous commit's posted callback.
		if m := g.marked; m != nil && m.buffer == st.Buffer && m.ending {
			finish(m)
			if !alive || owner.Owner() != g || st.Buffer != m.buffer || !st.Focused() || st.ReadOnly {
				return
			}
		}
		if g.marked == nil || g.marked.buffer != st.Buffer {
			// Cancelling a replacement can leave its deletion group open.
			st.Buffer.EndGroup()
			m := &editorComposition{
				buffer:  st.Buffer,
				before:  st.Buffer.Snapshot(),
				version: st.Buffer.Version(),
			}
			g.marked = m
			if onStart != nil {
				onStart()
			}
			if alive && owner.Owner() == g && g.marked == m && st.Buffer == m.buffer && !m.ending {
				m.version = st.Buffer.Version()
			}
			return
		}
		g.marked.version = st.Buffer.Version()
	})
}

// WatchCode observes buffer version updates on st while suppressing notifications
// during active IME composition and deduplicating already-seen versions.
func (g *CompositionGuard) WatchCode(st *editor.State, handle ui.Element, onComposeStart func(), onChange func(buf *editor.Buffer, edited bool)) {
	if g == nil || st == nil || st.Buffer == nil {
		return
	}
	buf := st.Buffer
	alive := true
	ui.OnCleanup(func() { alive = false })
	publish := func(edited bool) {
		if !alive || st.Buffer != buf || g.marked != nil {
			return
		}
		g.SyncBuffer(buf)
		if onChange != nil {
			onChange(buf, edited)
		}
	}
	// Reconverting a selection to the same text leaves its version intact.
	// Composition end must still resume work paused by onComposeStart.
	g.WatchComposition(st, handle, onComposeStart, publish)
	ui.Watch(st.Version, func(_, _ uint64) {
		if g.lastBuf != buf || g.lastVer != buf.Version() {
			publish(true)
		}
	})
}

func retireEditorHandle(el ui.Element) {
	if el.Valid() && ui.Untrack(el.FocusWithin) {
		el.IgnoreInput(true)
		el.IgnoreInput(false)
	}
}
