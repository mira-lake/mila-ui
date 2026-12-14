package gallery

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/quotapool"
)

const (
	quotaPoolBadgeID     = "quota-pool-badge"
	quotaPoolSubmergedID = "quota-pool-submerged"
	quotaPoolRailID      = "quota-pool-rail"
	quotaPoolWorkbenchID = "quota-pool-workbench"
)

type quotaPoolFamily struct {
	BadgeForm, BadgeModule, BadgePreview             quotaPoolIndicatorDemo
	SubmergedForm, SubmergedModule, SubmergedPreview quotaPoolIndicatorDemo
	RailForm, RailModule, RailPreview                quotaPoolRailDemo
	WorkbenchForm, WorkbenchModule, WorkbenchPreview quotaPoolWorkbenchDemo
}

func (f *quotaPoolFamily) close() {
	for _, d := range []*quotaPoolRailDemo{
		&f.RailForm, &f.RailModule, &f.RailPreview,
		&f.WorkbenchForm.quotaPoolRailDemo, &f.WorkbenchModule.quotaPoolRailDemo, &f.WorkbenchPreview.quotaPoolRailDemo,
	} {
		d.Rail.Close()
		d.Refresh.reset()
		d.dataset.reset()
	}
}

type quotaPoolIndicatorDemo struct {
	Primary, Secondary                    *ui.Signal[float64]
	HasSecondary, ShowPercent, CustomTint *ui.Signal[bool]
	SizeKey, BrandKey                     *ui.Signal[string]
}

func (d *quotaPoolIndicatorDemo) seed(primary, secondary float64, brand string) {
	if d.Primary != nil {
		return
	}
	d.Primary = ui.NewSignal(primary)
	d.Secondary = ui.NewSignal(secondary)
	d.HasSecondary = ui.NewSignal(true)
	d.ShowPercent = ui.NewSignal(true)
	d.CustomTint = ui.NewSignal(false)
	d.SizeKey = ui.NewSignal("48")
	d.BrandKey = ui.NewSignal(brand)
}

const quotaPoolRefreshDuration = 650 * time.Millisecond

type quotaPoolRefreshState struct {
	PoolID    string
	Until     *ui.Signal[time.Time]
	SyncedIDs map[string]bool
}

func (r *quotaPoolRefreshState) start(id string, now time.Time) {
	if id == "" {
		return
	}
	r.PoolID = id
	r.Until.Set(now.Add(quotaPoolRefreshDuration))
}

func (r *quotaPoolRefreshState) reset() {
	r.PoolID = ""
	r.SyncedIDs = nil
	if r.Until != nil {
		r.Until.Set(time.Time{})
	}
}

func (r *quotaPoolRefreshState) finish() {
	if r.PoolID == "" {
		return
	}
	if r.SyncedIDs == nil {
		r.SyncedIDs = map[string]bool{}
	}
	r.SyncedIDs[r.PoolID] = true
	r.PoolID = ""
	r.Until.Set(time.Time{})
}

func (r *quotaPoolRefreshState) apply(locale string, pools []quotapool.Pool) {
	refreshing := !r.Until.Get().IsZero()
	for i := range pools {
		id := pools[i].ID
		if refreshing && r.PoolID == id {
			pools[i].Refreshing = true
		} else if r.SyncedIDs[id] {
			pools[i].Updated = quotaPoolCopy(locale, "UpdatedNow")
		}
	}
}

type quotaPoolRailDemo struct {
	Rail                     quotapool.RailState
	Refresh                  quotaPoolRefreshState
	dataset                  quotaPoolDatasetCache
	variantKey, modeKey      *ui.Signal[string]
	ShowPercent, OpenOnHover *ui.Signal[bool]
	LastAction               *ui.Signal[string]
}

func (d *quotaPoolRailDemo) seed() {
	if d.variantKey != nil {
		return
	}
	d.variantKey = ui.NewSignal("submerged")
	d.modeKey = ui.NewSignal("used")
	d.ShowPercent = ui.NewSignal(false)
	d.OpenOnHover = ui.NewSignal(false)
	d.LastAction = ui.NewSignal("")
	d.Refresh.Until = ui.NewSignalFunc(time.Time{}, nil)
}

func (d *quotaPoolRailDemo) variant() quotapool.Variant {
	if d.variantKey.Get() == "badge" {
		return quotapool.VariantCornerBadge
	}
	return quotapool.VariantSubmergedLogo
}

func (d *quotaPoolRailDemo) displayMode() quotapool.DisplayMode {
	if d.modeKey.Get() == "remaining" {
		return quotapool.DisplayRemaining
	}
	return quotapool.DisplayUsed
}

type quotaPoolRailConfig struct {
	variant     quotapool.Variant
	hidePercent bool
	openOnHover bool
}

func (d *quotaPoolRailDemo) railConfig() quotaPoolRailConfig {
	return quotaPoolRailConfig{
		variant:     d.variant(),
		hidePercent: !d.ShowPercent.Get(),
		openOnHover: d.OpenOnHover.Get(),
	}
}

func (d *quotaPoolRailDemo) options(locale string, cfg quotaPoolRailConfig) quotapool.RailOptions {
	c := ui.Current()
	return quotapool.RailOptions{
		Variant:     cfg.variant,
		HidePercent: cfg.hidePercent,
		AlignBottom: true,
		OpenOnHover: cfg.openOnHover,
		DisplayMode: d.displayMode,
		OnDisplayModeChange: func(mode quotapool.DisplayMode) {
			if mode == quotapool.DisplayRemaining {
				d.modeKey.Set("remaining")
			} else {
				d.modeKey.Set("used")
			}
		},
		OnRefresh: func(pool quotapool.Pool) {
			d.Refresh.start(pool.ID, c.Now())
			d.LastAction.Set(galleryText(locale, "quotaPoolRefreshed", map[string]any{"name": pool.Label}))
		},
	}
}

func (d *quotaPoolRailDemo) pools(key quotaPoolDatasetKey) []quotapool.Pool {
	pools := d.dataset.get(key)
	d.Refresh.apply(key.locale, pools)
	return pools
}

type quotaPoolWorkbenchDemo struct {
	quotaPoolRailDemo
	SettingsScroll                                                   *ui.ScrollState
	colorKey                                                         *ui.Signal[string]
	SplitAGYSecondary, ExpandTwelve, LevelsExpanded                  *ui.Signal[bool]
	ShowAGY, ShowCodex, ShowOpenCode, ShowKimi, ShowClaude, ShowQwen *ui.Signal[bool]
	AGYPrimary, CodexPrimary, CodexSecondary                         *ui.Signal[float64]
}

func (d *quotaPoolWorkbenchDemo) seed() {
	if d.SettingsScroll != nil {
		return
	}
	d.quotaPoolRailDemo.seed()
	d.SettingsScroll = ui.NewScrollState()
	d.colorKey = ui.NewSignal("semantic")
	d.SplitAGYSecondary = ui.NewSignal(false)
	d.ShowAGY = ui.NewSignal(true)
	d.ShowCodex = ui.NewSignal(true)
	d.ShowOpenCode = ui.NewSignal(true)
	d.ShowKimi = ui.NewSignal(true)
	d.ShowClaude = ui.NewSignal(true)
	d.ShowQwen = ui.NewSignal(false)
	d.ExpandTwelve = ui.NewSignal(false)
	d.LevelsExpanded = ui.NewSignal(false)
	d.AGYPrimary = ui.NewSignal(85.0)
	d.CodexPrimary = ui.NewSignal(8.0)
	d.CodexSecondary = ui.NewSignal(39.0)
}

func quotaPoolVariantSource(variant quotapool.Variant) string {
	if variant == quotapool.VariantCornerBadge {
		return "quotapool.VariantCornerBadge"
	}
	return "quotapool.VariantSubmergedLogo"
}

func (d *quotaPoolIndicatorDemo) source(variant quotapool.Variant, locale string) string {
	icon := map[string]string{"openai": "OpenAI", "opencode": "OpenCode", "kimi": "Kimi", "claude": "Claude", "qwen": "Qwen"}[d.BrandKey.Get()]
	if icon == "" {
		icon = "Gemini"
	}
	color := ""
	if d.CustomTint.Get() {
		color = "\n    Color: style.RGB(52, 178, 138), SecondaryColor: style.RGB(52, 178, 138),"
	}
	return fmt.Sprintf(`quotapool.Indicator(func() quotapool.Pool {
    return quotapool.Pool{
        ID: "interactive-pool", Label: %q, Icon: brands.%s(),
        Primary: %g, HasSecondary: %t, Secondary: %g,%s
    }
}, quotapool.IndicatorOptions{
    Variant: %s,
    Size: %g, HidePercent: %t, Interactive: true,
})`, quotaPoolCopy(locale, "InteractiveLabel"), icon, d.Primary.Get(), d.HasSecondary.Get(), d.Secondary.Get(), color,
		quotaPoolVariantSource(variant), quotaPoolSizeValue(d.SizeKey.Get()), !d.ShowPercent.Get())
}

func (d *quotaPoolRailDemo) source() string {
	mode := "quotapool.DisplayUsed"
	if d.displayMode() == quotapool.DisplayRemaining {
		mode = "quotapool.DisplayRemaining"
	}
	return fmt.Sprintf(`// Retain one RailState per window. Supply the active pools from the host.
var rail quotapool.RailState
ui.OnCleanup(rail.Close)
mode := ui.NewSignal(%s)
quotapool.Rail(&rail, pools, quotapool.RailOptions{
    Width: quotapool.DefaultRailWidth, AlignBottom: true,
    Variant: %s,
    HidePercent: %t, OpenOnHover: %t,
    DisplayMode: mode.Get,
    OnDisplayModeChange: mode.Set,
})`, mode, quotaPoolVariantSource(d.variant()), !d.ShowPercent.Get(), d.OpenOnHover.Get())
}

func (s *State) quotaPoolIndicatorSections(variant quotapool.Variant) documentDetail {
	isSubmerged := variant == quotapool.VariantSubmergedLogo
	d := &s.QuotaPools.BadgeForm
	if isSubmerged {
		d = &s.QuotaPools.SubmergedForm
	}
	if s.Browser.ModuleStageOnly {
		if isSubmerged {
			d = &s.QuotaPools.SubmergedModule
		} else {
			d = &s.QuotaPools.BadgeModule
		}
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: quotaPoolCopy(s.locale, "SecOverview"),
			Preview: func(_ float32) {
				renderQuotaPoolIndicatorShowcase(d, variant, false)
			},
		}},
		BuildCode: func() string { d.seedVariant(variant); return d.source(variant, s.locale) },
	}
}

func (s *State) quotaPoolRailSections() documentDetail {
	d := &s.QuotaPools.RailForm
	if s.Browser.ModuleStageOnly {
		d = &s.QuotaPools.RailModule
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: quotaPoolCopy(s.locale, "SecOverview"),
			Preview: func(_ float32) {
				renderQuotaPoolRailDemo(d, false)
			},
		}},
		BuildCode: func() string { d.seed(); return d.source() },
	}
}

func (s *State) quotaPoolWorkbenchSections() documentDetail {
	d := &s.QuotaPools.WorkbenchForm
	if s.Browser.ModuleStageOnly {
		d = &s.QuotaPools.WorkbenchModule
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:              "usage",
			Title:           quotaPoolCopy(s.locale, "SecOverview"),
			OriginalSizeKey: "quotapool-workbench-original-size",
			Preview: func(_ float32) {
				ui.Box().Style(style.Width(style.Fill), style.Height(500), style.MinWidth(340), style.Overflow(style.Clip), style.Radius(10), style.BorderWidth(1), style.BorderColor(style.Palette.Border.Alpha(0.65))).
					Children(func() {
						renderQuotaPoolWorkbench(d, 0, 0, false)
					})
			},
		}},
		BuildCode: func() string {
			d.seed()
			return "// Place the rail in the lower region of ShellLayout A1.\n" + d.source()
		},
	}
}

func quotaPoolCatalogEntry(index int) CatalogEntry {
	switch index {
	case 0:
		return CatalogEntry{
			Index: 778, ID: quotaPoolBadgeID,
			Name: quotaPoolCopy("zh-Hans", "BadgeTitle"), ShortName: quotaPoolCopy("zh-Hans", "BadgeTitle"),
			Purpose:         quotaPoolCopy("zh-Hans", "BadgePurpose"),
			NavigationGroup: "AI 组件", NavigationModule: "额度池", Category: "反馈与状态",
			Topic: "quota-pool", Guide: "quota-pool",
			sourceFile: "quotapool.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
			sections: func(s *State) documentDetail { return s.quotaPoolIndicatorSections(quotapool.VariantCornerBadge) },
			render: func(s *State, d demoSize) {
				s.renderDocumentDetail(s.quotaPoolIndicatorSections(quotapool.VariantCornerBadge), d.ContentWidth)
			},
		}
	case 1:
		return CatalogEntry{
			Index: 779, ID: quotaPoolSubmergedID,
			Name: quotaPoolCopy("zh-Hans", "SubmergedTitle"), ShortName: quotaPoolCopy("zh-Hans", "SubmergedTitle"),
			Purpose:         quotaPoolCopy("zh-Hans", "SubmergedPurpose"),
			NavigationGroup: "AI 组件", NavigationModule: "额度池", Category: "反馈与状态",
			Topic: "quota-pool", Guide: "quota-pool",
			sourceFile: "quotapool.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
			sections: func(s *State) documentDetail { return s.quotaPoolIndicatorSections(quotapool.VariantSubmergedLogo) },
			render: func(s *State, d demoSize) {
				s.renderDocumentDetail(s.quotaPoolIndicatorSections(quotapool.VariantSubmergedLogo), d.ContentWidth)
			},
		}
	case 2:
		return CatalogEntry{
			Index: 780, ID: quotaPoolRailID,
			Name: quotaPoolCopy("zh-Hans", "RailTitle"), ShortName: quotaPoolCopy("zh-Hans", "RailTitle"),
			Purpose:         quotaPoolCopy("zh-Hans", "RailPurpose"),
			NavigationGroup: "AI 组件", NavigationModule: "额度池", Category: "反馈与状态",
			Topic: "quota-pool", Guide: "quota-pool",
			sourceFile: "quotapool.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
			sections: func(s *State) documentDetail { return s.quotaPoolRailSections() },
			render: func(s *State, d demoSize) {
				s.renderDocumentDetail(s.quotaPoolRailSections(), d.ContentWidth)
			},
		}
	default:
		return CatalogEntry{
			Index: 781, ID: quotaPoolWorkbenchID,
			Name: quotaPoolCopy("zh-Hans", "WorkbenchTitle"), ShortName: quotaPoolCopy("zh-Hans", "WorkbenchTitle"),
			Purpose:         quotaPoolCopy("zh-Hans", "WorkbenchPurpose"),
			NavigationGroup: "AI 组件", NavigationModule: "额度池", Category: "布局与容器",
			Topic: "quota-pool", Guide: "quota-pool",
			sourceFile: "quotapool.go", Measure: MeasureWide, LivePreview: false, frame: scrollFrame,
			sections: func(s *State) documentDetail { return s.quotaPoolWorkbenchSections() },
			render: func(s *State, d demoSize) {
				s.renderDocumentDetail(s.quotaPoolWorkbenchSections(), d.ContentWidth)
			},
		}
	}
}
