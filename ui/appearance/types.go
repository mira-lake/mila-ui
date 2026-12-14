package appearance

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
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
	Color s.Color
}

// FontChoice describes one selectable font family entry for UI or code pickers.
type FontChoice struct {
	ID     string
	Label  string
	Family string
}

// ThemePickerState retains the disclosures of one picker. Its zero value
// starts collapsed. Retain one state per view and window.
type ThemePickerState struct {
	PreviewExpanded *ui.Signal[bool]

	toolExpanded *ui.Signal[bool]
}

func (st *ThemePickerState) init() {
	if st.PreviewExpanded == nil {
		st.PreviewExpanded = ui.NewSignal(false)
	}
	if st.toolExpanded == nil {
		st.toolExpanded = ui.NewSignal(false)
	}
}

// ThemePickerOptions configures the mode, preset, and workbench tiers.
// Disable the picker by chaining Element.Disabled on the returned element or
// an ancestor container, and configure reduced motion via
// theme.WithReducedMotion or motion.Adopt.
type ThemePickerOptions struct {
	Label          prop.Text
	PresetLabel    prop.Text
	HidePreview    bool
	AvailableWidth float32
	CodeStyle      func() codeblock.CodeStyle
	ReadingWidth   func() ReadingWidth
	Motion         func() motion.Policy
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

// SettingsState retains disclosure, scroll and draft state for one panel.
// The zero value starts collapsed with pinning enabled. Use NewSettingsState
// to set initial preferences before mounting. Keep one state per view and window.
type SettingsState struct {
	Theme                  ThemePickerState
	PreviewExpanded        *ui.Signal[bool]
	PreviewPinned          *ui.Signal[bool]
	PreviewScroll          *ui.ScrollState
	ContrastOpen           *ui.Signal[bool]
	AdvancedTypographyOpen *ui.Signal[bool]
	MotionAdvancedOpen     *ui.Signal[bool]
	CustomAccent           *ui.Signal[s.Color]

	reset *ui.Signal[uint64]
}

// NewSettingsState initializes the panel with the preview collapsed and pinned.
func NewSettingsState() SettingsState {
	var st SettingsState
	st.init()
	return st
}

func (st *SettingsState) init() {
	st.Theme.init()
	if st.PreviewExpanded == nil {
		st.PreviewExpanded = ui.NewSignal(false)
	}
	if st.PreviewPinned == nil {
		st.PreviewPinned = ui.NewSignal(true)
	}
	if st.PreviewScroll == nil {
		st.PreviewScroll = ui.NewScrollState()
	}
	if st.ContrastOpen == nil {
		st.ContrastOpen = ui.NewSignal(false)
	}
	if st.AdvancedTypographyOpen == nil {
		st.AdvancedTypographyOpen = ui.NewSignal(false)
	}
	if st.MotionAdvancedOpen == nil {
		st.MotionAdvancedOpen = ui.NewSignal(false)
	}
	if st.CustomAccent == nil {
		st.CustomAccent = ui.NewSignal(curatedAccentSeeds[0].color)
	}
	if st.reset == nil {
		st.reset = ui.NewSignal(uint64(0))
	}
}

// ResetDrafts retires in-progress edits without changing disclosure, scroll,
// or committed values. Call it in the host's reset handler.
func (st *SettingsState) ResetDrafts() {
	if st != nil && st.reset != nil {
		st.reset.Set(st.reset.Peek() + 1)
	}
}

// SettingsOptions configures the panel, catalogs, and host change callbacks.
// Disable the panel by chaining Element.Disabled on the returned element or an
// ancestor container, and configure reduced motion via theme.WithReducedMotion
// or motion.Adopt.
type SettingsOptions struct {
	Title                prop.Text
	Description          prop.Text
	MaxWidth             float32
	ViewportHeight       float32
	FillHeight           bool
	AvailableWidth       float32
	HidePreview          bool
	HideHeader           bool
	HostUIFont           prop.Text
	Accents              func() []AccentChoice
	UIFonts              func() []FontChoice
	MonoFonts            func() []FontChoice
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

var presetLabelKeys = map[theme.PresetID]string{
	theme.PresetPaperSlate:    "appearancePresetPaperSlate",
	theme.PresetMistSlate:     "appearancePresetMistSlate",
	theme.PresetPaperInk:      "appearancePresetPaperInk",
	theme.PresetQuietNoir:     "appearancePresetQuietNoir",
	theme.PresetGraphiteEmber: "appearancePresetGraphiteEmber",
	theme.PresetMidnightSlate: "appearancePresetMidnightSlate",
}

var presetDescriptionKeys = map[theme.PresetID]string{
	theme.PresetPaperSlate:    "appearancePresetPaperSlateDesc",
	theme.PresetMistSlate:     "appearancePresetMistSlateDesc",
	theme.PresetPaperInk:      "appearancePresetPaperInkDesc",
	theme.PresetQuietNoir:     "appearancePresetQuietNoirDesc",
	theme.PresetGraphiteEmber: "appearancePresetGraphiteEmberDesc",
	theme.PresetMidnightSlate: "appearancePresetMidnightSlateDesc",
}

// PresetLabel returns the localized display name for info in the current window's locale.
func PresetLabel(info theme.PresetInfo) string {
	return messages(i18n.ResolveLocale()).presetLabel(info)
}

func (m messages) presetLabel(info theme.PresetInfo) string {
	if info.Mode == theme.AppearanceBlack {
		return m.text("appearancePresetOLED")
	}
	if key, ok := presetLabelKeys[info.ID]; ok {
		return m.text(key)
	}
	if info.Mode == theme.AppearanceDark {
		return m.text("appearancePresetMoonDark")
	}
	return m.text("appearancePresetMoonLight")
}

// PresetDescription returns the localized short description for info in the
// context's locale.
func PresetDescription(info theme.PresetInfo) string {
	return messages(i18n.ResolveLocale()).presetDescription(info)
}

func (m messages) presetDescription(info theme.PresetInfo) string {
	if info.Mode == theme.AppearanceBlack {
		return m.text("appearancePresetOLEDDesc")
	}
	if key, ok := presetDescriptionKeys[info.ID]; ok {
		return m.text(key)
	}
	if info.Mode == theme.AppearanceDark {
		return m.text("appearancePresetMoonDarkDesc")
	}
	return m.text("appearancePresetMoonLightDesc")
}

// DefaultAccents returns the six curated accent choices with localized display
// labels in display order.
func DefaultAccents() []AccentChoice {
	return messages(i18n.ResolveLocale()).defaultAccents()
}

func (m messages) defaultAccents() []AccentChoice {
	out := make([]AccentChoice, 0, len(curatedAccentSeeds))
	for _, seed := range curatedAccentSeeds {
		out = append(out, AccentChoice{
			ID:    seed.id,
			Label: m.text(seed.labelKey),
			Color: seed.color,
		})
	}
	return out
}
