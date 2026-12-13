// Package colorcore implements UI-independent color-space conversions, CSS
// color parsing/formatting, alpha compositing, and WCAG 2.1 contrast math.
package colorcore

import "math"

// RGBA8 is an 8-bit straight-alpha sRGB color.
type RGBA8 struct {
	R, G, B, A uint8
}

// HSVA represents a continuous working color with Hue in [0, 360) and
// Saturation, Value, and Alpha in [0, 1]. Retaining HSVA across interactive
// edits preserves hue when saturation or value reaches zero.
type HSVA struct {
	H, S, V, A float64
}

// HSLA represents cylindrical Hue in [0, 360) and Saturation, Lightness, and
// Alpha in [0, 1].
type HSLA struct {
	H, S, L, A float64
}

// OKLCH represents perceptual Lightness in [0, 1], Chroma >= 0, Hue in
// [0, 360), and Alpha in [0, 1].
type OKLCH struct {
	L, C, H, A float64
}

// Grade classifies WCAG 2.1 contrast ratios against an opaque background.
type Grade uint8

const (
	// GradeUnknown indicates that no opaque background was supplied.
	GradeUnknown Grade = iota
	// GradeFail indicates a contrast ratio below 3.0:1.
	GradeFail
	// GradeAALarge indicates a contrast ratio in [3.0:1, 4.5:1).
	GradeAALarge
	// GradeAA indicates a contrast ratio in [4.5:1, 7.0:1).
	GradeAA
	// GradeAAA indicates a contrast ratio of at least 7.0:1.
	GradeAAA
)

// NormalizeHue wraps any finite hue angle into [0, 360).
func NormalizeHue(deg float64) float64 {
	if math.IsNaN(deg) || math.IsInf(deg, 0) {
		return 0
	}
	h := math.Mod(deg, 360)
	if h < 0 {
		h += 360
	}
	if h >= 360 || math.Abs(h-360) < 1e-12 {
		h = 0
	}
	return h
}

// Clamp01 restricts v to [0, 1], treating NaN as 0.
func Clamp01(v float64) float64 {
	if math.IsNaN(v) || v <= 0 {
		return 0
	}
	if v >= 1 {
		return 1
	}
	return v
}

func byteFromUnit(v float64) uint8 {
	return uint8(math.Round(Clamp01(v) * 255))
}

// Normalized returns a clamped HSVA with Hue wrapped into [0, 360).
func (x HSVA) Normalized() HSVA {
	return HSVA{
		H: NormalizeHue(x.H),
		S: Clamp01(x.S),
		V: Clamp01(x.V),
		A: Clamp01(x.A),
	}
}

// ToRGBFloat converts HSVA to straight-alpha sRGB channels in [0, 1].
func (x HSVA) ToRGBFloat() (r, g, b, a float64) {
	n := x.Normalized()
	c := n.V * n.S
	hp := n.H / 60
	mid := c * (1 - math.Abs(math.Mod(hp, 2)-1))
	switch {
	case hp < 1:
		r, g = c, mid
	case hp < 2:
		r, g = mid, c
	case hp < 3:
		g, b = c, mid
	case hp < 4:
		g, b = mid, c
	case hp < 5:
		r, b = mid, c
	default:
		r, b = c, mid
	}
	m := n.V - c
	return Clamp01(r + m), Clamp01(g + m), Clamp01(b + m), n.A
}

// ToRGBA8 converts HSVA to 8-bit straight-alpha sRGB.
func (x HSVA) ToRGBA8() RGBA8 {
	r, g, b, a := x.ToRGBFloat()
	return RGBA8{
		R: byteFromUnit(r),
		G: byteFromUnit(g),
		B: byteFromUnit(b),
		A: byteFromUnit(a),
	}
}

// FromRGBA8 converts 8-bit sRGB to HSVA, using 0° hue for achromatic colors.
func FromRGBA8(c RGBA8) HSVA {
	return FromRGBA8WithFallback(c, 0, 0)
}

// FromRGBA8WithFallback converts 8-bit sRGB to HSVA while preserving
// fallbackHue when the color is achromatic (R == G == B) and fallbackSat when
// value is zero (pure black).
func FromRGBA8WithFallback(c RGBA8, fallbackHue, fallbackSat float64) HSVA {
	r, g, b := float64(c.R)/255, float64(c.G)/255, float64(c.B)/255
	hi := max(r, max(g, b))
	lo := min(r, min(g, b))
	d := hi - lo
	h := NormalizeHue(fallbackHue)
	if d > 0 {
		switch hi {
		case r:
			h = 60 * math.Mod((g-b)/d, 6)
		case g:
			h = 60 * ((b-r)/d + 2)
		default:
			h = 60 * ((r-g)/d + 4)
		}
		h = NormalizeHue(h)
	}
	s := 0.0
	if hi > 0 {
		s = d / hi
	} else {
		s = Clamp01(fallbackSat)
	}
	return HSVA{H: h, S: s, V: hi, A: float64(c.A) / 255}
}

// RGBA8ToHSLA converts 8-bit sRGB to cylindrical HSLA, preserving fallbackHue
// when saturation is zero.
func RGBA8ToHSLA(c RGBA8, fallbackHue float64) HSLA {
	r, g, b := float64(c.R)/255, float64(c.G)/255, float64(c.B)/255
	hi := max(r, max(g, b))
	lo := min(r, min(g, b))
	d := hi - lo
	l := (hi + lo) / 2
	h := NormalizeHue(fallbackHue)
	s := 0.0
	if d > 0 {
		s = d / (1 - math.Abs(2*l-1))
		switch hi {
		case r:
			h = 60 * math.Mod((g-b)/d, 6)
		case g:
			h = 60 * ((b-r)/d + 2)
		default:
			h = 60 * ((r-g)/d + 4)
		}
		h = NormalizeHue(h)
	}
	return HSLA{H: h, S: Clamp01(s), L: Clamp01(l), A: float64(c.A) / 255}
}

// HSLAToHSVA converts cylindrical HSLA directly to HSVA without 8-bit quantization,
// preserving Hue even when Saturation or Lightness reaches an endpoint.
func HSLAToHSVA(c HSLA) HSVA {
	h := NormalizeHue(c.H)
	s := Clamp01(c.S)
	l := Clamp01(c.L)
	v := l + s*min(l, 1-l)
	sv := 0.0
	if v > 0 {
		sv = 2 * (1 - l/v)
	}
	return HSVA{H: h, S: Clamp01(sv), V: Clamp01(v), A: Clamp01(c.A)}
}

func srgbToLinear(c float64) float64 {
	sign := 1.0
	if c < 0 {
		sign = -1
		c = -c
	}
	if c <= 0.04045 {
		return sign * (c / 12.92)
	}
	return sign * math.Pow((c+0.055)/1.055, 2.4)
}

func linearToSRGB(c float64) float64 {
	sign := 1.0
	if c < 0 {
		sign = -1
		c = -c
	}
	if c <= 0.0031308 {
		return sign * (12.92 * c)
	}
	return sign * (1.055*math.Pow(c, 1.0/2.4) - 0.055)
}

func linearSRGBToOKLab(r, g, b float64) (l, a, bLab float64) {
	lLMS := 0.4122214708*r + 0.5363325363*g + 0.0514459929*b
	mLMS := 0.2119034982*r + 0.6806995451*g + 0.1073969566*b
	sLMS := 0.0883024619*r + 0.2817188376*g + 0.6299787005*b

	lC := math.Cbrt(lLMS)
	mC := math.Cbrt(mLMS)
	sC := math.Cbrt(sLMS)

	l = 0.2104542553*lC + 0.7936177850*mC - 0.0040720468*sC
	a = 1.9779984951*lC - 2.4285922050*mC + 0.4505937099*sC
	bLab = 0.0259040371*lC + 0.7827717662*mC - 0.8086757660*sC
	return l, a, bLab
}

func oklabToLinearSRGB(l, a, bLab float64) (r, g, b float64) {
	lC := l + 0.3963377774*a + 0.2158037573*bLab
	mC := l - 0.1055613458*a - 0.0638541728*bLab
	sC := l - 0.0894841775*a - 1.2914855480*bLab

	lLMS := lC * lC * lC
	mLMS := mC * mC * mC
	sLMS := sC * sC * sC

	r = +4.0767416621*lLMS - 3.3077115913*mLMS + 0.2309699292*sLMS
	g = -1.2684380046*lLMS + 2.6097574011*mLMS - 0.3413193965*sLMS
	b = -0.0041960863*lLMS - 0.7034186147*mLMS + 1.7076147010*sLMS
	return r, g, b
}

// RGBA8ToOKLCH converts 8-bit sRGB to CSS Color 4 OKLCH, retaining fallbackHue
// when chroma is effectively zero (achromatic gray, black, or white).
func RGBA8ToOKLCH(c RGBA8, fallbackHue float64) OKLCH {
	lr := srgbToLinear(float64(c.R) / 255)
	lg := srgbToLinear(float64(c.G) / 255)
	lb := srgbToLinear(float64(c.B) / 255)
	l, a, b := linearSRGBToOKLab(lr, lg, lb)
	chroma := math.Hypot(a, b)
	h := NormalizeHue(fallbackHue)
	if chroma > 1e-5 {
		h = NormalizeHue(math.Atan2(b, a) * 180 / math.Pi)
	} else {
		chroma = 0
	}
	return OKLCH{
		L: Clamp01(l),
		C: max(0, chroma),
		H: h,
		A: float64(c.A) / 255,
	}
}

const (
	oklchMapJND       = 0.02
	oklchMapEpsilon   = 0.0001
	oklchMapInGamut   = 0.00001
	oklchMapMaxChroma = 1.0
)

func inLinearSRGBGamut(r, g, b float64) bool {
	return r >= -oklchMapInGamut && r <= 1+oklchMapInGamut &&
		g >= -oklchMapInGamut && g <= 1+oklchMapInGamut &&
		b >= -oklchMapInGamut && b <= 1+oklchMapInGamut
}

// OKLCHToRGBA8 converts OKLCH to 8-bit sRGB using the CSS Color 4 §13.2
// perceptual gamut-mapping algorithm (constant OKLab Lightness and Hue with
// JND = 0.02 Oklab Euclidean threshold and maxChroma = 1.0 search ceiling).
// gamutMapped reports true when perceptual chroma reduction was required or
// when input lightness/chroma lay outside [0, 1] / [0, maxChroma].
func OKLCHToRGBA8(c OKLCH) (out RGBA8, gamutMapped bool) {
	alpha := byteFromUnit(c.A)
	outOfBounds := c.L < 0 || c.L > 1 || c.C < 0
	l := Clamp01(c.L)
	if l <= 0 {
		return RGBA8{R: 0, G: 0, B: 0, A: alpha}, outOfBounds || c.C > 1e-5
	}
	if l >= 1 {
		return RGBA8{R: 255, G: 255, B: 255, A: alpha}, outOfBounds || c.C > 1e-5
	}

	rawC := c.C
	if math.IsNaN(rawC) || rawC <= 0 {
		rawC = 0
	}
	chroma := rawC
	if math.IsInf(chroma, 1) || chroma > oklchMapMaxChroma {
		chroma = oklchMapMaxChroma
		gamutMapped = true
	}
	if outOfBounds {
		gamutMapped = true
	}

	rad := NormalizeHue(c.H) * math.Pi / 180
	sinH, cosH := math.Sin(rad), math.Cos(rad)

	oa, ob := chroma*cosH, chroma*sinH
	lr, lg, lb := oklabToLinearSRGB(l, oa, ob)
	if inLinearSRGBGamut(lr, lg, lb) {
		return RGBA8{
			R: byteFromUnit(linearToSRGB(Clamp01(lr))),
			G: byteFromUnit(linearToSRGB(Clamp01(lg))),
			B: byteFromUnit(linearToSRGB(Clamp01(lb))),
			A: alpha,
		}, gamutMapped
	}

	clipped := func(a, bLab float64) (cr, cg, cb, deltaE float64) {
		r, g, b := oklabToLinearSRGB(l, a, bLab)
		cr, cg, cb = Clamp01(r), Clamp01(g), Clamp01(b)
		cl, ca, cbClipped := linearSRGBToOKLab(cr, cg, cb)
		dl, da, db := cl-l, ca-a, cbClipped-bLab
		return cr, cg, cb, math.Sqrt(dl*dl + da*da + db*db)
	}

	cr, cg, cb, deltaE := clipped(oa, ob)
	if deltaE >= oklchMapJND {
		gamutMapped = true
		lo, hi := 0.0, chroma
		loIn := true
		for hi-lo > oklchMapEpsilon {
			mid := (lo + hi) * 0.5
			ma, mb := mid*cosH, mid*sinH
			mr, mg, mbLin := oklabToLinearSRGB(l, ma, mb)
			if loIn && inLinearSRGBGamut(mr, mg, mbLin) {
				lo = mid
				continue
			}
			cr, cg, cb, deltaE = clipped(ma, mb)
			if deltaE < oklchMapJND {
				if oklchMapJND-deltaE < oklchMapEpsilon {
					break
				}
				loIn = false
				lo = mid
			} else {
				hi = mid
			}
		}
	}

	return RGBA8{
		R: byteFromUnit(linearToSRGB(cr)),
		G: byteFromUnit(linearToSRGB(cg)),
		B: byteFromUnit(linearToSRGB(cb)),
		A: alpha,
	}, gamutMapped
}

// CompositeOver composites foreground (straight alpha) over an opaque background
// in sRGB and returns both the exact floating-point sRGB channels in [0, 1] and
// the rounded 8-bit RGBA8 color.
func CompositeOver(fg, bg RGBA8) (comp RGBA8, r, g, b float64) {
	alpha := float64(fg.A) / 255
	fr, fgC, fb := float64(fg.R)/255, float64(fg.G)/255, float64(fg.B)/255
	br, bgC, bb := float64(bg.R)/255, float64(bg.G)/255, float64(bg.B)/255
	r = fr*alpha + br*(1-alpha)
	g = fgC*alpha + bgC*(1-alpha)
	b = fb*alpha + bb*(1-alpha)
	return RGBA8{
		R: byteFromUnit(r),
		G: byteFromUnit(g),
		B: byteFromUnit(b),
		A: 255,
	}, r, g, b
}

// RelativeLuminanceFloat computes WCAG 2.1 linearized sRGB luminance for
// straight sRGB channels in [0, 1].
func RelativeLuminanceFloat(r, g, b float64) float64 {
	return 0.2126*srgbToLinear(Clamp01(r)) +
		0.7152*srgbToLinear(Clamp01(g)) +
		0.0722*srgbToLinear(Clamp01(b))
}

// RelativeLuminance computes WCAG 2.1 linearized sRGB luminance for an opaque
// 8-bit color.
func RelativeLuminance(c RGBA8) float64 {
	return RelativeLuminanceFloat(float64(c.R)/255, float64(c.G)/255, float64(c.B)/255)
}

// Contrast evaluates WCAG 2.1 contrast of foreground composited over background.
// If hasBackground is false or background is not opaque (A < 255), GradeUnknown
// is returned with zero ratio so callers never fabricate accessibility grades.
func Contrast(foreground RGBA8, background RGBA8, hasBackground bool) (ratio float64, grade Grade, composited RGBA8) {
	if !hasBackground || background.A < 255 {
		return 0, GradeUnknown, RGBA8{}
	}
	comp, cr, cg, cb := CompositeOver(foreground, background)
	lumFG := RelativeLuminanceFloat(cr, cg, cb)
	lumBG := RelativeLuminance(background)
	lighter, darker := max(lumFG, lumBG), min(lumFG, lumBG)
	ratio = (lighter + 0.05) / (darker + 0.05)
	switch {
	case ratio >= 7.0:
		grade = GradeAAA
	case ratio >= 4.5:
		grade = GradeAA
	case ratio >= 3.0:
		grade = GradeAALarge
	default:
		grade = GradeFail
	}
	return ratio, grade, comp
}

// ResolveCustomHighlight resolves caller-supplied highlight colors (hBg, hText)
// against fallbackBg and fallbackFg on a panel whose opaque composited backdrop
// is panelBg and whose panel surface is overlay. Zero-alpha fields never paint
// transparent text: when hBg is supplied without hText, an ink meeting at least
// minContrast (defaulting to 4.5 when non-positive or NaN) is chosen from
// whitePole, darkPole, and the extreme contrast pole. When both hBg and overlay
// are translucent, it checks whether a single ink clears minContrast across the
// full [black..white] host backdrop interval and promotes bg to an opaque
// composite over panelBg otherwise.
func ResolveCustomHighlight(panelBg, overlay, hBg, hText, fallbackBg, fallbackFg, whitePole, darkPole RGBA8, minContrast float64) (bg, fg RGBA8) {
	bg, fg = fallbackBg, fallbackFg
	if hBg.A > 0 {
		bg = hBg
	}
	if hText.A > 0 {
		return bg, hText
	}
	if hBg.A == 0 {
		return bg, fg
	}
	if math.IsNaN(minContrast) || minContrast <= 0 {
		minContrast = 4.5
	}
	extremePole := contrastPole8(whitePole)
	if bg.A < 255 && overlay.A < 255 {
		surfaceDark := compositeRGBA8(bg, compositeRGBA8(overlay, extremePole))
		surfaceLight := compositeRGBA8(bg, compositeRGBA8(overlay, whitePole))
		lMin := RelativeLuminance(surfaceDark)
		lMax := RelativeLuminance(surfaceLight)
		if lMin > lMax {
			lMin, lMax = lMax, lMin
		}
		for _, cand := range [3]RGBA8{darkPole, whitePole, extremePole} {
			lc := RelativeLuminance(cand)
			if (lc <= lMin || lc >= lMax) &&
				contrastRatio8(cand, surfaceDark) >= minContrast &&
				contrastRatio8(cand, surfaceLight) >= minContrast {
				return bg, cand
			}
		}
		bg = compositeRGBA8(bg, panelBg)
	}
	surface := compositeRGBA8(bg, panelBg)
	fg = contrastInk8(surface, whitePole, darkPole)
	if contrastRatio8(fg, surface) < minContrast {
		fg = contrastInk8(surface, whitePole, extremePole)
	}
	return bg, fg
}

func compositeRGBA8(fg, bg RGBA8) RGBA8 {
	if fg.A == 255 {
		return fg
	}
	if fg.A == 0 {
		bg.A = 255
		return bg
	}
	alpha := float64(fg.A) / 255
	inv := 1 - alpha
	return RGBA8{
		R: uint8(math.Round(float64(fg.R)*alpha + float64(bg.R)*inv)),
		G: uint8(math.Round(float64(fg.G)*alpha + float64(bg.G)*inv)),
		B: uint8(math.Round(float64(fg.B)*alpha + float64(bg.B)*inv)),
		A: 255,
	}
}

func contrastRatio8(fg, bg RGBA8) float64 {
	l1 := RelativeLuminance(compositeRGBA8(fg, bg))
	l2 := RelativeLuminance(bg)
	if l1 < l2 {
		l1, l2 = l2, l1
	}
	return (l1 + 0.05) / (l2 + 0.05)
}

func contrastPole8(bg RGBA8) RGBA8 {
	white := RGBA8{R: 255, G: 255, B: 255, A: 255}
	black := RGBA8{A: 255}
	if contrastRatio8(white, bg) >= contrastRatio8(black, bg) {
		return white
	}
	return black
}

func contrastInk8(bg, light, dark RGBA8) RGBA8 {
	if contrastRatio8(light, bg) >= contrastRatio8(dark, bg) {
		return light
	}
	return dark
}
