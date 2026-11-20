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
	chipBg              ui.Color
	chipHoverBg         ui.Color
	chipBorder          ui.Color
	chipActiveBorder    ui.Color
	pasteAccent         ui.Color
	dropVeilBg          ui.Color
	dropVeilBorder      ui.Color
	dropAccent          ui.Color
	dropPillBg          ui.Color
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
		border = t.Border.Mix(t.Text, .07)
	} else {
		border = t.Border.Mix(t.Text, .06)
	}

	isBlack := theme.ModeOf(t) == theme.AppearanceBlack
	shadowAlpha := float32(.055)
	shadowBlur := float32(12)
	shadowY := float32(3)
	if isBlack {
		border = t.Border
		shadowAlpha = 0
		shadowBlur = 0
		shadowY = 0
	} else if t.Dark {
		shadowAlpha = .14
		shadowBlur = 10
		shadowY = 2
	}

	if focused && !disabled {
		if isBlack {
			border = t.Focus
		} else if t.Dark {
			border = t.Border.Mix(t.Focus, .58)
			shadowAlpha = .18
			shadowBlur += 2
		} else {
			border = t.Border.Mix(t.Focus, .56)
			shadowAlpha = .085
			shadowBlur += 2
		}
	}

	if planMode {
		if t.Dark {
			surface = surface.Mix(planAccent, .018)
			if focused && !disabled {
				border = t.Border.Mix(planAccent, .56)
			} else {
				border = t.Border.Mix(planAccent, .36)
			}
		} else {
			surface = surface.Mix(planAccent, .012)
			if focused && !disabled {
				border = t.Border.Mix(planAccent, .54)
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

	chipBg := t.Surface.Mix(t.SurfaceHover, .42)
	chipHoverBg := t.SurfaceHover.Mix(t.Text, .03)
	chipBorder := t.Border.Mix(t.Text, .05)
	chipActiveBorder := t.Accent.Alpha(.50)
	pasteAccent := planAccent.Mix(t.Text, .24)
	dropAccent := t.Accent
	dropVeilBg := theme.OverlaySurfaceColor(t).Mix(dropAccent, .04).Alpha(.90)
	dropVeilBorder := dropAccent.Alpha(.58)
	dropPillBg := dropAccent.Alpha(.12)

	if t.Dark {
		planFill = planAccent.Alpha(.13)
		planHover = planAccent.Alpha(.19)
		planPress = planAccent.Alpha(.25)
		planBorder = planAccent.Alpha(.28)
		planText = t.Text.Mix(planAccent, .50)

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

		chipBg = t.Surface.Mix(t.SurfaceHover, .54)
		chipHoverBg = t.SurfaceHover.Mix(t.Text, .06)
		chipBorder = t.Border.Mix(t.Text, .08)
		chipActiveBorder = t.Accent.Alpha(.58)
		pasteAccent = planAccent.Mix(t.Text, .30)
		dropVeilBg = t.Surface.Mix(dropAccent, .06).Alpha(.92)
		dropVeilBorder = dropAccent.Alpha(.64)
		dropPillBg = dropAccent.Alpha(.18)
	}
	if isBlack {
		rowActiveBg = theme.PopupHighlightColor(t)
		rowHoverBg = rowActiveBg
		chipBorder = t.Border.Mix(chipBg, .40)
		chipActiveBorder = t.Focus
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
		chipBg:              chipBg,
		chipHoverBg:         chipHoverBg,
		chipBorder:          chipBorder,
		chipActiveBorder:    chipActiveBorder,
		pasteAccent:         pasteAccent,
		dropVeilBg:          dropVeilBg,
		dropVeilBorder:      dropVeilBorder,
		dropAccent:          dropAccent,
		dropPillBg:          dropPillBg,
	}
}

// On the raised OLED row, secondary labels and checked glyphs need brighter ink.
func popupRowInk(t *ui.Theme, highlighted bool) (secondary, accent ui.Color) {
	if highlighted && theme.ModeOf(t) == theme.AppearanceBlack {
		return t.Text, t.Focus
	}
	return t.TextMuted, t.Accent
}
