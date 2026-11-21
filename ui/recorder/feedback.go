package recorder

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func processingLabel(c *ui.Context, label string, reduced, paused bool, started time.Time, right bool, metrics recorderMetrics, tok *theme.Tokens) {
	ink, base := tok.Text.Primary, tok.Text.Muted
	// The flexible slot aligns a content-sized label beside the time. The
	// shimmer travels over those glyphs rather than the empty signal slot.
	slot := ui.Row(c).Grow(1).MinWidth(0).Justify(ui.End).AlignItems(ui.Center)
	if right {
		slot.Justify(ui.Start)
	}
	slot.Children(func() {
		ui.Text(c, label).Font("").FontSize(metrics.busyFontSize).TextColor(ui.Transparent).
			MinWidth(0).SingleLine().ClipX().Role(ui.RoleStatus).Busy(true).
			Draw(func(p *ui.Painter, r ui.Rect) {
				if !rectVisible(p, r) {
					return
				}
				p.Text(r.X, r.Y, label, metrics.busyFontSize, base)
				if reduced || paused {
					return
				}
				phase := float32(max(0, p.Now().Sub(started))%(1200*time.Millisecond)) / float32(1200*time.Millisecond)
				center := -18 + phase*(r.W+48)
				for i := -4; i <= 4; i++ {
					x := r.X + center + float32(i)*6
					if x+6 <= r.X || x >= r.X+r.W {
						continue
					}
					color := base.Mix(ink, 1-float32(max(i, -i))/5)
					p.Clip(ui.Rect{X: x, Y: r.Y, W: 6, H: r.H}, 0, func() { p.Text(r.X, r.Y, label, metrics.busyFontSize, color) })
				}
				p.AnimationFrameRate(30)
			})
	})
}
