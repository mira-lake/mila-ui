package button

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type slidePaintSnapshot struct {
	pal            slidePalette
	pace           motion.FramePace
	busyPace       motion.FramePace
	isDanger       bool
	rtl            bool
	disabled       bool
	busy           bool
	done           bool
	armed          bool
	dragging       bool
	reduced        bool
	focused        bool
	threshold      float32
	visualProgress float32
	hoverBlend     float32
	armedBlend     float32
	detentStart    time.Time
	confirmStart   time.Time
	nudgeStart     time.Time
	sweepStart     time.Time
	restIcon       *ui.SVG
	armedIcon      *ui.SVG
	confirmedIcon  *ui.SVG
}

type slideHazardGeometry struct {
	rect ui.Rect
	rtl  bool
	path *ui.Path
}

// attachSlideTrackDraw paints the housing, rail, and energy wake below the puck.
func attachSlideTrackDraw(track ui.Element, snap slidePaintSnapshot) {
	var hazard *slideHazardGeometry
	if snap.isDanger && (snap.pal.railPattern.A > 0 || snap.pal.railActive.A > 0) {
		hazard = ui.Local(track, "slide-hazard", func() slideHazardGeometry { return slideHazardGeometry{} })
	}
	track.Draw(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 || !paintutil.VisibleOverlap(r, p.Visible()) {
			return
		}
		pal := snap.pal
		trackR := r.H / 2
		pad, thumbW, thumbH, span := slideThumbMetrics(r.W, r.H)
		innerR := max(0, trackR-pad)
		pNow := p.Now()

		nudgeOffset := sampleSlideNudge(p, pNow, snap.nudgeStart, snap.visualProgress, snap.rtl, snap.reduced, snap.pace)
		detentKick, _, detentRing := sampleSlideDetent(p, pNow, snap.detentStart, snap.rtl, snap.reduced, snap.pace)

		thumbX := slideThumbX(r.X, r.W, pad, thumbW, span, snap.visualProgress, snap.rtl) + nudgeOffset + detentKick
		thumbCX := thumbX + thumbW/2
		thumbCY := r.Y + r.H/2

		var hazardPath *ui.Path
		if hazard != nil {
			if hazard.path == nil || hazard.rect != r || hazard.rtl != snap.rtl {
				*hazard = slideHazardGeometry{rect: r, rtl: snap.rtl, path: buildSlideHazardPath(r, snap.rtl)}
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

			paintSlideRailFloor(p, r, pad, thumbW, span, snap.threshold, pal.railPattern, hazardPath, snap.isDanger, snap.rtl)

			// Jewel-like destination lock receiver centered cleanly in the endcap.
			dockX := slideThumbX(r.X, r.W, pad, thumbW, span, 1, snap.rtl)
			dockCX := dockX + thumbW/2
			dockCY := r.Y + r.H/2
			if snap.visualProgress < 0.92 && !snap.done && !snap.busy {
				receiverD := min(float32(28), thumbH*0.58)
				receiverRect := ui.Rect{
					X: dockCX - receiverD/2,
					Y: dockCY - receiverD/2,
					W: receiverD,
					H: receiverD,
				}
				dockFade := min(max((0.92-snap.visualProgress)/0.20, 0), 1)
				ringCol := pal.dockRing.Mix(pal.dockRingArmed, max(snap.armedBlend, snap.hoverBlend*0.45))
				p.Stroke(receiverRect, ringCol.Alpha(dockFade), receiverD/2, 1.15)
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
			if snap.visualProgress > 0.005 || snap.done || snap.busy {
				var wakeRect ui.Rect
				if snap.rtl {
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
					if snap.rtl {
						angle = 270
					}
					crest := pal.wakeCrest.Mix(pal.wakeMid, snap.armedBlend*0.45)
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
						paintSlideRailFloor(p, r, pad, thumbW, span, snap.threshold, pal.railActive, hazardPath, snap.isDanger, snap.rtl)
					})
					p.Stroke(wakeRect, pal.wakeEdge.Alpha(min(1, 0.35+0.65*snap.visualProgress)), innerR, 1)
				}
			}

			// One-shot luminous confirmation surge painted behind text so labels stay crisp.
			if flash := sampleSlideConfirmFlash(p, pNow, snap.confirmStart, snap.done, snap.reduced, snap.pace); flash > 0 {
				p.Fill(r, pal.activeText.Alpha(flash), trackR)
			}

			// Dynamic radial energy aura radiating around the puck while active.
			haloIntensity := max(snap.hoverBlend*0.24, snap.visualProgress*0.65+snap.armedBlend*0.28)
			if !snap.reduced && !snap.disabled && pal.halo.A > 0 && haloIntensity > 0.02 {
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
				if eased, env, ok := sampleSlideSweep(p, pNow, snap.sweepStart, snap.visualProgress, snap.disabled, snap.reduced, snap.pace); ok {
					bandW := max(48, r.W*0.32)
					travel := r.W + bandW
					sx := r.X - bandW + travel*eased
					if snap.rtl {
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
				p.Stroke(pulseRect, pal.dockRingArmed.Alpha((1-detentRing)*0.75), ringD/2, 2*(1-detentRing)+0.5)
			}
		})

		// Outer precision housing border intensifies smoothly with hover & progress.
		borderMix := max(snap.hoverBlend*0.45, max(snap.visualProgress*0.85, snap.armedBlend))
		outerBorder := pal.trackBorder.Mix(pal.trackBorderHi, borderMix)
		borderW := theme.BorderWidthBase
		if pal.oled && (snap.dragging || snap.armed || snap.done) {
			borderW = 1.5
		}
		p.Stroke(r, outerBorder, trackR, borderW)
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
	ink ui.Color,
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
