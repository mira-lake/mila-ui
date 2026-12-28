package overlay

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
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

// Mount attaches hover and focus-visible tooltip presentation to anchor without
// adding a second accessible description.
func (t LabelTip) Mount(anchor ui.Element, hovered ui.Reader[bool]) {
	if !anchor.Valid() || readers.IsNil(hovered) || t.Text == nil {
		return
	}
	open := ui.NewSignal(false).OwnedWrite()
	dismissed := ui.NewSignal(false).OwnedWrite()
	dwell := NewHoverDwell()
	c := ui.Current()
	gate := TrackAvailability(anchor, nil, nil)
	available := func() bool { return gate.Get().CanAct() && (t.Blocked == nil || !t.Blocked()) && t.Text() != "" }
	showAfterHover := func() {
		if hovered.Peek() && !dismissed.Peek() && ui.Untrack(available) {
			open.Set(true)
		}
	}
	readers.WatchInt(func() int {
		hover, focus := hovered.Get(), anchor.FocusVisible()
		dis := dismissed.Get()
		avail := (hover || focus) && available()
		bits := 0
		if hover {
			bits |= 1
		}
		if focus {
			bits |= 2
		}
		if dis {
			bits |= 4
		}
		if avail {
			bits |= 8
		}
		return bits
	}, func(next, _ int) {
		hover := next&1 != 0
		focus := next&2 != 0
		dis := next&4 != 0
		avail := next&8 != 0
		switch {
		case !avail || dis:
			dwell.Reset()
			open.Set(false)
			if !hover && !focus {
				dismissed.Set(false)
			}
		case focus:
			dwell.Reset()
			open.Set(true)
		case !open.Peek():
			dwell.StartOn(anchor, HoverDelay(defaultTooltipDelay, 0), showAfterHover)
		}
	})
	dismiss := func() {
		dwell.Reset()
		dismissed.Set(true)
		open.Set(false)
	}
	mount.ObserveInput(anchor, func(ev ui.InputEvent) {
		if ev.Kind == ui.InputPointerDown {
			dismiss()
		}
	})
	RegisterKey(c, anchor, func(k ui.KeyEvent) bool {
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
