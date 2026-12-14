package recorder

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/recordercore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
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
	waveRev ui.Reader[uint64],
	sampleInput func() waveformInput,
	coreMetrics recordercore.Metrics,
	tokens ui.Reader[*theme.Tokens],
) {
	interactivePace := motion.PaceOf(motion.CadenceInteractive)
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()

	root := ui.Box().Style(
		s.Grow(1),
		s.MinWidth(0),
		s.Height(coreMetrics.WaveformHeight),
		s.Overflow(s.ClipX),
	).AccessHidden(true)

	inView := root.InView(ui.InViewOptions{})
	paintutil.RepaintOnWindowState(root)

	pacer := mount.NewFramePacer(c, root)

	initIn := sampleInput()
	var wm waveformState
	wm.core.Reset(initIn.samples, initIn.count, c.Now())

	var (
		pending      bool
		pendingNext  [recordercore.WaveformBars]float32
		pendingCount int
		lastResetSeq = initIn.resetSeq
		curReduced   = initIn.reduced
		curPaused    = initIn.paused
		curHighContr = ui.Untrack(func() bool { return c.Preferences().HighContrast })
		seenInView   = false
		firstWatch   = true
	)

	type waveWatchKey struct {
		rev      uint64
		tokStamp uint64
		iv       bool
		hc       bool
	}
	readers.WatchAny(func() any {
		return waveWatchKey{
			rev:      waveRev.Get(),
			tokStamp: paintutil.TokenStamp(tokens.Get()),
			iv:       inView.Get(),
			hc:       c.Preferences().HighContrast,
		}
	}, func(nextAny, prevAny any) {
		next := nextAny.(waveWatchKey)
		var prev waveWatchKey
		if prevAny != nil {
			prev = prevAny.(waveWatchKey)
		}
		in := sampleInput()
		prevPaused := curPaused
		curReduced = in.reduced
		curPaused = in.paused
		curHighContr = next.hc
		wasSeen := seenInView
		if next.iv {
			seenInView = true
		}
		if firstWatch {
			firstWatch = false
			return
		}

		reset := in.resetSeq != lastResetSeq
		lastResetSeq = in.resetSeq
		snapNow := curReduced || curPaused || reset || winHidden.Peek() || !winActive.Peek() || !next.iv

		if reset || curReduced {
			changed := reset || wm.core.Changed(in.samples, in.count) || pending
			pending = false
			wm.core.Reset(in.samples, in.count, c.Now())
			pacer.Cancel()
			if changed || next.tokStamp != prev.tokStamp {
				root.Repaint()
			}
			return
		}

		if curPaused || winHidden.Peek() || !winActive.Peek() || !next.iv {
			pacer.Cancel()
			if wm.core.Changed(in.samples, in.count) || pending {
				pending = false
				wm.core.Reset(in.samples, in.count, c.Now())
			}
			if next.iv && !winHidden.Peek() {
				root.Repaint()
			}
			return
		}

		if wm.core.Changed(in.samples, in.count) {
			if snapNow {
				pending = false
				wm.core.Reset(in.samples, in.count, c.Now())
			} else {
				pending = true
				pendingNext = in.samples
				pendingCount = in.count
			}
			root.Repaint()
			return
		}
		if pending {
			pending = false
		}

		reentered := wasSeen && !prev.iv && next.iv
		if next.tokStamp != prev.tokStamp || reentered || (prevPaused && !curPaused) {
			root.Repaint()
		}
	})

	amp := coreMetrics.WaveformAmp
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		if !rectVisible(p, r) {
			pacer.Cancel()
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
		recordercore.BuildWaveformFrame(&frame, &wm.core, toCoreRect(r), amp, now, reduced, paused)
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
			pacer.Request(p, interactivePace.Peek())
		} else {
			pacer.Cancel()
		}
	})
}
