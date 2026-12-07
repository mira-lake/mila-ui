package spoiler

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type coverStyle struct {
	variant        Variant
	origin         ui.Point
	pointer        ui.Point
	ink, secondary ui.Color
	surface        ui.Color
	clipRadius     float32
	rtl, animate   bool
	fromPointer    bool
	hovered        bool
	epoch          time.Time
	idlePace       motion.FramePace
	revealPace     motion.FramePace
}

func (s coverStyle) mount(c *ui.Context, body ui.Element, amount float32, reduced bool, lastDisabled *bool) {
	var watch paintutil.DisabledWatch
	if !reduced {
		watch = paintutil.BindDisabledWatch(c, body)
		s.idlePace = motion.PaceOf(c, motion.CadenceAmbient).Cap(24)
		s.revealPace = motion.PaceOf(c, motion.CadenceInteractive)
	}
	visibleFrame := func(p *ui.Painter, r ui.Rect) (coverStyle, bool) {
		clip := p.Visible()
		frame := s
		if !paintutil.VisibleOverlap(r, clip) {
			return frame, false
		}
		if !reduced {
			disabled, _ := watch.Sample(c, lastDisabled)
			frame.animate = !disabled && paintutil.PaintActive(c, r, clip)
		}
		return frame, true
	}
	if s.variant == Veil && amount < 1 {
		body.Children(func() {
			// Clip the blurred frost layer vertically to the pill band envelope so
			// Gaussian blur stays inside the pill bounds without bleeding above or below.
			ui.Box(c.Key("frost-clip")).Absolute().Top(coverBandTop).Left(8).Right(8).Bottom(coverBandTop).
				Radius(theme.RadiusPill).Clip().AccessHidden(true).Unselectable().Children(func() {
				ui.Box(c.Key("frost")).Absolute().Top(-coverBandTop).Left(-8).Right(-8).Bottom(-coverBandTop).
					Blur(6).AccessHidden(true).Unselectable().Draw(func(p *ui.Painter, r ui.Rect) {
					if frame, ok := visibleFrame(p, r); ok {
						frame.paintFrost(p, r, amount)
					}
				})
			})
		})
	}
	body.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if frame, ok := visibleFrame(p, r); ok {
			frame.paint(p, r, amount)
		}
	})
}

func noise(n int) float32 {
	x := uint32(n+1) * 0x9e3779b9
	x ^= x >> 16
	x *= 0x85ebca6b
	x ^= x >> 13
	return float32(x&65535) / 65535
}

const (
	coverBandTop    = 7
	coverBandHeight = 14
	coverBandStep   = 20
)

// Bands depend on the measured box, never the concealed glyphs. Their ragged
// silhouette suggests redacted lines without painting the original value.
func coverBand(r ui.Rect, index, lines int, rtl bool) ui.Rect {
	width := max(0, r.W-16)
	if lines == 1 {
		if width < 180 {
			width *= .82
		} else {
			width = min(width, max(136, width*.72))
		}
	} else if index == lines-1 {
		width *= .58
	} else {
		width *= .96 - .05*float32(index%2)
	}
	x := r.X + 8
	if rtl {
		x = r.X + r.W - 8 - width
	}
	return ui.Rect{X: x, Y: r.Y + coverBandTop + float32(index)*coverBandStep, W: width, H: coverBandHeight}
}

func coverLines(r ui.Rect) int { return max(1, int((r.H-8)/coverBandStep+.5)) }

func (s coverStyle) seconds(p *ui.Painter) float32 {
	if !s.animate {
		return 0
	}
	return float32(max(0, p.Now().Sub(s.epoch)).Seconds())
}

func (s coverStyle) wave(r ui.Rect) (ui.Point, float32) {
	at := ui.Point{X: 8, Y: 14}
	if s.rtl {
		at.X = r.W - 8
	}
	if s.fromPointer {
		at = s.origin
	}
	at.X, at.Y = min(r.W, max(0, at.X)), min(r.H, max(0, at.Y))
	far := math.Hypot(float64(max(at.X, r.W-at.X)), float64(max(at.Y, r.H-at.Y)))
	return ui.Point{X: r.X + at.X, Y: r.Y + at.Y}, max(1, float32(far))
}

// A 54% front crosses the cover, whose remaining 46% fade runs locally.
// Inverting the cubic front keeps this deterministic without retained particles.
func cleared(at, origin ui.Point, far, amount float32) float32 {
	if amount <= 0 {
		return 0
	}
	distance := math.Hypot(float64(at.X-origin.X), float64(at.Y-origin.Y))
	hit := .54 * (1 - math.Cbrt(1-min(1, distance/float64(far))))
	return min(1, max(0, (amount-float32(hit))/.46))
}

func smoothEdgeFade(pos, size, margin float32) float32 {
	if size <= 0 || margin <= 0 {
		return 1
	}
	left := min(1, max(0, pos/margin))
	right := min(1, max(0, (size-pos)/margin))
	return min(left, right)
}

func (s coverStyle) paint(p *ui.Painter, r ui.Rect, amount float32) {
	if amount >= 1 || r.W <= 16 || r.H <= 0 {
		return
	}
	if s.animate {
		if amount > 0 {
			motion.RequestFrame(p, s.revealPace)
		} else {
			motion.RequestFrame(p, s.idlePace)
		}
	}
	lines := coverLines(r)
	origin, far := s.wave(r)
	t := s.seconds(p)
	p.Clip(r, s.clipRadius, func() {
		if s.variant == Pixel {
			s.paintPixel(p, r, lines, origin, amount, t)
			return
		}
		area := float32(0)
		for i := range lines {
			band := coverBand(r, i, lines, s.rtl)
			area += band.W * band.H
			if s.variant == Veil {
				fade := 1 - cleared(ui.Point{X: band.X + band.W/2, Y: band.Y + band.H/2}, origin, far, amount)
				if fade <= 0 {
					continue
				}
				radius := band.H / 2
				baseAlpha := float32(.22)
				borderAlpha := float32(.07)
				sheenAlpha := float32(.045)
				if s.hovered {
					baseAlpha = .28
					borderAlpha = .11
					sheenAlpha = .075
				}
				p.Fill(band, s.surface.Alpha(baseAlpha*fade), radius)
				p.Stroke(band, s.ink.Alpha(borderAlpha*fade), radius, .5)
				phase := float32(math.Mod(float64(t/4.2), 1))
				if s.rtl {
					phase = 1 - phase
				}
				sheenW := band.W * .85
				sheen := ui.Rect{X: band.X - sheenW + phase*(band.W+sheenW), Y: band.Y, W: sheenW, H: band.H}
				p.Clip(band, radius, func() {
					stops := [3]ui.GradientStop{
						{Color: ui.Transparent, At: 0},
						{Color: s.ink.Alpha(sheenAlpha * fade), At: .5},
						{Color: ui.Transparent, At: 1},
					}
					p.FillGradient(sheen, ui.LinearGradient{Angle: 108, Stops: stops[:]}, 0)
				})
			} else if s.hovered {
				hoverFade := (1 - amount) * (1 - amount)
				p.Fill(band, s.ink.Alpha(.032*hoverFade), band.H/2)
			}
		}
		if s.variant == Veil {
			return
		}
		count := min(800, max(72, int(area/4.2)))
		hoverBoost := float32(1)
		if s.hovered {
			hoverBoost = 1.18
		}
		for i := range count {
			band := coverBand(r, i%lines, lines, s.rtl)
			tier := noise(i*7 + 4)
			var size, baseAlpha float32
			switch {
			case tier > .92:
				size = 2.3 + .5*noise(i*7+8)
				baseAlpha = .76
			case tier > .60:
				size = 1.65 + .45*noise(i*7+8)
				baseAlpha = .58
			default:
				size = 1.05 + .35*noise(i*7+8)
				baseAlpha = .36
			}
			anchorX := noise(i*7) * max(1, band.W-size)
			anchorY := noise(i*7+1) * max(1, band.H-size)
			phase1 := float64(noise(i*7+2)) * 2 * math.Pi
			phase2 := float64(noise(i*7+5)) * 2 * math.Pi
			freq := 1.1 + float64(noise(i*7+9))*1.4
			driftX := (2.2 + 2.8*noise(i*7+10)) * float32(math.Sin(float64(t)*freq+phase1))
			driftY := (1.4 + 2.0*noise(i*7+11)) * float32(math.Cos(float64(t)*freq*.78+phase2))
			localX := min(max(0, anchorX+driftX), max(0, band.W-size))
			localY := min(max(0, anchorY+driftY), max(0, band.H-size))
			x := band.X + localX
			y := band.Y + localY
			local := cleared(ui.Point{X: x, Y: y}, origin, far, amount)
			if local >= 1 {
				continue
			}
			edgeAlpha := smoothEdgeFade(localX+size/2, band.W, 10)
			if local > 0 {
				eased := ui.EaseOut(local)
				dx, dy := x-origin.X, y-origin.Y
				d := max(1, float32(math.Hypot(float64(dx), float64(dy))))
				throw := (18 + 30*noise(i*7+6)) * eased
				// Add slight tangential curl and upward lift so particles disperse organically.
				curl := (noise(i*7+12) - .5) * 14 * eased
				x += dx/d*throw - dy/d*curl
				y += dy/d*throw + dx/d*curl - 5*eased
				size *= 1 - .35*eased
			}
			twinkle := .42 + .58*float32(math.Sin(float64(noise(i*7+3)*2*math.Pi)+float64(t)*(1.4+2.2*float64(noise(i+91))))*.5+.5)
			ink := s.ink
			if tier <= .92 && i%4 == 0 {
				ink = s.secondary
			}
			alpha := min(1, baseAlpha*hoverBoost*twinkle*edgeAlpha*(1-local)*(1-local))
			if alpha <= .01 {
				continue
			}
			p.Fill(ui.Rect{X: x, Y: y, W: size, H: size}, ink.Alpha(alpha), size/2)
		}
	})
}

func (s coverStyle) paintPixel(p *ui.Painter, r ui.Rect, lines int, origin ui.Point, amount, t float32) {
	const (
		pitch      = float32(4)
		cellSize   = float32(3)
		hoverRange = float32(32)
	)
	px, py := r.X+s.pointer.X, r.Y+s.pointer.Y
	diamondFar := max(1, max(origin.X-r.X, r.X+r.W-origin.X)+max(origin.Y-r.Y, r.Y+r.H-origin.Y))
	visible := p.Visible()
	// Skip entire bands outside the clip before doing any cell work.
	bandTop := r.Y + coverBandTop
	first := max(0, int(math.Floor(float64((visible.Y-bandTop-coverBandHeight)/coverBandStep)))+1)
	last := min(lines, int(math.Ceil(float64((visible.Y+visible.H-bandTop)/coverBandStep))))
	phase := float32(math.Mod(float64(t/3.6), 1))
	if s.rtl {
		phase = 1 - phase
	}
	for i := first; i < last; i++ {
		band := coverBand(r, i, lines, s.rtl)
		if s.hovered {
			hoverFade := (1 - amount) * (1 - amount)
			p.Fill(band, s.ink.Alpha(.032*hoverFade), band.H/2)
		}
		cols := int(band.W / pitch)
		rows := max(1, int((band.H+1)/pitch))
		offsetX := band.X + (band.W-float32(cols)*pitch+1)/2
		offsetY := band.Y + (band.H-float32(rows)*pitch+1)/2
		sweepX := band.X + phase*band.W
		firstCol := max(0, int(math.Floor(float64((visible.X-offsetX-cellSize)/pitch)))+1)
		lastCol := min(cols, int(math.Ceil(float64((visible.X+visible.W-offsetX)/pitch))))
		for row := range rows {
			y := offsetY + float32(row)*pitch
			if y+cellSize <= visible.Y || y >= visible.Y+visible.H {
				continue
			}
			for col := firstCol; col < lastCol; col++ {
				x := offsetX + float32(col)*pitch
				cx, cy := x+cellSize/2, y+cellSize/2
				idx := i*4096 + row*512 + col
				n1 := noise(idx*7 + 1)
				n2 := noise(idx*7 + 3)
				// Diamond front with subtle per-cell decode jitter.
				dist := float32(math.Abs(float64(cx-origin.X)) + math.Abs(float64(cy-origin.Y)))
				hit := .50*(1-float32(math.Cbrt(float64(1-min(1, dist/diamondFar))))) + n1*.12
				local := float32(0)
				if amount > 0 {
					local = min(1, max(0, (amount-hit)/.38))
				}
				if local >= 1 {
					continue
				}
				base := float32(.10) + .16*n1
				// Quiet twinkling + gentle horizontal scanline pass.
				pulse := float32(math.Sin(float64(n2*6.28) + float64(t)*(1.2+1.6*float64(n1))))
				if pulse > .65 {
					base += (pulse - .65) * .36
				}
				sweepDist := float32(math.Abs(float64(cx - sweepX)))
				if sweepDist < 14 {
					base += (1 - sweepDist/14) * .10
				}
				if s.hovered {
					near := 1 - float32(math.Hypot(float64(cx-px), float64(cy-py)))/hoverRange
					if near > 0 {
						base += float32(math.Pow(float64(near), 1.6)) * (.22 + .14*n2)
					}
				}
				alpha := base
				if local > 0 {
					// Flash bright as the diamond decode front passes, then snap off cleanly.
					if local < .38 {
						flash := float32(math.Sin(float64(local/.38) * math.Pi))
						alpha = max(alpha, .35+.48*flash)
					} else {
						fade := 1 - (local-.38)/.62
						alpha *= fade * fade
					}
				}
				if alpha <= .01 {
					continue
				}
				ink := s.ink
				if n2 > .68 && local == 0 {
					ink = s.secondary
				}
				p.Fill(ui.Rect{X: x, Y: y, W: cellSize, H: cellSize}, ink.Alpha(min(.88, alpha)), 0)
			}
		}
	}
}

// paintFrost draws soft drifting ambient blobs through a heavy native Gaussian
// blur, producing a continuous frosted-glass texture without discrete pills.
func (s coverStyle) paintFrost(p *ui.Painter, r ui.Rect, amount float32) {
	if amount >= 1 {
		return
	}
	lines := coverLines(r)
	origin, far := s.wave(r)
	t := s.seconds(p)
	for i := range lines {
		band := coverBand(r, i, lines, s.rtl)
		fade := 1 - cleared(ui.Point{X: band.X + band.W/2, Y: band.Y + band.H/2}, origin, far, amount)
		if fade <= 0 {
			continue
		}
		p.Clip(band, band.H/2, func() {
			const blobs = 3
			for j := range blobs {
				n := noise(i*19 + j*7)
				w := band.W * (.38 + .22*n)
				h := band.H * .9
				travel := max(0, band.W-w*.6)
				px := band.X - w*.2 + travel*(.5+.5*float32(math.Sin(float64(t)*.35+float64(n)*6.28)))
				py := band.Y + (band.H-h)/2 + float32(math.Cos(float64(t)*.45+float64(j)*2.1))
				color := s.ink
				alpha := float32(.16)
				if j == 1 {
					color = s.secondary
					alpha = .13
				} else if j == 2 {
					color = s.secondary
					alpha = .15
				}
				p.Fill(ui.Rect{X: px, Y: py, W: w, H: h}, color.Alpha(alpha*fade*fade), h/2)
			}
		})
	}
}
