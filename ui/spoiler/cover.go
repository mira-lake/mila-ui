package spoiler

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

type coverStyle struct {
	variant        Variant
	origin         ui.Point
	ink, secondary ui.Color
	rtl, animate   bool
	fromPointer    bool
	hovered        bool
	epoch          time.Time
}

func noise(n int) float32 {
	x := uint32(n+1) * 0x9e3779b9
	x ^= x >> 16
	x *= 0x85ebca6b
	x ^= x >> 13
	return float32(x&65535) / 65535
}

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
	return ui.Rect{X: x, Y: r.Y + 5 + float32(index)*20, W: width, H: 18}
}

func coverLines(r ui.Rect) int { return max(1, int((r.H-8)/20+.5)) }

func (s coverStyle) seconds(p *ui.Painter) float32 {
	if !s.animate {
		return 0
	}
	return float32(p.Now().Sub(s.epoch).Seconds())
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

// A 520 ms front reaches each point, whose 360 ms fade then runs locally.
// Inverting the cubic front keeps this deterministic without retained particles.
func cleared(at, origin ui.Point, far, amount float32) float32 {
	if amount <= 0 {
		return 0
	}
	distance := math.Hypot(float64(at.X-origin.X), float64(at.Y-origin.Y))
	hit := .52 * (1 - math.Cbrt(1-min(1, distance/float64(far))))
	return min(1, max(0, (amount*.88-float32(hit))/.36))
}

func bounce(position, extent float32) float32 {
	if extent <= 0 {
		return 0
	}
	cycle := float32(math.Mod(float64(position), float64(2*extent)))
	if cycle < 0 {
		cycle += 2 * extent
	}
	return extent - float32(math.Abs(float64(cycle-extent)))
}

func (s coverStyle) paint(p *ui.Painter, r ui.Rect, amount float32) {
	if amount >= 1 || r.W <= 16 || r.H <= 0 {
		return
	}
	if s.animate {
		// Draw callbacks are culled out of view; these frames only repaint.
		p.AnimationFrameRate(30)
	}
	lines := coverLines(r)
	origin, far := s.wave(r)
	t := s.seconds(p)
	p.Clip(r, 4, func() {
		area := float32(0)
		for i := range lines {
			band := coverBand(r, i, lines, s.rtl)
			area += band.W * band.H
			if s.variant == Veil {
				fade := 1 - cleared(ui.Point{X: band.X + band.W/2, Y: band.Y + band.H/2}, origin, far, amount)
				p.Fill(band, s.secondary.Alpha(.065*fade), 3.5)
				p.Stroke(band, s.ink.Alpha(.035*fade), 3.5, .5)
				phase := float32(math.Mod(float64(t/2.6), 1))
				if s.rtl {
					phase = 1 - phase
				}
				sheen := ui.Rect{X: band.X - band.W*.5 + phase*band.W*1.5, Y: band.Y, W: band.W * .5, H: band.H}
				p.Clip(band, 3.5, func() {
					p.FillGradient(sheen, ui.LinearGradient{Angle: 105, Stops: []ui.GradientStop{
						{Color: s.ink.Alpha(0), At: 0}, {Color: s.ink.Alpha(.065 * fade), At: .5}, {Color: s.ink.Alpha(0), At: 1},
					}}, 0)
				})
			} else {
				alpha := float32(.035)
				if s.hovered {
					alpha += .02
				}
				p.Fill(band, s.ink.Alpha(alpha*(1-amount)*(1-amount)), 3)
			}
		}
		if s.variant == Veil {
			return
		}
		count := min(960, max(64, int(area/6.5)))
		for i := range count {
			band := coverBand(r, i%lines, lines, s.rtl)
			size := float32(1.15)
			if noise(i*7+4) > .78 {
				size = 1.65
			}
			angle := float64(noise(i*7+2)) * 2 * math.Pi
			speed := 2.2 + noise(i*7+5)*4.6
			x := band.X + bounce(noise(i*7)*band.W+float32(math.Cos(angle))*speed*t, max(0, band.W-size))
			y := band.Y + bounce(noise(i*7+1)*band.H+float32(math.Sin(angle))*speed*t, max(0, band.H-size))
			local := cleared(ui.Point{X: x, Y: y}, origin, far, amount)
			if local >= 1 {
				continue
			}
			if local > 0 {
				dx, dy := x-origin.X, y-origin.Y
				d := max(1, float32(math.Hypot(float64(dx), float64(dy))))
				throw := (22 + 38*noise(i*7+6)) * ui.EaseOut(local)
				x, y = x+dx/d*throw, y+dy/d*throw
			}
			twinkle := .28 + .72*float32(math.Abs(math.Sin(float64(noise(i*7+3)+(.35+.8*noise(i+91))*t)*math.Pi)))
			ink := s.ink
			if i%5 == 0 {
				ink = s.secondary
			}
			p.Fill(ui.Rect{X: x, Y: y, W: size, H: size}, ink.Alpha(.85*twinkle*(1-local)*(1-local)), .3)
		}
	})
}

// paintFrost draws only synthetic word masses through a native Gaussian blur.
// Neither this layer nor its blur texture contains the concealed characters.
func (s coverStyle) paintFrost(p *ui.Painter, r ui.Rect, amount float32) {
	if amount >= 1 {
		return
	}
	lines := coverLines(r)
	origin, far := s.wave(r)
	t := s.seconds(p)
	for i := range lines {
		band := coverBand(r, i, lines, s.rtl)
		for j, x := 0, float32(4); x < band.W-4; j++ {
			width := min(18+34*noise(i*17+j), band.W-4-x)
			if width <= 0 {
				break
			}
			cx := band.X + x + width/2
			if s.rtl {
				cx = band.X + band.W - x - width/2
			}
			cx += 2.5 * float32(math.Sin(float64(t*.4+noise(j*11+i))*2*math.Pi))
			cy := band.Y + 9
			local := cleared(ui.Point{X: cx, Y: cy}, origin, far, amount)
			if local < 1 {
				dx, dy := cx-origin.X, cy-origin.Y
				d := max(1, float32(math.Hypot(float64(dx), float64(dy))))
				cx, cy = cx+dx/d*6*local, cy+dy/d*6*local
				p.Fill(ui.Rect{X: cx - width/2, Y: cy - 3.75, W: width, H: 7.5}, s.ink.Alpha(.38*(1-local)*(1-local)), 3.75)
			}
			x += width + 5 + 3*noise(i+j+37)
		}
	}
}
