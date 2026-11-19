package composer

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	composerCardRadius      float32 = 16
	composerNarrowThreshold float32 = 420
	composerDefaultMinLines         = 2
	composerDefaultMaxLines         = 8
	composerDefaultExpanded float32 = 280
)

type composerPalette struct {
	surface             ui.Color
	border              ui.Color
	shadow              ui.Color
	shadowBlur          float32
	shadowOffsetY       float32
	planFill            ui.Color
	planHover           ui.Color
	planPress           ui.Color
	planBorder          ui.Color
	planText            ui.Color
	mentionColor        ui.Color
	modelColor          ui.Color
	sessionColor        ui.Color
	skillColor          ui.Color
	commandColor        ui.Color
	rowActiveBg         ui.Color
	rowHoverBg          ui.Color
	capsuleBg           ui.Color
	capsuleActiveBg     ui.Color
	capsuleActiveBorder ui.Color
	capsuleActiveText   ui.Color
}

func resolveComposerPalette(t *ui.Theme, focused, planMode, disabled bool) composerPalette {
	p := theme.Colors(t.Dark)
	planAccent := p.Brand

	var surface ui.Color
	if t.Dark {
		surface = t.Surface.Mix(t.SurfaceHover, .22)
	} else {
		surface = theme.OverlaySurfaceColor(t).Mix(t.Surface, .14)
	}

	var border ui.Color
	if t.Dark {
		border = t.Border.Mix(t.Text, .05)
	} else {
		border = t.Border.Mix(t.Text, .06)
	}

	shadowAlpha := float32(.055)
	shadowBlur := float32(12)
	shadowY := float32(3)
	if t.Dark {
		shadowAlpha = .24
		shadowBlur = 14
		shadowY = 4
	}

	if focused && !disabled {
		if t.Dark {
			border = t.Border.Mix(t.Focus, .48)
			shadowAlpha = .32
		} else {
			border = t.Border.Mix(t.Focus, .52)
			shadowAlpha = .085
		}
		shadowBlur += 2
	}

	if planMode {
		if t.Dark {
			surface = surface.Mix(planAccent, .015)
			if focused && !disabled {
				border = t.Border.Mix(planAccent, .46)
			} else {
				border = t.Border.Mix(planAccent, .32)
			}
		} else {
			surface = surface.Mix(planAccent, .012)
			if focused && !disabled {
				border = t.Border.Mix(planAccent, .50)
			} else {
				border = t.Border.Mix(planAccent, .34)
			}
		}
	}

	planFill := planAccent.Alpha(.08)
	planHover := planAccent.Alpha(.13)
	planPress := planAccent.Alpha(.18)
	planBorder := planAccent.Alpha(.20)
	planText := t.Text.Mix(planAccent, .62)

	mentionColor := t.Accent.Mix(t.Text, .14)
	modelColor := planAccent.Mix(t.Text, .20)
	sessionColor := ui.RGB(0x5B, 0x56, 0xA8)
	skillColor := t.Success.Mix(t.Text, .18)
	commandColor := t.Accent.Mix(t.Text, .08)
	rowActiveBg := t.SurfaceHover.Mix(t.Text, .04)
	rowHoverBg := t.SurfaceHover.Alpha(.72)
	capsuleBg := t.Surface.Mix(t.SurfaceHover, .65)
	capsuleActiveBg := planAccent.Alpha(.14)
	capsuleActiveBorder := planAccent.Alpha(.34)
	capsuleActiveText := t.Text.Mix(planAccent, .66)

	if t.Dark {
		planFill = planAccent.Alpha(.10)
		planHover = planAccent.Alpha(.16)
		planPress = planAccent.Alpha(.22)
		planBorder = planAccent.Alpha(.24)
		planText = t.Text.Mix(planAccent, .54)

		mentionColor = t.Accent.Mix(t.Text, .20)
		modelColor = planAccent.Mix(t.Text, .22)
		sessionColor = ui.RGB(0x9E, 0x9B, 0xE6)
		skillColor = t.Success.Mix(t.Text, .22)
		commandColor = t.Accent.Mix(t.Text, .14)
		rowActiveBg = t.SurfaceHover.Mix(t.Text, .07)
		rowHoverBg = t.SurfaceHover.Alpha(.72)
		capsuleBg = t.Surface.Mix(t.SurfaceHover, .55)
		capsuleActiveBg = planAccent.Alpha(.18)
		capsuleActiveBorder = planAccent.Alpha(.42)
		capsuleActiveText = t.Text.Mix(planAccent, .58)
	}

	return composerPalette{
		surface:             surface,
		border:              border,
		shadow:              ui.RGBA(0, 0, 0, shadowAlpha),
		shadowBlur:          shadowBlur,
		shadowOffsetY:       shadowY,
		planFill:            planFill,
		planHover:           planHover,
		planPress:           planPress,
		planBorder:          planBorder,
		planText:            planText,
		mentionColor:        mentionColor,
		modelColor:          modelColor,
		sessionColor:        sessionColor,
		skillColor:          skillColor,
		commandColor:        commandColor,
		rowActiveBg:         rowActiveBg,
		rowHoverBg:          rowHoverBg,
		capsuleBg:           capsuleBg,
		capsuleActiveBg:     capsuleActiveBg,
		capsuleActiveBorder: capsuleActiveBorder,
		capsuleActiveText:   capsuleActiveText,
	}
}
