package timer

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ControlOptions supplies timer action callbacks. Missing callbacks disable
// their actions. Start resumes Paused and starts/restarts Idle/Finished/Overdue;
// Pause is offered for Running/Ending. Unknown disables Start/Pause. Labels
// optionally override localized action names. The host owns all state changes.
// Configure reduced motion via theme.WithReducedMotion or motion.Adopt.
type ControlOptions struct {
	// OnStart is invoked when the user activates Start or Resume; nil disables starting.
	OnStart func()
	// OnPause is invoked when the user activates Pause during Running or Ending; nil disables pausing.
	OnPause func()
	// OnReset is invoked when the user activates Reset; nil disables resetting.
	OnReset func()
	// StartLabel optionally overrides the localized Start/Resume button label.
	StartLabel prop.Text
	// PauseLabel optionally overrides the localized Pause button label.
	PauseLabel prop.Text
	// ResetLabel optionally overrides the localized Reset button label.
	ResetLabel prop.Text
}

func controlButtonSize(sz Size) button.Size {
	switch sz {
	case Small:
		return button.Small
	case Large:
		return button.Large
	default:
		return button.Medium
	}
}

const (
	controlActionNone int = iota
	controlActionPause
	controlActionResume
	controlActionStart
)

func toggleControlAction(st Status) int {
	switch {
	case st >= Unknown:
		return controlActionNone
	case st == Running || st == Ending:
		return controlActionPause
	case st == Paused:
		return controlActionResume
	default:
		return controlActionStart
	}
}

// Controls composes a Timer with stable native start/pause and reset buttons.
// Tab, Enter and Space retain native behavior. The timer itself is not focusable.
// The row wraps on narrow hosts; each readout keeps its intrinsic width. If the
// primary button's action (Start, Resume, or Pause) changes while a pointer or
// keyboard press is held, releasing that press cancels activation.
func Controls(duration func() time.Duration, o Options, actions ControlOptions) ui.Element {
	c := ui.Current()
	readStatus := statusReader(o.Status)

	actionMemo := ui.NewMemo(func() int {
		return toggleControlAction(readStatus())
	})
	var phaseGen uint64
	readers.WatchInt(actionMemo.Get, func(_, _ int) {
		phaseGen++
	})

	row := ui.Row().Style(
		s.Wrap(true),
		s.Gap(theme.SpaceInline),
		s.Align(s.Center),
	)
	btnSize := controlButtonSize(o.Size)

	bindActionButton := func(btn ui.Element, checkPhase bool, disabled func() bool, onActivate func()) {
		var capture func() func() bool
		if checkPhase {
			capture = func() func() bool {
				startGen := phaseGen
				startAction := ui.Untrack(actionMemo.Get)
				return func() bool {
					return phaseGen == startGen && ui.Untrack(actionMemo.Get) == startAction
				}
			}
		}
		blocked := mount.GuardTargetRelease(btn, capture)
		btn.OnKey(mount.RepeatActivation).OnClick(func() {
			if blocked() || (disabled != nil && ui.Untrack(disabled)) {
				return
			}
			onActivate()
		})
	}

	row.Children(func() {
		Timer(duration, o)

		toggleDisabled := func() bool {
			st := readStatus()
			if st >= Unknown {
				return true
			}
			if st == Running || st == Ending {
				return actions.OnPause == nil
			}
			return actions.OnStart == nil
		}
		toggleLabel := func() string {
			st := readStatus()
			if st == Running || st == Ending {
				if l := prop.ReadText(actions.PauseLabel); l != "" {
					return l
				}
				return i18n.TextFor(i18n.ResolveLocaleIn(c), "timerPause", nil)
			}
			if l := prop.ReadText(actions.StartLabel); l != "" {
				return l
			}
			if st == Paused {
				return i18n.TextFor(i18n.ResolveLocaleIn(c), "timerResume", nil)
			}
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "timerStart", nil)
		}
		toggleIcon := func() *ui.SVG {
			if actionMemo.Get() == controlActionPause {
				return icons.Pause()
			}
			return icons.Play()
		}

		toggle := button.Button(toggleLabel, button.Options{
			Icon: toggleIcon,
			Style: button.Style{
				Size:     btnSize,
				IconOnly: true,
			},
		}).Disabled(toggleDisabled)

		// Keep focus on the same button across action changes. A release must
		// not turn a press on Pause or Resume into a different action if the
		// timer status changed mid-press, nor fire after same-turn ancestor
		// disable or capture theft.
		bindActionButton(toggle, true, toggleDisabled, func() {
			if actionMemo.Peek() == controlActionPause {
				if actions.OnPause != nil {
					actions.OnPause()
				}
			} else if actions.OnStart != nil {
				actions.OnStart()
			}
		})

		resetLabel := func() string {
			if l := prop.ReadText(actions.ResetLabel); l != "" {
				return l
			}
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "timerReset", nil)
		}
		resetBtn := button.IconButton(resetLabel, icons.RotateCcw(), button.Style{
			Size: btnSize,
		})
		if actions.OnReset == nil {
			resetBtn.Disabled(true)
		}
		bindActionButton(resetBtn, false, func() bool { return actions.OnReset == nil }, func() {
			if actions.OnReset != nil {
				actions.OnReset()
			}
		})
	})

	return row
}
