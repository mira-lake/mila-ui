package messagenav

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/messagenavcore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type railList = ui.ListElement[Entry, entryRowKey]

// The native list writes key on selection. Remember the last key written by
// inspection or a click so a programmatic change never navigates a second time.
type railSelection struct {
	core     *messagenavcore.State
	rows     *ui.Signal[*railSnapshot]
	source   railViewSource
	navigate func(string)

	active, cursor *ui.Signal[int]
	key            *ui.Signal[entryRowKey]
	lastSynced     entryRowKey
	keyboard       *ui.Signal[bool]
	focusVer       *ui.Signal[uint64]
}

func newRailSelection(core *messagenavcore.State, source railViewSource, rows *ui.Signal[*railSnapshot], o Options) *railSelection {
	return &railSelection{
		core:     core,
		rows:     rows,
		source:   source,
		active:   ui.NewSignal(-1).OwnedWrite(),
		cursor:   ui.NewSignal(-1).OwnedWrite(),
		key:      ui.NewSignal(entryRowKey{}).OwnedWrite(),
		keyboard: ui.NewSignal(false).OwnedWrite(),
		focusVer: ui.NewSignal[uint64](0).OwnedWrite(),
		navigate: func(id string) {
			fn := o.OnNavigate
			if o.OnNavigateFunc != nil {
				fn = ui.Untrack(o.OnNavigateFunc)
			}
			if fn != nil {
				fn(id)
			}
		},
	}
}

// Only source notifications can publish edits. Read the projection and active
// ID together so a batch that changes both reveals the new position once.
func (r *railSelection) bindSource(readActiveID func() string, activeDyn bool, reveal func(int, messagenavcore.ScrollCommand)) {
	if !r.source.dynamic && !activeDyn {
		r.inspect(ui.Untrack(readActiveID))
		return
	}
	projection := ui.NewMemo(func() *railSnapshot {
		v := r.source.readView()
		if current := r.rows.Peek(); current.matches(v) {
			return current
		}
		return snapshotRail(v)
	})
	type inspection struct {
		rows   *railSnapshot
		active string
	}
	// The first apply can be deferred until an Async source arrives.
	readers.WatchSnapshot(func() inspection {
		return inspection{projection.Get(), readActiveID()}
	}, func(next, _ inspection) {
		r.rows.Set(next.rows)
		cmd := r.inspect(next.active)
		reveal(r.active.Peek(), cmd)
	})
}

func (r *railSelection) setKey(key entryRowKey) {
	r.lastSynced = key
	r.key.Set(key)
}

func (r *railSelection) cursorKey() entryRowKey {
	i := r.core.Cursor
	items := r.rows.Peek().items
	if i < 0 || i >= len(items) {
		return entryRowKey{}
	}
	return makeRowKey(items[i].ID)
}

func (r *railSelection) inspect(activeID string) messagenavcore.ScrollCommand {
	rows := r.rows.Peek()
	// Seed Inspect's lookup for a new location. For the same ID it needs the
	// previous index to distinguish a newly loaded page from manual scrolling.
	if activeID != "" && activeID != r.core.Revealed {
		if idx, ok := rows.byID[activeID]; ok {
			r.core.RevealedIndex = idx
		}
	}
	idx, cmd := r.core.Inspect(&rows.items, activeID)
	r.active.Set(idx)
	r.cursor.Set(r.core.Cursor)
	key := r.cursorKey()
	r.setKey(key)
	if !key.valid {
		r.core.Preview = false
		r.keyboard.Set(false)
	}
	return cmd
}

// Live validation reports a position in the host's current order. The native
// list and repeated activation must use the published order until it changes.
func (r *railSelection) syncDisplayedCursor(id string) {
	r.core.Cursor, _ = r.rows.Peek().lookup(id)
	r.cursor.Set(r.core.Cursor)
}

func (r *railSelection) chooseCursor() {
	live := ui.Untrack(r.source.readView)
	full := entryCatalog(live.entries)
	if id, ok := r.core.ChooseCursor(&r.rows.Peek().items, &full, "", false, false, live.excludeReverted); ok {
		r.syncDisplayedCursor(id)
		r.navigate(id)
	}
}

func (r *railSelection) click(list *railList, id string, stepPreview func()) {
	live := ui.Untrack(r.source.readView)
	full := entryCatalog(live.entries)
	navID, ok := r.core.HandleRailClick(&full, id, live.excludeReverted)
	r.core.DismissedHover = encodePreviewID(id)
	r.keyboard.Set(false)
	r.focusVer.Set(r.focusVer.Peek() + 1)
	if ok {
		r.syncDisplayedCursor(navID)
	}
	if key := r.cursorKey(); key.valid {
		r.setKey(key)
	}
	if list.Valid() {
		list.Focus()
		list.Repaint()
	}
	stepPreview()
	if ok {
		r.navigate(navID)
	}
}

func (r *railSelection) bindFocus(list *railList, tokens ui.Reader[*theme.Tokens]) {
	// Keep native focus ring configuration and pointer-vs-keyboard suppression synced.
	type focusRingSnap struct {
		ver     uint64
		focused bool
		visible bool
		ringCol s.Color
		ringOff float32
	}
	readers.WatchSnapshot(func() focusRingSnap {
		tok := tokens.Get()
		return focusRingSnap{
			ver:     r.focusVer.Get(),
			focused: list.Focused(),
			visible: list.FocusVisible(),
			ringCol: tok.Focus.Ring,
			ringOff: tok.Focus.Offset,
		}
	}, func(next, _ focusRingSnap) {
		if !list.Valid() {
			return
		}
		list.FocusRing(r.core.ShouldShowNativeFocusRing(next.visible)).
			FocusRingColor(next.ringCol).
			FocusRingOffset(next.ringOff)
		list.Repaint()
	})

	// Fallback focus ring when keyboard navigation occurs on an already
	// pointer-focused list without native FocusVisible re-triggering.
	list.DrawOver(func(p *ui.Painter, rect ui.Rect) {
		focused := ui.Untrack(list.Focused)
		visible := ui.Untrack(list.FocusVisible)
		if r.core.ShouldApplyKeyboardFocusRing(focused, visible) {
			tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
			tok.PaintFocusRing(p, rect, 0, false)
		}
	})
}

func (r *railSelection) bindKeys(list *railList, probe *disabledProbe, pointer *railPointer, stepPreview, dismiss func()) {
	restoreKeyboardFocus := func() {
		if r.core.RestoreKeyboardFocus() {
			r.focusVer.Set(r.focusVer.Peek() + 1)
		}
		list.Repaint()
	}

	list.ObserveInput(func(ev ui.InputEvent) {
		if !list.Valid() || probe.DisabledNow() {
			return
		}
		if ev.Kind == ui.InputKeyDown {
			switch ev.Key {
			case ui.KeyUp, ui.KeyDown, ui.KeyHome, ui.KeyEnd, ui.KeyPageUp, ui.KeyPageDown, ui.KeyEnter, ui.KeySpace:
				restoreKeyboardFocus()
			}
		}
	})

	list.OnKey(func(ev ui.KeyEvent) bool {
		if !list.Valid() || probe.DisabledNow() {
			return false
		}
		if ev.Mods == 0 && ev.Key == ui.KeyEscape {
			hoveredTok := ""
			if hk := pointer.hovered; hk.valid {
				hoveredTok = encodePreviewID(hk.id)
			}
			r.core.DismissRailPreview(hoveredTok)
			r.keyboard.Set(false)
			stepPreview()
			if dismiss != nil {
				dismiss()
			}
			return true
		}
		return false
	})

	list.OnActivate(func(_ Entry) {
		if !list.Valid() || probe.DisabledNow() || !ui.Untrack(list.Focused) {
			return
		}
		restoreKeyboardFocus()
		r.chooseCursor()
	})

	// React to native keyboard and typeahead selection updates.
	readers.WatchSnapshot(r.key.Get, func(next, _ entryRowKey) {
		if !list.Valid() || next == r.lastSynced {
			return
		}
		r.lastSynced = next
		if pointer.pressedBy != 0 || !next.valid {
			return
		}
		if idx, ok := r.rows.Peek().byID[next.id]; ok {
			r.core.Cursor = idx
			r.core.Inspected = next.id
			r.cursor.Set(idx)
			restoreKeyboardFocus()
			r.core.Preview = true
			r.keyboard.Set(true)
			if !probe.DisabledNow() {
				r.chooseCursor()
			}
			stepPreview()
		}
	})

	ui.Watch(list.Focused, func(focused, _ bool) {
		if !list.Valid() {
			return
		}
		r.core.SyncListFocus(focused)
		if !focused {
			r.keyboard.Set(false)
			r.focusVer.Set(r.focusVer.Peek() + 1)
			stepPreview()
		}
	})
}
