package pagetransition

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Motion baselines. Entering pages decelerate into place; leaving pages
// accelerate away. Both stay shorter than a web page transition because
// desktop panes switch more often. The 32 DIP enter step keeps travel
// restrained; the leaving page travels less so the arriving page reads as the
// one in front.
const (
	fadeEnter = 160 * time.Millisecond
	fadeExit  = 90 * time.Millisecond

	slideEnter      = 240 * time.Millisecond
	slideExit       = 160 * time.Millisecond
	slideEnterShift = 32
	slideExitShift  = 20

	riseEnter = theme.DurationNormal
	riseExit  = 90 * time.Millisecond
	riseShift = 10
)

type motionKind uint8

const (
	motionNone motionKind = iota
	motionFade
	motionRise
	motionSlideRight
	motionSlideLeft
)

type pageMotion struct {
	kind       motionKind
	trans      *ui.Transition
	enterAttr  s.Attr
	exitAttr   s.Attr
	sequential bool
}

// ChildExit supplies only a destination. Apply the swap's transition and
// destination together on the outgoing page just before removing it.
func (m pageMotion) prepareExit(current ui.Element, mounted map[ui.Element]motionKind, reduced bool) {
	if m.sequential {
		// Earlier pages may still be sliding away behind the current page.
		// Hide them before the fade exposes them.
		for view := range mounted {
			if view != current {
				view.Hidden(true)
			}
		}
	}
	if kind := mounted[current]; reduced && kind != motionNone && kind != motionFade {
		// A slide or rise interrupted by this swap must fade at rest.
		current.Style(ui.Animate(nil))
	}
	current.Style(ui.Animate(m.trans), s.Exit(m.exitAttr))
	if current.Valid() {
		mounted[current] = m.kind
	}
}

var (
	settle = ui.CubicBezier(.23, 1, .32, 1)

	fadeTransition = &ui.Transition{
		Animation:    ui.Animation{Duration: fadeEnter, Ease: settle},
		Opacity:      true,
		Pose:         true,
		ExitDuration: fadeExit,
		ExitEase:     ui.EaseIn,
	}
	riseTransition = &ui.Transition{
		Animation:    ui.Animation{Duration: riseEnter, Ease: settle},
		Opacity:      true,
		Pose:         true,
		ExitDuration: riseExit,
		ExitEase:     ui.EaseIn,
	}
	slideTransition = &ui.Transition{
		Animation:    ui.Animation{Duration: slideEnter, Ease: settle},
		Opacity:      true,
		Pose:         true,
		ExitDuration: slideExit,
		ExitEase:     ui.EaseIn,
	}

	noneSpec = pageMotion{kind: motionNone}
	fadeSpec = pageMotion{
		kind:       motionFade,
		trans:      fadeTransition,
		enterAttr:  s.Opacity(0),
		exitAttr:   s.Opacity(0),
		sequential: true,
	}
	riseSpec = pageMotion{
		kind:       motionRise,
		trans:      riseTransition,
		enterAttr:  s.Of(s.Opacity(0), s.Y(riseShift)),
		exitAttr:   s.Opacity(0),
		sequential: true,
	}
	slideRightSpec = slideMotion(motionSlideRight, 1)
	slideLeftSpec  = slideMotion(motionSlideLeft, -1)
)

// Slide keeps page surfaces opaque, avoiding a full-page opacity layer
// and keeping text from the two pages from blending together.
func slideMotion(kind motionKind, sign float32) pageMotion {
	return pageMotion{
		kind:      kind,
		trans:     slideTransition,
		enterAttr: s.X(slideEnterShift * sign),
		exitAttr:  s.X(-slideExitShift * sign),
	}
}

func specForKind(kind motionKind) pageMotion {
	switch kind {
	case motionFade:
		return fadeSpec
	case motionRise:
		return riseSpec
	case motionSlideRight:
		return slideRightSpec
	case motionSlideLeft:
		return slideLeftSpec
	default:
		return noneSpec
	}
}

func resolveMotion(effect Effect, direction Direction, layout ui.Direction) pageMotion {
	switch effect {
	case None:
		return noneSpec
	case Slide:
		if (direction == Back) != (layout == ui.RightToLeft) {
			return slideLeftSpec
		}
		return slideRightSpec
	case Rise:
		return riseSpec
	default: // Fade
		return fadeSpec
	}
}
