package theme

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type paletteRoles struct {
	text     TextTokens
	border   BorderTokens
	disabled DisabledTokens
	status   StatusTokens
	chart    ChartTokens
	progress ProgressTokens
}

func (p *paletteSpec) initialize() {
	dark := p.Mode != AppearanceLight
	t := ui.LightTheme()
	end := rgb000000
	if dark {
		t = ui.DarkTheme()
		end = rgbFFFFFF
	}
	p.native = *t
	t = &p.native
	t.DisableAutoDimming = true
	t.Background, t.Surface, t.Text, t.TextMuted = p.canvas, p.base, p.text, p.muted
	t.Accent, t.AccentText, t.Focus = p.action, p.onAction, p.focus
	t.SurfaceHover = p.base.Mix(end, .06)
	t.SurfacePressed = p.base.Mix(end, .10)
	t.Border = p.base.Mix(end, .18)
	t.BorderStrong = p.control
	t.AccentHover, t.AccentPressed = p.action, p.action
	if dark {
		p.invalidRing = rgbEB7A82
		p.hcText, p.hcMuted, p.hcBorder = rgbFFFFFF, rgbCACACA, rgb888888
		p.inlineText, p.inlineHover = rgb82B6F0, rgbA3CAF5
		// Limit bright content bleeding through a dark panel. Text and washes
		// are also fitted to the brightest effective tint.
		p.scrim, p.scrimSubtle, p.translucentAlpha = rgb000000.Alpha(.58), rgb000000.Alpha(.22), .93
		t.Danger, t.Success, t.Warning = rgbED938E, rgb86B99C, rgbE0B773
		if p.ID == PresetMoon {
			t.SurfaceHover, t.SurfacePressed, t.Border = rgb32322F, rgb3B3B37, rgb41413B
			t.TextMuted = rgbA19E95
		}
	} else {
		p.invalidRing = rgbB83542
		p.hcText, p.hcMuted, p.hcBorder = rgb000000, rgb444444, rgb666666
		p.inlineText, p.inlineHover = rgb1F5A99, rgb174678
		p.scrim, p.scrimSubtle, p.translucentAlpha = rgb000000.Alpha(.48), rgb000000.Alpha(.18), .84
		t.Danger, t.Success, t.Warning = rgbA6303C, rgb367653, rgb946000
		if p.ID == PresetMoon {
			t.SurfaceHover, t.SurfacePressed, t.Border = rgbE5E3DC, rgbDAD7CE, rgbD2CEC3
			t.AccentHover, t.AccentPressed, t.TextMuted = rgb20598F, rgb194B7B, rgb706D65
		}
	}
	t.Selection = t.Focus.Alpha(.25)
	if p.Mode == AppearanceBlack {
		p.invalidRing = rgbF28A92
		p.inlineText, p.inlineHover = rgb88B9F0, rgbABD0F8
		p.scrim, p.scrimSubtle, p.translucentAlpha = rgb000000.Alpha(.72), rgb000000.Alpha(.16), 1
		t.SurfaceHover, t.SurfacePressed, t.Border, t.TextMuted = rgb242424, rgb3C3C3C, rgb6B6B6B, rgbA8A8A8
		t.Selection = t.Focus.Alpha(.32)
		t.Inverse, t.InverseText = t.Text, t.Background
	}
	t.InactiveAccent = t.Accent
	t.FocusRingWidth, t.FocusRingOffset = 2, 2
	t.Spacing, t.Radius, t.FontSize = 4, radiusControl, fontBody
	t.Scrollbar, t.ScrollbarWidth = t.Text.Alpha(.16), 4
	p.shadow = buildShadowTokens(p.Mode, rgb000000)
	surfaces := SurfaceTokens{Canvas: p.canvas, Base: p.base, Inset: p.inset, Raised: p.raised, Overlay: p.overlay, Subtle: p.subtle}
	if p.ID != PresetMoon {
		p.inlineText = adjustContrast(p.focus, surfaces.contrastReference(dark), 4.75, dark)
		p.inlineHover = p.inlineText.Mix(end, .2)
		families := p.accents.forMode(p.Mode, false)
		t.Success, t.Warning = families.Green.Mark, families.Amber.Mark
		if !dark {
			t.Danger = p.invalidRing
		}
	}
	if p.actionShades[0].A != 0 {
		// The authored ramp pairs with a perimeter when its fill alone
		// cannot distinguish a button from the surrounding surface.
		t.AccentHover, t.AccentPressed = p.actionShades[0], p.actionShades[1]
		p.highContrastAction = nativeSolidStates(t)
	} else {
		fitNativePrimary(t, surfaces, false)
		p.highContrastAction = fitSolidStates(nativeSolidStates(t), dark, surfaces.contrastReference(dark), controlBoundaryFloor(true))
	}
	for i, hc := range [...]bool{false, true} {
		face := *t
		if hc {
			face.Text, face.TextMuted, face.Border = p.hcText, p.hcMuted, p.hcBorder
		}
		p.roles[i] = p.makeRoles(&face, surfaces, hc)
	}
}

func (p *paletteSpec) makeRoles(t *ui.Theme, surf SurfaceTokens, hc bool) paletteRoles {
	col := p.palette(t)
	a := p.accents.forMode(p.Mode, hc)
	text := buildTextTokens(t, col, p.Mode, hc)
	disabled := buildDisabledTokens(t, surf, p.Mode, hc)
	border := buildBorderTokens(t, p, p.Mode, hc)
	status := buildStatusTokens(t, col, a, p.Mode, hc, rgbFFFFFF)
	progress := buildProgressTokens(p.Mode, hc)
	chart := buildChartTokens(p.Mode, hc, status, text)
	if p.ID != PresetMoon {
		if !hc {
			text.Secondary, text.Tertiary, text.Muted = p.secondary, p.secondary.Mix(p.muted, .5), p.muted
			text.Faint = p.muted.Mix(p.base, .32)
			border.Strong = p.control.Mix(p.text, .28)
			disabled.Icon, disabled.Text = p.base.Mix(p.text, .35), p.base.Mix(p.text, .40)
		}
		progress.Active, progress.ActiveDim, progress.Complete = p.text, p.text.Mix(p.control, .45), p.control
		if hc {
			progress.Active, progress.ActiveDim, progress.Complete = text.Primary, text.Secondary, text.Muted
		}
		progress.Track = p.base.Mix(p.text, .18)
		if hc {
			progress.Track = adjustContrast(progress.Track, surf.contrastReference(t.Dark), 2.05, t.Dark)
		}
		status.Neutral.Text, status.Neutral.Mark = text.Secondary, text.Tertiary
		status.Warning = a.Amber
		status.Danger = inkDanger(p.Mode, hc)
		chart.Grid, chart.Cursor, chart.Baseline = t.Border.Alpha(.6), p.control, p.control
		chart.Series = [8]s.Color{a.Brand.Mark, a.Blue.Mark, a.Indigo.Mark, a.Purple.Mark, a.Teal.Mark, a.Green.Mark, a.Amber.Mark, a.Rose.Mark}
		if p.ID == PresetQuietNoir && !hc {
			disabled = quietDisabled
		}
	}
	// Match the notification icon and destructive action outlines to their
	// semantic marks after each palette has supplied its own hues.
	if p.Mode == AppearanceDark {
		for _, tone := range [...]*Tone{&status.Success, &status.Danger} {
			tone.Border = tone.Mark
			if hc {
				tone.Border = tone.Mark.Mix(rgbFFFFFF, .2)
			}
		}
	}
	return paletteRoles{text: text, border: border, disabled: disabled, status: status, progress: progress, chart: chart}
}
