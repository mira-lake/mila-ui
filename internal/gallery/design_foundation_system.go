package gallery

import (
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
		render: func(s *State, c *ui.Context, d demoSize) {
			renderFoundationSections(c, s.foundationColorSystemSections(), d.ContentWidth)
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
		render: func(s *State, c *ui.Context, d demoSize) {
			renderFoundationSections(c, s.foundationScalesSections(), d.ContentWidth)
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
		render: func(s *State, c *ui.Context, d demoSize) {
			renderFoundationSections(c, s.foundationGovernanceSections(), d.ContentWidth)
		},
	}
}

func renderFoundationSections(c *ui.Context, sections []documentReadingSection, width float32) {
	for _, section := range sections {
		c.Key(section.ID)
		ui.Column(c).FillWidth().Gap(uitheme.SpaceControl).Children(func() {
			uitheme.TokensOf(c).Typography.Apply(ui.Text(c, section.Title), uitheme.TextSection)
			section.Body(c, width)
		})
	}
}

type designFoundationDemo struct {
	selectedInit   bool
	selected       bool
	toolbarInit    bool
	toolbar        foundationToolbar
	tryOnInit      bool
	tryOn          foundationTryOnState
	catalogGroup   string
	alignBenchInit bool
	alignBench     foundationAlignBench
	selBar         string
	selCheck       string
	selSeg         string
}

type designFoundationFamily struct {
	Form   designFoundationDemo
	Module designFoundationDemo
}

func (f *designFoundationFamily) close() {
	f.Form.tryOn = foundationTryOnState{}
	f.Module.tryOn = foundationTryOnState{}
}

func (s *State) designFoundationDemo() *designFoundationDemo {
	if s.Browser.ModuleStageOnly {
		return &s.designFoundation.Module
	}
	return &s.designFoundation.Form
}

func (d *designFoundationDemo) ensureSelected() *bool {
	if !d.selectedInit {
		d.selectedInit = true
		d.selected = true
	}
	return &d.selected
}

func (d *designFoundationDemo) ensureToolbar() *foundationToolbar {
	if !d.toolbarInit {
		d.toolbarInit = true
		d.toolbar = foundationToolbar{Fast: true}
	}
	return &d.toolbar
}

func (d *designFoundationDemo) ensureTryOn() *foundationTryOnState {
	if !d.tryOnInit {
		d.tryOnInit = true
		d.tryOn = newFoundationTryOnState()
	}
	return &d.tryOn
}

func (d *designFoundationDemo) ensureCatalogGroup() *string {
	if d.catalogGroup == "" {
		d.catalogGroup = string(uitheme.GroupSurface)
	}
	return &d.catalogGroup
}

func (d *designFoundationDemo) ensureAlignBench() *foundationAlignBench {
	if !d.alignBenchInit {
		d.alignBenchInit = true
		d.alignBench = foundationAlignBench{
			smallText:  "tokens.go",
			mediumText: "ui/theme",
			largeText:  "Mila UI",
			smallSeg:   "day",
			mediumSeg:  "dark",
			largeSeg:   "oled",
		}
	}
	return &d.alignBench
}

func (d *designFoundationDemo) ensureSelectionMarkers() (bar, check, seg *string) {
	if d.selBar == "" {
		d.selBar = "tokens"
	}
	if d.selCheck == "" {
		d.selCheck = "standard"
	}
	if d.selSeg == "" {
		d.selSeg = "preview"
	}
	return &d.selBar, &d.selCheck, &d.selSeg
}

type foundationCatalogCache struct {
	ready       bool
	opts        uitheme.AppearanceOptions
	activeSpecs []uitheme.TokenSpec
	lightSpecs  []uitheme.TokenSpec
	darkSpecs   []uitheme.TokenSpec
	blackSpecs  []uitheme.TokenSpec
}

func (cache *foundationCatalogCache) ensure(app *uitheme.Appearance) {
	opts := app.Options
	opts.Mode = uitheme.ModeOf(app.Theme)
	if cache.ready && cache.opts == opts {
		return
	}
	cache.opts = opts
	cache.activeSpecs = app.Catalog()
	lightOpts := opts
	lightOpts.Mode = uitheme.AppearanceLight
	darkOpts := opts
	darkOpts.Mode = uitheme.AppearanceDark
	blackOpts := opts
	blackOpts.Mode = uitheme.AppearanceBlack
	cache.lightSpecs = uitheme.NewAppearance(lightOpts).Catalog()
	cache.darkSpecs = uitheme.NewAppearance(darkOpts).Catalog()
	cache.blackSpecs = uitheme.NewAppearance(blackOpts).Catalog()
	cache.ready = true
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
