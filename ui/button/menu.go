package button

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SplitOptions configures a SplitButton's main action and separate menu trigger.
type SplitOptions struct {
	Button    Options
	MenuLabel prop.Text
}

// MenuButton builds a styled native menu trigger. Fill its Popup with native
// menu items. Native MyGo owns opening, keys, positioning, dismissal, and
// focus return. Passing a nil open signal renders a safely disabled trigger.
func MenuButton[S ui.StringValue](open *ui.Signal[bool], label S, o Options) *ui.MenuParts {
	return mountMenuButton(open, buttonLabel(label), o)
}

func menuParts(open *ui.Signal[bool]) (parts *ui.MenuParts, effOpen *ui.Signal[bool], unavailable bool) {
	if open == nil {
		dummy := ui.NewSignal(false)
		p := ui.ContextMenuBase(ui.Element{}, dummy)
		p.Trigger = disabledButtonBase(ui.RoleMenuButton).HasPopup(ui.PopupMenu).Expanded(false)
		return p, dummy, true
	}
	return ui.MenuBase(open), open, false
}

func mountMenuButton(open *ui.Signal[bool], label textLabel, o Options) *ui.MenuParts {
	parts, effOpen, nilOpen := menuParts(open)
	return styleMenuButton(parts, effOpen, nilOpen, label, o, o.Style, styleInternalOpts{
		applySize:     true,
		tabStop:       prop.True,
		extraBusyKeys: []ui.Key{ui.KeyDown, ui.KeyUp},
	})
}

func styleMenuButton(
	p *ui.MenuParts,
	open *ui.Signal[bool],
	nilOpen bool,
	label textLabel,
	o Options,
	face Style,
	cfg styleInternalOpts,
) *ui.MenuParts {
	if nilOpen {
		cfg.skipBusyControl = true
		cfg.skipFocusRing = true
		cfg.overrideFace = disabledFaceOverride(face.IconOnly)
	} else {
		effDis := observeDisabled(p.Trigger)
		unavailable := readers.Pair[bool]{
			Read:   func() bool { return prop.ReadBool(face.Busy) || effDis.Get() },
			Sample: func() bool { return readers.PeekBool(face.Busy) || effDis.Peek() },
		}
		ui.Show(open, func() {
			overlay.WatchAnchorWith(p.Trigger, overlay.WatchAnchorOptions{
				Open:     open,
				Disabled: unavailable,
			})
		})
		readers.WatchBool(func() bool { return open.Get() && unavailable.Get() }, func(closeMenu, _ bool) {
			if closeMenu {
				open.Set(false)
			}
		})
		cfg.forcePressed = open
	}

	if o.Style.IconOnly && !face.IconOnly {
		cfg.applySize = false
	}
	styleButtonInternal(p.Trigger, face, cfg)
	if o.Style.IconOnly && !face.IconOnly {
		h := o.Style.Size.Height()
		p.Trigger.Style(s.Width(h), s.Height(h), s.Padding(0), s.Gap(0))
		baseIcon := o.Icon
		o.Icon = func() *ui.SVG {
			if !nilOpen && open.Get() {
				return icons.ChevronUp()
			}
			if baseIcon != nil {
				return baseIcon()
			}
			return icons.ChevronDown()
		}
	}
	if !o.Style.IconOnly && o.EndIcon == nil {
		o.EndIcon = func() *ui.SVG {
			if !nilOpen && open.Get() {
				return icons.ChevronUp()
			}
			return icons.ChevronDown()
		}
	}

	readLabel, labelDyn, initLabel := label.read, label.live, label.initial
	bindTextLabel(p.Trigger, readLabel, labelDyn, initLabel)
	renderContentInternal(p.Trigger, readLabel, labelDyn, initLabel, o, nil, nil)
	if o.Style.IconOnly {
		bindTextTooltip(p.Trigger, readLabel, labelDyn, initLabel)
	}
	return p
}

// SplitButton joins a main action to a separate menu trigger. The main action
// never opens the menu. SplitOptions.MenuLabel names the menu's purpose for
// icon-only use. When the split becomes disabled or busy (directly or through
// an ancestor), its menu closes automatically. To disable the entire split,
// disable a shared ancestor or both returned elements.
func SplitButton[S ui.StringValue](open *ui.Signal[bool], label S, o SplitOptions) (ui.Element, *ui.MenuParts) {
	return mountSplitButton(open, buttonLabel(label), propTextLabel(o.MenuLabel), o.Button)
}

func mountSplitButton(open *ui.Signal[bool], label, menuLabel textLabel, o Options) (ui.Element, *ui.MenuParts) {
	c := ui.Current()
	row := ui.Row().Style(s.Gap(0), s.Align(s.Center), s.NoShrink(true))
	rtlReader := mount.WatchRTL(c, row)
	nilOpen := open == nil

	var action ui.Element
	var menu *ui.MenuParts
	row.Children(func() {
		main := o
		actionRadiiFn := func(tok *theme.Tokens) [4]float32 {
			r := buttonRadius(tok, main.Style)
			if rtlReader.Peek() {
				return [4]float32{0, r, r, 0}
			}
			return [4]float32{r, 0, 0, r}
		}
		actionCfg := styleInternalOpts{
			applySize:    true,
			tabStop:      prop.True,
			noPressScale: true,
			radiusAttr: func(tok *theme.Tokens) s.Attr {
				r := buttonRadius(tok, main.Style)
				if rtlReader.Get() {
					return s.Radius(0, r, r, 0)
				}
				return s.Radius(r, 0, 0, r)
			},
		}
		if nilOpen {
			action = disabledButtonBase(ui.RoleButton)
			actionCfg.skipBusyControl = true
			actionCfg.skipFocusRing = true
			actionCfg.overrideFace = disabledFaceOverride(main.Style.IconOnly)
			styleButtonInternal(action, main.Style, actionCfg)
			bindTextLabel(action, label.read, label.live, label.initial)
			renderContentInternal(action, label.read, label.live, label.initial, main, nil, actionRadiiFn)
			if main.Style.IconOnly {
				bindTextTooltip(action, label.read, label.live, label.initial)
			}
		} else {
			action = buildButton(label, main, actionCfg, actionRadiiFn)
		}

		menuOpts := Options{Style: main.Style}
		menuOpts.Style.IconOnly = true
		parts, effOpen, _ := menuParts(open)
		menu = styleMenuButton(parts, effOpen, nilOpen, menuLabel, menuOpts, main.Style, styleInternalOpts{
			applySize:     true,
			tabStop:       prop.True,
			noPressScale:  true,
			extraBusyKeys: []ui.Key{ui.KeyDown, ui.KeyUp},
			radiusAttr: func(tok *theme.Tokens) s.Attr {
				r := buttonRadius(tok, main.Style)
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
	return action, menu
}
