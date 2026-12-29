package codechrome

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// ReleaseDetachedMark forgets a native composition left behind when a
// focused editor was removed without a blur or stopped accepting input.
// Keep the buffer, its history and all public options. The native state
// has no unmark operation after its input client leaves the window.
func ReleaseDetachedMark(st *editor.State) bool {
	if st == nil || st.Buffer == nil || !ui.Untrack(st.Composing) {
		return false
	}
	st.SetSelections(ui.Untrack(st.Selections)...)
	return true
}

// CompositionGuard coordinates native editor IME composition tracking,
// deferred locale refreshes while preedit is active, and buffer version
// deduplication across view remounts. The zero value is ready to use.
type CompositionGuard struct {
	watchID          uint64
	readOnlyID       uint64
	notify           func(bool)
	lastBuf          *editor.Buffer
	lastVer          uint64
	marked           *editorComposition
	composeEndGen    uint64
	onCompositionEnd func()
}

// Source editors store provisional text in the live buffer. Snapshot keeps
// the original text without copying it on every input method update.
type editorComposition struct {
	buffer       *editor.Buffer
	before       editor.Snapshot
	state        *editor.State
	version      uint64
	pending      bool
	reconversion string
	ending       bool
}

// Active reports whether an IME composition is currently active on the watched editor.
func (g *CompositionGuard) Active() bool {
	return g != nil && g.marked != nil && g.marked.state.Buffer == g.marked.buffer
}

// BeforeComposition returns the committed source snapshot while the live
// buffer contains provisional input.
func (g *CompositionGuard) BeforeComposition() (editor.Snapshot, bool) {
	if !g.Active() {
		return editor.Snapshot{}, false
	}
	return g.marked.before, true
}

// ProvisionalSnapshot excludes a native commit whose notification is still
// queued. The original remains available to change observers until delivery.
func (g *CompositionGuard) ProvisionalSnapshot() (editor.Snapshot, bool) {
	if !g.Active() || g.marked.ending && !ui.Untrack(g.marked.state.Composing) {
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
	*g = CompositionGuard{composeEndGen: nextGen, watchID: g.watchID, readOnlyID: g.readOnlyID, notify: g.notify}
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
		if alive && !g.Active() && applied.Peek() != next {
			applied.Set(next)
		}
	})
	g.composeEndGen++
	gen := g.composeEndGen
	g.onCompositionEnd = func() {
		if alive && !g.Active() && applied.Peek() != pending {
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

// A read-only watcher may run before the composition watcher. Settle
// each native update once, even when cancellation observes it first.
func (m *editorComposition) settle() {
	if !m.pending || !ui.Untrack(m.state.Composing) {
		return
	}
	m.pending = false
	if m.buffer.Version() != m.version+1 {
		return
	}
	if text := m.reconversion; text != "" {
		// The IME can replace a different range from the selected text.
		// Only count a change at the actual mark, not an incidental host edit.
		start, end, ok := m.state.MarkedRange()
		after := m.buffer.Snapshot()
		oldEnd := end + m.before.Len() - after.Len()
		if !ok || oldEnd < start || end-start != len(text) || after.Slice(start, end) != text ||
			!equalRange(after, 0, m.before, 0, start) ||
			!equalRange(after, end, m.before, oldEnd, after.Len()-end) {
			return
		}
	}
	m.version++
}

// DiscardComposition clears the mark and undoes an isolated preedit.
// An owner with its own version tracking can supply its undo operation.
func (g *CompositionGuard) DiscardComposition(undo func(*editor.Buffer)) {
	if !g.Active() {
		g.ClearComposition()
		return
	}
	m := g.marked
	b := m.buffer
	m.settle()
	// Ambiguous cancellation may leave preedit letters in the text.
	// Never reconstruct ranges across host edits or change their history.
	if !m.ending && m.version != m.before.Version() && m.version == b.Version() && !b.CanRedo() {
		if undo != nil {
			undo(b)
		} else {
			b.Undo()
		}
		// Keep the guard active through both steps so observers never
		// publish a tentative undo of a different history group.
		// A line ending conversion also applies to undo history. It
		// survives a correct undo and still needs to be published.
		if b.CanRedo() && !SnapshotsEqual(b.Snapshot(), m.before) {
			b.Redo()
		}
	}
	if g.marked != m {
		return
	}
	if m.state.Buffer == b {
		ReleaseDetachedMark(m.state)
	}
	if g.marked == m {
		g.finish(m, true)
	}
}

func (g *CompositionGuard) finish(m *editorComposition, discard bool) {
	g.marked = nil
	edited := m.edited()
	if discard && !edited {
		if g.lastBuf == m.buffer {
			g.lastVer = m.buffer.Version()
		}
	} else if g.notify != nil {
		// An unchanged confirmation can still resume suspended work.
		g.notify(edited)
	}
	if g.marked == nil && g.onCompositionEnd != nil {
		g.onCompositionEnd()
	}
}

// WatchReadOnly cancels an active mark when the editor stops accepting
// input. Undo through the live editor to restore all selections.
func (g *CompositionGuard) WatchReadOnly(st *editor.State, readOnly func() bool) {
	g.readOnlyID++
	id := g.readOnlyID
	readers.WatchBool(func() bool { return st.Composing() && readOnly() }, func(ro, _ bool) {
		if id != g.readOnlyID || !ro || !g.Active() || g.marked.buffer != st.Buffer {
			return
		}
		g.DiscardComposition(func(*editor.Buffer) {
			was := st.ReadOnly
			st.ReadOnly = false
			st.Run(editor.Undo)
			st.ReadOnly = was
			st.Refresh()
		})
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
	g.watchID++
	id := g.watchID
	g.notify = onEnd
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() {
		alive = false
		if id == g.watchID {
			g.notify = nil
		}
		handle = ui.Element{}
	})
	// Refresh can attach a new view of this buffer before cleanup of the old one.
	owner := mount.Bind(g, func(*CompositionGuard) {
		// Only release focus for the native source input this observer is watching.
		if st.Focused() {
			retireEditorHandle(handle)
		}
	})
	// A buffer replacement can happen before a posted commit or without
	// an observable composing transition. Only the current owner may retire it.
	current := func(m *editorComposition) bool {
		if !alive || id != g.watchID || owner.Owner() != g || m == nil || g.marked != m {
			return false
		}
		if st.Buffer != m.buffer {
			g.ClearComposition()
			return false
		}
		return true
	}
	var queued *editorComposition
	finish := func(m *editorComposition) {
		if current(m) {
			g.finish(m, false)
		}
	}
	end := func() {
		m := g.marked
		if !current(m) || queued == m {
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
	if m := g.marked; current(m) && m.ending {
		end()
	}
	handle.OnFocusLeave(end)
	// History and selection changes can clear a mark without blur or
	// a final composition event. Resume suspended work in that case too.
	readers.WatchFunc(st.Composing, func(marked, was bool) {
		// Only a native update that actually advanced the buffer can
		// account for a version. A same-text mark earns no undo step.
		m := g.marked
		if !current(m) {
			return
		}
		if marked {
			m.settle()
		}
		if was && !marked {
			end()
		}
	}, nil)
	mount.ObserveInput(handle, func(ev ui.InputEvent) {
		if !alive || id != g.watchID || owner.Owner() != g {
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
			if !alive || id != g.watchID || owner.Owner() != g || st.Buffer != m.buffer || !st.Focused() || st.ReadOnly {
				return
			}
		}
		if g.marked == nil || g.marked.buffer != st.Buffer {
			// Cancelling a replacement can leave its deletion group open.
			if !ui.Untrack(st.Composing) {
				st.Buffer.EndGroup()
			}
			m := &editorComposition{state: st, buffer: st.Buffer, before: st.Buffer.Snapshot()}
			m.version = m.before.Version()
			g.marked = m
			if onStart != nil {
				onStart()
			}
			if !current(m) {
				return
			}
			if st.ReadOnly || !st.Focused() {
				g.ClearComposition()
				return
			}
		}
		m := g.marked
		m.settle()
		m.reconversion = ""
		m.pending = m.buffer.Version() == m.version
		if m.pending && m.version == m.before.Version() {
			// A reconversion can leave the selection unchanged. Even a
			// named undo step in that event could belong to the host.
			text := strings.ReplaceAll(strings.ReplaceAll(ev.Text, "\r\n", "\n"), "\r", "\n")
			if a, b, ok := st.MarkedRange(); ok {
				if m.before.Slice(a, b) == text {
					m.reconversion = text
				}
			} else {
				m.reconversion = text
				for _, sel := range st.Selections() {
					if sel.End()-sel.Start() != len(text) || m.before.Slice(sel.Start(), sel.End()) != text {
						m.reconversion = ""
						break
					}
				}
			}
		}
		c.Post(func() {
			if current(m) {
				m.pending = false
				if !m.ending && !st.Composing() {
					end()
				}
			}
		})
	})
}

// WatchCode observes buffer version updates on st while suppressing notifications
// during active IME composition and deduplicating already-seen versions.
func (g *CompositionGuard) WatchCode(st *editor.State, handle ui.Element, onComposeStart func(), onChange func(buf *editor.Buffer, edited bool)) {
	if g == nil || st == nil || st.Buffer == nil {
		return
	}
	buf := st.Buffer
	var id uint64
	publish := func(edited bool) {
		if id != g.watchID || st.Buffer != buf || g.Active() {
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
	id = g.watchID
	// ClearComposition may run inside onComposeStart, before the native
	// editor accepts the mark. Wait for native confirmation in that case.
	readers.WatchFunc(func() bool {
		st.Version()
		return st.Composing()
	}, func(composing, _ bool) {
		if composing {
			return
		}
		if g.lastBuf != buf || g.lastVer != buf.Version() {
			publish(true)
		}
	}, nil)
}

func retireEditorHandle(el ui.Element) {
	if el.Valid() && ui.Untrack(el.FocusWithin) {
		el.IgnoreInput(true)
		el.IgnoreInput(false)
	}
}
