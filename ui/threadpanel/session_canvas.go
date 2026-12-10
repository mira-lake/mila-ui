package threadpanel

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	// SessionCanvasDefaultMaxWidth is the default maximum width in DIPs of the
	// centered Body and BottomDock column in standard scrollable reading mode.
	SessionCanvasDefaultMaxWidth float32 = 780
	// SessionCanvasDefaultLeftRailTop is the default top inset in DIPs for the
	// floating top-left LeftRail slot.
	SessionCanvasDefaultLeftRailTop float32 = 10
	// SessionCanvasDefaultLeftRailLeft is the default left inset in DIPs for
	// the floating top-left LeftRail slot.
	SessionCanvasDefaultLeftRailLeft float32 = 8
	// SessionCanvasDefaultLeftRailMinWidth is the default minimum effective
	// primary column width in DIPs required to mount the LeftRail slot.
	SessionCanvasDefaultLeftRailMinWidth float32 = 440
	// SessionCanvasDefaultLeftRailClearance is the default horizontal space in
	// DIPs reserved past LeftRailLeft so centered reading content never
	// collides with the floating rail.
	SessionCanvasDefaultLeftRailClearance float32 = 44
)

// SessionCanvasState retains per-session scroll position, measured viewport
// dimensions, and companion panel state for one mounted SessionCanvas. Its
// zero value is ready to use; retain one instance per mounted session and
// window. Call DismissTransient when switching sessions or hiding the canvas.
type SessionCanvasState struct {
	Scroll    ui.ScrollState
	Companion CompanionState

	lastViewportW float32
	lastViewportH float32
}

// DismissTransient closes open companion popovers and cancels any active
// card-reorder gesture without altering persistent preferences or scroll state.
func (s *SessionCanvasState) DismissTransient() {
	if s == nil {
		return
	}
	s.Companion.DismissTransient()
}

// SessionCanvasOptions configures a mechanism-agnostic SessionCanvas.
//
// In standard scrollable reading mode (FullBleed == false), Body is centered
// inside a full-width ui.Scroll so the vertical scrollbar always pins to the
// far-right edge of the canvas while Body and BottomDock shift left and
// re-center together whenever CompanionPane docks on the right.
//
// In FullBleed mode (FullBleed == true), the outer ui.Scroll is omitted so
// custom-scrolling or terminal viewports fill the canvas directly while still
// reserving right-side clearance for a docked CompanionPane and supporting the
// companion overlay and LeftRail slot.
type SessionCanvasOptions struct {
	Body              func()
	BottomDock        func()
	LeftRail          func()
	FullBleed         bool
	MaxWidth          float32
	BodyPaddingX      float32
	BodyPaddingTop    float32
	BodyPaddingBottom float32
	LeftRailTop       float32
	LeftRailLeft      float32
	LeftRailMinWidth  float32
	LeftRailClearance float32
	Companion         CompanionOptions
	Label             string
	ReduceMotion      bool
}

// SessionCanvas renders a mechanism-agnostic primary session canvas hosting an
// optional full-width scrollable reading track (or full-bleed custom viewport),
// an aligned BottomDock slot, an auto-hiding top-left LeftRail slot, and a
// true-floating dual-mode CompanionPane on the top-right.
//
// Retain one SessionCanvasState per mounted session and window; SessionCanvas
// panics if state is nil. It performs no I/O and starts no goroutines.
func SessionCanvas(c *ui.Context, state *SessionCanvasState, o SessionCanvasOptions) ui.Element {
	if state == nil {
		panic("threadpanel: SessionCanvas requires a non-nil *SessionCanvasState")
	}

	label := o.Label
	if label == "" {
		label = "Session canvas"
	}
	maxW := o.MaxWidth
	if maxW <= 0 {
		maxW = SessionCanvasDefaultMaxWidth
	}
	bodyPadX := o.BodyPaddingX
	if bodyPadX <= 0 {
		bodyPadX = theme.SpaceSection
	}
	bodyPadTop := o.BodyPaddingTop
	if bodyPadTop <= 0 {
		if len(o.Companion.Cards) > 0 {
			bodyPadTop = o.Companion.effectiveStackTop()
		} else {
			bodyPadTop = theme.SpacePanel
		}
	}
	bodyPadBottom := o.BodyPaddingBottom
	if bodyPadBottom <= 0 {
		bodyPadBottom = theme.SpaceControl
	}
	leftRailTop := o.LeftRailTop
	if leftRailTop <= 0 {
		leftRailTop = SessionCanvasDefaultLeftRailTop
	}
	leftRailLeft := o.LeftRailLeft
	if leftRailLeft <= 0 {
		leftRailLeft = SessionCanvasDefaultLeftRailLeft
	}
	leftRailMinW := o.LeftRailMinWidth
	if leftRailMinW <= 0 {
		leftRailMinW = SessionCanvasDefaultLeftRailMinWidth
	}
	leftRailClearance := o.LeftRailClearance
	if leftRailClearance <= 0 {
		leftRailClearance = SessionCanvasDefaultLeftRailClearance
	}

	root := ui.Box(c).Fill().MinWidth(0).MinHeight(0).
		Role(ui.RoleRegion).Label(label)
	mount.Bind(c, root, "session-canvas-mount", state, (*SessionCanvasState).DismissTransient)

	measuredW, measuredH := state.lastViewportW, state.lastViewportH
	if b := root.LayoutBounds(); b.W > 0 && b.H > 0 {
		measuredW, measuredH = b.W, b.H
	}
	if measuredW <= 0 || measuredH <= 0 {
		winW, winH := c.Size()
		if measuredW <= 0 {
			measuredW = winW
		}
		if measuredH <= 0 {
			measuredH = winH
		}
	}

	hasCompanion := len(o.Companion.Cards) > 0
	explicitW := hasCompanion && o.Companion.AvailableWidth > 0
	explicitH := hasCompanion && o.Companion.AvailableHeight > 0
	availW := measuredW
	if explicitW {
		availW = o.Companion.AvailableWidth
	}
	availH := measuredH
	if explicitH {
		availH = o.Companion.AvailableHeight
	}

	var prefs *CompanionPrefs
	var metrics CompanionMetrics
	if hasCompanion {
		prefs = o.Companion.Prefs
		if prefs == nil {
			prefs = &state.Companion.fallbackPrefs
		}
		prefs.Normalize(o.Companion.Cards)
		metrics = ResolveCompanionMetrics(availW, prefs, o.Companion)
	}

	primaryW := max(float32(0), availW-metrics.ReserveWidth)
	showLeftRail := o.LeftRail != nil && primaryW >= leftRailMinW

	// Re-layout cleanly on viewport size changes or docking/rail breakpoint crossings
	// for axes not explicitly supplied by the host.
	needMeasureW := !explicitW
	needMeasureH := !explicitH
	if needMeasureW || needMeasureH {
		renderedCanDock := metrics.CanDock
		renderedShowRail := showLeftRail
		hasLeftRail := o.LeftRail != nil
		dockMinW := o.Companion.effectiveDockMinWidth()
		globalDisabled := prefs != nil && prefs.GlobalDisabled
		userOpen := prefs.IsUserOpen()
		reserveWhenDocked := o.Companion.effectiveWidth() + o.Companion.effectiveRightInset()
		explicitAvailW := o.Companion.AvailableWidth
		svc := c.Services()
		root.DrawOver(func(_ *ui.Painter, r ui.Rect) {
			if r.W <= 0 || r.H <= 0 {
				return
			}
			effW := explicitAvailW
			if needMeasureW {
				effW = r.W
			}
			nextCanDock := hasCompanion && effW >= dockMinW && !globalDisabled
			nextDocked := nextCanDock && userOpen
			nextPrimaryW := effW
			if nextDocked {
				nextPrimaryW = max(float32(0), effW-reserveWhenDocked)
			}
			nextShowRail := hasLeftRail && nextPrimaryW >= leftRailMinW
			sizeChanged := false
			if needMeasureW && (state.lastViewportW <= 0 || math.Abs(float64(r.W-state.lastViewportW)) > 1) {
				sizeChanged = true
			}
			if needMeasureH && (state.lastViewportH <= 0 || math.Abs(float64(r.H-state.lastViewportH)) > 1) {
				sizeChanged = true
			}
			if sizeChanged || nextCanDock != renderedCanDock || nextShowRail != renderedShowRail {
				if needMeasureW {
					state.lastViewportW = r.W
				}
				if needMeasureH {
					state.lastViewportH = r.H
				}
				svc.Invalidate()
			}
		})
	}

	bodyPadLeft := bodyPadX
	if showLeftRail {
		bodyPadLeft = max(bodyPadLeft, leftRailLeft+leftRailClearance)
	}
	bodyPadRight := bodyPadX + metrics.ReserveWidth

	return root.Children(func() {
		ui.Column(c.Key("session-canvas-main")).Fill().MinWidth(0).MinHeight(0).Children(func() {
			if o.FullBleed {
				ui.Box(c.Key("session-canvas-fullbleed")).
					FillWidth().Grow(1).MinWidth(0).MinHeight(0).
					PaddingEnd(metrics.ReserveWidth).
					Children(func() {
						if o.Body != nil {
							o.Body()
						}
					})
				if o.BottomDock != nil {
					ui.Box(c.Key("session-canvas-dock-fullbleed")).
						FillWidth().Shrink(0).MinWidth(0).
						PaddingEnd(metrics.ReserveWidth).
						Children(func() {
							o.BottomDock()
						})
				}
			} else {
				// Full-width ui.Scroll pins the vertical scrollbar to the far-right
				// canvas edge regardless of whether the floating CompanionPane is open.
				scrollEl := ui.Scroll(c.Key("session-canvas-scroll")).
					TrackScroll(&state.Scroll).
					FillWidth().Grow(1).MinWidth(0).MinHeight(0).
					ScrollbarInsets(4, 0, 4, 0)
				if o.BottomDock != nil {
					fadeBg := theme.TokensOf(c).Surface.Canvas
					rtl := c.Direction() == ui.RightToLeft
					scroll := &state.Scroll
					scrollEl.DrawOver(func(pt *ui.Painter, r ui.Rect) {
						if scroll.MaxY <= 2 || scroll.Y >= scroll.MaxY-2 || r.W <= 0 || r.H <= 0 {
							return
						}
						fadeH := min(float32(24), r.H*0.20)
						const scrollbarGutter float32 = 12
						x := r.X
						w := r.W - scrollbarGutter
						if rtl {
							x = r.X + scrollbarGutter
						}
						if fadeH <= 0 || w <= 0 {
							return
						}
						pt.FillGradient(ui.Rect{X: x, Y: r.Y + r.H - fadeH, W: w, H: fadeH}, ui.LinearGradient{
							From:  paintutil.TransparentOf(fadeBg),
							To:    fadeBg,
							Angle: 180,
							End:   0.92,
						}, 0)
					})
				}
				scrollEl.Children(func() {
					ui.Column(c.Key("session-canvas-body-wrap")).
						FillWidth().MinWidth(0).AlignItems(ui.Center).
						Padding(bodyPadTop, 0, bodyPadBottom, 0).
						PaddingStart(bodyPadLeft).PaddingEnd(bodyPadRight).
						Children(func() {
							ui.Column(c.Key("session-canvas-body")).
								FillWidth().MaxWidth(maxW).MinWidth(0).
								Children(func() {
									if o.Body != nil {
										o.Body()
									}
								})
						})
				})

				if o.BottomDock != nil {
					ui.Column(c.Key("session-canvas-dock-wrap")).
						FillWidth().MinWidth(0).Shrink(0).AlignItems(ui.Center).
						Padding(theme.SpaceTight, 0, theme.SpaceGroup, 0).
						PaddingStart(bodyPadLeft).PaddingEnd(bodyPadRight).
						Children(func() {
							ui.Column(c.Key("session-canvas-dock")).
								FillWidth().MaxWidth(maxW).MinWidth(0).Gap(theme.SpaceTight).
								Children(func() {
									o.BottomDock()
								})
						})
				}
			}
		})

		if showLeftRail {
			ui.Box(c.Key("session-canvas-left-rail")).
				Absolute().Top(leftRailTop).Start(leftRailLeft).ZIndex(5).
				PassThrough().
				Children(func() {
					o.LeftRail()
				})
		}

		if hasCompanion {
			compOpts := o.Companion
			compOpts.Prefs = prefs
			compOpts.AvailableWidth = availW
			compOpts.AvailableHeight = availH
			if o.ReduceMotion {
				compOpts.ReduceMotion = true
			}
			c.Key("session-canvas-companion")
			renderCompanionPane(c, &state.Companion, compOpts, true)
		}
	})
}
