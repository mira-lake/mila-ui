package actioncluster

import (
	"math"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/clustercore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const actionClusterPulsePeriod = motion.ShimmerPeriodDefault

var pathPool = sync.Pool{
	New: func() any { return new(ui.Path) },
}

type triggerPalette struct {
	hoverFill, pressedFill, ink, disabledInk s.Color
}

type clusterPalette struct {
	triggerPalette
	statusSuccess, statusInfo, statusWarning, statusDanger s.Color
	surface                                                s.Color
	border                                                 s.Color
	borderW                                                float32
	activeFill                                             s.Color
	activeEdge                                             s.Color
	activeInk                                              s.Color
	dangerHover                                            s.Color
	dangerEdge                                             s.Color
	dangerInk                                              s.Color
	badgeBg                                                s.Color
	badgeBorder                                            s.Color
	badgeText                                              s.Color
	suppressShadows                                        bool
}

func resolvePalette(tok *theme.Tokens, highContrast bool) clusterPalette {
	flatSurface := tok.Traits.FlatRestingSurfaces
	strokeElevation := tok.Traits.StrokeElevation
	surface := tok.Surface.Overlay
	border := tok.Border.Floating
	borderW := theme.BorderWidthBase
	if flatSurface {
		surface = tok.Surface.Canvas
	}
	if strokeElevation {
		border = tok.Border.Control
	} else if tok.HighContrast || highContrast {
		border = tok.Border.Strong
		borderW = theme.BorderWidthStrong
	}
	// Guarantee an opaque fill so interior bridge seams and inner stroke halves
	// are cleanly masked by the liquid body layer.
	surface = theme.WithAlpha8(surface, 255)

	badgeBg := tok.Surface.Raised
	badgeBorder := tok.Border.Base
	if flatSurface {
		badgeBg = tok.Surface.Canvas
	}
	if strokeElevation {
		badgeBorder = tok.Border.Control
	}
	badgeBg = theme.WithAlpha8(badgeBg, 255)

	accent := tok.ToneFromSeed(tok.Action.Primary)
	activeFill := accent.Surface
	activeEdge := accent.Border
	activeInk := accent.Text
	if flatSurface {
		activeFill = tok.Surface.Canvas.Mix(tok.Action.Primary, 0.18)
	}
	if strokeElevation {
		activeEdge = accent.Mark
	}

	return clusterPalette{
		triggerPalette: triggerPalette{
			hoverFill:   tok.Surface.Hover,
			pressedFill: tok.Surface.Pressed,
			ink:         tok.Text.Primary,
			disabledInk: tok.Disabled.Icon,
		},
		statusSuccess:   tok.Status.Success.Mark,
		statusInfo:      tok.Status.Info.Mark,
		statusWarning:   tok.Status.Warning.Mark,
		statusDanger:    tok.Status.Danger.Mark,
		surface:         surface,
		border:          border,
		borderW:         borderW,
		activeFill:      activeFill,
		activeEdge:      activeEdge,
		activeInk:       activeInk,
		dangerHover:     tok.Action.DangerSurfaceHover,
		dangerEdge:      tok.Action.DangerBorder,
		dangerInk:       tok.Action.DangerText,
		badgeBg:         badgeBg,
		badgeBorder:     badgeBorder,
		badgeText:       tok.Text.Primary,
		suppressShadows: tok.Traits.SuppressShadows,
	}
}

func (pal clusterPalette) statusColor(tone StatusTone) s.Color {
	switch tone {
	case StatusSuccess:
		return pal.statusSuccess
	case StatusInfo:
		return pal.statusInfo
	case StatusWarning:
		return pal.statusWarning
	case StatusDanger:
		return pal.statusDanger
	default:
		return s.Transparent
	}
}

func (pal clusterPalette) itemInk(item Item) s.Color {
	switch {
	case item.Disabled:
		return pal.disabledInk
	case item.Danger:
		return pal.dangerInk
	case item.Active:
		return pal.activeInk
	default:
		return pal.ink
	}
}

// paintLiquidCluster renders the unified metaball silhouette in three passes so
// adjacent circles and connecting necks share one seamless outer contour with
// zero internal stroke seams—even on pure #000000 OLED surfaces.
func paintLiquidCluster(
	p *ui.Painter,
	pal clusterPalette,
	trigger clustercore.Circle,
	itemCircles []clustercore.Circle,
	itemProgress []float64,
	bridges []clustercore.Bridge,
	items []resolvedItem,
	triggerProgress float64,
	iconSize float32,
	customIcon, closeIcon *ui.SVG,
	paintInFlight bool,
) {
	scratch := pathPool.Get().(*ui.Path)
	defer pathPool.Put(scratch)

	if pal.border.A > 0 && pal.borderW > 0 {
		paintLiquidBorders(p, scratch, pal, trigger, itemCircles, itemProgress, bridges, items)
	}
	paintLiquidBodies(p, scratch, pal, trigger, itemCircles, bridges)
	if paintInFlight {
		paintInFlightItems(p, scratch, pal, trigger, itemCircles, itemProgress, items, triggerProgress, iconSize, customIcon, closeIcon)
	}
}

func paintLiquidBorders(
	p *ui.Painter,
	scratch *ui.Path,
	pal clusterPalette,
	trigger clustercore.Circle,
	itemCircles []clustercore.Circle,
	itemProgress []float64,
	bridges []clustercore.Bridge,
	items []resolvedItem,
) {
	bw := float64(pal.borderW)
	scratch.Reset().Circle(float32(trigger.CX), float32(trigger.CY), float32(trigger.R+bw))
	p.FillPath(scratch, pal.border)
	for i, ic := range itemCircles {
		if ic.R <= 0.5 {
			continue
		}
		ringCol := pal.border
		if i < len(items) && items[i].item.Active && !items[i].item.Disabled {
			target := pal.activeEdge
			if items[i].item.Danger {
				target = pal.dangerEdge
			}
			if i < len(itemProgress) {
				reveal := float32(clustercore.ItemReveal(itemProgress[i]))
				ringCol = pal.border.Mix(target, reveal)
			} else {
				ringCol = target
			}
		}
		scratch.Reset().Circle(float32(ic.CX), float32(ic.CY), float32(ic.R+bw))
		p.FillPath(scratch, ringCol)
	}

	for _, br := range bridges {
		if !br.Valid {
			continue
		}
		// Taper the concave bridge outline smoothly during the final snap-off
		// filament so no blunt stroke cap flashes as the neck detaches.
		taper := float32(min(1.0, br.Tension*3.0))
		if taper <= 0.02 {
			continue
		}
		strokeW := pal.borderW * 2 * taper
		strokeCol := pal.border
		if taper < 0.999 {
			strokeCol = strokeCol.Alpha(taper)
		}
		scratch.Reset().Cap(ui.RoundCap).Join(ui.RoundJoin).
			MoveTo(float32(br.P1A.X), float32(br.P1A.Y)).
			CubeTo(float32(br.H1A.X), float32(br.H1A.Y), float32(br.H2A.X), float32(br.H2A.Y), float32(br.P2A.X), float32(br.P2A.Y))
		p.StrokePath(scratch, strokeW, strokeCol)

		scratch.Reset().Cap(ui.RoundCap).Join(ui.RoundJoin).
			MoveTo(float32(br.P2B.X), float32(br.P2B.Y)).
			CubeTo(float32(br.H2B.X), float32(br.H2B.Y), float32(br.H1B.X), float32(br.H1B.Y), float32(br.P1B.X), float32(br.P1B.Y))
		p.StrokePath(scratch, strokeW, strokeCol)
	}
}

func paintLiquidBodies(
	p *ui.Painter,
	scratch *ui.Path,
	pal clusterPalette,
	trigger clustercore.Circle,
	itemCircles []clustercore.Circle,
	bridges []clustercore.Bridge,
) {
	for _, br := range bridges {
		if !br.Valid {
			continue
		}
		scratch.Reset().
			MoveTo(float32(br.P1A.X), float32(br.P1A.Y)).
			LineTo(float32(br.P1B.X), float32(br.P1B.Y)).
			CubeTo(float32(br.H1B.X), float32(br.H1B.Y), float32(br.H2B.X), float32(br.H2B.Y), float32(br.P2B.X), float32(br.P2B.Y)).
			LineTo(float32(br.P2A.X), float32(br.P2A.Y)).
			CubeTo(float32(br.H2A.X), float32(br.H2A.Y), float32(br.H1A.X), float32(br.H1A.Y), float32(br.P1A.X), float32(br.P1A.Y)).
			Close()
		p.FillPath(scratch, pal.surface)
	}
	scratch.Reset().Circle(float32(trigger.CX), float32(trigger.CY), float32(trigger.R))
	p.FillPath(scratch, pal.surface)
	for _, ic := range itemCircles {
		if ic.R > 0.5 {
			scratch.Reset().Circle(float32(ic.CX), float32(ic.CY), float32(ic.R))
			p.FillPath(scratch, pal.surface)
		}
	}
}

func paintInFlightItems(
	p *ui.Painter,
	scratch *ui.Path,
	pal clusterPalette,
	trigger clustercore.Circle,
	itemCircles []clustercore.Circle,
	itemProgress []float64,
	items []resolvedItem,
	triggerProgress float64,
	iconSize float32,
	customIcon, closeIcon *ui.SVG,
) {
	for i, ic := range itemCircles {
		if i >= len(items) || i >= len(itemProgress) {
			continue
		}
		reveal := float32(clustercore.ItemReveal(itemProgress[i]))
		if reveal <= 0.01 {
			continue
		}
		it := items[i].item
		if it.Active && !it.Disabled {
			fillCol := pal.activeFill
			if reveal < 0.999 {
				fillCol = fillCol.Alpha(reveal)
			}
			scratch.Reset().Circle(float32(ic.CX), float32(ic.CY), float32(ic.R))
			p.FillPath(scratch, fillCol)
		}
		ink := pal.itemInk(it)
		if reveal < 0.999 {
			ink = ink.Alpha(reveal)
		}
		scale := 0.78 + 0.22*reveal
		sz := iconSize * scale
		paintItemGlyph(p, scratch, it.Icon, float32(ic.CX), float32(ic.CY), sz, ink)
		if it.Status != StatusNone {
			dotCol := pal.statusColor(it.Status)
			if dotCol.A > 0 {
				if reveal < 0.999 {
					dotCol = dotCol.Alpha(reveal)
				}
				paintStatusDot(p, scratch, float32(ic.CX), float32(ic.CY), float32(ic.R), dotCol, pal.surface, false, 0)
			}
		}
	}
	paintTriggerGlyph(p, scratch, float32(trigger.CX), float32(trigger.CY), iconSize, pal.ink, triggerProgress, customIcon, closeIcon)
}

func paintTriggerGlyph(p *ui.Painter, scratch *ui.Path, cx, cy, iconSize float32, ink s.Color, progress float64, customIcon, closeIcon *ui.SVG) {
	t := float32(progress)
	if t < 0 {
		t = 0
	} else if t > 1 {
		t = 1
	}

	if customIcon == nil && closeIcon == nil {
		// Built-in sharp vector "+" rotating 45 degrees smoothly into "x".
		paintPlusCross(p, scratch, cx, cy, iconSize, ink, float32(progress)*(math.Pi/4))
		return
	}

	// Custom trigger icon smoothly cross-fades and rotates into the close mark.
	if t < 0.99 {
		a := 1 - t
		col := ink
		if a < 0.999 {
			col = col.Alpha(a)
		}
		sz := iconSize * (1 - 0.18*t)
		p.Transform(ui.Rotation(t*45).Around(cx, cy), func() {
			if customIcon != nil {
				p.Icon(customIcon, centeredRect(cx, cy, sz), col)
			} else {
				paintPlusCross(p, scratch, cx, cy, sz, col, 0)
			}
		})
	}
	if t > 0.01 {
		col := ink
		if t < 0.999 {
			col = col.Alpha(t)
		}
		sz := iconSize * (0.82 + 0.18*t)
		p.Transform(ui.Rotation((t-1)*45).Around(cx, cy), func() {
			if closeIcon != nil {
				p.Icon(closeIcon, centeredRect(cx, cy, sz), col)
			} else {
				paintPlusCross(p, scratch, cx, cy, sz, col, math.Pi/4)
			}
		})
	}
}

func paintPlusCross(p *ui.Painter, scratch *ui.Path, cx, cy, iconSize float32, ink s.Color, angleRad float32) {
	if ink.A == 0 || iconSize <= 0 {
		return
	}
	arm := iconSize * 0.34
	sw := max(float32(1.75), iconSize*0.115)
	sn, cs := float32(math.Sin(float64(angleRad))), float32(math.Cos(float64(angleRad)))

	scratch.Reset().Cap(ui.RoundCap).Join(ui.RoundJoin).
		MoveTo(cx-arm*cs, cy-arm*sn).
		LineTo(cx+arm*cs, cy+arm*sn).
		MoveTo(cx+arm*sn, cy-arm*cs).
		LineTo(cx-arm*sn, cy+arm*cs)
	p.StrokePath(scratch, sw, ink)
}

func paintItemGlyph(p *ui.Painter, scratch *ui.Path, icon *ui.SVG, cx, cy, size float32, ink s.Color) {
	if ink.A == 0 || size <= 0 {
		return
	}
	if icon != nil {
		p.Icon(icon, centeredRect(cx, cy, size), ink)
		return
	}
	// Fallback minimal dot glyph when an item omits Icon.
	scratch.Reset().Circle(cx, cy, max(float32(2.5), size*0.18))
	p.FillPath(scratch, ink)
}

func paintCircleRing(p *ui.Painter, scratch *ui.Path, cx, cy, radius, width float32, col s.Color) {
	if col.A == 0 || radius <= 0 || width <= 0 {
		return
	}
	scratch.Reset().Circle(cx, cy, radius)
	p.StrokePath(scratch, width, col)
}

func paintStatusDot(p *ui.Painter, scratch *ui.Path, cx, cy, circleR float32, dotCol, cutoutCol s.Color, pulse bool, pulsePhase float32) {
	if dotCol.A == 0 || circleR <= 0 {
		return
	}
	const cos45 = float32(0.70710678)
	dx := cx + circleR*cos45*0.82
	dy := cy + circleR*cos45*0.82
	dotR := float32(3.5)

	if pulse && pulsePhase > 0.01 {
		ringR := dotR + 1.5 + pulsePhase*3.5
		ringAlpha := (1 - pulsePhase) * 0.55
		if ringAlpha > 0.02 {
			scratch.Reset().Circle(dx, dy, ringR)
			p.StrokePath(scratch, 1.25, dotCol.Alpha(ringAlpha))
		}
	}

	// Cutout halo keeps the status dot legible against the circle edge.
	scratch.Reset().Circle(dx, dy, dotR+1.5)
	p.FillPath(scratch, cutoutCol)

	scratch.Reset().Circle(dx, dy, dotR)
	p.FillPath(scratch, dotCol)
}

func centeredRect(cx, cy, size float32) ui.Rect {
	half := size * 0.5
	return ui.Rect{X: cx - half, Y: cy - half, W: size, H: size}
}

func paintSettledItemForeground(
	p *ui.Painter,
	r ui.Rect,
	pal clusterPalette,
	item Item,
	iconSize float32,
	hovered, pressed bool,
	pulseEnabled bool,
	pulsePhase float32,
) {
	scratch := pathPool.Get().(*ui.Path)
	defer pathPool.Put(scratch)

	cx := r.X + r.W*0.5
	cy := r.Y + r.H*0.5
	rad := min(r.W, r.H) * 0.5
	if rad <= 0.5 {
		return
	}

	// Interactive tint fills cleanly up to the single outer contour with no concentric inner ring.
	innerR := rad
	if !item.Disabled && item.Active && !(item.Danger && (hovered || pressed)) {
		scratch.Reset().Circle(cx, cy, innerR)
		p.FillPath(scratch, pal.activeFill)
	}
	switch {
	case item.Disabled:
		// Keep surface quiet; disabled glyph communicates unavailability.
	case item.Danger && (hovered || pressed):
		scratch.Reset().Circle(cx, cy, innerR)
		p.FillPath(scratch, pal.dangerHover)
		paintCircleRing(p, scratch, cx, cy, rad, pal.borderW, pal.dangerEdge)
	case pressed:
		scratch.Reset().Circle(cx, cy, innerR)
		p.FillPath(scratch, pal.pressedFill)
	case hovered:
		scratch.Reset().Circle(cx, cy, innerR)
		p.FillPath(scratch, pal.hoverFill)
	}

	scale := float32(1)
	if pressed && !item.Disabled {
		scale = 0.92
	}
	paintItemGlyph(p, scratch, item.Icon, cx, cy, iconSize*scale, pal.itemInk(item))

	if item.Status != StatusNone {
		if dotCol := pal.statusColor(item.Status); dotCol.A > 0 {
			paintStatusDot(p, scratch, cx, cy, rad, dotCol, pal.surface, pulseEnabled, pulsePhase)
		}
	}
}

func paintTriggerForeground(
	p *ui.Painter,
	r ui.Rect,
	pal triggerPalette,
	iconSize float32,
	progress float64,
	customIcon, closeIcon *ui.SVG,
	hovered, pressed, disabled bool,
) {
	scratch := pathPool.Get().(*ui.Path)
	defer pathPool.Put(scratch)

	cx := r.X + r.W*0.5
	cy := r.Y + r.H*0.5
	rad := min(r.W, r.H) * 0.5
	if rad <= 0.5 {
		return
	}

	innerR := max(float32(0), rad-0.5)
	if !disabled {
		if pressed {
			scratch.Reset().Circle(cx, cy, innerR)
			p.FillPath(scratch, pal.pressedFill)
		} else if hovered {
			scratch.Reset().Circle(cx, cy, innerR)
			p.FillPath(scratch, pal.hoverFill)
		}
	}

	ink := pal.ink
	if disabled {
		ink = pal.disabledInk
	}
	scale := float32(1)
	if pressed && !disabled {
		scale = 0.93
	}
	paintTriggerGlyph(p, scratch, cx, cy, iconSize*scale, ink, progress, customIcon, closeIcon)
}

// pulsePhaseAt computes a calm cyclic pulse in [0, 1] for status indicators.
func pulsePhaseAt(c *ui.Context, p *ui.Painter, r ui.Rect) (float32, bool) {
	clip := p.Visible()
	if !paintutil.PaintActive(c, r, clip) {
		return 0, false
	}
	return paintutil.CosinePulse(p.Now(), actionClusterPulsePeriod), true
}
