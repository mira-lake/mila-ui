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
// animation schedules frames. icon must be static or deduplicated with
// memoIcon, because it is read directly by the halo and both glyph nodes.
func menuGlyph(
	icon ui.Reader[*ui.SVG],
	size float32,
	ink func() s.Color,
	highlighted ui.Reader[bool],
	tokens ui.Reader[*theme.Tokens],
) {
	haloOpacity := ui.NewMemo(func() float32 {
		if icon.Get() == nil {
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
				svg := icon.Get()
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
						return s.Of(s.TextColor(ink()), s.Opacity(haloOpacity.Get()))
					}),
				).AccessHidden(true)
			})
		})
		ui.Dynamic(func() {
			svg := icon.Get()
			if svg == nil {
				return
			}
			ui.Icon(svg).Style(
				s.Width(size),
				s.Height(size),
				s.TextColor(ink),
			).AccessHidden(true)
		})
	})
}

func memoIcon(read func() *ui.SVG) ui.Reader[*ui.SVG] {
	return readers.MemoFunc(read, func(a, b *ui.SVG) bool { return a == b })
}
