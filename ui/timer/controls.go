package timer

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ControlOptions supplies timer action callbacks. Missing callbacks disable
// their actions. Start resumes Paused and starts/restarts Idle/Finished/Overdue;
// Pause is offered for Running/Ending. Unknown disables Start/Pause. Labels
// optionally override localized action names. The host owns all state changes.
type ControlOptions struct {
	OnStart, OnPause, OnReset          func()
	StartLabel, PauseLabel, ResetLabel string
	ReduceMotion                       bool
}

// Controls composes a Timer with stable native start/pause and reset buttons.
// Tab, Enter and Space retain native behavior. The timer itself is not focusable.
// The row wraps on narrow hosts; each readout keeps its intrinsic width.
func Controls(c *ui.Context, o TimerOptions, actions ControlOptions) ui.Element {
	row := ui.Row(c).Wrap().Gap(theme.SpaceInline).AlignItems(ui.Center)
	row.Children(func() {
		c.Key("reading")
		Timer(c, o)
		active := o.Status == Running || o.Status == Ending
		label, glyph, action := actions.StartLabel, icons.Play(), actions.OnStart
		if label == "" {
			label = i18n.Text(c, "timerStart", nil)
		}
		if o.Status == Paused && actions.StartLabel == "" {
			label = i18n.Text(c, "timerResume", nil)
		}
		if active {
			label, glyph, action = actions.PauseLabel, icons.Pause(), actions.OnPause
			if label == "" {
				label = i18n.Text(c, "timerPause", nil)
			}
		}
		size := button.Medium
		if o.Size == Small {
			size = button.Small
		} else if o.Size == Large {
			size = button.Large
		}
		style := button.ButtonStyle{Size: size, Disabled: o.Disabled || o.Status >= Unknown || action == nil, ReduceMotion: actions.ReduceMotion}
		c.Key("toggle")
		toggle := button.IconButton(c, label, glyph, style)
		// Keep focus on the same button across phase changes. A pointer release
		// must not turn a press on Pause into Start if the countdown expired.
		pressActive := ui.Local(toggle, "pressed-action", func() bool { return active })
		pointerButton, held := toggle.PressedButton()
		primaryHeld := held && pointerButton == 0
		if primaryHeld || *pressActive == active {
			toggle.OnClick(action)
		}
		if !primaryHeld {
			*pressActive = active
		}
		label = actions.ResetLabel
		if label == "" {
			label = i18n.Text(c, "timerReset", nil)
		}
		style.Disabled = o.Disabled || actions.OnReset == nil
		c.Key("reset")
		button.IconButton(c, label, icons.RotateCcw(), style).OnClick(actions.OnReset)
	})
	return row
}
