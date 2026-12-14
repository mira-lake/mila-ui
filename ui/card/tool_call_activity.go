package card

import (
	"math"
	"time"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/cardcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/spinnerpaint"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type toolCallActivityEnv struct {
	c               weak.Pointer[ui.Context]
	tokens          ui.Reader[*theme.Tokens]
	reduced         ui.Reader[bool]
	disabled        ui.Reader[bool]
	syncDisabled    func() bool
	inView          ui.Reader[bool]
	winHidden       ui.Reader[bool]
	winActive       ui.Reader[bool]
	ambientPace     ui.Reader[motion.FramePace]
	interactivePace ui.Reader[motion.FramePace]
}

func newToolActivity(
	c *ui.Context,
	root ui.Element,
	tokens ui.Reader[*theme.Tokens],
	disabled ui.Reader[bool],
	syncDisabled func() bool,
	reduced ui.Reader[bool],
) toolCallActivityEnv {
	return toolCallActivityEnv{
		c:               weak.Make(c),
		tokens:          tokens,
		reduced:         reduced,
		disabled:        disabled,
		syncDisabled:    syncDisabled,
		inView:          root.InView(ui.InViewOptions{}),
		winHidden:       c.WindowHidden(),
		winActive:       c.WindowActive(),
		ambientPace:     motion.PaceOf(motion.CadenceAmbient),
		interactivePace: motion.PaceOf(motion.CadenceInteractive),
	}
}

func (e toolCallActivityEnv) ctx() *ui.Context {
	return e.c.Value()
}

func (e toolCallActivityEnv) paused() bool {
	r := e.reduced.Get()
	d := e.disabled.Get()
	h := e.winHidden.Get()
	a := e.winActive.Get()
	iv := e.inView.Get()
	return r || d || h || !a || !iv
}

func (e toolCallActivityEnv) pausedPeek() bool {
	if e.reduced.Peek() || e.disabled.Peek() || e.winHidden.Peek() || !e.winActive.Peek() || !e.inView.Peek() {
		return true
	}
	return e.syncDisabled != nil && e.syncDisabled()
}

// The outline and beam share a passive canvas lifecycle. Only a successful
// draw schedules a frame, and losing activity cancels the pending timer.
func (env toolCallActivityEnv) paintActivity(owner ui.Element, active ui.Reader[bool], paint func(*ui.Painter, ui.Rect, *theme.Tokens) bool) {
	canvas, ok := paintutil.PassiveCanvas(owner, s.Of(s.Position(s.Absolute), s.Insets(0), s.ZIndex(2)))
	if !ok {
		return
	}
	canvas.Hidden(func() bool { return !active.Get() })
	fp := mount.NewFramePacer(env.ctx(), canvas)
	alive := true
	ui.OnCleanup(func() {
		alive = false
		canvas = ui.Element{}
	})

	var (
		initialized bool
		lastActive  bool
		lastPaused  bool
		lastDis     bool
		lastStamp   uint64
		needRepaint bool
		rev         uint64
	)
	readers.WatchUint64(func() uint64 {
		act := active.Get()
		dis := env.disabled.Get()
		paused := env.paused()
		stamp := paintutil.TokenStamp(env.tokens.Get())
		otherChanged := act != lastActive || stamp != lastStamp || (paused != lastPaused && dis == lastDis)
		if !initialized || otherChanged || dis != lastDis {
			// Entering disabled already paints p.Disabled() in the current frame;
			// skip queueing a redundant post-layout repaint after cancel.
			needRepaint = (act || lastActive) && (otherChanged || !dis)
			lastActive, lastPaused, lastDis, lastStamp = act, paused, dis, stamp
			rev++
		}
		return rev
	}, func(_, _ uint64) {
		if !alive {
			return
		}
		if !lastActive || lastPaused {
			fp.Cancel()
		}
		if initialized && needRepaint && env.inView.Peek() && !env.winHidden.Peek() && canvas.Valid() {
			canvas.Repaint()
		}
		initialized = true
	})

	canvas.Draw(func(p *ui.Painter, r ui.Rect) {
		ctx := env.ctx()
		if ctx == nil || !active.Peek() || r.W <= 2 || r.H <= 2 || p.Disabled() || env.pausedPeek() || !paintutil.PaintActive(ctx, r, p.Visible()) ||
			!paint(p, r, paintutil.PainterTokens(p.Theme(), env.tokens.Peek())) {
			fp.Cancel()
			return
		}
		fp.Request(p, env.ambientPace.Peek())
	})
}

func mountToolCallActivityOutline(owner ui.Element, active ui.Reader[bool], expandedHeader bool, env toolCallActivityEnv) {
	const breath = 4 * time.Second
	const orbit = 5200 * time.Millisecond
	var path ui.Path

	env.paintActivity(owner, active, func(p *ui.Painter, r ui.Rect, tok *theme.Tokens) bool {
		now := p.Now()
		wave := paintutil.CosinePulse(now, breath)
		head := float32(paintutil.CyclePhase(now, orbit))
		frame := cardcore.SampleActivityOutline(r.X, r.Y, r.W, r.H, expandedHeader, wave, head)
		if !frame.Valid {
			return false
		}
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
		return true
	})
}

// mountToolCallRecapBeam paints a narrow light band across the lower edge of
// the header while a conversation recap is generating.
func mountToolCallRecapBeam(head ui.Element, active ui.Reader[bool], env toolCallActivityEnv) {
	const period = 3600 * time.Millisecond

	env.paintActivity(head, active, func(p *ui.Painter, r ui.Rect, tok *theme.Tokens) bool {
		phase := float32(paintutil.CyclePhase(p.Now(), period))
		frame := cardcore.SampleRecapBeam(r.X, r.W, r.H, phase)
		if !frame.Valid {
			return false
		}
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
		return true
	})
}

// mountBusyStatusArc paints the 16-DIP busy spinner arc inside the status slot
// with a cancelable frame pacer so stopping or hiding cancels timers at once.
func mountBusyStatusArc(active ui.Reader[bool], retryField prop.Bool, env toolCallActivityEnv) {
	canvas := ui.Box().Style(
		s.Position(s.Absolute),
		s.Top(0),
		s.InsetStart(0),
		s.Width(16),
		s.Height(16),
		s.NoShrink(true),
	).IgnoreInput(true).AccessHidden(true).Hidden(func() bool { return !active.Get() })

	fp := mount.NewFramePacer(env.ctx(), canvas)
	alive := true
	ui.OnCleanup(func() {
		alive = false
		canvas = ui.Element{}
	})

	var (
		initialized bool
		lastActive  bool
		lastDis     bool
		lastInView  bool
		lastHidden  bool
		lastWinAct  bool
		lastReduced bool
		lastRetry   bool
		lastStamp   uint64
		needRepaint bool
		rev         uint64
	)
	readers.WatchUint64(func() uint64 {
		act := active.Get()
		dis := env.disabled.Get()
		iv := env.inView.Get()
		wh := env.winHidden.Get()
		wa := env.winActive.Get()
		red := env.reduced.Get()
		retry := prop.ReadBool(retryField)
		stamp := paintutil.TokenStamp(env.tokens.Get())
		otherChanged := act != lastActive || iv != lastInView || wh != lastHidden || wa != lastWinAct ||
			red != lastReduced || retry != lastRetry || stamp != lastStamp
		if !initialized || otherChanged || dis != lastDis {
			needRepaint = (act || lastActive) && (otherChanged || !dis)
			lastActive, lastDis, lastInView, lastHidden = act, dis, iv, wh
			lastWinAct, lastReduced, lastRetry, lastStamp = wa, red, retry, stamp
			rev++
		}
		return rev
	}, func(_, _ uint64) {
		if !alive {
			return
		}
		if !lastActive || lastDis || !lastInView || lastHidden || !lastWinAct || lastReduced {
			fp.Cancel()
		}
		if initialized && needRepaint && lastInView && !lastHidden && canvas.Valid() {
			canvas.Repaint()
		}
		initialized = true
	})

	canvas.Draw(func(p *ui.Painter, r ui.Rect) {
		ctx := env.ctx()
		if ctx == nil || !active.Peek() || r.W <= 0 || r.H <= 0 || !paintutil.VisibleOverlap(r, p.Visible()) {
			fp.Cancel()
			return
		}
		tok := paintutil.PainterTokens(p.Theme(), env.tokens.Peek())
		rawInk := tok.Status.Info.Mark
		if readers.PeekBool(retryField) {
			rawInk = tok.Text.Muted
		}
		ink := paintutil.PainterColor(p, tok, rawInk)
		if !ink.IsSet() {
			ink = paintutil.PainterColor(p, tok, tok.Text.Muted)
		}
		track := paintutil.PainterColor(p, tok, tok.Border.Hairline)
		disabled := p.Disabled() || env.disabled.Peek() || (env.syncDisabled != nil && env.syncDisabled())
		head := -math.Pi / 2
		isReduced := env.reduced.Peek() || p.ReduceMotion()
		if !disabled && !isReduced && env.inView.Peek() && paintutil.PaintActive(ctx, r, p.Visible()) {
			now := p.Now()
			fp.Request(p, env.ambientPace.Peek())
			head = spinnerpaint.ArcHead(now, false)
		} else {
			fp.Cancel()
		}
		spinnerpaint.PaintArc(p, r, ink, track, head)
	})
}
