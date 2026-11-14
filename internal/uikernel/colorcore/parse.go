package colorcore

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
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

// Next cycles through Hex → RGB → HSL → OKLCH → Hex.
func (f Format) Next() Format {
	switch f {
	case FormatHex:
		return FormatRGB
	case FormatRGB:
		return FormatHSL
	case FormatHSL:
		return FormatOKLCH
	default:
		return FormatHex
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
	Clamped     bool
	GamutMapped bool
}

func formatTrimmedFloat(v float64, decimals int) string {
	pow := math.Pow(10, float64(decimals))
	rounded := math.Round(v*pow) / pow
	if math.Abs(rounded) < 0.5/pow {
		rounded = 0
	}
	s := strconv.FormatFloat(rounded, 'f', decimals, 64)
	if decimals > 0 && strings.IndexByte(s, '.') >= 0 {
		s = strings.TrimRight(s, "0")
		s = strings.TrimRight(s, ".")
	}
	return s
}

func formatAlphaSuffix(a uint8) string {
	if a == 255 {
		return ""
	}
	return fmt.Sprintf(" / %s%%", formatTrimmedFloat(float64(a)/255*100, 1))
}

// FormatRGBA8 formats c in the requested representation. For achromatic colors,
// HSL and OKLCH emit 0° hue so textual output stays deterministic for a given
// RGBA8 value regardless of prior drag history.
func FormatRGBA8(c RGBA8, format Format) string {
	switch format {
	case FormatRGB:
		return fmt.Sprintf("rgb(%d %d %d%s)", c.R, c.G, c.B, formatAlphaSuffix(c.A))
	case FormatHSL:
		hsl := RGBA8ToHSLA(c, 0)
		h := int(math.Round(hsl.H)) % 360
		s := int(math.Round(hsl.S * 100))
		l := int(math.Round(hsl.L * 100))
		return fmt.Sprintf("hsl(%d %d%% %d%%%s)", h, s, l, formatAlphaSuffix(c.A))
	case FormatOKLCH:
		lch := RGBA8ToOKLCH(c, 0)
		lStr := formatTrimmedFloat(lch.L*100, 1)
		cStr := formatTrimmedFloat(lch.C, 3)
		hStr := formatTrimmedFloat(lch.H, 1)
		if lch.C <= 1e-5 {
			cStr, hStr = "0", "0"
		}
		return fmt.Sprintf("oklch(%s%% %s %s%s)", lStr, cStr, hStr, formatAlphaSuffix(c.A))
	default:
		if c.A == 255 {
			return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B)
		}
		return fmt.Sprintf("#%02X%02X%02X%02X", c.R, c.G, c.B, c.A)
	}
}

// Parse parses supported Hex (#RGB, #RGBA, #RRGGBB, #RRGGBBAA, with or without
// leading #), transparent, rgb()/rgba(), hsl()/hsla(), and oklch() strings.
func Parse(input string) (ParsedColor, error) {
	s := strings.TrimSpace(input)
	if s == "" {
		return ParsedColor{}, ErrInvalidColor
	}
	if strings.EqualFold(s, "transparent") {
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
	fn := strings.ToLower(strings.TrimSpace(s[:open]))
	body := strings.TrimSpace(s[open+1 : len(s)-1])
	if body == "" {
		return ParsedColor{}, ErrInvalidColor
	}
	switch fn {
	case "rgb", "rgba":
		return parseRGBFunc(body)
	case "hsl", "hsla":
		return parseHSLFunc(body)
	case "oklch":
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
		parts := strings.Split(body, ",")
		if len(parts) != 3 && len(parts) != 4 {
			return channels, "", false, true, false
		}
		for i := range parts {
			p := strings.TrimSpace(parts[i])
			if p == "" || strings.ContainsAny(p, " \t\r\n") {
				return channels, "", false, true, false
			}
			if i < 3 {
				channels[i] = p
			} else {
				alpha = p
				hasAlpha = true
			}
		}
		return channels, alpha, hasAlpha, true, true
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
	fields := strings.Fields(mainPart)
	if len(fields) != 3 {
		return channels, "", false, false, false
	}
	copy(channels[:], fields)
	return channels, alpha, hasAlpha, false, true
}

func parseFiniteFloat(s string) (float64, bool) {
	if s == "" {
		return 0, false
	}
	// Reject Go-specific underscore separators or hex floats in CSS tokens.
	if strings.ContainsAny(s, "_xXpP") {
		return 0, false
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, false
	}
	return v, true
}

func parseNumberOrPercent(token string) (val float64, isPercent bool, isNone bool, ok bool) {
	lower := strings.ToLower(token)
	if lower == "none" {
		return 0, false, true, true
	}
	if strings.HasSuffix(lower, "%") {
		v, ok := parseFiniteFloat(lower[:len(lower)-1])
		return v, true, false, ok
	}
	v, ok := parseFiniteFloat(lower)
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
	lower := strings.ToLower(token)
	if lower == "none" {
		if !allowNone {
			return 0, false, false
		}
		return 0, false, true
	}
	scale := 1.0
	numStr := lower
	switch {
	case strings.HasSuffix(lower, "grad"):
		numStr = lower[:len(lower)-4]
		scale = 0.9
	case strings.HasSuffix(lower, "turn"):
		numStr = lower[:len(lower)-4]
		scale = 360
	case strings.HasSuffix(lower, "rad"):
		numStr = lower[:len(lower)-3]
		scale = 180 / math.Pi
	case strings.HasSuffix(lower, "deg"):
		numStr = lower[:len(lower)-3]
		scale = 1
	case strings.HasSuffix(lower, "%"):
		return 0, false, false
	}
	v, ok := parseFiniteFloat(numStr)
	if !ok {
		return 0, false, false
	}
	return NormalizeHue(v * scale), true, true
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
	fallbackHue := 0.0
	if hasHue {
		probe, _ := OKLCHToRGBA8(OKLCH{L: 0.65, C: 0.08, H: hue, A: 1})
		fallbackHue = FromRGBA8(probe).H
	}
	hsv := FromRGBA8WithFallback(rgba, fallbackHue, 0)
	return ParsedColor{
		RGBA:        rgba,
		HSV:         hsv,
		ExplicitHue: hue,
		Format:      FormatOKLCH,
		HasHue:      hasHue || !(rgba.R == rgba.G && rgba.G == rgba.B),
		Clamped:     clamped || gamutMapped,
		GamutMapped: gamutMapped,
	}, nil
}
