package appearance

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	tooltipDelayBrisk    = 3 * time.Second / 10 // 300 ms
	tooltipDelayBriskMax = 2 * time.Second / 5  // 400 ms
	tooltipDelayStandard = 3 * time.Second / 5  // 600 ms
	tooltipDelayCalmMin  = 4 * time.Second / 5  // 800 ms
	tooltipDelayCalm     = time.Second          // 1000 ms
)

// ThemeModifiedCount counts how many Section 1 (theme, color, shape, contrast,
// syntax) fields in v differ from the default Dark Moon configuration. Both
// LightPreset and DarkPreset are counted independently regardless of the active
// Mode, matching section and page reset semantics.
func ThemeModifiedCount(v SettingsValue) int {
	opts := v.Theme
	var defaults theme.AppearanceOptions
	mode := normalizeMode(opts.Mode)
	n := 0
	if mode != theme.AppearanceDark {
		n++
	}
	if opts.LightPreset != defaults.LightPreset {
		n++
	}
	if opts.DarkPreset != defaults.DarkPreset {
		n++
	}
	if opts.Accent.A != 0 {
		n++
	}
	if opts.Tint.IsSet() {
		n++
	}
	if opts.Radius != theme.RadiusCompact {
		n++
	}
	if opts.PanelMaterial != theme.PanelSolid {
		n++
	}
	if opts.HighContrast {
		n++
	}
	if opts.HighContrastDiff {
		n++
	}
	if v.CodeStyle != codeblock.CodeStyleAuto {
		n++
	}
	return n
}

// LayoutModifiedCount counts how many Section 2 (zoom, reading width, and
// typography) fields in v differ from standard defaults.
func LayoutModifiedCount(v SettingsValue) int {
	opts := v.Theme
	n := 0
	if math.Abs(float64(effectiveZoom(v.Zoom)-1.0)) > 0.001 {
		n++
	}
	if effectiveReadingWidth(v.ReadingWidth) != ReadingWidthRegular {
		n++
	}
	if opts.Typography.ReadingSize != 0 {
		n++
	}
	if opts.Typography.UIFont != "" {
		n++
	}
	if opts.Typography.MonoFont != "" {
		n++
	}
	if effectiveBaseSizeDIP(opts) != 14 {
		n++
	}
	if opts.Typography.ReadingFont != "" {
		n++
	}
	return n
}

// MotionModifiedCount counts how many Section 3 (frame-rate cap, reduced motion,
// background throttling, and tooltip delay) fields in v differ from defaults.
func MotionModifiedCount(v SettingsValue) int {
	n := 0
	if v.Motion.MaxFPS != motion.FPSAuto {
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

	switch v.Theme.Radius {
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

	if v.Motion.ReduceMotion {
		parts = append(parts, m.text("appearanceMotionReducedShort"))
	} else {
		switch v.Motion.MaxFPS {
		case motion.FPS120:
			parts = append(parts, "120 FPS")
		case motion.FPS60:
			parts = append(parts, "60 FPS")
		case motion.FPS30:
			parts = append(parts, "30 FPS")
		default:
			parts = append(parts, m.text("appearanceFPSAutoShort"))
		}
	}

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

func resolvePresetInfo(mode theme.AppearanceMode, id theme.PresetID) theme.PresetInfo {
	mode = normalizeMode(mode)
	if mode == theme.AppearanceBlack {
		return theme.PresetInfo{Mode: theme.AppearanceBlack}
	}
	presets := theme.PresetsFor(mode)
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

func presetOptionID(id theme.PresetID) string {
	var defaults theme.AppearanceOptions
	if id == defaults.LightPreset {
		return "moon"
	}
	return string(id)
}

func presetFromOptionID(id string) theme.PresetID {
	if id == "" || id == "moon" {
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

func (m messages) modeAndPresetSummary(opts theme.AppearanceOptions) string {
	mode := normalizeMode(opts.Mode)
	if mode == theme.AppearanceBlack {
		return m.modeLabel(mode)
	}
	return m.modeLabel(mode) + " · " + m.presetLabel(resolvePresetInfo(mode, activePresetID(opts, mode)))
}

func effectiveZoom(z float32) float32 {
	if z <= 0 || math.IsNaN(float64(z)) || math.IsInf(float64(z), 0) {
		return 1
	}
	return z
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

func effectiveBaseSizeDIP(opts theme.AppearanceOptions) int {
	bs := opts.Typography.BaseSize
	if bs <= 0 || math.IsNaN(float64(bs)) || math.IsInf(float64(bs), 0) {
		return 14
	}
	v := int(math.Round(float64(bs)))
	if v < int(theme.BaseSizeMin) {
		return int(theme.BaseSizeMin)
	}
	if v > int(theme.BaseSizeMax) {
		return int(theme.BaseSizeMax)
	}
	return v
}

func isStandardTooltipDelay(d time.Duration) bool {
	return d == 0 || d == tooltipDelayStandard
}

func tooltipDelayID(d time.Duration) string {
	switch {
	case d > 0 && d <= tooltipDelayBriskMax:
		return "brisk"
	case d >= tooltipDelayCalmMin:
		return "calm"
	default:
		return "standard"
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

func motionFPSID(fps float32) string {
	switch {
	case fps == motion.FPS120:
		return "120"
	case fps == motion.FPS60:
		return "60"
	case fps == motion.FPS30:
		return "30"
	default:
		return "auto"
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

func zoomLevelID(z float32) string {
	snapped := theme.StepZoom(effectiveZoom(z), 0)
	return fmt.Sprintf("%d", int(math.Round(float64(snapped*100))))
}

func zoomFromID(id string) float32 {
	for _, z := range theme.ZoomLevels() {
		if fmt.Sprintf("%d", int(math.Round(float64(z*100)))) == id {
			return z
		}
	}
	return 1.0
}

func radiusID(style theme.RadiusStyle) string {
	switch style {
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
