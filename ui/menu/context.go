package menu

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// ContextMenuOptions describes the shared menu beside an existing target. Native
// context placement follows the pointer, or the target for keyboard entry;
// there is no hover trigger or requested side. Disabled suppresses the menu
// without disabling the target's other interactions.
type ContextMenuOptions struct {
	// Label sets the accessible name of the context menu popup.
	Label prop.Text
	// Title optionally displays a header title identifying the target.
	Title prop.Text
	// Detail optionally displays secondary target copy beneath Title.
	Detail prop.Text
	// HeaderIcon optionally supplies a decorative SVG glyph beside Title.
	HeaderIcon func() *ui.SVG
	// Width sets an explicit popup width in DIP when positive; zero fits simple vertical menus to content while rich menus (with headers, descriptions, commands, or submenus) start at 280 DIP.
	Width float32
	// MaxHeight caps popup scroll height in DIP when positive; zero defaults to 360 DIP clamped to viewport.
	MaxHeight float32
	// Disabled suppresses opening the context menu without disabling the target element.
	Disabled prop.Bool
	// TrailingIconMode configures how Entry.TrailingIcon renders at rest and on highlight.
	TrailingIconMode TrailingIconMode
	// OnDismiss runs when user interaction dismisses an open context menu
	// (Escape or outside press). Programmatic open.Set(false), unavailability
	// retirement, and leaf item activation do not invoke OnDismiss.
	OnDismiss func()
	// OnAction receives the activated Entry.ID after leaf confirmation.
	OnAction func(string)
}

// ContextMenu attaches the shared action menu to target. Right click, the
// platform context-menu key, and Shift+F10 open it natively. Opening does not
// invoke an action or change host selection. Make target focusable for keyboard
// entry. The host retains open and any check signals; it owns commands and
// execution.
func ContextMenu[V ui.ListValue[MenuGroup]](target ui.Element, open *ui.Signal[bool], groups V, o ContextMenuOptions) {
	mountContextMenu(target, open, readers.SplitList[MenuGroup](groups), o)
}

func mountContextMenu(target ui.Element, open *ui.Signal[bool], source readers.List[MenuGroup], o ContextMenuOptions) {
	if open == nil {
		return
	}
	if !target.Valid() {
		ui.Watch(open.Get, func(cur, _ bool) {
			if cur {
				open.Set(false)
			}
		})
		return
	}

	c := ui.Current()
	winHidden := c.WindowHidden()
	host := observeMenuTarget(target, true)
	dirReader := mount.WatchDirection(c, target)

	unavailMemo := ui.NewMemo(func() bool {
		return !target.Valid() || prop.ReadBool(o.Disabled) || winHidden.Get() || host.disabled()
	})

	popupOpen := ui.NewSignal(false).OwnedWrite()
	alive := true
	desiredPopupOpen := false
	closedByAction := false

	setPopupOpen := func(v bool) {
		desiredPopupOpen = v
		if popupOpen.Peek() != v {
			popupOpen.Set(v)
		}
	}

	anchorAvail := func() bool {
		if !alive || !target.Valid() {
			return false
		}
		if winHidden.Peek() || readers.PeekBool(o.Disabled) {
			return false
		}
		if host.disabledSync() {
			return false
		}
		return true
	}

	retireAnchor := func() {
		if !alive {
			return
		}
		desiredPopupOpen = false
		if open.Peek() {
			open.Set(false)
		}
		setPopupOpen(false)
	}

	ui.OnCleanup(func() {
		alive = false
		if open.Peek() {
			open.Set(false)
		}
		if popupOpen.Peek() {
			popupOpen.Set(false)
		}
		target = ui.Element{}
		host.host = ui.Element{}
		host.syncProbe = ui.Element{}
	})

	catcher, ok := tryMountDisposableCatcher(target, unavailMemo)
	if !ok {
		ui.Watch(open.Get, func(cur, _ bool) {
			if cur {
				open.Set(false)
			}
		})
		return
	}

	m := ui.ContextMenuBase(catcher, popupOpen)
	buildPopupInternal(c, m, source, Options{
		Label:            o.Label,
		Title:            o.Title,
		Detail:           o.Detail,
		HeaderIcon:       o.HeaderIcon,
		Width:            o.Width,
		MaxHeight:        o.MaxHeight,
		TrailingIconMode: o.TrailingIconMode,
		OnAction:         o.OnAction,
	}, false, nil, nil, dirReader, func() {
		closedByAction = true
	}, anchorAvail, retireAnchor)

	ui.Show(func() bool {
		return alive && target.Valid() && target.FocusWithin() && !unavailMemo.Get()
	}, func() {
		openByKey := func() {
			if !anchorAvail() {
				return
			}
			if !popupOpen.Peek() {
				popupOpen.Set(true)
			}
		}
		ui.Shortcut(0, ui.KeyContextMenu, openByKey)
		ui.Shortcut(ui.Shift, ui.KeyF10, openByKey)
	})

	ui.Show(popupOpen, func() {
		overlay.WatchAnchorWith(target, overlay.WatchAnchorOptions{
			Open:     popupOpen,
			Disabled: unavailMemo,
			Discard: func() {
				if !alive {
					return
				}
				desiredPopupOpen = false
				if open.Peek() {
					open.Set(false)
				}
			},
		})
	})

	readers.WatchInt(func() int {
		bits := 0
		if open.Get() {
			bits |= 1
		}
		if unavailMemo.Get() {
			bits |= 2
		}
		return bits
	}, func(next, _ int) {
		if !alive {
			return
		}
		if next&2 != 0 {
			if open.Peek() {
				open.Set(false)
			}
			setPopupOpen(false)
			return
		}
		setPopupOpen(next&1 != 0)
	})

	ui.Watch(popupOpen.Get, func(cur, prev bool) {
		if !alive || cur == desiredPopupOpen {
			return
		}
		if cur && !prev {
			if !anchorAvail() {
				setPopupOpen(false)
				return
			}
			desiredPopupOpen = true
			if !open.Peek() {
				open.Set(true)
			}
			return
		}
		if prev && !cur {
			desiredPopupOpen = false
			wasAction := closedByAction
			closedByAction = false
			if open.Peek() {
				open.Set(false)
			}
			if !wasAction && o.OnDismiss != nil && anchorAvail() {
				o.OnDismiss()
			}
			if open.Peek() && anchorAvail() {
				setPopupOpen(true)
			}
		}
	})
}
