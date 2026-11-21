package quotapool

import (
	"fmt"
	"math"
	"strings"

	"github.com/egoist/mygo/ui"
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
	if unknown || !isFinite(remaining) {
		return 0, healthUnknown
	}
	v := clampPercent(remaining)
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
			return theme.ToneFromSeed(custom, tok.Mode, tok.HighContrast)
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
			return theme.ToneFromSeed(custom, tok.Mode, tok.HighContrast).Mark
		}
		return tok.Status.Neutral.Mark
	}
}

func refreshAccentTone(tok theme.Tokens, custom ui.Color) ui.Color {
	if custom.A > 0 {
		return theme.ToneFromSeed(custom, tok.Mode, tok.HighContrast).Text
	}
	return tok.Action.Primary
}

type poolPaintParams struct {
	pool          Pool
	variant       Variant
	primaryFrac   float32
	secondaryFrac float32
	primaryTier   healthTier
	secondaryTier healthTier
	wavePhase     float64
	waveEnergy    float32
	hovered       bool
	selected      bool
	hasCenterText bool
}

func paintPool(p *ui.Painter, r ui.Rect, params poolPaintParams) {
	t := p.Theme()
	tok := theme.TokensFor(t)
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

	priTone := semanticToneSpec(tok, params.primaryTier, params.pool.Color)
	secTone := semanticToneSpec(tok, params.secondaryTier, params.pool.SecondaryColor)
	customPrimary := params.primaryTier == healthNormal && params.pool.Color.A > 0
	customSecondary := params.secondaryTier == healthNormal && params.pool.SecondaryColor.A > 0

	// Corner badge geometry (VariantCornerBadge) reserves an explicit arc gap
	// around -45 deg so the secondary cycle ring stays 100% readable from 0..100%.
	var badgeCX, badgeCY, badgeR float32
	hasCornerBadge := params.variant == VariantCornerBadge && params.pool.Icon != nil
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
	trackColor := tok.Border.Subtle
	if params.selected || params.hovered {
		trackColor = tok.Border.Control
	}

	ringFill := secTone.Border
	switch {
	case params.secondaryTier == healthWarn || params.secondaryTier == healthDanger:
		ringFill = secTone.Mark
	case customSecondary:
		ringFill = secTone.Mark
	case params.hovered || params.selected || (params.pool.Active && !params.pool.Disabled):
		ringFill = secTone.Mark
	}

	switch {
	case params.primaryTier == healthUnknown && (!params.pool.HasSecondary || params.secondaryTier == healthUnknown):
		// Unknown / sync-error state: delicate fine dashed outer ring.
		dashColor := tok.Border.Base
		if params.hovered || params.selected {
			dashColor = tok.Border.Strong
		}
		if hasCornerBadge {
			paintDashedArc(p, cx, cy, ringR, max(1.2, ringStroke*0.72), arcStart, arcStart+arcSpan, dashColor)
		} else {
			paintDashedArc(p, cx, cy, ringR, max(1.2, ringStroke*0.72), -math.Pi/2, 1.5*math.Pi, dashColor)
		}
	case params.pool.HasSecondary:
		if hasCornerBadge {
			paintArc(p, cx, cy, ringR, ringStroke, arcStart, arcStart+arcSpan, trackColor)
			if params.secondaryTier == healthUnknown {
				paintDashedArc(p, cx, cy, ringR, max(1.2, ringStroke*0.76), arcStart, arcStart+arcSpan, tok.Disabled.Border)
			} else if params.secondaryFrac > 0.004 {
				end := arcStart + arcSpan*float64(min(1, max(0, params.secondaryFrac)))
				paintArc(p, cx, cy, ringR, ringStroke, arcStart, end, ringFill)
			} else if params.secondaryTier == healthDanger {
				paintArc(p, cx, cy, ringR, ringStroke, arcStart, arcStart+0.24, secTone.Mark)
			}
		} else {
			p.Stroke(ringRect, trackColor, (side-1)/2, ringStroke)
			if params.secondaryTier == healthUnknown {
				paintDashedArc(p, cx, cy, ringR, max(1.2, ringStroke*0.76), -math.Pi/2, 1.5*math.Pi, tok.Disabled.Border)
			} else if params.secondaryFrac >= 0.996 {
				p.Stroke(ringRect, ringFill, (side-1)/2, ringStroke)
			} else if params.secondaryFrac > 0.004 {
				end := arcStart + arcSpan*float64(min(1, max(0, params.secondaryFrac)))
				paintArc(p, cx, cy, ringR, ringStroke, arcStart, end, ringFill)
			} else if params.secondaryTier == healthDanger {
				paintArc(p, cx, cy, ringR, ringStroke, arcStart, arcStart+0.26, secTone.Mark)
			}
		}
	default:
		// Single-pool subscription: uniform outer diameter with a quiet hairline rim.
		rimStroke := max(float32(1.1), ringStroke*0.60)
		rimColor := trackColor
		if params.pool.Active && !params.pool.Disabled && params.primaryTier == healthNormal {
			rimColor = tok.Border.Control
		}
		if params.primaryTier == healthDanger && params.primaryFrac <= 0.004 {
			rimColor = priTone.Mark
		}
		if hasCornerBadge {
			paintArc(p, cx, cy, ringR, rimStroke, arcStart, arcStart+arcSpan, rimColor)
		} else {
			p.Stroke(ringRect, rimColor, (side-1)/2, rimStroke)
		}
	}

	// 2. Recessed smoked-glass interior basin + translucent liquid water layers.
	basinBg := tok.Surface.Inset
	if params.selected {
		basinBg = priTone.Surface
	}
	p.Fill(innerRect, basinBg, innerR)

	frontWave := (*ui.Path)(nil)
	if params.primaryTier != healthUnknown && params.primaryFrac > 0.001 {
		visualFrac := params.primaryFrac
		// Keep tiny non-zero reserves visibly distinct from known 0%.
		if visualFrac < 0.09 {
			visualFrac = 0.09
		}
		envelope := float32(math.Sin(math.Pi * float64(min(1, max(0, visualFrac)))))
		baseAmp := clampFloat32(innerR*0.095, 0.9, 2.8) * envelope
		dynAmp := baseAmp * (0.65 + 0.55*params.waveEnergy)

		var backWave *ui.Path
		if visualFrac < 0.985 {
			backWave = buildWavePath(innerRect, visualFrac, params.wavePhase+2.15, dynAmp*0.80)
			frontWave = buildWavePath(innerRect, visualFrac, params.wavePhase, dynAmp)
		} else {
			frontWave = new(ui.Path).Circle(cx, cy, innerR+1)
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
		} else if params.hasCenterText {
			topColor = priTone.Surface
			botColor = priTone.SurfacePressed
		}
		if params.hovered || params.selected {
			topColor = priTone.SurfacePressed
			botColor = priTone.Border.Mix(priTone.Mark, 0.25)
			crestColor = priTone.Mark
		}

		waterGrad := ui.LinearGradient{
			Angle: 180,
			Stops: []ui.GradientStop{
				{At: 0, Color: topColor},
				{At: 1, Color: botColor},
			},
		}

		p.Clip(innerRect, innerR, func() {
			if backWave != nil {
				p.FillPath(backWave, backColor)
			}
			p.FillPathGradient(frontWave, waterGrad)
			if visualFrac < 0.985 {
				crest := buildWaveCrest(innerRect, visualFrac, params.wavePhase, dynAmp)
				p.StrokePath(crest, clampFloat32(side*0.022, 0.75, 1.25), crestColor)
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
	if params.variant == VariantSubmergedLogo && params.pool.Icon != nil {
		iconSide := clampFloat32(innerR*1.12, 11, 36)
		iconRect := ui.Rect{
			X: cx - iconSide/2,
			Y: cy - iconSide/2,
			W: iconSide,
			H: iconSide,
		}
		aboveColor := tok.Disabled.Icon
		if params.primaryTier == healthDanger && params.primaryFrac <= 0.001 {
			aboveColor = priTone.Text
		} else if params.hovered || params.selected {
			aboveColor = tok.Text.Muted
		}

		belowColor := tok.Text.Primary

		p.Clip(innerRect, innerR, func() {
			p.Icon(params.pool.Icon, iconRect, aboveColor)
			if frontWave != nil {
				p.ClipPath(frontWave, func() {
					p.Icon(params.pool.Icon, iconRect, belowColor)
				})
			}
		})
	}

	// 4. Variant A: upper-right provider corner badge sitting inside the reserved arc gap.
	if hasCornerBadge {
		isoStroke := clampFloat32(side*0.042, 1.2, 2.2)
		badgeRect := ui.Rect{X: badgeCX - badgeR, Y: badgeCY - badgeR, W: badgeR * 2, H: badgeR * 2}
		haloR := badgeR + isoStroke
		p.Fill(ui.Rect{X: badgeCX - haloR, Y: badgeCY - haloR, W: haloR * 2, H: haloR * 2}, tok.Surface.Canvas, haloR)
		p.Fill(badgeRect, tok.Surface.Raised, badgeR)
		p.Stroke(badgeRect, tok.Border.Base, badgeR, 0.85)

		iconSide := badgeR * 1.24
		iconRect := ui.Rect{
			X: badgeCX - iconSide/2,
			Y: badgeCY - iconSide/2,
			W: iconSide,
			H: iconSide,
		}
		p.Icon(params.pool.Icon, iconRect, tok.Text.Primary)
	}
}

func formatCenterPercent(pool Pool, size float32) string {
	val, tier := classifyHealth(pool.Primary, pool.PrimaryUnknown, pool.WarnAt, pool.DangerAt)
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

func buildWavePath(box ui.Rect, frac float32, phase float64, amp float32) *ui.Path {
	const samples = 28
	path := new(ui.Path)
	waterY := box.Y + box.H*(1-frac)
	left := box.X - 2
	width := box.W + 4
	bottom := box.Y + box.H + 2

	for i := 0; i <= samples; i++ {
		u := float64(i) / float64(samples)
		x := left + width*float32(u)
		wave := math.Sin(u*2*math.Pi+phase)*0.78 + math.Sin(u*4*math.Pi-phase*0.7+0.6)*0.22
		y := waterY + amp*float32(wave)
		if i == 0 {
			path.MoveTo(x, y)
		} else {
			path.LineTo(x, y)
		}
	}
	path.LineTo(left+width, bottom)
	path.LineTo(left, bottom)
	path.Close()
	return path
}

func buildWaveCrest(box ui.Rect, frac float32, phase float64, amp float32) *ui.Path {
	const samples = 28
	path := new(ui.Path)
	waterY := box.Y + box.H*(1-frac)
	left := box.X - 2
	width := box.W + 4

	for i := 0; i <= samples; i++ {
		u := float64(i) / float64(samples)
		x := left + width*float32(u)
		wave := math.Sin(u*2*math.Pi+phase)*0.78 + math.Sin(u*4*math.Pi-phase*0.7+0.6)*0.22
		y := waterY + amp*float32(wave)
		if i == 0 {
			path.MoveTo(x, y)
		} else {
			path.LineTo(x, y)
		}
	}
	return path
}

func paintArc(p *ui.Painter, cx, cy, radius, stroke float32, startAngle, endAngle float64, color ui.Color) {
	span := endAngle - startAngle
	if span <= 0 {
		return
	}
	steps := max(6, int(math.Ceil(span/(2*math.Pi)*96)))
	path := new(ui.Path).Cap(ui.RoundCap)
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
	p.StrokePath(path, stroke, color)
}

func paintDashedArc(p *ui.Painter, cx, cy, radius, stroke float32, startAngle, endAngle float64, color ui.Color) {
	span := endAngle - startAngle
	if span <= 0 {
		return
	}
	steps := max(8, int(math.Ceil(span/(2*math.Pi)*96)))
	path := new(ui.Path).Cap(ui.RoundCap).Dash(0, stroke*1.9, stroke*2.4)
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
	p.StrokePath(path, stroke, color)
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
