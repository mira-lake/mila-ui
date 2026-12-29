package filter

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func rowDescription(label, hint string) string {
	if label == hint {
		return ""
	}
	return hint
}

// Share one pressed caption across both menus so mounted rows follow the
// editor's scoped theme without fitting the same ink once per option.
func filterHintStyle(tokens ui.Reader[*theme.Tokens]) *ui.Memo[s.Attr] {
	return ui.NewMemo(func() s.Attr {
		tok := tokens.Get()
		press := tok.MenuRowSurface(false, true, true)
		if press == tok.Surface.Pressed {
			return s.Of()
		}
		ink := paintutil.FitInk(tok.Text.Tertiary, press, theme.ContrastNormalText, tok.Text.Primary)
		return s.GroupPressed(s.TextColor(ink))
	})
}

// facetRowChildren shares presentation while each native host owns its input.
func facetRowChildren(
	env *filterEnv,
	label, hint string,
	icon *ui.SVG,
	branch, checked, disabled bool,
) {
	tokens, rtlReader := env.tokens, env.rtl
	activeBranch := branch && !disabled && hint != ""
	if icon != nil {
		ui.Icon(icon).Style(
			s.Size(s.Px(14), s.Px(14)),
			s.NoShrink(true),
			s.TextColor(func() s.Color {
				tok := tokens.Get()
				switch {
				case disabled:
					return tok.Disabled.Icon
				case checked:
					return tok.Text.Primary
				case activeBranch:
					return tok.Text.Secondary
				default:
					return tok.Text.Muted
				}
			}),
		).AccessHidden(true)
	}
	weight := s.Regular
	if checked {
		weight = s.Medium
	}
	ui.Text(label).Style(
		s.FontWeight(weight),
		s.Grow(1),
		s.MinWidth(0),
		s.SingleLine(true),
		paintutil.LabelSize(tokens),
	)
	if hint != "" {
		if activeBranch {
			mount.KeyedBool(func() bool {
				tok := tokens.Get()
				return tok.Surface.Raised == tok.Surface.Canvas
			}, func(flat bool) {
				if flat {
					ui.Text(hint).Style(
						s.NoShrink(true),
						s.MinWidth(0),
						s.SingleLine(true),
						s.MaxWidth(104),
						paintutil.MutedCaption(tokens),
					)
					return
				}
				ui.Box().Style(
					s.NoShrink(true),
					s.Padding(1, 6),
					s.Radius(func() float32 { return tokens.Get().Radius.Small }),
					paintutil.SurfaceRaised(tokens),
					s.BorderWidth(theme.BorderWidthBase),
					paintutil.BorderSubtle(tokens),
				).Children(func() {
					ui.Text(hint).Style(
						s.MinWidth(0),
						s.SingleLine(true),
						s.MaxWidth(96),
						paintutil.SecondaryCaption(tokens),
					)
				})
			})
		} else {
			caption := ui.Text(hint).Style(
				s.MaxWidth(104),
				s.MinWidth(0),
				s.SingleLine(true),
				paintutil.Caption(tokens),
			)
			if !checked && !disabled {
				caption.Style(s.Dynamic(env.hintStyle))
			}
		}
	}
	switch {
	case branch:
		ui.Icon(func() *ui.SVG {
			if rtlReader != nil && rtlReader.Get() {
				return icons.ChevronLeft()
			}
			return icons.ChevronRight()
		}).Style(
			s.Size(s.Px(12), s.Px(12)),
			s.NoShrink(true),
			paintutil.MutedText(tokens),
		).AccessHidden(true)
	case checked:
		ui.Icon(icons.Check()).Style(
			s.Size(s.Px(14), s.Px(14)),
			s.NoShrink(true),
			s.TextColor(func() s.Color { return tokens.Get().Selection.Mark }),
		).AccessHidden(true)
	default:
		ui.Box().Style(s.Size(s.Px(14), s.Px(14)), s.NoShrink(true))
	}
}
