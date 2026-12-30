package markdown

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
)

// mountedFind connects one reader's field and viewport to the retained index.
// The field belongs to the current bar, never to State.
type mountedFind struct {
	st             *State
	c              *ui.Context
	isCurrentOwner func() bool
	enabled        ui.Reader[bool]
	enabledNow     func() bool
	canFocus       func() bool
	dir            ui.Reader[ui.Direction]
	viewport       func() (ui.Element, float32)

	escape       mount.EscapePress
	bar          ui.Element
	field        *ui.TextInputElement
	resetPending bool
	complete     bool
}

func (f *mountedFind) paintActive() bool {
	return f.st.findOpenSignal().Peek() && f.enabled.Peek() && f.isCurrentOwner()
}

func (f *mountedFind) active() bool {
	return f.st.findOpenSignal().Peek() && f.enabledNow()
}

func (f *mountedFind) barKey() uint64 {
	if !f.enabled.Get() || !f.st.FindOpen() || !f.isCurrentOwner() {
		return 0
	}
	return max(1, f.st.findSessionSignal().Get())
}

func (f *mountedFind) collapseSelection() {
	if f.field != nil && f.field.Valid() {
		f.field.SetTextSelection(0, 0)
	}
}

func (f *mountedFind) close(restoreFocus bool) {
	if !f.isCurrentOwner() || !f.st.findOpenSignal().Peek() {
		return
	}
	f.collapseSelection()
	f.st.SetFindOpen(false)
	if v := f.st.viewSignal().Peek(); v != nil && restoreFocus && f.canFocus() {
		readerFocusTarget(v.Element).Focus(ui.FocusOptions{PreventScroll: true})
	}
}

func (f *mountedFind) toggle() {
	if f.st.findOpenSignal().Peek() {
		f.close(true)
	} else if f.enabledNow() {
		f.st.SetFindOpen(true)
	}
}

func (f *mountedFind) handleKey(c *ui.Context, k ui.KeyEvent) bool {
	switch {
	case k.Key == ui.KeyF && k.Mods == ui.Cmd:
		if !f.enabledNow() {
			return false
		}
		field := f.field
		inField := field != nil && field.Valid() && ui.Untrack(field.Focused)
		if !inField && c.FocusTakesText() {
			return false
		}
		if !f.st.findOpenSignal().Peek() {
			f.st.SetFindOpen(true)
		} else if field != nil && field.Valid() {
			field.Focus()
			field.SetTextSelection(0, len([]rune(f.st.findQuerySignal().Peek())))
		}
		return true
	case k.Key == ui.KeyEscape && k.Mods == 0 && f.st.findOpenSignal().Peek() && f.enabledNow():
		if k.Repeat || f.field != nil && f.field.Valid() && ui.Untrack(f.field.Composing) {
			return true
		}
		f.escape.Take()
		f.close(true)
		return true
	}
	return false
}

func (f *mountedFind) cancelPreedit(c *ui.Context) {
	field := f.field
	session := f.st.findSessionSignal().Peek()
	field.InputMethod(false)
	resume := func() {
		if field.Valid() && f.field == field && f.paintActive() && f.st.findSessionSignal().Peek() == session {
			field.InputMethod(true)
		}
	}
	// A second source update disposes tasks owned by the source watch.
	// Register from the window queue so it cannot strand the field.
	c.Post(func() {
		if !field.Valid() || f.field != field {
			return
		}
		// The platform samples input methods after layout. Leave them off
		// for a full frame so it also discards the old document's preedit.
		field.Repaint()
		overlay.AfterLayout(c, func() { c.Post(resume) })
	})
}

func (f *mountedFind) sourceChanged(c *ui.Context, replaced bool) {
	if replaced && f.field != nil && f.field.Valid() {
		if ui.Untrack(f.field.Composing) {
			f.cancelPreedit(c)
		} else {
			f.field.SetTextSelection(0, 0)
		}
	}
	idx := &f.st.find
	idx.notesDoc, idx.notesSource, idx.notesMap = nil, "", nil
	idx.srcLineDoc, idx.srcLineSource, idx.srcLineStarts = nil, "", nil
	if replaced {
		idx.byLine = nil
		idx.lastScrolled = findScrollKey{}
	}

	f.st.find.hasScrolled = false
	if f.st.findOpenSignal().Peek() {
		f.resetPending = true
		f.schedule()
	}
}

// Block registration, removal and in-place source edits share one refresh
// after the native view has updated. A replacement invalidates the old post.
func (f *mountedFind) schedule() {
	index := &f.st.find
	if index.dirtyPost || !f.isCurrentOwner() {
		return
	}
	index.postGen++
	gen := index.postGen
	index.dirtyPost = true
	f.c.Post(func() {
		if gen != index.postGen {
			return
		}
		index.dirtyPost = false
		rev := index.revSignal()
		rev.Set(rev.Peek() + 1)
	})
}

func (f *mountedFind) watch(deactivate func()) {
	// Watch compares the whole value. A close or block change matters even
	// when the query itself stays the same.
	type inputs struct {
		enabled, open bool
		query         string
		revision      uint64
	}
	st := f.st
	rev := st.find.revSignal()
	readers.WatchAny(func() any {
		return inputs{f.enabled.Get(), st.FindOpen(), st.FindQuery(), rev.Get()}
	}, func(nextRaw, prevRaw any) {
		next := nextRaw.(inputs)
		old, _ := prevRaw.(inputs)
		if next.open && !next.enabled {
			deactivate()
			return
		}
		if !next.open || !f.enabledNow() {
			if (old.open || st.findCountSignal().Peek() != 0) && f.isCurrentOwner() {
				f.clearResults()
			}
			return
		}
		reset := !old.open
		if next.revision != old.revision && f.resetPending {
			f.resetPending = false
			reset = true
		}
		f.update(reset, 0)
	})
}

func (f *mountedFind) clearResults() {
	st := f.st
	f.resetPending = false
	f.complete = false
	st.find.lastQuery = ""
	st.find.matches = nil
	clear(st.find.matchesByEntry)
	clear(st.find.overlayEntries)
	st.find.overlayEntries = st.find.overlayEntries[:0]
	f.publish(0)
}

func (f *mountedFind) move(delta int) {
	if f.active() {
		f.st.find.hasScrolled = false
		f.update(false, delta)
	}
}

// A refresh clamps an ordinal after block removal. Navigation wraps from
// the first match if the previous ordinal no longer belongs to the query.
func (f *mountedFind) update(reset bool, delta int) {
	st := f.st
	query := st.findQuerySignal().Peek()
	if query == "" {
		if len(st.find.matches) > 0 || st.findCountSignal().Peek() != 0 {
			f.clearResults()
		}
		return
	}
	// Navigation can reuse a fully revealed document. A source edit may
	// change text in place before the pending block refresh is delivered.
	index := &st.find
	entries, matches := index.sorted, index.matches
	refresh := delta == 0 || !f.complete || query != index.lastQuery || index.dirtyPost || index.entriesDirty
	if refresh {
		index.refreshEntries(st.Native.Theme)
		entries, matches = index.commitMatches(query)
		f.complete = ui.Untrack(func() bool { return st.Revealed() })
	}
	total := len(matches)
	current := st.findCurrentSignal().Peek()
	if reset || query != st.find.lastQuery || current < 1 || (delta != 0 && current > total) {
		current = 1
	}
	current = min(current, total)
	if delta != 0 && total > 0 {
		current = (current-1+delta%total+total)%total + 1
	}
	st.find.lastQuery = query
	if !refresh && total > 0 {
		old := st.findCurrentSignal().Peek()
		for _, n := range []int{old, current} {
			if n > 0 && n <= total {
				entries[matches[n-1].entryIdx].el.Repaint()
			}
		}
		st.findCurrentSignal().Set(current)
		f.positionMatch(current, true)
		if len(index.overlayEntries) > 0 {
			if v := st.viewSignal().Peek(); v != nil {
				v.Element.Repaint()
			}
		}
		return
	}
	f.publish(current)
}

func (f *mountedFind) publish(current int) {
	st := f.st
	st.findCountSignal().Set(len(st.find.matches))
	st.findCurrentSignal().Set(current)
	if current > 0 {
		f.positionMatch(current, true)
	} else {
		st.find.hasScrolled = false
	}
	if v := st.viewSignal().Peek(); v != nil {
		st.find.repaintEntries(v.Element)
	}
}

func (f *mountedFind) positionMatch(ordinal int, retry bool) {
	st := f.st
	index := &st.find
	if ordinal < 1 || ordinal > len(index.matches) {
		return
	}
	m := index.matches[ordinal-1]
	if m.entryIdx >= len(index.sorted) {
		return
	}
	e := index.sorted[m.entryIdx]
	if !e.el.Valid() {
		return
	}
	query := index.lastQuery
	key := findScrollKey{query: query, ordinal: ordinal, entryID: e.id, byteStart: m.byteStart}
	if st.find.hasScrolled && st.find.lastScrolled == key {
		return
	}
	v := st.viewSignal().Peek()
	if v == nil || !v.Element.Valid() {
		return
	}
	viewport, height := f.viewport()
	height = uimath.FiniteNonNegative(height)
	if height <= 0 || !viewport.Valid() {
		return
	}
	vpH := viewport.Bounds().H
	if vpH <= 0 {
		vpH = height
	}
	topY, matchH, ok := st.find.matchTopY(e, m, v.Element.Bounds().Y, st.Native.Theme, f.dir.Peek() == ui.RightToLeft, st.wrapSignal().Peek())
	if !ok {
		if retry {
			// The native block may have registered before its first layout.
			// Manual input and newer navigation invalidate this single retry.
			rev, session, post := st.anchorRev, st.find.sessionGen, st.find.postGen
			overlay.AfterLayout(f.c, func() {
				if f.paintActive() && st.anchorRev == rev && st.find.sessionGen == session && st.find.postGen == post &&
					st.findQuerySignal().Peek() == query && st.findCurrentSignal().Peek() == ordinal {
					f.positionMatch(ordinal, false)
				}
			})
		}
		return
	}
	st.stopHeadingJump()
	st.clearPendingAnchor()
	scroll := st.Scroll()
	curY := ui.Untrack(scroll.Y)
	st.find.lastScrolled = key
	st.find.hasScrolled = true
	if topY >= curY+8 && topY+matchH <= curY+vpH-8 {
		return
	}
	targetY := max(0, min(ui.Untrack(scroll.MaxY), topY-vpH*0.3))
	scroll.ScrollTo(ui.Untrack(scroll.X), targetY)
}
