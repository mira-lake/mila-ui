package colorpicker

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/colorcore"
)

// Format selects the displayed and formatted CSS color syntax.
type Format uint8

const (
	// FormatHex formats 6-digit #RRGGBB or 8-digit #RRGGBBAA uppercase hex.
	FormatHex Format = iota
	// FormatRGB formats CSS Color 4 rgb(R G B) or rgb(R G B / A%).
	FormatRGB
	// FormatHSL formats CSS Color 4 hsl(H S% L%) or hsl(H S% L% / A%).
	FormatHSL
	// FormatOKLCH formats CSS Color 4 oklch(L% C H) or oklch(L% C H / A%).
	FormatOKLCH
)

// String returns the short human-readable label of f.
func (f Format) String() string {
	return f.core().String()
}

// Next returns the next format in the Hex -> RGB -> HSL -> OKLCH cycle.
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

func (f Format) normalized() Format {
	if f > FormatOKLCH {
		return FormatHex
	}
	return f
}

func (f Format) core() colorcore.Format {
	switch f.normalized() {
	case FormatRGB:
		return colorcore.FormatRGB
	case FormatHSL:
		return colorcore.FormatHSL
	case FormatOKLCH:
		return colorcore.FormatOKLCH
	default:
		return colorcore.FormatHex
	}
}

// ContrastGrade classifies WCAG 2.1 contrast ratios against an opaque backdrop.
type ContrastGrade uint8

const (
	// ContrastUnknown reports that no opaque background was supplied.
	ContrastUnknown ContrastGrade = iota
	// ContrastFail reports a contrast ratio below 3.0:1.
	ContrastFail
	// ContrastAALarge reports a contrast ratio in [3.0:1, 4.5:1).
	ContrastAALarge
	// ContrastAA reports a contrast ratio in [4.5:1, 7.0:1).
	ContrastAA
	// ContrastAAA reports a contrast ratio of at least 7.0:1.
	ContrastAAA
)

// ContrastReading summarizes foreground-over-background contrast evaluation.
type ContrastReading struct {
	Ratio      float64
	Grade      ContrastGrade
	Composited ui.Color
}

// Contrast evaluates WCAG 2.1 contrast of foreground composited over background
// in 8-bit sRGB (via ui.Color.SRGB). Non-opaque backgrounds (A < 255) return
// ContrastUnknown with zero ratio so callers never fabricate accessibility
// grades over unknown backdrops.
func Contrast(foreground, background ui.Color) ContrastReading {
	bgSRGB := background.SRGB()
	ratio, grade, comp := colorcore.Contrast(toCoreRGBA(foreground), toCoreRGBA(bgSRGB), bgSRGB.A == 255)
	return ContrastReading{
		Ratio:      ratio,
		Grade:      fromCoreGrade(grade),
		Composited: fromCoreRGBA(comp),
	}
}

func fromCoreGrade(g colorcore.Grade) ContrastGrade {
	switch g {
	case colorcore.GradeFail:
		return ContrastFail
	case colorcore.GradeAALarge:
		return ContrastAALarge
	case colorcore.GradeAA:
		return ContrastAA
	case colorcore.GradeAAA:
		return ContrastAAA
	default:
		return ContrastUnknown
	}
}

// FormatColor formats the 8-bit sRGB projection of color (color.SRGB()) in the
// requested CSS syntax.
func FormatColor(color ui.Color, format Format) string {
	return colorcore.FormatRGBA8(toCoreRGBA(color), format.core())
}

// ParseColor parses a CSS Hex, transparent, RGB(A), HSL(A), or OKLCH string
// into an 8-bit sRGB ui.Color. Wide-gamut OKLCH colors outside sRGB are mapped
// via CSS Color 4 perceptual gamut mapping (JND = 0.02), reporting clamped=true.
func ParseColor(input string) (color ui.Color, clamped bool, err error) {
	parsed, err := colorcore.Parse(input)
	if err != nil {
		return ui.Color{}, false, err
	}
	return fromCoreRGBA(parsed.RGBA), parsed.Clamped, nil
}

// ColorPickerState holds window-scoped interactive state for one ColorPicker.
// Retain it per logical field and window; it stores no build-scoped UI nodes.
type ColorPickerState struct {
	Open   bool
	Format Format

	seeded         bool
	wasOpen        bool
	editorFocused  bool
	hsv            colorcore.HSVA
	alphaPct       float64
	lastColor      ui.Color
	lastFormat     Format
	draft          string
	manualDraft    bool
	invalid        bool
	gamutClamped   bool
	dragSwatchFrom int
	focusSwatchIdx int
	focusAddBtn    bool
}

// Draft returns the current single-line color input text.
func (s *ColorPickerState) Draft() string {
	if s == nil {
		return ""
	}
	return s.draft
}

// Invalid reports whether the current text draft failed CSS color parsing.
func (s *ColorPickerState) Invalid() bool {
	return s != nil && s.invalid
}

// Clamped reports whether the last accepted text input was clamped or
// perceptually gamut-mapped into 8-bit sRGB.
func (s *ColorPickerState) Clamped() bool {
	return s != nil && s.gamutClamped
}

// Hue returns the retained working hue angle in [0, 360]. Achromatic grays,
// pure white, and pure black preserve this hue across drags and format switches.
func (s *ColorPickerState) Hue() float64 {
	if s == nil {
		return 0
	}
	return s.hsv.H
}

// SetDraft directly replaces the current text draft (including "" to clear)
// without empty checks, concatenation, or confirmation prompts. Valid text
// drafts do not mutate caller color ownership until edited interactively; to
// commit a different 8-bit sRGB color from host code, assign *color directly
// (which overwrites Draft on the next frame), or call ResetDraft to restore
// canonical text when *color already holds the target sRGB value.
func (s *ColorPickerState) SetDraft(text string) {
	if s == nil {
		return
	}
	s.Format = s.Format.normalized()
	s.draft = text
	s.manualDraft = true
	parsed, err := colorcore.Parse(text)
	if err != nil {
		s.invalid = true
		s.gamutClamped = false
		return
	}
	s.invalid = false
	s.gamutClamped = parsed.Clamped
}

// ResetDraft overwrites the text draft with the canonical sRGB representation
// of color in s.Format and clears any invalid or gamut-clamped feedback, even
// when color.SRGB() matches the previously observed *color value.
func (s *ColorPickerState) ResetDraft(color ui.Color) {
	if s == nil {
		return
	}
	s.Format = s.Format.normalized()
	srgb := color.SRGB()
	rgba := toCoreRGBA(srgb)
	s.hsv = colorcore.FromRGBA8WithFallback(rgba, s.hsv.H, s.hsv.S)
	s.alphaPct = s.hsv.A * 100
	s.lastColor = srgb
	s.lastFormat = s.Format
	s.draft = formatWorkingColor(s.hsv, rgba, s.Format)
	s.manualDraft = false
	s.invalid = false
	s.gamutClamped = false
	s.seeded = true
}

func (s *ColorPickerState) normalizeValidDraft(color ui.Color) {
	if s == nil || s.invalid {
		return
	}
	s.Format = s.Format.normalized()
	srgb := color.SRGB()
	s.lastColor = srgb
	s.lastFormat = s.Format
	s.draft = formatWorkingColor(s.hsv, toCoreRGBA(srgb), s.Format)
	s.manualDraft = false
	s.gamutClamped = false
}

func (s *ColorPickerState) sync(color ui.Color) {
	s.Format = s.Format.normalized()
	srgb := color.SRGB()
	rgba := toCoreRGBA(srgb)
	if !s.seeded {
		s.hsv = colorcore.FromRGBA8(rgba)
		s.alphaPct = s.hsv.A * 100
		s.lastColor = srgb
		s.lastFormat = s.Format
		if !s.manualDraft {
			s.draft = formatWorkingColor(s.hsv, rgba, s.Format)
			s.invalid = false
			s.gamutClamped = false
		}
		s.dragSwatchFrom = -1
		s.focusSwatchIdx = -1
		s.seeded = true
		return
	}
	if srgb != s.lastColor {
		// External caller color assignment to a different 8-bit sRGB value
		// directly overwrites the active draft while preserving working hue/sat
		// if the new color is achromatic.
		s.hsv = colorcore.FromRGBA8WithFallback(rgba, s.hsv.H, s.hsv.S)
		s.alphaPct = s.hsv.A * 100
		s.lastColor = srgb
		s.lastFormat = s.Format
		s.draft = formatWorkingColor(s.hsv, rgba, s.Format)
		s.manualDraft = false
		s.invalid = false
		s.gamutClamped = false
		return
	}
	if s.Format != s.lastFormat {
		s.lastFormat = s.Format
		if !s.manualDraft {
			s.draft = formatWorkingColor(s.hsv, rgba, s.Format)
			s.invalid = false
			s.gamutClamped = false
		}
	}
}

func (s *ColorPickerState) applyHSV(hsv colorcore.HSVA, color *ui.Color, onChange func(ui.Color)) {
	s.hsv = clampWorkingHSV(hsv)
	s.alphaPct = s.hsv.A * 100
	rgba := s.hsv.ToRGBA8()
	next := fromCoreRGBA(rgba)
	changed := *color != next
	*color = next
	s.lastColor = next
	s.draft = formatWorkingColor(s.hsv, rgba, s.Format)
	s.manualDraft = false
	s.invalid = false
	s.gamutClamped = false
	if changed && onChange != nil {
		onChange(next)
	}
}

func clampWorkingHSV(x colorcore.HSVA) colorcore.HSVA {
	h := x.H
	if h < 0 {
		h = 0
	} else if h > 360 {
		h = 360
	}
	return colorcore.HSVA{
		H: h,
		S: colorcore.Clamp01(x.S),
		V: colorcore.Clamp01(x.V),
		A: colorcore.Clamp01(x.A),
	}
}

func formatWorkingColor(_ colorcore.HSVA, rgba colorcore.RGBA8, f Format) string {
	return colorcore.FormatRGBA8(rgba, f.core())
}

func toCoreRGBA(c ui.Color) colorcore.RGBA8 {
	s := c.SRGB()
	return colorcore.RGBA8{R: s.R, G: s.G, B: s.B, A: s.A}
}

func fromCoreRGBA(c colorcore.RGBA8) ui.Color {
	return ui.Color{R: c.R, G: c.G, B: c.B, A: c.A}
}
