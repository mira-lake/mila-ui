package button

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Layer 3: Sculpted machined thumb puck painted above the fading track labels,
// plus orbital busy arc and keyboard focus ring.
func attachSlideThumbDrawOver(
	c *ui.Context,
	canvas ui.Element,
	ctrl *slideController,
	pace ui.Reader[motion.FramePace],
	busyPace ui.Reader[motion.FramePace],
) {
	st := ctrl.st
	o := ctrl.o

	canvas.Draw(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 || !paintutil.VisibleOverlap(r, p.Visible()) {
			return
		}
		tok := resolvePaintTokens(ctrl.tokens.Peek(), p.Theme())
		variant := ui.Untrack(ctrl.readVariant)
		busy := ui.Untrack(ctrl.readBusy)
		done := ui.Untrack(ctrl.readDone)
		pDis := p.Disabled()
		disabled := ui.Untrack(ctrl.readExplicitDis) || (pDis && (!done || busy))
		still := ctrl.reduced.Peek() || disabled || !ctrl.winActive.Peek() || ctrl.winHidden.Peek() || pDis && busy
		rtl := ctrl.rtlReader.Peek()
		armed := st.armedSig.Peek()
		dragging := st.draggingSig.Peek()
		visualProgress := min(max(st.visualAnim.Peek(), 0), 1)
		hoverBlend := min(max(st.hoverAnim.Peek(), 0), 1)
		armedBlend := min(max(st.armedAnim.Peek(), 0), 1)
		focused := ui.Untrack(ctrl.track.FocusVisible) && !disabled && !busy && !pDis

		pal := resolveSlidePalette(*tok, p.Theme(), variant, disabled, done && !busy)
		trackR := r.H / 2
		pad, thumbW, thumbH, span := slideThumbMetrics(r.W, r.H)
		innerR := max(0, trackR-pad)
		pNow := p.Now()
		curPace := pace.Peek()

		nudgeOffset := sampleSlideNudge(p, pNow, st.nudgeStart, visualProgress, rtl, still, curPace)
		detentKick, detentPop, _ := sampleSlideDetent(p, pNow, st.detentStart, rtl, still, curPace)

		thumbX := slideThumbX(r.X, r.W, pad, thumbW, span, visualProgress, rtl) + nudgeOffset + detentKick
		thumbRect := ui.Rect{X: thumbX, Y: r.Y + pad, W: thumbW, H: thumbH}
		thumbCX := thumbRect.X + thumbRect.W/2
		thumbCY := thumbRect.Y + thumbRect.H/2

		// Subtle physical compression on grab and subtle detent swell when armed.
		puckScale := float32(1) + detentPop
		if !still {
			if dragging && !armed {
				puckScale *= 0.965
			} else if armed {
				puckScale *= 1.03
			} else if hoverBlend > 0.01 {
				puckScale *= 1 + 0.015*hoverBlend
			}
		}

		var restIcon, armedIcon, confirmedIcon *ui.SVG
		if o.IconFunc != nil {
			restIcon = resolveSlideRestIcon(ui.Untrack(o.IconFunc), rtl)
		} else {
			restIcon = resolveSlideRestIcon(o.Icon, rtl)
		}
		if o.ArmedIconFunc != nil {
			armedIcon = resolveSlideIcon(ui.Untrack(o.ArmedIconFunc), icons.LockOpen())
		} else {
			armedIcon = resolveSlideIcon(o.ArmedIcon, icons.LockOpen())
		}
		if o.ConfirmedIconFunc != nil {
			confirmedIcon = resolveSlideIcon(ui.Untrack(o.ConfirmedIconFunc), icons.Check())
		} else {
			confirmedIcon = resolveSlideIcon(o.ConfirmedIcon, icons.Check())
		}

		p.Transform(ui.Scaling(puckScale, puckScale).Around(thumbCX, thumbCY), func() {
			pal.shadow.Paint(p, thumbRect, innerR)

			// Sculpted anodized thumb body transitions smoothly into armed/confirmed saturation.
			puckTop, puckBot, glyphColor := slidePuckColors(resolveColor(p.Theme(), tok.Surface.Canvas), tok.HighContrast, pal, armedBlend, disabled)
			puckEdge := pal.puckBorder.Mix(pal.puckBorderArm, armedBlend)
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
			p.Border(thumbRect, puckEdge, edgeW, innerR)

			// Subtle inner rim catch-light inside the sculpted puck (Light/Dark only).
			if !pal.oled && !disabled {
				bevelRect := ui.Rect{
					X: thumbRect.X + 1.5,
					Y: thumbRect.Y + 1.5,
					W: max(0, thumbRect.W-3),
					H: max(0, thumbRect.H-3),
				}
				bevelAlpha := float32(0.18) * (1 - 0.35*armedBlend)
				p.Border(bevelRect, pal.sheen.Alpha(bevelAlpha), 1, max(0, innerR-1.5))
			}

			// Puck foreground glyph: directional chevrons -> LockOpen -> Check / Busy orbital.
			glyphSize := min(float32(20), thumbH*0.44)
			glyphNudge := float32(0)
			if !still && !done && !busy && !armed {
				dir := float32(1)
				if rtl {
					dir = -1
				}
				glyphNudge = dir * (hoverBlend*1.6 + min(visualProgress, 0.5)*2.0)
			}
			glyphRect := ui.Rect{
				X: thumbCX - glyphSize/2 + glyphNudge,
				Y: thumbCY - glyphSize/2,
				W: glyphSize,
				H: glyphSize,
			}
			switch {
			case busy:
				paintSlideBusyOrbital(c, p, thumbCX, thumbCY, glyphSize*0.52, glyphColor, pNow, still || pDis, busyPace.Peek())
			case done:
				p.Icon(confirmedIcon, glyphRect, glyphColor)
			case armed:
				p.Icon(armedIcon, glyphRect, glyphColor)
			default:
				p.Icon(restIcon, glyphRect, glyphColor)
			}
		})

		// High-visibility keyboard focus ring around the full capsule.
		if focused {
			tok.PaintFocusRing(p, r, trackR, false)
		}
	})
}

func slidePuckColors(canvas s.Color, highContrast bool, pal slidePalette, blend float32, disabled bool) (top, bottom, glyph s.Color) {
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

func paintSlideBusyOrbital(c *ui.Context, p *ui.Painter, cx, cy, radius float32, color s.Color, now time.Time, reduced bool, pace motion.FramePace) {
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
