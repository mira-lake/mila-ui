package colorpicker

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func bindSwatchContextMenu(
	c *ui.Context,
	btn ui.Element,
	key swatchItemKey,
	tokens ui.Reader[*theme.Tokens],
	dirReader ui.Reader[ui.Direction],
	readSwatches func() []s.Color,
	canMutateFn func() bool,
	canEdit func() bool,
	earlier func(),
	later func(),
	remove func(),
	onMenuState func(*ui.Signal[bool], bool),
) {
	menuOpen := ui.NewSignal(false)
	if onMenuState != nil {
		reported := false
		ui.Watch(menuOpen.Get, func(open, _ bool) {
			if open == reported {
				return
			}
			reported = open
			onMenuState(menuOpen, open)
		})
		ui.OnCleanup(func() {
			if reported {
				reported = false
				onMenuState(menuOpen, false)
			}
		})
	}
	apply := func(action func()) {
		menuOpen.Set(false)
		// Return to the source before the host can redirect focus.
		btn.Focus(ui.FocusOptions{PreventScroll: true})
		action()
	}
	cm := ui.ContextMenuBase(btn, menuOpen)
	cm.Popup(func(panel ui.Element) {
		paintutil.FloatingSurface(panel, tokens).Style(
			s.BorderColor(func() s.Color {
				return tokens.Get().Border.Floating
			}),
			s.Direction(s.Vertical),
			s.MinWidth(164),
			s.Padding(4),
			s.Gap(2),
		)
		rtl := dirReader.Peek() == ui.RightToLeft
		earlierIcon, laterIcon := icons.ChevronLeft(), icons.ChevronRight()
		if rtl {
			earlierIcon, laterIcon = icons.ChevronRight(), icons.ChevronLeft()
		}
		swatchMenuItem(c, cm.Item(), "colorPickerSwatchMoveLeft", earlierIcon,
			func() bool {
				if !canMutateFn() {
					return true
				}
				return key.index(readSwatches()) <= 0
			},
			false, tokens, canEdit, func() { apply(earlier) })
		swatchMenuItem(c, cm.Item(), "colorPickerSwatchMoveRight", laterIcon,
			func() bool {
				if !canMutateFn() {
					return true
				}
				sw := readSwatches()
				idx := key.index(sw)
				return idx < 0 || idx >= len(sw)-1
			},
			false, tokens, canEdit, func() { apply(later) })
		divider.Divider(divider.Options{Hairline: true, Decorative: true}).Style(s.Margin(2, 4))
		swatchMenuItem(c, cm.Item(), "colorPickerSwatchRemove", icons.Trash(),
			func() bool { return !canMutateFn() },
			true, tokens, canEdit, func() { apply(remove) })
	})
}

func swatchMenuItem(
	c *ui.Context,
	item ui.Element,
	labelKey string,
	icon *ui.SVG,
	disabledFn func() bool,
	danger bool,
	tokens ui.Reader[*theme.Tokens],
	canEdit func() bool,
	action func(),
) {
	labelFn := func() string {
		return i18n.TextFor(i18n.ResolveLocaleIn(c), labelKey, nil)
	}
	item.KeepOpen().Label(labelFn).Disabled(disabledFn).DimDisabled(false)
	item.Style(
		s.Direction(s.Horizontal),
		s.Width(s.Fill),
		s.MinHeight(30),
		s.Padding(0, 8),
		s.Gap(8),
		s.Align(s.Center),
		s.Dynamic(func() s.Attr {
			return swatchMenuItemAttr(tokens.Get(), danger, item.Focused())
		}),
	)
	item.Children(func() {
		ui.Icon(icon).Style(s.Width(14), s.Height(14), s.NoShrink(true)).AccessHidden(true)
		ui.Text(labelFn).Style(
			s.SingleLine(true),
			s.FontSize(func() float32 { return tokens.Get().Typography.Caption + 0.5 }),
		).AccessHidden(true)
	})
	mount.BindGuardedClick(item, func() bool {
		return !ui.Untrack(disabledFn) && canEdit()
	}, action)
}

func swatchMenuItemAttr(tok *theme.Tokens, danger, focused bool) s.Attr {
	fg := tok.Text.Primary
	hoverBg := tok.Action.GhostHover
	hoverFg := fg
	pressedBg := hoverBg
	if hover := tok.MenuRowSurface(false, true, false); hover != tok.Surface.Hover {
		hoverBg, pressedBg = hover, tok.MenuRowSurface(false, true, true)
	}
	if danger {
		fg = tok.Action.DangerText
		hoverBg = tok.Action.DangerFill
		hoverFg = tok.Action.OnDangerFill
		pressedBg = hoverBg
	}
	bg := s.Transparent
	if focused {
		bg, fg = hoverBg, hoverFg
	}
	return s.Of(
		s.Radius(tok.Radius.Control),
		s.Background(bg),
		s.TextColor(fg),
		s.Hover(s.Background(hoverBg), s.TextColor(hoverFg)),
		s.Pressed(s.Background(pressedBg), s.TextColor(hoverFg)),
		s.Disabled(s.Background(s.Transparent), s.TextColor(tok.Disabled.Text)),
	)
}
