package button

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceinput"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func toggleFace(c *ui.Context, value *bool, style Style, progress bool) ui.Element {
	if style.Busy && progress {
		return motionButtonBase(c, true).Role(ui.RoleToggleButton).Checked(*value)
	}
	return choiceinput.Toggle(c, value, style.Disabled || style.Busy)
}

// ToggleButton is a persistent on/off button, using native toggle semantics.
// The caller owns on. Observe Changed/OnChange; do not invert it again in OnClick.
func ToggleButton(c *ui.Context, on *bool, label string, o Options) ui.Element {
	o.Style.Selected = false
	b := toggleFace(c, on, o.Style, o.Progress)
	unavailable := o.Style.Disabled || b.IsDisabled()
	styleContentButton(c, b, o).Label(label)
	if *on {
		tok := theme.TokensOf(c)
		if unavailable {
			b.BorderColor(tok.Disabled.Text)
		} else if tok.Mode == theme.AppearanceBlack {
			edge := tok.Text.Primary
			if !b.IsDisabled() && !o.Style.Busy && b.Pressed() {
				edge = tok.Selection.Border
			}
			b.Background(tok.Surface.Canvas).TextColor(tok.Text.Primary).FontWeight(600).Border(theme.BorderWidthBase, edge)
			if !b.IsDisabled() && !o.Style.Busy && (b.Hovered() || b.Pressed()) {
				b.Gradient(tok.Surface.Canvas, tok.Surface.Canvas, 0)
			}
		} else {
			fill := tok.Selection.Surface
			if !b.IsDisabled() && !o.Style.Busy {
				switch {
				case b.Pressed():
					fill = tok.Selection.SurfacePressed
				case b.Hovered():
					fill = tok.Selection.SurfaceHover
				}
			}
			b.Background(fill).TextColor(tok.Selection.Text).Border(theme.BorderWidthBase, tok.Selection.Border)
		}
	}
	RenderContent(c, b, label, o)
	if o.Style.IconOnly {
		b.Tooltip(label)
	}
	return b
}

// ButtonMode describes one complete presentation of an in-place mode switch.
type ButtonMode struct {
	Label   string
	Icon    *ui.SVG
	Variant Variant
}

// ModeButton shows exactly one of two modes at the same position. Clicking or
// pressing Space switches the caller-owned second value. Native toggle semantics
// expose the second mode as pressed; the accessible name describes both current
// and next modes. This is not a segmented choice or a menu. Width accommodates
// both modes to keep neighboring controls still. Key before calling.
func ModeButton(c *ui.Context, second *bool, first, alternate ButtonMode, style Style) ui.Element {
	current, next := first, alternate
	if *second {
		current, next = alternate, first
	}
	style.Variant = current.Variant
	style.IconOnly = false
	style.Selected = false
	o := Options{Style: style, Icon: current.Icon, Progress: first.Icon != nil || alternate.Icon != nil}
	b := styleContentButton(c, toggleFace(c, second, style, o.Progress), o).
		Label(i18n.Text(c, "modeSwitch", map[string]any{"current": current.Label, "next": next.Label})).
		Tooltip(i18n.Text(c, "modeHint", map[string]any{"current": current.Label, "next": next.Label}))
	// Match the actual text styling rather than estimating string length.
	width := float32(0)
	padding, gap := sizeSpacing(style.Size, c.Theme())
	fontSize := buttonFontSize(theme.TokensOf(c), style)
	for _, mode := range [2]ButtonMode{first, alternate} {
		w, _ := c.MeasureText(0, ui.Span{Text: mode.Label, Font: c.Theme().Font, Size: fontSize, Weight: 500})
		if first.Icon != nil || alternate.Icon != nil {
			w += style.Size.IconSize() + gap
		}
		width = max(width, w+2*padding+2)
	}
	b.MinWidth(width)
	RenderContent(c, b, current.Label, o)
	return b
}
