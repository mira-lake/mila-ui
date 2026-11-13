package recorder

import (
	"fmt"
	"math"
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
)

// RecorderOptions configures a controlled recording strip. Samples is amplitude
// history ordered oldest to newest; only its newest 56 values are displayed.
// Values are clamped to [0,1], and nonfinite values are treated as silence.
// Elapsed is supplied by the caller and never advances on its own.
// Width defaults to 320 DIPs. Centered shrinks to the available parent width;
// SlideLeft requires that much unclipped space ending at the microphone's right
// edge. A parent can bound Width to its available recording area.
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
	Disabled, ReduceMotion                                  bool
	Label, StartLabel, CancelLabel, ConfirmLabel, BusyLabel string
	OnStart, OnConfirm, OnCancel                            func()
}

type recorderMotion struct {
	phase                Phase
	scope, start, cancel ui.Handle
	exitPhase            Phase
	exitElapsed          time.Duration
	exitSamples          [waveformBars]float32
	processingAt         time.Time
	hovered, suppressTip bool
}

// Recorder renders a 40-DIP microphone that expands into a recording capsule.
// Set c.Key before calling, and retain the caller's recording model per object
// and window. The returned group is valid only in this build. Centered owns an
// animated layout width. SlideLeft keeps that group 40 DIPs wide, paints the
// capsule outside it to the left, and preserves its anchor throughout reversal.
// Configure Width rather than overriding either form's layout width afterward.
// SlideLeft must not be placed inside a clipping ancestor that cuts its reveal.
//
// Tab navigates native buttons; Enter or Space activates them. Escape cancels
// while focus is inside the active strip. Opening moves existing trigger focus
// to Cancel; returning to Idle restores it to the microphone. Disabled blocks
// input without changing caller state. Removing or hiding this presentation
// does not cancel host capture or accept a result. The caller owns that lifetime.
// System or explicit reduced motion removes expansion, smoothing and shimmer.
func Recorder(c *ui.Context, o RecorderOptions) ui.Element {
	phase := o.Phase
	if phase > Processing {
		phase = Idle
	}
	active := phase != Idle
	sliding := o.Expansion == SlideLeft
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion
	width := o.Width
	if width <= 0 || math.IsNaN(float64(width)) || math.IsInf(float64(width), 0) {
		width = 320
	}
	width = max(160, width)
	root := ui.Row(c).Height(40).MinWidth(40).Shrink(1).
		AlignItems(ui.Center).Justify(ui.Center).Role(ui.RoleGroup).
		Label(recorderLabel(c, o.Label, "recorderLabel")).Disabled(o.Disabled).Busy(phase == Processing)
	m := ui.Local(root, "recorder-motion", func() recorderMotion { return recorderMotion{} })
	root.Bind(&m.scope)
	focus := m.scope.FocusWithin(c)
	if phase != m.phase && m.hovered {
		m.suppressTip = true
	}
	if phase == Processing && m.phase != Processing {
		m.processingAt = c.Now()
	}
	amount := float32(0)
	if active {
		amount = 1
	}
	if !reduced {
		amount = root.AnimateTo("recorder-expand", amount, ui.Animation{
			Spring: ui.SpringOptions{Duration: 300 * time.Millisecond, Bounce: 0},
		})
	}
	span := 40 + (width-40)*amount
	root.Width(span).MaxWidth(width)
	if sliding {
		root.Width(40).MaxWidth(40).Shrink(0).ZIndex(1)
	}
	if active {
		m.exitPhase, m.exitElapsed = phase, o.Elapsed
		m.exitSamples = [waveformBars]float32{}
		n := min(len(o.Samples), waveformBars)
		copy(m.exitSamples[waveformBars-n:], o.Samples[len(o.Samples)-n:])
	}
	visiblePhase, elapsed, samples := phase, o.Elapsed, o.Samples
	showStrip := active || amount > .001
	if !active && showStrip {
		visiblePhase, elapsed, samples = m.exitPhase, m.exitElapsed, m.exitSamples[:]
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
			pane.Absolute().Top(0).Right(0).Width(span)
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
				ui.Row(c).Absolute().Top(0).Left(0).Right(38).Height(38).MinWidth(0).
					Padding(0, 3).Gap(8).AlignItems(ui.Center).ClipX().
					Opacity(min(1, amount/.25)).Disabled(!active).AccessHidden(!active).Children(func() {
					c.Key("cancel")
					recorderButton(c, recorderLabel(c, o.CancelLabel, "recorderCancel"), icons.X(), o.OnCancel, reduced).Bind(&m.cancel)
					if m.phase == Idle && active && focus {
						m.cancel.Focus(c)
					}
					c.Key("signal")
					if visiblePhase == Processing {
						processingLabel(c, recorderLabel(c, o.BusyLabel, "recorderBusy"), reduced, m.processingAt)
					} else {
						waveform(c, samples, reduced, t.Text)
					}
					seconds := int64(max(0, elapsed) / time.Second)
					reading := fmt.Sprintf("%d:%02d", seconds/60, seconds%60)
					if active {
						root.Value(reading)
					}
					ui.Text(c, reading).FontFeatures("tnum").FontSize(12).TextColor(t.TextMuted).
						MinWidth(36).MaxWidth(56).Shrink(0).TextAlign(ui.End).
						SingleLine().Ellipsis("…").Tooltip(reading).AccessHidden(true)
				})
			}
			// One native target owns the anchor; old glyphs are decoration,
			// never a second hit target over the returning microphone.
			key := "start"
			if active {
				key = "confirm"
			}
			c.Key(key)
			anchor := recorderAnchor(c, o, m, phase, visiblePhase, amount, reduced).
				Absolute().Top(0).Right(0)
			if !active {
				anchor.Bind(&m.start)
				if m.phase != Idle && focus {
					m.start.Focus(c)
				}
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
