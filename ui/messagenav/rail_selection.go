package messagenav

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/messagenavcore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type railSelection struct {
	entrySelection
	source   entrySource
	navigate func(string)

	active, cursor *ui.Signal[int]
	keyboard       *ui.Signal[bool]
	focusVer       *ui.Signal[uint64]
}

func newRailSelection(core *messagenavcore.State, source entrySource, rows *ui.Signal[*entrySnapshot], o Options) *railSelection {
	return &railSelection{
		entrySelection: newEntrySelection(core, rows),
		source:         source,
		active:         ui.NewSignal(-1).OwnedWrite(),
		cursor:         ui.NewSignal(-1).OwnedWrite(),
		keyboard:       ui.NewSignal(false).OwnedWrite(),
		focusVer:       ui.NewSignal[uint64](0).OwnedWrite(),
		navigate:       o.OnNavigate,
	}
}

func (r *railSelection) fireNavigate(id string) {
	if r.navigate != nil {
		r.navigate(id)
	}
}

// Only source notifications can publish edits. Read the projection and active
// ID together so a batch that changes both reveals the new position once.
func (r *railSelection) bindSource(activeID prop.Text, winHidden ui.Reader[bool], reveal func(int, messagenavcore.ScrollCommand)) {
	if !r.source.dynamic && activeID == nil {
		r.inspect("")
		return
	}
	projection := ui.NewMemo(func() *entrySnapshot {
		v := r.source.readView()
		return snapshotView(r.rows.Peek(), &v)
	})
	type sourceSnap struct {
		rows   *entrySnapshot
		active string
	}
	readers.WatchAny(func() any {
		_ = winHidden.Get()
		return sourceSnap{
			rows:   projection.Get(),
			active: prop.ReadText(activeID),
		}
	}, func(nextRaw, _ any) {
		next := nextRaw.(sourceSnap)
		r.rows.Set(next.rows)
		cmd := r.inspect(next.active)
		reveal(r.active.Peek(), cmd)
	})
}

func (r *railSelection) inspect(activeID string) messagenavcore.ScrollCommand {
	idx, cmd := r.entrySelection.inspect(activeID)
	r.active.Set(idx)
	r.cursor.Set(r.core.Cursor)
	if r.lastSynced == "" {
		r.core.Preview = false
		r.keyboard.Set(false)
	}
	return cmd
}

func (r *railSelection) chooseCursor() {
	live := readers.UntrackValue(r.source.readView)
	full := entryCatalog(live.entries)
	if id, ok := r.core.ChooseCursor(&r.rows.Peek().items, &full, "", false, false, live.excludeReverted); ok {
		r.syncDisplayedCursor(id)
		r.cursor.Set(r.core.Cursor)
		r.fireNavigate(id)
	}
}

func (r *railSelection) click(list *entryList, id string, stepPreview func()) {
	live := readers.UntrackValue(r.source.readView)
	full := entryCatalog(live.entries)
	navID, ok := r.core.HandleRailClick(&full, id, live.excludeReverted)
	r.core.DismissedHover = encodePreviewID(id)
	r.keyboard.Set(false)
	r.focusVer.Set(r.focusVer.Peek() + 1)
	if ok {
		r.syncDisplayedCursor(navID)
		r.cursor.Set(r.core.Cursor)
	} else {
		r.syncKey()
	}
	if list.Valid() {
		list.Focus()
		list.Repaint()
	}
	stepPreview()
	if ok {
		r.fireNavigate(navID)
	}
}

func (r *railSelection) bindFocus(list *entryList, tokens ui.Reader[*theme.Tokens]) {
	// Keep native focus ring configuration and pointer-vs-keyboard suppression synced.
	type focusSnap struct {
		ver     uint64
		focused bool
		visible bool
		col     s.Color
		offBits uint32
	}
	readers.WatchAny(func() any {
		tok := tokens.Get()
		return focusSnap{
			ver:     r.focusVer.Get(),
			focused: list.Focused(),
			visible: list.FocusVisible(),
			col:     tok.Focus.Ring,
			offBits: canonicalFloat32Bits(tok.Focus.Offset),
		}
	}, func(nextRaw, _ any) {
		if !list.Valid() {
			return
		}
		next := nextRaw.(focusSnap)
		list.FocusRing(r.core.ShouldShowNativeFocusRing(next.visible)).
			FocusRingColor(next.col).
			FocusRingOffset(tokens.Peek().Focus.Offset)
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

func (r *railSelection) bindKeys(list *entryList, isDisabledNow func() bool, pointer *railPointer, stepPreview, dismiss func()) {
	restoreKeyboardFocus := func() {
		if r.core.RestoreKeyboardFocus() {
			r.focusVer.Set(r.focusVer.Peek() + 1)
		}
		list.Repaint()
	}

	list.ObserveInput(func(ev ui.InputEvent) {
		if !list.Valid() || isDisabledNow() {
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
		if !list.Valid() || isDisabledNow() {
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

	list.OnActivate(func(_ string) {
		if !list.Valid() || isDisabledNow() || !ui.Untrack(list.Focused) {
			return
		}
		restoreKeyboardFocus()
		r.chooseCursor()
	})

	r.watchKeys(list, func() {
		r.cursor.Set(r.core.Cursor)
		restoreKeyboardFocus()
		r.core.Preview = true
		r.keyboard.Set(true)
		if !isDisabledNow() {
			r.chooseCursor()
		}
		stepPreview()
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
