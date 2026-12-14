package menu

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/menucore"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// menuGlyph keeps the sharp stroke above a small, decorative halo. Only the
// highlighted native row mounts the blurred copy in light and dark. No
// animation schedules frames.
func menuGlyph(
	icon ui.Reader[*ui.SVG],
	size float32,
	ink ui.Reader[s.Color],
	highlighted ui.Reader[bool],
	tokens ui.Reader[*theme.Tokens],
) {
	svgMemo := ui.NewMemo(func() *ui.SVG { return icon.Get() })
	ui.Box().Style(s.Width(size), s.Height(size), s.NoShrink(true)).AccessHidden(true).Children(func() {
		ui.Show(func() bool {
			if svgMemo.Get() == nil {
				return false
			}
			tok := tokens.Get()
			_, draw := menucore.ResolveGlyphHaloOpacity(
				readers.Flag(highlighted),
				tok.Traits.SuppressShadows,
				tok.Mode == theme.AppearanceDark,
			)
			return draw
		}, func() {
			ui.Dynamic(func() {
				svg := svgMemo.Get()
				if svg == nil {
					return
				}
				ui.Icon(svg).Style(
					s.Position(s.Absolute),
					s.Top(0),
					s.InsetStart(0),
					s.Width(size),
					s.Height(size),
					s.Blur(1.6),
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						op, _ := menucore.ResolveGlyphHaloOpacity(
							readers.Flag(highlighted),
							tok.Traits.SuppressShadows,
							tok.Mode == theme.AppearanceDark,
						)
						return s.Of(s.TextColor(ink.Get()), s.Opacity(op))
					}),
				).AccessHidden(true)
			})
		})
		ui.Dynamic(func() {
			svg := svgMemo.Get()
			if svg == nil {
				return
			}
			ui.Icon(svg).Style(
				s.Width(size),
				s.Height(size),
				s.TextColor(func() s.Color { return ink.Get() }),
			).AccessHidden(true)
		})
	})
}
