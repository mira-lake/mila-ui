package tag

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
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
	animatedTagTrayMinH  float32 = 52
	animatedTagTrayPad   float32 = 10
	animatedTagBlurSigma float32 = 4.5
)

var (
	animatedTagReflowSpring = ui.Animation{Spring: ui.SpringOptions{Duration: theme.DurationSpring, Bounce: 0.14}}
	animatedTagTraySpring   = ui.Animation{Spring: ui.SpringOptions{Duration: theme.DurationSpring, Bounce: 0.08}}
	animatedTagExitEase     = ui.CubicBezier(.22, 1, .36, 1)

	animatedTrayTransition = &ui.Transition{
		Animation: animatedTagTraySpring,
		Height:    true,
		Colors:    true,
	}
	animatedAvailZoneTransition = &ui.Transition{
		Animation: animatedTagTraySpring,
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

	animatedEmptyEnterAttr    = s.Enter(s.Opacity(0), s.Blur(3))
	animatedEmptyExitAttr     = s.Exit(s.Opacity(0), s.Blur(3))
	animatedClearEnterAttr    = s.Enter(s.Opacity(0), s.Scale(0.92), s.Blur(2.5))
	animatedClearExitAttr     = s.Exit(s.Opacity(0), s.Scale(0.92), s.Blur(2.5))
	animatedSelectedEnterAttr = s.Enter(s.Y(8), s.Scale(0.90), s.Opacity(0), s.Blur(animatedTagBlurSigma))
	animatedSelectedExitAttr  = s.Exit(s.Y(6), s.Scale(0.90), s.Opacity(0), s.Blur(animatedTagBlurSigma))
	animatedAvailEnterAttr    = s.Enter(s.Y(-8), s.Scale(0.90), s.Opacity(0), s.Blur(animatedTagBlurSigma))
	animatedAvailExitAttr     = s.Exit(s.Y(-6), s.Scale(0.90), s.Opacity(0), s.Blur(animatedTagBlurSigma))
)

func animatedMotionAttr(reduced bool, trans *ui.Transition, enterAttr, exitAttr s.Attr) s.Attr {
	if reduced {
		return s.Of(ui.Animate(nil), s.Enter(), s.Exit())
	}
	return s.Of(ui.Animate(trans), enterAttr, exitAttr)
}
