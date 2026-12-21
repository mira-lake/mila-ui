// Package disclosure provides clipped preview measurement and fade-overlay
// helpers for line-clamped text disclosures.
package disclosure

import (
	"unicode"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
)

// PreviewMetrics describes the measured full and folded preview heights for
// line-clamped text disclosures.
type PreviewMetrics struct {
	// Primed reports whether text shaping ran with positive constraints.
	Primed bool
	// Overflow reports whether shaped text exceeds the requested preview line count.
	Overflow bool
	// Trimmed reports whether whitespace-only trailing preview lines were dropped.
	Trimmed bool
	// Width is the wrap width passed to shaping.
	Width float32
	// PreviewHeight is the folded clip height in DIP.
	PreviewHeight float32
	// FadeHeight is the height of the bottom preview line used for fade masking.
	FadeHeight float32
	// FullHeight is the unclipped shaped height in DIP.
	FullHeight float32
}

// MeasurePreview shapes text at width using style and computes folded preview
// metrics capped to maxLines. When Overflow is true, trailing whitespace-only
// lines within the preview budget are trimmed while preserving the budget if
// every preview line is blank.
func MeasurePreview(c *ui.Context, text string, style s.Attr, width float32, maxLines int) PreviewMetrics {
	if c == nil || maxLines <= 0 {
		return PreviewMetrics{Width: width}
	}
	layout := c.ShapeText(text, style, width)
	lines := layout.Lines
	m := PreviewMetrics{
		Primed:     true,
		Width:      width,
		FullHeight: layout.Height,
		Overflow:   len(lines) > maxLines,
	}
	if len(lines) == 0 {
		return m
	}

	budgetLast := min(maxLines, len(lines)) - 1
	last := budgetLast
	if m.Overflow {
	search:
		for row := budgetLast; row >= 0; row-- {
			line := &lines[row]
			stop := min(len(layout.Runes), line.End)
			for i := max(0, line.Start); i < stop; i++ {
				if !unicode.IsSpace(layout.Runes[i]) {
					last = row
					break search
				}
			}
		}
		if last < budgetLast {
			m.Trimmed = true
		}
	}
	m.FadeHeight = lines[last].Height
	m.PreviewHeight = lines[last].Y + m.FadeHeight
	return m
}

// PaintFadeOverlay paints a bottom-edge vertical fade gradient into r over
// clipped preview content when bg resolves to an opaque color and both alpha
// and height are positive.
func PaintFadeOverlay(p *ui.Painter, r ui.Rect, bg s.Color, alpha, height float32) {
	if p == nil || alpha <= 0 || height <= 0 || r.W <= 0 || r.H <= 0 || !bg.IsSet() {
		return
	}
	if alpha > 1 {
		alpha = 1
	}
	resolved := paintutil.Color(p.Theme(), bg)
	if resolved.A != 255 {
		return
	}
	h := min(height, r.H)
	if h <= 0 {
		return
	}
	band := ui.Rect{X: r.X, Y: r.Y + r.H - h, W: r.W, H: h}
	p.FillGradient(band, ui.LinearGradient{
		From:  paintutil.TransparentOf(resolved),
		To:    resolved.Alpha(alpha),
		Angle: 180,
	}, 0)
}
