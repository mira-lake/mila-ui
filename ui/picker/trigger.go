package picker

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// The field owns the surface and focus outline across the trigger, clear
// action and disclosure. Pressing any part leaves the value at its full size.
func selectTrigger(ro *resolvedSelectOpts, open *ui.Signal[bool], popup ui.Popup, tokens ui.Reader[*theme.Tokens], content func()) ui.Element {
	opts := button.Options{
		Style:   button.Style{Variant: button.Quiet, ReduceMotion: true},
		Content: content,
	}
	var trigger ui.Element
	if ro.labelDyn {
		trigger = button.Button(ro.readLabel, opts)
	} else {
		trigger = button.Button(ro.initLabel, opts)
	}
	trigger.Role(ui.RolePopUpButton).HasPopup(popup).Expanded(open).
		Invalid(ro.effectiveInvalid).Busy(ro.readLoading).
		Style(
			s.MinWidth(0), s.Grow(1), s.Padding(0), s.Gap(0),
			s.FontWeight(s.Regular), s.BorderWidth(0),
			s.Background(s.Transparent),
			s.Hover(s.Background(s.Transparent)),
			s.Pressed(s.Background(s.Transparent)),
			s.Disabled(s.Background(s.Transparent)),
		)
	// Button refreshes its ring when the theme changes.
	ui.Watch(tokens.Get, func(_, _ *theme.Tokens) {
		if trigger.Valid() {
			trigger.FocusRing(false)
		}
	})
	return trigger
}

func selectValueTrigger(ro *resolvedSelectOpts, open *ui.Signal[bool], tokens ui.Reader[*theme.Tokens], hasSelection ui.Reader[bool], value func() selectValueLabel) ui.Element {
	c := ui.Current()
	trigger := selectTrigger(ro, open, ui.PopupListBox, tokens, func() {
		hasGlyph := ui.NewMemo(func() bool { return value().icon != nil })
		ui.Show(hasGlyph, func() {
			ui.Icon(func() *ui.SVG { return value().icon }).
				Style(s.Dynamic(func() s.Attr {
					sz := float32(16)
					if ro.readVariant() == SelectMinimal {
						sz = 14
					}
					return s.Of(s.Size(s.Px(sz), s.Px(sz)), s.NoShrink(true))
				})).
				AccessHidden(true)
		})
		ui.Text(func() string {
			if !hasSelection.Get() {
				return ro.placeholder(c)
			}
			return value().text
		}).Style(s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			col := tok.Text.Primary
			if !hasSelection.Get() {
				col = tok.Text.Muted
			}
			return s.Of(
				s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"),
				s.TextColor(col), s.Disabled(s.TextColor(tok.Disabled.Text)),
			)
		})).AccessHidden(true)
	})
	text := func() string { return value().text }
	return trigger.Value(text).Tooltip(text).Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		height := button.Medium.Height() - 2
		start, end := float32(12), float32(12)
		fontSize := tok.Typography.Body
		if ro.readVariant() == SelectMinimal {
			height, start, end = 24, 8, 6
			if ro.readFlushLeading() {
				start = 0
			}
			fontSize = tok.Typography.Label
		}
		return s.Of(
			s.Height(height), s.PaddingStart(start), s.PaddingEnd(end), s.Gap(6),
			s.FontSize(fontSize), s.TextColor(tok.Text.Primary),
			s.Disabled(s.TextColor(tok.Disabled.Text)),
		)
	}))
}
