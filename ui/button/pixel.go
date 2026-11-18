package button

import (
	"github.com/egoist/mygo/ui"
)

// PixelMotion selects the shape of the brief pixel response to input.
type PixelMotion uint8

const (
	// PixelRipple spreads a circular wave from the input origin.
	PixelRipple PixelMotion = iota
	// PixelThread traces a fine horizontal line through the input origin.
	PixelThread
	// PixelDiamond unfolds a diamond along the grid axes.
	PixelDiamond
	// PixelStars lights scattered bright cells near the input origin.
	PixelStars
)

// PixelButtonOptions selects content for a pixel-field action. Style.Busy is
// the host-owned running state; the field paints it without changing content,
// size or position.
type PixelButtonOptions struct {
	Motion        PixelMotion
	Style         ButtonStyle
	Icon, EndIcon *ui.SVG
}

// PixelButton builds a native action with a quiet pixel-field face. At rest it
// keeps a faint cell texture; pointer proximity, presses and Busy animate paint
// only. Busy blocks activation and never claims progress or success. Reduced
// motion keeps a static texture and outline. Set c.Key before construction.
func PixelButton(c *ui.Context, label string, o PixelButtonOptions) ui.Element {
	b := ui.Button(c, "")
	// Read inherited availability before StyleButton disables a merely busy face.
	disabled := o.Style.Disabled || b.IsDisabled()
	StyleButton(c, b, o.Style).Label(label)
	RenderContent(c, b, label, ButtonOptions{Style: o.Style, Icon: o.Icon, EndIcon: o.EndIcon})
	if o.Style.IconOnly {
		b.Tooltip(label)
	}
	t := c.Theme()
	reduced := o.Style.ReduceMotion || c.Preferences().ReduceMotion
	f := ui.Local(b, pixelFieldKey{}, func() pixelField { return pixelField{} })
	f.base, f.lit = pixelFieldInk(t, o.Style)
	f.motion = o.Motion
	f.radius = t.Radius
	f.prepare(c.Now(), b, o.Style.Busy, reduced || disabled)
	b.Draw(func(p *ui.Painter, r ui.Rect) { f.paint(p, r) })
	// A reduced-motion Busy state keeps the family's static outline, since the
	// field itself no longer moves.
	if o.Style.Busy && reduced {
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
