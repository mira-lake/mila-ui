package menu

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/menucore"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// menuGlyph keeps the sharp stroke above a small, decorative halo. Only the
// highlighted native row mounts the blurred copy in light and dark. No animation
// schedules frames.
func menuGlyph(c *ui.Context, icon *ui.SVG, size float32, ink ui.Color, highlighted bool) {
	tok := theme.TokensOf(c)
	opacity, drawHalo := menucore.ResolveGlyphHaloOpacity(highlighted, tok.Traits.SuppressShadows, tok.Mode == theme.AppearanceDark)
	ui.Box(c).Size(size, size).Shrink(0).AccessHidden(true).Children(func() {
		if drawHalo {
			c.Key("halo")
			ui.Icon(c, icon).Absolute().Top(0).Start(0).Size(size, size).
				TextColor(ink).Blur(1.6).Opacity(opacity).AccessHidden(true)
		}
		c.Key("stroke")
		ui.Icon(c, icon).Size(size, size).TextColor(ink).AccessHidden(true)
	})
}
