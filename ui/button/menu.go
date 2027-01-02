package button

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/buttonface"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SplitOptions configures a SplitButton's main action and separate menu trigger.
type SplitOptions struct {
	// Button configures the main action button's face and icons.
	Button Options
	// MenuLabel sets the accessible name and tooltip for the separate dropdown trigger.
	MenuLabel prop.Text
}

// MenuButton builds a styled native menu trigger. Fill its Popup with native
// menu items. Native MyGo owns opening, keys, positioning, dismissal, and
// focus return. Passing a nil open signal renders a safely disabled trigger.
// Recheck availability in item callbacks. Disabling the trigger may precede
// dismissal of its popup. Close the menu before disabling it when native
// check or radio items can write directly to a signal.
func MenuButton[S ui.StringValue](open *ui.Signal[bool], label S, o Options) *ui.MenuParts {
	return mountMenuButton(open, buttonface.Label(label), o)
}

func menuParts(open *ui.Signal[bool]) (parts *ui.MenuParts, effOpen *ui.Signal[bool], unavailable bool) {
	if open == nil {
		dummy := ui.NewSignal(false)
		p := ui.ContextMenuBase(ui.Element{}, dummy)
		p.Trigger = buttonface.DisabledBase(ui.RoleMenuButton).HasPopup(ui.PopupMenu).Expanded(false)
		return p, dummy, true
	}
	return ui.MenuBase(open), open, false
}

func mountMenuButton(open *ui.Signal[bool], label buttonface.TextLabel, o Options) *ui.MenuParts {
	parts, effOpen, nilOpen := menuParts(open)
	return styleMenuButton(parts, effOpen, nilOpen, label, o, o.Style, false, buttonface.StyleOpts{
		ApplySize:     true,
		TabStop:       prop.True,
		ExtraBusyKeys: []ui.Key{ui.KeyDown, ui.KeyUp},
	})
}

type menuEscapeGuardKey uint64

func styleMenuButton(
	p *ui.MenuParts,
	open *ui.Signal[bool],
	nilOpen bool,
	label buttonface.TextLabel,
	o Options,
	face Style,
	split bool,
	cfg buttonface.StyleOpts,
) *ui.MenuParts {
	if nilOpen {
		cfg.SkipBusyControl = true
		cfg.SkipFocusRing = true
		cfg.OverrideFace = buttonface.DisabledFaceOverride(face.IconOnly)
	} else {
		c := ui.Current()
		alive := mount.Alive()
		p.Trigger.OnKey(mount.RepeatActivation)
		var escape mount.EscapePress
		holdGen := ui.NewSignal(uint64(0)).OwnedWrite()
		ui.Untrack(func() bool { return c.KeyDown(ui.KeyEscape) })
		escape.Trigger(p.Trigger, open.Peek)
		ui.OnCleanup(func() {
			holdGen.Set(0)
			escape = mount.EscapePress{}
		})
		openMemo := ui.NewMemo(open.Get)
		readers.WatchBool(openMemo.Get, func(isOpen, wasOpen bool) {
			if isOpen == wasOpen || !*alive {
				return
			}
			if ui.Untrack(func() bool { return c.KeyDown(ui.KeyEscape) }) {
				escape.Take()
				holdGen.Set(holdGen.Peek() + 1)
			}
		})
		readers.WatchBool(func() bool {
			return holdGen.Get() > 0 && (!c.KeyDown(ui.KeyEscape) || !c.WindowActive().Get() || c.WindowHidden().Get())
		}, func(release, _ bool) {
			if release {
				holdGen.Set(0)
				escape = mount.EscapePress{}
			}
		})
		mount.KeyedUint64(holdGen.Get, func(gen uint64) {
			if gen == 0 {
				return
			}
			overlay.Owner(menuEscapeGuardKey(p.Trigger.ID()), func(layer ui.Element) {
				layer.AccessHidden(true).OverlayShortcut(0, ui.KeyEscape, func() {
					if !ui.Untrack(func() bool { return c.KeyDown(ui.KeyEscape) }) || !c.ShortcutRepeated() {
						holdGen.Set(0)
						escape = mount.EscapePress{}
					}
				})
			})
		})
		effDis := buttonface.ObserveDisabled(p.Trigger)
		probe := paintutil.DisabledProbe(p.Trigger)
		// Layout changes wake the watcher. A fresh press can arrive before
		// layout reflects a re-enabled trigger, so sample the native state.
		disabled := func() bool { return mount.DisabledSync(p.Trigger, probe) }
		unavailable := readers.Pair[bool]{
			Read: func() bool {
				_ = effDis.Get()
				return prop.ReadBool(face.Busy) || disabled()
			},
			Sample: func() bool { return readers.PeekBool(face.Busy) || disabled() },
		}
		ui.Show(open, func() {
			// A native item can be chosen before disabled layout catches up.
			recheck := func() {
				if unavailable.Peek() {
					open.Set(false)
				}
			}
			probe.OnPressOutside(recheck)
			readers.Watch(func() bool {
				_ = c.KeysDown()
				return false
			}, recheck)
			overlay.WatchAnchorWith(p.Trigger, overlay.WatchAnchorOptions{
				Open:     open,
				Disabled: unavailable,
			})
		})
		cfg.ForcePressed = open
	}

	if split {
		cfg.ApplySize = false
	}
	buttonface.StyleButton(p.Trigger, faceStyle(face), cfg)
	chevron := func() *ui.SVG {
		if !nilOpen && open.Get() {
			return icons.ChevronUp()
		}
		return icons.ChevronDown()
	}
	if split {
		h := o.Style.Size.Height()
		p.Trigger.Style(s.Width(h), s.Height(h), s.Padding(0), s.Gap(0))
		o.Icon = chevron
	} else if !o.Style.IconOnly && o.EndIcon == nil {
		o.EndIcon = chevron
	}

	buttonface.BindTextLabel(p.Trigger, label)
	buttonface.RenderContent(p.Trigger, label, faceContentOptions(o), nil, nil)
	if o.Style.IconOnly {
		buttonface.BindTextTooltip(p.Trigger, label)
	}
	return p
}

// SplitButton joins a main action to a separate menu trigger. The main action
// never opens the menu. SplitOptions.MenuLabel names the menu's purpose for
// icon-only use. When the split becomes disabled or busy (directly or through
// an ancestor), its menu closes automatically. To disable the entire split,
// disable a shared ancestor or both returned elements. Recheck availability
// in the action and menu callbacks as described by Button and MenuButton.
func SplitButton[S ui.StringValue](open *ui.Signal[bool], label S, o SplitOptions) (ui.Element, *ui.MenuParts) {
	return mountSplitButton(open, buttonface.Label(label), buttonface.LiveLabel(o.MenuLabel), o.Button)
}

func mountSplitButton(open *ui.Signal[bool], label, menuLabel buttonface.TextLabel, o Options) (ui.Element, *ui.MenuParts) {
	c := ui.Current()
	row := ui.Row().Style(s.Gap(0), s.Align(s.Center), s.NoShrink(true))
	rtlReader := mount.WatchRTL(c, row)
	nilOpen := open == nil

	var action ui.Element
	var menu *ui.MenuParts
	row.Children(func() {
		main := o
		mainFace := faceStyle(main.Style)
		actionRadiiFn := func(tok *theme.Tokens) [4]float32 {
			r := buttonface.Radius(tok, mainFace)
			if rtlReader.Peek() {
				return [4]float32{0, r, r, 0}
			}
			return [4]float32{r, 0, 0, r}
		}
		actionCfg := buttonface.StyleOpts{
			ApplySize:    true,
			TabStop:      prop.True,
			NoPressScale: true,
			RadiusAttr: func(tok *theme.Tokens) s.Attr {
				r := buttonface.Radius(tok, mainFace)
				if rtlReader.Get() {
					return s.Radius(0, r, r, 0)
				}
				return s.Radius(r, 0, 0, r)
			},
		}
		if nilOpen {
			action = buttonface.DisabledBase(ui.RoleButton)
			actionCfg.SkipBusyControl = true
			actionCfg.SkipFocusRing = true
			actionCfg.OverrideFace = buttonface.DisabledFaceOverride(main.Style.IconOnly)
			buttonface.StyleButton(action, mainFace, actionCfg)
			buttonface.BindTextLabel(action, label)
			buttonface.RenderContent(action, label, faceContentOptions(main), nil, actionRadiiFn)
			if main.Style.IconOnly {
				buttonface.BindTextTooltip(action, label)
			}
		} else {
			action = buildButton(label, main, actionCfg, actionRadiiFn)
		}

		menuOpts := Options{Style: main.Style}
		menuOpts.Style.IconOnly = true
		parts, effOpen, _ := menuParts(open)
		menu = styleMenuButton(parts, effOpen, nilOpen, menuLabel, menuOpts, main.Style, true, buttonface.StyleOpts{
			ApplySize:     true,
			TabStop:       prop.True,
			NoPressScale:  true,
			ExtraBusyKeys: []ui.Key{ui.KeyDown, ui.KeyUp},
			RadiusAttr: func(tok *theme.Tokens) s.Attr {
				r := buttonface.Radius(tok, mainFace)
				if rtlReader.Get() {
					return s.Radius(r, 0, 0, r)
				}
				return s.Radius(0, r, r, 0)
			},
			BorderWidthAttr: func(*theme.Tokens) s.Attr {
				if rtlReader.Get() {
					return s.BorderWidth(theme.BorderWidthBase, 0, theme.BorderWidthBase, theme.BorderWidthBase)
				}
				return s.BorderWidth(theme.BorderWidthBase, theme.BorderWidthBase, theme.BorderWidthBase, 0)
			},
		})
	})
	return action, menu
}
