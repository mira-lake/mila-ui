package recorder

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/recordercore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type waveformState struct {
	core recordercore.WaveformMotion
}

var waveformTiming = recordercore.WaveformTiming{
	MaxIntervalPerColumn: 250 * time.Millisecond,
	DefaultPeriod:        90 * time.Millisecond,
	MorphDuration:        90 * time.Millisecond,
}

func (m *waveformState) update(next [recordercore.WaveformBars]float32, count int, now time.Time) {
	m.core.Update(next, count, now, waveformTiming)
}

type waveformInput struct {
	samples  [recordercore.WaveformBars]float32
	count    int
	resetSeq uint64
	reduced  bool
	paused   bool
}

func waveform(
	c *ui.Context,
	readInput func() waveformInput,
	readMetrics func() recorderMetrics,
	tokens ui.Reader[*theme.Tokens],
) {
	interactivePace := motion.PaceOf(motion.CadenceInteractive)
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()

	root := ui.Box().Style(
		s.Grow(1),
		s.MinWidth(0),
		s.Height(func() float32 { return readMetrics().WaveformHeight }),
		s.Overflow(s.ClipX),
	).AccessHidden(true)

	inView := root.InView(ui.InViewOptions{})
	paintutil.RepaintOnWindowState(root)

	pacer := newPaintPacer(c, func() ui.Element { return root })

	var initIn waveformInput
	readers.Untrack(func() { initIn = readInput() })
	var wm waveformState
	wm.core.Reset(initIn.samples, initIn.count, c.Now())

	var (
		pending      bool
		pendingNext  [recordercore.WaveformBars]float32
		pendingCount int
		lastResetSeq = initIn.resetSeq
		curReduced   = initIn.reduced
		curPaused    = initIn.paused
		curAmp       = sampleMetrics(readMetrics).WaveformAmp
		curHighContr = ui.Untrack(func() bool { return c.Preferences().HighContrast })
		seenInView   = false
		firstWatch   = true
	)

	readers.WatchFunc(func() struct {
		in  waveformInput
		amp float32
		tok *theme.Tokens
		iv  bool
		hc  bool
	} {
		return struct {
			in  waveformInput
			amp float32
			tok *theme.Tokens
			iv  bool
			hc  bool
		}{
			in:  readInput(),
			amp: readMetrics().WaveformAmp,
			tok: tokens.Get(),
			iv:  inView.Get(),
			hc:  c.Preferences().HighContrast,
		}
	}, func(next, prev struct {
		in  waveformInput
		amp float32
		tok *theme.Tokens
		iv  bool
		hc  bool
	}) {
		curReduced = next.in.reduced
		curPaused = next.in.paused
		curAmp = next.amp
		curHighContr = next.hc
		wasSeen := seenInView
		if next.iv {
			seenInView = true
		}
		if firstWatch {
			firstWatch = false
			return
		}

		reset := next.in.resetSeq != lastResetSeq
		lastResetSeq = next.in.resetSeq
		snapNow := curReduced || curPaused || reset || winHidden.Peek() || !winActive.Peek() || !next.iv

		if reset || curReduced {
			changed := reset || wm.core.Changed(next.in.samples, next.in.count) || pending
			pending = false
			wm.core.Reset(next.in.samples, next.in.count, c.Now())
			pacer.stop()
			if changed || next.tok != prev.tok || next.amp != prev.amp {
				root.Repaint()
			}
			return
		}

		if curPaused || winHidden.Peek() || !winActive.Peek() || !next.iv {
			pacer.stop()
			if wm.core.Changed(next.in.samples, next.in.count) || pending {
				pending = false
				wm.core.Reset(next.in.samples, next.in.count, c.Now())
			}
			if next.iv && !winHidden.Peek() {
				root.Repaint()
			}
			return
		}

		if wm.core.Changed(next.in.samples, next.in.count) {
			if snapNow {
				pending = false
				wm.core.Reset(next.in.samples, next.in.count, c.Now())
			} else {
				pending = true
				pendingNext = next.in.samples
				pendingCount = next.in.count
			}
			root.Repaint()
			return
		}

		reentered := wasSeen && !prev.iv && next.iv
		if next.tok != prev.tok || next.amp != prev.amp || reentered || (prev.in.paused && !next.in.paused) {
			root.Repaint()
		}
	}, nil)

	root.Draw(func(p *ui.Painter, r ui.Rect) {
		if !rectVisible(p, r) {
			pacer.stop()
			if pending {
				pending = false
				wm.core.Reset(pendingNext, pendingCount, p.Now())
			}
			return
		}
		paused := curPaused || p.Disabled() || winHidden.Peek() || !winActive.Peek()
		reduced := curReduced || p.ReduceMotion()
		now := p.Now()
		if pending {
			pending = false
			if reduced || paused {
				wm.core.Reset(pendingNext, pendingCount, now)
			} else if wm.core.Changed(pendingNext, pendingCount) {
				wm.update(pendingNext, pendingCount, now)
			}
		}

		tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
		muted := paintutil.Color(p.Theme(), tok.Chart.Grid)
		ink := paintutil.Color(p.Theme(), tok.Text.Primary)
		if tok.HighContrast || curHighContr {
			muted = paintutil.Color(p.Theme(), tok.Chart.Baseline)
		}

		var frame recordercore.WaveformFrame
		recordercore.BuildWaveformFrame(&frame, &wm.core, toCoreRect(r), curAmp, now, reduced, paused)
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
			pacer.request(p, interactivePace.Peek())
		} else {
			pacer.stop()
		}
	})
}
