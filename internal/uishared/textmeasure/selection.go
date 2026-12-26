package textmeasure

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ShapeRichText shapes spans under base at width (clamping negative widths to 0
// for unbounded single-line shaping) and returns MyGo's *ui.TextLayout.
func ShapeRichText(c *ui.Context, spans []ui.Span, base s.Attr, width float32, rtl bool) *ui.TextLayout {
	if len(spans) == 0 {
		return nil
	}
	if width < 0 {
		width = 0
	}
	if c != nil && !rtl {
		return c.ShapeRichText(spans, base, width)
	}
	if c != nil {
		// Only the package-level shaper accepts a direction. Supply the
		// window defaults for fields left unset, including explicit zeros.
		env := ui.Untrack(func() envKey {
			env, _ := resolveMeasurement(c, Key{})
			return env
		})
		style := s.Resolve(base)
		if style.Font() == "" && env.font != "" {
			base = s.Of(base, s.Font(env.font))
		}
		if style.FontSize() == 0 {
			base = s.Of(base, s.FontSize(env.fontSize))
		}
	}
	return ui.ShapeRichTextWith(spans, base, ui.TextShape{Width: width, RTL: rtl})
}

// SelectionRectsForRunes returns the selection rectangles covering the
// half-open rune interval [start, end) in lay.
func SelectionRectsForRunes(lay *ui.TextLayout, start, end int) []ui.Rect {
	if lay == nil || end <= start {
		return nil
	}
	if start < 0 {
		start = 0
	}
	if n := len(lay.Runes); end > n {
		end = n
	}
	if end <= start {
		return nil
	}
	raw := lay.Selection(start, end)
	if len(raw) == 0 {
		return nil
	}
	out := make([]ui.Rect, len(raw))
	for i, rr := range raw {
		out[i] = ui.Rect{X: rr.X, Y: rr.Y, W: rr.W, H: rr.H}
	}
	return out
}
