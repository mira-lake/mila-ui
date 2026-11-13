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
	muted := c.Theme().TextMuted.Alpha(.35)
	if c.Preferences().HighContrast {
		muted = c.Theme().TextMuted.Alpha(.65)
	}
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
		count := min(waveformBars, int((r.W+2)/4))
		for i := 0; i < count; i++ {
			value := values[waveformBars-1-i]
			height := max(2, value*25)
			x := r.X + r.W - 2 - float32(i)*4
			color := muted.Mix(ink, min(1, max(0, value/.22)))
			fade := min(1, .4+.2*float32(count-1-i))
			p.Fill(ui.Rect{X: x, Y: r.Y + (r.H-height)/2, W: 2, H: height}, color.Alpha(fade), 1)
		}
		if !reduced && p.Now().Sub(m.changed) < 90*time.Millisecond {
			p.AnimationFrameRate(60)
		}
	})
}
