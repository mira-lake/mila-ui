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
// non-transparent and unique after RGB normalization; invalid or duplicate
// entries are skipped. Symbolic theme colors retain their dynamic semantics.
type AccentChoice struct {
	// ID is the unique, non-empty identifier for this accent swatch.
	ID string
	// Label is the localized display name announced for this accent swatch.
	Label string
	// Color is the unique accent color applied to AppearanceOptions.Accent when chosen.
	Color s.Color
}

// FontChoice describes one selectable font family entry for UI or code pickers.
// An entry with an empty Family selects the system default regardless of its
// position in the catalog.
type FontChoice struct {
	// ID is the unique option identifier stored in the font picker.
	ID string
	// Label is the localized display name shown in the font picker.
	Label string
	// Family is the font family stack applied when selected; empty restores the system default.
	Family string
}

// ThemePickerState retains the disclosures of one picker. Its zero value
// starts collapsed. Retain one state per view and window.
type ThemePickerState struct {
	// PreviewExpanded controls whether the live preview workbench is expanded.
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
	// Label overrides the accessible name for the appearance mode radio group.
	Label prop.Text
	// PresetLabel overrides the accessible name for the theme preset radio group.
	PresetLabel prop.Text
	// HidePreview omits the live preview workbench disclosure below the theme cards.
	HidePreview bool
	// AvailableWidth supplies an explicit host width hint in DIP for workbench column layout.
	AvailableWidth float32
	// CodeStyle optionally supplies the code syntax style reflected in the live preview.
	CodeStyle func() codeblock.CodeStyle
	// ReadingWidth optionally supplies the prose reading width reflected in the live preview.
	ReadingWidth func() ReadingWidth
	// Motion optionally supplies the motion policy reflected in the live preview.
	Motion func() motion.Policy
	// OnChange receives updated AppearanceOptions when the user picks a mode or preset.
	OnChange func(theme.AppearanceOptions)
}

// SettingsValue holds the caller-owned committed snapshot rendered by
// SettingsPanel. Theme.Tint is the single committed global tint truth source;
// keep transient drag previews on the adopted *theme.Appearance rather than
// mutating Theme.Tint until OnTintCommit runs. Zero fields resolve to standard
// defaults (1.0 zoom, regular reading width, auto code style, standard 600 ms
// tooltip delay, unset global tint).
type SettingsValue struct {
	// Theme holds the committed theme appearance, preset, accent, tint, radius, and typography options.
	Theme theme.AppearanceOptions
	// CodeStyle selects the syntax highlighting palette for code blocks and diffs.
	CodeStyle codeblock.CodeStyle
	// Zoom sets the whole-window scale factor; zero or non-finite values default to 1.0.
	Zoom float32
	// ReadingWidth selects the conversation prose measure; empty defaults to ReadingWidthRegular.
	ReadingWidth ReadingWidth
	// Motion configures animation frame-rate cap, reduced motion, and background throttling.
	Motion motion.Policy
	// TooltipDelay sets the hover tooltip cadence; non-positive values default to 600 ms.
	TooltipDelay time.Duration
}

// SettingsState retains disclosure, scroll and draft state for one panel.
// The zero value starts collapsed with pinning enabled. Use NewSettingsState
// to set initial preferences before mounting. Keep one state per view and window.
type SettingsState struct {
	// Theme retains internal disclosure state for the embedded workbench preview
	// inside SettingsPanel; use PreviewExpanded below to expand or collapse the
	// panel's live preview stage.
	Theme ThemePickerState
	// PreviewExpanded controls whether the live preview stage is currently expanded.
	PreviewExpanded *ui.Signal[bool]
	// PreviewPinned controls whether the expanded live preview stays pinned above scrolling settings.
	PreviewPinned *ui.Signal[bool]
	// PreviewScroll retains the scroll state of the bounded settings stage viewport.
	PreviewScroll *ui.ScrollState
	// ContrastOpen controls whether the contrast and code syntax disclosure is expanded.
	ContrastOpen *ui.Signal[bool]
	// AdvancedTypographyOpen controls whether the advanced typography disclosure is expanded.
	AdvancedTypographyOpen *ui.Signal[bool]
	// MotionAdvancedOpen controls whether the background saving and hover rhythm disclosure is expanded.
	MotionAdvancedOpen *ui.Signal[bool]
	// CustomAccent stores the local draft color selected in the custom accent color picker.
	CustomAccent *ui.Signal[s.Color]

	reset *ui.Signal[uint64]
}

// NewSettingsState initializes the panel with the preview collapsed and pinned.
func NewSettingsState() *SettingsState {
	var st SettingsState
	st.init()
	return &st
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
		// The picker may be unmounted when the host resets drafts.
		st.CustomAccent.Set(curatedAccentSeeds[0].color)
		st.reset.Set(st.reset.Peek() + 1)
	}
}

// SettingsOptions configures the panel, catalogs, and host change callbacks.
// Disable the panel by chaining Element.Disabled on the returned element or an
// ancestor container, and configure reduced motion via theme.WithReducedMotion
// or motion.Adopt.
type SettingsOptions struct {
	// Title overrides the localized default page heading when non-empty.
	Title prop.Text
	// Description overrides the localized default page subtitle when non-empty.
	Description prop.Text
	// MaxWidth caps the settings page reading column width in DIPs; zero defaults to 780 DIP and negative values fill the parent width without a cap.
	MaxWidth float32
	// ViewportHeight fixes the bounded stage viewport height in DIPs; zero leaves flow unbounded unless FillHeight is true.
	ViewportHeight float32
	// FillHeight stretches the bounded settings stage to fill its host's height.
	FillHeight bool
	// AvailableWidth supplies an explicit host width hint in DIP for workbench layout.
	AvailableWidth float32
	// HidePreview omits the live preview stage above the settings sections.
	HidePreview bool
	// HideHeader omits the top page title, context summary, and Restore defaults button.
	HideHeader bool
	// HostUIFont supplies the host's base UI font stack preserved as fallback when selecting custom UI fonts.
	HostUIFont prop.Text
	// Accents optionally overrides the curated primary accent swatch catalog.
	Accents func() []AccentChoice
	// UIFonts optionally overrides the selectable interface font catalog.
	UIFonts func() []FontChoice
	// MonoFonts optionally overrides the selectable monospace font catalog.
	MonoFonts func() []FontChoice
	// OnThemeChange runs when the user updates theme mode, preset, accent, radius, material, contrast, or typography.
	OnThemeChange func(theme.AppearanceOptions)
	// OnTintPreview runs during transient global tint slider drags before commit.
	OnTintPreview func(theme.Tint)
	// OnTintCommit runs when a global tint change is committed or reset.
	OnTintCommit func(theme.Tint)
	// OnCodeStyleChange runs when the user selects or resets the code syntax palette.
	OnCodeStyleChange func(codeblock.CodeStyle)
	// OnZoomChange runs when the user selects or resets the window zoom factor.
	OnZoomChange func(float32)
	// OnReadingWidthChange runs when the user selects or resets the conversation reading width.
	OnReadingWidthChange func(ReadingWidth)
	// OnMotionChange runs when the user updates or resets the motion policy.
	OnMotionChange func(motion.Policy)
	// OnTooltipDelayChange runs when the user selects or resets the hover tooltip delay.
	OnTooltipDelayChange func(time.Duration)
	// OnResetAll handles the page-level Restore defaults action; when nil, the panel invokes individual reset callbacks.
	OnResetAll func()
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
