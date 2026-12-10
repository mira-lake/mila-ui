package backdrop

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/backdropcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/motion"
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
	// HexagonExitRipple expands a radial wavefront outward from
	// (ExitOriginX, ExitOriginY), briefly catching a restrained rim glow along
	// the wave ring while dissolving cells behind it to transparent. It is the
	// zero-value default.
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
// and ExitDuration defaults to 340 milliseconds.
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

	// ReduceMotion disables pointer hover lighting, trail transitions, and
	// animated exit choreography for this backdrop in addition to window and
	// system reduced-motion settings.
	ReduceMotion bool

	// Dismissed hides the honeycomb when true. Transitioning from false to true
	// plays one finite exit animation selected by ExitStyle over ExitDuration
	// (or clears immediately under ReduceMotion) and invokes OnExitComplete
	// once. Transitioning from true back to false restores the resting
	// honeycomb cleanly. While settled at Dismissed: true, the backdrop skips
	// painting cells and requests zero animation frames.
	Dismissed bool

	// ExitStyle selects the geometric choreography played when Dismissed
	// transitions from false to true. Empty or unrecognized values default to
	// HexagonExitRipple.
	ExitStyle HexagonExitStyle

	// ExitOriginX sets the optional normalized horizontal origin in (0, 1] for
	// HexagonExitRipple. Non-positive, out-of-range, or non-finite values
	// default to 0.5.
	ExitOriginX float32

	// ExitOriginY sets the optional normalized vertical origin in (0, 1] for
	// HexagonExitRipple. Non-positive, out-of-range, or non-finite values
	// default to 0.48.
	ExitOriginY float32

	// ExitDuration overrides the duration of the Dismissed exit choreography.
	// Non-positive values default to 340 milliseconds; positive values are
	// clamped to [120ms, 1200ms].
	ExitDuration time.Duration

	// OnExitComplete is invoked once after a false -> true Dismissed transition
	// finishes (including immediately under ReduceMotion). It never fires when
	// the backdrop is initially mounted with Dismissed: true.
	OnExitComplete func()
}

type hexPalette struct {
	restSeam   ui.Color
	activeCore ui.Color
	activeRim  ui.Color
}

type hexState struct {
	trail         backdropcore.Trail
	lastCellSize  float32
	lastCellGap   float32
	geometryReady bool
	lastDisabled  bool
	hasRect       bool
	lastRect      ui.Rect
	hasMousePos   bool
	lastWinX      float32
	lastWinY      float32
	hasInputPos   bool
	lastInputX    float32
	lastInputY    float32
	pressObserved bool
	path          ui.Path

	initialized       bool
	lastDismissed     bool
	exiting           bool
	exitNotifyPending bool
	exitNotified      bool
	exitNotifySeq     uint64
	finishPending     bool
	exitStart         time.Time
	exitDuration      time.Duration
	exitStyle         backdropcore.ExitStyle
	exitOriginX       float32
	exitOriginY       float32
}

func resolveHexPalette(tok theme.Tokens) hexPalette {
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

// Hexagon builds a clipped container that paints a responsive pointy-top
// hexagonal honeycomb backdrop behind body. At rest and once settled dismissed
// the backdrop requests zero animation frames. Moving a hover-capable pointer
// across open backdrop space and normal foreground controls lights the hexagon
// directly under the pointer and smoothly fades it back after exit without
// intercepting clicks, touch scrolling, or focus inside body. Descendants that
// install their own raw HandleInput own pointer motion inside their bounds and
// release the backdrop's previously lit cell to fade cleanly. Place custom
// raw-input controls inside body rather than wrapping Hexagon in an ancestor
// raw HandleInput handler.
//
// Set HexagonOptions.Dismissed to transition cleanly out of the resting
// honeycomb using ExitStyle (HexagonExitRipple, HexagonExitZoomFade, or
// HexagonExitSweep) while keeping body mounted with stable identity.
//
// Key the call with c.Key(...) when sibling order can change. Give the
// container a bounded parent or chain explicit dimensions on the returned
// element. body may be nil for a standalone backdrop box.
func Hexagon(c *ui.Context, o HexagonOptions, body func()) ui.Element {
	spec := backdropcore.NormalizeSpec(backdropcore.HexSpec{
		CellSize:     o.CellSize,
		CellGap:      o.CellGap,
		NoEdgeFade:   o.NoEdgeFade,
		FadeDuration: o.FadeDuration,
	})
	metrics := backdropcore.ComputeMetrics(spec)
	reduced := motion.Reduced(c, o.ReduceMotion)
	pace := motion.PaceOf(c, motion.CadenceInteractive)
	pal := resolveHexPalette(theme.TokensOf(c))
	services := c.Services()
	windowHidden := c.WindowHidden()

	root := ui.Box(c).Fill().MinWidth(0).MinHeight(0).Clip()
	watch := paintutil.BindDisabledWatch(c, root)
	st := ui.Local(root, "backdrop-hexagon", func() hexState { return hexState{} })
	now := c.Now()

	geomChanged := st.geometryReady && (st.lastCellSize != spec.CellSize || st.lastCellGap != spec.CellGap)
	st.lastCellSize = spec.CellSize
	st.lastCellGap = spec.CellGap
	st.geometryReady = true

	exitDur := backdropcore.NormalizeExitDuration(o.ExitDuration)
	exitStyle := toCoreExitStyle(o.ExitStyle)
	exitOriginX, exitOriginY := backdropcore.NormalizeExitOrigin(o.ExitOriginX, o.ExitOriginY)
	instantExit := reduced || root.IsDisabled() || st.lastDisabled || windowHidden || c.Instant()

	if !st.initialized {
		st.initialized = true
		st.lastDismissed = o.Dismissed
		if o.Dismissed {
			st.exiting = false
			st.exitNotifyPending = false
			st.exitNotified = true
		}
	} else if o.Dismissed != st.lastDismissed {
		st.lastDismissed = o.Dismissed
		if o.Dismissed {
			st.trail.Clear()
			st.hasMousePos = false
			st.hasInputPos = false
			st.pressObserved = false
			st.finishPending = false
			if instantExit {
				st.exiting = false
				st.exitNotifyPending = true
				st.exitNotified = false
			} else {
				st.exiting = true
				st.exitNotifyPending = false
				st.exitNotified = false
				st.exitStart = now
				st.exitDuration = exitDur
				st.exitStyle = exitStyle
				st.exitOriginX = exitOriginX
				st.exitOriginY = exitOriginY
				c.After(exitDur)
			}
		} else {
			st.exiting = false
			st.exitNotifyPending = false
			st.exitNotified = false
			st.finishPending = false
			st.exitStart = time.Time{}
		}
	} else if st.exiting {
		if instantExit {
			st.exiting = false
			st.finishPending = false
			if !st.exitNotified {
				st.exitNotifyPending = true
			}
		} else {
			elapsed := now.Sub(st.exitStart)
			if elapsed < 0 {
				st.exitStart = now
				elapsed = 0
			}
			if elapsed >= st.exitDuration {
				st.exiting = false
				st.finishPending = false
				if !st.exitNotified {
					st.exitNotifyPending = true
				}
			} else {
				c.After(st.exitDuration - elapsed)
			}
		}
	}

	// Paint static grid and animated trail as clipped in-flow layers beneath
	// body so root.Clip() (and caller-chained Radius) clips both layers.
	// Cell transitions run a window frame on pointer move, while subsequent
	// decay frames after pointer settle or exit replay only the active layer
	// via paintPart. While settled dismissed, skip painting and input work
	// entirely while preserving the exact child key hierarchy for body.
	root.Children(func() {
		c.Key("backdrop-grid")
		gridLayer := ui.Box(c).Fill().MinWidth(0).MinHeight(0)
		switch {
		case !o.Dismissed:
			gridLayer.Draw(func(p *ui.Painter, r ui.Rect) {
				paintRestingGrid(p, r, st, spec, metrics, pal)
			})
		case st.exiting:
			gridLayer.Draw(func(p *ui.Painter, r ui.Rect) {
				paintExitingGrid(c, p, r, watch, st, spec, metrics, pal, pace, services)
			})
		}

		gridLayer.Children(func() {
			c.Key("backdrop-trail")
			trailLayer := ui.Box(c).Fill().MinWidth(0).MinHeight(0)
			if !o.Dismissed {
				hovered := trailLayer.Hovered()
				hasTouch := len(trailLayer.Touches()) > 0

				if reduced || root.IsDisabled() || hasTouch || st.pressObserved {
					st.pressObserved = false
					st.trail.Clear()
					st.hasMousePos = false
					st.hasInputPos = false
				} else {
					if geomChanged {
						st.trail.Clear()
						if hovered && st.hasMousePos && st.hasRect {
							lx := st.lastWinX - st.lastRect.X
							ly := st.lastWinY - st.lastRect.Y
							if lx >= 0 && lx <= st.lastRect.W && ly >= 0 && ly <= st.lastRect.H {
								st.lastInputX, st.lastInputY, st.hasInputPos = lx, ly, true
								cell, hit := backdropcore.HitTest(lx, ly, metrics)
								st.trail.SetHover(cell, hit, now)
							}
						}
					}
					if !hovered {
						st.hasMousePos = false
						st.hasInputPos = false
						st.trail.SetHover(backdropcore.CellID{}, false, now)
					} else if st.trail.HasHovered() {
						// While a cell is actively hovered, check PointerPosition
						// passively so moving into a descendant with its own
						// HandleInput releases the old cell instead of freezing it.
						// Because this only runs while hovered, flagTrackPointer
						// stays unset at rest and during touch scrolling.
						px, py, over := trailLayer.PointerPosition()
						if !over || (st.hasInputPos && (uimath.Abs32(px-st.lastInputX) > 0.5 || uimath.Abs32(py-st.lastInputY) > 0.5)) {
							st.hasMousePos = false
							st.hasInputPos = false
							st.trail.SetHover(backdropcore.CellID{}, false, now)
							// Run one follow-up build with HasHovered()==false so
							// flagTrackPointer drops immediately rather than
							// lingering across paint-only decay frames.
							c.Invalidate()
						}
					}
				}

				// Attach pointer tracking directly to trailLayer so caller-chained
				// Padding keeps hit-testing aligned with the painted box r, and
				// return false so clicks and native touch scrolling stay untouched.
				trailLayer.HandleInput(func(ev ui.InputEvent) bool {
					if reduced || st.lastDisabled {
						return false
					}
					switch ev.Kind {
					case ui.InputPointerMove:
						switch ev.Pointer {
						case ui.PointerMouse, ui.PointerPen:
							st.pressObserved = false
							st.lastInputX, st.lastInputY, st.hasInputPos = ev.X, ev.Y, true
							if st.hasRect {
								st.lastWinX = st.lastRect.X + ev.X
								st.lastWinY = st.lastRect.Y + ev.Y
								st.hasMousePos = true
							}
							cell, hit := backdropcore.HitTest(ev.X, ev.Y, metrics)
							if hit != st.trail.HasHovered() || (hit && cell != st.trail.Hovered()) {
								st.trail.SetHover(cell, hit, ev.Time)
								services.Invalidate()
							}
						case ui.PointerTouch:
							st.pressObserved = false
							if st.trail.HasHovered() || len(st.trail.Entries()) > 0 || st.hasMousePos || st.hasInputPos {
								st.hasMousePos = false
								st.hasInputPos = false
								st.trail.Clear()
								services.Invalidate()
							}
						}
					case ui.InputPointerDown, ui.InputPointerUp:
						switch ev.Pointer {
						case ui.PointerMouse, ui.PointerPen:
							// Confirmed mouse/pen press directly on trailLayer (not
							// a descendant HandleInput child or touch); clear the
							// capture-phase pressObserved flag set by ObserveInput.
							st.pressObserved = false
						case ui.PointerTouch:
							st.pressObserved = false
							if st.trail.HasHovered() || len(st.trail.Entries()) > 0 || st.hasMousePos || st.hasInputPos {
								st.hasMousePos = false
								st.hasInputPos = false
								st.trail.Clear()
								services.Invalidate()
							}
						}
					}
					return false
				})

				// Observe capture-phase presses across descendants. If a press is
				// intercepted by a child with its own HandleInput (or a scrollbar),
				// trailLayer.HandleInput does not run to clear pressObserved, so
				// the next build clears any prior hover/trail immediately—including
				// touch taps on a child straddling the same cell.
				trailLayer.ObserveInput(func(ev ui.InputEvent) {
					if ev.Kind != ui.InputPointerDown {
						return
					}
					if st.trail.HasHovered() || len(st.trail.Entries()) > 0 || st.hasMousePos || st.hasInputPos {
						st.pressObserved = true
					}
				})

				trailLayer.Draw(func(p *ui.Painter, r ui.Rect) {
					paintActiveTrail(c, p, r, watch, st, spec, metrics, pal, pace, reduced, hovered)
				})
			}

			if body != nil {
				trailLayer.Children(body)
			}
		})

		if st.exitNotifyPending && !st.exitNotified && !root.IsDisabled() {
			if o.OnExitComplete == nil {
				if !st.lastDisabled {
					st.exitNotifyPending = false
					st.exitNotified = true
				}
			} else {
				st.exitNotifySeq++
				cb := o.OnExitComplete
				mount.ScheduleAction(c, hexExitActionKey(st.exitNotifySeq), func() {
					if st.exitNotifyPending && !st.exitNotified {
						st.exitNotifyPending = false
						st.exitNotified = true
						cb()
					}
				})
			}
		}
	})

	return root
}

type hexExitActionKey uint64

func paintRestingGrid(
	p *ui.Painter,
	r ui.Rect,
	st *hexState,
	spec backdropcore.HexSpec,
	m backdropcore.HexMetrics,
	pal hexPalette,
) {
	if p == nil || r.W <= 0 || r.H <= 0 ||
		math.IsNaN(float64(r.W)) || math.IsNaN(float64(r.H)) {
		return
	}
	vis := p.Visible()
	if !paintutil.VisibleOverlap(r, vis) {
		return
	}

	rowMin, rowMax, colMin, colMax := backdropcore.VisibleRangeIn(
		r.W, r.H, vis.X-r.X, vis.Y-r.Y, vis.W, vis.H, m,
	)
	paintUniformSeamGrid(p, r, &st.path, rowMin, rowMax, colMin, colMax, spec, m, pal.restSeam)
}

func paintUniformSeamGrid(
	p *ui.Painter,
	r ui.Rect,
	path *ui.Path,
	rowMin, rowMax, colMin, colMax int,
	spec backdropcore.HexSpec,
	m backdropcore.HexMetrics,
	baseSeam ui.Color,
) {
	if baseSeam.A == 0 {
		return
	}
	// Draw each cell's three unique right-side shared seams once so neighboring
	// honeycomb tiles meet along one crisp, non-overlapping channel.
	// Strictly interior cells (or NoEdgeFade) batch all 3 edges into one arc;
	// perimeter cells evaluate EdgeWeight at each individual segment midpoint so
	// every edge of a boundary hexagon fades symmetrically with zero orphan arcs.
	for row := rowMin; row <= rowMax; row++ {
		for col := colMin; col <= colMax; col++ {
			id := backdropcore.CellID{Col: col, Row: row}
			cx, cy := backdropcore.CellCenter(id, m)
			pts := backdropcore.SharedSeamArc(cx, cy, m)
			if spec.NoEdgeFade {
				buildSeamArcPath(path, r.X, r.Y, pts)
				p.StrokePath(path, m.SeamWidth, baseSeam)
				continue
			}
			w0 := backdropcore.EdgeWeight((pts[0][0]+pts[1][0])*0.5, (pts[0][1]+pts[1][1])*0.5, r.W, r.H, m, false)
			w1 := backdropcore.EdgeWeight((pts[1][0]+pts[2][0])*0.5, (pts[1][1]+pts[2][1])*0.5, r.W, r.H, m, false)
			w2 := backdropcore.EdgeWeight((pts[2][0]+pts[3][0])*0.5, (pts[2][1]+pts[3][1])*0.5, r.W, r.H, m, false)
			if w0 == 1 && w1 == 1 && w2 == 1 {
				buildSeamArcPath(path, r.X, r.Y, pts)
				p.StrokePath(path, m.SeamWidth, baseSeam)
				continue
			}
			weights := [3]float32{w0, w1, w2}
			for i, w := range weights {
				if w <= hexEdgeAlphaCutoff {
					continue
				}
				seam := baseSeam.Alpha(w)
				if seam.A == 0 {
					continue
				}
				buildSeamSegmentPath(path, r.X+pts[i][0], r.Y+pts[i][1], r.X+pts[i+1][0], r.Y+pts[i+1][1])
				p.StrokePath(path, m.SeamWidth, seam)
			}
		}
	}
}

func paintExitingGrid(
	c *ui.Context,
	p *ui.Painter,
	r ui.Rect,
	watch paintutil.DisabledWatch,
	st *hexState,
	spec backdropcore.HexSpec,
	m backdropcore.HexMetrics,
	pal hexPalette,
	pace motion.FramePace,
	services ui.Services,
) {
	if p == nil || r.W <= 0 || r.H <= 0 ||
		math.IsNaN(float64(r.W)) || math.IsNaN(float64(r.H)) {
		return
	}
	if disabled, _ := watch.Sample(c, &st.lastDisabled); disabled {
		if !st.finishPending {
			st.finishPending = true
			services.Invalidate()
		}
		return
	}

	now := p.Now()
	elapsed := now.Sub(st.exitStart)
	if elapsed < 0 {
		elapsed = 0
	}
	if elapsed >= st.exitDuration {
		if !st.finishPending {
			st.finishPending = true
			services.Invalidate()
		}
		return
	}

	progress := backdropcore.ExitProgress(st.exitStart, now, st.exitDuration)
	vis := p.Visible()
	if paintutil.VisibleOverlap(r, vis) {
		rowMin, rowMax, colMin, colMax := backdropcore.VisibleRangeIn(
			r.W, r.H, vis.X-r.X, vis.Y-r.Y, vis.W, vis.H, m,
		)
		draw := func() {
			paintExitingCells(p, r, &st.path, rowMin, rowMax, colMin, colMax, spec, m, pal, st.exitStyle, progress, st.exitOriginX, st.exitOriginY)
		}
		scale := backdropcore.ExitCanvasScale(st.exitStyle, progress)
		if scale != 1 {
			p.Transform(ui.Scaling(scale, scale), r.X+r.W*0.5, r.Y+r.H*0.5, draw)
		} else {
			draw()
		}
	}

	if !c.WindowHidden() {
		motion.RequestFrame(p, pace)
	}
}

func paintExitingCells(
	p *ui.Painter,
	r ui.Rect,
	path *ui.Path,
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
		paintUniformSeamGrid(p, r, path, rowMin, rowMax, colMin, colMax, spec, m, pal.restSeam.Alpha(sample.SeamAlpha))
		return
	}

	rimApothem := max(float32(1), m.HalfWidth-m.RimWidth*0.5)
	exitRimWidth := max(float32(1.2), m.RimWidth*0.75)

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
				buildSeamArcPath(path, r.X, r.Y, pts)
				p.StrokePath(path, m.SeamWidth, pal.restSeam)
			} else if anyVisible && pal.restSeam.A > 0 {
				for i, w := range segWeights {
					if w <= hexEdgeAlphaCutoff {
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
}

func paintActiveTrail(
	c *ui.Context,
	p *ui.Painter,
	r ui.Rect,
	watch paintutil.DisabledWatch,
	st *hexState,
	spec backdropcore.HexSpec,
	m backdropcore.HexMetrics,
	pal hexPalette,
	pace motion.FramePace,
	reduced bool,
	hovered bool,
) {
	if p == nil || r.W <= 0 || r.H <= 0 ||
		math.IsNaN(float64(r.W)) || math.IsNaN(float64(r.H)) {
		return
	}

	now := p.Now()
	disabled, _ := watch.Sample(c, &st.lastDisabled)
	if reduced || disabled {
		st.trail.Clear()
		st.hasMousePos = false
		st.hasInputPos = false
		st.pressObserved = false
		st.lastRect = r
		st.hasRect = true
		return
	}

	// Reproject a stationary pointer if the container shifted or resized under it.
	if st.hasRect && r != st.lastRect && hovered && st.hasMousePos {
		lx := st.lastWinX - r.X
		ly := st.lastWinY - r.Y
		if lx >= 0 && lx <= r.W && ly >= 0 && ly <= r.H {
			st.lastInputX, st.lastInputY, st.hasInputPos = lx, ly, true
			cell, hit := backdropcore.HitTest(lx, ly, m)
			if hit != st.trail.HasHovered() || (hit && cell != st.trail.Hovered()) {
				st.trail.SetHover(cell, hit, now)
			}
		} else if st.trail.HasHovered() {
			st.hasInputPos = false
			st.trail.SetHover(backdropcore.CellID{}, false, now)
		}
	}
	st.lastRect = r
	st.hasRect = true

	needsFrame := st.trail.Prune(now, spec.FadeDuration)
	vis := p.Visible()
	if !paintutil.VisibleOverlap(r, vis) {
		return
	}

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

	if needsFrame && !c.WindowHidden() {
		motion.RequestFrame(p, pace)
	}
}

func buildSeamArcPath(path *ui.Path, ox, oy float32, pts [4][2]float32) {
	path.Reset()
	path.Cap(ui.RoundCap).Join(ui.RoundJoin)
	path.MoveTo(ox+pts[0][0], oy+pts[0][1])
	for i := 1; i < len(pts); i++ {
		path.LineTo(ox+pts[i][0], oy+pts[i][1])
	}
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
