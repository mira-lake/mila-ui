package working

import (
	"github.com/mira-lake/mila-ui/ui/motion"
	"image"
	"image/color"
	"math"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
)

const (
	workingMoonTile      = 64
	workingMoonCols      = 8
	workingMoonRows      = 8
	workingMoonFrames    = workingMoonCols * workingMoonRows
	workingMoonFullFrame = workingMoonFrames / 2
	workingMoonPeriod    = 3200 * time.Millisecond
)

type moonPixel struct {
	inside    bool
	nx, ny    float64
	nz        float64
	bnx, bny  float64
	bnz       float64
	albedo    float64
	coverage  float64
	haloDark  float64
	haloLight float64
	rimX      float64
	rimY      float64
}

var (
	workingMoonSurface = sync.OnceValue(buildWorkingMoonSurface)
	workingMoonDark    = sync.OnceValue(func() *ui.Bitmap { return buildWorkingMoonSheet(true) })
	workingMoonLight   = sync.OnceValue(func() *ui.Bitmap { return buildWorkingMoonSheet(false) })
)

// The sprite sheet advances every 50 ms.
func workingMoonPace(c *ui.Context) motion.FramePace {
	return motion.PaceOf(c, motion.CadenceAmbient).Cap(20)
}

func drawWorkingMoon(p *ui.Painter, pace motion.FramePace, mark ui.Rect, dark, active bool) {
	frame := workingMoonFullFrame
	if active {
		frame = int(paintutil.CyclePhase(p.Now(), workingMoonPeriod)*workingMoonFrames) % workingMoonFrames
		motion.RequestFrame(p, pace)
	}
	var sheet *ui.Bitmap
	if dark {
		sheet = workingMoonDark()
	} else {
		sheet = workingMoonLight()
	}
	col := frame % workingMoonCols
	row := frame / workingMoonCols
	src := ui.Rect{
		X: float32(col * workingMoonTile),
		Y: float32(row * workingMoonTile),
		W: workingMoonTile,
		H: workingMoonTile,
	}
	p.ImageRegion(sheet, src, mark, ui.ImageOptions{})
}

func buildWorkingMoonSheet(dark bool) *ui.Bitmap {
	surface := workingMoonSurface()
	img := image.NewRGBA(image.Rect(0, 0, workingMoonCols*workingMoonTile, workingMoonRows*workingMoonTile))
	for frame := range workingMoonFrames {
		ox := (frame % workingMoonCols) * workingMoonTile
		oy := (frame / workingMoonCols) * workingMoonTile
		renderWorkingMoonFrame(img, ox, oy, surface, float64(frame)/workingMoonFrames, dark)
	}
	return ui.NewBitmap(img)
}

func renderWorkingMoonFrame(img *image.RGBA, ox, oy int, surface []moonPixel, phase float64, dark bool) {
	angle := phase * 2 * math.Pi
	sx := math.Sin(angle)
	sz := -math.Cos(angle)
	const tilt = 0.16 // ~9 deg subtle astronomical cant
	ct, st := math.Cos(tilt), math.Sin(tilt)
	lx := sx * ct
	ly := sx*st - 0.08
	lz := sz
	invL := 1 / math.Sqrt(lx*lx+ly*ly+lz*lz)
	lx, ly, lz = lx*invL, ly*invL, lz*invL

	for py := range workingMoonTile {
		for px := range workingMoonTile {
			pxData := surface[py*workingMoonTile+px]
			haloW := pxData.haloLight
			if dark {
				haloW = pxData.haloDark
			}
			if pxData.coverage <= 0 && haloW <= 0 {
				continue
			}

			var r, g, b, a float64
			if pxData.inside && pxData.coverage > 0 {
				sr, sg, sb := shadeMoonSurface(pxData, lx, ly, lz, dark)
				r, g, b, a = sr, sg, sb, pxData.coverage
			}

			if haloW > 0 {
				hr, hg, hb, ha := shadeMoonHalo(pxData, haloW, lx, ly, lz, dark)
				if ha > 0 {
					outA := a + ha*(1-a)
					if outA > 0 {
						r = (r*a + hr*ha*(1-a)) / outA
						g = (g*a + hg*ha*(1-a)) / outA
						b = (b*a + hb*ha*(1-a)) / outA
						a = outA
					}
				}
			}

			if a <= 0 {
				continue
			}
			img.SetRGBA(ox+px, oy+py, premulRGBA(r, g, b, a))
		}
	}
}

func shadeMoonSurface(px moonPixel, lx, ly, lz float64, dark bool) (float64, float64, float64) {
	bumpDot := px.bnx*lx + px.bny*ly + px.bnz*lz
	macroDot := px.nx*lx + px.ny*ly + px.nz*lz

	// Preserve clean spherical terminator curvature while letting crater & mare
	// micro-relief break softly along the grazing twilight band.
	ndotl := 0.68*bumpDot + 0.32*macroDot
	term := smoothstep(-0.055, 0.125, ndotl)

	posDot := max(0.0, ndotl)
	// Lommel-Seeliger + soft Lambert gives matte, luminous lunar regolith
	// that gleams cleanly across the lit disk without looking like glossy plastic.
	lommel := posDot / (posDot + 0.42*px.nz + 0.09)
	diffuse := 0.70*lommel + 0.30*math.Pow(posDot, 0.72)

	if dark {
		// Soft velvety limb darkening keeps the full moon unmistakably spherical.
		limb := 0.64 + 0.36*math.Pow(px.nz, 0.38)
		lit := term * (0.20 + 1.16*diffuse) * limb * px.albedo
		// Deep velvety charcoal-obsidian shadow hemisphere with faint earthshine
		// so the dark half separates organically from dark bar surfaces.
		earthshine := (0.118 + 0.058*px.albedo) * (0.76 + 0.24*px.nz)
		lum := earthshine*(1-term) + math.Max(earthshine, lit)
		// Subtle cool graphite shadow transitioning into luminous pearl-silver highlights.
		t := uimath.Clamp01(lum)
		r := uimath.Clamp01(lum * (0.945 + 0.050*t))
		g := uimath.Clamp01(lum * (0.960 + 0.038*t))
		b := uimath.Clamp01(lum * (0.992 + 0.008*t))
		return r, g, b
	}

	// Light theme: luminous silver highlands with clear mare detail, deep slate
	// shadow hemisphere, and subtle limb shading for jewel-like edge definition.
	limb := 0.56 + 0.44*math.Pow(px.nz, 0.44)
	albedo := uimath.Clamp01(0.08 + 0.96*px.albedo)
	lit := term * (0.20 + 1.12*diffuse) * limb * albedo
	earthshine := (0.155 + 0.080*px.albedo) * (0.72 + 0.28*px.nz)
	lum := earthshine*(1-term) + math.Max(earthshine, lit)
	// Gentle cool-slate darkening right along the outer 12% limb keeps full moon
	// crisp against bright white bars without an artificial outline.
	edge := math.Pow(1-px.nz, 4.0) * 0.28
	lum = uimath.Clamp01(lum * (1 - edge))
	t := uimath.Clamp01(lum)
	r := uimath.Clamp01(lum * (0.895 + 0.095*t))
	g := uimath.Clamp01(lum * (0.928 + 0.068*t))
	b := uimath.Clamp01(lum * (0.988 + 0.012*t))
	return r, g, b
}

func shadeMoonHalo(px moonPixel, weight, lx, ly, lz float64, dark bool) (float64, float64, float64, float64) {
	rimDot := px.rimX*lx + px.rimY*ly + 0.16*lz
	rimLit := smoothstep(-0.15, 0.40, rimDot)
	if dark {
		// Restrained atmospheric moonlight bloom around the illuminated arc only.
		alpha := weight * (0.012 + 0.135*rimLit)
		return 0.92, 0.95, 1.00, alpha
	}
	// Hair-fine translucent cool-slate contact rim on light surfaces.
	alpha := weight * (0.14 + 0.10*rimLit)
	return 0.24, 0.29, 0.39, alpha
}

func buildWorkingMoonSurface() []moonPixel {
	const (
		center = float64(workingMoonTile) / 2
		radius = 28.4
	)
	surface := make([]moonPixel, workingMoonTile*workingMoonTile)
	for py := range workingMoonTile {
		for px := range workingMoonTile {
			dx := float64(px) + 0.5 - center
			dy := float64(py) + 0.5 - center
			dist := math.Hypot(dx, dy)
			u := dx / radius
			v := dy / radius
			r2 := u*u + v*v

			var cell moonPixel
			if dist > 0 {
				cell.rimX = dx / dist
				cell.rimY = dy / dist
			}
			// Smooth subpixel anti-aliasing on the sphere silhouette.
			cell.coverage = smoothstep(radius+0.7, radius-0.7, dist)
			// Dark theme: soft 3px outer moonlight bloom outside the lit limb.
			if dist >= radius-0.8 && dist <= radius+3.0 {
				t := uimath.Clamp01(1 - (dist-(radius-0.3))/3.3)
				cell.haloDark = t * t
			}
			// Light theme: tight 1.1px crisp silhouette definition ring (no smudge).
			if dist >= radius-0.6 && dist <= radius+1.15 {
				t := uimath.Clamp01(1 - (dist-(radius-0.2))/1.35)
				cell.haloLight = t * t
			}
			if r2 < 1.04 {
				cu, cv := u, v
				if r2 > 0.999 {
					s := math.Sqrt(0.999 / r2)
					cu, cv = u*s, v*s
					r2 = 0.999
				}
				nz := math.Sqrt(1 - r2)
				cell.inside = true
				cell.nx, cell.ny, cell.nz = cu, cv, nz

				albedo, height := sampleLunarTerrain(cu, cv, nz)
				cell.albedo = albedo

				const eps = 0.026
				_, hx := sampleLunarTerrain(cu+eps, cv, math.Sqrt(max(0.001, 1-(cu+eps)*(cu+eps)-cv*cv)))
				_, hy := sampleLunarTerrain(cu, cv+eps, math.Sqrt(max(0.001, 1-cu*cu-(cv+eps)*(cv+eps))))
				gx := (hx - height) / eps
				gy := (hy - height) / eps
				const bump = 0.19
				bnx := cu - gx*bump
				bny := cv - gy*bump
				bnz := nz
				invB := 1 / math.Sqrt(bnx*bnx+bny*bny+bnz*bnz)
				cell.bnx, cell.bny, cell.bnz = bnx*invB, bny*invB, bnz*invB
			}
			surface[py*workingMoonTile+px] = cell
		}
	}
	return surface
}

type lunarFeature struct {
	x, y     float64
	rx, ry   float64
	rot      float64
	strength float64
}

// Near-side lunar maria in spherical disk coordinates (x right, y down).
// Distinct dark basalt basins frame luminous central and southern highlands so
// the Moon reads crisply even at 18–20 DIP.
var lunarMaria = [...]lunarFeature{
	// Oceanus Procellarum (broad western dark basin)
	{x: -0.54, y: -0.02, rx: 0.34, ry: 0.48, rot: -0.20, strength: 0.46},
	// Mare Imbrium (iconic upper-left basin)
	{x: -0.28, y: -0.34, rx: 0.28, ry: 0.24, rot: 0.18, strength: 0.54},
	// Mare Frigoris (northern band)
	{x: -0.06, y: -0.66, rx: 0.36, ry: 0.10, rot: -0.05, strength: 0.30},
	// Mare Serenitatis (upper-right basin)
	{x: 0.22, y: -0.32, rx: 0.21, ry: 0.19, rot: -0.14, strength: 0.52},
	// Mare Tranquillitatis (mid-right basin)
	{x: 0.38, y: 0.02, rx: 0.25, ry: 0.21, rot: 0.26, strength: 0.56},
	// Mare Fecunditatis & Nectaris (lower-right basins)
	{x: 0.52, y: 0.26, rx: 0.18, ry: 0.20, rot: -0.20, strength: 0.42},
	// Mare Crisium (compact dark oval near upper-right limb)
	{x: 0.67, y: -0.19, rx: 0.12, ry: 0.15, rot: 0.12, strength: 0.56},
	// Mare Nubium & Humorum (lower-left mid basins)
	{x: -0.30, y: 0.32, rx: 0.24, ry: 0.17, rot: -0.28, strength: 0.36},
}

type lunarCrater struct {
	x, y   float64
	r      float64
	depth  float64
	bright float64
}

var lunarCraters = [...]lunarCrater{
	// Tycho (bright southern highland crater)
	{x: -0.10, y: 0.60, r: 0.12, depth: 0.24, bright: 0.20},
	// Copernicus (bright ejecta near western edge of central highlands)
	{x: -0.30, y: -0.06, r: 0.10, depth: 0.20, bright: 0.16},
	// Kepler
	{x: -0.52, y: -0.04, r: 0.08, depth: 0.16, bright: 0.11},
	// Aristarchus
	{x: -0.60, y: -0.32, r: 0.08, depth: 0.16, bright: 0.14},
	// Plato (dark-floored northern crater)
	{x: -0.14, y: -0.60, r: 0.09, depth: 0.22, bright: -0.08},
	// Clavius & southern highland craters
	{x: -0.16, y: 0.78, r: 0.13, depth: 0.22, bright: 0.08},
	{x: 0.24, y: 0.54, r: 0.11, depth: 0.20, bright: 0.10},
	{x: 0.08, y: 0.34, r: 0.09, depth: 0.16, bright: 0.06},
	// Eastern highland craters
	{x: 0.44, y: -0.44, r: 0.10, depth: 0.18, bright: 0.07},
	{x: 0.56, y: 0.48, r: 0.09, depth: 0.16, bright: 0.06},
	{x: 0.14, y: -0.06, r: 0.08, depth: 0.14, bright: 0.07},
	{x: -0.04, y: -0.28, r: 0.08, depth: 0.15, bright: 0.10},
	{x: -0.44, y: 0.44, r: 0.10, depth: 0.18, bright: 0.08},
	{x: 0.34, y: 0.26, r: 0.08, depth: 0.15, bright: 0.06},
}

func sampleLunarTerrain(u, v, nz float64) (albedo, height float64) {
	// Spherical foreshortening so surface features curve naturally around the limb.
	lon := math.Atan2(u, 0.55+0.45*nz)
	lat := math.Atan2(v, 0.55+0.45*nz)

	// Organic low-frequency warp so maria coastlines read rocky and natural.
	wx := (lunarFBM(lon*2.6+3.1, lat*2.6-1.7, 3) - 0.5) * 0.21
	wy := (lunarFBM(lon*2.6-4.3, lat*2.6+2.9, 3) - 0.5) * 0.21
	sx, sy := lon+wx, lat+wy

	// Luminous silver highland base with brighter southern highlands.
	southGlow := smoothstep(-0.08, 0.72, lat) * 0.09
	albedo = 0.94 + southGlow
	height = 0.56

	// Carve crisp near-side maria basins (darker basalt plains).
	var mareSum float64
	for _, m := range lunarMaria {
		dx := sx - m.x
		dy := sy - m.y
		cr, sr := math.Cos(m.rot), math.Sin(m.rot)
		rx := (dx*cr + dy*sr) / m.rx
		ry := (-dx*sr + dy*cr) / m.ry
		d2 := rx*rx + ry*ry
		if d2 < 2.1 {
			w := math.Exp(-d2 * 1.65)
			mareSum += w * m.strength
		}
	}
	// Gently sharpen mare borders so geography stays crisp at 18–20 DIP.
	mareMask := smoothstep(0.08, 0.85, uimath.Clamp01(mareSum))
	albedo -= mareMask * 0.54
	height -= mareMask * 0.34

	// Medium & fine lunar regolith mottling.
	med := lunarFBM(lon*5.5+7.2, lat*5.5+1.4, 3)
	fine := lunarFBM(lon*13.0-2.1, lat*13.0+6.5, 2)
	albedo += (med-0.5)*0.18 + (fine-0.5)*0.10
	height += (med-0.5)*0.20 + (fine-0.5)*0.11

	// Subtle craters: depressed floor, raised bright rim, faint ray glow.
	for _, cr := range lunarCraters {
		d := math.Hypot(lon-cr.x, lat-cr.y) / cr.r
		if d > 2.4 {
			continue
		}
		if d < 1.0 {
			bowl := 1 - d*d
			height -= bowl * cr.depth
			albedo -= bowl * cr.depth * 0.24
		}
		rim := math.Exp(-math.Pow((d-0.96)/0.23, 2))
		height += rim * cr.depth * 0.50
		albedo += rim * (0.05 + max(0.0, cr.bright)*0.55)
		if cr.bright != 0 {
			rays := math.Exp(-d * 1.15)
			albedo += rays * cr.bright * 0.65
		}
	}

	return uimath.Clamp01(albedo), uimath.Clamp01(height)
}

func lunarFBM(x, y float64, octaves int) float64 {
	sum, amp, freq, norm := 0.0, 0.5, 1.0, 0.0
	for range octaves {
		sum += lunarValueNoise(x*freq, y*freq) * amp
		norm += amp
		amp *= 0.5
		freq *= 2.04
	}
	return sum / norm
}

func lunarValueNoise(x, y float64) float64 {
	xi := int(math.Floor(x))
	yi := int(math.Floor(y))
	fx := x - float64(xi)
	fy := y - float64(yi)
	ux := fx * fx * (3 - 2*fx)
	uy := fy * fy * (3 - 2*fy)

	n00 := lunarHash(xi, yi)
	n10 := lunarHash(xi+1, yi)
	n01 := lunarHash(xi, yi+1)
	n11 := lunarHash(xi+1, yi+1)

	nx0 := n00 + (n10-n00)*ux
	nx1 := n01 + (n11-n01)*ux
	return nx0 + (nx1-nx0)*uy
}

func lunarHash(x, y int) float64 {
	h := uint32(x*374761393 + y*668265263)
	h = (h ^ (h >> 13)) * 1274126177
	h ^= h >> 16
	return float64(h&0xffffff) / float64(0x1000000)
}

func smoothstep(edge0, edge1, x float64) float64 {
	t := uimath.Clamp01((x - edge0) / (edge1 - edge0))
	return t * t * (3 - 2*t)
}

func premulRGBA(r, g, b, a float64) color.RGBA {
	ca := uimath.Clamp01(a)
	return color.RGBA{
		R: uint8(math.Round(uimath.Clamp01(r) * ca * 255)),
		G: uint8(math.Round(uimath.Clamp01(g) * ca * 255)),
		B: uint8(math.Round(uimath.Clamp01(b) * ca * 255)),
		A: uint8(math.Round(ca * 255)),
	}
}
