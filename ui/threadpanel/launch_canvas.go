package threadpanel

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/backdropcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/backdrop"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	// LaunchCanvasDefaultMaxWidth is the default maximum width in DIPs of the
	// centered launch column.
	LaunchCanvasDefaultMaxWidth float32 = 760

	launchDefaultOriginY  = backdropcore.DefaultExitOriginY
	launchDissolveLift    = float32(10)
	launchSessionSettle   = float32(6)
	launchOutFadeEnd      = float32(0.58)
	launchSessionFadeFrom = float32(0.15)
	launchSessionFadeTo   = float32(0.90)
	launchAlphaCutoff     = float32(0.01)
	launchOffsetEpsilon   = float32(0.25)
	launchProgressKey     = "launch-canvas-progress"
)

// LaunchMode identifies the target session kind launched from LaunchCanvas.
// Both LaunchModeChat and LaunchModeCLI share the same unified full-canvas
// dissolve choreography into SessionView.
type LaunchMode string

const (
	// LaunchModeChat identifies a conversational session launch. It is the
	// zero-value default.
	LaunchModeChat LaunchMode = "chat"

	// LaunchModeCLI identifies an interactive terminal or CLI session launch.
	LaunchModeCLI LaunchMode = "cli"
)

// LaunchState retains ephemeral transition phase and resting launch metrics for
// one mounted LaunchCanvas. Its zero value is ready to use; keep one instance
// per mounted canvas and window. Call Reset to re-arm a fresh launch state, and
// call Close when retiring the canvas early.
type LaunchState struct {
	initialized    bool
	lastActive     bool
	transitioning  bool
	settledActive  bool
	notifyPending  bool
	notified       bool
	notifySeq      uint64
	exitDuration   time.Duration
	exitOriginY    float32
	canvasRect     ui.Rect
	composerMidY   float32
	hasComposerMid bool
	launchHeaderH  float32
	lastDisabled   bool
}

// Reset clears ephemeral transition progress and measured launch metrics so the
// canvas is ready for a fresh launch cycle. Calling Reset on a nil receiver is
// a safe no-op.
func (s *LaunchState) Reset() {
	if s == nil {
		return
	}
	*s = LaunchState{}
}

// Close releases ephemeral transition state for this LaunchCanvas. It is safe
// to call on a nil receiver or repeatedly, and is also invoked automatically
// when the mounted LaunchCanvas unmounts.
func (s *LaunchState) Close() {
	if s == nil {
		return
	}
	s.Reset()
}

func (s *LaunchState) prepareExitOrigin() {
	s.exitOriginY = launchDefaultOriginY
	if !s.hasComposerMid || s.canvasRect.H <= 0 {
		return
	}
	normY := (s.composerMidY - s.canvasRect.Y) / s.canvasRect.H
	if normY > 0.05 && normY < 0.95 {
		s.exitOriginY = normY
	}
}

// LaunchCanvasOptions configures a mechanism-agnostic LaunchCanvas.
//
// When Active is false, LaunchCanvas paints a full-bleed resting
// backdrop.Hexagon (NoEdgeFade: true) behind the centered launch surface
// (Header, Title, ContextBar, Composer, Notice, Footer) with zero idle
// animation frames.
//
// Transitioning Active from false to true plays a unified full-canvas dissolve
// choreography for both LaunchModeChat and LaunchModeCLI: the honeycomb exits
// using ExitStyle, the entire launch surface dissolves softly upward in place
// as an inert pass-through overlay and unmounts once faded, and SessionView
// mounts immediately at full final canvas geometry while fading gently into
// place so handoff completes with zero layout jump.
type LaunchCanvasOptions struct {
	// Label sets the accessible region label. Empty defaults to "Launch canvas".
	Label string

	// Active controls whether the canvas is in its centered launch state (false)
	// or active session state (true). Transitioning false -> true runs one
	// finite full-canvas dissolve (or settles immediately under ReduceMotion)
	// and fires OnTransitionEnd once. Transitioning true -> false restores the
	// resting launch canvas cleanly.
	Active bool

	// Mode identifies the target session kind (LaunchModeChat or LaunchModeCLI).
	// Both modes share the same unified full-canvas dissolve choreography into
	// SessionView.
	Mode LaunchMode

	// ExitStyle selects the honeycomb exit choreography passed to
	// backdrop.Hexagon. Empty defaults to backdrop.HexagonExitRipple.
	ExitStyle backdrop.HexagonExitStyle

	// ExitDuration overrides the launch-to-active dissolve duration.
	// Non-positive values default to 340 milliseconds; positive values clamp to
	// [120ms, 1200ms].
	ExitDuration time.Duration

	// MaxWidth caps the centered launch column width in DIPs. Non-positive or
	// non-finite values default to 760.
	MaxWidth float32

	// DockPadding sets [top, right, bottom, left] insets in DIPs for the
	// centered launch stack. The zero value defaults to
	// [theme.SpaceSection, theme.SpaceSection, theme.SpaceSection, theme.SpaceSection].
	DockPadding [4]float32

	// ReduceMotion suppresses animated launch choreography in addition to window
	// and system reduced-motion settings.
	ReduceMotion bool

	// Header renders optional top launch chrome above the centered stack (for
	// example a subtle mode selector or close control).
	Header func(*ui.Context)

	// Title renders the primary launch heading above ContextBar and Composer.
	Title func(*ui.Context)

	// ContextBar renders optional session context controls directly above
	// Composer.
	ContextBar func(*ui.Context)

	// Composer renders the centered launch prompt slot. During the active
	// dissolve it fades out in place with the rest of the launch surface and
	// unmounts cleanly once faded.
	Composer func(*ui.Context)

	// Notice renders an optional subtle banner below Composer during launch.
	Notice func(*ui.Context)

	// Footer renders optional footer hints or secondary actions below Notice.
	Footer func(*ui.Context)

	// SessionView renders the active session workspace at full canvas bounds
	// once Active is true (including any tab strip, bottom composer dock,
	// companion pane, or full-bleed terminal viewport owned by the host).
	SessionView func(*ui.Context)

	// OnTransitionEnd fires once after a false -> true Active transition settles
	// (including immediately under ReduceMotion). It never fires when initially
	// mounted with Active: true.
	OnTransitionEnd func()
}

// LaunchCanvas composes backdrop.Hexagon, centered launch slots, and a calm
// full-canvas dissolve choreography into a mechanism-agnostic container.
//
// Retain one LaunchState per mounted canvas and window; LaunchCanvas panics if
// state is nil. Unmounting automatically calls state.Close via mount.Bind.
// LaunchCanvas performs no I/O and starts no goroutines.
func LaunchCanvas(c *ui.Context, state *LaunchState, o LaunchCanvasOptions) ui.Element {
	if state == nil {
		panic("threadpanel: a retained LaunchState is required")
	}

	label := o.Label
	if label == "" {
		label = "Launch canvas"
	}
	maxW := normalizeLaunchMaxWidth(o.MaxWidth)
	pad := resolveLaunchPadding(o.DockPadding)
	exitDur := backdropcore.NormalizeExitDuration(o.ExitDuration)
	reduced := motion.Reduced(c, o.ReduceMotion)
	windowHidden := c.WindowHidden()

	root := ui.Box(c).Fill().MinWidth(0).MinHeight(0).Clip().
		Role(ui.RoleRegion).Label(label)
	services := c.Services()
	mount.Bind(c, root, "launch-canvas-mount", state, (*LaunchState).Close)
	watch := paintutil.BindDisabledWatch(c, root)

	disabledNow := root.IsDisabled() || state.lastDisabled
	instant := reduced || windowHidden || c.Instant() || disabledNow

	if !state.initialized {
		state.initialized = true
		state.lastActive = o.Active
		state.exitOriginY = launchDefaultOriginY
		if o.Active {
			state.transitioning = false
			state.settledActive = true
			state.notifyPending = false
			state.notified = true
			root.Jump(launchProgressKey, 1)
		} else {
			state.transitioning = false
			state.settledActive = false
			state.notifyPending = false
			state.notified = false
			root.Jump(launchProgressKey, 0)
		}
	} else if o.Active != state.lastActive {
		state.lastActive = o.Active
		if o.Active {
			state.exitDuration = exitDur
			state.prepareExitOrigin()
			if instant {
				state.transitioning = false
				state.settledActive = true
				state.notifyPending = true
				state.notified = false
				root.Jump(launchProgressKey, 1)
			} else {
				state.transitioning = true
				state.settledActive = false
				state.notifyPending = false
				state.notified = false
				root.Jump(launchProgressKey, 0)
			}
		} else {
			state.transitioning = false
			state.settledActive = false
			state.notifyPending = false
			state.notified = false
			root.Jump(launchProgressKey, 0)
		}
	} else if state.transitioning && instant {
		state.transitioning = false
		state.settledActive = true
		root.Jump(launchProgressKey, 1)
		if !state.notified {
			state.notifyPending = true
		}
	}

	var progress float32
	if state.transitioning {
		progress = clampLaunch01(root.AnimateTo(launchProgressKey, 1, ui.Animation{
			Duration: state.exitDuration,
			Ease:     ui.Linear,
		}))
		if root.Settled(launchProgressKey) || progress >= 1 {
			state.transitioning = false
			state.settledActive = true
			progress = 1
			if !state.notified {
				state.notifyPending = true
			}
		}
	} else if o.Active {
		progress = 1
	}

	var outAlpha, outLift, sessionAlpha, sessionSettleY float32
	if state.transitioning {
		outP := clampLaunch01(progress / launchOutFadeEnd)
		outEased := launchEaseOutCubic(outP)
		outAlpha = 1 - outEased
		outLift = launchDissolveLift * outEased

		sessionP := clampLaunch01((progress - launchSessionFadeFrom) / (launchSessionFadeTo - launchSessionFadeFrom))
		sessionEased := launchEaseOutCubic(sessionP)
		sessionAlpha = sessionEased
		sessionSettleY = launchSessionSettle * (1 - sessionEased)
	} else if o.Active {
		sessionAlpha = 1
	} else {
		outAlpha = 1
	}

	hexOriginY := state.exitOriginY
	if hexOriginY <= 0 || hexOriginY > 1 {
		hexOriginY = launchDefaultOriginY
	}
	hexDur := exitDur
	if state.transitioning && state.exitDuration > 0 {
		hexDur = state.exitDuration
	}

	root.Children(func() {
		c.Key("launch-backdrop")
		backdrop.Hexagon(c, backdrop.HexagonOptions{
			NoEdgeFade:   true,
			Dismissed:    o.Active,
			ExitStyle:    o.ExitStyle,
			ExitOriginX:  0.5,
			ExitOriginY:  hexOriginY,
			ExitDuration: hexDur,
			ReduceMotion: reduced,
		}, func() {
			ui.Box(c.Key("launch-stage")).Fill().MinWidth(0).MinHeight(0).Children(func() {
				if o.Active {
					if o.SessionView != nil {
						sessionWrap := ui.Box(c.Key("launch-session-view")).Fill().MinWidth(0).MinHeight(0)
						if state.transitioning {
							if sessionAlpha < 1 {
								sessionWrap.Opacity(sessionAlpha)
							}
							if sessionSettleY > launchOffsetEpsilon {
								sessionWrap.Translate(0, sessionSettleY)
							}
						}
						sessionWrap.Children(func() {
							o.SessionView(c)
						})
					}
					if state.transitioning && outAlpha > launchAlphaCutoff {
						renderLaunchSurface(c, services, state, o, maxW, pad, true, outAlpha, outLift)
					}
					return
				}

				renderLaunchSurface(c, services, state, o, maxW, pad, false, 1, 0)
			})
		})

		if state.notifyPending && !state.notified && !root.IsDisabled() {
			if o.OnTransitionEnd == nil {
				if !disabledNow {
					state.notifyPending = false
					state.notified = true
				}
			} else {
				state.notifySeq++
				cb := o.OnTransitionEnd
				mount.ScheduleAction(c, launchEndActionKey(state.notifySeq), func() {
					if state.notifyPending && !state.notified {
						state.notifyPending = false
						state.notified = true
						cb()
					}
				})
			}
		}
	})

	if !state.settledActive || state.notifyPending {
		root.DrawOver(func(_ *ui.Painter, r ui.Rect) {
			state.canvasRect = r
			watch.Sample(c, &state.lastDisabled)
		})
	}

	return root
}

type launchEndActionKey uint64

func renderLaunchSurface(
	c *ui.Context,
	services ui.Services,
	state *LaunchState,
	o LaunchCanvasOptions,
	maxW float32,
	pad [4]float32,
	outgoing bool,
	alpha, lift float32,
) {
	if outgoing &&
		o.Header == nil && o.Title == nil && o.ContextBar == nil &&
		o.Composer == nil && o.Notice == nil && o.Footer == nil {
		return
	}

	// Keep the same surface key across resting and outgoing frames so child
	// ui.Local state and mount lifetimes stay intact until final unmount.
	surface := ui.Box(c.Key("launch-surface")).MinWidth(0).MinHeight(0)
	if outgoing {
		surface.Absolute().Top(0).Left(0).Right(0).Bottom(0).ZIndex(2).
			PassThrough().IgnoreInput(true).AccessHidden(true)
		if alpha < 1 {
			surface.Opacity(alpha)
		}
		if lift > launchOffsetEpsilon {
			surface.Translate(0, -lift)
		}
	} else {
		surface.Fill()
	}

	surface.Children(func() {
		topPad := pad[0]
		if o.Header != nil && state.launchHeaderH > 0 {
			topPad = max(topPad, state.launchHeaderH+theme.SpaceControl)
		}
		bottomGap := float32(0)
		if o.Composer != nil {
			bottomGap = theme.SpaceGroup
		}

		ui.Column(c.Key("launch-stack")).Fill().MinWidth(0).MinHeight(0).Children(func() {
			ui.Column(c.Key("launch-top-region")).
				FillWidth().Grow(1).MinWidth(0).MinHeight(0).
				Justify(ui.End).AlignItems(ui.Center).
				Padding(topPad, pad[1], bottomGap, pad[3]).
				Children(func() {
					if o.Title == nil && o.ContextBar == nil {
						return
					}
					ui.Column(c.Key("launch-top-chrome")).
						FillWidth().MaxWidth(maxW).MinWidth(0).
						AlignItems(ui.Center).Gap(theme.SpaceControl).
						Children(func() {
							if o.Title != nil {
								ui.Column(c.Key("launch-title")).FillWidth().MinWidth(0).AlignItems(ui.Center).Children(func() {
									o.Title(c)
								})
							}
							if o.ContextBar != nil {
								ui.Column(c.Key("launch-context-bar")).FillWidth().MinWidth(0).AlignItems(ui.Center).Children(func() {
									o.ContextBar(c)
								})
							}
						})
				})

			if o.Composer != nil {
				ui.Column(c.Key("launch-composer-row")).
					FillWidth().Shrink(0).MinWidth(0).AlignItems(ui.Center).
					Padding(0, pad[1], 0, pad[3]).
					Children(func() {
						composerSlot := ui.Column(c.Key("launch-composer")).
							FillWidth().MaxWidth(maxW).MinWidth(0)
						composerSlot.Children(func() {
							o.Composer(c)
						})
						if !outgoing {
							composerSlot.DrawOver(func(_ *ui.Painter, r ui.Rect) {
								if r.H > 0 {
									state.composerMidY = r.Y + r.H*0.5
									state.hasComposerMid = true
								} else {
									state.hasComposerMid = false
								}
							})
						}
					})
			} else if !outgoing {
				state.hasComposerMid = false
			}

			ui.Column(c.Key("launch-bottom-region")).
				FillWidth().Grow(1).MinWidth(0).MinHeight(0).
				AlignItems(ui.Center).
				Padding(theme.SpaceTight, pad[1], pad[2], pad[3]).
				Children(func() {
					if o.Notice == nil && o.Footer == nil {
						return
					}
					ui.Column(c.Key("launch-bottom-chrome")).
						FillWidth().MaxWidth(maxW).MinWidth(0).
						AlignItems(ui.Center).Gap(theme.SpaceControl).
						Children(func() {
							if o.Notice != nil {
								ui.Column(c.Key("launch-notice")).FillWidth().MinWidth(0).AlignItems(ui.Center).Children(func() {
									o.Notice(c)
								})
							}
							if o.Footer != nil {
								ui.Column(c.Key("launch-footer")).FillWidth().MinWidth(0).AlignItems(ui.Center).Children(func() {
									o.Footer(c)
								})
							}
						})
				})
		})

		if o.Header != nil {
			headerWrap := ui.Box(c.Key("launch-header")).
				Absolute().Top(0).Left(0).Right(0).ZIndex(4).PassThrough()
			headerWrap.Children(func() {
				o.Header(c)
			})
			if !outgoing {
				headerWrap.DrawOver(func(_ *ui.Painter, r ui.Rect) {
					if math.Abs(float64(r.H-state.launchHeaderH)) > 0.5 {
						state.launchHeaderH = r.H
						services.Invalidate()
					}
				})
			}
		} else if !outgoing {
			state.launchHeaderH = 0
		}
	})
}

func normalizeLaunchMaxWidth(v float32) float32 {
	if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) || v <= 0 {
		return LaunchCanvasDefaultMaxWidth
	}
	return v
}

func resolveLaunchPadding(pad [4]float32) [4]float32 {
	if pad == [4]float32{} {
		return [4]float32{theme.SpaceSection, theme.SpaceSection, theme.SpaceSection, theme.SpaceSection}
	}
	var out [4]float32
	for i, v := range pad {
		if !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0) && v > 0 {
			out[i] = v
		}
	}
	return out
}

func clampLaunch01(v float32) float32 {
	if math.IsNaN(float64(v)) || v <= 0 {
		return 0
	}
	if math.IsInf(float64(v), 0) || v >= 1 {
		return 1
	}
	return v
}

func launchEaseOutCubic(t float32) float32 {
	u := 1 - clampLaunch01(t)
	return 1 - u*u*u
}
