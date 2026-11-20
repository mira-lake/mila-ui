package button

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ToggleButton is a persistent on/off button, using native toggle semantics.
// The caller owns on. Observe Changed/OnChange; do not invert it again in OnClick.
func ToggleButton(c *ui.Context, on *bool, label string, o ButtonOptions) ui.Element {
	b := StyleButton(c, ui.ToggleBase(c, on), o.Style).Label(label)
	if *on {
		t := c.Theme()
		ink := t.AccentPressed
		if t.Dark {
			ink = t.Focus
		}
		alpha := float32(.14)
		if !b.IsDisabled() {
			if b.Pressed() {
				alpha = .3
			} else if b.Hovered() {
				alpha = .22
			}
		}
		if theme.ModeOf(t) == theme.AppearanceBlack && (o.Style.Variant == Neutral || o.Style.Variant == Quiet) {
			b.Background(t.Background).TextColor(t.Text).Border(1, t.Focus)
		} else {
			b.Background(t.Accent.Alpha(alpha)).TextColor(ink).Border(1, t.Accent.Alpha(.5))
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
func ModeButton(c *ui.Context, second *bool, first, alternate ButtonMode, style ButtonStyle) ui.Element {
	current, next := first, alternate
	if *second {
		current, next = alternate, first
	}
	style.Variant = current.Variant
	style.IconOnly = false
	b := StyleButton(c, ui.ToggleBase(c, second), style).
		Label(i18n.Text(c, "modeSwitch", map[string]any{"current": current.Label, "next": next.Label})).
		Tooltip(i18n.Text(c, "modeHint", map[string]any{"current": current.Label, "next": next.Label}))
	// Match the actual text styling rather than estimating string length.
	width := float32(0)
	padding, gap := style.Size.spacing(c.Theme())
	for _, mode := range []ButtonMode{first, alternate} {
		w, _ := c.MeasureText(0, ui.Span{Text: mode.Label, Font: c.Theme().Font, Size: c.Theme().FontSize, Weight: 500})
		if first.Icon != nil || alternate.Icon != nil {
			w += style.Size.IconSize() + gap
		}
		width = max(width, w+2*padding+2)
	}
	b.MinWidth(width)
	RenderContent(c, b, current.Label, ButtonOptions{Style: style, Icon: current.Icon, Progress: first.Icon != nil || alternate.Icon != nil})
	return b
}
