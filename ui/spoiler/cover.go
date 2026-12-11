package spoiler

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type coverFrame struct {
	variant        Variant
	origin         ui.Point
	pointer        ui.Point
	ink, secondary s.Color
	surface        s.Color
	clipRadius     float32
	rtl, animate   bool
	fromPointer    bool
	hovered        bool
	epoch          time.Time
	idlePace       motion.FramePace
}

func resolveCoverColor(t *ui.Theme, c s.Color) s.Color {
	if t != nil && c.Themed() {
		return t.Resolve(c)
	}
	return c
}

func finite32(v float32) bool {
	return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0)
}

func finitePoint(pt ui.Point) ui.Point {
	if !finite32(pt.X) {
		pt.X = 0
	}
	if !finite32(pt.Y) {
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

func coverLines(r ui.Rect) int {
	if !finite32(r.H) || r.H <= 0 {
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

func (f coverFrame) paint(p *ui.Painter, r ui.Rect, amount float32, animating bool) {
	amount = uimath.Clamp01Finite(amount)
	if amount >= 1 || !finite32(r.W) || !finite32(r.H) || r.W <= 16 || r.H <= 0 {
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
		area := float32(0)
		for i := range lines {
			band := coverBand(r, i, lines, f.rtl)
			area += band.W * band.H
			if area >= 800*4.2 {
				break
			}
		}
		count := min(800, max(72, int(area/4.2)))
		hoverBoost := float32(1)
		if f.hovered {
			hoverBoost = 1.18
		}
		for i := range count {
			band := coverBand(r, i%lines, lines, f.rtl)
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
			ink := f.ink
			if tier <= .92 && i%4 == 0 {
				ink = f.secondary
			}
			alpha := min(1, baseAlpha*hoverBoost*twinkle*edgeAlpha*(1-local)*(1-local))
			if alpha <= .01 {
				continue
			}
			p.Fill(ui.Rect{X: x, Y: y, W: size, H: size}, ink.Alpha(alpha), size/2)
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
	if lines <= 0 || !finite32(visible.Y) || !finite32(visible.H) || visible.H <= 0 {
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
	if !paintutil.VisibleOverlap(r, visible) || !finite32(r.W) || !finite32(r.H) || r.W <= 16 || r.H <= 0 {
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
		fade := 1 - cleared(ui.Point{X: band.X + band.W/2, Y: band.Y + band.H/2}, origin, far, amount)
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

func (f coverFrame) paintVeil(p *ui.Painter, r, visible ui.Rect, lines int, origin ui.Point, far, amount, t float32) {
	clearInk := paintutil.TransparentOf(f.ink)
	f.emitVeil(r, visible, lines, origin, far, amount, t, func(d veilBandDraw) {
		p.Fill(d.band, d.fill, d.radius)
		p.Border(d.band, d.border, .5, d.radius)
		p.Clip(d.band, d.radius, func() {
			stops := [3]ui.GradientStop{
				{Color: clearInk, At: 0},
				{Color: d.sheenCenter, At: .5},
				{Color: clearInk, At: 1},
			}
			p.FillGradient(d.sheen, ui.LinearGradient{Angle: 108, Stops: stops[:]}, 0)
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
	if !paintutil.VisibleOverlap(r, visible) || !finite32(r.W) || !finite32(r.H) || r.W <= 16 || r.H <= 0 {
		return
	}
	ptr := finitePoint(f.pointer)
	px, py := r.X+ptr.X, r.Y+ptr.Y
	diamondFar := max(1, max(origin.X-r.X, r.X+r.W-origin.X)+max(origin.Y-r.Y, r.Y+r.H-origin.Y))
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
						alpha *= fade * fade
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
	if !paintutil.VisibleOverlap(r, visible) || !finite32(r.W) || !finite32(r.H) || r.W <= 16 || r.H <= 0 {
		return
	}
	first, last := visibleBandRange(r, visible, lines, frostBlurMargin)
	for i := first; i < last; i++ {
		band := coverBand(r, i, lines, f.rtl)
		fade := 1 - cleared(ui.Point{X: band.X + band.W/2, Y: band.Y + band.H/2}, origin, far, amount)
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
	if amount >= 1 || !finite32(r.W) || !finite32(r.H) || r.W <= 16 || r.H <= 0 {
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

func sameNativeTheme(refNative, paintTheme *ui.Theme, winActive bool) bool {
	if refNative == paintTheme {
		return true
	}
	if refNative == nil || paintTheme == nil {
		return false
	}
	if *refNative == *paintTheme {
		return true
	}
	ca, cb := *refNative, *paintTheme
	var unset s.Color
	// Tokens.Native forces DisableAutoDimming = true and fills unset BorderStrong.
	ca.DisableAutoDimming, cb.DisableAutoDimming = false, false
	if !cb.BorderStrong.IsSet() {
		ca.BorderStrong = unset
	}
	if !ca.BorderStrong.IsSet() {
		cb.BorderStrong = unset
	}
	// Inactive windows dim Accent/AccentHover/AccentPressed/Selection on paintTheme.
	if !winActive && (ca.InactiveAccent.IsSet() || cb.InactiveAccent.IsSet()) {
		ca.Accent, ca.AccentHover, ca.AccentPressed, ca.Selection = unset, unset, unset, unset
		cb.Accent, cb.AccentHover, cb.AccentPressed, cb.Selection = unset, unset, unset, unset
	}
	return ca == cb
}

func nativeTokensFor(t *ui.Theme, prefs ui.Preferences) *theme.Tokens {
	if t == nil {
		return theme.ResolveOptions(theme.AppearanceOptions{
			Mode:         theme.AppearanceLight,
			HighContrast: prefs.HighContrast,
		}, prefs.ReduceTransparency)
	}
	tok := theme.TokensPtrFor(t)
	if prefs.HighContrast && !tok.HighContrast {
		hc := *t
		if hc.FocusRingWidth < 3 {
			hc.FocusRingWidth = 3
		}
		hc.Scrollbar = hc.TextMuted
		return theme.TokensPtrFor(&hc)
	}
	return tok
}

func resolveLiveTokens(p *ui.Painter, tok *theme.Tokens, overrideRaw *ui.Theme, winActive bool) (*theme.Tokens, bool) {
	pt := p.Theme()
	var ref *ui.Theme
	if overrideRaw != nil {
		ref = overrideRaw
	} else if tok != nil {
		ref = tok.Native
	}
	if tok != nil && sameNativeTheme(ref, pt, winActive) {
		return tok, false
	}
	return nativeTokensFor(pt, p.Preferences()), true
}
