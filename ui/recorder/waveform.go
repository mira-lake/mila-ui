package recorder

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

const waveformBars = 56

type waveformMotion struct {
	from, target [waveformBars]float32
	changed      time.Time
}

func (m *waveformMotion) values(now time.Time) [waveformBars]float32 {
	a := min(max(float32(now.Sub(m.changed))/float32(90*time.Millisecond), 0), 1)
	a = 1 - (1-a)*(1-a)
	var values [waveformBars]float32
	for i := range values {
		values[i] = m.from[i] + (m.target[i]-m.from[i])*a
	}
	return values
}

func waveform(c *ui.Context, samples []float32, reduced bool, ink ui.Color) {
	root := ui.Box(c).Grow(1).MinWidth(0).Height(28).ClipX().AccessHidden(true)
	m := ui.Local(root, "waveform", func() waveformMotion { return waveformMotion{} })
	var next [waveformBars]float32
	n := min(len(samples), waveformBars)
	for i, value := range samples[len(samples)-n:] {
		if math.IsNaN(float64(value)) || math.IsInf(float64(value), 0) {
			value = 0
		}
		next[waveformBars-n+i] = min(max(value, 0), 1)
	}
	if next != m.target {
		m.from, m.target, m.changed = m.values(c.Now()), next, c.Now()
	}
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		values := m.target
		if !reduced {
			values = m.values(p.Now())
		}
		count := min(waveformBars, int((r.W+2)/5))
		for i := 0; i < count; i++ {
			value := values[waveformBars-1-i]
			height := max(1.5, value*26)
			x := r.X + r.W - 3 - float32(i)*5
			p.Fill(ui.Rect{X: x, Y: r.Y + (r.H-height)/2, W: 3, H: height}, ink, 1.5)
		}
		if !reduced && p.Now().Sub(m.changed) < 90*time.Millisecond {
			p.AnimationFrameRate(60)
		}
	})
}

func processingLabel(c *ui.Context, label string, reduced bool) {
	ink, base := c.Theme().Text, c.Theme().TextMuted
	// Keep native text sizing and semantics. Painter.Text uses this same
	// default font; clips only tint a moving band, without moving the glyphs.
	ui.Text(c, label).Font("").FontSize(13).TextColor(ui.Transparent).
		Grow(1).MinWidth(0).SingleLine().ClipX().Role(ui.RoleStatus).
		Busy(true).Draw(func(p *ui.Painter, r ui.Rect) {
		p.Text(r.X, r.Y, label, 13, base)
		if reduced {
			return
		}
		phase := float32(p.Now().UnixMilli()%1400) / 1400
		center := -32 + phase*(r.W+64)
		for i := -4; i <= 4; i++ {
			x := r.X + center + float32(i)*6
			color := base.Mix(ink, 1-float32(max(i, -i))/5)
			p.Clip(ui.Rect{X: x, Y: r.Y, W: 6, H: r.H}, 0, func() {
				p.Text(r.X, r.Y, label, 13, color)
			})
		}
		p.AnimationFrameRate(30)
	})
}
