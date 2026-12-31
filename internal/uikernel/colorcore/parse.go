package colorcore

import (
	"errors"
	"math"
	"strconv"
	"strings"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// Format identifies one of the four textual CSS color representations.
type Format uint8

const (
	// FormatHex formats colors as #RRGGBB or #RRGGBBAA.
	FormatHex Format = iota
	// FormatRGB formats colors as rgb(r g b) or rgb(r g b / a%).
	FormatRGB
	// FormatHSL formats colors as hsl(h s% l%) or hsl(h s% l% / a%).
	FormatHSL
	// FormatOKLCH formats colors as oklch(l% c h) or oklch(l% c h / a%).
	FormatOKLCH
)

// String returns the compact display label of f.
func (f Format) String() string {
	switch f {
	case FormatRGB:
		return "RGB"
	case FormatHSL:
		return "HSL"
	case FormatOKLCH:
		return "OKLCH"
	default:
		return "Hex"
	}
}

// ErrInvalidColor is returned when text cannot be parsed as a supported CSS color.
var ErrInvalidColor = errors.New("colorcore: invalid CSS color")

// ParsedColor holds a parsed sRGB color together with its continuous HSVA
// working coordinates and range/gamut metadata.
type ParsedColor struct {
	RGBA        RGBA8
	HSV         HSVA
	ExplicitHue float64
	Format      Format
	HasHue      bool
	// Clamped reports true when any numeric channel or alpha was clamped into
	// its valid domain, or when GamutMapped is true.
	Clamped bool
	// GamutMapped reports true when OKLCH perceptual gamut mapping performed
	// chroma reduction (clipped Oklab deltaE >= 0.02 JND) or when lightness or
	// chroma lay outside [0, 1] / [0, maxChroma]. Sub-JND direct clipping does
	// not set GamutMapped.
	GamutMapped bool
}

const upperHexDigits = "0123456789ABCDEF"

func appendTrimmedFloat(dst []byte, v float64, decimals int) []byte {
	pow := math.Pow(10, float64(decimals))
	rounded := math.Round(v*pow) / pow
	if math.Abs(rounded) < 0.5/pow {
		rounded = 0
	}
	start := len(dst)
	dst = strconv.AppendFloat(dst, rounded, 'f', decimals, 64)
	if decimals > 0 {
		dot := -1
		for i := start; i < len(dst); i++ {
			if dst[i] == '.' {
				dot = i
				break
			}
		}
		if dot >= 0 {
			end := len(dst)
			for end > dot && dst[end-1] == '0' {
				end--
			}
			if end == dot+1 {
				end = dot
			}
			dst = dst[:end]
		}
	}
	return dst
}

func appendAlphaSuffix(dst []byte, a uint8) []byte {
	if a == 255 {
		return dst
	}
	dst = append(dst, " / "...)
	dst = appendTrimmedFloat(dst, float64(a)/255*100, 1)
	return append(dst, '%')
}

// FormatRGBA8 formats c in the requested representation. For achromatic colors,
// HSL and OKLCH emit 0° hue so textual output stays deterministic for a given
// RGBA8 value regardless of prior drag history.
func FormatRGBA8(c RGBA8, format Format) string {
	switch format {
	case FormatRGB:
		var buf [32]byte
		b := append(buf[:0], "rgb("...)
		b = strconv.AppendUint(b, uint64(c.R), 10)
		b = append(b, ' ')
		b = strconv.AppendUint(b, uint64(c.G), 10)
		b = append(b, ' ')
		b = strconv.AppendUint(b, uint64(c.B), 10)
		b = appendAlphaSuffix(b, c.A)
		b = append(b, ')')
		return string(b)
	case FormatHSL:
		hsl := RGBA8ToHSLA(c, 0)
		// Retain enough precision for the three rounded channels together
		// to stay within half an sRGB byte on conversion back.
		var buf [40]byte
		b := append(buf[:0], "hsl("...)
		b = appendTrimmedFloat(b, hsl.H, 2)
		b = append(b, ' ')
		b = appendTrimmedFloat(b, hsl.S*100, 1)
		b = append(b, "% "...)
		b = appendTrimmedFloat(b, hsl.L*100, 1)
		b = append(b, '%')
		b = appendAlphaSuffix(b, c.A)
		b = append(b, ')')
		return string(b)
	case FormatOKLCH:
		lch := RGBA8ToOKLCH(c, 0)
		// Keep the compact notation when it identifies the original color.
		digits := 1
		rounded := OKLCH{L: math.Round(lch.L*1000) / 1000, C: math.Round(lch.C*1000) / 1000, H: math.Round(lch.H*10) / 10, A: lch.A}
		if back, _ := OKLCHToRGBA8(rounded); back != c {
			digits = 3
		}
		var buf [48]byte
		b := append(buf[:0], "oklch("...)
		b = appendTrimmedFloat(b, lch.L*100, digits)
		b = append(b, "% "...)
		if lch.C <= 1e-5 {
			b = append(b, "0 0"...)
		} else {
			h := lch.H
			if math.Round(h*math.Pow10(digits)) >= 360*math.Pow10(digits) {
				h = 0
			}
			b = appendTrimmedFloat(b, lch.C, digits+2)
			b = append(b, ' ')
			b = appendTrimmedFloat(b, h, digits)
		}
		b = appendAlphaSuffix(b, c.A)
		b = append(b, ')')
		return string(b)
	default:
		var buf [9]byte
		buf[0] = '#'
		buf[1] = upperHexDigits[c.R>>4]
		buf[2] = upperHexDigits[c.R&0x0f]
		buf[3] = upperHexDigits[c.G>>4]
		buf[4] = upperHexDigits[c.G&0x0f]
		buf[5] = upperHexDigits[c.B>>4]
		buf[6] = upperHexDigits[c.B&0x0f]
		if c.A == 255 {
			return string(buf[:7])
		}
		buf[7] = upperHexDigits[c.A>>4]
		buf[8] = upperHexDigits[c.A&0x0f]
		return string(buf[:9])
	}
}

// Parse parses supported Hex (#RGB, #RGBA, #RRGGBB, #RRGGBBAA, with or without
// leading #), transparent, rgb()/rgba(), hsl()/hsla(), and oklch() strings.
func Parse(input string) (ParsedColor, error) {
	s := strings.TrimSpace(input)
	if s == "" {
		return ParsedColor{}, ErrInvalidColor
	}
	if equalFoldASCII(s, "transparent") {
		return ParsedColor{
			RGBA:   RGBA8{R: 0, G: 0, B: 0, A: 0},
			HSV:    HSVA{H: 0, S: 0, V: 0, A: 0},
			Format: FormatRGB,
			HasHue: false,
		}, nil
	}
	if strings.HasPrefix(s, "#") {
		return parseHexString(s[1:])
	}
	open := strings.IndexByte(s, '(')
	if open < 0 {
		return parseHexString(s)
	}
	if !strings.HasSuffix(s, ")") {
		return ParsedColor{}, ErrInvalidColor
	}
	fn := strings.TrimSpace(s[:open])
	if len(fn) < 3 || len(fn) > 5 {
		return ParsedColor{}, ErrInvalidColor
	}
	body := strings.TrimSpace(s[open+1 : len(s)-1])
	if body == "" {
		return ParsedColor{}, ErrInvalidColor
	}
	switch {
	case equalFoldASCII(fn, "rgb"), equalFoldASCII(fn, "rgba"):
		return parseRGBFunc(body)
	case equalFoldASCII(fn, "hsl"), equalFoldASCII(fn, "hsla"):
		return parseHSLFunc(body)
	case equalFoldASCII(fn, "oklch"):
		return parseOKLCHFunc(body)
	default:
		return ParsedColor{}, ErrInvalidColor
	}
}

func hexNibble(b byte) (uint8, bool) {
	switch {
	case '0' <= b && b <= '9':
		return b - '0', true
	case 'a' <= b && b <= 'f':
		return b - 'a' + 10, true
	case 'A' <= b && b <= 'F':
		return b - 'A' + 10, true
	default:
		return 0, false
	}
}

func parseHexString(h string) (ParsedColor, error) {
	switch len(h) {
	case 3, 4, 6, 8:
	default:
		return ParsedColor{}, ErrInvalidColor
	}
	var nibbles [8]uint8
	for i := 0; i < len(h); i++ {
		v, ok := hexNibble(h[i])
		if !ok {
			return ParsedColor{}, ErrInvalidColor
		}
		nibbles[i] = v
	}
	var rgba RGBA8
	switch len(h) {
	case 3:
		rgba = RGBA8{R: nibbles[0] * 17, G: nibbles[1] * 17, B: nibbles[2] * 17, A: 255}
	case 4:
		rgba = RGBA8{R: nibbles[0] * 17, G: nibbles[1] * 17, B: nibbles[2] * 17, A: nibbles[3] * 17}
	case 6:
		rgba = RGBA8{
			R: nibbles[0]<<4 | nibbles[1],
			G: nibbles[2]<<4 | nibbles[3],
			B: nibbles[4]<<4 | nibbles[5],
			A: 255,
		}
	case 8:
		rgba = RGBA8{
			R: nibbles[0]<<4 | nibbles[1],
			G: nibbles[2]<<4 | nibbles[3],
			B: nibbles[4]<<4 | nibbles[5],
			A: nibbles[6]<<4 | nibbles[7],
		}
	}
	hsv := FromRGBA8(rgba)
	hasHue := !(rgba.R == rgba.G && rgba.G == rgba.B)
	return ParsedColor{
		RGBA:   rgba,
		HSV:    hsv,
		Format: FormatHex,
		HasHue: hasHue,
	}, nil
}

// splitFunctionalArgs splits either legacy comma syntax ("a, b, c[, d]") or
// CSS Color 4 space-and-slash syntax ("a b c [/ d]"). Mixing commas and slashes
// is rejected.
func splitFunctionalArgs(body string, allowComma bool) (channels [3]string, alpha string, hasAlpha bool, commaMode bool, ok bool) {
	hasComma := strings.IndexByte(body, ',') >= 0
	hasSlash := strings.IndexByte(body, '/') >= 0
	if hasComma {
		if !allowComma || hasSlash {
			return channels, "", false, false, false
		}
		count := 0
		for part := range strings.SplitSeq(body, ",") {
			p := strings.TrimSpace(part)
			if count >= 4 || p == "" || strings.ContainsAny(p, " \t\r\n") {
				return channels, "", false, true, false
			}
			if count < len(channels) {
				channels[count] = p
			} else {
				alpha = p
				hasAlpha = true
			}
			count++
		}
		return channels, alpha, hasAlpha, true, count >= len(channels)
	}

	mainPart := body
	if hasSlash {
		before, after, _ := strings.Cut(body, "/")
		if strings.IndexByte(after, '/') >= 0 {
			return channels, "", false, false, false
		}
		mainPart = before
		alpha = strings.TrimSpace(after)
		if alpha == "" || strings.ContainsAny(alpha, " \t\r\n") {
			return channels, "", false, false, false
		}
		hasAlpha = true
	}
	count := 0
	for field := range strings.FieldsSeq(mainPart) {
		if count == len(channels) {
			return channels, "", false, false, false
		}
		channels[count] = field
		count++
	}
	if count != len(channels) {
		return channels, "", false, false, false
	}
	return channels, alpha, hasAlpha, false, true
}

func parseFiniteFloat(s string) (float64, bool) {
	if s == "" {
		return 0, false
	}
	// Reject Go-specific underscore separators or hex floats, and enforce CSS
	// <number-token> syntax requiring an ASCII digit immediately after any '.'.
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '_', 'x', 'X', 'p', 'P':
			return 0, false
		case '.':
			if i+1 >= len(s) || s[i+1] < '0' || s[i+1] > '9' {
				return 0, false
			}
		}
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || !kernelbase.IsFinite64(v) {
		return 0, false
	}
	return v, true
}

func equalFoldASCII(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		ca, cb := a[i], b[i]
		if ca == cb {
			continue
		}
		if 'A' <= ca && ca <= 'Z' {
			ca += 'a' - 'A'
		}
		if 'A' <= cb && cb <= 'Z' {
			cb += 'a' - 'A'
		}
		if ca != cb {
			return false
		}
	}
	return true
}

func hasSuffixFoldASCII(s, suffix string) bool {
	return len(s) >= len(suffix) && equalFoldASCII(s[len(s)-len(suffix):], suffix)
}

func parseNumberOrPercent(token string) (val float64, isPercent bool, isNone bool, ok bool) {
	if equalFoldASCII(token, "none") {
		return 0, false, true, true
	}
	if strings.HasSuffix(token, "%") {
		v, ok := parseFiniteFloat(token[:len(token)-1])
		return v, true, false, ok
	}
	v, ok := parseFiniteFloat(token)
	return v, false, false, ok
}

func parseAlphaToken(token string, allowNone bool) (alpha float64, clamped bool, ok bool) {
	v, isPct, isNone, ok := parseNumberOrPercent(token)
	if !ok || (isNone && !allowNone) {
		return 0, false, false
	}
	if isNone {
		return 0, false, true
	}
	if isPct {
		v /= 100
	}
	if v < 0 || v > 1 {
		clamped = true
	}
	return Clamp01(v), clamped, true
}

func parseAngleDegrees(token string, allowNone bool) (deg float64, hasHue bool, ok bool) {
	if equalFoldASCII(token, "none") {
		if !allowNone {
			return 0, false, false
		}
		return 0, false, true
	}
	if strings.HasSuffix(token, "%") {
		return 0, false, false
	}
	const (
		unitDeg = iota
		unitTurn
		unitGrad
		unitRad
	)
	unit := unitDeg
	numStr := token
	switch {
	case hasSuffixFoldASCII(token, "grad"):
		numStr = token[:len(token)-4]
		unit = unitGrad
	case hasSuffixFoldASCII(token, "turn"):
		numStr = token[:len(token)-4]
		unit = unitTurn
	case hasSuffixFoldASCII(token, "rad"):
		numStr = token[:len(token)-3]
		unit = unitRad
	case hasSuffixFoldASCII(token, "deg"):
		numStr = token[:len(token)-3]
		unit = unitDeg
	}
	v, ok := parseFiniteFloat(numStr)
	if !ok {
		return 0, false, false
	}
	// Reduce modulo one full cycle in the original unit before converting to
	// degrees so exact large turn/grad integers do not lose precision or
	// overflow when scaled. Huge radian multiples remain subject to float64
	// representation of 2*pi.
	switch unit {
	case unitTurn:
		deg = math.Mod(v, 1) * 360
	case unitGrad:
		deg = math.Mod(v, 400) * 0.9
	case unitRad:
		deg = math.Mod(v, 2*math.Pi) * (180 / math.Pi)
	default:
		deg = v
	}
	return NormalizeHue(deg), true, true
}

func parseRGBFunc(body string) (ParsedColor, error) {
	ch, alphaTok, hasAlpha, commaMode, ok := splitFunctionalArgs(body, true)
	if !ok {
		return ParsedColor{}, ErrInvalidColor
	}
	var unit [3]float64
	var clamped bool
	var firstPct bool
	for i := range 3 {
		v, isPct, isNone, ok := parseNumberOrPercent(ch[i])
		if !ok || (isNone && commaMode) {
			return ParsedColor{}, ErrInvalidColor
		}
		if commaMode {
			if i == 0 {
				firstPct = isPct
			} else if isPct != firstPct {
				return ParsedColor{}, ErrInvalidColor
			}
		}
		if isNone {
			unit[i] = 0
			continue
		}
		if isPct {
			v /= 100
		} else {
			v /= 255
		}
		if v < 0 || v > 1 {
			clamped = true
		}
		unit[i] = Clamp01(v)
	}
	alpha := 1.0
	if hasAlpha {
		var aClamp bool
		alpha, aClamp, ok = parseAlphaToken(alphaTok, !commaMode)
		if !ok {
			return ParsedColor{}, ErrInvalidColor
		}
		clamped = clamped || aClamp
	}
	rgba := RGBA8{
		R: byteFromUnit(unit[0]),
		G: byteFromUnit(unit[1]),
		B: byteFromUnit(unit[2]),
		A: byteFromUnit(alpha),
	}
	hsv := FromRGBA8(rgba)
	return ParsedColor{
		RGBA:    rgba,
		HSV:     hsv,
		Format:  FormatRGB,
		HasHue:  !(rgba.R == rgba.G && rgba.G == rgba.B),
		Clamped: clamped,
	}, nil
}

func parseHSLFunc(body string) (ParsedColor, error) {
	ch, alphaTok, hasAlpha, commaMode, ok := splitFunctionalArgs(body, true)
	if !ok {
		return ParsedColor{}, ErrInvalidColor
	}
	hue, hasHue, ok := parseAngleDegrees(ch[0], !commaMode)
	if !ok {
		return ParsedColor{}, ErrInvalidColor
	}
	var sl [2]float64
	var clamped bool
	for i := range 2 {
		v, isPct, isNone, ok := parseNumberOrPercent(ch[i+1])
		if !ok || (!isPct && !isNone) || (isNone && commaMode) {
			return ParsedColor{}, ErrInvalidColor
		}
		if isNone {
			sl[i] = 0
			continue
		}
		v /= 100
		if v < 0 || v > 1 {
			clamped = true
		}
		sl[i] = Clamp01(v)
	}
	alpha := 1.0
	if hasAlpha {
		var aClamp bool
		alpha, aClamp, ok = parseAlphaToken(alphaTok, !commaMode)
		if !ok {
			return ParsedColor{}, ErrInvalidColor
		}
		clamped = clamped || aClamp
	}
	hsla := HSLA{H: hue, S: sl[0], L: sl[1], A: alpha}
	hsv := HSLAToHSVA(hsla)
	rgba := hsv.ToRGBA8()
	return ParsedColor{
		RGBA:        rgba,
		HSV:         hsv,
		ExplicitHue: hue,
		Format:      FormatHSL,
		HasHue:      hasHue,
		Clamped:     clamped,
	}, nil
}

func parseOKLCHFunc(body string) (ParsedColor, error) {
	ch, alphaTok, hasAlpha, commaMode, ok := splitFunctionalArgs(body, false)
	if !ok || commaMode {
		return ParsedColor{}, ErrInvalidColor
	}
	lVal, lPct, lNone, ok := parseNumberOrPercent(ch[0])
	if !ok {
		return ParsedColor{}, ErrInvalidColor
	}
	if lNone {
		lVal = 0
	} else if lPct {
		lVal /= 100
	}
	clamped := false
	if lVal < 0 || lVal > 1 {
		clamped = true
	}
	l := Clamp01(lVal)

	cVal, cPct, cNone, ok := parseNumberOrPercent(ch[1])
	if !ok {
		return ParsedColor{}, ErrInvalidColor
	}
	if cNone {
		cVal = 0
	} else if cPct {
		// Per CSS Color 4, 100% chroma in oklch() equals 0.4.
		cVal = cVal / 100 * 0.4
	}
	if cVal < 0 {
		clamped = true
		cVal = 0
	}

	hue, hasHue, ok := parseAngleDegrees(ch[2], true)
	if !ok {
		return ParsedColor{}, ErrInvalidColor
	}

	alpha := 1.0
	if hasAlpha {
		var aClamp bool
		alpha, aClamp, ok = parseAlphaToken(alphaTok, true)
		if !ok {
			return ParsedColor{}, ErrInvalidColor
		}
		clamped = clamped || aClamp
	}

	rgba, gamutMapped := OKLCHToRGBA8(OKLCH{L: l, C: cVal, H: hue, A: alpha})
	achromatic := rgba.R == rgba.G && rgba.G == rgba.B
	fallbackHue := 0.0
	if achromatic && hasHue {
		probe, _ := OKLCHToRGBA8(OKLCH{L: 0.65, C: 0.08, H: hue, A: 1})
		fallbackHue = FromRGBA8(probe).H
	}
	hsv := FromRGBA8WithFallback(rgba, fallbackHue, 0)
	return ParsedColor{
		RGBA:        rgba,
		HSV:         hsv,
		ExplicitHue: hue,
		Format:      FormatOKLCH,
		HasHue:      hasHue || !achromatic,
		Clamped:     clamped || gamutMapped,
		GamutMapped: gamutMapped,
	}, nil
}
