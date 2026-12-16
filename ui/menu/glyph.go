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
	haloOpacity := ui.NewMemo(func() float32 {
		if svgMemo.Get() == nil {
			return 0
		}
		tok := tokens.Get()
		op, draw := menucore.ResolveGlyphHaloOpacity(
			readers.Flag(highlighted),
			tok.Shadow.Subtle.Color.A == 0,
			tok.Mode == theme.AppearanceDark,
		)
		if !draw {
			return 0
		}
		return op
	})
	ui.Box().Style(s.Width(size), s.Height(size), s.NoShrink(true)).AccessHidden(true).Children(func() {
		ui.Show(func() bool { return haloOpacity.Get() > 0 }, func() {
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
						return s.Of(s.TextColor(ink.Get()), s.Opacity(haloOpacity.Get()))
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
