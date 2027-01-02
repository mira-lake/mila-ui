package menu

import (
	s "github.com/egoist/mygo/style"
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
	// Width sets an explicit popup width in DIP when positive and finite. Other values fit simple vertical menus to content while rich menus (with headers, descriptions, commands, or submenus) start at 280 DIP.
	Width float32
	// MaxHeight caps popup scroll height in DIP when positive and finite. Other values default to 360 DIP clamped to viewport.
	MaxHeight float32
	// Disabled suppresses opening the context menu without disabling the target element.
	Disabled prop.Bool
	// TrailingIconMode configures how Entry.TrailingIcon renders at rest and on highlight.
	TrailingIconMode TrailingIconMode
	// OnDismiss runs when user interaction dismisses an open context menu
	// (Escape, Tab or outside press). Programmatic open.Set(false), unavailability
	// retirement, and leaf item activation do not invoke OnDismiss.
	OnDismiss func()
	// OnAction receives the activated Entry.ID after leaf confirmation.
	OnAction func(string)
}

// ContextMenu attaches the shared action menu to target and its descendants.
// A secondary click opens at the pointer. The context-menu key and Shift+F10
// open at the leading edge of target when it or a descendant has focus.
// The enabled binding takes precedence over native context menus in the region.
// Opening preserves host selection. The host owns open, check signals and actions.
// The target must accept children. Wrap a text leaf in a container to attach a menu.
func ContextMenu[V ui.ListValue[MenuGroup]](target ui.Element, open *ui.Signal[bool], groups V, o ContextMenuOptions) {
	mountContextMenu(target, open, readers.SplitList[MenuGroup](groups), o)
}

func rejectOpen(open *ui.Signal[bool]) {
	ui.Watch(open.Get, func(cur, _ bool) {
		if cur {
			open.Set(false)
		}
	})
}

func mountContextMenu(target ui.Element, open *ui.Signal[bool], source readers.List[MenuGroup], o ContextMenuOptions) {
	if open == nil {
		return
	}
	if !target.Valid() {
		rejectOpen(open)
		return
	}

	c := ui.Current()
	winHidden := c.WindowHidden()
	host := observeMenuTarget(target, false)
	dirReader := mount.WatchDirection(c, target)

	unavailMemo := ui.NewMemo(func() bool {
		return !target.Valid() || prop.ReadBool(o.Disabled) || winHidden.Get() || host.disabled()
	})

	state := newPopupState(open, nil)
	popupOpen := state.popup
	anchorAvail := func() bool {
		if !state.alive || !target.Valid() {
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

	retireAnchor := func() { state.retire() }

	ui.OnCleanup(func() {
		state.close()
		target = ui.Element{}
		host.host = ui.Element{}
		host.syncProbe = ui.Element{}
	})

	catcher, ok := tryMountDisposableCatcher(target, unavailMemo)
	if !ok {
		rejectOpen(open)
		return
	}

	pointer := ui.ContextMenuBase(catcher, popupOpen)
	drag := overlay.BindMenuDrag(catcher, false)
	byKey := ui.NewSignal(false).OwnedWrite()
	// A right click can follow a synchronous reopen from OnDismiss. The
	// menu is then already open, but its source has changed.
	catcher.OnMenuPress(func(ui.Point) { byKey.Set(false) })
	opts := Options{
		Label:            o.Label,
		Title:            o.Title,
		Detail:           o.Detail,
		HeaderIcon:       o.HeaderIcon,
		Width:            o.Width,
		MaxHeight:        o.MaxHeight,
		TrailingIconMode: o.TrailingIconMode,
		OnAction:         o.OnAction,
	}

	var escape mount.EscapePress
	bindContextKeys(target, anchorAvail, popupOpen, byKey, &escape)

	ui.Show(popupOpen, func() {
		// Dispose the old layer and return its focus before the new layer
		// records the element to return to.
		ui.Watch(byKey.Get, func(keyboard, _ bool) {
			parts := pointer
			if keyboard {
				parts = keyboardContextMenu(target, catcher, popupOpen, dirReader, retireAnchor)
				if parts == nil {
					return
				}
			}
			buildPopupInternal(c, parts, source, opts, popupNavigation{escape: &escape, focusFirst: keyboard, drag: drag, setBeforeClose: state.setBeforeClose}, nil, dirReader, func() { state.actionClose() }, anchorAvail, retireAnchor)
		})

		overlay.WatchAnchorWith(target, overlay.WatchAnchorOptions{
			Open:     popupOpen,
			Disabled: unavailMemo,
			Discard:  func() { state.discard() },
		})
	})

	state.watch(unavailMemo, byKey, anchorAvail, o.OnDismiss)
}

// Route context keys along the focus chain so the nearest enabled
// binding wins, independent of mounting order. Native context menus
// still receive unclaimed keys after bubbling.
func bindContextKeys(target ui.Element, available func() bool, open, byKey *ui.Signal[bool], escape *mount.EscapePress) {
	c := ui.Current()
	// A pointer opening can return focus outside the context target.
	ui.Watch(open.Get, func(shown, wasShown bool) {
		if shown {
			*escape = mount.EscapePress{}
			return
		}
		if !wasShown {
			return
		}
		var remove func()
		remove = overlay.RegisterKey(c, c.Root(), func(k ui.KeyEvent) bool {
			if k.Key == ui.KeyEnter && !k.Repeat {
				remove()
			}
			return mount.RepeatEnter(k)
		})
	})
	overlay.RegisterKey(c, target, func(k ui.KeyEvent) bool {
		if escape.Handle(k) {
			return true
		}
		if !(k.Key == ui.KeyContextMenu && k.Mods == 0 || k.Key == ui.KeyF10 && k.Mods == ui.Shift) || !available() {
			return false
		}
		if !open.Peek() {
			byKey.Set(true)
			open.Set(true)
		}
		return true
	})
}

// The pointer catcher is a child of the host, so key events on the host
// never reach its ContextMenuBase. Anchor the same menu to an inert point
// at the host's leading edge, using the native context-key vertical inset.
// Leave focus on the invoking control until the popup saves its return path.
func keyboardContextMenu(target, catcher ui.Element, open *ui.Signal[bool], dir ui.Reader[ui.Direction], retire func()) *ui.MenuParts {
	size := ui.Current().Size()
	point := ui.NewSignal(ui.Point{}).OwnedWrite()
	update := func() {
		r := target.Bounds()
		rtl := dir.Peek() == ui.RightToLeft
		x := r.X
		if rtl {
			x += r.W
		}
		// MenuBase flips above or below its anchor. Keep the anchor itself
		// inside the window even when a tall target is partly scrolled out.
		height := size.Peek().Height
		margin := min(float32(menuEdgeMargin), height/2)
		y := min(max(r.Y+min(r.H, 32), margin), height-margin)
		start, top, ok := catcher.WindowToLocal(x, y)
		if !ok || r.W <= 0 || r.H <= 0 {
			retire()
			return
		}
		// WindowToLocal measures from the left, including in RTL layouts.
		if rtl {
			start = catcher.LayoutBounds().W - start
		}
		point.Set(ui.Point{X: start, Y: top})
	}
	update()
	if !open.Peek() {
		return nil
	}
	ui.AfterFrame(update)
	var anchor ui.Element
	catcher.Children(func() {
		anchor = ui.Box().Style(s.Position(s.Absolute), s.Size(0, 0),
			s.InsetStart(func() float32 { return point.Get().X }), s.Top(func() float32 { return point.Get().Y })).
			IgnoreInput(true).AccessHidden(true).TabStop(false)
	})
	ui.OnCleanup(anchor.Remove)
	return anchor.MenuBase(open)
}
