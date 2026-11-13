package spoiler

import (
	"math"

	"github.com/egoist/mygo/ui"
)

func noise(n int) float32 {
	x := uint32(n+1) * 0x9e3779b9
	x ^= x >> 16
	x *= 0x85ebca6b
	x ^= x >> 13
	return float32(x&65535) / 65535
}

func paintCover(p *ui.Painter, r ui.Rect, origin ui.Point, amount float32, variant Variant, ink ui.Color, rtl bool) {
	if amount >= 1 {
		return
	}
	cover := r
	if cover.W <= 0 || cover.H <= 0 {
		return
	}
	alpha := (1 - amount) * (1 - amount)
	p.Fill(cover, ink.Alpha(.07*alpha), 4)
	p.Clip(cover, 4, func() {
		if variant == Veil {
			for i := range 3 {
				w := cover.W * (.62 - float32(i)*.13)
				x := cover.X + 10 + amount*cover.W*.3
				if rtl {
					x = cover.X + cover.W - w + 10 - amount*cover.W*.3
				}
				y := cover.Y + cover.H/2 - 5 + float32(i)*4
				p.Fill(ui.Rect{X: x, Y: y, W: max(0, w-20), H: 1.5}, ink.Alpha(.23*alpha), 1)
			}
			return
		}
		cx, cy := r.X+origin.X, r.Y+origin.Y
		if origin == (ui.Point{}) {
			cx, cy = cover.X+cover.W/2, cover.Y+cover.H/2
		}
		// Bounded deterministic grain avoids idle timers, random allocations and
		// density growth on long revealed paragraphs during the finite exit.
		count := min(360, max(24, int(cover.W*cover.H/18)))
		for i := range count {
			x := cover.X + noise(i*4)*cover.W
			y := cover.Y + noise(i*4+1)*cover.H
			if amount != 0 {
				dx, dy := x-cx, y-cy
				d := max(1, float32(math.Hypot(float64(dx), float64(dy))))
				distance := amount * (14 + noise(i*4+2)*24)
				x += dx / d * distance
				y += dy / d * distance
			}
			size := .8 + noise(i*4+3)*.9
			p.Fill(ui.Rect{X: x, Y: y, W: size, H: size}, ink.Alpha((.3+.5*noise(i+91))*alpha), size/2)
		}
	})
}
