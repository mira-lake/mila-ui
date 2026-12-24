package gallery

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	uitheme "github.com/mira-lake/mila-ui/ui/theme"
)

func foundationColorSystemCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index:            775,
		ID:               "foundation-color-system",
		Name:             galleryText("zh-Hans", "catalog_foundation_color_system_name"),
		ShortName:        galleryText("zh-Hans", "catalog_foundation_color_system_short"),
		Purpose:          galleryText("zh-Hans", "catalog_foundation_color_system_purpose"),
		NavigationGroup:  "视觉标准",
		NavigationModule: "设计基础",
		Category:         "基础与动作",
		Topic:            "foundation",
		Guide:            "design-foundation",
		sourceFile:       "design_foundation_system.go",
		Measure:          MeasureWide,
		LivePreview:      true,
		frame:            scrollFrame,
		readingSections:  func(s *State) []documentReadingSection { return s.foundationColorSystemSections() },
		customRender: func(s *State, d demoSize) {
			renderFoundationSections(s.foundationColorSystemSections(), d.ContentWidth)
		},
	}
}

func foundationScalesCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index:            776,
		ID:               "foundation-scales",
		Name:             galleryText("zh-Hans", "catalog_foundation_scales_name"),
		ShortName:        galleryText("zh-Hans", "catalog_foundation_scales_short"),
		Purpose:          galleryText("zh-Hans", "catalog_foundation_scales_purpose"),
		NavigationGroup:  "视觉标准",
		NavigationModule: "设计基础",
		Category:         "基础与动作",
		Topic:            "foundation",
		Guide:            "design-foundation",
		sourceFile:       "design_foundation_system.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		readingSections:  func(s *State) []documentReadingSection { return s.foundationScalesSections() },
		customRender: func(s *State, d demoSize) {
			renderFoundationSections(s.foundationScalesSections(), d.ContentWidth)
		},
	}
}

func foundationGovernanceCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index:            777,
		ID:               "foundation-governance",
		Name:             galleryText("zh-Hans", "catalog_foundation_governance_name"),
		ShortName:        galleryText("zh-Hans", "catalog_foundation_governance_short"),
		Purpose:          galleryText("zh-Hans", "catalog_foundation_governance_purpose"),
		NavigationGroup:  "视觉标准",
		NavigationModule: "设计基础",
		Category:         "基础与动作",
		Topic:            "foundation",
		Guide:            "design-foundation",
		sourceFile:       "design_foundation_system.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		readingSections:  func(s *State) []documentReadingSection { return s.foundationGovernanceSections() },
		customRender: func(s *State, d demoSize) {
			renderFoundationSections(s.foundationGovernanceSections(), d.ContentWidth)
		},
	}
}

func renderFoundationSections(sections []documentReadingSection, width float32) {
	for _, section := range sections {
		ui.Column().Key(section.ID).Style(style.Width(style.Fill), style.Gap(uitheme.SpaceControl)).Children(func() {
			ui.Text(section.Title).Style(uitheme.TextRoleStyle(uitheme.TextSection))
			section.Body(width)
		})
	}
}

type designFoundationDemo struct {
	clipboard                foundationClipboard
	selected                 *ui.Signal[bool]
	toolbar                  foundationToolbar
	tryOn                    foundationTryOnState
	catalogGroup             *ui.Signal[string]
	alignBench               foundationAlignBench
	selBar, selCheck, selSeg *ui.Signal[string]
}

// A language change can mount a new native editor for the same value.
// Keep only rune offsets and the text they refer to across mounts.
type foundationInputSelection struct {
	text       string
	start, end int
}

func (sel *foundationInputSelection) bind(field *ui.TextInputElement, value *ui.Signal[string]) {
	if sel.text != "" && sel.text == value.Peek() {
		field.SetTextSelection(sel.start, sel.end)
	}
	sel.text = ""
	ui.OnCleanup(func() {
		sel.text = value.Peek()
		sel.start, sel.end = field.TextSelection()
	})
}

type designFoundationFamily struct {
	Form, Module designFoundationDemo
}

func (f *designFoundationFamily) close() {
	f.Form.clipboard.clear()
	f.Module.clipboard.clear()
	*f = designFoundationFamily{}
}

func (s *State) designFoundationDemo() *designFoundationDemo {
	if s.Browser.ModuleStageOnly {
		return &s.designFoundation.Module
	}
	return &s.designFoundation.Form
}

func (d *designFoundationDemo) ensureSelected() *ui.Signal[bool] {
	if d.selected == nil {
		d.selected = ui.NewSignal(true)
	}
	return d.selected
}

func (d *designFoundationDemo) ensureToolbar() *foundationToolbar {
	if d.toolbar.Fast == nil {
		d.toolbar = foundationToolbar{Fast: ui.NewSignal(true), Edit: ui.NewSignal(false), Applied: ui.NewSignal(false)}
	}
	return &d.toolbar
}

func (d *designFoundationDemo) ensureTryOn() *foundationTryOnState {
	if d.tryOn.layoutMode == nil {
		d.tryOn = newFoundationTryOnState()
	}
	return &d.tryOn
}

func (d *designFoundationDemo) ensureCatalogGroup() *ui.Signal[string] {
	if d.catalogGroup == nil {
		d.catalogGroup = ui.NewSignal(string(uitheme.GroupSurface))
	}
	return d.catalogGroup
}

func (d *designFoundationDemo) ensureAlignBench() *foundationAlignBench {
	if d.alignBench.smallText == nil {
		d.alignBench = foundationAlignBench{
			smallText:  ui.NewSignal("tokens.go"),
			mediumText: ui.NewSignal("ui/theme"),
			largeText:  ui.NewSignal("Mila UI"),
			smallSeg:   ui.NewSignal("day"),
			mediumSeg:  ui.NewSignal("dark"),
			largeSeg:   ui.NewSignal("oled"),
		}
	}
	return &d.alignBench
}

func (d *designFoundationDemo) ensureSelectionMarkers() (bar, check, seg *ui.Signal[string]) {
	if d.selBar == nil {
		d.selBar = ui.NewSignal("tokens")
		d.selCheck = ui.NewSignal("standard")
		d.selSeg = ui.NewSignal("preview")
	}
	return d.selBar, d.selCheck, d.selSeg
}

func foundationPanel() style.Attr {
	return uitheme.Style(func(tok *uitheme.Tokens) style.Attr { return tok.Recipes.Panel })
}

func foundationInset() style.Attr {
	return uitheme.Style(func(tok *uitheme.Tokens) style.Attr { return tok.Recipes.Inset })
}

func foundationPrimary(tok *uitheme.Tokens) style.Color   { return tok.Text.Primary }
func foundationSecondary(tok *uitheme.Tokens) style.Color { return tok.Text.Secondary }
func foundationTertiary(tok *uitheme.Tokens) style.Color  { return tok.Text.Tertiary }
func foundationBrand(tok *uitheme.Tokens) style.Color     { return tok.Brand.Text }
func foundationDisabled(tok *uitheme.Tokens) style.Color  { return tok.Disabled.Text }

func foundationText(value string, role uitheme.TextRole, ink func(*uitheme.Tokens) style.Color) ui.Element {
	return ui.Text(value).Style(foundationTextStyle(role, ink))
}

func foundationLiveText(value func() string, role uitheme.TextRole, ink func(*uitheme.Tokens) style.Color) ui.Element {
	return ui.Text(value).Style(foundationTextStyle(role, ink))
}

func foundationTextStyle(role uitheme.TextRole, ink func(*uitheme.Tokens) style.Color) style.Attr {
	return uitheme.Style(func(tok *uitheme.Tokens) style.Attr {
		return style.Of(tok.Typography.Attr(role), style.TextColor(ink(tok)))
	})
}

// The host adopts one appearance per window. Follow its token reader even for
// settings like the saved dark preset that the current light palette omits.
func (s *State) foundationOptions() ui.Reader[uitheme.AppearanceOptions] {
	tokens := uitheme.TokensOf()
	return memoAppearanceOptions(func() uitheme.AppearanceOptions {
		tokens.Get()
		return s.currentAppearanceOptions()
	})
}

var (
	foundationLightPresets = uitheme.PresetsFor(uitheme.AppearanceLight)
	foundationDarkPresets  = uitheme.PresetsFor(uitheme.AppearanceDark)
)

func foundationPresetsFor(mode uitheme.AppearanceMode) []uitheme.PresetInfo {
	if mode == uitheme.AppearanceDark {
		return foundationDarkPresets
	}
	return foundationLightPresets
}

func foundationPresetKey(id uitheme.PresetID) string {
	if id == uitheme.PresetMoon {
		return "moon"
	}
	return string(id)
}

func foundationPresetLabel(locale string, info uitheme.PresetInfo) string {
	switch info.Mode {
	case uitheme.AppearanceBlack:
		return foundationCopy(locale, "PresetOLED")
	case uitheme.AppearanceDark:
		switch info.ID {
		case uitheme.PresetQuietNoir:
			return foundationCopy(locale, "PresetQuietNoir")
		case uitheme.PresetGraphiteEmber:
			return foundationCopy(locale, "PresetGraphiteEmber")
		case uitheme.PresetMidnightSlate:
			return foundationCopy(locale, "PresetMidnightSlate")
		default:
			return foundationCopy(locale, "PresetMoonDark")
		}
	default:
		switch info.ID {
		case uitheme.PresetPaperSlate:
			return foundationCopy(locale, "PresetPaperSlate")
		case uitheme.PresetMistSlate:
			return foundationCopy(locale, "PresetMistSlate")
		case uitheme.PresetPaperInk:
			return foundationCopy(locale, "PresetPaperInk")
		default:
			return foundationCopy(locale, "PresetMoonLight")
		}
	}
}

func foundationPresetTag(locale string, info uitheme.PresetInfo) string {
	switch info.Mode {
	case uitheme.AppearanceBlack:
		return foundationCopy(locale, "PresetOLEDDesc")
	case uitheme.AppearanceDark:
		switch info.ID {
		case uitheme.PresetQuietNoir:
			return foundationCopy(locale, "PresetQuietNoirDesc")
		case uitheme.PresetGraphiteEmber:
			return foundationCopy(locale, "PresetGraphiteEmberDesc")
		case uitheme.PresetMidnightSlate:
			return foundationCopy(locale, "PresetMidnightSlateDesc")
		default:
			return foundationCopy(locale, "PresetMoonDarkDesc")
		}
	default:
		switch info.ID {
		case uitheme.PresetPaperSlate:
			return foundationCopy(locale, "PresetPaperSlateDesc")
		case uitheme.PresetMistSlate:
			return foundationCopy(locale, "PresetMistSlateDesc")
		case uitheme.PresetPaperInk:
			return foundationCopy(locale, "PresetPaperInkDesc")
		default:
			return foundationCopy(locale, "PresetMoonLightDesc")
		}
	}
}

func foundationActivePresetInfo(tok uitheme.Tokens) uitheme.PresetInfo {
	if tok.Mode == uitheme.AppearanceBlack {
		return uitheme.PresetInfo{Mode: uitheme.AppearanceBlack, Name: "Pure Black (OLED)"}
	}
	for _, info := range foundationPresetsFor(tok.Mode) {
		if info.ID == tok.Preset {
			return info
		}
	}
	if tok.Mode == uitheme.AppearanceDark {
		return uitheme.PresetInfo{Mode: tok.Mode, ID: uitheme.PresetMoon, Name: "Warm Charcoal"}
	}
	return uitheme.PresetInfo{Mode: tok.Mode, ID: uitheme.PresetMoon, Name: "Warm Stone"}
}

func foundationAppearanceSummary(locale string, tok uitheme.Tokens) string {
	info := foundationActivePresetInfo(tok)
	name := foundationPresetLabel(locale, info)
	radKey := "RadiusCompact"
	switch tok.Radius.Style {
	case uitheme.RadiusSharp:
		radKey = "RadiusSharp"
	case uitheme.RadiusSoft:
		radKey = "RadiusSoft"
	}
	matKey := "MaterialSolid"
	if tok.PanelMaterial == uitheme.PanelTranslucent && tok.Mode != uitheme.AppearanceBlack {
		matKey = "MaterialTranslucent"
	}
	return name + " · " + foundationCopy(locale, radKey) + " · " + foundationCopy(locale, matKey)
}

type foundationCopyReceipt struct {
	value  string
	failed bool
}
