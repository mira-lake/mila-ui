package recorder

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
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
)

// Expansion selects how the capsule opens around the microphone.
type Expansion uint8

const (
	// Centered grows the control's layout width around its parent's alignment.
	Centered Expansion = iota
	// SlideLeft keeps a 40-DIP layout slot and reveals the capsule to its left.
	// The microphone and finish action share the same fixed center. The caller
	// supplies enough unclipped space to the left through Width.
	SlideLeft
	// SlideRight preserves the microphone slot and reveals the capsule to its right.
	SlideRight
	// SlideAuto prefers leftward expansion when it fits, otherwise chooses the
	// side with more room inside SlideBounds. The direction stays stable until
	// closing finishes, unless resizing leaves too little room for the actions.
	SlideAuto
)

// RecorderOptions configures a controlled recording strip. Samples is amplitude
// history ordered oldest to newest; only its newest 56 values are displayed.
// Values are clamped to [0,1], and nonfinite values are treated as silence.
// Elapsed is supplied by the caller and never advances on its own.
// Width defaults to 320 DIPs. Centered shrinks to the available parent width;
// Sliding modes keep a 40-DIP slot. SlideBounds optionally supplies the allowed
// horizontal area in window DIPs; its zero value uses the window. Width is
// capped to the selected side's space. Provide at least 80 DIPs on one side,
// including the anchor; narrow strips omit time, then the waveform.
// Even a fixed direction reverses when only the other side fits both actions.
// Ancestors must allow the capsule to paint within that area without clipping.
//
// OnStart, OnConfirm and OnCancel are deferred native input actions. Set Phase
// in the caller after accepting the action. Confirm requests stopping capture;
// the caller may show Processing or return straight to Idle. These callbacks do
// not run from rendering, animation or elapsed-time changes. Nil callbacks
// disable their corresponding actions. All labels have localized defaults.
type RecorderOptions struct {
	Phase                                                   Phase
	Appearance                                              Appearance
	Expansion                                               Expansion
	Elapsed                                                 time.Duration
	Samples                                                 []float32
	Width                                                   float32
	SlideBounds                                             ui.Rect
	Disabled, ReduceMotion                                  bool
	Label, StartLabel, CancelLabel, ConfirmLabel, BusyLabel string
	OnStart, OnConfirm, OnCancel                            func()
}

type recorderMotion struct {
	phase                 Phase
	scope, anchor, cancel ui.Handle
	exitPhase             Phase
	exitElapsed           time.Duration
	exitSamples           [waveformBars]float32
	exitCount             int
	processingAt          time.Time
	hovered, suppressTip  bool
	slideRight, slideSet  bool
	windowWidth           float32
}

// Recorder renders a 40-DIP microphone that expands into a recording capsule.
// Set c.Key before calling, and retain the caller's recording model per object
// and window. The returned group is valid only in this build. Centered owns an
// animated layout width. SlideLeft keeps that group 40 DIPs wide, paints the
// capsule outside it, and preserves its anchor throughout reversal. SlideRight
// and SlideAuto retain the same slot and ownership contract.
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
func Recorder(c *ui.Context, o RecorderOptions) ui.Element {
	phase := o.Phase
	if phase > Processing {
		phase = Idle
	}
	active := phase != Idle
	sliding := o.Expansion >= SlideLeft && o.Expansion <= SlideAuto
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion
	width := o.Width
	if width <= 0 || !finite(width) {
		width = 320
	}
	width = max(160, width)
	root := ui.Row(c).Height(40).MinWidth(40).Shrink(1).
		AlignItems(ui.Center).Justify(ui.Center).Role(ui.RoleGroup).
		Label(recorderLabel(c, o.Label, "recorderLabel")).Disabled(o.Disabled).Busy(phase == Processing)
	m := ui.Local(root, "recorder-motion", func() recorderMotion { return recorderMotion{} })
	root.Bind(&m.scope)
	phaseChanged := phase != m.phase
	moveFocus := phaseChanged && m.scope.FocusWithin(c)
	if phase == Processing && m.phase != Processing {
		m.processingAt = c.Now()
	}
	amount := float32(0)
	if active {
		amount = 1
	}
	if reduced {
		// Keep the spring in sync while its motion is suppressed.
		root.Jump("recorder-expand", amount)
	} else {
		amount = root.AnimateTo("recorder-expand", amount, ui.Animation{
			Spring: ui.SpringOptions{Duration: 300 * time.Millisecond, Bounce: 0},
		})
	}
	right := false
	if sliding {
		right, width = slidePlacement(c, root, o, m, phase, width, amount)
	}
	span := 40 + (width-40)*amount
	if sliding {
		root.Width(40).MaxWidth(40).Shrink(0).ZIndex(1)
	} else {
		root.Width(span).MaxWidth(width)
	}
	if active {
		m.exitPhase, m.exitElapsed = phase, o.Elapsed
		if phase == Recording {
			m.exitCount = min(len(o.Samples), waveformBars)
			copy(m.exitSamples[:], o.Samples[len(o.Samples)-m.exitCount:])
		}
	}
	visiblePhase, elapsed, samples := phase, o.Elapsed, o.Samples
	showStrip := active || amount > .001
	if !active && showStrip {
		visiblePhase, elapsed, samples = m.exitPhase, m.exitElapsed, m.exitSamples[:m.exitCount]
	}
	t := c.Theme()
	fill, edge := t.Surface, t.Border.Mix(t.Surface, .35)
	if o.Appearance == Soft {
		fill, edge = t.SurfaceHover, ui.Transparent
	}
	if t.Dark {
		fill = fill.Mix(t.Text, .025*amount)
		if o.Appearance != Soft {
			edge = edge.Mix(t.Border, .25*amount)
		}
	} else {
		fill = fill.Mix(ui.Hex("#ffffff"), .5*amount)
	}
	if o.Disabled {
		root.Opacity(.45)
	}
	root.Children(func() {
		c.Key("capsule")
		pane := ui.Row(c).FillWidth().MinWidth(0).Height(40).Radius(20).
			Background(fill).Border(1, edge)
		if sliding {
			pane.Absolute().Top(0).Width(span)
			if right {
				pane.Left(0)
			} else {
				pane.Right(0)
			}
		}
		if !t.Dark {
			pane.Shadow(0, 1, 4, 0, ui.Hex("#000000").Alpha(.065*amount))
		}
		pane.Children(func() {
			if active && !o.Disabled && o.OnCancel != nil {
				c.OnShortcut(0, ui.KeyEscape, o.OnCancel)
			}
			if showStrip {
				// The clipped signal stays opaque through most of its travel.
				// Its actions become inert immediately when the host closes it.
				c.Key("strip")
				strip := ui.Row(c).Absolute().Top(0).Height(38).MinWidth(0).
					Padding(0, 3).Gap(8).AlignItems(ui.Center).ClipX().
					Opacity(min(1, amount/.25)).Disabled(!active).AccessHidden(!active)
				if right {
					strip.Left(38).Right(0).Justify(ui.End)
				} else {
					strip.Left(0).Right(38)
				}
				strip.Children(func() {
					cancel := func() {
						c.Key("cancel")
						b := recorderButton(c, recorderLabel(c, o.CancelLabel, "recorderCancel"), icons.X(), o.OnCancel, reduced).Bind(&m.cancel)
						if moveFocus && (m.phase == Idle || phase == Processing) && !b.IsDisabled() && !m.cancel.Focused(c) {
							m.cancel.Focus(c)
						}
					}
					signal := func() {
						if width < 104 || visiblePhase == Processing && width < 160 {
							return
						}
						c.Key("signal")
						if visiblePhase == Processing {
							processingLabel(c, recorderLabel(c, o.BusyLabel, "recorderBusy"), reduced, m.processingAt, right)
						} else {
							// A new recording can reopen before the old strip has finished closing.
							waveform(c, samples, reduced, phase == Recording && phaseChanged, t.Text)
						}
					}
					seconds := int64(max(0, elapsed) / time.Second)
					reading := fmt.Sprintf("%d:%02d", seconds/60, seconds%60)
					if active {
						root.Value(reading)
					}
					timeLabel := func() {
						if width >= 160 {
							ui.Text(c, reading).FontFeatures("tnum").FontSize(12).TextColor(t.TextMuted).
								MinWidth(36).MaxWidth(56).Shrink(0).TextAlign(ui.End).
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
			if active {
				key = "confirm"
			}
			c.Key(key)
			anchor := recorderAnchor(c, o, m, phase, visiblePhase, amount, reduced).Absolute().Top(0)
			if right {
				anchor.Left(0)
			} else {
				anchor.Right(0)
			}
			anchor.Bind(&m.anchor)
			if moveFocus && !anchor.IsDisabled() && (!active || m.phase == Idle && o.OnCancel == nil) {
				m.anchor.Focus(c)
			}
		})
	})
	m.phase = phase
	return root
}

func recorderLabel(c *ui.Context, value, key string) string {
	if value != "" {
		return value
	}
	return i18n.Text(c, key, nil)
}

func recorderButton(c *ui.Context, label string, icon *ui.SVG, action func(), reduced bool) ui.Element {
	b := button.IconButton(c, label, icon, button.ButtonStyle{
		Variant: button.Quiet, Disabled: action == nil, ReduceMotion: reduced,
	}).Size(32, 32).Radius(16)
	if action != nil {
		b.OnClick(action)
	}
	return b
}
