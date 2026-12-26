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

type animatedReflow struct {
	soft     *ui.Animated
	selected bool
	from     float32
}

// Compare layout positions within each zone. The available heading
// moves with the selected tray, and both zones can scroll together.
func (rt *animatedTagsRuntime) rowOffset(y float32, selected bool) float32 {
	if selected {
		return y - rt.flow.LayoutBounds().Y
	}
	h := rt.heading.LayoutBounds()
	return y - (h.Y + h.H)
}

// The first layout puts each button at its destination while its spring
// still shows the old position. Check affected buttons once.
func (rt *animatedTagsRuntime) finishReflow() {
	if len(rt.reflows) == 0 {
		return
	}
	if rt.alive && !rt.readReduced() {
		for btn, move := range rt.reflows {
			if b := btn.LayoutBounds(); !b.Empty() {
				dy := rt.rowOffset(b.Y, move.selected) - move.from
				if dy > animatedTagHeight/2 || dy < -animatedTagHeight/2 {
					softenTransfer(move.soft)
				}
			}
		}
	}
	clear(rt.reflows)
}

func softenTransfer(soft *ui.Animated) {
	soft.Play([]ui.Keyframe{
		{Value: soft.Peek()},
		{At: theme.DurationPress, Value: 1, Ease: animatedTagExitEase},
		{At: theme.DurationFast, Value: .95},
		{At: theme.DurationSlow, Value: 0, Ease: ui.EaseInOut},
	})
}

func animateTransfer(rt *animatedTagsRuntime, btn ui.Element, id string) {
	type slot struct {
		index             int
		catalog           *animatedCatalog
		width             float32
		tokens            *theme.Tokens
		selected, reduced bool
	}
	size := rt.c.Size()
	soft := ui.NewAnimated(0, ui.Animation{})
	var current, pending slot
	readers.Watch(func() bool {
		p := rt.part.Get()
		entry, ok := p.entry(id)
		index := entry.index
		if !entry.selected {
			index -= p.selected + 1
		}
		if !ok || rt.readReduced() {
			pending = slot{reduced: true}
		} else {
			pending = slot{index: index, selected: entry.selected, catalog: p.animatedCatalog, width: size.Get().Width, tokens: rt.tokens.Get()}
		}
		return current == pending
	}, func() {
		next, prev := pending, current
		current = next
		if next.reduced || prev.reduced {
			delete(rt.reflows, btn)
			soft.Jump(0)
			return
		}
		from := btn.LayoutBounds()
		if from.Empty() {
			return
		}
		if next.selected != prev.selected {
			delete(rt.reflows, btn)
			softenTransfer(soft)
		} else {
			if rt.reflows == nil {
				rt.reflows = make(map[ui.Element]animatedReflow)
			}
			rt.reflows[btn] = animatedReflow{soft, next.selected, rt.rowOffset(from.Y, next.selected)}
		}
	})
	btn.Style(
		ui.LivePose(func() s.Transform { return s.Transform{Scale: 1 - .04*soft.Get()} }),
		ui.LiveOpacity(func() float32 { return 1 - .85*soft.Get() }),
		// Keep the visible button above a faded face for both paint and input.
		s.ZIndex(func() int {
			if soft.Get() > 0 {
				return -1
			}
			return 0
		}),
	).Blur(func() float64 { return float64(animatedTagBlurSigma * soft.Get()) })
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
			if el.Valid() && rt.alive && ui.Untrack(rt.readReduced) {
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
			if rt.alive {
				rt.order.Set(rt.part.Peek().order)
			}
		})
	})
}
