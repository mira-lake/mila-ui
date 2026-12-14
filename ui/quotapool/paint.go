package quotapool

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// semanticToneSpec resolves semantic tokens for a quota health tier:
// exception-based quiet Neutral tokens for healthy reserves (or WCAG-verified
// ToneFromSeed when a custom brand tint is supplied), reserving Warning amber
// and Danger coral for alert thresholds.
func semanticToneSpec(tok *theme.Tokens, tier metercore.HealthTier, custom s.Color) theme.Tone {
	switch tier {
	case metercore.HealthDanger:
		return tok.Status.Danger
	case metercore.HealthWarn:
		return tok.Status.Warning
	case metercore.HealthUnknown:
		return theme.Tone{
			Text:           tok.Disabled.Text,
			Mark:           tok.Disabled.Icon,
			Surface:        tok.Disabled.Surface,
			SurfaceHover:   tok.Disabled.Surface,
			SurfacePressed: tok.Disabled.Surface,
			Border:         tok.Disabled.Border,
			Fill:           tok.Disabled.Border,
			FillHover:      tok.Disabled.Icon,
			FillPressed:    tok.Disabled.Icon,
			OnFill:         tok.Disabled.Text,
		}
	default:
		if custom.A > 0 {
			return tok.ToneFromSeed(custom)
		}
		return tok.Status.Neutral
	}
}

func detailBarTone(tok *theme.Tokens, tier metercore.HealthTier, custom s.Color) s.Color {
	switch tier {
	case metercore.HealthUnknown:
		return tok.Disabled.Border
	case metercore.HealthDanger:
		return tok.Status.Danger.Mark
	case metercore.HealthWarn:
		return tok.Status.Warning.Mark
	default:
		// Let the capacity bar resolve symbolic colors against its painter.
		if custom.Themed() {
			return custom
		}
		if custom.A > 0 {
			return tok.ToneFromSeed(custom).Mark
		}
		return tok.Status.Neutral.Mark
	}
}

func refreshAccentTone(tok *theme.Tokens, custom s.Color) s.Color {
	if custom.A > 0 {
		return tok.ToneFromSeed(custom).Text
	}
	return tok.Action.Primary
}

type poolPaintParams struct {
	icon           *ui.SVG
	color          s.Color
	secondaryColor s.Color
	hasSecondary   bool
	active         bool
	variant        Variant
	primaryFrac    float32
	secondaryFrac  float32
	primaryTier    metercore.HealthTier
	secondaryTier  metercore.HealthTier
	wavePhase      float64
	waveEnergy     float32
	hovered        bool
	selected       bool
	hasCenterText  bool
}

type wavePaths struct {
	front, back, crest, ringArc ui.Path
	arcBuf                      [][2]float32
}

type poolColors struct {
	primary                                                               theme.Tone
	secondaryMark                                                         s.Color
	light, black                                                          bool
	borderHairline, borderBase, borderControl, borderStrong, borderSubtle s.Color
	disabledBorder, disabledIcon                                          s.Color
	surfaceCanvas, surfaceInset, surfaceRaised                            s.Color
	textMuted, textPrimary                                                s.Color
}

func paintPool(p *ui.Painter, r ui.Rect, params poolPaintParams, colors poolColors, paths *wavePaths) {
	hasCornerBadge := params.variant == VariantCornerBadge && params.icon != nil
	g := metercore.ComputePoolGeometry(toCoreRect(r), hasCornerBadge)
	if !g.Valid {
		return
	}
	innerRect := fromCoreRect(g.InnerRect)
	ringRect := fromCoreRect(g.RingRect)

	paintCycleRing(p, g, ringRect, params, colors, paths)
	hasWave := paintLiquidBasin(p, g, innerRect, params, colors, paths)
	paintPoolForeground(p, g, innerRect, params, colors, paths, hasWave)
}

func paintCycleRing(p *ui.Painter, g metercore.PoolGeometry, ringRect ui.Rect, params poolPaintParams, colors poolColors, paths *wavePaths) {
	priTone := colors.primary
	customSecondary := params.secondaryTier == metercore.HealthNormal && params.secondaryColor.A > 0

	trackColor := colors.borderSubtle
	if colors.black {
		trackColor = colors.borderHairline
	}

	ringFill := colors.secondaryMark
	if params.secondaryTier == metercore.HealthNormal && !customSecondary && (params.hovered || params.selected || params.active) {
		ringFill = colors.secondaryMark.Mix(colors.textPrimary, 0.38)
	}

	switch {
	case params.primaryTier == metercore.HealthUnknown && (!params.hasSecondary || params.secondaryTier == metercore.HealthUnknown):
		dashColor := colors.borderBase
		if params.hovered || params.selected {
			dashColor = colors.borderStrong
		}
		start, end := -math.Pi/2, 1.5*math.Pi
		if g.HasCornerBadge {
			start, end = g.ArcStart, g.ArcStart+g.ArcSpan
		}
		strokeArc(p, paths, g.CX, g.CY, g.RingR, max(1.2, g.RingStroke*0.72), start, end, dashColor, true)
	case params.hasSecondary:
		if g.HasCornerBadge {
			strokeArc(p, paths, g.CX, g.CY, g.RingR, g.RingStroke, g.ArcStart, g.ArcStart+g.ArcSpan, trackColor, false)
		} else {
			p.Border(ringRect, trackColor, g.RingStroke, (g.Side-1)/2)
		}
		spec := metercore.ResolveSecondaryArc(g.ArcStart, g.ArcSpan, params.secondaryFrac, params.secondaryTier, g.HasCornerBadge)
		switch spec.Kind {
		case metercore.SecondaryArcDashedUnknown:
			strokeArc(p, paths, g.CX, g.CY, g.RingR, max(1.2, g.RingStroke*0.76), spec.StartAngle, spec.EndAngle, colors.disabledBorder, true)
		case metercore.SecondaryArcFullCircle:
			p.Border(ringRect, ringFill, g.RingStroke, (g.Side-1)/2)
		case metercore.SecondaryArcPartial:
			strokeArc(p, paths, g.CX, g.CY, g.RingR, g.RingStroke, spec.StartAngle, spec.EndAngle, ringFill, false)
		case metercore.SecondaryArcDepletedDanger:
			strokeArc(p, paths, g.CX, g.CY, g.RingR, g.RingStroke, spec.StartAngle, spec.EndAngle, colors.secondaryMark, false)
		}
	default:
		rimStroke := max(float32(1.1), g.RingStroke*0.60)
		rimColor := trackColor
		if params.selected || params.hovered || (params.active && params.primaryTier == metercore.HealthNormal) {
			rimColor = colors.borderControl
		}
		if params.primaryTier == metercore.HealthDanger && params.primaryFrac <= 0.004 {
			rimColor = priTone.Mark
		}
		if g.HasCornerBadge {
			strokeArc(p, paths, g.CX, g.CY, g.RingR, rimStroke, g.ArcStart, g.ArcStart+g.ArcSpan, rimColor, false)
		} else {
			p.Border(ringRect, rimColor, rimStroke, (g.Side-1)/2)
		}
	}
}

func paintLiquidBasin(p *ui.Painter, g metercore.PoolGeometry, innerRect ui.Rect, params poolPaintParams, colors poolColors, paths *wavePaths) bool {
	priTone := colors.primary
	customPrimary := params.primaryTier == metercore.HealthNormal && params.color.A > 0

	basinBg := colors.surfaceInset
	if params.selected {
		basinBg = priTone.Surface
	}
	p.Fill(innerRect, basinBg, g.InnerR)

	frontWave, backWave, crest := &paths.front, &paths.back, &paths.crest
	frontWave.Reset()
	backWave.Reset()
	crest.Reset()
	if params.primaryTier != metercore.HealthUnknown && params.primaryFrac > 0.001 {
		visualFrac, partial := metercore.VisualLiquidFraction(params.primaryFrac)
		dynAmp := metercore.WaveAmplitude(g.InnerR, visualFrac, params.waveEnergy)

		if partial {
			var samples [metercore.WaveSampleCount][2]float32
			metercore.SampleWave(&samples, g.InnerRect, visualFrac, params.wavePhase+2.15, dynAmp*0.80)
			traceWave(backWave, &samples)
			closeWave(backWave, g.InnerRect)
			metercore.SampleWave(&samples, g.InnerRect, visualFrac, params.wavePhase, dynAmp)
			traceWave(frontWave, &samples)
			closeWave(frontWave, g.InnerRect)
			traceWave(crest, &samples)
		} else {
			frontWave.Circle(g.CX, g.CY, g.InnerR+1)
		}

		isAlert := params.primaryTier == metercore.HealthWarn || params.primaryTier == metercore.HealthDanger
		backColor := priTone.Surface
		topColor := priTone.SurfaceHover
		botColor := priTone.Border
		crestColor := priTone.Border
		if isAlert || customPrimary {
			topColor = priTone.SurfacePressed
			botColor = priTone.Border.Mix(priTone.Mark, 0.35)
			crestColor = priTone.Mark
			if params.hasCenterText {
				topColor = priTone.SurfaceHover
				botColor = priTone.Border
			}
		} else if colors.light && params.variant == VariantSubmergedLogo {
			backColor = priTone.SurfacePressed.Mix(colors.borderControl, 0.25)
			topColor = priTone.SurfacePressed.Mix(colors.borderControl, 0.42)
			botColor = colors.borderControl.Mix(priTone.Mark, 0.28)
			crestColor = colors.borderStrong.Mix(priTone.Mark, 0.35)
		} else if params.hasCenterText {
			topColor = priTone.Surface
			botColor = priTone.SurfacePressed
		}
		if params.hovered || params.selected {
			if colors.light && !isAlert && !customPrimary && params.variant == VariantSubmergedLogo {
				topColor = priTone.SurfacePressed.Mix(colors.borderStrong, 0.48)
				botColor = colors.borderStrong.Mix(priTone.Mark, 0.36)
				crestColor = priTone.Mark
			} else {
				topColor = priTone.SurfacePressed
				botColor = priTone.Border.Mix(priTone.Mark, 0.25)
				crestColor = priTone.Mark
			}
		}

		stops := [2]ui.GradientStop{
			{At: 0, Color: topColor},
			{At: 1, Color: botColor},
		}
		waterGrad := ui.LinearGradient{Angle: 180, Stops: stops[:]}
		crestStroke := g.CrestStroke
		if colors.light && !isAlert && !customPrimary && params.variant == VariantSubmergedLogo {
			crestStroke = max(1.0, crestStroke)
		}
		p.Clip(innerRect, g.InnerR, func() {
			if partial {
				p.FillPath(backWave, backColor)
			}
			p.FillPathGradient(frontWave, waterGrad)
			if partial {
				p.StrokePath(crest, crestStroke, crestColor)
			}
		})
		return true
	}
	if params.primaryTier == metercore.HealthDanger && params.primaryFrac <= 0.001 {
		p.Clip(innerRect, g.InnerR, func() {
			p.Fill(ui.Rect{X: innerRect.X, Y: innerRect.Y + innerRect.H - g.DepletedBarH, W: innerRect.W, H: g.DepletedBarH}, priTone.Mark, 0)
		})
		p.Border(innerRect, priTone.Border, 0.9, g.InnerR)
	}
	return false
}

func paintPoolForeground(p *ui.Painter, g metercore.PoolGeometry, innerRect ui.Rect, params poolPaintParams, colors poolColors, paths *wavePaths, hasWave bool) {
	priTone := colors.primary
	if params.variant == VariantSubmergedLogo && params.icon != nil {
		iconRect := fromCoreRect(g.LogoIconRect)
		aboveColor := colors.disabledIcon
		if params.primaryTier == metercore.HealthDanger && params.primaryFrac <= 0.001 {
			aboveColor = priTone.Text
		} else if params.hovered || params.selected {
			aboveColor = colors.textMuted
		}
		belowColor := colors.textPrimary

		p.Clip(innerRect, g.InnerR, func() {
			p.Icon(params.icon, iconRect, aboveColor)
			if hasWave {
				p.ClipPath(&paths.front, func() {
					p.Icon(params.icon, iconRect, belowColor)
				})
			}
		})
	}

	if g.HasCornerBadge {
		p.Fill(fromCoreRect(g.BadgeHaloRect), colors.surfaceCanvas, g.BadgeHaloR)
		badgeRect := fromCoreRect(g.BadgeRect)
		p.Fill(badgeRect, colors.surfaceRaised, g.BadgeR)
		p.Border(badgeRect, colors.borderBase, 0.85, g.BadgeR)
		p.Icon(params.icon, fromCoreRect(g.BadgeIconRect), colors.textPrimary)
	}
}

func traceWave(path *ui.Path, samples *[metercore.WaveSampleCount][2]float32) {
	path.MoveTo(samples[0][0], samples[0][1])
	for _, point := range samples[1:] {
		path.LineTo(point[0], point[1])
	}
}

func closeWave(path *ui.Path, box metercore.Rect) {
	br, bl := metercore.WaveClosePoints(box)
	path.LineTo(br[0], br[1]).LineTo(bl[0], bl[1]).Close()
}

func strokeArc(p *ui.Painter, paths *wavePaths, cx, cy, radius, stroke float32, startAngle, endAngle float64, color s.Color, dashed bool) {
	paths.arcBuf = metercore.SampleArc(paths.arcBuf, cx, cy, radius, startAngle, endAngle, dashed)
	if len(paths.arcBuf) == 0 {
		return
	}
	path := &paths.ringArc
	path.Reset()
	path.Cap(ui.RoundCap)
	if dashed {
		path.Dash(0, stroke*1.9, stroke*2.4)
	}
	path.MoveTo(paths.arcBuf[0][0], paths.arcBuf[0][1])
	for _, pt := range paths.arcBuf[1:] {
		path.LineTo(pt[0], pt[1])
	}
	p.StrokePath(path, stroke, color)
}
