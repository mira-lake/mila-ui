package quotapool

import (
	"fmt"
	"math"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type healthTier uint8

const (
	healthNormal healthTier = iota
	healthWarn
	healthDanger
	healthUnknown
)

func classifyHealth(remaining float64, unknown bool, warnAt, dangerAt float64) (float64, healthTier) {
	if unknown || !uimath.IsFinite(remaining) {
		return 0, healthUnknown
	}
	v := uimath.ClampPercent(remaining)
	warn, danger := resolveThresholds(warnAt, dangerAt)
	switch {
	case v <= danger:
		return v, healthDanger
	case v <= warn:
		return v, healthWarn
	default:
		return v, healthNormal
	}
}

// semanticToneSpec resolves V3 semantic tokens for a quota health tier:
// exception-based quiet Neutral tokens for healthy reserves (or WCAG-verified
// ToneFromSeed when a custom brand tint is supplied), reserving Warning amber
// and Danger coral for alert thresholds.
func semanticToneSpec(tok theme.Tokens, tier healthTier, custom ui.Color) theme.Tone {
	switch tier {
	case healthDanger:
		return tok.Status.Danger
	case healthWarn:
		return tok.Status.Warning
	case healthUnknown:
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

func detailBarTone(tok theme.Tokens, tier healthTier, custom ui.Color) ui.Color {
	switch tier {
	case healthUnknown:
		return tok.Disabled.Border
	case healthDanger:
		return tok.Status.Danger.Mark
	case healthWarn:
		return tok.Status.Warning.Mark
	default:
		if custom.A > 0 {
			return tok.ToneFromSeed(custom).Mark
		}
		return tok.Status.Neutral.Mark
	}
}

func refreshAccentTone(tok theme.Tokens, custom ui.Color) ui.Color {
	if custom.A > 0 {
		return tok.ToneFromSeed(custom).Text
	}
	return tok.Action.Primary
}

type poolPaintParams struct {
	icon           *ui.SVG
	color          ui.Color
	secondaryColor ui.Color
	hasSecondary   bool
	active         bool
	variant        Variant
	primaryFrac    float32
	secondaryFrac  float32
	primaryTier    healthTier
	secondaryTier  healthTier
	wavePhase      float64
	waveEnergy     float32
	hovered        bool
	selected       bool
	hasCenterText  bool
}

type wavePaths struct{ front, back, crest ui.Path }

type poolColors struct {
	primary                                                               theme.Tone
	secondaryMark                                                         ui.Color
	light, black                                                          bool
	borderHairline, borderBase, borderControl, borderStrong, borderSubtle ui.Color
	disabledBorder, disabledIcon                                          ui.Color
	surfaceCanvas, surfaceInset, surfaceRaised                            ui.Color
	textMuted, textPrimary                                                ui.Color
}

func paintPool(p *ui.Painter, r ui.Rect, params poolPaintParams, colors poolColors, paths *wavePaths) {
	side := min(r.W, r.H)
	if side < 16 {
		return
	}
	cx := r.X + r.W/2
	cy := r.Y + r.H/2
	half := side / 2

	// Sleek, instrument-weight outer ring with clean air before the inner basin.
	ringStroke := clampFloat32(side*0.052, 1.5, 3.0)
	ringR := half - ringStroke/2 - 0.5
	if ringR <= 4 {
		return
	}
	innerGap := clampFloat32(side*0.058, 1.8, 3.4)
	innerR := ringR - ringStroke/2 - innerGap
	if innerR <= 3 {
		return
	}
	innerRect := ui.Rect{X: cx - innerR, Y: cy - innerR, W: innerR * 2, H: innerR * 2}
	ringRect := ui.Rect{X: cx - half + 0.5, Y: cy - half + 0.5, W: side - 1, H: side - 1}

	priTone := colors.primary
	customPrimary := params.primaryTier == healthNormal && params.color.A > 0
	customSecondary := params.secondaryTier == healthNormal && params.secondaryColor.A > 0

	// Corner badge geometry (VariantCornerBadge) reserves an explicit arc gap
	// around -45 deg so the secondary cycle ring stays 100% readable from 0..100%.
	var badgeCX, badgeCY, badgeR float32
	hasCornerBadge := params.variant == VariantCornerBadge && params.icon != nil
	arcStart := -math.Pi / 2
	arcSpan := 2 * math.Pi

	if hasCornerBadge {
		badgeR = clampFloat32(side*0.215, 5.8, 17.5)
		maxDist := (half - badgeR - 0.35) / float32(math.Sqrt2*0.5)
		dist := min(ringR*0.92, maxDist)
		badgeCX = cx + dist*float32(math.Cos(-math.Pi/4))
		badgeCY = cy + dist*float32(math.Sin(-math.Pi/4))

		clearance := float64(badgeR + ringStroke*0.5 + clampFloat32(side*0.05, 1.6, 3.2))
		gapHalf := math.Asin(min(0.82, clearance/max(1.0, float64(ringR))))
		gapHalf = max(0.56, min(0.84, gapHalf))
		arcStart = -math.Pi/4 + gapHalf
		arcSpan = 2*math.Pi - 2*gapHalf
	}

	// 1. Outer cycle ring (or quiet hairline rim for single-pool subscriptions).
	// Keep the empty cycle track recessed so the filled secondary arc stays
	// immediately legible even on resting, inactive indicators across all modes.
	trackColor := colors.borderSubtle
	if colors.black {
		trackColor = colors.borderHairline
	}

	ringFill := colors.secondaryMark
	if params.secondaryTier == healthNormal && !customSecondary && (params.hovered || params.selected || params.active) {
		ringFill = colors.secondaryMark.Mix(colors.textPrimary, 0.38)
	}

	switch {
	case params.primaryTier == healthUnknown && (!params.hasSecondary || params.secondaryTier == healthUnknown):
		// Unknown / sync-error state: delicate fine dashed outer ring.
		dashColor := colors.borderBase
		if params.hovered || params.selected {
			dashColor = colors.borderStrong
		}
		if hasCornerBadge {
			strokeArc(p, cx, cy, ringR, max(1.2, ringStroke*0.72), arcStart, arcStart+arcSpan, dashColor, true)
		} else {
			strokeArc(p, cx, cy, ringR, max(1.2, ringStroke*0.72), -math.Pi/2, 1.5*math.Pi, dashColor, true)
		}
	case params.hasSecondary:
		if hasCornerBadge {
			strokeArc(p, cx, cy, ringR, ringStroke, arcStart, arcStart+arcSpan, trackColor, false)
			if params.secondaryTier == healthUnknown {
				strokeArc(p, cx, cy, ringR, max(1.2, ringStroke*0.76), arcStart, arcStart+arcSpan, colors.disabledBorder, true)
			} else if params.secondaryFrac > 0.004 {
				end := arcStart + arcSpan*float64(min(1, max(0, params.secondaryFrac)))
				strokeArc(p, cx, cy, ringR, ringStroke, arcStart, end, ringFill, false)
			} else if params.secondaryTier == healthDanger {
				strokeArc(p, cx, cy, ringR, ringStroke, arcStart, arcStart+0.24, colors.secondaryMark, false)
			}
		} else {
			p.Stroke(ringRect, trackColor, (side-1)/2, ringStroke)
			if params.secondaryTier == healthUnknown {
				strokeArc(p, cx, cy, ringR, max(1.2, ringStroke*0.76), -math.Pi/2, 1.5*math.Pi, colors.disabledBorder, true)
			} else if params.secondaryFrac >= 0.996 {
				p.Stroke(ringRect, ringFill, (side-1)/2, ringStroke)
			} else if params.secondaryFrac > 0.004 {
				end := arcStart + arcSpan*float64(min(1, max(0, params.secondaryFrac)))
				strokeArc(p, cx, cy, ringR, ringStroke, arcStart, end, ringFill, false)
			} else if params.secondaryTier == healthDanger {
				strokeArc(p, cx, cy, ringR, ringStroke, arcStart, arcStart+0.26, colors.secondaryMark, false)
			}
		}
	default:
		// Single-pool subscription: uniform outer diameter with a quiet hairline rim.
		rimStroke := max(float32(1.1), ringStroke*0.60)
		rimColor := trackColor
		if params.selected || params.hovered || (params.active && params.primaryTier == healthNormal) {
			rimColor = colors.borderControl
		}
		if params.primaryTier == healthDanger && params.primaryFrac <= 0.004 {
			rimColor = priTone.Mark
		}
		if hasCornerBadge {
			strokeArc(p, cx, cy, ringR, rimStroke, arcStart, arcStart+arcSpan, rimColor, false)
		} else {
			p.Stroke(ringRect, rimColor, (side-1)/2, rimStroke)
		}
	}

	// 2. Recessed smoked-glass interior basin + translucent liquid water layers.
	basinBg := colors.surfaceInset
	if params.selected {
		basinBg = priTone.Surface
	}
	p.Fill(innerRect, basinBg, innerR)

	frontWave, backWave, crest := &paths.front, &paths.back, &paths.crest
	frontWave.Reset()
	backWave.Reset()
	crest.Reset()
	hasWave := false
	if params.primaryTier != healthUnknown && params.primaryFrac > 0.001 {
		visualFrac := params.primaryFrac
		// Keep tiny non-zero reserves visibly distinct from known 0%.
		if visualFrac < 0.09 {
			visualFrac = 0.09
		}
		envelope := float32(math.Sin(math.Pi * float64(min(1, max(0, visualFrac)))))
		baseAmp := clampFloat32(innerR*0.095, 0.9, 2.8) * envelope
		dynAmp := baseAmp * (0.65 + 0.55*params.waveEnergy)

		partial := visualFrac < 0.985
		hasWave = true
		if partial {
			var samples [29][2]float32
			sampleWave(&samples, innerRect, visualFrac, params.wavePhase+2.15, dynAmp*0.80)
			traceWave(backWave, &samples)
			closeWave(backWave, innerRect)
			sampleWave(&samples, innerRect, visualFrac, params.wavePhase, dynAmp)
			traceWave(frontWave, &samples)
			closeWave(frontWave, innerRect)
			traceWave(crest, &samples)
		} else {
			frontWave.Circle(cx, cy, innerR+1)
		}

		// Translucent smoked-glass liquid fill driven entirely by V3 Tone roles:
		// calm Neutral mist when healthy, calibrated Warning/Danger glass on alerts.
		isAlert := params.primaryTier == healthWarn || params.primaryTier == healthDanger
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
			// Light warm paper basins need slightly deeper neutral liquid shades
			// and a delicate meniscus rule so 64%–100% levels read clearly at a glance.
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
		crestStroke := clampFloat32(side*0.022, 0.75, 1.25)
		if colors.light && !isAlert && !customPrimary && params.variant == VariantSubmergedLogo {
			crestStroke = max(1.0, crestStroke)
		}
		p.Clip(innerRect, innerR, func() {
			if partial {
				p.FillPath(backWave, backColor)
			}
			p.FillPathGradient(frontWave, waterGrad)
			if partial {
				p.StrokePath(crest, crestStroke, crestColor)
			}
		})
	} else if params.primaryTier == healthDanger && params.primaryFrac <= 0.001 {
		// Known 0% depleted pool: subtle bottom alert meniscus + delicate rim.
		p.Clip(innerRect, innerR, func() {
			barH := clampFloat32(innerR*0.18, 2.0, 3.8)
			p.Fill(ui.Rect{X: innerRect.X, Y: innerRect.Y + innerRect.H - barH, W: innerRect.W, H: barH}, priTone.Mark, 0)
		})
		p.Stroke(innerRect, priTone.Border, innerR, 0.9)
	}

	// 3. Variant B: centered brand mark with crisp wet/dry dual-tone cut along the wave.
	if params.variant == VariantSubmergedLogo && params.icon != nil {
		iconSide := clampFloat32(innerR*1.12, 11, 36)
		iconRect := ui.Rect{
			X: cx - iconSide/2,
			Y: cy - iconSide/2,
			W: iconSide,
			H: iconSide,
		}
		aboveColor := colors.disabledIcon
		if params.primaryTier == healthDanger && params.primaryFrac <= 0.001 {
			aboveColor = priTone.Text
		} else if params.hovered || params.selected {
			aboveColor = colors.textMuted
		}

		belowColor := colors.textPrimary

		p.Clip(innerRect, innerR, func() {
			p.Icon(params.icon, iconRect, aboveColor)
			if hasWave {
				p.ClipPath(frontWave, func() {
					p.Icon(params.icon, iconRect, belowColor)
				})
			}
		})
	}

	// 4. Variant A: upper-right provider corner badge sitting inside the reserved arc gap.
	if hasCornerBadge {
		isoStroke := clampFloat32(side*0.042, 1.2, 2.2)
		badgeRect := ui.Rect{X: badgeCX - badgeR, Y: badgeCY - badgeR, W: badgeR * 2, H: badgeR * 2}
		haloR := badgeR + isoStroke
		p.Fill(ui.Rect{X: badgeCX - haloR, Y: badgeCY - haloR, W: haloR * 2, H: haloR * 2}, colors.surfaceCanvas, haloR)
		p.Fill(badgeRect, colors.surfaceRaised, badgeR)
		p.Stroke(badgeRect, colors.borderBase, badgeR, 0.85)

		iconSide := badgeR * 1.24
		iconRect := ui.Rect{
			X: badgeCX - iconSide/2,
			Y: badgeCY - iconSide/2,
			W: iconSide,
			H: iconSide,
		}
		p.Icon(params.icon, iconRect, colors.textPrimary)
	}
}

func formatCenterPercent(val float64, tier healthTier, size float32) string {
	if tier == healthUnknown {
		return "—"
	}
	pct := int(math.Round(val))
	if pct >= 100 && size <= 44 {
		return "100"
	}
	return fmt.Sprintf("%d%%", pct)
}

func shortBadgeText(badge string) string {
	s := strings.TrimSpace(badge)
	if s == "" {
		return ""
	}
	runes := []rune(s)
	if len(runes) > 2 {
		return string(runes[:2])
	}
	return s
}

func sampleWave(samples *[29][2]float32, box ui.Rect, frac float32, phase float64, amp float32) {
	waterY := box.Y + box.H*(1-frac)
	left, width := box.X-2, box.W+4
	for i := range samples {
		u := float64(i) / float64(len(samples)-1)
		x := left + width*float32(u)
		wave := math.Sin(u*2*math.Pi+phase)*0.78 + math.Sin(u*4*math.Pi-phase*0.7+0.6)*0.22
		samples[i] = [2]float32{x, waterY + amp*float32(wave)}
	}
}

func traceWave(path *ui.Path, samples *[29][2]float32) {
	path.MoveTo(samples[0][0], samples[0][1])
	for _, point := range samples[1:] {
		path.LineTo(point[0], point[1])
	}
}

func closeWave(path *ui.Path, box ui.Rect) {
	left, width, bottom := box.X-2, box.W+4, box.Y+box.H+2
	path.LineTo(left+width, bottom).LineTo(left, bottom).Close()
}

func strokeArc(p *ui.Painter, cx, cy, radius, stroke float32, startAngle, endAngle float64, color ui.Color, dashed bool) {
	span := endAngle - startAngle
	if span <= 0 {
		return
	}
	var path ui.Path
	path.Cap(ui.RoundCap)
	minSteps := 6
	if dashed {
		minSteps = 8
		path.Dash(0, stroke*1.9, stroke*2.4)
	}
	steps := max(minSteps, int(math.Ceil(span/(2*math.Pi)*96)))
	for i := 0; i <= steps; i++ {
		angle := startAngle + span*float64(i)/float64(steps)
		x := cx + radius*float32(math.Cos(angle))
		y := cy + radius*float32(math.Sin(angle))
		if i == 0 {
			path.MoveTo(x, y)
		} else {
			path.LineTo(x, y)
		}
	}
	p.StrokePath(&path, stroke, color)
}

func clampFloat32(v, lo, hi float32) float32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
