package tag

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	animatedTagHeight    float32 = theme.ControlHeightSmall
	animatedTagPadX      float32 = 10
	animatedTagIconPad   float32 = 8
	animatedTagRemovePad float32 = 6
	animatedTagGap       float32 = 6
	animatedTagBadgeSize float32 = 16
	animatedTagGlyphSize float32 = 13
	animatedTagMicroIcon float32 = 11
	animatedTagInset     float32 = theme.SpaceControl

	animatedTagBlurSigma float32 = 4
)

var (
	animatedTagReflowSpring = ui.Animation{Spring: ui.SpringOptions{Duration: theme.DurationSpring, Bounce: 0.05}}
	animatedTagExitEase     = ui.CubicBezier(.22, 1, .36, 1)

	animatedMarkTransition = &ui.Transition{
		Animation: ui.Animation{Duration: theme.DurationNormal},
		Pose:      true,
	}
	animatedAvailZoneTransition = &ui.Transition{
		Animation: animatedTagReflowSpring,
		Position:  true,
	}
	animatedEmptyTransition = &ui.Transition{
		Animation:    ui.Animation{Duration: theme.DurationNormal, Ease: animatedTagExitEase},
		Opacity:      true,
		ExitDuration: theme.DurationFast,
		ExitEase:     animatedTagExitEase,
	}
	animatedClearTransition = &ui.Transition{
		Animation:    ui.Animation{Duration: theme.DurationNormal, Ease: animatedTagExitEase},
		Colors:       true,
		Opacity:      true,
		Pose:         true,
		ExitDuration: theme.DurationFast,
		ExitEase:     animatedTagExitEase,
	}
	animatedItemTransition = &ui.Transition{
		Animation:    animatedTagReflowSpring,
		Position:     true,
		Colors:       true,
		Opacity:      true,
		Pose:         true,
		ExitDuration: theme.DurationNormal,
		ExitEase:     animatedTagExitEase,
	}

	// A palette seed takes the scoped theme's color immediately.
	animatedSeedTransition = func() *ui.Transition {
		tr := *animatedItemTransition
		tr.Colors = false
		return &tr
	}()

	animatedEmptyEnterAttr = s.Enter(s.Opacity(0), s.Blur(3))
	animatedEmptyExitAttr  = s.Exit(s.Opacity(0), s.Blur(3))
	animatedClearEnterAttr = s.Enter(s.Opacity(0), s.Scale(0.92), s.Blur(2.5))
	animatedClearExitAttr  = s.Exit(s.Opacity(0), s.Scale(0.92), s.Blur(2.5))
	animatedEnterAttr      = s.Enter(s.Scale(.96), s.Opacity(.4), s.Blur(animatedTagBlurSigma))
	animatedExitAttr       = s.Exit(s.Scale(.96), s.Opacity(0), s.Blur(animatedTagBlurSigma))
)

func animatedMotionAttr(reduced bool, trans *ui.Transition, enterAttr, exitAttr s.Attr) s.Attr {
	if reduced {
		return s.Of(ui.Animate(nil), s.Enter(), s.Exit())
	}
	return s.Of(ui.Animate(trans), enterAttr, exitAttr)
}

func animatedMarkMotion(reduced, hovered, selected bool) s.Attr {
	if reduced {
		return ui.Animate(nil)
	}
	turn, scale := float32(0), float32(1)
	if hovered {
		if selected {
			scale = 1.12
		} else {
			turn = 90
		}
	}
	return s.Of(ui.Animate(animatedMarkTransition), s.Scale(scale), s.Rotate(turn))
}

// The native position spring keeps its velocity on reversal. Soften just
// the transferring face during the fast part of that movement.
func animateTransfer(btn ui.Element, selected, reduced func() bool) {
	soft := ui.NewAnimated(0, ui.Animation{})
	type state struct{ selected, reduced bool }
	readers.WatchSnapshot(func() state { return state{selected(), reduced()} }, func(next, prev state) {
		if next.reduced {
			soft.Jump(0)
		} else if next.selected != prev.selected && btn.LayoutBounds().W > 0 {
			soft.Play([]ui.Keyframe{
				{Value: soft.Peek()},
				{At: theme.DurationPress, Value: 1, Ease: ui.EaseOut},
				{At: theme.DurationNormal, Value: 0, Ease: ui.EaseOut},
			})
		}
	})
	btn.Style(
		ui.LivePose(func() s.Transform { return s.Transform{Scale: 1 - .04*soft.Get()} }),
		ui.LiveOpacity(func() float32 { return 1 - .2*soft.Get() }),
		s.ZIndex(func() int {
			if soft.Settled() {
				return 0
			}
			return 1
		}),
	).Blur(func() float64 { return float64(1.5 * soft.Get()) })
}

// A Show branch stops tracking bindings when it leaves. Retire its
// non-interactive exit immediately on reduction or when the hint or
// action returns, so a rapid reversal cannot stack copies.
func (rt *animatedTagsRuntime) show(visible func() bool, build func() ui.Element) {
	var leaving ui.Element
	ui.Watch(rt.readReduced, func(reduced, _ bool) {
		if reduced {
			leaving.Remove()
		}
	})
	ui.Show(visible, func() {
		leaving.Remove()
		el := build()
		ui.OnCleanup(func() {
			leaving = el
			// The same edit can hide the branch and reduce motion before
			// the branch's own transition binding has run.
			if el.Valid() && rt.probe.alive && ui.Untrack(rt.readReduced) {
				el.Remove()
			}
		})
	})
}

// A departing For row ignores further changes to its transition. Bring
// only those keys back under the instant style, then let For retire them
// without affecting motion elsewhere in the window.
func (rt *animatedTagsRuntime) snapExits() {
	ui.Watch(rt.readReduced, func(reduced, _ bool) {
		if !reduced || len(rt.buttons) == 0 {
			return
		}
		p := rt.part.Peek()
		var extra []string
		for id, btn := range rt.buttons {
			if _, present := p.byID[id]; !present && btn.Valid() {
				extra = append(extra, id)
			}
		}
		if len(extra) == 0 {
			return
		}
		rt.order.Set(slices.Concat(p.order, extra))
		rt.c.Post(func() {
			if rt.probe.alive {
				rt.order.Set(rt.part.Peek().order)
			}
		})
	})
}
