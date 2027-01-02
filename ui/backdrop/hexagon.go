package backdrop

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/backdropcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	hexEdgeAlphaCutoff float32 = 0.01
	hexExitRimScale    float32 = 0.42
)

// HexagonExitStyle selects the geometric exit choreography played when
// HexagonOptions.Dismissed transitions from false to true.
type HexagonExitStyle string

const (
	// HexagonExitRipple expands a radial wavefront outward from ExitOrigin,
	// briefly catching a restrained rim glow along the wave ring while
	// dissolving cells behind it to transparent. It is the zero-value default.
	HexagonExitRipple HexagonExitStyle = "ripple"

	// HexagonExitZoomFade pairs a calm global fade-out with a subtle outward
	// scale (1.0 -> 1.022) around container center.
	HexagonExitZoomFade HexagonExitStyle = "zoom-fade"

	// HexagonExitSweep sweeps a smooth downward wipe band from top to bottom,
	// clearing cells cleanly behind the descending edge while lower cells
	// dissolve smoothly to transparent.
	HexagonExitSweep HexagonExitStyle = "sweep"
)

func toCoreExitStyle(style HexagonExitStyle) backdropcore.ExitStyle {
	switch style {
	case HexagonExitZoomFade:
		return backdropcore.ExitZoomFade
	case HexagonExitSweep:
		return backdropcore.ExitSweep
	default:
		return backdropcore.ExitRipple
	}
}

// HexagonOptions configures the interactive hexagonal honeycomb backdrop.
// Zero values use defaults tuned for calm empty-state and welcome backdrops:
// CellSize defaults to 72 DIP, CellGap defaults to 3 DIP, soft perimeter
// edge falloff is enabled (set NoEdgeFade to paint flush to the clipped
// container bounds), FadeDuration defaults to 1 second, Dismissed is false,
// ExitStyle defaults to HexagonExitRipple, ExitOrigin defaults to (0.5, 0.48),
// and ExitDuration defaults to 340 milliseconds. Configure reduced motion via
// theme.WithReducedMotion or motion.Adopt.
type HexagonOptions struct {
	// CellSize sets the nominal pointy-top hexagon size in DIPs. Together with
	// CellGap it sets the horizontal center-to-center lattice pitch
	// (CellSize + CellGap). Non-positive or non-finite values default to 72;
	// values are clamped to [28, 160].
	CellSize float32

	// CellGap sets the inter-cell spacing parameter in DIPs. Together with
	// CellSize it sets the lattice pitch (CellSize + CellGap), while the single
	// shared seam thickness between adjacent tiles is clamped to
	// clamp(0.40 * CellGap, 1, 6) DIPs and each tile fills the interior up to
	// that seam. Non-positive or non-finite values default to 3; values are
	// clamped to [1, 16].
	CellGap float32

	// NoEdgeFade disables soft perimeter falloff so cells paint at full
	// resting intensity up to the clipped container edge.
	NoEdgeFade bool

	// FadeDuration controls how long a lit cell takes to fade back to its
	// resting color after the pointer leaves it. Non-positive values default
	// to 1 second; values are clamped to [150ms, 4s].
	FadeDuration time.Duration

	// Dismissed hides the honeycomb when true. Transitioning from false to true
	// plays one finite exit animation selected by ExitStyle over ExitDuration
	// (or clears immediately under reduced motion) and invokes OnExitComplete
	// once. Transitioning from true back to false restores the resting
	// honeycomb cleanly. While settled at Dismissed == true, the backdrop skips
	// painting cells and requests zero animation frames.
	Dismissed prop.Bool

	// ExitStyle selects the geometric choreography played when Dismissed
	// transitions from false to true. Empty or unrecognized values default to
	// HexagonExitRipple.
	ExitStyle HexagonExitStyle

	// ExitOrigin optionally supplies the normalized origin in (0, 1] x (0, 1]
	// for HexagonExitRipple, sampled without tracking at the false -> true
	// Dismissed edge. Non-positive, out-of-range, or non-finite coordinates
	// default to (0.5, 0.48).
	ExitOrigin func() ui.Point

	// ExitDuration overrides the duration of the Dismissed exit choreography.
	// Non-positive values default to 340 milliseconds; positive values are
	// clamped to [120ms, 1200ms].
	ExitDuration time.Duration

	// OnExitComplete is invoked once after a false -> true Dismissed transition
	// finishes (including immediately under reduced motion). It never fires when
	// the backdrop is initially mounted with Dismissed == true.
	OnExitComplete func()
}

type backdropWatchSnap struct {
	red      bool
	dis      bool
	hidden   bool
	active   bool
	inView   bool
	pace     motion.FramePace
	tokStamp uint64
}

type hexState struct {
	trail           backdropcore.Trail
	spec            backdropcore.HexSpec
	metrics         backdropcore.HexMetrics
	lastDisabled    bool
	disabledUnknown bool
	lastReduced     bool
	lastInView      bool
	lastWinHidden   bool
	hovered         bool
	pressing        bool
	activeTouches   map[uint64]struct{}
	hasRect         bool
	lastRect        ui.Rect
	lastBounds      ui.Rect
	hasMousePos     bool
	lastWinX        float32
	lastWinY        float32
	hasLocalPos     bool
	lastLocalX      float32
	lastLocalY      float32
	path            ui.Path
	batchPath       ui.Path

	initialized       bool
	lastDismissed     bool
	exiting           bool
	exitNotifyPending bool
	exitNotified      bool
	exitCancel        func()
	exitStart         time.Time
	exitDuration      time.Duration
	exitStyle         backdropcore.ExitStyle
	exitOriginX       float32
	exitOriginY       float32
}

func (st *hexState) cancelExitTimer() {
	if st.exitCancel != nil {
		st.exitCancel()
		st.exitCancel = nil
	}
}

// clearVisualTrail drops active hover illumination and fading entries while
// retaining the last window pointer position so recovering from temporary
// reduced-motion or disabled states can reproject a stationary pointer.
func (st *hexState) clearVisualTrail() {
	st.trail.Clear()
	st.hasLocalPos = false
}

// resetPointerTrail clears both visual trail state and cached pointer position
// on genuine pointer loss (leave, press, touch, dismissal, or cleanup).
func (st *hexState) resetPointerTrail() {
	st.trail.Clear()
	st.hasMousePos = false
	st.hasLocalPos = false
}

func (st *hexState) observeDisabled(disabled, visible bool, sched *mount.Scheduler, scheduleExitComplete func()) {
	st.lastDisabled = disabled
	st.disabledUnknown = false
	if disabled {
		if st.exiting {
			st.cancelExitTimer()
			st.exiting = false
			if !st.exitNotified {
				st.exitNotifyPending = true
			}
		}
		if sched != nil {
			sched.CancelAll()
		}
		return
	}
	if visible && st.exitNotifyPending && !st.exitNotified && !st.exiting {
		scheduleExitComplete()
	}
}

func (st *hexState) handleInput(ev ui.InputEvent) (repaintTrail bool) {
	switch ev.Kind {
	case ui.InputPointerDown:
		st.pressing = true
		if !st.lastDismissed && (st.trail.HasHovered() || len(st.trail.Entries()) > 0 || st.hasMousePos) {
			st.resetPointerTrail()
			return true
		}
	case ui.InputPointerUp:
		st.pressing = false
	}
	return false
}

func (st *hexState) handleTouch(touch ui.Touch) (repaintTrail bool) {
	switch touch.Phase {
	case ui.TouchBegan, ui.TouchMoved:
		if st.activeTouches == nil {
			st.activeTouches = make(map[uint64]struct{}, 2)
		}
		st.activeTouches[touch.ID] = struct{}{}
	case ui.TouchEnded, ui.TouchCanceled:
		delete(st.activeTouches, touch.ID)
	}
	if !st.lastDismissed && (st.trail.HasHovered() || len(st.trail.Entries()) > 0 || st.hasMousePos) {
		st.resetPointerTrail()
		return true
	}
	return false
}

func (st *hexState) handleHover(in bool, now time.Time) (repaintTrail bool) {
	st.hovered = in
	if !in {
		st.pressing = false
		st.hasMousePos = false
		st.hasLocalPos = false
		if st.trail.HasHovered() {
			st.trail.SetHover(backdropcore.CellID{}, false, now)
			return true
		}
	}
	return false
}

func (st *hexState) handlePointerMove(layer ui.Element, x, y float32, now time.Time) (repaintTrail bool) {
	if st.lastDismissed || st.pressing || len(st.activeTouches) > 0 {
		return false
	}
	st.hovered = true
	wx, wy := layer.LocalToWindow(x, y)
	st.lastWinX, st.lastWinY, st.hasMousePos = wx, wy, true
	if st.lastReduced || st.lastDisabled {
		st.hasLocalPos = false
		return false
	}
	st.lastLocalX, st.lastLocalY, st.hasLocalPos = x, y, true
	cell, hit := backdropcore.HitTest(x, y, st.metrics)
	if hit != st.trail.HasHovered() || (hit && cell != st.trail.Hovered()) {
		st.trail.SetHover(cell, hit, now)
		return true
	}
	return false
}

func (st *hexState) applyWatch(
	c *ui.Context,
	o HexagonOptions,
	exitStyle backdropcore.ExitStyle,
	exitDuration time.Duration,
	sched *mount.Scheduler,
	gridTimer *paintutil.RepaintTimer,
	trailTimer *paintutil.RepaintTimer,
	scheduleExitComplete func(),
	onExitDeadline func(),
	next, prev backdropWatchSnap,
	hasPrev bool,
) (repaint bool) {
	now := c.Now()
	wasInit := st.initialized
	leftView := (st.lastInView && !next.inView) || (!st.lastWinHidden && next.hidden)
	enteredView := (!st.lastInView && next.inView) || (st.lastWinHidden && !next.hidden)
	st.lastInView = next.inView
	st.lastWinHidden = next.hidden
	if hasPrev && ((prev.active && !next.active) || (!prev.hidden && next.hidden)) {
		st.pressing = false
		clear(st.activeTouches)
	}
	if leftView {
		// While offscreen or hidden, cached disabled state may grow stale if an
		// ancestor toggles Disabled; wait for a fresh enabled paint before
		// delivering exit completion.
		st.disabledUnknown = true
		if sched != nil {
			sched.CancelAll()
		}
	}

	st.lastReduced = next.red

	canDeliverNow := next.inView && !next.hidden && next.active && !st.disabledUnknown && !st.lastDisabled && (sched == nil || !sched.Disabled())
	instantExit := next.red || st.lastDisabled || next.hidden || !next.active || !next.inView || c.Instant()

	if !st.initialized {
		st.initialized = true
		st.lastDismissed = next.dis
		if next.dis {
			st.exiting = false
			st.exitNotifyPending = false
			st.exitNotified = true
		}
	} else if next.dis != st.lastDismissed {
		st.lastDismissed = next.dis
		st.cancelExitTimer()
		if gridTimer != nil {
			gridTimer.Cancel()
		}
		if sched != nil {
			sched.CancelAll()
		}
		if next.dis {
			if trailTimer != nil {
				trailTimer.Cancel()
			}
			st.resetPointerTrail()
			st.hovered = false
			st.pressing = false
			if instantExit {
				st.exiting = false
				st.exitNotifyPending = true
				st.exitNotified = false
				if canDeliverNow {
					scheduleExitComplete()
				}
			} else {
				ox, oy := sampleExitOrigin(o.ExitOrigin)
				st.exiting = true
				st.exitNotifyPending = false
				st.exitNotified = false
				st.exitStart = now
				st.exitDuration = exitDuration
				st.exitStyle = exitStyle
				st.exitOriginX = ox
				st.exitOriginY = oy
				st.exitCancel = c.After(st.exitDuration, onExitDeadline)
			}
		} else {
			st.exiting = false
			st.exitNotifyPending = false
			st.exitNotified = false
			st.exitStart = time.Time{}
		}
	} else if st.exiting && instantExit {
		st.cancelExitTimer()
		if gridTimer != nil {
			gridTimer.Cancel()
		}
		st.exiting = false
		if !st.exitNotified {
			st.exitNotifyPending = true
			if canDeliverNow {
				scheduleExitComplete()
			}
		}
	}

	if !next.active || !next.inView || next.hidden {
		if trailTimer != nil {
			trailTimer.Cancel()
		}
	}

	if !next.dis {
		if len(st.activeTouches) > 0 || st.pressing {
			st.resetPointerTrail()
		} else if next.red || st.lastDisabled {
			st.clearVisualTrail()
		}
	}

	// Avoid scheduling redundant repaints solely on post-frame visibility
	// transitions when no other backdrop config changed and nothing is
	// pending or exiting.
	onlyVisibilityChange := wasInit && hasPrev &&
		next.red == prev.red &&
		next.dis == prev.dis &&
		next.pace == prev.pace &&
		next.tokStamp == prev.tokStamp &&
		next.active == prev.active
	if onlyVisibilityChange && (leftView || (enteredView && !st.exitNotifyPending && !st.exiting)) {
		return false
	}
	return true
}

func reprojectHoveredPointer(layer ui.Element, rect ui.Rect, st *hexState, m backdropcore.HexMetrics, now time.Time) {
	if !st.hovered || !st.hasMousePos || !layer.Valid() {
		return
	}
	lx, ly, ok := layer.WindowToLocal(st.lastWinX, st.lastWinY)
	if !ok || !uimath.FinitePositive(rect.W) || !uimath.FinitePositive(rect.H) ||
		lx < 0 || lx > rect.W || ly < 0 || ly > rect.H {
		if st.trail.HasHovered() {
			st.trail.SetHover(backdropcore.CellID{}, false, now)
		}
		st.hasLocalPos = false
		return
	}
	st.lastLocalX, st.lastLocalY, st.hasLocalPos = lx, ly, true
	cell, hit := backdropcore.HitTest(lx, ly, m)
	if hit != st.trail.HasHovered() || (hit && cell != st.trail.Hovered()) {
		st.trail.SetHover(cell, hit, now)
	}
}

func resolveHexPalette(tok *theme.Tokens) theme.BackdropPalette {
	if tok == nil {
		tok = theme.Resolve(theme.AppearanceLight, false)
	}
	return tok.BackdropPalette()
}

func sampleExitOrigin(origin func() ui.Point) (float32, float32) {
	if origin == nil {
		return backdropcore.NormalizeExitOrigin(0, 0)
	}
	pt := readers.UntrackValue(origin)
	return backdropcore.NormalizeExitOrigin(pt.X, pt.Y)
}

// Hexagon builds a clipped container that paints a responsive pointy-top
// hexagonal honeycomb backdrop behind body. At rest and once settled dismissed
// the backdrop requests zero animation frames. Moving a hover-capable pointer
// across open backdrop space lights the hexagon directly under the pointer and
// smoothly fades it back after exit without intercepting clicks, touch
// scrolling, or focus inside body. Interactive descendants inside body own
// pointer motion inside their bounds and release the backdrop's previously lit
// cell to fade cleanly.
//
// Set HexagonOptions.Dismissed to transition cleanly out of the resting
// honeycomb using ExitStyle (HexagonExitRipple, HexagonExitZoomFade, or
// HexagonExitSweep) while keeping body mounted with stable identity.
//
// Give the container a bounded parent or chain explicit dimensions on the
// returned element. body may be nil for a standalone backdrop box.
func Hexagon(o HexagonOptions, body func()) ui.Element {
	c := ui.Current()
	tokens := theme.TokensOf()
	pace := motion.PaceOf(motion.CadenceInteractive)
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()
	reduced := motion.Reduced()

	spec := backdropcore.NormalizeSpec(backdropcore.HexSpec{
		CellSize:     o.CellSize,
		CellGap:      o.CellGap,
		NoEdgeFade:   o.NoEdgeFade,
		FadeDuration: o.FadeDuration,
	})
	metrics := backdropcore.ComputeMetrics(spec)
	exitStyle := toCoreExitStyle(o.ExitStyle)
	exitDuration := backdropcore.NormalizeExitDuration(o.ExitDuration)

	st := &hexState{
		spec:            spec,
		metrics:         metrics,
		disabledUnknown: true,
	}
	alive := true

	root := ui.Box().Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.MinWidth(0),
		s.MinHeight(0),
		s.Overflow(s.Clip),
	)
	inView := root.InView(ui.InViewOptions{})

	var (
		gridLayer  ui.Element
		trailLayer ui.Element
		gridTimer  *paintutil.RepaintTimer
		trailTimer *paintutil.RepaintTimer
		sched      *mount.Scheduler
	)

	deliverExitComplete := func() {
		if !alive || !st.exitNotifyPending || st.exitNotified {
			return
		}
		if st.disabledUnknown || st.lastDisabled || !inView.Peek() || winHidden.Peek() || (sched != nil && sched.Disabled()) {
			return
		}
		st.exitNotifyPending = false
		st.exitNotified = true
		if o.OnExitComplete != nil {
			o.OnExitComplete()
		}
	}

	scheduleExitComplete := func() {
		if !alive || !st.exitNotifyPending || st.exitNotified || st.disabledUnknown || st.lastDisabled {
			return
		}
		if o.OnExitComplete == nil {
			st.exitNotifyPending = false
			st.exitNotified = true
			return
		}
		if sched != nil {
			sched.CancelAll()
			sched.Schedule(deliverExitComplete)
		}
	}

	onExitDeadline := func() {
		st.exitCancel = nil
		if !alive || !st.exiting {
			return
		}
		st.exiting = false
		if !st.exitNotified {
			st.exitNotifyPending = true
		}
		if gridLayer.Valid() {
			gridLayer.Repaint()
		}
	}

	// Paint static/exiting grid and animated trail as clipped layers inside root
	// so caller-chained Padding, Radius, Disabled, Draw, DrawOver, and
	// ObserveInput on root remain intact and aligned.
	root.Children(func() {
		gridLayer = ui.Box().Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.MinWidth(0),
			s.MinHeight(0),
		)
		gridTimer = paintutil.NewRepaintTimer(gridLayer)
		sched = mount.NewScheduler(gridLayer)

		// Capture-phase presses and raw touches across both open backdrop space
		// and foreground descendants clear any prior hover or trail immediately
		// without intercepting clicks or ancestor touch scrolling.
		mount.ObserveInput(gridLayer, func(ev ui.InputEvent) {
			if alive && st.handleInput(ev) && trailLayer.Valid() {
				trailLayer.Repaint()
			}
		})

		gridLayer.OnTouch(func(touch ui.Touch) {
			if alive && st.handleTouch(touch) && trailLayer.Valid() {
				trailLayer.Repaint()
			}
		})

		gridLayer.Draw(func(p *ui.Painter, r ui.Rect) {
			if p == nil {
				return
			}
			moving := false
			defer func() {
				if !moving {
					gridTimer.Cancel()
				}
			}()
			visible := paintutil.VisibleOverlap(r, p.Visible())
			st.observeDisabled(p.Disabled(), visible, sched, scheduleExitComplete)
			tok := paintutil.WindowTokens(p, tokens.Peek(), winActive.Peek())
			if !st.lastDismissed {
				paintRestingGrid(p, r, st, st.spec, st.metrics, resolveHexPalette(tok))
				return
			}
			if !st.exiting {
				return
			}
			moving = paintExitingGrid(p, r, st, resolveHexPalette(tok), pace.Peek(), winHidden.Peek(), winActive.Peek(), gridTimer, scheduleExitComplete)
		})

		gridLayer.Children(func() {
			trailLayer = ui.Box().Style(paintutil.CanvasStyle)
			trailTimer = paintutil.NewRepaintTimer(trailLayer)
			if o.Dismissed != nil {
				trailLayer.IgnoreInput(o.Dismissed)
			}

			trailLayer.OnHover(func(in bool) {
				if alive && st.handleHover(in, c.Now()) && trailLayer.Valid() {
					trailLayer.Repaint()
				}
			})

			trailLayer.OnPointerMove(func(x, y float32) {
				if alive && st.handlePointerMove(trailLayer, x, y, c.Now()) && trailLayer.Valid() {
					trailLayer.Repaint()
				}
			})

			trailLayer.Draw(func(p *ui.Painter, r ui.Rect) {
				if p == nil {
					return
				}
				moving := false
				defer func() {
					if !moving {
						trailTimer.Cancel()
					}
				}()
				disabled := p.Disabled()
				visible := paintutil.VisibleOverlap(r, p.Visible())
				st.observeDisabled(disabled, visible, sched, scheduleExitComplete)
				if st.lastDismissed {
					return
				}
				tok := paintutil.WindowTokens(p, tokens.Peek(), winActive.Peek())
				moving = paintActiveTrail(p, r, trailLayer, st, resolveHexPalette(tok), pace.Peek(), disabled, winHidden.Peek(), winActive.Peek(), trailTimer)
			})

			if body != nil {
				ui.Box().Style(
					s.Width(s.Fill),
					s.Height(s.Fill),
					s.MinWidth(0),
					s.MinHeight(0),
				).PassThrough(true).Children(body)
			}
		})
	})

	readers.WatchAny(func() any {
		return backdropWatchSnap{
			red:      reduced.Get(),
			dis:      prop.ReadBool(o.Dismissed),
			hidden:   winHidden.Get(),
			active:   winActive.Get(),
			inView:   inView.Get(),
			pace:     pace.Get(),
			tokStamp: paintutil.TokenStamp(tokens.Get()),
		}
	}, func(nextRaw, prevRaw any) {
		if !alive {
			return
		}
		next := nextRaw.(backdropWatchSnap)
		prev, hasPrev := prevRaw.(backdropWatchSnap)
		if !st.applyWatch(c, o, exitStyle, exitDuration, sched, gridTimer, trailTimer, scheduleExitComplete, onExitDeadline, next, prev, hasPrev) {
			return
		}
		if gridLayer.Valid() {
			gridLayer.Repaint()
		}
		if trailLayer.Valid() {
			trailLayer.Repaint()
		}
	})

	ui.OnCleanup(func() {
		alive = false
		st.cancelExitTimer()
		st.resetPointerTrail()
	})

	return root
}

func paintExitingGrid(
	p *ui.Painter,
	r ui.Rect,
	st *hexState,
	pal theme.BackdropPalette,
	pace motion.FramePace,
	winHidden bool,
	winActive bool,
	timer *paintutil.RepaintTimer,
	scheduleComplete func(),
) bool {
	if p == nil || !uimath.FinitePositive(r.W) || !uimath.FinitePositive(r.H) {
		return false
	}
	if st.lastDisabled {
		return false
	}
	if st.lastReduced || p.ReduceMotion() || winHidden || !winActive {
		st.cancelExitTimer()
		st.exiting = false
		if !st.exitNotified {
			st.exitNotifyPending = true
			if !winHidden && paintutil.VisibleOverlap(r, p.Visible()) {
				scheduleComplete()
			}
		}
		return false
	}

	now := p.Now()
	elapsed := now.Sub(st.exitStart)
	if elapsed < 0 {
		elapsed = 0
	}
	if elapsed >= st.exitDuration {
		st.cancelExitTimer()
		st.exiting = false
		if !st.exitNotified {
			st.exitNotifyPending = true
			scheduleComplete()
		}
		return false
	}

	progress := backdropcore.ExitProgress(st.exitStart, now, st.exitDuration)
	vis := p.Visible()
	if !paintutil.VisibleOverlap(r, vis) {
		return false
	}

	rowMin, rowMax, colMin, colMax := backdropcore.VisibleRangeIn(
		r.W, r.H, vis.X-r.X, vis.Y-r.Y, vis.W, vis.H, st.metrics,
	)
	draw := func() {
		paintExitingCells(p, r, &st.batchPath, &st.path, rowMin, rowMax, colMin, colMax, st.spec, st.metrics, pal, st.exitStyle, progress, st.exitOriginX, st.exitOriginY)
	}
	scale := backdropcore.ExitCanvasScale(st.exitStyle, progress)
	if scale != 1 {
		p.Transform(ui.Scaling(scale, scale).Around(r.X+r.W*0.5, r.Y+r.H*0.5), draw)
	} else {
		draw()
	}

	timer.Request(p, motion.BoundedFrameDelay(pace.EffectiveFPS(p.Accelerated()), 0))
	return true
}

func paintActiveTrail(
	p *ui.Painter,
	r ui.Rect,
	layer ui.Element,
	st *hexState,
	pal theme.BackdropPalette,
	pace motion.FramePace,
	disabled bool,
	winHidden bool,
	winActive bool,
	timer *paintutil.RepaintTimer,
) bool {
	if p == nil || !uimath.FinitePositive(r.W) || !uimath.FinitePositive(r.H) {
		return false
	}

	now := p.Now()
	if st.lastReduced || p.ReduceMotion() || disabled {
		st.clearVisualTrail()
		st.pressing = false
		st.lastRect = r
		st.lastBounds = layer.Bounds()
		st.hasRect = true
		return false
	}

	// Reproject a stationary pointer if layout bounds, ancestor poses, or a
	// temporary reduced-motion/disabled suspension invalidated local coordinates.
	bounds := layer.Bounds()
	if st.hovered && st.hasMousePos {
		if !st.hasRect || r != st.lastRect || bounds != st.lastBounds || !st.hasLocalPos {
			reprojectHoveredPointer(layer, r, st, st.metrics, now)
		} else if lx, ly, ok := layer.WindowToLocal(st.lastWinX, st.lastWinY); !ok ||
			lx != st.lastLocalX || ly != st.lastLocalY {
			reprojectHoveredPointer(layer, r, st, st.metrics, now)
		}
	}
	st.lastRect = r
	st.lastBounds = bounds
	st.hasRect = true

	needsFrame := st.trail.Prune(now, st.spec.FadeDuration)
	vis := p.Visible()
	if !paintutil.VisibleOverlap(r, vis) {
		return false
	}

	m := st.metrics
	spec := st.spec
	rowMin, rowMax, colMin, colMax := backdropcore.VisibleRangeIn(
		r.W, r.H, vis.X-r.X, vis.Y-r.Y, vis.W, vis.H, m,
	)
	path := &st.path
	hasHovered := st.trail.HasHovered()
	hoveredCell := st.trail.Hovered()
	rimApothem := max(float32(1), m.HalfWidth-m.RimWidth*0.5)
	coreApothem := max(float32(1), m.HalfWidth-m.RimWidth+0.35)
	for _, entry := range st.trail.Entries() {
		if entry.ID.Row < rowMin || entry.ID.Row > rowMax ||
			entry.ID.Col < colMin || entry.ID.Col > colMax {
			continue
		}
		cx, cy := backdropcore.CellCenter(entry.ID, m)
		weight := backdropcore.EdgeWeight(cx, cy, r.W, r.H, m, spec.NoEdgeFade)
		if weight <= hexEdgeAlphaCutoff {
			continue
		}
		rimIntensity := float32(1)
		coreIntensity := float32(1)
		if !(hasHovered && entry.ID == hoveredCell) {
			rimIntensity = backdropcore.DecayIntensity(entry.LitAt, now, spec.FadeDuration)
			coreIntensity = backdropcore.CoreDecayIntensity(entry.LitAt, now, spec.FadeDuration)
		}
		coreAlpha := coreIntensity * weight
		if coreAlpha > hexEdgeAlphaCutoff {
			if fill := pal.ActiveCore.Alpha(coreAlpha); fill.A > 0 {
				buildHexPathForApothem(path, r.X+cx, r.Y+cy, coreApothem)
				p.FillPath(path, fill)
			}
		}
		rimAlpha := rimIntensity * weight
		if rimAlpha > hexEdgeAlphaCutoff {
			if rim := pal.ActiveRim.Alpha(rimAlpha); rim.A > 0 {
				buildHexPathForApothem(path, r.X+cx, r.Y+cy, rimApothem)
				p.StrokePath(path, m.RimWidth, rim)
			}
		}
	}

	if needsFrame && !winHidden && winActive {
		timer.Request(p, motion.BoundedFrameDelay(pace.EffectiveFPS(p.Accelerated()), 0))
		return true
	}
	return false
}
