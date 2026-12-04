package button

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Layer 3: Sculpted machined thumb puck painted above the fading track labels,
// plus orbital busy arc and keyboard focus ring.
func attachSlideThumbDrawOver(c *ui.Context, track ui.Element, tok theme.Tokens, snap slidePaintSnapshot, availability *buttonAvailability) {
	canvas, highContrast := tok.Surface.Canvas, tok.HighContrast
	focus, mode := tok.Focus, tok.Mode
	track.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if !paintutil.VisibleOverlap(r, p.Visible()) {
			return
		}
		pal := snap.pal
		trackR := r.H / 2
		pad, thumbW, thumbH, span := slideThumbMetrics(r.W, r.H)
		innerR := max(0, trackR-pad)
		pNow := p.Now()

		nudgeOffset := sampleSlideNudge(p, pNow, snap.nudgeStart, snap.visualProgress, snap.rtl, snap.reduced, snap.pace)
		detentKick, detentPop, _ := sampleSlideDetent(p, pNow, snap.detentStart, snap.rtl, snap.reduced, snap.pace)

		thumbX := slideThumbX(r.X, r.W, pad, thumbW, span, snap.visualProgress, snap.rtl) + nudgeOffset + detentKick
		thumbRect := ui.Rect{X: thumbX, Y: r.Y + pad, W: thumbW, H: thumbH}
		thumbCX := thumbRect.X + thumbRect.W/2
		thumbCY := thumbRect.Y + thumbRect.H/2

		// Subtle physical compression on grab and subtle detent swell when armed.
		puckScale := float32(1) + detentPop
		if !snap.reduced {
			if snap.dragging && !snap.armed {
				puckScale *= 0.965
			} else if snap.armed {
				puckScale *= 1.03
			} else if snap.hoverBlend > 0.01 {
				puckScale *= 1 + 0.015*snap.hoverBlend
			}
		}

		p.Transform(ui.Scaling(puckScale, puckScale), thumbCX, thumbCY, func() {
			pal.shadow.Paint(p, thumbRect, innerR)

			// Sculpted anodized thumb body transitions smoothly into armed/confirmed saturation.
			puckTop, puckBot, glyphColor := slidePuckColors(canvas, highContrast, pal, snap.armedBlend, snap.disabled)
			puckEdge := pal.puckBorder.Mix(pal.puckBorderArm, snap.armedBlend)
			if puckTop == puckBot {
				p.Fill(thumbRect, puckTop, innerR)
			} else {
				p.FillGradient(thumbRect, ui.LinearGradient{
					From:  puckTop,
					To:    puckBot,
					Angle: 180,
				}, innerR)
			}
			edgeW := theme.BorderWidthBase
			if pal.oled {
				edgeW = 1.5
			}
			p.Stroke(thumbRect, puckEdge, innerR, edgeW)

			// Subtle inner rim catch-light inside the sculpted puck (Light/Dark only).
			if !pal.oled && !snap.disabled {
				bevelRect := ui.Rect{
					X: thumbRect.X + 1.5,
					Y: thumbRect.Y + 1.5,
					W: max(0, thumbRect.W-3),
					H: max(0, thumbRect.H-3),
				}
				bevelAlpha := float32(0.18) * (1 - 0.35*snap.armedBlend)
				p.Stroke(bevelRect, pal.sheen.Alpha(bevelAlpha), max(0, innerR-1.5), 1)
			}

			// Puck foreground glyph: directional chevrons -> LockOpen -> Check / Busy orbital.
			glyphSize := min(float32(20), thumbH*0.44)
			glyphNudge := float32(0)
			if !snap.reduced && !snap.done && !snap.busy && !snap.armed {
				dir := float32(1)
				if snap.rtl {
					dir = -1
				}
				glyphNudge = dir * (snap.hoverBlend*1.6 + min(snap.visualProgress, 0.5)*2.0)
			}
			glyphRect := ui.Rect{
				X: thumbCX - glyphSize/2 + glyphNudge,
				Y: thumbCY - glyphSize/2,
				W: glyphSize,
				H: glyphSize,
			}
			switch {
			case snap.busy:
				disabled := availability.disabledAtPaint(c)
				paintSlideBusyOrbital(c, p, thumbCX, thumbCY, glyphSize*0.52, glyphColor, pNow, snap.reduced || disabled, snap.busyPace)
			case snap.done:
				p.Icon(snap.confirmedIcon, glyphRect, glyphColor)
			case snap.armed:
				p.Icon(snap.armedIcon, glyphRect, glyphColor)
			default:
				p.Icon(snap.restIcon, glyphRect, glyphColor)
			}
		})

		// High-visibility keyboard focus ring around the full capsule.
		if snap.focused {
			(theme.Tokens{Focus: focus, Mode: mode}).PaintFocusRing(p, r, trackR, false)
		}
	})
}

func slidePuckColors(canvas ui.Color, highContrast bool, pal slidePalette, blend float32, disabled bool) (top, bottom, glyph ui.Color) {
	top = pal.puckTop.Mix(pal.puckArmedTop, blend)
	bottom = pal.puckBottom.Mix(pal.puckArmedBot, blend)
	if pal.oled && blend < 0.05 {
		bottom = top
	}
	if disabled {
		return top, bottom, pal.puckGlyph
	}
	backdrop := theme.Composite(top.Mix(bottom, 0.5), canvas)
	floor := theme.ContrastNonText
	if highContrast {
		floor = theme.ContrastNormalText
	}
	// Keep the semantic endpoint inks when they already read on the puck.
	preferred := pal.puckGlyph.Mix(pal.puckGlyphArm, blend)
	if theme.ContrastRatio(preferred, backdrop) >= floor {
		return top, bottom, preferred
	}
	return top, bottom, paintutil.FitAnimatedInk(backdrop, pal.puckGlyph, pal.puckGlyphArm, floor)
}

func paintSlideBusyOrbital(c *ui.Context, p *ui.Painter, cx, cy, radius float32, color ui.Color, now time.Time, reduced bool, pace motion.FramePace) {
	if radius <= 1 {
		return
	}
	ringRect := ui.Rect{X: cx - radius, Y: cy - radius, W: radius * 2, H: radius * 2}
	outer := radius + 1.1 // Half the orbital stroke extends beyond the path.
	outerRect := ui.Rect{X: cx - outer, Y: cy - outer, W: 2 * outer, H: 2 * outer}
	if !paintutil.VisibleOverlap(outerRect, p.Visible()) {
		return
	}
	if reduced {
		p.StrokeDashed(ringRect, color, radius, 2)
		return
	}
	// Paint-driven rotation advances via motion cadence only while active and visible.
	startAngle := paintutil.CyclePhase(now, slideBusyPeriod) * 2 * math.Pi
	const sweep = 1.45 * math.Pi
	const segs = 18
	var path ui.Path
	for i := 0; i <= segs; i++ {
		ang := startAngle + sweep*float64(i)/float64(segs)
		px := cx + radius*float32(math.Cos(ang))
		py := cy + radius*float32(math.Sin(ang))
		if i == 0 {
			path.MoveTo(px, py)
		} else {
			path.LineTo(px, py)
		}
	}
	p.StrokePath(&path, 2.2, color)
	if paintutil.PaintActive(c, outerRect, p.Visible()) {
		motion.RequestFrame(p, pace)
	}
}
