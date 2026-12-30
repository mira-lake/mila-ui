package pathpicker

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
)

// A system click count describes presses. Require the first click to have
// actually selected this mounted row, and consume the pair only on release.
func bindBrowserRow(h *binding, rowKey string, btn ui.Element, pressed *ui.Signal[bool], peekItem func() (rankedItem, bool), act rowActions, rowDisabled ui.Reader[bool]) {
	var selected, pair, wasDir bool
	var selectedPath string
	readers.WatchBool(rowDisabled.Get, func(dis, _ bool) {
		if dis {
			selected = false
			pair = false
		}
	})
	btn.OnPointer(func(ev ui.PointerEvent) {
		if rowDisabled.Peek() {
			pair = false
			selected = false
			return
		}
		switch ev.Kind {
		case ui.PointerPress:
			pair = ev.Button == 0 && ev.Clicks == 2 && selected
			selected = false
		case ui.PointerCancel:
			pair = false
		}
	})
	h.activation(btn, pressed, rowDisabled, captureEntry(peekItem), func(clicks int) {
		if rowDisabled.Peek() {
			pair = false
			return
		}
		item, ok := peekItem()
		if !ok || !item.Selectable {
			pair = false
			return
		}
		twice := pair && clicks == 2 && wasDir == item.Entry.IsDir && selectedPath == item.Entry.Path && h.state.activeRowPath == item.Entry.Path
		pair = false
		if act.available != nil && !act.available() {
			return
		}
		switch {
		case !twice:
			selected = clicks == 1
			selectedPath, wasDir = item.Entry.Path, item.Entry.IsDir
			act.onSelect(item, rowKey)
		case item.Entry.IsDir:
			act.onDrill(item)
		default:
			act.onConfirm(item)
		}
	})
}

func renderBrowserActions(h *binding, curItem func() rankedItem, peekItem func() (rankedItem, bool), active, hover ui.Reader[bool], act rowActions) {
	c := h.c
	tokens := h.gate.tokens
	// Reserve the same space on every row. Neither hover nor selecting a
	// folder can then move a different action underneath the next press.
	if h.opts.OnToggleFavorite != nil {
		fav := ui.NewMemo(func() bool { return curItem().Favorite })
		star := renderFavoriteButton(h, curItem, peekItem, act, fav).Style(
			s.Size(button.Small.Height()),
		)
		hide := func() bool { return !fav.Get() && !active.Get() && !hover.Get() }
		star.Style(s.When(hide, s.Opacity(0))).IgnoreInput(hide).AccessHidden(hide)
	}
	tip := i18n.Live(c, "pathPickerOpenFolder")
	label := func() string {
		if name := curItem().Entry.Name; name != "" {
			return tip() + " " + name
		}
		return tip()
	}
	drill := button.Button(label, button.Options{
		Icon:  func() *ui.SVG { return forwardChevron(h.gate.dir.Get()) },
		Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true, NoTabStop: true},
	}).Style(s.Dynamic(func() s.Attr {
		if active.Get() {
			tok := tokens.Get()
			return s.Of(s.Background(tok.Accent.Blue.Surface), s.TextColor(tok.Accent.Blue.Text))
		}
		return s.Attr{}
	})).Tooltip(tip).KeepFocus()
	h.bindDrill(drill, ui.Untrack(curItem).Entry.Path, peekItem, act)
}

func (h *binding) bindDrill(drill ui.Element, path string, peekItem func() (rankedItem, bool), act rowActions) {
	// A drag starting on the arrow still belongs to the scrolling list.
	visible := drill.InView(ui.InViewOptions{})
	blocked := mount.GuardPassiveRelease(drill, captureEntry(peekItem))
	run := h.drillClicks.Guard(drill, path, func() bool {
		if act.available != nil && !act.available() {
			return false
		}
		if item, ok := peekItem(); ok && act.onDrill != nil {
			act.onDrill(item)
			h.commit()
			return true
		}
		return false
	})
	drill.OnClick(func() {
		if !blocked() && visible.Peek() && h.editable() {
			run()
		}
	})
}
