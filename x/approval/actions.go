package approval

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func mountActions(group ui.Element, o *Options, readOnly, expanded func() bool, ime *imeTracker) {
	actions := o.Actions
	// Reserve existing button keys before assigning any trigger or item keys.
	seen := make(keyutil.Occurrences, len(actions))
	keys := make([]string, len(actions))
	for i, act := range actions {
		keys[i] = decisionKey(seen, act.Key, i)
	}
	for i, act := range actions {
		guard := decisionGuard{ime: ime, confirm: o.OnConfirmKey, expanded: expanded}
		if act.OnClick != nil && (act.Disabled != nil || o.ReadOnly != nil) {
			restricted := approvalRestriction(act.Disabled)
			guard.disabled = func() bool { return readOnly() || restricted() }
		}
		guard.mount(group, act, keys[i], seen)
	}
}

func decisionKey(seen keyutil.Occurrences, key string, index int) string {
	raw := key
	if raw == "" {
		raw = "idx-" + strconv.Itoa(index)
	}
	occ := seen.Next(raw)
	if occ.Index == 0 && isExplicitActionKey(key) {
		return key
	}
	return occ.Label("act-")
}

func isExplicitActionKey(key string) bool {
	if key == "" || len(key) > 128 {
		return false
	}
	if len(key) >= 6 && key[:6] == "act-h-" {
		return false
	}
	for i := range len(key) {
		if key[i] <= 0x20 || key[i] >= 0x7f {
			return false
		}
	}
	return true
}

type decisionGuard struct {
	ime                *imeTracker
	confirm            func(ui.KeyEvent) bool
	expanded, disabled func() bool
}

func (g decisionGuard) enabled(keyboard bool) bool {
	return !g.ime.blocked(keyboard) && g.ime.owner == nil && (g.disabled == nil || !ui.Untrack(g.disabled))
}

func (g decisionGuard) mount(group ui.Element, act Action, key string, seen keyutil.Occurrences) {
	variant := button.Neutral
	if act.Primary {
		variant = button.Primary
	} else if act.Danger {
		variant = button.Danger
	}
	face := button.Options{Style: button.Style{Variant: variant, Size: button.Small}}
	var b ui.Element
	var parts *ui.MenuParts
	var panel ui.Element
	if len(act.Menu) == 0 {
		b = button.Button(act.Label, face)
	} else {
		c := ui.Current()
		label := func() string { return act.Label + " · " + sharedText(c, "menuMoreActions") }
		var open *ui.Signal[bool]
		if act.OnClick != nil {
			open = ui.NewSignal(false).OwnedWrite()
		}
		b, parts = button.SplitButton(open, act.Label, button.SplitOptions{Button: face, MenuLabel: label})
		arrow := key + "-menu"
		if occ := seen.Next(arrow); occ.Index != 0 {
			arrow = occ.Label("act-")
		}
		parts.Trigger.Key(arrow)
		if act.OnClick != nil {
			g.mountMenu(parts, act.Menu, seen, &panel)
		}
	}
	b.Key(key)
	if act.OnClick == nil {
		b.Disabled(true)
		return
	}
	if g.disabled != nil {
		readers.WatchBool(g.disabled, func(off, _ bool) {
			// Transfer focus before native disablement clears it.
			if off && (b.Focused() || parts != nil && parts.Trigger.Focused() || panel.FocusWithin()) {
				group.TabStop(false).FocusRing(false).Focus()
			}
			b.Disabled(off)
			if parts != nil {
				if off {
					parts.Close()
				}
				parts.Trigger.Disabled(off)
			}
		})
	}
	g.bind(b, g.expanded, act.OnClick)
}

func (g decisionGuard) mountMenu(parts *ui.MenuParts, items []MenuItem, seen keyutil.Occurrences, active *ui.Element) {
	keys := make([]string, len(items))
	for i, item := range items {
		keys[i] = decisionKey(seen, item.Key, i)
	}
	var escape mount.EscapePress
	escape.Bind(parts.Trigger)
	mount.IgnoreInheritedRepeat(parts.Trigger)
	// Only an observed primary press may open the menu by pointer.
	// Focus may already have moved and cleared the editor's preedit.
	c := ui.Current()
	var blockedPress bool
	parts.Trigger.OnPress(func(down bool) {
		if down {
			blockedPress = !g.ime.pressing
		} else if blockedPress {
			// Keep the veto through a touch release but not a later activation.
			c.Post(func() { blockedPress = false })
		}
	})
	parts.Trigger.OnKey(func(ev ui.KeyEvent) bool {
		switch ev.Key {
		case ui.KeyUp, ui.KeyDown, ui.KeyEnter, ui.KeySpace:
			return ev.Mods == 0 && (ev.Repeat || !g.enabled(true))
		case ui.KeyEscape:
			return ev.Mods == 0 && g.expanded()
		}
		return false
	})
	parts.Popup(func(panel ui.Element) {
		if blockedPress || !g.enabled(false) {
			blockedPress = false
			parts.Close()
			return
		}
		*active = panel
		ui.OnCleanup(func() { *active = ui.Element{} })
		escape.Panel(panel)
		menu.StyleMenuPanel(panel).OnKey(func(ev ui.KeyEvent) bool {
			// A pointer opens on the panel, before any row has focus.
			return ev.Mods == 0 && (ev.Key == ui.KeyEnter || ev.Key == ui.KeySpace) && panel.Focused()
		})
		bindItem := g.menuBinder(parts, panel)

		for i, choice := range items {
			row := menu.StyleMenuItem(parts.Item().KeepOpen()).Key(keys[i]).Label(choice.Label)
			row.Children(func() {
				text := ui.Text(choice.Label).Style(s.MinWidth(0), s.SingleLine(true))
				if choice.Danger && choice.OnClick != nil {
					text.Style(s.TextColor(theme.Color(func(tok *theme.Tokens) s.Color { return tok.Action.DangerText })))
				}
			})
			if choice.OnClick == nil {
				row.Disabled(true)
				continue
			}
			bindItem(row, choice.OnClick)
		}
	}, ui.Placement{Side: ui.SideBottom, Align: s.End, Offset: theme.SpaceTight})
}

func (g decisionGuard) menuBinder(parts *ui.MenuParts, panel ui.Element) func(ui.Element, func()) {
	// Only a primary press on the arrow starts a drag. The native menu
	// cancels it on a new press and can otherwise choose on the first
	// release, even when another button goes up first.
	c := ui.Current()
	drag := g.ime.pressing
	mount.ObserveInput(panel, func(ev ui.InputEvent) {
		g.ime.observe(ev)
		if ev.Kind == ui.InputPointerDown {
			drag = false
		}
	})
	return func(row ui.Element, run func()) {
		var drop bool
		mount.ObserveInput(row, func(ev ui.InputEvent) {
			drop = drag && ev.Kind == ui.InputPointerUp && !ev.Canceled
			if drop {
				drag = false
				// A disabled target may never receive the native click.
				c.Post(func() { drop = false })
			}
		})
		g.bind(row, nil, func() {
			if drop {
				drop = false
				return
			}
			parts.Close()
			run()
		})
	}
}

func (g decisionGuard) bind(b ui.Element, consumeEscape func() bool, run func()) {
	blocked := mount.GuardTargetRelease(b, func() func() bool {
		armed := g.ime.pressing && g.enabled(false)
		return func() bool { return armed && g.ime.primary }
	})
	b.OnClick(func() {
		if !blocked() && g.enabled(false) {
			run()
		}
	})
	b.OnKey(func(ev ui.KeyEvent) bool {
		switch ev.Key {
		case ui.KeySpace:
			return ev.Mods == 0 || ev.Mods == ui.Shift
		case ui.KeyEscape:
			return ev.Mods == 0 && consumeEscape != nil && consumeEscape()
		case ui.KeyEnter:
			if ev.Mods == 0 {
				return true
			}
			if g.confirm == nil || !g.confirm(ev) {
				return false
			}
			// Apply any request switch from the host before checking the original button.
			if !ev.Repeat && mount.FocusedEnabled(b, nil) && g.enabled(true) {
				run()
			}
			return true
		}
		return false
	})
}
