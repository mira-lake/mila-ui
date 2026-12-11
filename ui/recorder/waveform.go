package recorder

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/recordercore"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type waveformMotion struct {
	core recordercore.WaveformMotion
}

func (m *waveformMotion) update(next [recordercore.WaveformBars]float32, count int, now time.Time) {
	m.core.Update(next, count, now, recordercore.WaveformTiming{
		MaxIntervalPerColumn: 250 * time.Millisecond,
		DefaultPeriod:        90 * time.Millisecond,
		MorphDuration:        90 * time.Millisecond,
	})
}

func waveform(c *ui.Context, samples []float32, reduced, paused, reset bool, metrics recorderMetrics, tok *theme.Tokens) {
	interactivePace := motion.PaceOf(c, motion.CadenceInteractive)
	root := ui.Box(c).Grow(1).MinWidth(0).Height(metrics.WaveformHeight).ClipX().AccessHidden(true)
	muted, ink := tok.Chart.Grid, tok.Text.Primary
	if tok.HighContrast || c.Preferences().HighContrast {
		muted = tok.Chart.Baseline
	}
	next, n := recordercore.NormalizeSamples(samples)
	now := c.Now()
	m := ui.Local(root, "waveform", func() waveformMotion {
		var wm waveformMotion
		wm.core.Reset(next, n, now)
		return wm
	})
	if reduced || reset {
		m.core.Reset(next, n, now)
	} else if m.core.Changed(next, n) {
		m.update(next, n, now)
	}
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		if !rectVisible(p, r) {
			return
		}
		var frame recordercore.WaveformFrame
		recordercore.BuildWaveformFrame(&frame, &m.core, toCoreRect(r), metrics.WaveformAmp, p.Now(), reduced, paused)
		// Silence is a stationary rail, not another row of travelling particles.
		for i := range frame.RailCount {
			dot := frame.Rail[i]
			p.Fill(fromCoreRect(dot.Rect), muted.Alpha(dot.Alpha), 1)
		}
		if frame.BarCount > 0 {
			p.Clip(fromCoreRect(frame.Clip), 0, func() {
				for i := range frame.BarCount {
					bar := frame.Bars[i]
					p.Fill(fromCoreRect(bar.Rect), muted.Mix(ink, bar.InkMix).Alpha(bar.Alpha), 1)
				}
			})
		}
		if frame.NeedsFrame {
			motion.RequestFrame(p, interactivePace)
		}
	})
}
