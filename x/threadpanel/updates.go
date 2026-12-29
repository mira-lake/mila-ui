package threadpanel

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/panelchrome"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
)

type panelUpdates struct {
	updates panelchrome.Updates
}

// Refresh publishes direct edits to the panel's retained fields. Call Refresh
// on the UI thread.
func (p *panelUpdates) Refresh() {
	if p == nil {
		return
	}
	p.updates.Refresh()
}

func (p *panelUpdates) changes() uint64 {
	return p.updates.Changes()
}

func scrollState(slot **ui.ScrollState) *ui.ScrollState {
	return panelchrome.ScrollState(slot)
}

func fieldBool(field *bool, changed ...func()) *ui.Signal[bool] {
	return panelchrome.FieldBool(field, changed...)
}

func (p *panelUpdates) bindBool(field *bool, changed ...func()) *ui.Signal[bool] {
	if p == nil {
		return panelchrome.FieldBool(field, changed...)
	}
	return p.updates.BindBool(field, changed...)
}

func (p *panelUpdates) bindString(field *string, changed ...func()) *ui.Signal[string] {
	if p == nil {
		return panelchrome.FieldString(field, changed...)
	}
	return p.updates.BindString(field, changed...)
}

func panelFrame() ui.Element { return panelchrome.PanelFrame() }

func hoverOf(el ui.Element) *ui.Signal[bool] {
	return panelchrome.HoverOf(el)
}

func readPtr[T any](sig *ui.Signal[*T]) *T {
	return panelchrome.ReadPtr(sig)
}

func peekPtr[T any](sig *ui.Signal[*T]) *T {
	return panelchrome.PeekPtr(sig)
}

func propTextOr(t prop.Text, fallback string) prop.Text {
	return panelchrome.PropTextOr(t, fallback)
}

func propTextOrI18n(c *ui.Context, t prop.Text, key string) prop.Text {
	return panelchrome.PropTextOrI18n(c, t, key)
}

// A session outline includes independent, focusable actions on each row.
// Reserve slots in tree order so opening a dynamic branch does not move its
// children past later siblings. Tab still reaches the actions within a row.
type sessionRows []struct {
	el    ui.Element
	depth int
}

func (rows *sessionRows) reserve(count int) int {
	first := len(*rows)
	*rows = append(*rows, make(sessionRows, count)...)
	return first
}

func (rows *sessionRows) row(index int, id string, depth int, open *bool, refresh func(), expanded ...*ui.Signal[bool]) ui.Element {
	c := ui.Current()
	row := ui.Row().Key(threadPanelSafeKey("session-", id)).Role(ui.RoleTreeItem).Level(depth + 1).Focusable().TabStop(true)
	slot := &(*rows)[index]
	slot.el, slot.depth = row, depth
	ui.OnCleanup(func() {
		if index < len(*rows) && (*rows)[index].el == row {
			(*rows)[index].el = ui.Element{}
		}
	})
	if len(expanded) > 0 && expanded[0] != nil {
		row.Expanded(expanded[0])
	} else if open != nil {
		row.Expanded(*open)
	}
	row.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 {
			return false
		}
		back, forward := ui.KeyLeft, ui.KeyRight
		if mount.PeekDirection(c, row) == ui.RightToLeft {
			back, forward = forward, back
		}
		from, step := index+1, 1
		switch k.Key {
		case ui.KeyDown:
		case ui.KeyUp:
			from, step = index-1, -1
		case ui.KeyHome:
			from = 0
		case ui.KeyEnd:
			from, step = len(*rows)-1, -1
		case back:
			if open != nil && *open {
				*open = false
				refresh()
				return true
			}
			from, step = index-1, -1
		case forward:
			if open == nil {
				return true
			}
			if !*open {
				*open = true
				refresh()
				return true
			}
		default:
			return false
		}
		for i := from; i >= 0 && i < len(*rows); i += step {
			next := (*rows)[i]
			if !next.el.Valid() || k.Key == back && next.depth >= depth {
				continue
			}
			if k.Key != forward || next.depth > depth {
				next.el.Focus(ui.FocusOptions{FocusVisible: true})
			}
			break
		}
		return true
	})
	return row
}

func bindPanelClick(el ui.Element, action func()) ui.Element {
	return panelchrome.BindClick(el, action)
}

func bindPanelClickWithEnter(el ui.Element, action func()) ui.Element {
	return panelchrome.BindClickWithEnter(el, action)
}

// bindGuardedPanelAction guards a leaf button (with optional Busy state and
// operation identity) across pointer and Space presses via button.BindClick,
// rejecting cross-button secondary hijack, no-layout double-Flush disable,
// hidden windows, busy transitions, and A -> B -> A action swaps during a held press.
func bindGuardedPanelAction(el ui.Element, busy func() bool, identity func() string, action func()) ui.Element {
	if !el.Valid() || action == nil {
		return el
	}
	var opGen uint64
	readID := func() string {
		var id string
		if identity != nil {
			id = identity()
		}
		if busy != nil && busy() {
			return id + "\x00busy=1"
		}
		return id + "\x00busy=0"
	}
	readers.WatchString(readID, func(_, _ string) {
		opGen++
	})
	available := func() bool {
		ui.Flush()
		return el.Valid() && (busy == nil || !ui.Untrack(busy))
	}
	button.BindClick(el, func() func() bool {
		if !available() {
			return readers.False
		}
		gen := opGen
		snap := ui.Untrack(readID)
		return func() bool {
			return available() && opGen == gen && ui.Untrack(readID) == snap
		}
	}, func() {
		if busy != nil && ui.Untrack(busy) {
			return
		}
		action()
	})
	return el
}

func focusWhenMounted(el ui.Element) {
	panelchrome.FocusWhenMounted(el)
}

// A nonempty search has its own Escape-to-clear shortcut. Only an empty,
// committed input can dismiss its containing search strip.
func onEmptySearchEscape(ed *ui.TextInputElement, query *ui.Signal[string], closeSearch func()) {
	ed.OnTextKey(func(k ui.TextKey) bool {
		if k.Key != ui.KeyEscape || k.Mods != 0 || query.Peek() != "" || ui.Untrack(ed.Composing) {
			return false
		}
		closeSearch()
		return true
	})
}
