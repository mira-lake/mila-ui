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
		sourceFile:       "design_foundation_system.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) []documentSection { return s.foundationColorSystemSections() },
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
		sourceFile:       "design_foundation_system.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) []documentSection { return s.foundationScalesSections() },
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
		sourceFile:       "design_foundation_system.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) []documentSection { return s.foundationGovernanceSections() },
		render: func(s *State, c *ui.Context, d demoSize) {
			renderFoundationSections(c, s.foundationGovernanceSections(), d.ContentWidth)
		},
	}
}

func renderFoundationSections(c *ui.Context, sections []documentSection, width float32) {
	for _, section := range sections {
		c.Key(section.ID)
		ui.Column(c).FillWidth().Gap(uitheme.SpaceControl).Children(func() {
			uitheme.TypeSection.Apply(ui.Text(c, section.Title))
			section.Body(c, width)
		})
	}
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
	cache.activeSpecs = uitheme.CatalogForAppearance(app)
	lightOpts := opts
	lightOpts.Mode = uitheme.AppearanceLight
	darkOpts := opts
	darkOpts.Mode = uitheme.AppearanceDark
	blackOpts := opts
	blackOpts.Mode = uitheme.AppearanceBlack
	cache.lightSpecs = uitheme.CatalogForAppearance(uitheme.NewAppearance(lightOpts))
	cache.darkSpecs = uitheme.CatalogForAppearance(uitheme.NewAppearance(darkOpts))
	cache.blackSpecs = uitheme.CatalogForAppearance(uitheme.NewAppearance(blackOpts))
	cache.ready = true
}

type foundationCopyReceipt struct {
	value  string
	failed bool
}
