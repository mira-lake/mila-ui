package recorder

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/recordercore"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Phase describes the caller-reported recording state.
type Phase uint8

const (
	// Idle shows the microphone, ready to request a recording.
	Idle Phase = iota
	// Recording shows supplied samples and elapsed time with cancel and finish.
	Recording
	// Processing keeps the strip open while the caller prepares the result.
	Processing
)

// Appearance selects the strip's surface without changing its behavior.
type Appearance uint8

const (
	// Outline uses a quiet border and the theme's surface.
	Outline Appearance = iota
	// Soft uses a softly filled surface without a visible border.
	Soft
	// Quiet shows only a quiet icon button while idle and smoothly reveals a
	// lifted bordered capsule with soft elevation as the strip expands.
	Quiet
)

// Size selects the recorder's height, anchor slot, icon scale and compact
// layout thresholds. Zero and unsupported values use SizeDefault.
type Size uint8

const (
	// SizeDefault is the standard 40-DIP recorder slot and capsule height.
	SizeDefault Size = iota
	// SizeMedium is the 36-DIP size matching button.Medium and SendButton Medium.
	SizeMedium
	// SizeSmall is the compact 28-DIP size matching button.Small and SendButton Small.
	SizeSmall
)

// Expansion selects how the capsule opens around the microphone.
type Expansion uint8

const (
	// Centered grows the control's layout width around its parent's alignment.
	Centered Expansion = iota
	// SlideLeft keeps a fixed square layout slot and reveals the capsule to its
	// left. The microphone and finish action share the same fixed center. The
	// caller supplies enough unclipped space to the left through Width.
	SlideLeft
	// SlideRight preserves the microphone slot and reveals the capsule to its right.
	SlideRight
	// SlideAuto prefers leftward expansion when it fits, otherwise chooses the
	// side with more room inside SlideBounds. The direction stays stable until
	// closing finishes, unless resizing leaves too little room for the actions.
	SlideAuto
	// InPlace keeps a fixed square layout slot matching Size and switches
	// states in place without expanding or sliding a capsule. Idle shows the
	// microphone, Recording switches in place to a calm accent-tinted live
	// four-bar equalizer (reactive to Samples when supplied) with elapsed time
	// in its tooltip and accessible value, and Processing shows a waiting arc
	// while preserving keyboard focus so Escape can still cancel.
	InPlace
)

// Options configures a controlled recording strip. Samples is amplitude
// history ordered oldest to newest; only its newest 56 values are displayed.
// Values are clamped to [0,1], and nonfinite values are treated as silence.
// Elapsed is supplied by the caller and never advances on its own.
// Size selects 40-DIP (SizeDefault), 36-DIP (SizeMedium) or 28-DIP (SizeSmall)
// geometry. Width defaults to 320 DIPs. Centered shrinks to the available
// parent width; Sliding modes keep a fixed square slot matching Size.
// SlideBounds optionally supplies the allowed horizontal area in window DIPs;
// its zero value uses the window. Width is capped to the selected side's space.
// Provide at least twice the slot width on one side, including the anchor;
// narrow strips omit time, then the waveform. Even a fixed direction reverses
// when only the other side fits both actions. Ancestors must allow the capsule
// to paint within that area without clipping.
//
// OnStart, OnConfirm and OnCancel are deferred native input actions. Set Phase
// in the caller after accepting the action. Confirm requests stopping capture;
// the caller may show Processing or return straight to Idle. These callbacks do
// not run from rendering, animation or elapsed-time changes. Nil callbacks
// disable their corresponding actions. All labels have localized defaults.
type Options struct {
	Phase                                                   Phase
	Appearance                                              Appearance
	Size                                                    Size
	Expansion                                               Expansion
	Elapsed                                                 time.Duration
	Samples                                                 []float32
	Width                                                   float32
	SlideBounds                                             ui.Rect
	Disabled, ReduceMotion                                  bool
	Label, StartLabel, CancelLabel, ConfirmLabel, BusyLabel string
	OnStart, OnConfirm, OnCancel                            func()
}

type recorderMetrics struct {
	recordercore.Metrics
	buttonSize   button.Size
	iconSize     float32
	timeFontSize float32
	busyFontSize float32
}

func metricsFor(size Size, typography theme.TypographyTokens) recorderMetrics {
	core := recordercore.MetricsFor(recordercore.Size(size))
	switch core.Size {
	case recordercore.SizeSmall:
		return recorderMetrics{
			Metrics:      core,
			buttonSize:   button.Small,
			iconSize:     button.Small.IconSize(),
			timeFontSize: typography.Micro,
			busyFontSize: typography.Caption,
		}
	default:
		return recorderMetrics{
			Metrics:      core,
			buttonSize:   button.Medium,
			iconSize:     button.Medium.IconSize(),
			timeFontSize: typography.Caption,
			busyFontSize: typography.Label,
		}
	}
}

type recorderMotion struct {
	core recordercore.StripState
	recordercore.ActionSlots
}

// Recorder renders a microphone that expands into a recording capsule.
// Set c.Key before calling, and retain the caller's recording model per object
// and window. The returned group is valid only in this build. Centered owns an
// animated layout width. SlideLeft keeps that group at its fixed slot width,
// paints the capsule outside it, and preserves its anchor throughout reversal.
// SlideRight and SlideAuto retain the same slot and ownership contract.
// Configure Width rather than overriding either form's layout width afterward.
// Sliding forms must not be placed inside an ancestor that clips their reveal.
//
// Tab navigates native buttons; Enter or Space activates them. Escape cancels
// while focus is inside the active strip. Opening transfers trigger focus to
// Cancel, or to Finish if Cancel is unavailable. Processing moves focus from
// Finish to Cancel when available. Closing returns strip focus to the microphone.
// Disabled blocks input without changing caller state. The caller owns capture
// and result handling, including when the presentation is hidden or removed.
// System or explicit reduced motion removes expansion, smoothing and shimmer.
func Recorder(c *ui.Context, o Options) ui.Element {
	corePhase := recordercore.NormalizePhase(recordercore.Phase(o.Phase))
	phase := Phase(corePhase)
	metrics := metricsFor(o.Size, theme.TokensOf(c).Typography)
	reduced := motion.Reduced(c, o.ReduceMotion)
	paused := c.WindowHidden() || !c.WindowActive()
	if o.Expansion == InPlace {
		return inPlaceRecorder(c, o, phase, metrics, reduced, paused)
	}
	sliding := recordercore.IsSliding(recordercore.Expansion(o.Expansion))
	width := recordercore.NormalizeWidth(o.Width, metrics.Metrics)
	root := ui.Row(c).Height(metrics.Slot).MinWidth(metrics.Slot).Shrink(1).
		AlignItems(ui.Center).Justify(ui.Center).Role(ui.RoleGroup).
		Label(recorderLabel(c, o.Label, "recorderLabel")).Disabled(o.Disabled).Busy(phase == Processing)
	m := ui.Local(root, "recorder-motion", func() recorderMotion { return recorderMotion{} })
	scopeHandle := handlepool.Local(c, root, "recorder-scope-handle")
	anchorHandle := handlepool.Local(c, root, "recorder-anchor-handle")
	cancelHandle := handlepool.Local(c, root, "recorder-cancel-handle")
	root.Bind(scopeHandle)
	bounds := root.LayoutBounds()
	disabled := root.IsDisabled() || m.core.CommittedDisabled()
	frame := m.core.BeginFrame(corePhase, c.Now(), disabled, c.WindowHidden(), reduced)
	moveFocus := frame.PhaseChanged && scopeHandle.FocusWithin(c)
	paused = paused || frame.Unavailable
	m.Refresh(recordercore.ActionAvailability{
		Phase:       corePhase,
		Unavailable: frame.Unavailable,
		HasStart:    o.OnStart != nil,
		HasConfirm:  o.OnConfirm != nil,
		HasCancel:   o.OnCancel != nil,
	}, o.OnStart, o.OnConfirm, o.OnCancel)

	amount := frame.TargetAmount
	if frame.SuppressMotion {
		// Keep the spring in sync while its motion is suppressed.
		root.Jump("recorder-expand", amount)
	} else {
		amount = root.AnimateTo("recorder-expand", amount, ui.Animation{
			Spring: ui.SpringOptions{Duration: 300 * time.Millisecond, Bounce: 0},
		})
	}
	if o.Disabled {
		root.Opacity(.45)
	}
	right := false
	if sliding {
		right, width = slidePlacement(c, root, o, m, corePhase, width, amount, metrics)
	}
	span := recordercore.StripSpan(metrics.Slot, width, amount)
	visiblePhase, elapsed, samples, showStrip := m.core.ResolveContent(corePhase, o.Elapsed, o.Samples, amount)
	if sliding {
		z := 1
		if showStrip {
			z = 2
		}
		root.Width(metrics.Slot).MaxWidth(metrics.Slot).Shrink(0).ZIndex(z)
	} else {
		root.Width(span).MaxWidth(width)
	}
	signalWidth := width
	if !sliding && bounds.W > 0 {
		signalWidth = min(width, bounds.W)
	}
	layout := recordercore.ResolveStripLayout(frame.Active, visiblePhase, signalWidth, amount, metrics.Metrics)
	services := c.Services()
	root.Draw(func(_ *ui.Painter, r ui.Rect) {
		current := c.Resolve(*scopeHandle)
		disabledChanged := current.Valid() && m.core.SetCommittedDisabled(current.IsDisabled())
		crossedWidth := !sliding && showStrip && recordercore.CrossedStripThresholds(signalWidth, r.W, metrics.Metrics)
		if disabledChanged || crossedWidth {
			services.Invalidate()
		}
	})
	tok := theme.TokensOf(c)
	fill, edge := tok.Surface.Base, tok.Border.Subtle
	if o.Appearance == Soft {
		fill, edge = tok.Surface.Subtle, ui.Transparent
		if tok.Traits.StrokeElevation {
			edge = tok.Border.Subtle
		}
	}
	fill = fill.Mix(tok.Surface.Raised, amount)
	if o.Appearance == Quiet {
		if layout.QuietReveal <= 0 {
			fill, edge = ui.Transparent, ui.Transparent
		} else {
			fill, edge = fill.Alpha(layout.QuietReveal), edge.Alpha(layout.QuietReveal)
		}
	}
	root.Children(func() {
		c.Key("capsule")
		pane := ui.Row(c).FillWidth().MinWidth(0).Height(metrics.Slot).Radius(metrics.Slot/2).
			Background(fill).Border(1, edge)
		if sliding {
			pane.Absolute().Top(0).Width(span)
			if right {
				pane.Left(0)
			} else {
				pane.Right(0)
			}
		}
		shadow := tok.Shadow.Subtle
		shadow.Color = shadow.Color.Alpha(amount)
		shadow.Apply(pane)
		pane.Children(func() {
			if m.CanDispatch(recordercore.ActionCancel) {
				c.OnShortcut(0, ui.KeyEscape, m.CancelAction())
			}
			if layout.ShowStrip {
				// The clipped signal stays opaque through most of its travel.
				// Its actions become inert immediately when the host closes it.
				c.Key("strip")
				strip := ui.Row(c).Direction(ui.LeftToRight).Absolute().Top(0).Height(metrics.Inner).MinWidth(0).
					Padding(0, metrics.StripPadX).Gap(metrics.StripGap).AlignItems(ui.Center).ClipX().
					Opacity(layout.StripOpacity).Disabled(!frame.Active).AccessHidden(!frame.Active)
				if right {
					strip.Left(metrics.Inner).Right(0).Justify(ui.End)
				} else {
					strip.Left(0).Right(metrics.Inner)
				}
				strip.Children(func() {
					cancel := func() {
						c.Key("cancel")
						var cancelAct func()
						if m.CanDispatch(recordercore.ActionCancel) {
							cancelAct = m.CancelAction()
						}
						b := recorderButton(c, recorderLabel(c, o.CancelLabel, "recorderCancel"), icons.X(), o.OnCancel != nil, cancelAct, reduced, metrics).Bind(cancelHandle)
						if recordercore.ResolveStripFocus(moveFocus, frame.PrevPhase, corePhase, o.OnCancel != nil, !b.IsDisabled(), false) == recordercore.FocusCancel && !cancelHandle.Focused(c) {
							cancelHandle.Focus(c)
						}
					}
					signal := func() {
						if !layout.ShowSignal {
							return
						}
						c.Key("signal")
						if visiblePhase == recordercore.PhaseProcessing {
							processingLabel(c, recorderLabel(c, o.BusyLabel, "recorderBusy"), reduced, paused, frame.ProcessingAt, right, metrics, &tok)
						} else {
							// A new recording can reopen before the old strip has finished closing.
							waveform(c, samples, reduced, paused, frame.ResetWaveform, metrics, &tok)
						}
					}
					reading := m.core.FormatElapsed(elapsed)
					if frame.Active {
						root.Value(reading)
					}
					timeLabel := func() {
						if layout.ShowTime {
							ui.Text(c, reading).FontFeatures("tnum").FontSize(metrics.timeFontSize).TextColor(tok.Text.Muted).
								MinWidth(metrics.TimeMinWidth).MaxWidth(metrics.TimeMaxWidth).Shrink(0).TextAlign(ui.End).
								SingleLine().Ellipsis("…").Tooltip(reading).AccessHidden(true)
						}
					}
					if right {
						timeLabel()
						signal()
						cancel()
					} else {
						cancel()
						signal()
						timeLabel()
					}
				})
			}
			// One native target owns the anchor; old glyphs are decoration,
			// never a second hit target over the returning microphone.
			key := "start"
			if frame.Active {
				key = "confirm"
			}
			c.Key(key)
			anchor := recorderAnchor(c, o, m, corePhase, visiblePhase, frame.PhaseChanged, frame.ProcessingAt, amount, reduced, paused, metrics, &tok).Absolute().Top(0)
			if right {
				anchor.Left(0)
			} else {
				anchor.Right(0)
			}
			anchor.Bind(anchorHandle)
			if recordercore.ResolveStripFocus(moveFocus, frame.PrevPhase, corePhase, o.OnCancel != nil, false, !anchor.IsDisabled()) == recordercore.FocusAnchor {
				anchorHandle.Focus(c)
			}
		})
	})
	m.core.CommitPhase(corePhase)
	return root
}

func recorderLabel(c *ui.Context, value, key string) string {
	if value != "" {
		return value
	}
	return i18n.Text(c, key, nil)
}

func recorderButton(c *ui.Context, label string, icon *ui.SVG, hasHandler bool, action func(), reduced bool, metrics recorderMetrics) ui.Element {
	b := button.IconButton(c, label, icon, button.Style{
		Variant: button.Quiet, Size: metrics.buttonSize, Disabled: !hasHandler, ReduceMotion: reduced,
	}).Size(metrics.CancelSize, metrics.CancelSize).Radius(metrics.CancelSize / 2)
	if action != nil {
		b.OnClick(action)
	}
	return b
}
