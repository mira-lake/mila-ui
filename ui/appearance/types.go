package appearance

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/colorpicker"
	uimarkdown "github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ReadingWidth identifies the preferred prose column width mode.
type ReadingWidth string

const (
	// ReadingWidthRegular caps prose and composer columns at the 680 DIP regular measure.
	ReadingWidthRegular ReadingWidth = "regular"
	// ReadingWidthWide widens prose and composer columns to the 960 DIP wide measure.
	ReadingWidthWide ReadingWidth = "wide"
	// ReadingWidthFull lets prose expand across available width while composers keep their cap.
	ReadingWidthFull ReadingWidth = "full"
)

// AccentChoice describes one selectable primary accent color swatch. Within
// SettingsOptions.Accents, ID must be non-empty and unique and Color must be
// unique; entries with an empty ID, duplicate ID, or duplicate Color are skipped.
type AccentChoice struct {
	ID    string
	Label string
	Color ui.Color
}

// FontChoice describes one selectable font family entry for UI or code pickers.
type FontChoice struct {
	ID     string
	Label  string
	Family string
}

// ThemePickerState retains disclosure, live-preview sub-widget state, and the
// candidate token swatch cache for one mounted ThemePicker. Zero value is ready
// to use with PreviewExpanded set to false (collapsed by default). It owns no
// background handles or timers and requires no Close call.
type ThemePickerState struct {
	// PreviewExpanded controls whether the Layer 3 live workbench preview is open.
	PreviewExpanded bool

	previewToolExpanded bool
	previewMarkdown     *uimarkdown.State
	swatchCacheReady    bool
	swatchCacheKey      swatchCacheKey
	swatches            map[string]presetSwatch
}

// ThemePickerOptions configures the three-tier progressive-disclosure theme
// selector. All labels default to localized Mila UI copy when left empty.
type ThemePickerOptions struct {
	Label          string
	PresetLabel    string
	HidePreview    bool
	AvailableWidth float32
	CodeStyle      codeblock.CodeStyle
	ReadingWidth   ReadingWidth
	Motion         motion.Policy
	Disabled       bool
	ReduceMotion   bool
	OnChange       func(theme.AppearanceOptions)
}

// SettingsValue holds the caller-owned committed snapshot rendered by
// SettingsPanel. Theme.Tint is the single committed global tint truth source;
// keep transient drag previews on the adopted *theme.Appearance rather than
// mutating Theme.Tint until OnTintCommit runs. Zero fields resolve to standard
// defaults (1.0 zoom, regular reading width, auto code style, standard 600 ms
// tooltip delay, unset global tint).
type SettingsValue struct {
	Theme        theme.AppearanceOptions
	CodeStyle    codeblock.CodeStyle
	Zoom         float32
	ReadingWidth ReadingWidth
	Motion       motion.Policy
	TooltipDelay time.Duration
}

// SettingsState retains ephemeral disclosure, scroll, slider-edit, color-picker,
// and custom-font draft state for one mounted SettingsPanel. Retain one value
// per logical view and window. PreviewExpanded starts false (collapsed); on a
// zero-initialized value, PreviewPinned initializes to true on first render.
// Use NewSettingsState when pre-configuring PreviewPinned before the first build.
// It owns no background handles or timers and requires no Close call.
type SettingsState struct {
	Theme                  ThemePickerState
	PreviewExpanded        bool
	PreviewPinned          bool
	PreviewScroll          ui.ScrollState
	ContrastOpen           bool
	AdvancedTypographyOpen bool
	MotionAdvancedOpen     bool
	CustomAccent           ui.Color

	initialized           bool
	tintCommitted         theme.Tint
	tintEdit              settings.SliderEdit
	readingSizeEdit       settings.SliderEdit
	readingSizeVal        float64
	readingDragging       bool
	readingSawPreview     bool
	readingInit           bool
	readingDragGen        uint64
	readingDragBase       theme.AppearanceOptions
	readingStartOpt       float32
	readingLastPreview    float32
	lastReadingBase       float32
	lastReadingOpt        float32
	accentPicker          colorpicker.State
	readingFontSynced     bool
	lastSharedReadingFont string
	readingFontCustom     bool
	customReadingFont     string
}

// NewSettingsState returns an initialized SettingsState with the live preview
// collapsed and pinned preference enabled so callers may adjust PreviewPinned
// before the first render.
func NewSettingsState() SettingsState {
	return SettingsState{
		PreviewPinned: true,
		initialized:   true,
	}
}

func (s *SettingsState) ensureInit(fallbackAccent ui.Color) {
	if !s.initialized {
		s.initialized = true
		s.PreviewPinned = true
	}
	if s.CustomAccent.A == 0 {
		if len(curatedAccentSeeds) > 0 {
			s.CustomAccent = curatedAccentSeeds[0].color
		} else {
			s.CustomAccent = fallbackAccent
		}
	}
}

// ResetDrafts clears transient slider-drag and custom reading font draft fields
// without discarding disclosure or scroll state. Call when host state resets
// externally (for example after restoring all defaults).
func (s *SettingsState) ResetDrafts() {
	if s == nil {
		return
	}
	abortReadingSizeDrag(s)
	s.readingFontCustom = false
	s.customReadingFont = ""
	s.lastSharedReadingFont = ""
	s.readingFontSynced = true
}

func (s *SettingsState) syncReadingFontState(shared string) string {
	isFollow := shared == ""
	isSerif := !isFollow && strings.EqualFold(fontStackLead(shared), "Georgia")
	if !s.readingFontSynced || shared != s.lastSharedReadingFont {
		s.readingFontSynced = true
		s.lastSharedReadingFont = shared
		if isFollow || isSerif {
			s.readingFontCustom = false
		} else {
			s.readingFontCustom = true
			s.customReadingFont = shared
		}
	}
	switch {
	case s.readingFontCustom:
		return "custom"
	case isFollow:
		return "follow"
	case isSerif:
		return "serif"
	default:
		return "custom"
	}
}

// SettingsOptions configures SettingsPanel presentation, optional font/accent
// catalogs, and host change callbacks.
type SettingsOptions struct {
	Title                string
	Description          string
	MaxWidth             float32
	ViewportHeight       float32
	FillHeight           bool
	AvailableWidth       float32
	HidePreview          bool
	HideHeader           bool
	HostUIFont           string
	Accents              []AccentChoice
	UIFonts              []FontChoice
	MonoFonts            []FontChoice
	Disabled             bool
	ReduceMotion         bool
	OnThemeChange        func(theme.AppearanceOptions)
	OnTintPreview        func(theme.Tint)
	OnTintCommit         func(theme.Tint)
	OnCodeStyleChange    func(codeblock.CodeStyle)
	OnZoomChange         func(float32)
	OnReadingWidthChange func(ReadingWidth)
	OnMotionChange       func(motion.Policy)
	OnTooltipDelayChange func(time.Duration)
	OnResetAll           func()
}

// PresetLabel returns the localized display name for info in the context's locale.
func PresetLabel(c *ui.Context, info theme.PresetInfo) string {
	if info.Mode == theme.AppearanceBlack {
		return i18n.Text(c, "appearancePresetOLED", nil)
	}
	switch info.ID {
	case theme.PresetPaperSlate:
		return i18n.Text(c, "appearancePresetPaperSlate", nil)
	case theme.PresetMistSlate:
		return i18n.Text(c, "appearancePresetMistSlate", nil)
	case theme.PresetPaperInk:
		return i18n.Text(c, "appearancePresetPaperInk", nil)
	case theme.PresetQuietNoir:
		return i18n.Text(c, "appearancePresetQuietNoir", nil)
	case theme.PresetGraphiteEmber:
		return i18n.Text(c, "appearancePresetGraphiteEmber", nil)
	case theme.PresetMidnightSlate:
		return i18n.Text(c, "appearancePresetMidnightSlate", nil)
	default:
		if info.Mode == theme.AppearanceDark {
			return i18n.Text(c, "appearancePresetMoonDark", nil)
		}
		return i18n.Text(c, "appearancePresetMoonLight", nil)
	}
}

// PresetDescription returns the localized short description for info in the
// context's locale.
func PresetDescription(c *ui.Context, info theme.PresetInfo) string {
	if info.Mode == theme.AppearanceBlack {
		return i18n.Text(c, "appearancePresetOLEDDesc", nil)
	}
	switch info.ID {
	case theme.PresetPaperSlate:
		return i18n.Text(c, "appearancePresetPaperSlateDesc", nil)
	case theme.PresetMistSlate:
		return i18n.Text(c, "appearancePresetMistSlateDesc", nil)
	case theme.PresetPaperInk:
		return i18n.Text(c, "appearancePresetPaperInkDesc", nil)
	case theme.PresetQuietNoir:
		return i18n.Text(c, "appearancePresetQuietNoirDesc", nil)
	case theme.PresetGraphiteEmber:
		return i18n.Text(c, "appearancePresetGraphiteEmberDesc", nil)
	case theme.PresetMidnightSlate:
		return i18n.Text(c, "appearancePresetMidnightSlateDesc", nil)
	default:
		if info.Mode == theme.AppearanceDark {
			return i18n.Text(c, "appearancePresetMoonDarkDesc", nil)
		}
		return i18n.Text(c, "appearancePresetMoonLightDesc", nil)
	}
}

// DefaultAccents returns the six curated accent choices with localized display
// labels in display order.
func DefaultAccents(c *ui.Context) []AccentChoice {
	out := make([]AccentChoice, 0, len(curatedAccentSeeds))
	for _, seed := range curatedAccentSeeds {
		out = append(out, AccentChoice{
			ID:    seed.id,
			Label: i18n.Text(c, seed.labelKey, nil),
			Color: seed.color,
		})
	}
	return out
}
