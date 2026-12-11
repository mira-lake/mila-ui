package button

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type slidePalette struct {
	trackTop      s.Color
	trackMid      s.Color
	trackBottom   s.Color
	trackBorder   s.Color
	trackBorderHi s.Color
	railPattern   s.Color
	railActive    s.Color
	dockRing      s.Color
	dockRingArmed s.Color
	dockIcon      s.Color
	wakeStart     s.Color
	wakeMid       s.Color
	wakeCrest     s.Color
	wakeEdge      s.Color
	restText      s.Color
	activeText    s.Color
	puckTop       s.Color
	puckBottom    s.Color
	puckArmedTop  s.Color
	puckArmedBot  s.Color
	puckBorder    s.Color
	puckBorderArm s.Color
	puckGlyph     s.Color
	puckGlyphArm  s.Color
	halo          s.Color
	sheen         s.Color
	shadow        theme.ShadowSpec
	oled          bool
}

func resolveSlidePalette(tok theme.Tokens, native *ui.Theme, variant SlideVariant, disabled, done bool) slidePalette {
	if native == nil {
		native = tok.Native
	}
	res := func(c s.Color) s.Color { return resolveColor(native, c) }
	mix := func(a, b s.Color, f float32) s.Color { return res(a).Mix(res(b), f) }

	oled := tok.Traits.FlatRestingSurfaces
	dark := tok.Mode == theme.AppearanceDark

	if disabled {
		trackBg := res(tok.RestingSurface(res(tok.Disabled.Surface)))
		disBorder := res(tok.Disabled.Border)
		disSurface := res(tok.Disabled.Surface)
		disIcon := res(tok.Disabled.Icon)
		disText := res(tok.Disabled.Text)
		surfBase := res(tok.Surface.Base)
		return slidePalette{
			trackTop:      trackBg,
			trackMid:      trackBg,
			trackBottom:   trackBg,
			trackBorder:   disBorder,
			trackBorderHi: disBorder,
			railPattern:   trackBg.Mix(disBorder, 0.28),
			railActive:    disBorder,
			dockRing:      disBorder,
			dockRingArmed: disBorder,
			dockIcon:      disIcon,
			wakeStart:     disSurface,
			wakeMid:       disSurface,
			wakeCrest:     disSurface,
			wakeEdge:      disBorder,
			restText:      disText,
			activeText:    disText,
			puckTop:       surfBase,
			puckBottom:    surfBase,
			puckArmedTop:  surfBase,
			puckArmedBot:  surfBase,
			puckBorder:    disBorder,
			puckBorderArm: disBorder,
			puckGlyph:     disIcon,
			puckGlyphArm:  disIcon,
			oled:          oled,
		}
	}

	var tone theme.Tone
	var crestTint s.Color
	switch {
	case done:
		tone = tok.Status.Success
		crestTint = tone.Mark
	case variant == SlidePrimary:
		primary := res(tok.Action.Primary)
		tone = tok.ToneFromSeed(primary)
		tone.Fill, tone.FillHover, tone.FillPressed = primary, res(tok.Action.PrimaryHover), res(tok.Action.PrimaryPressed)
		tone.OnFill = res(tok.Action.OnPrimary)
		crestTint = tone.Mark
	case variant == SlideNeutral:
		inv := res(tok.Surface.Inverse)
		progAct := res(tok.Progress.Active)
		tone = theme.Tone{
			Text:           res(tok.Text.Primary),
			Mark:           progAct,
			Surface:        res(tok.Surface.Inset),
			SurfaceHover:   res(tok.Surface.Hover),
			SurfacePressed: res(tok.Surface.Pressed),
			Border:         res(tok.Border.Control),
			Fill:           inv,
			FillHover:      inv.Mix(progAct, 0.14),
			FillPressed:    inv.Mix(res(tok.Surface.Canvas), 0.10),
			OnFill:         res(tok.Text.OnInverse),
		}
		crestTint = progAct
	default: // SlideDanger
		tone = tok.Status.Danger
		crestTint = tok.Accent.Amber.Mark
	}

	// Resolve all tone and crest colors up front so Mix/FitInk/ContrastRatio
	// never evaluate symbolic Palette colors as black.
	tone.Text = res(tone.Text)
	tone.Mark = res(tone.Mark)
	tone.Surface = res(tone.Surface)
	tone.SurfaceHover = res(tone.SurfaceHover)
	tone.SurfacePressed = res(tone.SurfacePressed)
	tone.Border = res(tone.Border)
	tone.Fill = res(tone.Fill)
	tone.FillHover = res(tone.FillHover)
	tone.FillPressed = res(tone.FillPressed)
	tone.OnFill = res(tone.OnFill)
	crestTint = res(crestTint)

	p := slidePalette{
		oled: oled,
	}

	switch {
	case oled:
		canvas := res(tok.Surface.Canvas)
		p.trackTop = canvas
		p.trackMid = canvas
		p.trackBottom = canvas
		p.trackBorder = tone.Border
		p.trackBorderHi = tone.Mark
		p.railPattern = canvas.Mix(tone.Border, 0.24)
		p.railActive = tone.Fill.Mix(tone.OnFill, 0.16)
		p.dockRing = canvas.Mix(tone.Border, 0.55)
		p.dockRingArmed = tone.Mark
		p.dockIcon = canvas.Mix(tone.Mark, 0.65)
		p.wakeStart = tone.FillPressed
		p.wakeMid = tone.Fill
		p.wakeCrest = tone.Fill.Mix(crestTint, 0.28)
		p.wakeEdge = tone.Mark
		if variant == SlideDanger {
			p.restText = res(tok.Action.DangerText)
		} else {
			p.restText = res(tok.Text.Primary)
		}
		p.puckTop = canvas
		p.puckBottom = canvas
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
		baseWell := res(tok.Surface.Inset)
		if variant == SlideDanger {
			baseWell = baseWell.Mix(tone.FillPressed, 0.18)
		} else if variant == SlidePrimary {
			baseWell = baseWell.Mix(tone.FillPressed, 0.12)
		}
		p.trackTop = mix(baseWell, tok.Surface.Scrim, 0.26)
		p.trackMid = baseWell
		p.trackBottom = mix(baseWell, tok.Surface.Base, 0.34)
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
			p.restText = res(tok.Action.DangerText)
		} else {
			p.restText = res(tok.Text.Secondary)
		}
		p.puckTop = mix(tok.Surface.Raised, tok.Text.Primary, 0.10)
		p.puckBottom = res(tok.Surface.Base)
		p.puckArmedTop = tone.Fill.Mix(crestTint, 0.14)
		p.puckArmedBot = tone.FillPressed
		p.puckBorder = mix(tone.Border, tok.Border.Strong, 0.35)
		p.puckBorderArm = tone.Mark.Mix(tone.OnFill, 0.40)
		p.puckGlyph = tone.Mark
		if variant == SlideDanger {
			p.puckGlyph = res(tok.Action.DangerText)
		} else if variant == SlideNeutral {
			p.puckGlyph = res(tok.Text.Primary)
		}
		p.puckGlyphArm = tone.OnFill
		p.halo = tone.Mark
		p.sheen = mix(tone.Mark, tok.Text.Primary, 0.35)
		p.shadow = tok.Shadow.Floating
	default: // Light
		baseWell := res(tok.Surface.Inset)
		if variant == SlideDanger {
			baseWell = baseWell.Mix(tone.Fill, 0.06)
		} else if variant == SlidePrimary {
			baseWell = baseWell.Mix(tone.Fill, 0.05)
		}
		p.trackTop = mix(baseWell, tok.Border.Base, 0.28)
		p.trackMid = baseWell
		p.trackBottom = mix(baseWell, tok.Surface.Overlay, 0.42)
		p.trackBorder = mix(tone.Border, tok.Border.Control, 0.35)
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
			p.restText = res(tok.Action.DangerText)
		} else {
			p.restText = res(tok.Text.Secondary)
		}
		p.puckTop = res(tok.Surface.Overlay)
		p.puckBottom = mix(tok.Surface.Raised, tok.Surface.Base, 0.30)
		p.puckArmedTop = tone.Fill
		p.puckArmedBot = tone.FillPressed
		p.puckBorder = mix(tok.Border.Control, tone.Border, 0.40)
		p.puckBorderArm = tone.FillPressed
		p.puckGlyph = tone.Fill
		if variant == SlideNeutral {
			p.puckGlyph = res(tok.Text.Primary)
		}
		p.puckGlyphArm = tone.OnFill
		p.halo = tone.Fill
		p.sheen = res(tok.Surface.Overlay)
		p.shadow = tok.Shadow.Card
	}

	if tok.Traits.SuppressShadows {
		p.shadow = theme.ShadowSpec{}
	}
	p.activeText = tone.OnFill
	// Keep the paired ink readable across the whole wake, including the crest.
	p.wakeStart = paintutil.FitInk(p.wakeStart, p.activeText, theme.ContrastNormalText, p.wakeMid)
	p.wakeCrest = paintutil.FitInk(p.wakeCrest, p.activeText, theme.ContrastNormalText, p.wakeMid)
	p.wakeMid = paintutil.FitInk(p.wakeMid, p.activeText, theme.ContrastNormalText, p.wakeStart)
	return p
}
