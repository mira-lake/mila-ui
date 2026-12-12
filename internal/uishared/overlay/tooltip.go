package overlay

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// LabelTip displays text already exposed by the anchor without adding a
// second description. Blocked also guards the end of the hover delay.
type LabelTip struct {
	Text    func() string
	Dynamic bool
	Blocked func() bool
	Style   s.Attr
}

func (t LabelTip) Mount(anchor ui.Element, hovered ui.Reader[bool]) {
	open := ui.NewSignal(false).OwnedWrite()
	dismissed := ui.NewSignal(false).OwnedWrite()
	dwell := NewHoverDwell()
	inView := anchor.InView(ui.InViewOptions{})
	hidden := ui.Current().WindowHidden()

	available := func() bool { return !hidden.Get() && inView.Get() && !t.Blocked() }
	showAfterHover := func() {
		if hovered.Peek() && !dismissed.Peek() && ui.Untrack(available) {
			open.Set(true)
		}
	}
	type state struct{ hover, focus, dismissed, available bool }
	readers.WatchSnapshot(func() state {
		hover, focus := hovered.Get(), anchor.FocusVisible()
		return state{hover, focus, dismissed.Get(), (hover || focus) && available()}
	}, func(next, _ state) {
		switch {
		case !next.available || next.dismissed:
			dwell.Reset()
			open.Set(false)
			if !next.hover && !next.focus {
				dismissed.Set(false)
			}
		case next.focus:
			dwell.Reset()
			open.Set(true)
		case !open.Peek():
			dwell.Start(HoverDelay(HoldConfirmDuration, 0), showAfterHover)
		}
	})
	dismiss := func() {
		dwell.Reset()
		dismissed.Set(true)
		open.Set(false)
	}
	anchor.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerPress {
			dismiss()
		}
	})
	anchor.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 {
			return false
		}
		switch k.Key {
		case ui.KeyEscape:
			if open.Peek() {
				dismiss()
				return true
			}
		case ui.KeySpace, ui.KeyEnter:
			dismiss()
		}
		return false
	})

	ui.Show(open, func() {
		ui.AttachTo(anchor, ui.Placement{Side: ui.SideTop, Align: s.Center, Offset: 6}, func(tip ui.Element) {
			tip.Role(ui.RoleTooltip).IgnoreInput(true).Style(t.Style)
			tip.OverlayShortcut(0, ui.KeyEscape, dismiss)
			if t.Dynamic {
				tip.Label(t.Text)
				ui.Text(t.Text)
			} else {
				text := ui.Untrack(t.Text)
				tip.Label(text)
				ui.Text(text)
			}
		})
	})
}
