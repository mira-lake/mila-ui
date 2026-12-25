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

type hexPalette struct {
	restSeam   s.Color
	activeCore s.Color
	activeRim  s.Color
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

func (st *hexState) clearTrail() {
	st.trail.Clear()
	st.hasMousePos = false
	st.hasLocalPos = false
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

func resolveHexPalette(tok *theme.Tokens) hexPalette {
	if tok == nil {
		tok = theme.Resolve(theme.AppearanceLight, false)
	}
	switch {
	case tok.Traits.FlatRestingSurfaces:
		// OLED Pure Black keeps resting tile interiors transparent (#000000 canvas)
		// with single whisper-faint neutral seams and a velvety dark-silver hover glow.
		if tok.HighContrast {
			return hexPalette{
				restSeam:   tok.Surface.Canvas.Mix(tok.Border.Hairline, 0.52),
				activeCore: tok.Surface.Canvas.Mix(tok.Selection.Surface, 0.72),
				activeRim:  tok.Surface.Canvas.Mix(tok.Border.Subtle, 0.62),
			}
		}
		return hexPalette{
			restSeam:   tok.Surface.Canvas.Mix(tok.Border.Hairline, 0.32),
			activeCore: tok.Surface.Canvas.Mix(tok.Selection.Surface, 0.48),
			activeRim:  tok.Surface.Canvas.Mix(tok.Border.Subtle, 0.42),
		}
	case tok.Mode == theme.AppearanceDark:
		if tok.HighContrast {
			return hexPalette{
				restSeam:   tok.Surface.Canvas.Mix(tok.Text.Primary, 0.070),
				activeCore: tok.Surface.Canvas.Mix(tok.Text.Primary, 0.070),
				activeRim:  tok.Surface.Canvas.Mix(tok.Text.Primary, 0.19),
			}
		}
		return hexPalette{
			restSeam:   tok.Surface.Canvas.Mix(tok.Text.Primary, 0.022),
			activeCore: tok.Surface.Canvas.Mix(tok.Text.Primary, 0.034),
			activeRim:  tok.Surface.Canvas.Mix(tok.Text.Primary, 0.090),
		}
	default:
		if tok.HighContrast {
			return hexPalette{
				restSeam:   tok.Surface.Canvas.Mix(tok.Text.Primary, 0.085),
				activeCore: tok.Surface.Canvas.Mix(tok.Text.Primary, 0.070),
				activeRim:  tok.Surface.Canvas.Mix(tok.Text.Primary, 0.20),
			}
		}
		return hexPalette{
			restSeam:   tok.Surface.Canvas.Mix(tok.Text.Primary, 0.042),
			activeCore: tok.Surface.Canvas.Mix(tok.Text.Primary, 0.040),
			activeRim:  tok.Surface.Canvas.Mix(tok.Text.Primary, 0.115),
		}
	}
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
		sched = mount.NewScheduler(gridLayer)

		// Capture-phase presses and raw touches across both open backdrop space
		// and foreground descendants clear any prior hover or trail immediately
		// without intercepting clicks or ancestor touch scrolling.
		mount.ObserveInput(gridLayer, func(ev ui.InputEvent) {
			if !alive {
				return
			}
			switch ev.Kind {
			case ui.InputPointerDown:
				st.pressing = true
				if !st.lastDismissed && (st.trail.HasHovered() || len(st.trail.Entries()) > 0 || st.hasMousePos) {
					st.clearTrail()
					if trailLayer.Valid() {
						trailLayer.Repaint()
					}
				}
			case ui.InputPointerUp:
				st.pressing = false
			}
		})

		gridLayer.OnTouch(func(touch ui.Touch) {
			if !alive {
				return
			}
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
				st.clearTrail()
				if trailLayer.Valid() {
					trailLayer.Repaint()
				}
			}
		})

		gridLayer.Draw(func(p *ui.Painter, r ui.Rect) {
			if p == nil {
				return
			}
			disabled := p.Disabled()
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
			} else if st.exitNotifyPending && !st.exitNotified && !st.exiting {
				scheduleExitComplete()
			}

			tok := paintutil.WindowTokens(p, tokens.Peek(), winActive.Peek())
			if !st.lastDismissed {
				paintRestingGrid(p, r, st, st.spec, st.metrics, resolveHexPalette(tok))
				return
			}
			if !st.exiting {
				return
			}
			paintExitingGrid(p, r, st, resolveHexPalette(tok), pace.Peek(), winHidden.Peek(), scheduleExitComplete)
		})

		gridLayer.Children(func() {
			trailLayer = ui.Box().Style(paintutil.CanvasStyle)
			if o.Dismissed != nil {
				trailLayer.IgnoreInput(o.Dismissed)
			}

			trailLayer.OnHover(func(in bool) {
				if !alive {
					return
				}
				st.hovered = in
				if !in {
					st.pressing = false
					st.hasMousePos = false
					st.hasLocalPos = false
					if st.trail.HasHovered() {
						st.trail.SetHover(backdropcore.CellID{}, false, c.Now())
						if trailLayer.Valid() {
							trailLayer.Repaint()
						}
					}
				}
			})

			trailLayer.OnPointerMove(func(x, y float32) {
				if !alive || st.lastDismissed || st.lastReduced || st.lastDisabled || st.pressing || len(st.activeTouches) > 0 {
					return
				}
				st.hovered = true
				wx, wy := trailLayer.LocalToWindow(x, y)
				st.lastWinX, st.lastWinY, st.hasMousePos = wx, wy, true
				st.lastLocalX, st.lastLocalY, st.hasLocalPos = x, y, true
				cell, hit := backdropcore.HitTest(x, y, st.metrics)
				if hit != st.trail.HasHovered() || (hit && cell != st.trail.Hovered()) {
					st.trail.SetHover(cell, hit, c.Now())
					if trailLayer.Valid() {
						trailLayer.Repaint()
					}
				}
			})

			trailLayer.Draw(func(p *ui.Painter, r ui.Rect) {
				if p == nil {
					return
				}
				disabled := p.Disabled()
				st.lastDisabled = disabled
				st.disabledUnknown = false
				if st.lastDismissed {
					return
				}
				tok := paintutil.WindowTokens(p, tokens.Peek(), winActive.Peek())
				paintActiveTrail(p, r, trailLayer, st, resolveHexPalette(tok), pace.Peek(), disabled, winHidden.Peek())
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

	type backdropWatchSnap struct {
		red      bool
		dis      bool
		hidden   bool
		active   bool
		inView   bool
		pace     motion.FramePace
		tokStamp uint64
	}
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
			// While offscreen or hidden, cached paintDisabled may grow stale if an
			// ancestor toggles Disabled; wait for a fresh enabled paint before
			// delivering exit completion.
			st.disabledUnknown = true
			if sched != nil {
				sched.CancelAll()
			}
		}

		st.lastReduced = next.red

		canDeliverNow := next.inView && !next.hidden && !st.disabledUnknown && !st.lastDisabled && (sched == nil || !sched.Disabled())
		instantExit := next.red || st.lastDisabled || next.hidden || c.Instant()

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
			if sched != nil {
				sched.CancelAll()
			}
			if next.dis {
				st.clearTrail()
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
			st.exiting = false
			if !st.exitNotified {
				st.exitNotifyPending = true
				if canDeliverNow {
					scheduleExitComplete()
				}
			}
		}

		if !next.dis && (next.red || st.lastDisabled || len(st.activeTouches) > 0 || st.pressing) {
			st.clearTrail()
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
		st.clearTrail()
	})

	return root
}

func paintRestingGrid(
	p *ui.Painter,
	r ui.Rect,
	st *hexState,
	spec backdropcore.HexSpec,
	m backdropcore.HexMetrics,
	pal hexPalette,
) {
	if p == nil || !uimath.FinitePositive(r.W) || !uimath.FinitePositive(r.H) {
		return
	}
	vis := p.Visible()
	if !paintutil.VisibleOverlap(r, vis) {
		return
	}

	rowMin, rowMax, colMin, colMax := backdropcore.VisibleRangeIn(
		r.W, r.H, vis.X-r.X, vis.Y-r.Y, vis.W, vis.H, m,
	)
	paintUniformSeamGrid(p, r, &st.batchPath, &st.path, rowMin, rowMax, colMin, colMax, spec, m, pal.restSeam)
}

func paintUniformSeamGrid(
	p *ui.Painter,
	r ui.Rect,
	batchPath, segPath *ui.Path,
	rowMin, rowMax, colMin, colMax int,
	spec backdropcore.HexSpec,
	m backdropcore.HexMetrics,
	baseSeam s.Color,
) {
	if baseSeam.A == 0 {
		return
	}
	// Draw each cell's three unique right-side shared seams once so neighboring
	// honeycomb tiles meet along one crisp, non-overlapping channel.
	// Full-opacity interior seam arcs (or all arcs when NoEdgeFade is set) are
	// accumulated into one compound path for a single StrokePath call; perimeter
	// segments evaluate EdgeWeight at each midpoint for symmetric edge fade.
	batchPath.Reset()
	batchPath.Cap(ui.RoundCap).Join(ui.RoundJoin)
	hasBatch := false

	for row := rowMin; row <= rowMax; row++ {
		for col := colMin; col <= colMax; col++ {
			id := backdropcore.CellID{Col: col, Row: row}
			cx, cy := backdropcore.CellCenter(id, m)
			pts := backdropcore.SharedSeamArc(cx, cy, m)
			if spec.NoEdgeFade {
				appendSeamArcPath(batchPath, r.X, r.Y, pts)
				hasBatch = true
				continue
			}
			w0 := backdropcore.EdgeWeight((pts[0][0]+pts[1][0])*0.5, (pts[0][1]+pts[1][1])*0.5, r.W, r.H, m, false)
			w1 := backdropcore.EdgeWeight((pts[1][0]+pts[2][0])*0.5, (pts[1][1]+pts[2][1])*0.5, r.W, r.H, m, false)
			w2 := backdropcore.EdgeWeight((pts[2][0]+pts[3][0])*0.5, (pts[2][1]+pts[3][1])*0.5, r.W, r.H, m, false)
			if w0 == 1 && w1 == 1 && w2 == 1 {
				appendSeamArcPath(batchPath, r.X, r.Y, pts)
				hasBatch = true
				continue
			}
			weights := [3]float32{w0, w1, w2}
			for i, w := range weights {
				if w <= hexEdgeAlphaCutoff {
					continue
				}
				if w == 1 {
					appendSeamSegmentPath(batchPath, r.X+pts[i][0], r.Y+pts[i][1], r.X+pts[i+1][0], r.Y+pts[i+1][1])
					hasBatch = true
					continue
				}
				seam := baseSeam.Alpha(w)
				if seam.A == 0 {
					continue
				}
				buildSeamSegmentPath(segPath, r.X+pts[i][0], r.Y+pts[i][1], r.X+pts[i+1][0], r.Y+pts[i+1][1])
				p.StrokePath(segPath, m.SeamWidth, seam)
			}
		}
	}
	if hasBatch {
		p.StrokePath(batchPath, m.SeamWidth, baseSeam)
	}
}

func paintExitingGrid(
	p *ui.Painter,
	r ui.Rect,
	st *hexState,
	pal hexPalette,
	pace motion.FramePace,
	winHidden bool,
	scheduleComplete func(),
) {
	if p == nil || !uimath.FinitePositive(r.W) || !uimath.FinitePositive(r.H) {
		return
	}
	if st.lastDisabled {
		return
	}
	if st.lastReduced || p.ReduceMotion() || winHidden {
		st.cancelExitTimer()
		st.exiting = false
		if !st.exitNotified {
			st.exitNotifyPending = true
			scheduleComplete()
		}
		return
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
		return
	}

	progress := backdropcore.ExitProgress(st.exitStart, now, st.exitDuration)
	vis := p.Visible()
	if !paintutil.VisibleOverlap(r, vis) {
		return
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

	motion.RequestFrame(p, pace)
}

func paintExitingCells(
	p *ui.Painter,
	r ui.Rect,
	batchPath, path *ui.Path,
	rowMin, rowMax, colMin, colMax int,
	spec backdropcore.HexSpec,
	m backdropcore.HexMetrics,
	pal hexPalette,
	style backdropcore.ExitStyle,
	progress, originX, originY float32,
) {
	frame := backdropcore.NewExitFrame(style, progress, r.W, r.H, originX, originY)
	if style == backdropcore.ExitZoomFade {
		sample := frame.Sample(0, 0)
		if sample.SeamAlpha <= hexEdgeAlphaCutoff {
			return
		}
		paintUniformSeamGrid(p, r, batchPath, path, rowMin, rowMax, colMin, colMax, spec, m, pal.restSeam.Alpha(sample.SeamAlpha))
		return
	}

	rimApothem := max(float32(1), m.HalfWidth-m.RimWidth*0.5)
	exitRimWidth := max(float32(1.2), m.RimWidth*0.75)

	batchPath.Reset()
	batchPath.Cap(ui.RoundCap).Join(ui.RoundJoin)
	hasBatch := false

	for row := rowMin; row <= rowMax; row++ {
		for col := colMin; col <= colMax; col++ {
			id := backdropcore.CellID{Col: col, Row: row}
			cx, cy := backdropcore.CellCenter(id, m)
			pts := backdropcore.SharedSeamArc(cx, cy, m)

			var segWeights [3]float32
			allFull := true
			anyVisible := false
			for i := 0; i < 3; i++ {
				mx := (pts[i][0] + pts[i+1][0]) * 0.5
				my := (pts[i][1] + pts[i+1][1]) * 0.5
				sample := frame.Sample(mx, my)
				w := sample.SeamAlpha
				if !spec.NoEdgeFade && w > hexEdgeAlphaCutoff {
					w *= backdropcore.EdgeWeight(mx, my, r.W, r.H, m, false)
				}
				segWeights[i] = w
				if w < 1 {
					allFull = false
				}
				if w > hexEdgeAlphaCutoff {
					anyVisible = true
				}
			}

			if allFull && pal.restSeam.A > 0 {
				appendSeamArcPath(batchPath, r.X, r.Y, pts)
				hasBatch = true
			} else if anyVisible && pal.restSeam.A > 0 {
				for i, w := range segWeights {
					if w <= hexEdgeAlphaCutoff {
						continue
					}
					if w >= 1 {
						appendSeamSegmentPath(batchPath, r.X+pts[i][0], r.Y+pts[i][1], r.X+pts[i+1][0], r.Y+pts[i+1][1])
						hasBatch = true
						continue
					}
					seam := pal.restSeam.Alpha(w)
					if seam.A == 0 {
						continue
					}
					buildSeamSegmentPath(path, r.X+pts[i][0], r.Y+pts[i][1], r.X+pts[i+1][0], r.Y+pts[i+1][1])
					p.StrokePath(path, m.SeamWidth, seam)
				}
			}

			cellSample := frame.Sample(cx, cy)
			if cellSample.RimGlow > hexEdgeAlphaCutoff {
				edgeW := backdropcore.EdgeWeight(cx, cy, r.W, r.H, m, spec.NoEdgeFade)
				rimAlpha := cellSample.RimGlow * edgeW * hexExitRimScale
				if rimAlpha > hexEdgeAlphaCutoff {
					if rim := pal.activeRim.Alpha(rimAlpha); rim.A > 0 {
						buildHexPathForApothem(path, r.X+cx, r.Y+cy, rimApothem)
						p.StrokePath(path, exitRimWidth, rim)
					}
				}
			}
		}
	}
	if hasBatch {
		p.StrokePath(batchPath, m.SeamWidth, pal.restSeam)
	}
}

func paintActiveTrail(
	p *ui.Painter,
	r ui.Rect,
	layer ui.Element,
	st *hexState,
	pal hexPalette,
	pace motion.FramePace,
	disabled bool,
	winHidden bool,
) {
	if p == nil || !uimath.FinitePositive(r.W) || !uimath.FinitePositive(r.H) {
		return
	}

	now := p.Now()
	if st.lastReduced || p.ReduceMotion() || disabled {
		st.clearTrail()
		st.pressing = false
		st.lastRect = r
		st.lastBounds = layer.Bounds()
		st.hasRect = true
		return
	}

	// Reproject a stationary pointer if layout bounds or ancestor poses shifted under it.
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
		return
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
			if fill := pal.activeCore.Alpha(coreAlpha); fill.A > 0 {
				buildHexPathForApothem(path, r.X+cx, r.Y+cy, coreApothem)
				p.FillPath(path, fill)
			}
		}
		rimAlpha := rimIntensity * weight
		if rimAlpha > hexEdgeAlphaCutoff {
			if rim := pal.activeRim.Alpha(rimAlpha); rim.A > 0 {
				buildHexPathForApothem(path, r.X+cx, r.Y+cy, rimApothem)
				p.StrokePath(path, m.RimWidth, rim)
			}
		}
	}

	if needsFrame && !winHidden {
		motion.RequestFrame(p, pace)
	}
}

func appendSeamArcPath(path *ui.Path, ox, oy float32, pts [4][2]float32) {
	path.MoveTo(ox+pts[0][0], oy+pts[0][1])
	for i := 1; i < len(pts); i++ {
		path.LineTo(ox+pts[i][0], oy+pts[i][1])
	}
}

func appendSeamSegmentPath(path *ui.Path, x0, y0, x1, y1 float32) {
	path.MoveTo(x0, y0)
	path.LineTo(x1, y1)
}

func buildSeamSegmentPath(path *ui.Path, x0, y0, x1, y1 float32) {
	path.Reset()
	path.Cap(ui.RoundCap)
	path.MoveTo(x0, y0)
	path.LineTo(x1, y1)
}

func buildHexPathForApothem(path *ui.Path, cx, cy, apothem float32) {
	verts := backdropcore.HexVerticesForApothem(cx, cy, apothem)
	path.Reset()
	path.Join(ui.MiterJoin)
	path.MoveTo(verts[0][0], verts[0][1])
	for i := 1; i < len(verts); i++ {
		path.LineTo(verts[i][0], verts[i][1])
	}
	path.Close()
}
