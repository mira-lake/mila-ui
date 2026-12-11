package filter

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// facetRowChildren shares presentation while each native host owns its input.
func facetRowChildren(
	tokens ui.Reader[*theme.Tokens],
	rtlReader ui.Reader[bool],
	label, hint string,
	icon *ui.SVG,
	branch, checked, disabled bool,
) {
	activeBranch := branch && !disabled && hint != ""
	if icon != nil {
		ui.Icon(icon).Style(
			s.Size(s.Px(14), s.Px(14)),
			s.NoShrink(true),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				ink := tok.Text.Muted
				switch {
				case disabled:
					ink = tok.Disabled.Icon
				case checked:
					ink = tok.Text.Primary
				case activeBranch:
					ink = tok.Text.Secondary
				}
				return s.TextColor(ink)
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
		s.Dynamic(func() s.Attr {
			return s.FontSize(tokens.Get().Typography.Label)
		}),
	)
	if hint != "" {
		if activeBranch {
			ui.Box().Style(
				s.NoShrink(true),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					if tok.Traits.FlatRestingSurfaces {
						return s.Attr{}
					}
					return s.Of(
						s.Padding(1, 6),
						s.Radius(tok.Radius.Small),
						s.Background(tok.Surface.Raised),
						s.BorderWidth(theme.BorderWidthBase),
						s.BorderColor(tok.Border.Subtle),
					)
				}),
			).Children(func() {
				ui.Text(hint).Style(
					s.MinWidth(0),
					s.SingleLine(true),
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						if tok.Traits.FlatRestingSurfaces {
							return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted), s.MaxWidth(104))
						}
						return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Secondary), s.MaxWidth(96))
					}),
				)
			})
		} else {
			ui.Text(hint).Style(
				s.MaxWidth(104),
				s.MinWidth(0),
				s.SingleLine(true),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
				}),
			)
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
			s.Dynamic(func() s.Attr {
				return s.TextColor(tokens.Get().Text.Muted)
			}),
		).AccessHidden(true)
	case checked:
		ui.Icon(icons.Check()).Style(
			s.Size(s.Px(14), s.Px(14)),
			s.NoShrink(true),
			s.Dynamic(func() s.Attr {
				return s.TextColor(tokens.Get().Selection.Mark)
			}),
		).AccessHidden(true)
	default:
		ui.Box().Style(s.Size(s.Px(14), s.Px(14)), s.NoShrink(true))
	}
}
