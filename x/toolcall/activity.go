package toolcall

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

	type activitySnap struct {
		active bool
		dis    bool
		paused bool
		stamp  uint64
	}
	readers.WatchAny(func() any {
		return activitySnap{
			active: active.Get(),
			dis:    env.disabled.Get(),
			paused: env.paused(),
			stamp:  paintutil.TokenStamp(env.tokens.Get()),
		}
	}, func(nextRaw, prevRaw any) {
		if !alive {
			return
		}
		next := nextRaw.(activitySnap)
		if !next.active || next.paused {
			fp.Cancel()
		}
		if prevRaw == nil {
			return
		}
		prev := prevRaw.(activitySnap)
		otherChanged := next.active != prev.active || next.stamp != prev.stamp || (next.paused != prev.paused && next.dis == prev.dis)
		// Entering disabled already paints p.Disabled() in the current frame;
		// skip queueing a redundant post-layout repaint after cancel.
		needRepaint := (next.active || prev.active) && (otherChanged || !next.dis)
		if needRepaint && env.inView.Peek() && !env.winHidden.Peek() && canvas.Valid() {
			canvas.Repaint()
		}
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
	var stops outlineStops

	env.paintActivity(owner, active, func(p *ui.Painter, r ui.Rect, tok *theme.Tokens) bool {
		now := p.Now()
		wave := paintutil.CosinePulse(now, breath)
		head := float32(paintutil.CyclePhase(now, orbit))
		frame := cardcore.SampleActivityOutline(r.X, r.Y, r.W, r.H, expandedHeader, wave, head)
		if !frame.Valid {
			return false
		}
		ink := paintutil.PainterColor(p, tok, tok.Status.Info.Mark)
		tip := paintutil.PainterColor(p, tok, tok.Status.Info.Text)
		x, y := frame.X+frame.Radius, frame.Y
		path.Reset().MoveTo(x, y)
		for _, part := range frame.Parts {
			if part.Length > 0 {
				appendOutlinePart(&path, part)
			}
		}
		p.StrokePath(path.Close(), 1, ink.Alpha(frame.BaseAlpha))

		// A linear gradient projects onto the screen. Give each straight
		// run its own axis and each quadratic its diagonal, meeting at
		// the tangents with butt caps so adjacent strokes never stack.
		for i, part := range frame.Parts {
			if part.TrailTo > part.TrailFrom {
				path.Reset().Cap(ui.ButtCap).MoveTo(x, y)
				appendOutlinePart(&path, part)
				g := ui.LinearGradient{
					Angle: float32((90 + i*45) % 360),
					Stops: stops.sample(part, ink, tip),
				}
				p.StrokePathGradient(path.Trim(part.From, part.To), 1, g)
			}
			x, y = part.X, part.Y
		}
		return true
	})
}

func appendOutlinePart(path *ui.Path, part cardcore.OutlinePart) {
	if part.Square {
		path.LineTo(part.CX, part.CY).LineTo(part.X, part.Y)
	} else if part.Bend > 0 {
		path.QuadTo(part.CX, part.CY, part.X, part.Y)
	} else {
		path.LineTo(part.X, part.Y)
	}
}

// Keep one buffer per mounted outline. Each stroke copies its stops.
type outlineStops [8]ui.GradientStop

func (dst *outlineStops) sample(part cardcore.OutlinePart, ink, tip s.Color) []ui.GradientStop {
	// Gradient bounds include half a stroke beyond both endpoints. On a
	// diagonal the two equal axis projections share the same scale.
	span := part.Length
	if part.Bend > 0 {
		span = part.Bend
	}
	span *= part.To - part.From
	from, to := part.TrailFrom, part.TrailTo
	const peak = .98
	stops := dst[:0]
	add := func(u float32) {
		// The slow rise along the tail steepens in the last tenth. Fade
		// the leading edge back out over the final two percent.
		light := min(1, max(0, (u-.9)/(peak-.9)))
		light = light * light * light
		alpha := (u*(.12+.32*u) + .4*light) * min(1, (1-u)/(1-peak))
		at := (.5 + span*(u-from)/(to-from)) / (span + 1)
		stops = append(stops, ui.GradientStop{At: at, Color: ink.Mix(tip, light).Alpha(alpha)})
	}
	add(from)
	for _, u := range [...]float32{.25, .5, .75, .9, .95, peak} {
		if from < u && u < to {
			add(u)
		}
	}
	add(to)
	return stops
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

	type spinnerSnap struct {
		active  bool
		dis     bool
		inView  bool
		hidden  bool
		winAct  bool
		reduced bool
		retry   bool
		stamp   uint64
	}
	readers.WatchAny(func() any {
		return spinnerSnap{
			active:  active.Get(),
			dis:     env.disabled.Get(),
			inView:  env.inView.Get(),
			hidden:  env.winHidden.Get(),
			winAct:  env.winActive.Get(),
			reduced: env.reduced.Get(),
			retry:   prop.ReadBool(retryField),
			stamp:   paintutil.TokenStamp(env.tokens.Get()),
		}
	}, func(nextRaw, prevRaw any) {
		if !alive {
			return
		}
		next := nextRaw.(spinnerSnap)
		if !next.active || next.dis || !next.inView || next.hidden || !next.winAct || next.reduced {
			fp.Cancel()
		}
		if prevRaw == nil {
			return
		}
		prev := prevRaw.(spinnerSnap)
		otherChanged := next.active != prev.active || next.inView != prev.inView || next.hidden != prev.hidden ||
			next.winAct != prev.winAct || next.reduced != prev.reduced || next.retry != prev.retry || next.stamp != prev.stamp
		needRepaint := (next.active || prev.active) && (otherChanged || !next.dis)
		if needRepaint && next.inView && !next.hidden && canvas.Valid() {
			canvas.Repaint()
		}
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
