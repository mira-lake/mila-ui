package card

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type hostProbe struct {
	c            *ui.Context
	tokensBase   ui.Reader[*theme.Tokens]
	overrideSig  *ui.Signal[*ui.Theme]
	syncDisProbe ui.Element
	alive        bool
	postGen      uint64
	pending      bool
	latestHasOv  bool
	latestOv     ui.Theme
}

func attachHostProbe(el ui.Element, _ func() bool) *hostProbe {
	c := ui.Current()
	base := theme.TokensOf()
	initOv := paintutil.InitialThemeOverride(base.Peek())
	p := &hostProbe{
		c:           c,
		tokensBase:  base,
		overrideSig: ui.NewSignal[*ui.Theme](initOv).OwnedWrite(),
		alive:       true,
	}
	if initOv != nil {
		p.latestHasOv = true
		p.latestOv = *initOv
	}
	var paintProbe ui.Element
	ui.OnCleanup(func() {
		p.alive = false
		p.postGen++
		p.syncDisProbe.Remove()
		paintProbe.Remove()
	})
	if !el.Valid() {
		return p
	}
	el.Children(func() {
		// Singular-transform probe checks own-or-ancestor disabled synchronously
		// with zero frames and without touching keyboard focus.
		p.syncDisProbe = ui.Box().
			Style(paintutil.DisabledStyle).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)

		paintProbe = ui.Box().
			Style(paintutil.ProbeStyle).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false).
			Draw(func(pt *ui.Painter, _ ui.Rect) {
				if !p.alive {
					return
				}
				var nt *ui.Theme
				if paintProbe.Valid() {
					paintProbe.Children(func() {
						nt = ui.Untrack(c.Theme)
					})
				}
				if nt == nil {
					nt = pt.Theme()
				}
				hasOv := false
				var ovVal ui.Theme
				if nt != nil {
					if curBase := p.tokensBase.Peek(); !paintutil.MatchesNativeTheme(nt, curBase) {
						hasOv = true
						ovVal = *nt
					}
				}
				p.recordThemeSample(hasOv, ovVal)
			})
	})
	return p
}

func (p *hostProbe) recordThemeSample(hasOv bool, ovVal ui.Theme) {
	if !p.alive {
		return
	}
	p.latestHasOv = hasOv
	p.latestOv = ovVal

	curOv := p.overrideSig.Peek()
	ovDiff := (hasOv != (curOv != nil)) || (hasOv && *curOv != ovVal)
	if !ovDiff || p.pending {
		return
	}
	p.pending = true
	gen := p.postGen
	p.c.Post(func() {
		p.pending = false
		if !p.alive || gen != p.postGen {
			return
		}
		committedOv := p.overrideSig.Peek()
		if p.latestHasOv {
			if committedOv == nil || *committedOv != p.latestOv {
				cp := p.latestOv
				p.overrideSig.Set(&cp)
			}
		} else if committedOv != nil {
			p.overrideSig.Set(nil)
		}
	})
}

// SyncDisabled checks the current disabled state of the host and its ancestors.
func (p *hostProbe) SyncDisabled() bool {
	if p == nil {
		return false
	}
	if p.syncDisProbe.Valid() {
		_, _, ok := p.syncDisProbe.WindowToLocal(0, 0)
		return !ok
	}
	return false
}

// Tokens returns the token reader for this subtree.
func (p *hostProbe) Tokens() ui.Reader[*theme.Tokens] {
	return ui.NewMemo(func() *theme.Tokens {
		base := p.tokensBase.Get()
		if ov := p.overrideSig.Get(); ov != nil {
			return theme.TokensPtrFor(ov)
		}
		return base
	})
}

// syncDisableWatcher lazily starts a FrameLoop ONLY while a transition is
// active, keeping mount and idle frames completely free of frame-loop wakes.
// When active, it runs before layout and paint; if syncDisabled() becomes true,
// it synchronously invokes onDisabled so active transitions settle on that
// exact frame with zero trailing frame requests or timers, then stops itself.
type syncDisableWatcher struct {
	alive        *bool
	isActive     func() bool
	syncDisabled func() bool
	onDisabled   func()
	loop         *ui.FrameLoop
}

func newSyncDisableWatcher(alive *bool, isActive func() bool, syncDisabled func() bool, onDisabled func()) *syncDisableWatcher {
	w := &syncDisableWatcher{
		alive:        alive,
		isActive:     isActive,
		syncDisabled: syncDisabled,
		onDisabled:   onDisabled,
	}
	ui.OnCleanup(w.dispose)
	return w
}

func (w *syncDisableWatcher) dispose() {
	if w.loop != nil {
		w.loop.Stop()
		w.loop = nil
	}
}

// Start starts checking for changes in inherited availability.
func (w *syncDisableWatcher) Start() {
	if w == nil || !*w.alive {
		return
	}
	if w.loop != nil {
		w.loop.Start()
		if w.loop.Running() {
			return
		}
	}
	w.loop = ui.OnFrame(func(_ ui.Frame) bool {
		if !*w.alive || !w.isActive() {
			return false
		}
		if w.syncDisabled() {
			w.onDisabled()
			return false
		}
		return true
	})
}

// framePacer schedules pure paint-time animation frames with a cancelable
// c.After timer so stopping an animation cancels its timer immediately without
// leaving tail frames behind.
type framePacer struct {
	c      *ui.Context
	target ui.Element
	alive  bool
	cancel func()
	dueAt  time.Time
}

func newFramePacer(c *ui.Context, target ui.Element) *framePacer {
	fp := &framePacer{
		c:      c,
		target: target,
		alive:  true,
	}
	ui.OnCleanup(func() {
		fp.alive = false
		fp.Cancel()
	})
	return fp
}

// Cancel cancels any pending repaint.
func (fp *framePacer) Cancel() {
	if fp == nil {
		return
	}
	if fp.cancel != nil {
		fp.cancel()
		fp.cancel = nil
		fp.dueAt = time.Time{}
	}
}

// ScheduleAfter schedules a wakeup relative to the supplied frame time.
func (fp *framePacer) ScheduleAfter(now time.Time, delay time.Duration) {
	if fp == nil || !fp.alive {
		return
	}
	at := now.Add(delay)
	if fp.cancel != nil && !at.Before(fp.dueAt) {
		return
	}
	fp.Cancel()
	fp.dueAt = at
	fp.cancel = fp.c.After(delay, func() {
		fp.cancel = nil
		fp.dueAt = time.Time{}
		if fp.alive && fp.target.Valid() {
			fp.target.Repaint()
		}
	})
}

// Request requests the next paint at the effective frame rate.
func (fp *framePacer) Request(p *ui.Painter, pace motion.FramePace) {
	if fp == nil || !fp.alive || p == nil {
		return
	}
	fps := pace.EffectiveFPS(p.Accelerated())
	if fps <= 0 {
		fp.Cancel()
		p.AnimationFrame()
		return
	}
	fp.ScheduleAfter(p.Now(), motion.FrameTimerDelay(float64(fps)))
}

func measureText(c *ui.Context, mt *textmeasure.Table, text, font string, size float32, weight s.Weight, features string) float32 {
	if text == "" {
		return 0
	}
	key := textmeasure.Key{
		Text:     text,
		Font:     font,
		Size:     size,
		Weight:   weight,
		Features: features,
	}
	if mt != nil {
		return mt.MeasureIn(c, key)
	}
	var single textmeasure.Single
	return single.MeasureIn(c, key)
}

func applyTopHairline(owner ui.Element, tokens ui.Reader[*theme.Tokens], enabled func() bool) {
	if !owner.Valid() {
		return
	}
	owner.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if enabled != nil && !ui.Untrack(enabled) {
			return
		}
		tok := paintutil.PainterTokens(p.Theme(), tokens.Peek())
		col := paintutil.PainterColor(p, tok, tok.Border.Subtle)
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: 1}, col, 0)
	})
}
