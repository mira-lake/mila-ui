package choiceface

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var (
	// PressSwellSpring drives the outward tactile cushion swell while pressed.
	PressSwellSpring = ui.Animation{Spring: ui.SpringOptions{
		Duration:  theme.DurationSlow,
		Bounce:    0.34,
		Precision: 0.004,
	}}
	// ReleaseSwellSpring returns an expanded face to rest with a crisp underdamped settle.
	ReleaseSwellSpring = ui.Animation{Spring: ui.SpringOptions{
		Duration:  theme.DurationSpring,
		Bounce:    0.36,
		Precision: 0.004,
	}}
	// FillEnterSpring blooms selection fill swiftly so the incoming stroke reads cleanly.
	FillEnterSpring = ui.Animation{Spring: ui.SpringOptions{
		Duration:  theme.DurationFast,
		Bounce:    0,
		Precision: 0.004,
	}}
	// FillExitSpring clears selection fill slightly behind the retracting glyph so
	// the outgoing stroke stays high-contrast against the colored box.
	FillExitSpring = ui.Animation{Spring: ui.SpringOptions{
		Duration:  theme.DurationNormal,
		Bounce:    0,
		Precision: 0.004,
	}}
	// MarkStrokeEnterSpring traces check and mixed glyphs smoothly in along their paths.
	MarkStrokeEnterSpring = ui.Animation{Spring: ui.SpringOptions{
		Duration:  theme.DurationNormal,
		Bounce:    0,
		Precision: 0.004,
	}}
	// MarkStrokeExitSpring retracts check and mixed glyphs crisply before fill clears.
	MarkStrokeExitSpring = ui.Animation{Spring: ui.SpringOptions{
		Duration:  theme.DurationFast,
		Bounce:    0,
		Precision: 0.004,
	}}
	// SwitchThumbSpring slides a switch thumb across its track with a crisp visible bounce settle.
	SwitchThumbSpring = ui.Animation{Spring: ui.SpringOptions{
		Duration:  theme.DurationSpring,
		Bounce:    0.44,
		Precision: 0.003,
	}}
	// SwitchLevitateSpring pops the switch thumb proud of its track immediately on press or launch.
	SwitchLevitateSpring = ui.Animation{Spring: ui.SpringOptions{
		Duration:  theme.DurationNormal,
		Bounce:    0.36,
		Precision: 0.004,
	}}
	// SwitchLandSpring settles a lifted switch thumb back into its resting circle with elastic bounce.
	SwitchLandSpring = ui.Animation{Spring: ui.SpringOptions{
		Duration:  theme.DurationSpring,
		Bounce:    0.42,
		Precision: 0.004,
	}}
	// SwitchDragFollowSpring tracks live pointer dragging tightly without overshoot.
	SwitchDragFollowSpring = ui.Animation{Spring: ui.SpringOptions{
		Duration:  theme.DurationPress,
		Bounce:    0,
		Precision: 0.002,
	}}
)

const (
	popTriggerCeiling float32 = 0.60
	popApexThreshold  float32 = 0.70
)

type pressSwellKey struct{}
type swellChannelKey struct{}

type pressSwellState struct {
	initialized bool
	lastToken   uint8
	lastSwell   float32
	popRising   bool
}

// PressSwell tracks a choice control's tactile outward expansion in [0, ~1.1]
// with underdamped spring response on pointer press/release and a brief pop
// impulse on keyboard or rapid click state transitions.
func PressSwell(c *ui.Context, owner ui.Element, pressed, snap bool, token uint8) (swell float32, animating bool) {
	st := ui.Local(owner, pressSwellKey{}, func() pressSwellState { return pressSwellState{} })
	if !st.initialized || snap {
		st.initialized = true
		st.lastToken = token
		st.lastSwell = 0
		st.popRising = false
		owner.Jump(swellChannelKey{}, 0)
		return 0, false
	}

	stateChanged := token != st.lastToken
	st.lastToken = token

	if pressed {
		st.popRising = false
		swell = owner.AnimateTo(swellChannelKey{}, 1, PressSwellSpring)
		st.lastSwell = swell
		return swell, swell != 1
	}

	if stateChanged && st.lastSwell < popTriggerCeiling {
		st.popRising = true
	}
	if st.popRising {
		swell = owner.AnimateTo(swellChannelKey{}, 1, PressSwellSpring)
		if swell >= popApexThreshold {
			st.popRising = false
			// Retarget immediately while preserving upward velocity so the
			// box coasts over a smooth apex and settles back to rest.
			swell = owner.AnimateTo(swellChannelKey{}, 0, ReleaseSwellSpring)
		}
		st.lastSwell = swell
		return swell, true
	}

	if st.lastSwell == 0 && owner.Velocity(swellChannelKey{}) == 0 {
		owner.Jump(swellChannelKey{}, 0)
		return 0, false
	}
	swell = owner.AnimateTo(swellChannelKey{}, 0, ReleaseSwellSpring)
	st.lastSwell = swell
	return swell, swell != 0
}

func shouldSnapMotion(c *ui.Context, owner ui.Element, disabled, reduced bool) bool {
	return reduced || disabled || c.WindowHidden() || !c.WindowActive() || !owner.InView()
}

func clamp01(v float32) float32 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
