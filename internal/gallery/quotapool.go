package gallery

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/quotapool"
	"github.com/mira-lake/mila-ui/ui/theme"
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
	f.RailForm.Rail.Close()
	f.RailModule.Rail.Close()
	f.RailPreview.Rail.Close()
	f.WorkbenchForm.Rail.Close()
	f.WorkbenchModule.Rail.Close()
	f.WorkbenchPreview.Rail.Close()
	f.RailForm.Refresh.reset()
	f.RailModule.Refresh.reset()
	f.RailPreview.Refresh.reset()
	f.WorkbenchForm.Refresh.reset()
	f.WorkbenchModule.Refresh.reset()
	f.WorkbenchPreview.Refresh.reset()
	f.RailForm.dataset.reset()
	f.RailModule.dataset.reset()
	f.RailPreview.dataset.reset()
	f.WorkbenchForm.dataset.reset()
	f.WorkbenchModule.dataset.reset()
	f.WorkbenchPreview.dataset.reset()
}

type quotaPoolIndicatorDemo struct {
	Seeded       bool
	Primary      float64
	Secondary    float64
	HasSecondary bool
	ShowPercent  bool
	CustomTint   bool
	SizeKey      string
	BrandKey     string
}

func (d *quotaPoolIndicatorDemo) seed(primary, secondary float64, brand string) {
	if d.Seeded {
		return
	}
	d.Seeded = true
	d.Primary = primary
	d.Secondary = secondary
	d.HasSecondary = true
	d.ShowPercent = true
	d.SizeKey = "48"
	d.BrandKey = brand
}

const quotaPoolRefreshDuration = 650 * time.Millisecond

type quotaPoolRefreshState struct {
	PoolID    string
	Until     time.Time
	SyncedIDs map[string]bool
}

func (r *quotaPoolRefreshState) start(id string, now time.Time) {
	if id == "" {
		return
	}
	r.PoolID = id
	r.Until = now.Add(quotaPoolRefreshDuration)
}

func (r *quotaPoolRefreshState) reset() {
	r.PoolID = ""
	r.Until = time.Time{}
	r.SyncedIDs = nil
}

func (r *quotaPoolRefreshState) apply(c *ui.Context, locale string, pools []quotapool.Pool) {
	now := c.Now()
	if r.PoolID != "" && !r.Until.IsZero() {
		if remain := r.Until.Sub(now); remain > 0 {
			c.After(remain)
		} else {
			if r.SyncedIDs == nil {
				r.SyncedIDs = map[string]bool{}
			}
			r.SyncedIDs[r.PoolID] = true
			r.PoolID = ""
			r.Until = time.Time{}
		}
	}
	for i := range pools {
		id := pools[i].ID
		if r.PoolID == id && !r.Until.IsZero() && now.Before(r.Until) {
			pools[i].Refreshing = true
		} else if r.SyncedIDs != nil && r.SyncedIDs[id] {
			pools[i].Updated = quotaPoolCopy(locale, "UpdatedNow")
		}
	}
}

type quotaPoolRailDemo struct {
	Seeded      bool
	Rail        quotapool.RailState
	Refresh     quotaPoolRefreshState
	dataset     quotaPoolDatasetCache
	Variant     quotapool.Variant
	DisplayMode quotapool.DisplayMode
	ShowPercent bool
	OpenOnHover bool
	LastAction  string
}

func (d *quotaPoolRailDemo) seed() {
	if d.Seeded {
		return
	}
	d.Seeded = true
	d.Variant = quotapool.VariantSubmergedLogo
	d.DisplayMode = quotapool.DisplayUsed
	d.ShowPercent = false
	d.OpenOnHover = false
}

type quotaPoolWorkbenchDemo struct {
	Seeded             bool
	Rail               quotapool.RailState
	Refresh            quotaPoolRefreshState
	dataset            quotaPoolDatasetCache
	SettingsScroll     ui.ScrollState
	Variant            quotapool.Variant
	DisplayMode        quotapool.DisplayMode
	ShowCornerPercent  bool
	OpenOnHover        bool
	CustomTint         bool
	SplitAGYSecondary  bool
	ShowAGY            bool
	ShowCodex          bool
	ShowOpenCode       bool
	ShowKimi           bool
	ShowClaude         bool
	ShowQwen           bool
	ExpandTwelve       bool
	LevelsExpanded     bool
	AGYPrimary         float64
	CodexPrimary       float64
	CodexSecondary     float64
	LastFooterFeedback string
}

func (d *quotaPoolWorkbenchDemo) seed() {
	if d.Seeded {
		return
	}
	d.Seeded = true
	d.reset()
}

func (d *quotaPoolWorkbenchDemo) reset() {
	d.Variant = quotapool.VariantSubmergedLogo
	d.DisplayMode = quotapool.DisplayUsed
	d.ShowCornerPercent = false
	d.OpenOnHover = false
	d.CustomTint = false
	d.SplitAGYSecondary = false
	d.ShowAGY = true
	d.ShowCodex = true
	d.ShowOpenCode = true
	d.ShowKimi = true
	d.ShowClaude = true
	d.ShowQwen = false
	d.ExpandTwelve = false
	d.AGYPrimary = 85
	d.CodexPrimary = 8
	d.CodexSecondary = 39
}

const quotaPoolBadgeUsage = `quotapool.Indicator(c, quotapool.Pool{
    ID: "codex", Label: "Codex", Icon: brands.OpenAI(),
    Primary: 72, HasSecondary: true, Secondary: 58,
}, quotapool.IndicatorOptions{
    Variant: quotapool.VariantCornerBadge,
    Size:    quotapool.DefaultSize,
})`

const quotaPoolSubmergedUsage = `quotapool.Indicator(c, quotapool.Pool{
    ID: "agy", Label: "Antigravity", Icon: brands.Gemini(),
    Primary: 64, HasSecondary: true, Secondary: 78,
}, quotapool.IndicatorOptions{
    Variant: quotapool.VariantSubmergedLogo,
    Size:    quotapool.DefaultSize,
})`

const quotaPoolRailUsage = `// Retain model.Rail (quotapool.RailState) per window and call Close on disposal.
quotapool.Rail(c, &model.Rail, pools, quotapool.RailOptions{
    Variant:     quotapool.VariantSubmergedLogo,
    AlignBottom: true,
    OpenOnHover: model.OpenOnHover,
    DisplayMode: model.DisplayMode,
    OnDisplayModeChange: func(next quotapool.DisplayMode) {
        model.DisplayMode = next
    },
})`

const quotaPoolWorkbenchUsage = `// Place quotapool.Rail inside the lower region of ShellLayout A1 (52 DIP).
// Applications own provider list, bucket splitting, OpenOnHover, and Variant preferences.
quotapool.Rail(c, &model.Rail, activePools, quotapool.RailOptions{
    Width:       quotapool.DefaultRailWidth,
    Variant:     model.Variant,
    AlignBottom: true,
    OpenOnHover: model.OpenOnHover,
    DisplayMode: model.DisplayMode,
    OnDisplayModeChange: func(next quotapool.DisplayMode) {
        model.DisplayMode = next
    },
})`

func (s *State) quotaPoolIndicatorSections(variant quotapool.Variant) []documentSection {
	isSubmerged := variant == quotapool.VariantSubmergedLogo
	code := quotaPoolBadgeUsage
	id := quotaPoolBadgeID
	if isSubmerged {
		code = quotaPoolSubmergedUsage
		id = quotaPoolSubmergedID
	}
	return []documentSection{
		{
			ID: "usage", Title: quotaPoolCopy(s.locale, "SecOverview"),
			Body: func(c *ui.Context, _ float32) {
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
				s.documentExample(c, documentExampleOptions{
					ID:    id,
					Label: quotaPoolCopy(c.Locale(), "SecOverview"),
					Code:  code,
					Preview: func() {
						renderQuotaPoolIndicatorShowcase(c, d, variant, false)
					},
				})
			},
		},
		{
			ID: "contract", Title: quotaPoolCopy(s.locale, "ContractTitle"),
			Body: func(c *ui.Context, _ float32) {
				ui.Text(c, quotaPoolCopy(c.Locale(), "ContractBody")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
			},
		},
	}
}

func (s *State) quotaPoolRailSections() []documentSection {
	return []documentSection{
		{
			ID: "usage", Title: quotaPoolCopy(s.locale, "SecOverview"),
			Body: func(c *ui.Context, _ float32) {
				d := &s.QuotaPools.RailForm
				if s.Browser.ModuleStageOnly {
					d = &s.QuotaPools.RailModule
				}
				s.documentExample(c, documentExampleOptions{
					ID:    quotaPoolRailID,
					Label: quotaPoolCopy(c.Locale(), "SecOverview"),
					Code:  quotaPoolRailUsage,
					Preview: func() {
						renderQuotaPoolRailDemo(c, d, false)
					},
				})
			},
		},
		{
			ID: "contract", Title: quotaPoolCopy(s.locale, "ContractTitle"),
			Body: func(c *ui.Context, _ float32) {
				ui.Text(c, quotaPoolCopy(c.Locale(), "RailContract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
			},
		},
	}
}

func (s *State) quotaPoolWorkbenchSections() []documentSection {
	return []documentSection{
		{
			ID: "usage", Title: quotaPoolCopy(s.locale, "SecOverview"),
			Body: func(c *ui.Context, width float32) {
				d := &s.QuotaPools.WorkbenchForm
				if s.Browser.ModuleStageOnly {
					d = &s.QuotaPools.WorkbenchModule
				}
				if s.ComponentsOnly && s.Mode == "" && !s.Browser.ModuleStageOnly {
					s.originalSizeAction(c, "quotapool-workbench-original-size")
				}
				s.documentExample(c, documentExampleOptions{
					ID:    quotaPoolWorkbenchID,
					Label: quotaPoolCopy(c.Locale(), "SecOverview"),
					Code:  quotaPoolWorkbenchUsage,
					Preview: func() {
						stageW := width
						if !s.Browser.ModuleStageOnly {
							stageW -= 2*documentExampleInset + 2
						}
						stageW = max(float32(340), stageW)
						ui.Box(c).Width(stageW).Height(560).MinWidth(0).Clip().Radius(10).
							Border(1, c.Theme().Border.Alpha(0.65)).
							Children(func() {
								renderQuotaPoolWorkbench(c, d, stageW-2, 558, false)
							})
					},
				})
			},
		},
		{
			ID: "contract", Title: quotaPoolCopy(s.locale, "ContractTitle"),
			Body: func(c *ui.Context, _ float32) {
				ui.Text(c, quotaPoolCopy(c.Locale(), "WorkbenchContract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
			},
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
			NavigationGroup: "AI 组件", NavigationModule: "订阅水池", Category: "反馈与状态",
			Topic:      "quota-pool",
			sourceFile: "quotapool.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
			sections: func(s *State) []documentSection { return s.quotaPoolIndicatorSections(quotapool.VariantCornerBadge) },
			render: func(s *State, c *ui.Context, d demoSize) {
				for _, sec := range s.quotaPoolIndicatorSections(quotapool.VariantCornerBadge) {
					c.Key(sec.ID)
					sec.Body(c, d.ContentWidth)
				}
			},
		}
	case 1:
		return CatalogEntry{
			Index: 779, ID: quotaPoolSubmergedID,
			Name: quotaPoolCopy("zh-Hans", "SubmergedTitle"), ShortName: quotaPoolCopy("zh-Hans", "SubmergedTitle"),
			Purpose:         quotaPoolCopy("zh-Hans", "SubmergedPurpose"),
			NavigationGroup: "AI 组件", NavigationModule: "订阅水池", Category: "反馈与状态",
			Topic:      "quota-pool",
			sourceFile: "quotapool.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
			sections: func(s *State) []documentSection { return s.quotaPoolIndicatorSections(quotapool.VariantSubmergedLogo) },
			render: func(s *State, c *ui.Context, d demoSize) {
				for _, sec := range s.quotaPoolIndicatorSections(quotapool.VariantSubmergedLogo) {
					c.Key(sec.ID)
					sec.Body(c, d.ContentWidth)
				}
			},
		}
	case 2:
		return CatalogEntry{
			Index: 780, ID: quotaPoolRailID,
			Name: quotaPoolCopy("zh-Hans", "RailTitle"), ShortName: quotaPoolCopy("zh-Hans", "RailTitle"),
			Purpose:         quotaPoolCopy("zh-Hans", "RailPurpose"),
			NavigationGroup: "AI 组件", NavigationModule: "订阅水池", Category: "反馈与状态",
			Topic:      "quota-pool",
			sourceFile: "quotapool.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
			sections: func(s *State) []documentSection { return s.quotaPoolRailSections() },
			render: func(s *State, c *ui.Context, d demoSize) {
				for _, sec := range s.quotaPoolRailSections() {
					c.Key(sec.ID)
					sec.Body(c, d.ContentWidth)
				}
			},
		}
	default:
		return CatalogEntry{
			Index: 781, ID: quotaPoolWorkbenchID,
			Name: quotaPoolCopy("zh-Hans", "WorkbenchTitle"), ShortName: quotaPoolCopy("zh-Hans", "WorkbenchTitle"),
			Purpose:         quotaPoolCopy("zh-Hans", "WorkbenchPurpose"),
			NavigationGroup: "AI 组件", NavigationModule: "订阅水池", Category: "布局与容器",
			Topic:      "quota-pool",
			sourceFile: "quotapool.go", Measure: MeasureWide, LivePreview: false, frame: scrollFrame,
			sections: func(s *State) []documentSection { return s.quotaPoolWorkbenchSections() },
			render: func(s *State, c *ui.Context, d demoSize) {
				for _, sec := range s.quotaPoolWorkbenchSections() {
					c.Key(sec.ID)
					sec.Body(c, d.ContentWidth)
				}
			},
		}
	}
}
