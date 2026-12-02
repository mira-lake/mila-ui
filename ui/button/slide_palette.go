package button

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type slidePalette struct {
	trackTop      ui.Color
	trackMid      ui.Color
	trackBottom   ui.Color
	trackBorder   ui.Color
	trackBorderHi ui.Color
	railPattern   ui.Color
	railActive    ui.Color
	dockRing      ui.Color
	dockRingArmed ui.Color
	dockIcon      ui.Color
	wakeStart     ui.Color
	wakeMid       ui.Color
	wakeCrest     ui.Color
	wakeEdge      ui.Color
	restText      ui.Color
	activeText    ui.Color
	puckTop       ui.Color
	puckBottom    ui.Color
	puckArmedTop  ui.Color
	puckArmedBot  ui.Color
	puckBorder    ui.Color
	puckBorderArm ui.Color
	puckGlyph     ui.Color
	puckGlyphArm  ui.Color
	halo          ui.Color
	sheen         ui.Color
	shadow        theme.ShadowSpec
	oled          bool
}

func resolveSlidePalette(tok theme.Tokens, variant SlideVariant, disabled bool) slidePalette {
	oled := tok.Mode == theme.AppearanceBlack
	dark := tok.Mode == theme.AppearanceDark

	if disabled {
		trackBg := tok.Disabled.Surface
		if oled {
			trackBg = tok.Surface.Canvas
		}
		return slidePalette{
			trackTop:      trackBg,
			trackMid:      trackBg,
			trackBottom:   trackBg,
			trackBorder:   tok.Disabled.Border,
			trackBorderHi: tok.Disabled.Border,
			railPattern:   trackBg.Mix(tok.Disabled.Border, 0.28),
			railActive:    tok.Disabled.Border,
			dockRing:      tok.Disabled.Border,
			dockRingArmed: tok.Disabled.Border,
			dockIcon:      tok.Disabled.Icon,
			wakeStart:     tok.Disabled.Surface,
			wakeMid:       tok.Disabled.Surface,
			wakeCrest:     tok.Disabled.Surface,
			wakeEdge:      tok.Disabled.Border,
			restText:      tok.Disabled.Text,
			activeText:    tok.Disabled.Text,
			puckTop:       tok.Surface.Base,
			puckBottom:    tok.Surface.Base,
			puckArmedTop:  tok.Surface.Base,
			puckArmedBot:  tok.Surface.Base,
			puckBorder:    tok.Disabled.Border,
			puckBorderArm: tok.Disabled.Border,
			puckGlyph:     tok.Disabled.Icon,
			puckGlyphArm:  tok.Disabled.Icon,
			oled:          oled,
		}
	}

	var tone theme.Tone
	var crestTint ui.Color
	switch variant {
	case SlidePrimary:
		tone = tok.ToneFromSeed(tok.Action.Primary)
		tone.Fill, tone.FillHover, tone.FillPressed = tok.Action.Primary, tok.Action.PrimaryHover, tok.Action.PrimaryPressed
		tone.OnFill = tok.Action.OnPrimary
		crestTint = tone.Mark
	case SlideNeutral:
		neutralFill := tok.Surface.Inverse
		neutralOnFill := tok.Text.OnInverse
		neutralPressed := tok.Surface.Inverse.Mix(tok.Surface.Canvas, 0.10)
		if oled {
			// OLED Pure Black keeps Surface.Inverse black for dark tooltips;
			// invert against primary ink so the monochrome wake stays high-contrast.
			neutralFill = tok.Text.Primary
			neutralOnFill = tok.Surface.Canvas
			neutralPressed = tok.Text.Secondary
		}
		tone = theme.Tone{
			Text:           tok.Text.Primary,
			Mark:           tok.Progress.Active,
			Surface:        tok.Surface.Inset,
			SurfaceHover:   tok.Surface.Hover,
			SurfacePressed: tok.Surface.Pressed,
			Border:         tok.Border.Control,
			Fill:           neutralFill,
			FillHover:      neutralFill.Mix(tok.Progress.Active, 0.14),
			FillPressed:    neutralPressed,
			OnFill:         neutralOnFill,
		}
		crestTint = tok.Progress.Active
	default: // SlideDanger
		tone = tok.Status.Danger
		crestTint = tok.Accent.Amber.Mark
	}

	p := slidePalette{
		oled: oled,
	}

	switch {
	case oled:
		p.trackTop = tok.Surface.Canvas
		p.trackMid = tok.Surface.Canvas
		p.trackBottom = tok.Surface.Canvas
		p.trackBorder = tone.Border
		p.trackBorderHi = tone.Mark
		p.railPattern = tok.Surface.Canvas.Mix(tone.Border, 0.24)
		p.railActive = tone.Fill.Mix(tone.OnFill, 0.16)
		p.dockRing = tok.Surface.Canvas.Mix(tone.Border, 0.55)
		p.dockRingArmed = tone.Mark
		p.dockIcon = tok.Surface.Canvas.Mix(tone.Mark, 0.65)
		p.wakeStart = tone.FillPressed
		p.wakeMid = tone.Fill
		p.wakeCrest = tone.Fill.Mix(crestTint, 0.28)
		p.wakeEdge = tone.Mark
		if variant == SlideDanger {
			p.restText = tok.Action.DangerText
		} else {
			p.restText = tok.Text.Primary
		}
		p.puckTop = tok.Surface.Canvas
		p.puckBottom = tok.Surface.Canvas
		p.puckArmedTop = tone.Fill
		p.puckArmedBot = tone.FillHover
		p.puckBorder = tone.Mark
		p.puckBorderArm = tone.OnFill
		p.puckGlyph = tone.Mark
		p.puckGlyphArm = tone.OnFill
		p.halo = tone.Mark
		p.sheen = tone.Mark
		p.shadow = theme.ShadowSpec{}
	case dark:
		baseWell := tok.Surface.Inset
		if variant == SlideDanger {
			baseWell = tok.Surface.Inset.Mix(tone.FillPressed, 0.18)
		} else if variant == SlidePrimary {
			baseWell = tok.Surface.Inset.Mix(tone.FillPressed, 0.12)
		}
		p.trackTop = baseWell.Mix(tok.Surface.Scrim, 0.26)
		p.trackMid = baseWell
		p.trackBottom = baseWell.Mix(tok.Surface.Base, 0.34)
		p.trackBorder = tone.Border
		p.trackBorderHi = tone.Mark
		p.railPattern = baseWell.Mix(tone.Border, 0.20)
		p.railActive = tone.Fill.Mix(tone.OnFill, 0.16)
		p.dockRing = baseWell.Mix(tone.Border, 0.52)
		p.dockRingArmed = tone.Mark
		p.dockIcon = baseWell.Mix(tone.Mark, 0.62)
		p.wakeStart = tone.FillPressed
		p.wakeMid = tone.Fill
		p.wakeCrest = tone.Fill.Mix(crestTint, 0.26)
		p.wakeEdge = tone.Mark.Mix(tone.OnFill, 0.35)
		if variant == SlideDanger {
			p.restText = tok.Action.DangerText
		} else {
			p.restText = tok.Text.Secondary
		}
		p.puckTop = tok.Surface.Raised.Mix(tok.Text.Primary, 0.10)
		p.puckBottom = tok.Surface.Base
		p.puckArmedTop = tone.Fill.Mix(crestTint, 0.14)
		p.puckArmedBot = tone.FillPressed
		p.puckBorder = tone.Border.Mix(tok.Border.Strong, 0.35)
		p.puckBorderArm = tone.Mark.Mix(tone.OnFill, 0.40)
		p.puckGlyph = tone.Mark
		if variant == SlideDanger {
			p.puckGlyph = tok.Action.DangerText
		} else if variant == SlideNeutral {
			p.puckGlyph = tok.Text.Primary
		}
		p.puckGlyphArm = tone.OnFill
		p.halo = tone.Mark
		p.sheen = tone.Mark.Mix(tok.Text.Primary, 0.35)
		p.shadow = tok.Shadow.Floating
	default: // Moon Light
		baseWell := tok.Surface.Inset
		if variant == SlideDanger {
			baseWell = tok.Surface.Inset.Mix(tone.Fill, 0.06)
		} else if variant == SlidePrimary {
			baseWell = tok.Surface.Inset.Mix(tone.Fill, 0.05)
		}
		p.trackTop = baseWell.Mix(tok.Border.Base, 0.28)
		p.trackMid = baseWell
		p.trackBottom = baseWell.Mix(tok.Surface.Overlay, 0.42)
		p.trackBorder = tone.Border.Mix(tok.Border.Control, 0.35)
		p.trackBorderHi = tone.Fill
		p.railPattern = baseWell.Mix(tone.Fill, 0.08)
		p.railActive = tone.Fill.Mix(tone.OnFill, 0.16)
		p.dockRing = baseWell.Mix(tone.Fill, 0.28)
		p.dockRingArmed = tone.Fill
		p.dockIcon = baseWell.Mix(tone.Fill, 0.48)
		p.wakeStart = tone.FillPressed
		p.wakeMid = tone.Fill
		p.wakeCrest = tone.Fill.Mix(crestTint, 0.22)
		p.wakeEdge = tone.Fill.Mix(tone.OnFill, 0.40)
		if variant == SlideDanger {
			p.restText = tok.Action.DangerText
		} else {
			p.restText = tok.Text.Secondary
		}
		p.puckTop = tok.Surface.Overlay
		p.puckBottom = tok.Surface.Raised.Mix(tok.Surface.Base, 0.30)
		p.puckArmedTop = tone.Fill
		p.puckArmedBot = tone.FillPressed
		p.puckBorder = tok.Border.Control.Mix(tone.Border, 0.40)
		p.puckBorderArm = tone.FillPressed
		p.puckGlyph = tone.Fill
		if variant == SlideNeutral {
			p.puckGlyph = tok.Text.Primary
		}
		p.puckGlyphArm = tone.OnFill
		p.halo = tone.Fill
		p.sheen = tok.Surface.Overlay
		p.shadow = tok.Shadow.Card
	}

	p.activeText = tone.OnFill
	// Keep the paired ink readable across the whole wake, including the crest.
	p.wakeStart = paintutil.FitInk(p.wakeStart, p.activeText, theme.ContrastNormalText, p.wakeMid)
	p.wakeCrest = paintutil.FitInk(p.wakeCrest, p.activeText, theme.ContrastNormalText, p.wakeMid)
	p.wakeMid = paintutil.FitInk(p.wakeMid, p.activeText, theme.ContrastNormalText, p.wakeStart)
	return p
}
