package button

import (
	"github.com/egoist/mygo/ui"
)

// PixelButtonOptions selects content for a pixel-field action. Style.Busy is
// the host-owned running state; the field paints it without changing content,
// size or position.
type PixelButtonOptions struct {
	Style         ButtonStyle
	Icon, EndIcon *ui.SVG
}

// PixelButton builds a native action with a quiet pixel-field face. At rest it
// keeps a faint cell texture; pointer proximity, presses and Busy animate paint
// only. Busy blocks activation and never claims progress or success. Reduced
// motion keeps a static texture and outline. Set c.Key before construction.
func PixelButton(c *ui.Context, label string, o PixelButtonOptions) ui.Element {
	b := Button(c, label, ButtonOptions{Style: o.Style, Icon: o.Icon, EndIcon: o.EndIcon})
	t := c.Theme()
	f := ui.Local(b, pixelFieldKey{}, func() pixelField { return pixelField{} })
	f.base, f.lit = pixelFieldInk(t, o.Style)
	f.radius = t.Radius
	f.prepare(c, b, o.Style)
	b.Draw(func(p *ui.Painter, r ui.Rect) { f.paint(p, r) })
	// A reduced-motion Busy state keeps the family's static outline, since the
	// field itself no longer moves.
	if o.Style.Busy && (o.Style.ReduceMotion || c.Preferences().ReduceMotion) {
		buttonProgress(c, b, o.Style)
	}
	return b
}

// pixelFieldInk keeps the rest texture an ink tint, while light neutral faces
// use the accent for lit cells so activity reads as light rather than specks.
func pixelFieldInk(t *ui.Theme, style ButtonStyle) (base, lit ui.Color) {
	switch style.Variant {
	case Primary:
		return t.AccentText, t.AccentText
	case Danger:
		return t.Danger, t.Danger
	default:
		if t.Dark {
			return t.Text, t.Text
		}
		return t.Text, t.Accent
	}
}
