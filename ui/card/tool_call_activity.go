package card

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/cardcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/spinnerpaint"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type toolCallActivityEnv struct {
	c               *ui.Context
	tokens          ui.Reader[*theme.Tokens]
	reduced         ui.Reader[bool]
	ownDisabled     ui.Reader[bool]
	syncDisabled    func() bool
	inView          ui.Reader[bool]
	winHidden       ui.Reader[bool]
	winActive       ui.Reader[bool]
	ambientPace     ui.Reader[motion.FramePace]
	interactivePace ui.Reader[motion.FramePace]
}

func (e toolCallActivityEnv) paused() bool {
	r := e.reduced.Get()
	d := e.ownDisabled.Get()
	h := e.winHidden.Get()
	a := e.winActive.Get()
	iv := e.inView.Get()
	return r || d || h || !a || !iv
}

func (e toolCallActivityEnv) pausedPeek() bool {
	if e.reduced.Peek() || ui.Untrack(e.ownDisabled.Get) || e.winHidden.Peek() || !e.winActive.Peek() || !e.inView.Peek() {
		return true
	}
	return e.syncDisabled != nil && e.syncDisabled()
}

// mountToolCallActivityOutline paints only the running outline on a passive
// overlay child canvas. The fill stays transparent so the reader's attention
// can return to the adjacent conversation, and stopping cancels frame pacing
// immediately with zero tail timers.
func mountToolCallActivityOutline(owner ui.Element, active ui.Reader[bool], expandedHeader bool, env toolCallActivityEnv) {
	if !owner.Valid() {
		return
	}
	var canvas ui.Element
	owner.Children(func() {
		canvas = ui.Box().Style(
			s.Position(s.Absolute),
			s.Insets(0),
			s.ZIndex(2),
		).PassThrough(true).IgnoreInput(true).AccessHidden(true).DimDisabled(false).
			Hidden(func() bool { return !active.Get() })
	})
	if !canvas.Valid() {
		return
	}

	fp := mount.NewFramePacer(env.c, canvas)
	alive := true
	ui.OnCleanup(func() { alive = false })

	type watchKey struct {
		act    bool
		paused bool
		tok    *theme.Tokens
	}
	initialized := false
	readers.WatchSnapshot(func() watchKey {
		return watchKey{
			act:    active.Get(),
			paused: env.paused(),
			tok:    env.tokens.Get(),
		}
	}, func(k, prev watchKey) {
		if !alive {
			return
		}
		if !k.act || k.paused {
			fp.Cancel()
		}
		if initialized && env.inView.Peek() && !env.winHidden.Peek() && (k.act || prev.act) && (k.act != prev.act || k.paused != prev.paused || k.tok != prev.tok) && canvas.Valid() {
			canvas.Repaint()
		}
		initialized = true
	})

	const breath = 4 * time.Second
	const orbit = 5200 * time.Millisecond
	var path ui.Path

	canvas.Draw(func(p *ui.Painter, r ui.Rect) {
		if !active.Peek() || r.W <= 2 || r.H <= 2 || p.Disabled() || env.pausedPeek() || !paintutil.PaintActive(env.c, r, p.Visible()) {
			fp.Cancel()
			return
		}
		now := p.Now()
		wave := paintutil.CosinePulse(now, breath)
		head := float32(paintutil.CyclePhase(now, orbit))
		frame := cardcore.SampleActivityOutline(r.X, r.Y, r.W, r.H, expandedHeader, wave, head)
		if !frame.Valid {
			fp.Cancel()
			return
		}
		tok := paintutil.PainterTokens(p.Theme(), env.tokens.Peek())
		ink := paintutil.PainterColor(p, tok, tok.Status.Info.Mark)
		tip := ink
		if tok.Mode != theme.AppearanceLight {
			tip = paintutil.PainterColor(p, tok, tok.Status.Info.Text)
		}
		x, y, right, bottom, rad := frame.X, frame.Y, frame.Right, frame.Bottom, frame.Radius
		path.Reset().MoveTo(x+rad, y).LineTo(right-rad, y).QuadTo(right, y, right, y+rad)
		if expandedHeader {
			path.LineTo(right, bottom).LineTo(x, bottom).LineTo(x, y+rad).QuadTo(x, y, x+rad, y).Close()
		} else {
			path.LineTo(right, bottom-rad).QuadTo(right, bottom, right-rad, bottom).
				LineTo(x+rad, bottom).QuadTo(x, bottom, x, bottom-rad).
				LineTo(x, y+rad).QuadTo(x, y, x+rad, y).Close()
		}
		p.StrokePath(&path, 1, ink.Alpha(frame.BaseAlpha))
		for i := range frame.Segments {
			seg := frame.Segments[i]
			segColor := ink.Alpha(seg.Alpha)
			if seg.IsTip {
				segColor = tip
			}
			p.StrokePath(path.Trim(seg.A1, seg.B1), 1, segColor)
			if seg.Split {
				p.StrokePath(path.Trim(seg.A2, seg.B2), 1, segColor)
			}
		}
		fp.Request(p, env.ambientPace.Peek())
	})
}

// mountToolCallRecapBeam paints a narrow light band across the lower edge of
// the header while a conversation recap is generating.
func mountToolCallRecapBeam(head ui.Element, active ui.Reader[bool], env toolCallActivityEnv) {
	if !head.Valid() {
		return
	}
	var canvas ui.Element
	head.Children(func() {
		canvas = ui.Box().Style(
			s.Position(s.Absolute),
			s.Insets(0),
			s.ZIndex(2),
		).PassThrough(true).IgnoreInput(true).AccessHidden(true).DimDisabled(false).
			Hidden(func() bool { return !active.Get() })
	})
	if !canvas.Valid() {
		return
	}

	fp := mount.NewFramePacer(env.c, canvas)
	alive := true
	ui.OnCleanup(func() { alive = false })

	type watchKey struct {
		act    bool
		paused bool
		tok    *theme.Tokens
	}
	initialized := false
	readers.WatchSnapshot(func() watchKey {
		return watchKey{
			act:    active.Get(),
			paused: env.paused(),
			tok:    env.tokens.Get(),
		}
	}, func(k, prev watchKey) {
		if !alive {
			return
		}
		if !k.act || k.paused {
			fp.Cancel()
		}
		if initialized && env.inView.Peek() && !env.winHidden.Peek() && (k.act || prev.act) && (k.act != prev.act || k.paused != prev.paused || k.tok != prev.tok) && canvas.Valid() {
			canvas.Repaint()
		}
		initialized = true
	})

	const period = 3600 * time.Millisecond

	canvas.Draw(func(p *ui.Painter, r ui.Rect) {
		if !active.Peek() || r.W <= 2 || r.H <= 2 || p.Disabled() || env.pausedPeek() || !paintutil.PaintActive(env.c, r, p.Visible()) {
			fp.Cancel()
			return
		}
		phase := float32(paintutil.CyclePhase(p.Now(), period))
		frame := cardcore.SampleRecapBeam(r.X, r.W, r.H, phase)
		if !frame.Valid {
			fp.Cancel()
			return
		}
		tok := paintutil.PainterTokens(p.Theme(), env.tokens.Peek())
		cool := paintutil.PainterColor(p, tok, tok.Accent.Blue.Mark)
		warm := paintutil.PainterColor(p, tok, tok.Accent.Teal.Mark)
		tip := paintutil.PainterColor(p, tok, tok.Accent.Blue.Text)
		radius := theme.NestedRadius(tok.Radius.Card, theme.BorderWidthBase)
		envelope := frame.Envelope
		stops := [...]ui.GradientStop{
			{At: 0, Color: s.Transparent},
			{At: .28, Color: cool.Alpha(.42 * envelope)},
			{At: .56, Color: tip.Alpha(.86 * envelope)},
			{At: .76, Color: warm.Alpha(.54 * envelope)},
			{At: 1, Color: s.Transparent},
		}
		haloStops := [...]ui.GradientStop{
			{At: 0, Color: s.Transparent},
			{At: .55, Color: cool.Alpha(.20 * envelope)},
			{At: 1, Color: s.Transparent},
		}
		halo := ui.LinearGradient{Angle: 90, Stops: haloStops[:]}
		beam := ui.LinearGradient{Angle: 90, Stops: stops[:]}
		p.Clip(r, radius, func() {
			p.FillGradient(ui.Rect{X: frame.X, Y: r.Y + r.H - 3, W: frame.W, H: 3}, halo, 0)
			p.FillGradient(ui.Rect{X: frame.X, Y: r.Y + r.H - 1.5, W: frame.W, H: 1.5}, beam, 0)
		})
		fp.Request(p, env.ambientPace.Peek())
	})
}

// mountBusyStatusArc paints the 16-DIP busy spinner arc inside the status slot
// with a cancelable frame pacer so stopping or hiding cancels timers at once.
func mountBusyStatusArc(active ui.Reader[bool], readRetryField func() bool, env toolCallActivityEnv) {
	canvas := ui.Box().Style(
		s.Position(s.Absolute),
		s.Top(0),
		s.InsetStart(0),
		s.Width(16),
		s.Height(16),
		s.NoShrink(true),
	).IgnoreInput(true).AccessHidden(true).Hidden(func() bool { return !active.Get() })

	fp := mount.NewFramePacer(env.c, canvas)
	alive := true
	ui.OnCleanup(func() { alive = false })

	type watchKey struct {
		act       bool
		dis       bool
		inView    bool
		winHidden bool
		winActive bool
		reduced   bool
		retry     bool
		tok       *theme.Tokens
	}
	initialized := false
	readers.WatchSnapshot(func() watchKey {
		return watchKey{
			act:       active.Get(),
			dis:       env.ownDisabled.Get(),
			inView:    env.inView.Get(),
			winHidden: env.winHidden.Get(),
			winActive: env.winActive.Get(),
			reduced:   env.reduced.Get(),
			retry:     readRetryField(),
			tok:       env.tokens.Get(),
		}
	}, func(k, prev watchKey) {
		if !alive {
			return
		}
		if !k.act || k.dis || !k.inView || k.winHidden || !k.winActive || k.reduced {
			fp.Cancel()
		}
		if initialized && k.inView && !k.winHidden && (k.act || prev.act) && canvas.Valid() {
			canvas.Repaint()
		}
		initialized = true
	})

	canvas.Draw(func(p *ui.Painter, r ui.Rect) {
		if !active.Peek() || !paintutil.VisibleOverlap(r, p.Visible()) {
			fp.Cancel()
			return
		}
		tok := paintutil.PainterTokens(p.Theme(), env.tokens.Peek())
		rawInk := tok.Status.Info.Mark
		if ui.Untrack(readRetryField) {
			rawInk = tok.Text.Muted
		}
		ink := paintutil.PainterColor(p, tok, rawInk)
		if !ink.IsSet() {
			ink = paintutil.PainterColor(p, tok, tok.Text.Muted)
		}
		track := paintutil.PainterColor(p, tok, tok.Border.Hairline)
		disabled := p.Disabled() || ui.Untrack(env.ownDisabled.Get) || (env.syncDisabled != nil && env.syncDisabled())
		head := -math.Pi / 2
		isReduced := env.reduced.Peek() || p.ReduceMotion()
		if !disabled && !isReduced && env.inView.Peek() && paintutil.PaintActive(env.c, r, p.Visible()) {
			now := p.Now()
			fp.Request(p, env.ambientPace.Peek())
			head = spinnerpaint.ArcHead(now, false)
		} else {
			fp.Cancel()
		}
		spinnerpaint.PaintArc(p, r, ink, track, head)
	})
}
