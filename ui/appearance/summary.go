package appearance

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	tooltipDelayBrisk    = 3 * time.Second / 10 // 300 ms
	tooltipDelayStandard = 3 * time.Second / 5  // 600 ms
	tooltipDelayCalm     = time.Second          // 1000 ms

	defaultBaseSizeDIP float32 = 14
	zoomMin            float32 = 0.25
	zoomMax            float32 = 5.0

	presetOptionPrefix = "p:"
)

var presetsByMode = map[theme.AppearanceMode][]theme.PresetInfo{
	theme.AppearanceLight: theme.PresetsFor(theme.AppearanceLight),
	theme.AppearanceDark:  theme.PresetsFor(theme.AppearanceDark),
}

func isFinite32(v float32) bool {
	return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0)
}

func canonicalFloat32Bits(v float32) uint32 {
	if math.IsNaN(float64(v)) {
		return 0x7fc00000
	}
	if v == 0 {
		return 0
	}
	return math.Float32bits(v)
}

func tintBitsOf(t theme.Tint) uint32 {
	if !t.IsSet() {
		return 0
	}
	return canonicalFloat32Bits(t.Amount(theme.DefaultTintAmount))
}

type themeSnapshotKey struct {
	mode             theme.AppearanceMode
	lightPreset      theme.PresetID
	darkPreset       theme.PresetID
	accent           s.Color
	radius           theme.RadiusStyle
	tintSet          bool
	tintBits         uint32
	panelMaterial    theme.PanelMaterial
	uiFont           string
	monoFont         string
	readingFont      string
	baseSizeBits     uint32
	readingSizeBits  uint32
	highContrast     bool
	highContrastDiff bool
	reduceMotion     bool
}

func canonicalThemeKey(t theme.AppearanceOptions) themeSnapshotKey {
	return themeSnapshotKey{
		mode:             normalizeMode(t.Mode),
		lightPreset:      t.LightPreset,
		darkPreset:       t.DarkPreset,
		accent:           t.Accent,
		radius:           t.Radius,
		tintSet:          t.Tint.IsSet(),
		tintBits:         tintBitsOf(t.Tint),
		panelMaterial:    t.PanelMaterial,
		uiFont:           t.Typography.UIFont,
		monoFont:         t.Typography.MonoFont,
		readingFont:      t.Typography.ReadingFont,
		baseSizeBits:     canonicalFloat32Bits(t.Typography.BaseSize),
		readingSizeBits:  canonicalFloat32Bits(t.Typography.ReadingSize),
		highContrast:     t.HighContrast,
		highContrastDiff: t.HighContrastDiff,
		reduceMotion:     t.ReduceMotion,
	}
}

func (k themeSnapshotKey) withTint(t theme.Tint) themeSnapshotKey {
	k.tintSet = t.IsSet()
	k.tintBits = tintBitsOf(t)
	return k
}

func (k themeSnapshotKey) withoutTint() themeSnapshotKey {
	k.tintSet = false
	k.tintBits = 0
	return k
}

func normalizeAccentColor(c s.Color) s.Color {
	if c.A == 0 {
		return s.Color{}
	}
	if c.Themed() {
		return c
	}
	return theme.SRGBA8(c.R, c.G, c.B, 255)
}

func effectiveRadius(style theme.RadiusStyle) theme.RadiusStyle {
	switch style {
	case theme.RadiusSharp:
		return theme.RadiusSharp
	case theme.RadiusSoft:
		return theme.RadiusSoft
	default:
		return theme.RadiusCompact
	}
}

func effectivePanelMaterial(m theme.PanelMaterial) theme.PanelMaterial {
	if m == theme.PanelTranslucent {
		return theme.PanelTranslucent
	}
	return theme.PanelSolid
}

func effectiveCodeStyle(style codeblock.CodeStyle) codeblock.CodeStyle {
	switch style {
	case codeblock.CodeStyleMila,
		codeblock.CodeStyleClassic,
		codeblock.CodeStyleCatppuccin,
		codeblock.CodeStyleGitHub,
		codeblock.CodeStyleTokyoNight,
		codeblock.CodeStyleDracula:
		return style
	default:
		return codeblock.CodeStyleAuto
	}
}

// ThemeModifiedCount counts how many Section 1 (theme, color, shape, contrast,
// syntax) fields in v differ from the default Dark Moon configuration. Both
// LightPreset and DarkPreset are counted independently regardless of the active
// Mode, matching section and page reset semantics.
func ThemeModifiedCount(v SettingsValue) int {
	opts := v.Theme
	n := 0
	if normalizeMode(opts.Mode) != theme.AppearanceDark {
		n++
	}
	if effectivePresetID(theme.AppearanceLight, opts.LightPreset) != theme.PresetMoon {
		n++
	}
	if effectivePresetID(theme.AppearanceDark, opts.DarkPreset) != theme.PresetMoon {
		n++
	}
	if normalizeAccentColor(opts.Accent).A != 0 {
		n++
	}
	if opts.Tint.IsSet() {
		n++
	}
	if effectiveRadius(opts.Radius) != theme.RadiusCompact {
		n++
	}
	if effectivePanelMaterial(opts.PanelMaterial) != theme.PanelSolid {
		n++
	}
	if opts.HighContrast {
		n++
	}
	if opts.HighContrastDiff {
		n++
	}
	if effectiveCodeStyle(v.CodeStyle) != codeblock.CodeStyleAuto {
		n++
	}
	return n
}

// LayoutModifiedCount counts how many Section 2 (zoom, reading width, and
// typography) fields in v differ from standard defaults.
func LayoutModifiedCount(v SettingsValue) int {
	opts := v.Theme
	n := 0
	if isZoomModified(v.Zoom) {
		n++
	}
	if effectiveReadingWidth(v.ReadingWidth) != ReadingWidthRegular {
		n++
	}
	if hasExplicitReadingSize(opts) {
		n++
	}
	if strings.TrimSpace(opts.Typography.UIFont) != "" {
		n++
	}
	if strings.TrimSpace(opts.Typography.MonoFont) != "" {
		n++
	}
	if isBaseSizeModified(opts) {
		n++
	}
	if strings.TrimSpace(opts.Typography.ReadingFont) != "" {
		n++
	}
	return n
}

// MotionModifiedCount counts how many Section 3 (frame-rate cap, reduced motion,
// background throttling, and tooltip delay) fields in v differ from defaults.
func MotionModifiedCount(v SettingsValue) int {
	n := 0
	if isMaxFPSModified(v.Motion.MaxFPS) {
		n++
	}
	if v.Motion.ReduceMotion {
		n++
	}
	if v.Motion.NoBackgroundThrottle {
		n++
	}
	if !isStandardTooltipDelay(v.TooltipDelay) {
		n++
	}
	return n
}

// TotalModifiedCount returns the sum of ThemeModifiedCount, LayoutModifiedCount,
// and MotionModifiedCount for v.
func TotalModifiedCount(v SettingsValue) int {
	return ThemeModifiedCount(v) + LayoutModifiedCount(v) + MotionModifiedCount(v)
}

// ContextSummary formats a concise single-line localized summary of v (mode,
// active preset, corner radius, zoom percentage, reading width, and FPS/motion).
func ContextSummary(v SettingsValue) string {
	return messages(i18n.ResolveLocale()).summary(v)
}

func (m messages) summary(v SettingsValue) string {
	parts := make([]string, 0, 6)
	mode := normalizeMode(v.Theme.Mode)
	parts = append(parts, m.modeLabel(mode))

	if mode != theme.AppearanceBlack {
		parts = append(parts, m.presetLabel(resolvePresetInfo(mode, activePresetID(v.Theme, mode))))
	}

	switch effectiveRadius(v.Theme.Radius) {
	case theme.RadiusSharp:
		parts = append(parts, m.text("appearanceRadiusSharp"))
	case theme.RadiusSoft:
		parts = append(parts, m.text("appearanceRadiusSoft"))
	default:
		parts = append(parts, m.text("appearanceRadiusCompact"))
	}

	parts = append(parts, fmt.Sprintf("%d%%", int(math.Round(float64(effectiveZoom(v.Zoom)*100)))))

	switch effectiveReadingWidth(v.ReadingWidth) {
	case ReadingWidthWide:
		parts = append(parts, m.text("appearanceReadingWidthWideShort"))
	case ReadingWidthFull:
		parts = append(parts, m.text("appearanceReadingWidthFull"))
	default:
		parts = append(parts, m.text("appearanceReadingWidthRegularShort"))
	}

	parts = append(parts, m.motionFPSLabel(v.Motion))
	return strings.Join(parts, " · ")
}

func normalizeMode(mode theme.AppearanceMode) theme.AppearanceMode {
	switch mode {
	case theme.AppearanceDark, theme.AppearanceBlack:
		return mode
	default:
		return theme.AppearanceLight
	}
}

func activePresetID(opts theme.AppearanceOptions, mode theme.AppearanceMode) theme.PresetID {
	if mode == theme.AppearanceDark {
		return opts.DarkPreset
	}
	return opts.LightPreset
}

func presetsForMode(mode theme.AppearanceMode) []theme.PresetInfo {
	return presetsByMode[normalizeMode(mode)]
}

func resolvePresetInfo(mode theme.AppearanceMode, id theme.PresetID) theme.PresetInfo {
	mode = normalizeMode(mode)
	if mode == theme.AppearanceBlack {
		return theme.PresetInfo{Mode: theme.AppearanceBlack}
	}
	presets := presetsForMode(mode)
	for _, info := range presets {
		if info.ID == id {
			return info
		}
	}
	if len(presets) > 0 {
		return presets[0]
	}
	return theme.PresetInfo{Mode: mode, ID: theme.PresetMoon, Name: "Moon"}
}

func effectivePresetID(mode theme.AppearanceMode, id theme.PresetID) theme.PresetID {
	return resolvePresetInfo(mode, id).ID
}

func presetOptionID(id theme.PresetID) string {
	return presetOptionPrefix + string(id)
}

func presetFromOptionID(id string) theme.PresetID {
	if rest, ok := strings.CutPrefix(id, presetOptionPrefix); ok {
		return theme.PresetID(rest)
	}
	if id == "" {
		return theme.PresetMoon
	}
	return theme.PresetID(id)
}

func (m messages) modeLabel(mode theme.AppearanceMode) string {
	switch normalizeMode(mode) {
	case theme.AppearanceBlack:
		return m.text("appearanceModeBlack")
	case theme.AppearanceDark:
		return m.text("appearanceModeDark")
	default:
		return m.text("appearanceModeLight")
	}
}

func (m messages) modeAndPresetSummary(mode theme.AppearanceMode, preset theme.PresetID) string {
	mode = normalizeMode(mode)
	if mode == theme.AppearanceBlack {
		return m.modeLabel(mode)
	}
	return m.modeLabel(mode) + " · " + m.presetLabel(resolvePresetInfo(mode, preset))
}

func effectiveZoom(z float32) float32 {
	if z <= 0 || !isFinite32(z) {
		return 1
	}
	return max(zoomMin, min(zoomMax, z))
}

func isZoomModified(z float32) bool {
	return math.Abs(float64(effectiveZoom(z)-1.0)) > 0.001
}

func effectiveReadingWidth(w ReadingWidth) ReadingWidth {
	switch w {
	case ReadingWidthWide:
		return ReadingWidthWide
	case ReadingWidthFull:
		return ReadingWidthFull
	default:
		return ReadingWidthRegular
	}
}

func effectiveBaseSize(opts theme.AppearanceOptions) float32 {
	bs := opts.Typography.BaseSize
	if bs <= 0 || !isFinite32(bs) {
		return defaultBaseSizeDIP
	}
	return max(theme.BaseSizeMin, min(theme.BaseSizeMax, bs))
}

func isBaseSizeModified(opts theme.AppearanceOptions) bool {
	return math.Abs(float64(effectiveBaseSize(opts)-defaultBaseSizeDIP)) > 0.001
}

func baseSizeOptionID(opts theme.AppearanceOptions) string {
	bs := effectiveBaseSize(opts)
	rounded := math.Round(float64(bs))
	if math.Abs(float64(bs)-rounded) <= 0.001 {
		return strconv.Itoa(int(rounded))
	}
	return ""
}

func formatDIP(size float32) string {
	rounded := math.Round(float64(size))
	if math.Abs(float64(size)-rounded) <= 0.001 {
		return fmt.Sprintf("%d DIP", int(rounded))
	}
	return fmt.Sprintf("%g DIP", size)
}

func hasExplicitReadingSize(opts theme.AppearanceOptions) bool {
	rs := opts.Typography.ReadingSize
	return rs > 0 && isFinite32(rs)
}

func followReadingSize(opts theme.AppearanceOptions) float32 {
	return max(theme.ReadingSizeMin, min(theme.ReadingSizeMax, effectiveBaseSize(opts)+2))
}

func effectiveReadingSize(opts theme.AppearanceOptions) float32 {
	if !hasExplicitReadingSize(opts) {
		return followReadingSize(opts)
	}
	return max(theme.ReadingSizeMin, min(theme.ReadingSizeMax, opts.Typography.ReadingSize))
}

func readingSize(opts theme.AppearanceOptions) float64 {
	return float64(effectiveReadingSize(opts))
}

func effectiveTooltipDelay(d time.Duration) time.Duration {
	if d <= 0 {
		return tooltipDelayStandard
	}
	return d
}

func isStandardTooltipDelay(d time.Duration) bool {
	return effectiveTooltipDelay(d) == tooltipDelayStandard
}

func tooltipDelayID(d time.Duration) string {
	switch effectiveTooltipDelay(d) {
	case tooltipDelayBrisk:
		return "brisk"
	case tooltipDelayStandard:
		return "standard"
	case tooltipDelayCalm:
		return "calm"
	default:
		return ""
	}
}

func tooltipDelayFromID(id string) time.Duration {
	switch id {
	case "brisk":
		return tooltipDelayBrisk
	case "calm":
		return tooltipDelayCalm
	default:
		return tooltipDelayStandard
	}
}

func effectiveMaxFPS(fps float32) float32 {
	if fps <= 0 || !isFinite32(fps) {
		return motion.FPSAuto
	}
	return fps
}

func isMaxFPSModified(fps float32) bool {
	return effectiveMaxFPS(fps) != motion.FPSAuto
}

func (m messages) motionFPSLabel(policy motion.Policy) string {
	if policy.ReduceMotion {
		return m.text("appearanceMotionReducedShort")
	}
	eff := effectiveMaxFPS(policy.MaxFPS)
	if eff == motion.FPSAuto {
		return m.text("appearanceFPSAutoShort")
	}
	if eff >= 1 && eff <= 1e6 && float64(eff) == math.Trunc(float64(eff)) {
		return fmt.Sprintf("%d FPS", int(eff))
	}
	return fmt.Sprintf("%g FPS", eff)
}

func motionFPSID(fps float32) string {
	switch effectiveMaxFPS(fps) {
	case motion.FPSAuto:
		return "auto"
	case motion.FPS120:
		return "120"
	case motion.FPS60:
		return "60"
	case motion.FPS30:
		return "30"
	default:
		return ""
	}
}

func motionFPSFromID(id string) float32 {
	switch id {
	case "120":
		return motion.FPS120
	case "60":
		return motion.FPS60
	case "30":
		return motion.FPS30
	default:
		return motion.FPSAuto
	}
}

func zoomStopID(z float32) string {
	return fmt.Sprintf("%d", int(math.Round(float64(z*100))))
}

func zoomLevelID(z float32) string {
	eff := effectiveZoom(z)
	for _, level := range theme.ZoomLevels() {
		if math.Abs(float64(eff-level)) <= 0.001 {
			return zoomStopID(level)
		}
	}
	return ""
}

func zoomFromID(id string) float32 {
	for _, z := range theme.ZoomLevels() {
		if zoomStopID(z) == id {
			return z
		}
	}
	return 1.0
}

func radiusID(style theme.RadiusStyle) string {
	switch effectiveRadius(style) {
	case theme.RadiusSharp:
		return "sharp"
	case theme.RadiusSoft:
		return "soft"
	default:
		return "compact"
	}
}

func radiusFromID(id string) theme.RadiusStyle {
	switch id {
	case "sharp":
		return theme.RadiusSharp
	case "soft":
		return theme.RadiusSoft
	default:
		return theme.RadiusCompact
	}
}
