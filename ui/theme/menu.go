package theme

import s "github.com/egoist/mygo/style"

// MenuRowSurface returns the fill for a floating menu row. Pressed takes
// precedence over highlighted (pointer hover or keyboard focus). Selected
// rows, resting rows, and light and black appearances use InteractiveSurface.
// Neutral dark feedback lifts the panel toward warm gray, capped at the
// luminance of the resting selection.
func (tok Tokens) MenuRowSurface(selected, highlighted, pressed bool) s.Color {
	if tok.Mode != AppearanceDark || selected || (!highlighted && !pressed) {
		return tok.InteractiveSurface(selected, highlighted, pressed)
	}

	panel := tok.Surface.OverlayOpaque
	selection := Composite(tok.Selection.Surface, panel)
	ratio := 1.28
	if pressed {
		ratio = 1.387
	}
	limit := min((RelativeLuminance(panel)+0.05)*ratio-0.05, RelativeLuminance(selection))
	// Search the rounded colors so quantization cannot overshoot the selection.
	lo, hi := float32(0), float32(1)
	fill := panel
	for range 10 {
		mid := (lo + hi) / 2
		candidate := panel.Mix(rgbC2BFB6, mid)
		if RelativeLuminance(candidate) <= limit {
			lo, fill = mid, candidate
		} else {
			hi = mid
		}
	}
	return fill
}
