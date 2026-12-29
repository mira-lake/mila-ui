package colorpicker

import (
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/colorcore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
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
	// Ratio is the WCAG 2.1 contrast ratio in [1.0, 21.0], or 0 when Grade is ContrastUnknown.
	Ratio float64
	// Grade classifies Ratio against WCAG 2.1 thresholds, or ContrastUnknown when background is non-opaque.
	Grade ContrastGrade
	// Composited is the opaque 8-bit sRGB color resulting from compositing foreground over background, or s.Transparent when Grade is ContrastUnknown.
	Composited s.Color
}

// Contrast evaluates WCAG 2.1 contrast of foreground composited over background
// in 8-bit sRGB (via style.Color.SRGB). Non-opaque backgrounds (A < 255) and
// unresolved themed colors (style.Palette, style.LightDark) return
// ContrastUnknown with zero ratio so callers never fabricate accessibility
// grades; resolve themed colors via (*ui.Theme).Resolve first.
func Contrast(foreground, background s.Color) ContrastReading {
	if foreground.Themed() || background.Themed() {
		return ContrastReading{
			Grade:      ContrastUnknown,
			Composited: fromCoreRGBA(colorcore.RGBA8{}),
		}
	}
	bgRGBA := toCoreRGBA(background)
	ratio, grade, comp := colorcore.Contrast(toCoreRGBA(foreground), bgRGBA, bgRGBA.A == 255)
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
// requested CSS syntax. Symbolic themed colors (style.Palette, style.LightDark)
// should be resolved against a *ui.Theme via (*ui.Theme).Resolve before calling
// FormatColor.
func FormatColor(color s.Color, format Format) string {
	return colorcore.FormatRGBA8(toCoreRGBA(color), format.core())
}

// ParseColor parses a CSS Hex, transparent, RGB(A), HSL(A), or OKLCH string
// into an 8-bit sRGB style.Color. Wide-gamut OKLCH colors outside sRGB are
// mapped via CSS Color 4 perceptual gamut mapping (JND = 0.02), reporting
// clamped=true when numeric channel/alpha clamping or perceptual chroma
// reduction (clipped Oklab deltaE >= 0.02) occurs; sub-JND direct clipping does
// not set clamped.
func ParseColor(input string) (color s.Color, clamped bool, err error) {
	parsed, err := colorcore.Parse(input)
	if err != nil {
		return s.Color{}, false, err
	}
	return fromCoreRGBA(parsed.RGBA), parsed.Clamped, nil
}

// State holds window-scoped interactive state for one ColorPicker.
// Retain it per logical field and window; its zero value is ready to use.
// All getters track reactive changes when called inside MyGo reactive scopes
// and are safe to call directly on nil receivers or from handlers.
type State struct {
	open              bool
	format            Format
	rev               *ui.Signal[uint64]
	hsvRev            *ui.Signal[uint64]
	fmtRev            *ui.Signal[uint64]
	draftSig          *ui.Signal[string]
	lastBumpedHSV     colorcore.HSVA
	lastBumpedFmt     Format
	lastColor         weak.Pointer[ui.Signal[s.Color]]
	lastRaw           s.Color
	mountGeneration   uint64
	seeded            bool
	hsv               colorcore.HSVA
	lastRGBA          colorcore.RGBA8
	lastFormat        Format
	draft             string
	manualDraft       bool
	invalid           bool
	gamutClamped      bool
	closedWithClamped bool
}

// NewState constructs a State with initial open and format values.
func NewState(open bool, format Format) *State {
	st := &State{
		open:   open,
		format: format.normalized(),
	}
	st.ensureSignals()
	return st
}

func (st *State) ensureSignals() {
	if st == nil {
		return
	}
	if st.rev == nil {
		st.rev = ui.NewSignal[uint64](0).OwnedWrite()
	}
	if st.hsvRev == nil {
		st.hsvRev = ui.NewSignal[uint64](0).OwnedWrite()
		st.lastBumpedHSV = st.hsv
	}
	if st.fmtRev == nil {
		st.fmtRev = ui.NewSignal[uint64](0).OwnedWrite()
		st.lastBumpedFmt = st.format.normalized()
	}
	if st.draftSig == nil {
		st.draftSig = ui.NewSignal(st.draft).OwnedWrite()
	}
}

func (st *State) bump() {
	if st == nil {
		return
	}
	st.ensureSignals()
	if st.draftSig.Peek() != st.draft {
		st.draftSig.Set(st.draft)
	}
	if st.hsv != st.lastBumpedHSV {
		st.lastBumpedHSV = st.hsv
		st.hsvRev.Set(st.hsvRev.Peek() + 1)
	}
	if norm := st.format.normalized(); norm != st.lastBumpedFmt {
		st.lastBumpedFmt = norm
		st.fmtRev.Set(st.fmtRev.Peek() + 1)
	}
	st.rev.Set(st.rev.Peek() + 1)
}

func (st *State) track() {
	if st == nil {
		return
	}
	st.ensureSignals()
	_ = st.rev.Get()
}

func (st *State) trackHSV() {
	if st == nil {
		return
	}
	st.ensureSignals()
	_ = st.hsvRev.Get()
}

func (st *State) trackFormat() {
	if st == nil {
		return
	}
	st.ensureSignals()
	_ = st.fmtRev.Get()
}

// Open reports whether the picker popover is open.
func (st *State) Open() bool {
	if st == nil {
		return false
	}
	st.track()
	return st.open
}

// SetOpen opens or closes the picker popover. Closing also clears transient
// clamped feedback, including when the state is not currently mounted.
func (st *State) SetOpen(open bool) {
	if st == nil {
		return
	}
	st.ensureSignals()
	if !open {
		st.closeState()
		return
	}
	if st.open {
		return
	}
	st.open = true
	st.closedWithClamped = false
	st.bump()
}

// Format returns the active CSS display/formatting syntax.
func (st *State) Format() Format {
	if st == nil {
		return FormatHex
	}
	st.trackFormat()
	return st.format.normalized()
}

// SetFormat updates the active CSS display/formatting syntax.
func (st *State) SetFormat(format Format) {
	if st == nil {
		return
	}
	st.ensureSignals()
	norm := format.normalized()
	if st.format == norm {
		return
	}
	st.format = norm
	st.bump()
}

// Draft returns the current single-line color input text.
func (st *State) Draft() string {
	if st == nil {
		return ""
	}
	st.track()
	return st.draft
}

// Invalid reports whether the current text draft failed CSS color parsing.
func (st *State) Invalid() bool {
	if st == nil {
		return false
	}
	st.track()
	return st.invalid
}

// Clamped reports whether the active color came from a clamped or perceptually
// gamut-mapped text draft. It persists across submit normalization, editor blur,
// and format switches, and clears on subsequent in-gamut edits, slider or swatch
// selection, host color updates or rebinds, ResetDraft, or closing the panel.
func (st *State) Clamped() bool {
	if st == nil {
		return false
	}
	st.track()
	return st.gamutClamped
}

// Hue returns the retained working hue angle in [0, 360]. Achromatic grays,
// pure white, and pure black preserve this hue across drags and format switches.
func (st *State) Hue() float64 {
	if st == nil {
		return 0
	}
	st.trackHSV()
	return st.hsv.H
}

// SetDraft directly replaces the current text draft (including "" to clear)
// without empty checks, concatenation, or confirmation prompts. Valid text
// drafts do not mutate caller color ownership until edited interactively; to
// commit a different 8-bit sRGB color from host code, update the bound color
// signal directly (which overwrites Draft), or call ResetDraft to restore
// canonical text when the bound signal already holds the target sRGB value.
func (st *State) SetDraft(text string) {
	if st == nil {
		return
	}
	st.ensureSignals()
	st.format = st.format.normalized()
	st.draft = text
	st.manualDraft = true
	st.closedWithClamped = false
	parsed, err := colorcore.Parse(text)
	if err != nil {
		st.invalid = true
		st.gamutClamped = false
		st.bump()
		return
	}
	st.invalid = false
	st.gamutClamped = parsed.Clamped
	st.bump()
}

// ResetDraft overwrites the text draft with the canonical sRGB representation
// of color in st.Format() and clears any invalid or gamut-clamped feedback,
// even when color.SRGB() matches the previously observed bound value.
func (st *State) ResetDraft(color s.Color) {
	if st == nil {
		return
	}
	st.ensureSignals()
	st.closedWithClamped = false
	st.syncValue(color)
	st.normalizeDraft(color)
	st.bump()
}

// Dismiss closes the picker popover and clears transient clamped feedback
// while keeping the state reusable. Safe on a nil receiver and idempotent.
func (st *State) Dismiss() {
	if st == nil {
		return
	}
	st.ensureSignals()
	st.closeState()
}

func (st *State) closeState() bool {
	if !st.open && !st.gamutClamped {
		return false
	}
	st.closedWithClamped = st.gamutClamped
	st.open = false
	st.gamutClamped = false
	st.bump()
	return true
}

func (st *State) normalizeDraft(color s.Color) {
	st.normalizeDraftResolved(color, nil)
}

func (st *State) normalizeDraftResolved(color s.Color, native *ui.Theme) {
	st.normalizeDraftTextResolved(color, native)
	st.gamutClamped = false
}

func (st *State) normalizeDraftText(color s.Color) {
	st.normalizeDraftTextResolved(color, nil)
}

func (st *State) normalizeDraftTextResolved(color s.Color, native *ui.Theme) {
	st.draft = formatResolvedColor(native, color, st.format.normalized())
	st.manualDraft = false
	st.invalid = false
}

// mountColor seeds st for the mounted color signal, clearing stale draft and
// gamut-clamped state when the same *State is remounted onto a different signal.
func (st *State) mountColor(colorSig *ui.Signal[s.Color], native *ui.Theme) {
	st.mountGeneration++
	st.ensureSignals()
	prevHSV := st.hsv
	prevDraft := st.draft
	prevInvalid := st.invalid
	prevClamped := st.gamutClamped
	prevFormat := st.format

	var zeroWeak weak.Pointer[ui.Signal[s.Color]]
	nextWeak := zeroWeak
	if colorSig != nil {
		nextWeak = weak.Make(colorSig)
	}
	if st.lastColor != zeroWeak && st.lastColor != nextWeak {
		st.seeded = false
		st.manualDraft = false
		st.gamutClamped = false
	}
	if colorSig != nil {
		st.lastColor = nextWeak
		raw := colorSig.Peek()
		st.syncResolved(raw, native, raw != st.lastRaw)
	}
	if st.hsv != prevHSV || st.draft != prevDraft || st.invalid != prevInvalid ||
		st.gamutClamped != prevClamped || st.format != prevFormat || st.draftSig.Peek() != st.draft {
		st.bump()
	}
}

func (st *State) syncValue(color s.Color) bool {
	return st.syncResolved(color, nil, true)
}

func (st *State) syncResolved(color s.Color, native *ui.Theme, rawChanged bool) bool {
	st.lastRaw = color
	st.format = st.format.normalized()
	rgba := toCoreRGBAResolved(native, color)
	if !st.seeded {
		st.hsv = colorcore.FromRGBA8(rgba)
		st.lastRGBA = rgba
		st.lastFormat = st.format
		if !st.manualDraft {
			st.normalizeDraft(fromCoreRGBA(rgba))
		}
		st.seeded = true
		return true
	}
	if rgba != st.lastRGBA {
		st.hsv = hsvFromRGBAWithWorkingFallback(rgba, st.hsv.H, st.hsv.S)
		st.lastRGBA = rgba
		st.lastFormat = st.format
		if rawChanged || !st.manualDraft {
			st.normalizeDraft(fromCoreRGBA(rgba))
		}
		return true
	}
	if st.format != st.lastFormat {
		st.lastFormat = st.format
		if !st.manualDraft {
			st.normalizeDraftText(fromCoreRGBA(rgba))
			return true
		}
	}
	return false
}

// hsvFromRGBAWithWorkingFallback converts rgba to working HSVA while preserving
// fallbackHue across the full closed [0, 360] rail interval (including 360°)
// for achromatic colors.
func hsvFromRGBAWithWorkingFallback(rgba colorcore.RGBA8, fallbackHue, fallbackSat float64) colorcore.HSVA {
	hsv := colorcore.FromRGBA8WithFallback(rgba, fallbackHue, fallbackSat)
	if rgba.R == rgba.G && rgba.G == rgba.B && fallbackHue >= 0 && fallbackHue <= 360 {
		hsv.H = fallbackHue
	}
	return hsv
}

func (st *State) applyHSVResolved(hsv colorcore.HSVA, colorSig *ui.Signal[s.Color], native *ui.Theme, onChange func(s.Color)) {
	st.hsv = clampWorkingHSV(hsv)
	next := fromCoreRGBA(st.hsv.ToRGBA8())
	st.normalizeDraft(next)
	st.adoptColorResolved(colorSig, next, native, onChange)
}

func (st *State) adoptColorResolved(colorSig *ui.Signal[s.Color], next s.Color, native *ui.Theme, onChange func(s.Color)) {
	nextRGBA := toCoreRGBA(next)
	st.lastRGBA = nextRGBA
	if colorSig == nil {
		st.bump()
		return
	}
	if toCoreRGBAResolved(native, colorSig.Peek()) == nextRGBA {
		st.bump()
		return
	}
	colorSig.Set(next)
	st.lastRaw = next
	st.bump()
	if onChange != nil {
		generation := st.mountGeneration
		onChange(next)
		if generation != st.mountGeneration {
			return
		}
	}
	// If the host replaced the color inside OnChange, immediately sync working
	// HSV and draft to the host's replacement value.
	after := colorSig.Peek()
	if toCoreRGBAResolved(native, after) != st.lastRGBA {
		st.syncResolved(after, native, true)
		st.bump()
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

func nativeTheme(tok *theme.Tokens) *ui.Theme {
	if tok != nil && tok.Native != nil {
		return tok.Native
	}
	return nil
}

func toCoreRGBA(c s.Color) colorcore.RGBA8 {
	sr := c.SRGB()
	return colorcore.RGBA8{R: sr.R, G: sr.G, B: sr.B, A: sr.A}
}

func toCoreRGBAResolved(native *ui.Theme, c s.Color) colorcore.RGBA8 {
	return toCoreRGBA(paintutil.Color(native, c))
}

func formatResolvedColor(native *ui.Theme, c s.Color, format Format) string {
	return colorcore.FormatRGBA8(toCoreRGBAResolved(native, c), format.core())
}

func fromCoreRGBA(c colorcore.RGBA8) s.Color {
	return theme.SRGBA8(c.R, c.G, c.B, c.A)
}

func packRGBA8(c colorcore.RGBA8) uint64 {
	return uint64(c.R)<<24 | uint64(c.G)<<16 | uint64(c.B)<<8 | uint64(c.A)
}
