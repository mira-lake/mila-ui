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
	var (
		initialized bool
		lastRows    *entrySnapshot
		lastActive  string
	)
	ui.Effect(func() {
		_ = winHidden.Get()
		nextRows := projection.Get()
		nextActive := prop.ReadText(activeID)
		if initialized && nextRows == lastRows && nextActive == lastActive {
			return
		}
		readers.Untrack(func() {
			r.rows.Set(nextRows)
			cmd := r.inspect(nextActive)
			reveal(r.active.Peek(), cmd)
		})
		lastRows, lastActive, initialized = nextRows, nextActive, true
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
	var (
		initialized bool
		lastVer     uint64
		lastFocused bool
		lastVisible bool
		lastCol     s.Color
		lastOff     float32
	)
	ui.Effect(func() {
		tok := tokens.Get()
		ver := r.focusVer.Get()
		focused := list.Focused()
		visible := list.FocusVisible()
		ringCol := tok.Focus.Ring
		ringOff := tok.Focus.Offset
		if initialized && ver == lastVer && focused == lastFocused && visible == lastVisible && ringCol == lastCol && ringOff == lastOff {
			return
		}
		lastVer, lastFocused, lastVisible, lastCol, lastOff, initialized = ver, focused, visible, ringCol, ringOff, true
		readers.Untrack(func() {
			if !list.Valid() {
				return
			}
			list.FocusRing(r.core.ShouldShowNativeFocusRing(visible)).
				FocusRingColor(ringCol).
				FocusRingOffset(ringOff)
			list.Repaint()
		})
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
