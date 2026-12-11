package button

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type slideHazardGeometry struct {
	rect ui.Rect
	rtl  bool
	path *ui.Path
}

// attachSlideTrackDraw paints the housing, rail, and energy wake below the puck.
func attachSlideTrackDraw(
	c *ui.Context,
	canvas ui.Element,
	ctrl *slideController,
	pace ui.Reader[motion.FramePace],
) {
	st := ctrl.st
	var hazard slideHazardGeometry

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
		still := ctrl.reduced.Peek() || disabled || !ctrl.winActive.Peek() || ctrl.winHidden.Peek()
		rtl := ctrl.rtlReader.Peek()
		armed := st.armedSig.Peek()
		dragging := st.draggingSig.Peek()
		threshold := ui.Untrack(ctrl.readThreshold)
		visualProgress := min(max(st.visualAnim.Peek(), 0), 1)
		hoverBlend := min(max(st.hoverAnim.Peek(), 0), 1)
		armedBlend := min(max(st.armedAnim.Peek(), 0), 1)

		pal := resolveSlidePalette(*tok, p.Theme(), variant, disabled, done && !busy)
		isDanger := variant == SlideDanger && !(done && !busy && !disabled)

		trackR := r.H / 2
		pad, thumbW, thumbH, span := slideThumbMetrics(r.W, r.H)
		innerR := max(0, trackR-pad)
		pNow := p.Now()
		curPace := pace.Peek()

		nudgeOffset := sampleSlideNudge(p, pNow, st.nudgeStart, visualProgress, rtl, still, curPace)
		detentKick, _, detentRing := sampleSlideDetent(p, pNow, st.detentStart, rtl, still, curPace)

		thumbX := slideThumbX(r.X, r.W, pad, thumbW, span, visualProgress, rtl) + nudgeOffset + detentKick
		thumbCX := thumbX + thumbW/2
		thumbCY := r.Y + r.H/2

		var hazardPath *ui.Path
		if isDanger && (pal.railPattern.A > 0 || pal.railActive.A > 0) {
			if hazard.path == nil || hazard.rect != r || hazard.rtl != rtl {
				hazard = slideHazardGeometry{rect: r, rtl: rtl, path: buildSlideHazardPath(r, rtl)}
			}
			hazardPath = hazard.path
		}

		p.Clip(r, trackR, func() {
			if pal.oled {
				p.Fill(r, pal.trackTop, trackR)
			} else {
				stops := [...]ui.GradientStop{
					{At: 0.00, Color: pal.trackTop},
					{At: 0.24, Color: pal.trackMid},
					{At: 0.80, Color: pal.trackMid},
					{At: 1.00, Color: pal.trackBottom},
				}
				p.FillGradient(r, ui.LinearGradient{
					Angle: 180,
					Stops: stops[:],
				}, trackR)
			}

			paintSlideRailFloor(p, r, pad, thumbW, span, threshold, pal.railPattern, hazardPath, isDanger, rtl)

			// Jewel-like destination lock receiver centered cleanly in the endcap.
			dockX := slideThumbX(r.X, r.W, pad, thumbW, span, 1, rtl)
			dockCX := dockX + thumbW/2
			dockCY := r.Y + r.H/2
			if visualProgress < 0.92 && !done && !busy {
				receiverD := min(float32(28), thumbH*0.58)
				receiverRect := ui.Rect{
					X: dockCX - receiverD/2,
					Y: dockCY - receiverD/2,
					W: receiverD,
					H: receiverD,
				}
				dockFade := min(max((0.92-visualProgress)/0.20, 0), 1)
				ringCol := pal.dockRing.Mix(pal.dockRingArmed, max(armedBlend, hoverBlend*0.45))
				p.Border(receiverRect, ringCol.Alpha(dockFade), 1.15, receiverD/2)
				iconSize := receiverD * 0.46
				iconRect := ui.Rect{
					X: dockCX - iconSize/2,
					Y: dockCY - iconSize/2,
					W: iconSize,
					H: iconSize,
				}
				p.Icon(icons.Lock(), iconRect, pal.dockIcon.Alpha(dockFade))
			}

			// Liquid energy wake filling seamlessly from start behind the puck.
			if visualProgress > 0.005 || done || busy {
				var wakeRect ui.Rect
				if rtl {
					wakeLeft := max(r.X+pad, thumbX)
					wakeRight := r.X + r.W - pad
					wakeRect = ui.Rect{X: wakeLeft, Y: r.Y + pad, W: max(0, wakeRight-wakeLeft), H: thumbH}
				} else {
					wakeLeft := r.X + pad
					wakeRight := min(r.X+r.W-pad, thumbX+thumbW)
					wakeRect = ui.Rect{X: wakeLeft, Y: r.Y + pad, W: max(0, wakeRight-wakeLeft), H: thumbH}
				}
				if wakeRect.W > 0 {
					angle := float32(90)
					if rtl {
						angle = 270
					}
					crest := pal.wakeCrest.Mix(pal.wakeMid, armedBlend*0.45)
					p.Clip(wakeRect, innerR, func() {
						stops := [...]ui.GradientStop{
							{At: 0.00, Color: pal.wakeStart},
							{At: 0.62, Color: pal.wakeMid},
							{At: 1.00, Color: crest},
						}
						p.FillGradient(wakeRect, ui.LinearGradient{
							Angle: angle,
							Stops: stops[:],
						}, 0)
						paintSlideRailFloor(p, r, pad, thumbW, span, threshold, pal.railActive, hazardPath, isDanger, rtl)
					})
					p.Border(wakeRect, pal.wakeEdge.Alpha(min(1, 0.35+0.65*visualProgress)), 1, innerR)
				}
			}

			// One-shot luminous confirmation surge painted behind text so labels stay crisp.
			if flash := sampleSlideConfirmFlash(p, pNow, st.confirmStart, done, still, curPace); flash > 0 {
				p.Fill(r, pal.activeText.Alpha(flash), trackR)
			}

			// Dynamic radial energy aura radiating around the puck while active.
			haloIntensity := max(hoverBlend*0.24, visualProgress*0.65+armedBlend*0.28)
			if !still && !disabled && pal.halo.A > 0 && haloIntensity > 0.02 {
				haloR := thumbH * 0.90
				haloBox := ui.Rect{
					X: thumbCX - haloR,
					Y: thumbCY - haloR,
					W: haloR * 2,
					H: haloR * 2,
				}
				stops := [...]ui.GradientStop{
					{At: 0, Color: pal.halo.Alpha(haloIntensity * 0.30)},
					{At: 1, Color: paintutil.TransparentOf(pal.halo)},
				}
				p.FillRadialGradient(haloBox, ui.RadialGradient{
					Center: ui.Point{X: 0.5, Y: 0.5},
					Radius: haloR,
					Stops:  stops[:],
				}, 0)
			}

			// One-shot hover/focus directional specular shimmer sweep guiding drag direction.
			if pal.sheen.A > 0 {
				if eased, env, ok := sampleSlideSweep(p, pNow, st.sweepStart, visualProgress, disabled, still, curPace); ok {
					bandW := max(48, r.W*0.32)
					travel := r.W + bandW
					sx := r.X - bandW + travel*eased
					if rtl {
						sx = r.X + r.W - travel*eased
					}
					sheenRect := ui.Rect{X: sx, Y: r.Y, W: bandW, H: r.H}
					stops := [...]ui.GradientStop{
						{At: 0.0, Color: paintutil.TransparentOf(pal.sheen)},
						{At: 0.5, Color: pal.sheen.Alpha(env * 0.20)},
						{At: 1.0, Color: paintutil.TransparentOf(pal.sheen)},
					}
					p.FillGradient(sheenRect, ui.LinearGradient{
						Angle: 90,
						Stops: stops[:],
					}, 0)
				}
			}

			// Expanding detent lock ring pulse on crossing threshold.
			if detentRing > 0 && detentRing < 1 && pal.dockRingArmed.A > 0 {
				expand := detentRing * 10
				ringD := min(float32(28), thumbH*0.58) + 2*expand
				pulseRect := ui.Rect{
					X: dockCX - ringD/2,
					Y: dockCY - ringD/2,
					W: ringD,
					H: ringD,
				}
				p.Border(pulseRect, pal.dockRingArmed.Alpha((1-detentRing)*0.75), 2*(1-detentRing)+0.5, ringD/2)
			}
		})

		// Outer precision housing border intensifies smoothly with hover & progress.
		borderMix := max(hoverBlend*0.45, max(visualProgress*0.85, armedBlend))
		outerBorder := pal.trackBorder.Mix(pal.trackBorderHi, borderMix)
		borderW := theme.BorderWidthBase
		if pal.oled && (dragging || armed || done) {
			borderW = 1.5
		}
		p.Border(r, outerBorder, borderW, trackR)
	})
}

func buildSlideHazardPath(r ui.Rect, rtl bool) *ui.Path {
	// True 45-degree diagonal hazard ribbons painted via anti-aliased paths.
	const pitch = float32(18)
	const stripeW = float32(5.5)
	yTop := r.Y
	yBot := r.Y + r.H
	slant := r.H * 0.62
	var path ui.Path
	for x := r.X - slant - pitch; x < r.X+r.W+slant+pitch; x += pitch {
		if rtl {
			path.MoveTo(x, yTop)
			path.LineTo(x+stripeW, yTop)
			path.LineTo(x+stripeW-slant, yBot)
			path.LineTo(x-slant, yBot)
			path.Close()
		} else {
			path.MoveTo(x, yTop)
			path.LineTo(x+stripeW, yTop)
			path.LineTo(x+stripeW+slant, yBot)
			path.LineTo(x+slant, yBot)
			path.Close()
		}
	}
	return &path
}

func paintSlideRailFloor(
	p *ui.Painter,
	r ui.Rect,
	pad, thumbW, span, threshold float32,
	ink s.Color,
	hazardPath *ui.Path,
	hazard, rtl bool,
) {
	if r.W <= 0 || r.H <= 0 || ink.A == 0 {
		return
	}
	if hazard {
		if hazardPath != nil {
			p.FillPath(hazardPath, ink)
		}
		return
	}

	// Precision Vernier micrometer ticks with a distinct threshold detent notch.
	const tickPitch = float32(8)
	startX := r.X + pad + thumbW*0.5
	endX := r.X + r.W - pad - thumbW*0.5
	if endX <= startX {
		return
	}
	detentX := startX + span*threshold
	if rtl {
		detentX = endX - span*threshold
	}
	bottomY := r.Y + r.H - pad - 2
	for idx, x := 0, startX; x <= endX+0.5; idx, x = idx+1, x+tickPitch {
		tickH := float32(4)
		w := float32(1)
		if idx%4 == 0 {
			tickH = 7
			w = 1.25
		}
		p.Line(x, bottomY-tickH, x, bottomY, w, ink)
	}
	topY := r.Y + pad + 2
	p.Line(detentX, topY, detentX, topY+6, 1.5, ink)
	p.Line(detentX, bottomY-8, detentX, bottomY, 1.5, ink)
}
