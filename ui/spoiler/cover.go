package spoiler

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/motion"
)

type coverFrame struct {
	variant        Variant
	origin         ui.Point
	pointer        ui.Point
	ink, secondary s.Color
	surface        s.Color
	clipRadius     float32
	rtl, animate   bool
	coverFloor     float32
	fromPointer    bool
	hovered        bool
	epoch          time.Time
	idlePace       motion.FramePace
}

func finitePoint(pt ui.Point) ui.Point {
	if !uimath.IsFinite(pt.X) {
		pt.X = 0
	}
	if !uimath.IsFinite(pt.Y) {
		pt.Y = 0
	}
	return pt
}

func noise(n int) float32 {
	x := uint32(n+1) * 0x9e3779b9
	x ^= x >> 16
	x *= 0x85ebca6b
	x ^= x >> 13
	return float32(x&65535) / 65535
}

func grainSeed(line, k int) int {
	h := uint32(line+1)*0x9e3779b9 ^ uint32(k+1)*0x85ebca6b
	h ^= h >> 16
	return int(h & 0x0fffffff)
}

const (
	coverBandTop     = 7
	coverBandHeight  = 14
	coverBandStep    = 20
	grainThrowMargin = float32(60)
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

func coverLines(r ui.Rect) int {
	if !uimath.IsFinite(r.H) || r.H <= 0 {
		return 1
	}
	return max(1, int((r.H-8)/coverBandStep+.5))
}

func (f coverFrame) seconds(p *ui.Painter) float32 {
	if !f.animate {
		return 0
	}
	return float32(max(0, p.Now().Sub(f.epoch)).Seconds())
}

func (f coverFrame) wave(r ui.Rect) (ui.Point, float32) {
	at := ui.Point{X: 8, Y: 14}
	if f.rtl {
		at.X = r.W - 8
	}
	if f.fromPointer {
		at = finitePoint(f.origin)
	}
	at.X, at.Y = min(r.W, max(0, at.X)), min(r.H, max(0, at.Y))
	far := math.Hypot(float64(max(at.X, r.W-at.X)), float64(max(at.Y, r.H-at.Y)))
	return ui.Point{X: r.X + at.X, Y: r.Y + at.Y}, max(1, float32(far))
}

// A 54% front crosses the cover, whose remaining 46% fade runs locally.
// Inverting the cubic front keeps this deterministic without retained particles.
func cleared(at, origin ui.Point, far, amount, coverFloor float32) float32 {
	if amount <= 0 {
		return 0
	}
	distance := math.Hypot(float64(at.X-origin.X), float64(at.Y-origin.Y))
	hit := .54 * (1 - math.Cbrt(1-min(1, distance/float64(far))))
	return (1 - coverFloor) * min(1, max(0, (amount-float32(hit))/.46))
}

func smoothEdgeFade(pos, size, margin float32) float32 {
	if size <= 0 || margin <= 0 {
		return 1
	}
	left := min(1, max(0, pos/margin))
	right := min(1, max(0, (size-pos)/margin))
	return min(left, right)
}

func (f coverFrame) paint(p *ui.Painter, r ui.Rect, amount float32, animating bool) {
	amount = uimath.Clamp01Finite(amount)
	if (amount >= 1 && f.coverFloor == 0) || !uimath.IsFinite(r.W) || !uimath.IsFinite(r.H) || r.W <= 16 || r.H <= 0 {
		return
	}
	if f.animate && !animating && amount <= 0 {
		motion.RequestFrame(p, f.idlePace)
	}
	lines := coverLines(r)
	origin, far := f.wave(r)
	t := f.seconds(p)
	visible := p.Visible()
	p.Clip(r, f.clipRadius, func() {
		if f.variant == Pixel {
			f.paintPixel(p, r, visible, lines, origin, amount, t)
			return
		}
		if f.variant == Veil {
			f.paintVeil(p, r, visible, lines, origin, far, amount, t)
			return
		}
		if f.hovered {
			hoverFade := (1 - amount) * (1 - amount)
			first, last := visibleBandRange(r, visible, lines, 0)
			for i := first; i < last; i++ {
				band := coverBand(r, i, lines, f.rtl)
				p.Fill(band, f.ink.Alpha(.032*hoverFade), band.H/2)
			}
		}
		grainMargin := float32(0)
		if amount > 0 {
			grainMargin = grainThrowMargin
		}
		first, last := visibleBandRange(r, visible, lines, grainMargin)
		if last <= first {
			return
		}
		fullW := max(0, r.W-16)
		if fullW <= 0 {
			return
		}
		// Allocate a scroll- and transition-stable per-line speck quota from the
		// fixed viewport capacity (including throw margin) so shared full lines
		// never drop specks across band boundaries or animation onset, while
		// keeping total emitted specks bounded at 800.
		extBands := int(math.Ceil(float64(visible.H+2*grainThrowMargin)/coverBandStep)) + 1
		capBands := max(1, min(lines, extBands))
		specksPerDIP := min(float32(coverBandHeight)/4.2, float32(800)/(float32(capBands)*fullW))
		hoverBoost := float32(1)
		if f.hovered {
			hoverBoost = 1.18
		}
		// During concealment, keep returning particles close to the bands
		// instead of throwing the visible silhouette outside the clip.
		spread := (1 - f.coverFloor) * (1 - f.coverFloor)
		remaining := 800
		for line := first; line < last && remaining > 0; line++ {
			band := coverBand(r, line, lines, f.rtl)
			lineCount := max(1, int(band.W*specksPerDIP))
			if lines == 1 {
				lineCount = min(800, max(72, lineCount))
			}
			if lineCount > remaining {
				lineCount = remaining
			}
			remaining -= lineCount
			for k := range lineCount {
				base := grainSeed(line, k)
				tier := noise(base + 4)
				var size, baseAlpha float32
				switch {
				case tier > .92:
					size = 2.3 + .5*noise(base+8)
					baseAlpha = .76
				case tier > .60:
					size = 1.65 + .45*noise(base+8)
					baseAlpha = .58
				default:
					size = 1.05 + .35*noise(base+8)
					baseAlpha = .36
				}
				anchorX := noise(base) * max(1, band.W-size)
				anchorY := noise(base+1) * max(1, band.H-size)
				phase1 := float64(noise(base+2)) * 2 * math.Pi
				phase2 := float64(noise(base+5)) * 2 * math.Pi
				freq := 1.1 + float64(noise(base+9))*1.4
				driftX := (2.2 + 2.8*noise(base+10)) * float32(math.Sin(float64(t)*freq+phase1))
				driftY := (1.4 + 2.0*noise(base+11)) * float32(math.Cos(float64(t)*freq*.78+phase2))
				localX := min(max(0, anchorX+driftX), max(0, band.W-size))
				localY := min(max(0, anchorY+driftY), max(0, band.H-size))
				x := band.X + localX
				y := band.Y + localY
				local := float32(0)
				if amount > 0 {
					local = cleared(ui.Point{X: x, Y: y}, origin, far, amount, f.coverFloor)
					if local >= 1 {
						continue
					}
				}
				edgeAlpha := smoothEdgeFade(localX+size/2, band.W, 10)
				if local > 0 {
					eased := ui.EaseOut(local) * spread
					dx, dy := x-origin.X, y-origin.Y
					d := max(1, float32(math.Hypot(float64(dx), float64(dy))))
					throw := (18 + 30*noise(base+6)) * eased
					// Add slight tangential curl and upward lift so particles disperse organically.
					curl := (noise(base+12) - .5) * 14 * eased
					x += dx/d*throw - dy/d*curl
					y += dy/d*throw + dx/d*curl - 5*eased
					size *= 1 - .35*eased
				}
				twinkle := .42 + .58*float32(math.Sin(float64(noise(base+3)*2*math.Pi)+float64(t)*(1.4+2.2*float64(noise(base+13))))*.5+.5)
				ink := f.ink
				if tier <= .92 && k%4 == 0 {
					ink = f.secondary
				}
				alpha := min(1, baseAlpha*hoverBoost*twinkle*edgeAlpha*(1-local)*(1-local))
				if alpha <= .01 {
					continue
				}
				p.Fill(ui.Rect{X: x, Y: y, W: size, H: size}, ink.Alpha(alpha), size/2)
			}
		}
	})
}

const (
	pixelPitch      = float32(4)
	pixelCellSize   = float32(3)
	pixelHoverRange = float32(32)
	veilBandMargin  = float32(1)
	frostBlurMargin = float32(20)
)

func visibleBandRange(r, visible ui.Rect, lines int, margin float32) (first, last int) {
	if lines <= 0 || !uimath.IsFinite(visible.Y) || !uimath.IsFinite(visible.H) || visible.H <= 0 {
		return 0, 0
	}
	bandTop := r.Y + coverBandTop
	visTop := visible.Y - margin
	visBottom := visible.Y + visible.H + margin
	first = max(0, int(math.Floor(float64((visTop-bandTop-coverBandHeight)/coverBandStep)))+1)
	last = min(lines, int(math.Ceil(float64((visBottom-bandTop)/coverBandStep))))
	if last < first {
		return 0, 0
	}
	return first, last
}

type veilBandDraw struct {
	line        int
	band        ui.Rect
	radius      float32
	fill        s.Color
	border      s.Color
	sheen       ui.Rect
	sheenCenter s.Color
}

func (f coverFrame) emitVeil(r, visible ui.Rect, lines int, origin ui.Point, far, amount, t float32, emit func(veilBandDraw)) {
	if !paintutil.VisibleOverlap(r, visible) || !uimath.IsFinite(r.W) || !uimath.IsFinite(r.H) || r.W <= 16 || r.H <= 0 {
		return
	}
	first, last := visibleBandRange(r, visible, lines, veilBandMargin)
	baseAlpha := float32(.22)
	borderAlpha := float32(.07)
	sheenAlpha := float32(.045)
	if f.hovered {
		baseAlpha = .28
		borderAlpha = .11
		sheenAlpha = .075
	}
	phase := float32(math.Mod(float64(t/4.2), 1))
	if f.rtl {
		phase = 1 - phase
	}
	for i := first; i < last; i++ {
		band := coverBand(r, i, lines, f.rtl)
		fade := 1 - cleared(ui.Point{X: band.X + band.W/2, Y: band.Y + band.H/2}, origin, far, amount, f.coverFloor)
		if fade <= 0 {
			continue
		}
		sheenW := band.W * .85
		emit(veilBandDraw{
			line:        i,
			band:        band,
			radius:      band.H / 2,
			fill:        f.surface.Alpha(baseAlpha * fade),
			border:      f.ink.Alpha(borderAlpha * fade),
			sheen:       ui.Rect{X: band.X - sheenW + phase*(band.W+sheenW), Y: band.Y, W: sheenW, H: band.H},
			sheenCenter: f.ink.Alpha(sheenAlpha * fade),
		})
	}
}

var veilSheenLayers = []float32{1.0, .74, .48, .24}

func (f coverFrame) paintVeil(p *ui.Painter, r, visible ui.Rect, lines int, origin ui.Point, far, amount, t float32) {
	// Feathered layered fills approximate the soft sheen without per-band
	// gradient stop slices or boxed gradient interface allocations.
	layerScale := float32(1) / float32(len(veilSheenLayers))
	f.emitVeil(r, visible, lines, origin, far, amount, t, func(d veilBandDraw) {
		p.Fill(d.band, d.fill, d.radius)
		p.Border(d.band, d.border, .5, d.radius)
		if d.sheenCenter.A == 0 || d.sheen.W <= 0 || d.sheen.X+d.sheen.W <= d.band.X || d.sheen.X >= d.band.X+d.band.W {
			return
		}
		layerColor := d.sheenCenter.Alpha(layerScale)
		if layerColor.A == 0 {
			return
		}
		p.Clip(d.band, d.radius, func() {
			cx := d.sheen.X + d.sheen.W/2
			for _, frac := range veilSheenLayers {
				w := d.sheen.W * frac
				p.Fill(ui.Rect{X: cx - w/2, Y: d.sheen.Y, W: w, H: d.sheen.H}, layerColor, d.radius)
			}
		})
	})
}

func pixelBandGrid(band, visible ui.Rect) (rows, firstCol, lastCol int, offsetX, offsetY float32) {
	cols := int(band.W / pixelPitch)
	rows = max(1, int((band.H+1)/pixelPitch))
	offsetX = band.X + (band.W-float32(cols)*pixelPitch+1)/2
	offsetY = band.Y + (band.H-float32(rows)*pixelPitch+1)/2
	firstCol = max(0, int(math.Floor(float64((visible.X-offsetX-pixelCellSize)/pixelPitch)))+1)
	lastCol = min(cols, int(math.Ceil(float64((visible.X+visible.W-offsetX)/pixelPitch))))
	return rows, firstCol, lastCol, offsetX, offsetY
}

func (f coverFrame) emitPixel(
	r, visible ui.Rect,
	lines int,
	origin ui.Point,
	amount, t float32,
	emitHover func(band ui.Rect, color s.Color),
	emitCell func(cell ui.Rect, color s.Color),
) {
	if !paintutil.VisibleOverlap(r, visible) || !uimath.IsFinite(r.W) || !uimath.IsFinite(r.H) || r.W <= 16 || r.H <= 0 {
		return
	}
	ptr := finitePoint(f.pointer)
	px, py := r.X+ptr.X, r.Y+ptr.Y
	var diamondFar float32
	if amount > 0 {
		diamondFar = max(1, max(origin.X-r.X, r.X+r.W-origin.X)+max(origin.Y-r.Y, r.Y+r.H-origin.Y))
	}
	// Skip entire bands outside the clip before doing any cell work.
	first, last := visibleBandRange(r, visible, lines, 0)
	phase := float32(math.Mod(float64(t/3.6), 1))
	if f.rtl {
		phase = 1 - phase
	}
	for i := first; i < last; i++ {
		band := coverBand(r, i, lines, f.rtl)
		if f.hovered && emitHover != nil {
			hoverFade := (1 - amount) * (1 - amount)
			emitHover(band, f.ink.Alpha(.032*hoverFade))
		}
		rows, firstCol, lastCol, offsetX, offsetY := pixelBandGrid(band, visible)
		if lastCol <= firstCol {
			continue
		}
		sweepX := band.X + phase*band.W
		for row := range rows {
			y := offsetY + float32(row)*pixelPitch
			if y+pixelCellSize <= visible.Y || y >= visible.Y+visible.H {
				continue
			}
			for col := firstCol; col < lastCol; col++ {
				x := offsetX + float32(col)*pixelPitch
				cx, cy := x+pixelCellSize/2, y+pixelCellSize/2
				idx := i*4096 + row*512 + col
				n1 := noise(idx*7 + 1)
				n2 := noise(idx*7 + 3)
				local := float32(0)
				if amount > 0 {
					// Diamond front with subtle per-cell decode jitter.
					dist := float32(math.Abs(float64(cx-origin.X)) + math.Abs(float64(cy-origin.Y)))
					hit := .50*(1-float32(math.Cbrt(float64(1-min(1, dist/diamondFar))))) + n1*.12
					local = min(1, max(0, (amount-hit)/.38))
					if local >= 1 && f.coverFloor == 0 {
						continue
					}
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
				if f.hovered {
					near := 1 - float32(math.Hypot(float64(cx-px), float64(cy-py)))/pixelHoverRange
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
						alpha *= max(f.coverFloor, fade*fade)
					}
				}
				if alpha <= .01 {
					continue
				}
				ink := f.ink
				if n2 > .68 && local == 0 {
					ink = f.secondary
				}
				emitCell(ui.Rect{X: x, Y: y, W: pixelCellSize, H: pixelCellSize}, ink.Alpha(min(.88, alpha)))
			}
		}
	}
}

func (f coverFrame) paintPixel(p *ui.Painter, r, visible ui.Rect, lines int, origin ui.Point, amount, t float32) {
	f.emitPixel(r, visible, lines, origin, amount, t,
		func(band ui.Rect, color s.Color) { p.Fill(band, color, band.H/2) },
		func(cell ui.Rect, color s.Color) { p.Fill(cell, color, 0) },
	)
}

type frostBandDraw struct {
	line  int
	band  ui.Rect
	blobs [3]frostBlobDraw
}

type frostBlobDraw struct {
	rect  ui.Rect
	color s.Color
}

func (f coverFrame) emitFrost(r, visible ui.Rect, lines int, origin ui.Point, far, amount, t float32, emit func(frostBandDraw)) {
	if !paintutil.VisibleOverlap(r, visible) || !uimath.IsFinite(r.W) || !uimath.IsFinite(r.H) || r.W <= 16 || r.H <= 0 {
		return
	}
	first, last := visibleBandRange(r, visible, lines, frostBlurMargin)
	for i := first; i < last; i++ {
		band := coverBand(r, i, lines, f.rtl)
		fade := 1 - cleared(ui.Point{X: band.X + band.W/2, Y: band.Y + band.H/2}, origin, far, amount, f.coverFloor)
		if fade <= 0 {
			continue
		}
		out := frostBandDraw{line: i, band: band}
		for j := range out.blobs {
			n := noise(i*19 + j*7)
			w := band.W * (.38 + .22*n)
			h := band.H * .9
			travel := max(0, band.W-w*.6)
			px := band.X - w*.2 + travel*(.5+.5*float32(math.Sin(float64(t)*.35+float64(n)*6.28)))
			py := band.Y + (band.H-h)/2 + float32(math.Cos(float64(t)*.45+float64(j)*2.1))
			color := f.ink
			alpha := float32(.16)
			if j == 1 {
				color = f.secondary
				alpha = .13
			} else if j == 2 {
				color = f.secondary
				alpha = .15
			}
			out.blobs[j] = frostBlobDraw{
				rect:  ui.Rect{X: px, Y: py, W: w, H: h},
				color: color.Alpha(alpha * fade * fade),
			}
		}
		emit(out)
	}
}

// paintFrost draws soft drifting ambient blobs through a heavy native Gaussian
// blur, producing a continuous frosted-glass texture without discrete pills.
func (f coverFrame) paintFrost(p *ui.Painter, r ui.Rect, amount float32, animating bool) {
	amount = uimath.Clamp01Finite(amount)
	if (amount >= 1 && f.coverFloor == 0) || !uimath.IsFinite(r.W) || !uimath.IsFinite(r.H) || r.W <= 16 || r.H <= 0 {
		return
	}
	if f.animate && !animating && amount <= 0 {
		motion.RequestFrame(p, f.idlePace)
	}
	lines := coverLines(r)
	origin, far := f.wave(r)
	t := f.seconds(p)
	f.emitFrost(r, p.Visible(), lines, origin, far, amount, t, func(d frostBandDraw) {
		p.Clip(d.band, d.band.H/2, func() {
			for _, blob := range d.blobs {
				p.Fill(blob.rect, blob.color, blob.rect.H/2)
			}
		})
	})
}
