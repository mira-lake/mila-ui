package button

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// MenuButton builds a styled native menu trigger. Fill its Popup with native
// menu items. Native MyGo owns opening, keys, positioning, dismissal, and
// focus return. Passing a nil open signal renders a safely disabled trigger.
func MenuButton[S ui.StringValue](open *ui.Signal[bool], label S, o Options) *ui.MenuParts {
	if open == nil {
		open = ui.NewSignal(false)
		o.Style.DisabledFunc = nil
		o.Style.Disabled = true
	}
	sr := resolveStyleReaders(o.Style)
	var parts *ui.MenuParts
	if sr.busyStatic {
		trigger := motionButtonBase(ui.RoleMenuButton, true).HasPopup(ui.PopupMenu).Expanded(false)
		parts = ui.ContextMenuBase(trigger, open)
	} else {
		parts = ui.MenuBase(open)
	}
	return styleMenuButton(parts, open, label, o, o.Style, styleInternalOpts{
		applySize:     true,
		extraBusyKeys: []ui.Key{ui.KeyDown, ui.KeyUp},
	})
}

func styleMenuButton[S ui.StringValue](
	p *ui.MenuParts,
	open *ui.Signal[bool],
	label S,
	o Options,
	face Style,
	cfg styleInternalOpts,
) *ui.MenuParts {
	sr := resolveStyleReaders(face)
	unavailable := readers.Pair[bool]{
		Read:   func() bool { return sr.disabled() || sr.busy() },
		Sample: func() bool { return ui.Untrack(sr.disabled) || ui.Untrack(sr.busy) },
	}
	probe := attachDisabledProbe(p.Trigger, false, sr.disabled, func(dis bool) {
		if dis && open.Peek() {
			open.Set(false)
		}
	})
	releaseBlocked := attachSelfReleaseGuard(p.Trigger, probe)
	p.Trigger.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerRelease && ev.Button == 0 && open.Peek() {
			if unavailable.Peek() || probe.Peek() || releaseBlocked() {
				open.Set(false)
			}
		}
	})
	ui.Show(open, func() {
		overlay.WatchAnchorWith(p.Trigger, overlay.WatchAnchorOptions{
			Open:     open,
			Disabled: unavailable,
		})
	})
	ui.Watch(func() [2]bool {
		return [2]bool{open.Get(), unavailable.Get()}
	}, func(next, _ [2]bool) {
		if next[0] && next[1] {
			open.Set(false)
		}
	})

	cfg.forcePressed = open
	cfg.skipReleaseGuard = true
	if o.Style.IconOnly && !face.IconOnly {
		cfg.applySize = false
	}
	styleButtonInternal(p.Trigger, face, cfg)
	if o.Style.IconOnly && !face.IconOnly {
		h := o.Style.Size.Height()
		p.Trigger.Style(s.Width(h), s.Height(h), s.Padding(0), s.Gap(0))
		if o.IconFunc == nil {
			baseIcon := o.Icon
			if baseIcon == nil {
				baseIcon = icons.ChevronDown()
			}
			o.Icon = nil
			o.IconFunc = func() *ui.SVG {
				if open.Get() {
					return icons.ChevronUp()
				}
				return baseIcon
			}
		}
	}
	if !o.Style.IconOnly && o.EndIcon == nil && o.EndIconFunc == nil {
		o.EndIconFunc = func() *ui.SVG {
			if open.Get() {
				return icons.ChevronUp()
			}
			return icons.ChevronDown()
		}
	}

	readLabel, labelDyn, initLabel := readers.String(label)
	bindTextLabel(p.Trigger, readLabel, labelDyn, initLabel)
	renderContentInternal(p.Trigger, readLabel, labelDyn, initLabel, o, nil)
	if o.Style.IconOnly {
		bindTextTooltip(p.Trigger, readLabel, labelDyn, initLabel)
	}
	return p
}

// SplitButton joins a main action to a separate menu trigger. The main action
// never opens the menu. menuLabel names the menu's purpose for icon-only use.
// When the split becomes disabled or busy (directly or through an ancestor),
// its menu closes automatically. The caller owns actions and menu outcomes.
func SplitButton[S1, S2 ui.StringValue](open *ui.Signal[bool], label S1, menuLabel S2, o Options) (ui.Element, *ui.MenuParts) {
	if open == nil {
		open = ui.NewSignal(false)
		o.Style.DisabledFunc = nil
		o.Style.Disabled = true
	}
	c := ui.Current()
	row := ui.Row().Style(s.Gap(0), s.Align(s.Center), s.NoShrink(true))
	rtlReader := mount.WatchRTL(c, row)

	var action ui.Element
	var menuParts *ui.MenuParts
	row.Children(func() {
		main := o
		actionRadiiFn := func(tok *theme.Tokens) [4]float32 {
			r := buttonRadius(*tok, main.Style)
			if rtlReader.Peek() {
				return [4]float32{0, r, r, 0}
			}
			return [4]float32{r, 0, 0, r}
		}
		action = buildButton(label, main, styleInternalOpts{
			applySize:    true,
			noPressScale: true,
			radiusAttr: func(tok *theme.Tokens) s.Attr {
				r := buttonRadius(*tok, main.Style)
				if rtlReader.Get() {
					return s.Radius(0, r, r, 0)
				}
				return s.Radius(r, 0, 0, r)
			},
		}, actionRadiiFn)

		menuOpts := Options{Style: main.Style, Icon: icons.ChevronDown()}
		menuOpts.Style.IconOnly = true
		sr := resolveStyleReaders(main.Style)
		var parts *ui.MenuParts
		if sr.busyStatic {
			trigger := motionButtonBase(ui.RoleMenuButton, true).HasPopup(ui.PopupMenu).Expanded(false)
			parts = ui.ContextMenuBase(trigger, open)
		} else {
			parts = ui.MenuBase(open)
		}
		menuParts = styleMenuButton(parts, open, menuLabel, menuOpts, main.Style, styleInternalOpts{
			applySize:     true,
			noPressScale:  true,
			extraBusyKeys: []ui.Key{ui.KeyDown, ui.KeyUp},
			radiusAttr: func(tok *theme.Tokens) s.Attr {
				r := buttonRadius(*tok, main.Style)
				if rtlReader.Get() {
					return s.Radius(r, 0, 0, r)
				}
				return s.Radius(0, r, r, 0)
			},
			borderWidthAttr: func(*theme.Tokens) s.Attr {
				if rtlReader.Get() {
					return s.BorderWidth(theme.BorderWidthBase, 0, theme.BorderWidthBase, theme.BorderWidthBase)
				}
				return s.BorderWidth(theme.BorderWidthBase, theme.BorderWidthBase, theme.BorderWidthBase, 0)
			},
		})
	})
	return action, menuParts
}
