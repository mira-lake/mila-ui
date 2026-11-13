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

// RecorderOptions configures a controlled recording strip. Samples is amplitude
// history ordered oldest to newest; only its newest 56 values are displayed.
// Values are clamped to [0,1], and nonfinite values are treated as silence.
// Elapsed is supplied by the caller and never advances on its own.
// Width defaults to 320 DIPs and shrinks to the available parent width.
//
// OnStart, OnConfirm and OnCancel are deferred native input actions. Set Phase
// in the caller after accepting the action. Confirm requests stopping capture;
// the caller may show Processing or return straight to Idle. These callbacks do
// not run from rendering, animation or elapsed-time changes. Nil callbacks
// disable their corresponding actions. All labels have localized defaults.
type RecorderOptions struct {
	Phase                                                   Phase
	Appearance                                              Appearance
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
}

// Recorder renders a 40-DIP microphone that expands into a recording capsule.
// Set c.Key before calling, and retain the caller's recording model per object
// and window. The returned group is valid only in this build. It owns its width;
// configure Width rather than overriding its animated width afterward.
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
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion
	width := o.Width
	if width <= 0 || math.IsNaN(float64(width)) || math.IsInf(float64(width), 0) {
		width = 320
	}
	width = max(160, width)
	label := recorderLabel(c, o.Label, "recorderLabel")
	root := ui.Row(c).Height(40).MinWidth(40).Shrink(1).Radius(20).
		AlignItems(ui.Center).Justify(ui.Center).Role(ui.RoleGroup).Label(label).
		Disabled(o.Disabled).Busy(phase == Processing)
	m := ui.Local(root, "recorder-motion", func() recorderMotion { return recorderMotion{} })
	root.Bind(&m.scope)
	focus := m.scope.FocusWithin(c)
	amount := float32(0)
	if active {
		amount = 1
	}
	if !reduced {
		amount = root.AnimateTo("recorder-expand", amount, ui.Animation{
			Spring: ui.SpringOptions{Duration: 300 * time.Millisecond, Bounce: 0},
		})
	}
	root.Width(40 + (width-40)*amount).MaxWidth(width)
	t := c.Theme()
	fill, edge := t.Surface, t.Border.Mix(t.Surface, .35)
	if o.Appearance == Soft {
		fill, edge = t.SurfaceHover, ui.Transparent
	}
	root.Background(fill).Border(1, edge)
	if o.Disabled {
		root.Opacity(.45)
	}
	root.Children(func() {
		if !active {
			c.Key("start")
			recorderButton(c, recorderLabel(c, o.StartLabel, "recorderStart"), icons.Mic(), o.OnStart, reduced).
				Size(38, 38).Bind(&m.start).Opacity(1 - amount)
			if m.phase != Idle && focus {
				m.start.Focus(c)
			}
			return
		}
		ui.Row(c).FillWidth().MinWidth(0).Padding(0, 3).Gap(8).AlignItems(ui.Center).
			ClipX().Opacity(amount).Children(func() {
			c.OnShortcut(0, ui.KeyEscape, func() {
				if !o.Disabled && o.OnCancel != nil {
					o.OnCancel()
				}
			})
			c.Key("cancel")
			recorderButton(c, recorderLabel(c, o.CancelLabel, "recorderCancel"), icons.X(), o.OnCancel, reduced).Bind(&m.cancel)
			if m.phase == Idle && focus {
				m.cancel.Focus(c)
			}
			c.Key("signal")
			if phase == Processing {
				processingLabel(c, recorderLabel(c, o.BusyLabel, "recorderBusy"), reduced)
			} else {
				waveform(c, o.Samples, reduced, t.Text)
			}
			seconds := int64(max(0, o.Elapsed) / time.Second)
			reading := fmt.Sprintf("%d:%02d", seconds/60, seconds%60)
			root.Value(reading)
			ui.Text(c, reading).FontFeatures("tnum").FontSize(12).TextColor(t.TextMuted).
				MinWidth(36).MaxWidth(56).Shrink(0).SingleLine().Ellipsis("…").Tooltip(reading).AccessHidden(true)
			var confirm func()
			if phase == Recording {
				confirm = o.OnConfirm
			}
			c.Key("confirm")
			recorderButton(c, recorderLabel(c, o.ConfirmLabel, "recorderConfirm"), icons.Check(), confirm, reduced).
				Background(t.SurfacePressed)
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
