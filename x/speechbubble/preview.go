package speechbubble

import (
	"unicode"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
)

// measurePreview trims trailing blank lines only when text overflows.
// Preserve the full preview budget when every preview line is blank.
func measurePreview(c *ui.Context, text string, style s.Attr, width float32, maxLines int) (float32, bool) {
	layout := c.ShapeText(text, style, width)
	if len(layout.Lines) <= maxLines {
		return 0, false
	}
	for row := maxLines - 1; row >= 0; row-- {
		line := &layout.Lines[row]
		for i := max(0, line.Start); i < min(len(layout.Runes), line.End); i++ {
			if !unicode.IsSpace(layout.Runes[i]) {
				return line.Y + line.Height, row < maxLines-1
			}
		}
	}
	return 0, false
}

// paintFadeOverlay paints a bottom-edge vertical fade gradient into r over
// clipped preview content when bg resolves to an opaque color and both alpha
// and height are positive.
func paintFadeOverlay(p *ui.Painter, r ui.Rect, bg s.Color, alpha, height float32) {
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
