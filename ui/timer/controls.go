package timer

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ControlOptions supplies timer action callbacks. Missing callbacks disable
// their actions. Start resumes Paused and starts/restarts Idle/Finished/Overdue;
// Pause is offered for Running/Ending. Unknown disables Start/Pause. Labels
// optionally override localized action names. The host owns all state changes.
// Optional *Func fields override their static counterparts reactively when non-nil.
type ControlOptions struct {
	OnStart, OnPause, OnReset                      func()
	StartLabel, PauseLabel, ResetLabel             string
	StartLabelFunc, PauseLabelFunc, ResetLabelFunc func() string
	ReduceMotion                                   bool
	ReduceMotionFunc                               func() bool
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

// Controls composes a Timer with stable native start/pause and reset buttons.
// Tab, Enter and Space retain native behavior. The timer itself is not focusable.
// The row wraps on narrow hosts; each readout keeps its intrinsic width.
func Controls(o Options, actions ControlOptions) ui.Element {
	c := ui.Current()
	readStatus, _, _ := readers.Initial(o.Status, o.StatusFunc)
	readSize, sizeDyn, initSize := readers.Initial(o.Size, o.SizeFunc)
	readDisabled, _, _ := readers.InitialBool(o.Disabled, o.DisabledFunc)
	readStartLabel, _, _ := readers.InitialString(actions.StartLabel, actions.StartLabelFunc)
	readPauseLabel, _, _ := readers.InitialString(actions.PauseLabel, actions.PauseLabelFunc)
	readResetLabel, _, _ := readers.InitialString(actions.ResetLabel, actions.ResetLabelFunc)
	readReduceMotion, reduceDyn, initReduce := readers.InitialBool(actions.ReduceMotion, actions.ReduceMotionFunc)

	activeMemo := ui.NewMemo(func() bool {
		st := readStatus()
		return st == Running || st == Ending
	})
	var phaseGen uint64
	ui.Watch(activeMemo.Get, func(cur, prev bool) {
		if cur != prev {
			phaseGen++
		}
	})

	row := ui.Row().Style(
		s.Wrap(true),
		s.Gap(theme.SpaceInline),
		s.Align(s.Center),
	)
	rowProbe := paintutil.NewHostProbe(false, nil, nil)
	rowProbe.AttachLeaf(row)

	buildButtons := func(btnSize button.Size) {
		toggleDisabled := func() bool {
			st := readStatus()
			if readDisabled() || st >= Unknown {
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
				if l := readPauseLabel(); l != "" {
					return l
				}
				return i18n.TextFor(i18n.ResolveLocaleIn(c), "timerPause", nil)
			}
			if l := readStartLabel(); l != "" {
				return l
			}
			if st == Paused {
				return i18n.TextFor(i18n.ResolveLocaleIn(c), "timerResume", nil)
			}
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "timerStart", nil)
		}
		toggleIcon := func() *ui.SVG {
			if activeMemo.Get() {
				return icons.Pause()
			}
			return icons.Play()
		}

		toggleStyle := button.Style{
			Size:         btnSize,
			IconOnly:     true,
			DisabledFunc: toggleDisabled,
			ReduceMotion: initReduce,
		}
		if reduceDyn {
			toggleStyle.ReduceMotionFunc = readReduceMotion
		}
		toggle := button.Button(toggleLabel, button.Options{
			IconFunc: toggleIcon,
			Style:    toggleStyle,
		})
		// Keep focus on the same button across phase changes. A pointer release
		// must not turn a press on Pause into Start if the countdown expired, nor
		// fire after same-turn ancestor disable or sibling capture theft.
		toggleGuard := mount.GuardPress(toggle, rowProbe, func() uint64 { return phaseGen }, func() bool {
			if rowProbe.Peek() {
				return true
			}
			return ui.Untrack(toggleDisabled)
		})
		toggle.OnClick(func() {
			if !toggleGuard.AllowClick() {
				return
			}
			if activeMemo.Peek() {
				if actions.OnPause != nil {
					actions.OnPause()
				}
			} else if actions.OnStart != nil {
				actions.OnStart()
			}
		})

		resetDisabled := func() bool {
			return readDisabled() || actions.OnReset == nil
		}
		resetLabel := func() string {
			if l := readResetLabel(); l != "" {
				return l
			}
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "timerReset", nil)
		}
		resetStyle := button.Style{
			Size:         btnSize,
			DisabledFunc: resetDisabled,
			ReduceMotion: initReduce,
		}
		if reduceDyn {
			resetStyle.ReduceMotionFunc = readReduceMotion
		}
		resetBtn := button.IconButton(resetLabel, icons.RotateCcw(), resetStyle)
		resetGuard := mount.GuardPress(resetBtn, rowProbe, nil, func() bool {
			if rowProbe.Peek() {
				return true
			}
			return ui.Untrack(resetDisabled)
		})
		resetBtn.OnClick(func() {
			if !resetGuard.AllowClick() {
				return
			}
			if actions.OnReset != nil {
				actions.OnReset()
			}
		})
	}

	row.Children(func() {
		Timer(o)
		if sizeDyn {
			ui.DynamicOn(func() button.Size { return controlButtonSize(readSize()) }, buildButtons)
		} else {
			buildButtons(controlButtonSize(initSize))
		}
	})

	return row
}
