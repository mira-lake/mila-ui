package sessioncanvas

import (
	"math"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/backdropcore"
	"github.com/mira-lake/mila-ui/internal/uishared/composerface"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/panelchrome"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/backdrop"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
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
// per mounted canvas and window. Call Reset to clear transition state and
// re-arm a fresh launch cycle.
type LaunchState struct {
	reset          func()
	exitOriginY    float32
	canvasRect     ui.Rect
	composerMidY   float32
	hasComposerMid bool
}

// Reset clears ephemeral transition progress and measured launch metrics so the
// canvas stays reusable for a fresh launch cycle. Safe on a nil receiver and
// idempotent.
func (s *LaunchState) Reset() {
	if s == nil {
		return
	}
	if s.reset != nil {
		s.reset()
	}
	s.hasComposerMid = false
	s.exitOriginY = launchDefaultOriginY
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
// place so handoff completes with zero layout jump. Configure reduced motion
// via theme.WithReducedMotion or motion.Adopt.
type LaunchCanvasOptions struct {
	// Label sets the accessible region label. Empty defaults to "Launch canvas".
	Label prop.Text

	// Active controls whether the canvas is in its centered launch state (false)
	// or active session state (true). Transitioning false -> true runs one
	// finite full-canvas dissolve (or settles immediately under reduced motion)
	// and fires OnTransitionEnd once. Transitioning true -> false restores the
	// resting launch canvas cleanly.
	Active prop.Bool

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

	// Header renders optional top launch chrome above the centered stack (for
	// example a subtle mode selector or close control).
	Header func()

	// Title renders the primary launch heading above ContextBar and Composer.
	Title func()

	// ContextBar renders optional session context controls directly above
	// Composer.
	ContextBar func()

	// Composer renders the centered launch prompt slot. During the active
	// dissolve it fades out in place with the rest of the launch surface and
	// unmounts cleanly once faded.
	Composer func()

	// Notice renders an optional subtle banner below Composer during launch.
	Notice func()

	// Footer renders optional footer hints or secondary actions below Notice.
	Footer func()

	// SessionView renders the active session workspace at full canvas bounds
	// once Active is true (including any tab strip, bottom composer dock,
	// companion pane, or full-bleed terminal viewport owned by the host).
	SessionView func()

	// OnTransitionEnd fires once after a false -> true Active transition settles
	// (including immediately under reduced motion). It never fires when initially
	// mounted with Active == true.
	OnTransitionEnd func()
}

// LaunchCanvas composes backdrop.Hexagon, centered launch slots, and a calm
// full-canvas dissolve choreography into a mechanism-agnostic container.
//
// Retain one LaunchState per mounted canvas and window; LaunchCanvas panics if
// state is nil. Unmounting releases the animation and resets the state.
// LaunchCanvas performs no I/O and starts no goroutines.
func LaunchCanvas(state *LaunchState, o LaunchCanvasOptions) ui.Element {
	c := ui.Current()
	if state == nil {
		panic("sessioncanvas: LaunchCanvas requires a non-nil *LaunchState")
	}

	label := panelchrome.PropTextOr(o.Label, "Launch canvas")
	maxW := normalizeLaunchMaxWidth(o.MaxWidth)
	pad := resolveLaunchPadding(o.DockPadding)
	exitDur := backdropcore.NormalizeExitDuration(o.ExitDuration)
	root := ui.Box().Style(style.Size(style.Fill), style.MinWidth(0), style.MinHeight(0), style.Overflow(style.Clip)).Role(ui.RoleRegion).Label(label)
	active := ui.NewMemo(func() bool { return prop.ReadBool(o.Active) })
	reduced := motion.Reduced()
	gate := overlay.TrackAvailability(root, nil, nil)
	// The exit must settle during layout, before the frame is presented.
	indicator, _ := paintutil.PassiveCanvas(root, paintutil.WatchDisabledStyle)
	disabled := indicator.Size()
	origin := ui.NewSignal(float32(launchDefaultOriginY))
	progress := ui.NewSignal(float32(0))
	var started time.Time
	var pending, wasActive bool
	first := true
	// Both Show branches and inherited disabled state have settled at presentation.
	ui.AfterFrame(func() {
		if pending && progress.Peek() >= 1 && active.Peek() && !gate.Peek().Hidden && !paintutil.DisabledNow(root, indicator) {
			pending = false
			if o.OnTransitionEnd != nil {
				o.OnTransitionEnd()
			}
		}
	})
	loop := ui.OnFrame(func(f ui.Frame) bool {
		if !active.Peek() {
			return false
		}
		v := float32(f.Now.Sub(started)) / float32(exitDur)
		a := gate.Peek()
		if v >= 1 || paintutil.DisabledNow(root, indicator) || reduced.Peek() || a.Hidden || a.Inactive || !a.InView {
			progress.Set(1)
			return false
		}
		progress.Set(clampLaunch01(v))
		return true
	})
	loop.Stop()
	resetSeq := ui.NewSignal(0)
	state.reset = func() {
		// Active can change back to its previous value before the batch ends.
		resetSeq.Set(resetSeq.Peek() + 1)
		loop.Stop()
		pending = false
		wasActive = active.Peek()
		if wasActive {
			progress.Set(1)
		} else {
			progress.Set(0)
		}
	}
	mount.Bind(state, func(s *LaunchState) { *s = LaunchState{} })
	ui.OnCleanup(loop.Stop)

	const (
		launchBitActive    = 1 << 0
		launchBitInstant   = 1 << 1
		launchBitDisabled  = 1 << 2
		launchBitHidden    = 1 << 3
		launchBitWinActive = 1 << 4
		launchBitInView    = 1 << 5
	)
	readers.WatchInt(func() int {
		bits := resetSeq.Get() << 6
		if active.Get() {
			bits |= launchBitActive
		}
		if reduced.Get() {
			bits |= launchBitInstant
		}
		if disabled.Get().Width > 0 {
			bits |= launchBitDisabled
		}
		a := gate.Get()
		if a.Hidden {
			bits |= launchBitHidden
		}
		if !a.Inactive {
			bits |= launchBitWinActive
		}
		if a.InView {
			bits |= launchBitInView
		}
		return bits
	}, func(bits, _ int) {
		isActive := bits&launchBitActive != 0
		isInstant := bits&launchBitInstant != 0
		isOff := bits&launchBitDisabled != 0
		isHidden := bits&launchBitHidden != 0
		isWinActive := bits&launchBitWinActive != 0
		isInView := bits&launchBitInView != 0

		initial := first
		first = false
		changed := wasActive != isActive
		wasActive = isActive
		if !isActive {
			loop.Stop()
			pending = false
			progress.Set(0)
			return
		}
		if initial {
			progress.Set(1)
			return
		}
		if changed {
			state.prepareExitOrigin()
			origin.Set(state.exitOriginY)
			pending = true
			started = c.Now()
			progress.Set(0)
		}
		if isInstant || isOff || isHidden || !isWinActive || !isInView || c.Instant() || progress.Peek() >= 1 {
			loop.Stop()
			progress.Set(1)
		} else if changed {
			loop.Start()
		}
	})

	return root.Children(func() {
		// Retire the backdrop and its timer together when the exit settles.
		ui.Show(func() bool { return progress.Get() < 1 }, func() {
			backdrop.Hexagon(backdrop.HexagonOptions{
				NoEdgeFade:   true,
				Dismissed:    active.Get,
				ExitStyle:    o.ExitStyle,
				ExitOrigin:   func() ui.Point { return ui.Point{X: 0.5, Y: origin.Get()} },
				ExitDuration: exitDur,
			}, func() {
				stage := ui.Box().Key("launch-stage").Style(style.Size(style.Fill), style.MinWidth(0), style.MinHeight(0))
				stage.DrawOver(func(_ *ui.Painter, r ui.Rect) {
					if r.W > 0 && r.H > 0 {
						state.canvasRect = r
					}
				})
				stage.Children(func() {
					alpha := func() float32 { return 1 - launchEaseOutCubic(clampLaunch01(progress.Get()/launchOutFadeEnd)) }
					ui.Show(func() bool { return alpha() > launchAlphaCutoff }, func() { renderLaunchSurface(state, o, maxW, pad, active, alpha) })
				})
			}).Key("launch-backdrop").Style(style.Position(style.Absolute), style.Insets(0))
		})
		if o.SessionView != nil {
			ui.Show(active, func() {
				alpha := func() float32 {
					return launchEaseOutCubic(clampLaunch01((progress.Get() - launchSessionFadeFrom) / (launchSessionFadeTo - launchSessionFadeFrom)))
				}
				transparent := func() bool { return alpha() == 0 }
				ui.Box().Key("launch-session-view").IgnoreInput(transparent).AccessHidden(transparent).Style(
					style.Size(style.Fill),
					style.MinWidth(0),
					style.MinHeight(0),
					ui.LiveOpacity(alpha),
					ui.LivePose(func() style.Transform { return style.Transform{Y: launchSessionSettle * (1 - alpha())} }),
				).Children(o.SessionView)
			})
		}
	})
}

func renderLaunchSurface(state *LaunchState, o LaunchCanvasOptions, maxW float32, pad [4]float32, active ui.Reader[bool], alpha func() float32) {
	surface := ui.Box().Key("launch-surface").Style(
		style.Position(style.Absolute),
		style.Insets(0),
		style.ZIndex(2),
		style.MinWidth(0),
		style.MinHeight(0),
		ui.LiveOpacity(alpha),
		ui.LivePose(func() style.Transform { return style.Transform{Y: -launchDissolveLift * (1 - alpha())} }),
	).IgnoreInput(active.Get).AccessHidden(active.Get)
	surface.Children(func() {
		bottomGap := float32(0)
		if o.Composer != nil {
			bottomGap = theme.SpaceGroup
		}

		composerface.WithInputPause(active, func() {
			ui.Column().Key("launch-top-region").
				Style(style.Width(style.Fill), style.Grow(1), style.MinWidth(0), style.MinHeight(0), style.Align(style.Center), style.Padding(0, 0, bottomGap, 0)).
				Children(func() {
					if o.Header != nil {
						ui.Box().Key("launch-header").Style(style.Width(style.Fill), style.NoShrink(true), style.ZIndex(4)).PassThrough(true).Children(o.Header)
						ui.Box().Style(style.Grow(1), style.MinHeight(theme.SpaceControl)).AccessHidden(true)
					} else {
						ui.Box().Style(style.Grow(1), style.MinHeight(pad[0])).AccessHidden(true)
					}
					if o.Title == nil && o.ContextBar == nil {
						return
					}
					ui.Column().Style(style.Width(style.Fill), style.NoShrink(true), style.Padding(0, pad[1], 0, pad[3]), style.Align(style.Center)).Children(func() {
						ui.Column().Key("launch-top-chrome").
							Style(style.Width(style.Fill), style.MaxWidth(maxW), style.MinWidth(0), style.Align(style.Center), style.Gap(theme.SpaceControl)).
							Children(func() {
								if o.Title != nil {
									ui.Column().Key("launch-title").Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center)).Children(func() {
										o.Title()
									})
								}
								if o.ContextBar != nil {
									ui.Column().Key("launch-context-bar").Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center)).Children(func() {
										o.ContextBar()
									})
								}
							})
					})
				})

			if o.Composer != nil {
				ui.Column().Key("launch-composer-row").
					Style(style.Width(style.Fill), style.NoShrink(true), style.MinWidth(0), style.Align(style.Center), style.Padding(0, pad[1], 0, pad[3])).
					Children(func() {
						composerSlot := ui.Column().Key("launch-composer").
							Style(style.Width(style.Fill), style.MaxWidth(maxW), style.MinWidth(0))
						composerSlot.Children(func() {
							o.Composer()
						})
						composerSlot.DrawOver(func(_ *ui.Painter, r ui.Rect) {
							if r.W > 0 && r.H > 0 {
								state.composerMidY = r.Y + r.H*0.5
								state.hasComposerMid = true
							} else {
								state.hasComposerMid = false
							}
						})
					})
			} else {
				state.hasComposerMid = false
			}

			ui.Column().Key("launch-bottom-region").
				Style(style.Width(style.Fill), style.Grow(1), style.MinWidth(0), style.MinHeight(0), style.Align(style.Center), style.Padding(theme.SpaceTight, pad[1], pad[2], pad[3])).
				Children(func() {
					if o.Notice == nil && o.Footer == nil {
						return
					}
					ui.Column().Key("launch-bottom-chrome").
						Style(style.Width(style.Fill), style.MaxWidth(maxW), style.MinWidth(0), style.Align(style.Center), style.Gap(theme.SpaceControl)).
						Children(func() {
							if o.Notice != nil {
								ui.Column().Key("launch-notice").Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center)).Children(func() {
									o.Notice()
								})
							}
							if o.Footer != nil {
								ui.Column().Key("launch-footer").Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center)).Children(func() {
									o.Footer()
								})
							}
						})
				})
		}).Key("launch-stack").Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0))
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
	if math.IsNaN(float64(v)) {
		return 0
	}
	return uimath.Clamp01(v)
}

func launchEaseOutCubic(t float32) float32 {
	u := 1 - clampLaunch01(t)
	return 1 - u*u*u
}
