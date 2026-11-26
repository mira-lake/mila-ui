package tag

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	animatedTagHeight    float32 = theme.ControlHeightSmall
	animatedTagRadius    float32 = theme.RadiusControl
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
	animatedTagInstant      = ui.ElementTransition{Duration: -1, ExitDuration: -1}
)

type animatedTagTransitions struct {
	tray          ui.ElementTransition
	availZone     ui.ElementTransition
	empty         ui.ElementTransition
	clear         ui.ElementTransition
	selectedItem  ui.ElementTransition
	availableItem ui.ElementTransition
}

func buildAnimatedTagTransitions(reduced bool) animatedTagTransitions {
	if reduced {
		return animatedTagTransitions{
			tray:          animatedTagInstant,
			availZone:     animatedTagInstant,
			empty:         animatedTagInstant,
			clear:         animatedTagInstant,
			selectedItem:  animatedTagInstant,
			availableItem: animatedTagInstant,
		}
	}
	return animatedTagTransitions{
		tray: ui.ElementTransition{
			Height:    true,
			Colors:    true,
			Animation: &animatedTagTraySpring,
		},
		availZone: ui.ElementTransition{
			Position:  true,
			Animation: &animatedTagTraySpring,
		},
		empty: ui.ElementTransition{
			Duration:     theme.DurationNormal,
			Ease:         animatedTagExitEase,
			ExitDuration: theme.DurationFast,
			ExitEase:     animatedTagExitEase,
			Enter:        &ui.Motion{Opacity: 0, Blur: 3},
			Exit:         &ui.Motion{Opacity: 0, Blur: 3},
		},
		clear: ui.ElementTransition{
			Colors:       true,
			Duration:     theme.DurationNormal,
			Ease:         animatedTagExitEase,
			ExitDuration: theme.DurationFast,
			ExitEase:     animatedTagExitEase,
			Enter:        &ui.Motion{Opacity: 0, Scale: 0.92, Blur: 2.5},
			Exit:         &ui.Motion{Opacity: 0, Scale: 0.92, Blur: 2.5},
		},
		selectedItem: ui.ElementTransition{
			Position:     true,
			Colors:       true,
			Animation:    &animatedTagReflowSpring,
			ExitDuration: theme.DurationNormal,
			ExitEase:     animatedTagExitEase,
			Enter:        &ui.Motion{Y: 8, Scale: 0.90, Opacity: 0, Blur: animatedTagBlurSigma},
			Exit:         &ui.Motion{Y: 6, Scale: 0.90, Opacity: 0, Blur: animatedTagBlurSigma},
		},
		availableItem: ui.ElementTransition{
			Position:     true,
			Colors:       true,
			Animation:    &animatedTagReflowSpring,
			ExitDuration: theme.DurationNormal,
			ExitEase:     animatedTagExitEase,
			Enter:        &ui.Motion{Y: -8, Scale: 0.90, Opacity: 0, Blur: animatedTagBlurSigma},
			Exit:         &ui.Motion{Y: -6, Scale: 0.90, Opacity: 0, Blur: animatedTagBlurSigma},
		},
	}
}
