package recorder

import (
	"github.com/mira-lake/mila-ui/ui/motion"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const waveformBars = 56

const waveformStep = float32(4)

type waveformMotion struct {
	from, target, past [waveformBars]float32
	count, pastCount   int
	changed            time.Time
	duration           time.Duration
	period             time.Duration
	scrollStart        float32 // Remaining travel in sample slots, not DIPs.
	morph              bool
}

func (m *waveformMotion) progress(now time.Time) float32 {
	if m.duration <= 0 {
		return 1
	}
	return min(max(float32(now.Sub(m.changed))/float32(m.duration), 0), 1)
}

func (m *waveformMotion) offset(now time.Time) float32 {
	return m.scrollStart * (1 - m.progress(now))
}

func (m *waveformMotion) values(now time.Time) [waveformBars]float32 {
	if !m.morph {
		return m.target
	}
	a := m.progress(now)
	a = 1 - (1-a)*(1-a)
	var values [waveformBars]float32
	for i := range values {
		values[i] = m.from[i] + (m.target[i]-m.from[i])*a
	}
	return values
}

func (m *waveformMotion) update(next [waveformBars]float32, count int, now time.Time) {
	offset := m.offset(now)
	// An overlapping history appends new columns. Move the columns themselves;
	// interpolating every fixed slot into its neighbor makes old peaks twitch.
	shift := 0
	for n := max(1, count-m.count); n <= min(count-1, waveformBars/2); n++ {
		overlap := count - n
		match := true
		for i := 0; i < overlap; i++ {
			if m.target[waveformBars-overlap+i] != next[waveformBars-count+i] {
				match = false
				break
			}
		}
		if match {
			shift = n
			break
		}
	}
	if shift > 0 {
		// Track time per captured column, not time per arriving packet. A
		// delayed packet can contain several columns without speeding up the
		// whole trace to finish another fixed-duration tween.
		interval := now.Sub(m.changed)
		if !m.morph && m.duration > 0 && interval > 0 && interval <= time.Duration(shift)*250*time.Millisecond {
			if m.period == 0 {
				m.period = interval / time.Duration(shift)
			} else {
				// Average roughly eight columns to absorb packet-size jitter
				// while finding the live cadence promptly after startup.
				m.period = (7*m.period + interval) / time.Duration(7+shift)
			}
		}
		// Keep a bounded tail until its columns leave the clipping window.
		dropped := m.count + shift - count
		keep := min(m.pastCount, waveformBars-dropped)
		copy(m.past[:keep], m.past[m.pastCount-keep:m.pastCount])
		copy(m.past[keep:keep+dropped], m.target[waveformBars-m.count:waveformBars-m.count+dropped])
		m.pastCount = keep + dropped
		m.scrollStart = offset + float32(shift)
		m.morph = false
		period := m.period
		if period <= 0 {
			period = 90 * time.Millisecond
		}
		m.duration = time.Duration(float64(period) * float64(m.scrollStart))
	} else {
		// A replacement snapshot is not a history append. Preserve the existing
		// amplitude transition for callers that edit supplied samples in place.
		m.from = m.values(now)
		m.pastCount, m.scrollStart = 0, offset
		m.morph = true
		m.period, m.duration = 0, 90*time.Millisecond
	}
	m.target, m.count, m.changed = next, count, now
}

func waveform(c *ui.Context, samples []float32, reduced, paused, reset bool, metrics recorderMetrics, tok *theme.Tokens) {
	interactivePace := motion.PaceOf(c, motion.CadenceInteractive)
	root := ui.Box(c).Grow(1).MinWidth(0).Height(metrics.waveformHeight).ClipX().AccessHidden(true)
	muted, ink := tok.Chart.Grid, tok.Text.Primary
	if tok.HighContrast || c.Preferences().HighContrast {
		muted = tok.Chart.Baseline
	}
	var next [waveformBars]float32
	n := min(len(samples), waveformBars)
	for i, value := range samples[len(samples)-n:] {
		if !uimath.IsFinite(value) {
			value = 0
		}
		next[waveformBars-n+i] = min(max(value, 0), 1)
	}
	m := ui.Local(root, "waveform", func() waveformMotion {
		return waveformMotion{target: next, count: n, changed: c.Now()}
	})
	if reduced || reset {
		*m = waveformMotion{target: next, count: n, changed: c.Now()}
	} else if next != m.target || n != m.count {
		m.update(next, n, c.Now())
	}
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		if !rectVisible(p, r) {
			return
		}
		now := p.Now()
		values, offset := m.target, float32(0)
		if !paused {
			values, offset = m.values(now), m.offset(now)*waveformStep
		}
		left := max(r.X, r.X+r.W-waveformBars*waveformStep)
		fade := func(x float32) float32 { return min(1, max(0, (x+2-left)/12)) }
		// Silence is a stationary rail, not another row of travelling particles.
		for i := 0; i < min(waveformBars, int((r.W+2)/waveformStep)); i++ {
			x := r.X + r.W - 2 - float32(i)*waveformStep
			p.Fill(ui.Rect{X: x, Y: r.Y + r.H/2 - 1, W: 2, H: 2}, muted.Alpha(fade(x)), 1)
		}
		columns := m.count
		if m.morph {
			columns = waveformBars
		}
		dataLeft := max(left, r.X+r.W-float32(columns)*waveformStep)
		p.Clip(ui.Rect{X: dataLeft, Y: r.Y, W: r.X + r.W - dataLeft, H: r.H}, 0, func() {
			for i := 0; i < columns+m.pastCount; i++ {
				x := r.X + r.W - 2 - float32(i)*waveformStep + offset
				if x+2 <= dataLeft || x >= r.X+r.W {
					continue
				}
				value := float32(0)
				if i < columns {
					value = values[waveformBars-1-i]
				} else {
					value = m.past[m.pastCount-1-(i-columns)]
				}
				height := value * metrics.waveformAmp
				if height <= 2 {
					continue
				}
				color := muted.Mix(ink, min(1, value/.22)).Alpha(fade(x))
				p.Fill(ui.Rect{X: x, Y: r.Y + (r.H-height)/2, W: 2, H: height}, color, 1)
			}
		})
		if !reduced && !paused && m.progress(now) < 1 {
			motion.RequestFrame(p, interactivePace)
		}
	})
}
