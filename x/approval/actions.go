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

// confirmRepeatGuard tracks the exact modified Enter combination accepted by
// decisionGuard on a real press and consumes inherited repeats of that
// combination on focused action groups and split-menu triggers without
// re-invoking Options.OnConfirmKey or altering unrelated modifier keys.
type confirmRepeatGuard struct {
	c       *ui.Context
	pending *ui.Signal[ui.Modifiers]
}

func newConfirmRepeatGuard(c *ui.Context) *confirmRepeatGuard {
	g := &confirmRepeatGuard{
		c:       c,
		pending: ui.NewSignal(ui.Modifiers(0)).OwnedWrite(),
	}
	if c != nil {
		readers.WatchBool(func() bool {
			return g.pending.Get() != 0 && (!c.KeyDown(ui.KeyEnter) || !c.WindowActive().Get() || c.WindowHidden().Get())
		}, func(release, _ bool) {
			if release {
				g.pending.Set(0)
			}
		})
	}
	return g
}

func (g *confirmRepeatGuard) arm(mods ui.Modifiers) {
	if g == nil {
		return
	}
	g.pending.Set(mods)
}

func (g *confirmRepeatGuard) currentMods() ui.Modifiers {
	if g == nil {
		return 0
	}
	mods := g.pending.Peek()
	if mods == 0 {
		return 0
	}
	if g.c != nil && !ui.Untrack(func() bool { return g.c.KeyDown(ui.KeyEnter) }) {
		g.pending.Set(0)
		return 0
	}
	return mods
}

func (g *confirmRepeatGuard) clear(mods ui.Modifiers) {
	if g != nil && mods != 0 && g.pending.Peek() == mods {
		g.pending.Set(0)
	}
}

func (g *confirmRepeatGuard) attach(target ui.Element) {
	var blocked ui.Modifiers
	target.OnFocus(func(on bool) {
		if !on {
			blocked = 0
			return
		}
		blocked = g.currentMods()
	})
	target.OnKey(func(k ui.KeyEvent) bool {
		if blocked == 0 || k.Key != ui.KeyEnter || k.Mods != blocked {
			return false
		}
		if k.Repeat {
			return true
		}
		g.clear(blocked)
		blocked = 0
		return false
	})
}

func mountActions(group ui.Element, o *Options, readOnly, expanded func() bool, ime *imeTracker, repeats *confirmRepeatGuard) {
	actions := o.Actions
	// Reserve existing button keys before assigning any trigger or item keys.
	seen := make(keyutil.Occurrences, len(actions))
	keys := make([]string, len(actions))
	for i, act := range actions {
		keys[i] = decisionKey(seen, act.Key, i)
	}
	for i, act := range actions {
		guard := decisionGuard{ime: ime, repeats: repeats, confirm: o.OnConfirmKey, expanded: expanded}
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
	repeats            *confirmRepeatGuard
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
	g.repeats.attach(parts.Trigger)
	parts.Trigger.OnKey(func(ev ui.KeyEvent) bool {
		switch ev.Key {
		case ui.KeyUp, ui.KeyDown, ui.KeyEnter, ui.KeySpace:
			return ev.Mods == 0 && ev.Repeat
		case ui.KeyEscape:
			return ev.Mods == 0 && g.expanded()
		}
		return false
	})
	parts.Popup(func(panel ui.Element) {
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
	// A release over an item can choose it even when the press started
	// on the arrow. Direct activation has no pointer release to reject.
	c := ui.Current()
	var reject bool
	ui.OnCleanup(func() { g.ime.menuPressed = false })
	mount.ObserveInput(panel, func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			g.ime.observe(ev)
			g.ime.menuPressed = g.ime.primary
			reject = false
		case ui.InputPointerUp:
			reject = !g.ime.menuPressed || ev.Button != 0 || ev.Canceled
			g.ime.observe(ev)
			if reject {
				c.Post(func() { reject = false })
			}
		}
	})
	return func(row ui.Element, run func()) {
		g.bind(row, nil, func() {
			if reject || g.ime.blocked(true) {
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
			if ev.Mods != 0 && (g.confirm == nil || !g.confirm(ev)) {
				return false
			}
			// Apply any request switch from the host before checking the original button.
			if !ev.Repeat && mount.FocusedEnabled(b, nil) && g.enabled(true) {
				g.repeats.arm(ev.Mods)
				run()
			}
			return true
		}
		return false
	})
}
