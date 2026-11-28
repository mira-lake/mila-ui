package gallery

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/quotapool"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

const (
	quotaPoolBadgeID     = "quota-pool-badge"
	quotaPoolSubmergedID = "quota-pool-submerged"
	quotaPoolRailID      = "quota-pool-rail"
	quotaPoolWorkbenchID = "quota-pool-workbench"
)

type quotaPoolFamily struct {
	BadgeForm, BadgeModule         quotaPoolIndicatorDemo
	SubmergedForm, SubmergedModule quotaPoolIndicatorDemo
	RailForm, RailModule           quotaPoolRailDemo
	RailPreview                    quotaPoolRailDemo
	WorkbenchForm, WorkbenchModule quotaPoolWorkbenchDemo
	WorkbenchPreview               quotaPoolWorkbenchDemo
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

func quotaPoolCopy(language, key string) string {
	return galleryText(language, "quotaPool"+key)
}

func quotaPoolBrandSVG(key string) *ui.SVG {
	switch key {
	case "openai":
		return brands.OpenAI()
	case "claude":
		return brands.Claude()
	case "kimi":
		return brands.Kimi()
	case "opencode":
		return brands.OpenCode()
	case "qwen":
		return brands.Qwen()
	default:
		return brands.Gemini()
	}
}

func quotaPoolSizeValue(key string) float32 {
	switch key {
	case "36":
		return 36
	case "64":
		return 64
	default:
		return 48
	}
}

func quotaPoolBrandAccent(id string) ui.Color {
	switch id {
	case "agy", "agy-opus":
		return ui.RGB(114, 154, 206)
	case "codex":
		return ui.RGB(106, 170, 146)
	case "opencode":
		return ui.RGB(130, 144, 204)
	case "kimi":
		return ui.RGB(156, 132, 202)
	case "claude":
		return ui.RGB(204, 132, 104)
	case "qwen":
		return ui.RGB(136, 132, 200)
	case "volc":
		return ui.RGB(102, 162, 204)
	default:
		return ui.RGB(118, 158, 194)
	}
}

func quotaPoolMatrixItems(locale string) []quotapool.Pool {
	return []quotapool.Pool{
		{
			ID: "agy", Label: "Antigravity", Icon: brands.Gemini(),
			Primary: 85, HasSecondary: true, Secondary: 94, Active: true,
		},
		{
			ID: "codex", Label: "Codex", Icon: brands.OpenAI(),
			Primary: 8, HasSecondary: true, Secondary: 39,
		},
		{
			ID: "opencode", Label: "OpenCode", Icon: brands.OpenCode(),
			Primary: 100, HasSecondary: true, Secondary: 54,
		},
		{
			ID: "codex-pro", Label: "Codex Pro", Icon: brands.OpenAI(),
			Primary: 68, HasSecondary: false,
		},
		{
			ID: "agy-opus", Label: "Antigravity", Badge: "Op", Icon: brands.Gemini(),
			Primary: 18, HasSecondary: true, Secondary: 60,
		},
		{
			ID: "claude", Label: "Claude", Icon: brands.Claude(),
			Primary: 0, HasSecondary: true, Secondary: 14,
		},
		{
			ID: "qwen", Label: "Qwen", Icon: brands.Qwen(),
			PrimaryUnknown: true, HasSecondary: true, SecondaryUnknown: true,
		},
	}
}

func quotaPoolRailDataset(locale string, splitAGY, customTint, expandTwelve bool, agyPrimary, codexPrimary, codexSecondary float64, show map[string]bool) []quotapool.Pool {
	elapsed5h := 42.0
	elapsed7d := 64.0
	elapsed30d := 71.0
	tint := func(id string) ui.Color {
		if !customTint {
			return ui.Color{}
		}
		return quotaPoolBrandAccent(id)
	}
	allowed := func(id string) bool {
		if show == nil {
			return true
		}
		return show[id]
	}

	var out []quotapool.Pool
	if allowed("agy") {
		agyGroups := []quotapool.Group{
			{
				ID:       "agy-primary",
				Title:    quotaPoolCopy(locale, "GroupGemini"),
				Subtitle: "Pro · Flash",
				Windows: []quotapool.Window{
					{
						ID: "agy-5h", Label: quotaPoolCopy(locale, "Win5h"),
						Remaining: agyPrimary, Elapsed: &elapsed5h,
						Meta:  quotaPoolCopy(locale, "Reset2h54m"),
						Color: tint("agy"),
					},
					{
						ID: "agy-7d", Label: quotaPoolCopy(locale, "Win7d"),
						Remaining: 94, Elapsed: &elapsed7d,
						Meta:  quotaPoolCopy(locale, "ResetMon"),
						Color: tint("agy"),
					},
				},
			},
		}
		agyThirdPartyGroup := quotapool.Group{
			ID:       "agy-secondary-bucket",
			Title:    quotaPoolCopy(locale, "GroupThirdParty"),
			Subtitle: quotaPoolCopy(locale, "GroupThirdPartySub"),
			Windows: []quotapool.Window{
				{
					ID: "agy-3p-5h", Label: quotaPoolCopy(locale, "Win5h"),
					Remaining: 18, Elapsed: &elapsed5h,
					Meta:  quotaPoolCopy(locale, "Reset2h54m"),
					Color: tint("agy-opus"),
				},
				{
					ID: "agy-3p-7d", Label: quotaPoolCopy(locale, "Win7d"),
					Remaining: 60, Elapsed: &elapsed7d,
					Meta:  quotaPoolCopy(locale, "ResetThu"),
					Color: tint("agy-opus"),
				},
			},
		}
		if !splitAGY {
			agyGroups = append(agyGroups, agyThirdPartyGroup)
		}
		out = append(out, quotapool.Pool{
			ID: "agy", Label: "Antigravity", Account: "Ultra",
			Updated: quotaPoolCopy(locale, "Updated1m"), Icon: brands.Gemini(),
			Primary: agyPrimary, HasSecondary: true, Secondary: 94,
			Color: tint("agy"), SecondaryColor: tint("agy"), Active: true,
			Groups: agyGroups,
		})
		if splitAGY {
			out = append(out, quotapool.Pool{
				ID: "agy-opus", Label: "Antigravity", Account: "Claude / GPT",
				Updated: quotaPoolCopy(locale, "Updated1m"), Icon: brands.Gemini(),
				Badge: "Op", Primary: 18, HasSecondary: true, Secondary: 60,
				Color: tint("agy-opus"), SecondaryColor: tint("agy-opus"),
				Groups: []quotapool.Group{agyThirdPartyGroup},
			})
		}
	}

	if allowed("codex") {
		out = append(out, quotapool.Pool{
			ID: "codex", Label: "Codex", Account: "Plus",
			Updated: quotaPoolCopy(locale, "UpdatedNow"), Icon: brands.OpenAI(),
			Primary: codexPrimary, HasSecondary: true, Secondary: codexSecondary,
			Color: tint("codex"), SecondaryColor: tint("codex"),
			Groups: []quotapool.Group{
				{
					ID: "codex-main",
					Windows: []quotapool.Window{
						{
							ID: "codex-5h", Label: quotaPoolCopy(locale, "Win5h"),
							Remaining: codexPrimary, Elapsed: &elapsed5h,
							Meta:  quotaPoolCopy(locale, "Reset48m"),
							Color: tint("codex"),
						},
						{
							ID: "codex-7d", Label: quotaPoolCopy(locale, "WinWeekly"),
							Remaining: codexSecondary, Elapsed: &elapsed7d,
							Meta:  quotaPoolCopy(locale, "ResetThu"),
							Color: tint("codex"),
						},
					},
				},
			},
		})
	}

	if allowed("opencode") {
		out = append(out, quotapool.Pool{
			ID: "opencode", Label: "OpenCode", Account: "Go",
			Updated: quotaPoolCopy(locale, "Updated2m"), Icon: brands.OpenCode(),
			Primary: 86, HasSecondary: true, Secondary: 54,
			Color: tint("opencode"), SecondaryColor: tint("opencode"),
			Groups: []quotapool.Group{
				{
					ID: "opencode-main",
					Windows: []quotapool.Window{
						{
							ID: "oc-5h", Label: quotaPoolCopy(locale, "Win5h"),
							Remaining: 86, Elapsed: &elapsed5h,
							Meta:  quotaPoolCopy(locale, "Reset4h10m"),
							Color: tint("opencode"),
						},
						{
							ID: "oc-7d", Label: quotaPoolCopy(locale, "Win7d"),
							Remaining: 54, Elapsed: &elapsed7d,
							Meta:  quotaPoolCopy(locale, "ResetFri"),
							Color: tint("opencode"),
						},
						{
							ID: "oc-30d", Label: quotaPoolCopy(locale, "WinMonthly"),
							Remaining: 42, Elapsed: &elapsed30d,
							Meta:  quotaPoolCopy(locale, "ResetDec11"),
							Color: tint("opencode"),
						},
					},
				},
			},
		})
	}

	if allowed("kimi") {
		out = append(out, quotapool.Pool{
			ID: "kimi", Label: "Kimi", Account: "Coding",
			Updated: quotaPoolCopy(locale, "Updated3m"), Icon: brands.Kimi(),
			Primary: 68, HasSecondary: true, Secondary: 39,
			Color: tint("kimi"), SecondaryColor: tint("kimi"),
			Groups: []quotapool.Group{
				{
					ID: "kimi-main",
					Windows: []quotapool.Window{
						{
							ID: "kimi-5h", Label: quotaPoolCopy(locale, "Win5h"),
							Remaining: 68, Elapsed: &elapsed5h,
							Meta:  quotaPoolCopy(locale, "Reset3h20m"),
							Color: tint("kimi"),
						},
						{
							ID: "kimi-month-total", Label: quotaPoolCopy(locale, "WinMonthlyTotal"),
							Remaining: 39, Elapsed: &elapsed30d,
							Meta:  quotaPoolCopy(locale, "ResetNov29"),
							Color: tint("kimi"),
						},
						{
							ID: "kimi-month-code", Label: quotaPoolCopy(locale, "WinMonthlyCode"),
							Remaining: 52, Elapsed: &elapsed30d,
							Meta:  quotaPoolCopy(locale, "ResetNov29"),
							Color: tint("kimi"),
						},
					},
				},
			},
		})
	}

	if allowed("claude") {
		out = append(out, quotapool.Pool{
			ID: "claude", Label: "Claude", Account: "Max",
			Updated: quotaPoolCopy(locale, "UpdatedSync"), Icon: brands.Claude(),
			PrimaryUnknown: true, HasSecondary: true, SecondaryUnknown: true,
			Groups: []quotapool.Group{
				{
					ID: "claude-main",
					Windows: []quotapool.Window{
						{
							ID: "claude-5h", Label: quotaPoolCopy(locale, "Win5h"),
							Unknown: true, Detail: quotaPoolCopy(locale, "SyncPending"),
						},
						{
							ID: "claude-7d", Label: quotaPoolCopy(locale, "WinWeekly"),
							Unknown: true,
						},
					},
				},
			},
		})
	}

	if allowed("qwen") || expandTwelve {
		out = append(out, quotapool.Pool{
			ID: "qwen", Label: "Qwen", Account: "Team",
			Updated: quotaPoolCopy(locale, "Updated5m"), Icon: brands.Qwen(),
			Primary: 52, HasSecondary: true, Secondary: 80,
			Color: tint("qwen"), SecondaryColor: tint("qwen"),
			Groups: []quotapool.Group{
				{
					ID: "qwen-main",
					Windows: []quotapool.Window{
						{
							ID: "qwen-5h", Label: quotaPoolCopy(locale, "Win5h"),
							Remaining: 52, Elapsed: &elapsed5h,
							Meta:  quotaPoolCopy(locale, "Reset2h54m"),
							Color: tint("qwen"),
						},
						{
							ID: "qwen-7d", Label: quotaPoolCopy(locale, "Win7d"),
							Remaining: 80, Elapsed: &elapsed7d,
							Meta:  quotaPoolCopy(locale, "ResetMon"),
							Color: tint("qwen"),
						},
					},
				},
			},
		})
	}

	if expandTwelve {
		extras := []struct {
			id, colorKey, label, account, badge string
			icon                                *ui.SVG
			primary, secondary                  float64
			hasSec                              bool
		}{
			{"codex-work", "codex", "Codex", "Work", "W1", brands.OpenAI(), 91, 78, true},
			{"agy-team", "agy", "Antigravity", "Team", "TM", brands.Gemini(), 46, 39, true},
			{"kimi-b", "kimi", "Kimi", "Backup", "B2", brands.Kimi(), 58, 44, true},
			{"claude-2", "claude", "Claude", "Studio", "ST", brands.Claude(), 63, 48, true},
			{"oc-alt", "opencode", "OpenCode", "Lab", "LB", brands.OpenCode(), 12, 34, true},
			{"volc", "volc", "Volcengine", "Coding", "VC", brands.Volcengine(), 77, 66, true},
		}
		for _, ex := range extras {
			cTint := tint(ex.colorKey)
			wins := []quotapool.Window{
				{
					ID: ex.id + "-5h", Label: quotaPoolCopy(locale, "Win5h"),
					Remaining: ex.primary, Elapsed: &elapsed5h,
					Meta:  quotaPoolCopy(locale, "Reset2h54m"),
					Color: cTint,
				},
			}
			if ex.hasSec {
				wins = append(wins, quotapool.Window{
					ID: ex.id + "-7d", Label: quotaPoolCopy(locale, "Win7d"),
					Remaining: ex.secondary, Elapsed: &elapsed7d,
					Meta:  quotaPoolCopy(locale, "ResetMon"),
					Color: cTint,
				})
			}
			out = append(out, quotapool.Pool{
				ID: ex.id, Label: ex.label, Account: ex.account, Badge: ex.badge,
				Updated: quotaPoolCopy(locale, "Updated5m"), Icon: ex.icon,
				Primary: ex.primary, HasSecondary: ex.hasSec, Secondary: ex.secondary,
				Color: cTint, SecondaryColor: cTint,
				Groups: []quotapool.Group{{ID: ex.id + "-grp", Windows: wins}},
			})
		}
	}
	return out
}

func renderQuotaPoolIndicatorShowcase(c *ui.Context, d *quotaPoolIndicatorDemo, variant quotapool.Variant, compactPreview bool) {
	locale := c.Locale()
	t := c.Theme()
	if variant == quotapool.VariantCornerBadge {
		d.seed(72, 58, "openai")
	} else {
		d.seed(64, 78, "gemini")
	}

	items := quotaPoolMatrixItems(locale)
	if compactPreview {
		c.Key(fmt.Sprintf("qp-preview-%d", variant))
		ui.Row(c).FillWidth().Center().Gap(10).Wrap().Children(func() {
			for i, item := range items[:5] {
				c.Key(fmt.Sprintf("p-%d", i))
				quotapool.Indicator(c, item, quotapool.IndicatorOptions{
					Variant: variant,
					Size:    38,
				})
			}
		})
		return
	}

	stateNames := []string{
		quotaPoolCopy(locale, "StateHealthy"),
		quotaPoolCopy(locale, "StateCritical"),
		quotaPoolCopy(locale, "StateFull"),
		quotaPoolCopy(locale, "StateSingle"),
		quotaPoolCopy(locale, "StateSubBucket"),
		quotaPoolCopy(locale, "StateDepleted"),
		quotaPoolCopy(locale, "StateUnknown"),
	}

	ui.Column(c).FillWidth().MinWidth(0).Gap(18).Children(func() {
		// 1. Real 36 DIP rail-scale lineup.
		ui.Column(c).FillWidth().MinWidth(0).Gap(8).Children(func() {
			ui.Text(c, quotaPoolCopy(locale, "Scale36Heading")).FontSize(theme.FontCaption).FontWeight(600).TextColor(t.TextMuted)
			ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(14).AlignItems(ui.Center).Children(func() {
				for i, item := range items {
					c.Key("s36-" + item.ID)
					ui.Column(c).Width(74).AlignItems(ui.Center).Gap(6).Children(func() {
						quotapool.Indicator(c, item, quotapool.IndicatorOptions{
							Variant:     variant,
							Size:        36,
							HidePercent: !d.ShowPercent,
							Interactive: true,
						})
						ui.Text(c, stateNames[i]).FontSize(theme.FontCaption).TextColor(t.TextMuted).SingleLine()
					})
				}
			})
		})

		ui.Box(c).FillWidth().Height(1).Background(t.Border.Alpha(0.5)).AccessHidden(true)

		// 2. Interactive detail inspection bench.
		var customColor ui.Color
		if d.CustomTint {
			customColor = ui.RGB(52, 178, 138)
		}
		livePool := quotapool.Pool{
			ID:             "interactive-pool",
			Label:          quotaPoolCopy(locale, "InteractiveLabel"),
			Icon:           quotaPoolBrandSVG(d.BrandKey),
			Primary:        d.Primary,
			HasSecondary:   d.HasSecondary,
			Secondary:      d.Secondary,
			Color:          customColor,
			SecondaryColor: customColor,
		}
		size := quotaPoolSizeValue(d.SizeKey)

		ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(20).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Size(96, 96).Shrink(0).Radius(14).Center().
				Background(t.Surface).Border(1, t.Border.Alpha(0.65)).
				Children(func() {
					c.Key("live-indicator")
					quotapool.Indicator(c, livePool, quotapool.IndicatorOptions{
						Variant:     variant,
						Size:        size,
						HidePercent: !d.ShowPercent,
						Interactive: true,
					})
				})

			ui.Column(c).Grow(1).Basis(240).MinWidth(220).Gap(10).Children(func() {
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(10).Children(func() {
					ui.Text(c, fmt.Sprintf("%s · %d%%", quotaPoolCopy(locale, "PrimaryLevel"), int(math.Round(d.Primary)))).
						Width(128).FontSize(theme.FontCaption).FontWeight(500).FontFeatures("tnum")
					c.Key("sl-primary")
					slider.ElasticSlider(c, &d.Primary, 0, 100, slider.ElasticSliderOptions{
						Label: quotaPoolCopy(locale, "PrimaryLevel"), Step: 1, Slim: true,
					}).Grow(1)
				})
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(10).Children(func() {
					ui.Text(c, fmt.Sprintf("%s · %d%%", quotaPoolCopy(locale, "SecondaryLevel"), int(math.Round(d.Secondary)))).
						Width(128).FontSize(theme.FontCaption).FontWeight(500).FontFeatures("tnum")
					c.Key("sl-secondary")
					slider.ElasticSlider(c, &d.Secondary, 0, 100, slider.ElasticSliderOptions{
						Label: quotaPoolCopy(locale, "SecondaryLevel"), Step: 1, Slim: true, Disabled: !d.HasSecondary,
					}).Grow(1)
				})
				ui.Row(c).FillWidth().Wrap().Gap(12).AlignItems(ui.Center).Children(func() {
					c.Key("seg-size")
					segmented.Segmented(c, &d.SizeKey, []segmented.SegmentOption{
						{ID: "36", Label: "36"},
						{ID: "48", Label: "48"},
						{ID: "64", Label: "64"},
					}, segmented.Options{Label: quotaPoolCopy(locale, "FieldSize"), Size: button.Small})

					c.Key("seg-brand")
					segmented.Segmented(c, &d.BrandKey, []segmented.SegmentOption{
						{ID: "gemini", Label: "AGY"},
						{ID: "openai", Label: "Codex"},
						{ID: "claude", Label: "Claude"},
						{ID: "kimi", Label: "Kimi"},
						{ID: "opencode", Label: "OpenCode"},
					}, segmented.Options{Label: quotaPoolCopy(locale, "FieldProvider"), Size: button.Small})
				})
				ui.Row(c).FillWidth().Wrap().Gap(16).AlignItems(ui.Center).Children(func() {
					if variant == quotapool.VariantCornerBadge {
						ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
							c.Key("sw-pct")
							toggle.Switch(c, &d.ShowPercent, toggle.SwitchOptions{Label: quotaPoolCopy(locale, "FieldShowPercent")})
							ui.Text(c, quotaPoolCopy(locale, "FieldShowPercent")).FontSize(theme.FontCaption)
						})
					}
					ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
						c.Key("sw-sec")
						toggle.Switch(c, &d.HasSecondary, toggle.SwitchOptions{Label: quotaPoolCopy(locale, "FieldSecondaryRing")})
						ui.Text(c, quotaPoolCopy(locale, "FieldSecondaryRing")).FontSize(theme.FontCaption)
					})
					ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
						c.Key("sw-tint")
						toggle.Switch(c, &d.CustomTint, toggle.SwitchOptions{Label: quotaPoolCopy(locale, "FieldCustomTint")})
						ui.Text(c, quotaPoolCopy(locale, "FieldCustomTint")).FontSize(theme.FontCaption)
					})
				})
			})
		})
	})
}

func renderQuotaPoolRailDemo(c *ui.Context, d *quotaPoolRailDemo, compactPreview bool) {
	locale := c.Locale()
	t := c.Theme()
	pools := quotaPoolRailDataset(locale, false, false, false, 85, 8, 39, nil)
	if compactPreview {
		c.Key("qp-rail-preview")
		ui.Row(c).FillWidth().Height(196).Center().Gap(12).Children(func() {
			ui.Column(c).Width(52).Height(184).Radius(10).Padding(8, 0).Gap(8).
				AlignItems(ui.Center).Justify(ui.End).
				Background(t.Surface).Border(1, t.Border.Alpha(0.65)).
				Children(func() {
					for i, item := range pools[:4] {
						c.Key("preview-" + item.ID)
						quotapool.Indicator(c, item, quotapool.IndicatorOptions{
							Variant:  quotapool.VariantSubmergedLogo,
							Size:     36,
							Selected: i == 0,
						})
					}
				})
			quotapool.DetailCard(c, pools[0], quotapool.DetailCardOptions{
				Width:     228,
				MaxHeight: 184,
			})
		})
		return
	}

	d.seed()
	d.Refresh.apply(c, locale, pools)

	c.Key("qp-rail-stage")
	ui.Column(c).FillWidth().MinWidth(0).Gap(12).Children(func() {
		// Clean stage: one narrow 52-DIP rail frame + open canvas for the anchored detail popover.
		ui.Row(c).FillWidth().Height(440).Radius(10).Clip().
			Background(t.Background).Border(1, t.Border.Alpha(0.65)).
			Children(func() {
				railBg := theme.PaletteFor(t).Inset
				ui.Column(c).Width(52).FillHeight().Shrink(0).
					Background(railBg).
					BorderWidth(0, 1, 0, 0).BorderColor(t.Border.Alpha(0.55)).
					Children(func() {
						quotapool.Rail(c, &d.Rail, pools, quotapool.RailOptions{
							Variant:     d.Variant,
							HidePercent: !d.ShowPercent,
							AlignBottom: true,
							OpenOnHover: d.OpenOnHover,
							DisplayMode: d.DisplayMode,
							OnDisplayModeChange: func(mode quotapool.DisplayMode) {
								d.DisplayMode = mode
							},
							OnRefresh: func(pool quotapool.Pool) {
								d.Refresh.start(pool.ID, c.Now())
								d.LastAction = galleryText(locale, "quotaPoolRefreshed", map[string]any{"name": pool.Label})
							},
						})
					})

				ui.Column(c).Grow(1).FillHeight().Padding(20).Justify(ui.End).Gap(6).Children(func() {
					renderQuotaPoolRailHint(c, &d.Rail)
					if d.LastAction != "" {
						ui.Text(c, d.LastAction).FontSize(theme.FontCaption).TextColor(t.TextMuted).Role(ui.RoleStatus)
					}
				})
			})

		// Compact trigger bar directly below the rail stage.
		ui.Row(c).FillWidth().Wrap().Gap(12).AlignItems(ui.Center).Children(func() {
			isOpen := d.Rail.OpenID != ""
			openVariant := button.Primary
			var closeVariant button.Variant
			if isOpen {
				openVariant = 0
				closeVariant = button.Primary
			}
			c.Key("btn-open-popover")
			button.Button(c, quotaPoolCopy(locale, "ActionOpenPopover"), button.Options{
				Style: button.Style{Variant: openVariant, Size: button.Small},
			}).OnClick(func() {
				d.Rail.Open("agy")
			})
			c.Key("btn-close-popover")
			button.Button(c, quotaPoolCopy(locale, "ActionClosePopover"), button.Options{
				Style: button.Style{Variant: closeVariant, Size: button.Small},
			}).OnClick(func() {
				d.Rail.Dismiss()
			})

			variantKey := "submerged"
			if d.Variant == quotapool.VariantCornerBadge {
				variantKey = "badge"
			}
			c.Key("seg-rail-variant")
			segmented.Segmented(c, &variantKey, []segmented.SegmentOption{
				{ID: "submerged", Label: quotaPoolCopy(locale, "VariantSubmergedShort")},
				{ID: "badge", Label: quotaPoolCopy(locale, "VariantBadgeShort")},
			}, segmented.Options{
				Label: quotaPoolCopy(locale, "FieldStyle"),
				Size:  button.Small,
				OnChange: func(id string) {
					if id == "badge" {
						d.Variant = quotapool.VariantCornerBadge
					} else {
						d.Variant = quotapool.VariantSubmergedLogo
					}
				},
			})
			if d.Variant == quotapool.VariantCornerBadge {
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					c.Key("sw-rail-pct")
					toggle.Switch(c, &d.ShowPercent, toggle.SwitchOptions{Label: quotaPoolCopy(locale, "FieldShowPercent")})
					ui.Text(c, quotaPoolCopy(locale, "FieldShowPercent")).FontSize(theme.FontCaption)
				})
			}

			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				c.Key("sw-rail-hover")
				toggle.Switch(c, &d.OpenOnHover, toggle.SwitchOptions{Label: quotaPoolCopy(locale, "FieldHoverOpen")})
				ui.Text(c, quotaPoolCopy(locale, "FieldHoverOpen")).FontSize(theme.FontCaption)
			})
		})
	})
}

func renderQuotaPoolRailHint(c *ui.Context, rail *quotapool.RailState) {
	key := "RailHintClosed"
	if rail.OpenID != "" {
		key = "RailHintPreview"
		if rail.Pinned {
			key = "RailHintOpen"
		}
	}
	ui.Text(c, quotaPoolCopy(c.Locale(), key)).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
}

func renderQuotaPoolWorkbench(c *ui.Context, d *quotaPoolWorkbenchDemo, width, height float32, compactPreview bool) {
	locale := c.Locale()
	t := c.Theme()
	d.seed()

	show := map[string]bool{
		"agy":      d.ShowAGY,
		"codex":    d.ShowCodex,
		"opencode": d.ShowOpenCode,
		"kimi":     d.ShowKimi,
		"claude":   d.ShowClaude,
		"qwen":     d.ShowQwen,
	}
	pools := quotaPoolRailDataset(locale, d.SplitAGYSecondary, d.CustomTint, d.ExpandTwelve, d.AGYPrimary, d.CodexPrimary, d.CodexSecondary, show)
	d.Refresh.apply(c, locale, pools)

	if compactPreview {
		c.Key("qp-workbench-preview")
		ui.Row(c).FillWidth().Height(196).Radius(10).Clip().
			Background(t.Background).Border(1, t.Border.Alpha(0.65)).
			Children(func() {
				railBg := theme.PaletteFor(t).Inset
				ui.Column(c).Width(48).FillHeight().Shrink(0).Padding(8, 0).AlignItems(ui.Center).
					Background(railBg).BorderWidth(0, 1, 0, 0).BorderColor(t.Border.Alpha(0.55)).
					Children(func() {
						ui.Icon(c, icons.Home()).Size(15, 15).TextColor(t.TextMuted).AccessHidden(true)
						ui.Box(c).Grow(1).FillWidth().MinHeight(0).Children(func() {
							quotapool.Rail(c, &d.Rail, pools, quotapool.RailOptions{
								Width:       48,
								PoolSize:    32,
								Variant:     d.Variant,
								HidePercent: !d.ShowCornerPercent,
								AlignBottom: true,
							})
						})
						ui.Icon(c, icons.Settings()).Size(15, 15).TextColor(t.TextMuted).AccessHidden(true)
					})
				ui.Column(c).Grow(1).FillHeight().Padding(14).Gap(6).Children(func() {
					ui.Text(c, quotaPoolCopy(locale, "WorkbenchSettingsTitle")).FontSize(theme.FontBody).FontWeight(600)
					ui.Text(c, quotaPoolCopy(locale, "WorkbenchSettingsDesc")).FontSize(theme.FontCaption).TextColor(t.TextMuted)
				})
			})
		return
	}

	railBg := theme.PaletteFor(t).Inset
	quietIcon := button.Style{Variant: button.Quiet, Size: button.Small}

	displayModified := 0
	if d.Variant != quotapool.VariantSubmergedLogo {
		displayModified++
	}
	if d.DisplayMode != quotapool.DisplayUsed {
		displayModified++
	}
	if d.ShowCornerPercent {
		displayModified++
	}
	if d.OpenOnHover {
		displayModified++
	}
	if d.CustomTint {
		displayModified++
	}

	bucketsModified := 0
	if d.SplitAGYSecondary {
		bucketsModified++
	}
	if d.ExpandTwelve {
		bucketsModified++
	}
	if !d.ShowAGY || !d.ShowCodex || !d.ShowOpenCode || !d.ShowKimi || !d.ShowClaude || d.ShowQwen {
		bucketsModified++
	}

	c.Key("qp-workbench-root")
	ui.Row(c).Width(width).Height(height).MinWidth(0).MinHeight(0).
		Background(t.Background).
		Children(func() {
			// Authentic 52-DIP A1 navigation rail: top nav icons + flexible quota pool rail + bottom settings/avatar.
			ui.Column(c).Width(52).FillHeight().Shrink(0).Padding(10, 0).Gap(6).AlignItems(ui.Center).
				Background(railBg).
				BorderWidth(0, 1, 0, 0).BorderColor(t.Border.Alpha(0.55)).
				Children(func() {
					c.Key("a1-home")
					button.IconButton(c, quotaPoolCopy(locale, "NavHome"), icons.Home(), quietIcon)
					c.Key("a1-threads")
					button.IconButton(c, quotaPoolCopy(locale, "NavThreads"), icons.MessageSquare(), quietIcon)
					c.Key("a1-tasks")
					button.IconButton(c, quotaPoolCopy(locale, "NavTasks"), icons.ListChecks(), quietIcon)

					ui.Box(c).FillWidth().Grow(1).MinHeight(80).Children(func() {
						quotapool.Rail(c, &d.Rail, pools, quotapool.RailOptions{
							Width:       52,
							PoolSize:    36,
							Variant:     d.Variant,
							HidePercent: !d.ShowCornerPercent,
							AlignBottom: true,
							OpenOnHover: d.OpenOnHover,
							DisplayMode: d.DisplayMode,
							OnDisplayModeChange: func(mode quotapool.DisplayMode) {
								d.DisplayMode = mode
							},
							OnRefresh: func(pool quotapool.Pool) {
								d.Refresh.start(pool.ID, c.Now())
								d.LastFooterFeedback = galleryText(locale, "quotaPoolRefreshed", map[string]any{"name": pool.Label})
							},
						})
					})

					ui.Box(c).Width(24).Height(1).Background(t.Border.Alpha(0.5)).AccessHidden(true)
					c.Key("a1-settings")
					button.IconButton(c, quotaPoolCopy(locale, "NavSettings"), icons.Settings(), quietIcon)
					ui.Box(c).Size(28, 28).Radius(14).Center().
						Background(t.Accent.Alpha(0.18)).Border(1, t.Accent.Alpha(0.35)).
						Label(quotaPoolCopy(locale, "NavAccount")).
						Children(func() {
							ui.Text(c, "U").FontSize(10).FontWeight(700).TextColor(t.Text).SingleLine()
						})
				})

			// Center main pane: full live settings page driving the A1 rail on the left.
			ui.Scroll(c).Grow(1).Basis(0).MinWidth(0).FillHeight().TrackScroll(&d.SettingsScroll).Children(func() {
				ui.Box(c).FillWidth().Padding(20, 24).Children(func() {
					settings.Page(c, settings.PageOptions{}, func() {
						settings.PageHeader(c.Key("qp-settings-header"), settings.PageHeaderOptions{
							Title:       quotaPoolCopy(locale, "WorkbenchSettingsTitle"),
							Context:     fmt.Sprintf("A1 Rail · %d", len(pools)),
							Description: quotaPoolCopy(locale, "WorkbenchSettingsDesc"),
						})

						renderQuotaPoolRailHint(c, &d.Rail)
						if d.LastFooterFeedback != "" {
							ui.Text(c, d.LastFooterFeedback).FontSize(theme.FontCaption).TextColor(t.TextMuted).Role(ui.RoleStatus)
						}

						// Section 1: Display & interaction.
						settings.Section(c.Key("qp-sec-display"), settings.SectionOptions{
							Title:         quotaPoolCopy(locale, "SecDisplay"),
							ModifiedCount: displayModified,
							OnReset: func() {
								d.Variant = quotapool.VariantSubmergedLogo
								d.DisplayMode = quotapool.DisplayUsed
								d.ShowCornerPercent = false
								d.OpenOnHover = false
								d.CustomTint = false
							},
						}, func(sc *settings.Scope) {
							variantKey := "submerged"
							if d.Variant == quotapool.VariantCornerBadge {
								variantKey = "badge"
							}
							sc.Row(c.Key("row-variant"), settings.RowOptions{
								Title:       quotaPoolCopy(locale, "FieldStyle"),
								Description: quotaPoolCopy(locale, "FieldStyleDesc"),
								Modified:    d.Variant != quotapool.VariantSubmergedLogo,
								OnReset:     func() { d.Variant = quotapool.VariantSubmergedLogo },
							}, func() {
								segmented.Segmented(c, &variantKey, []segmented.SegmentOption{
									{ID: "submerged", Label: quotaPoolCopy(locale, "VariantSubmergedShort")},
									{ID: "badge", Label: quotaPoolCopy(locale, "VariantBadgeShort")},
								}, segmented.Options{
									Label: quotaPoolCopy(locale, "FieldStyle"),
									Size:  button.Small,
									OnChange: func(id string) {
										if id == "badge" {
											d.Variant = quotapool.VariantCornerBadge
										} else {
											d.Variant = quotapool.VariantSubmergedLogo
										}
									},
								})
							})

							modeKey := "used"
							if d.DisplayMode == quotapool.DisplayRemaining {
								modeKey = "remaining"
							}
							sc.Row(c.Key("row-display-mode"), settings.RowOptions{
								Title:       quotaPoolCopy(locale, "FieldDisplayMode"),
								Description: quotaPoolCopy(locale, "FieldDisplayModeDesc"),
								Modified:    d.DisplayMode != quotapool.DisplayUsed,
								OnReset:     func() { d.DisplayMode = quotapool.DisplayUsed },
							}, func() {
								segmented.Segmented(c, &modeKey, []segmented.SegmentOption{
									{ID: "used", Label: quotaPoolCopy(locale, "DisplayModeUsed")},
									{ID: "remaining", Label: quotaPoolCopy(locale, "DisplayModeRemaining")},
								}, segmented.Options{
									Label: quotaPoolCopy(locale, "FieldDisplayMode"),
									Size:  button.Small,
									OnChange: func(id string) {
										if id == "remaining" {
											d.DisplayMode = quotapool.DisplayRemaining
										} else {
											d.DisplayMode = quotapool.DisplayUsed
										}
									},
								})
							})

							sc.Row(c.Key("row-corner-percent"), settings.RowOptions{
								Title:       quotaPoolCopy(locale, "FieldCornerPercent"),
								Description: quotaPoolCopy(locale, "FieldCornerPercentDesc"),
								Modified:    d.ShowCornerPercent,
								OnReset:     func() { d.ShowCornerPercent = false },
							}, func() {
								toggle.Switch(c, &d.ShowCornerPercent, toggle.SwitchOptions{
									Label:    quotaPoolCopy(locale, "FieldCornerPercent"),
									Disabled: d.Variant != quotapool.VariantCornerBadge,
								})
							})

							sc.Row(c.Key("row-hover"), settings.RowOptions{
								Title:       quotaPoolCopy(locale, "FieldHoverOpen"),
								Description: quotaPoolCopy(locale, "FieldHoverOpenDesc"),
								Modified:    d.OpenOnHover,
								OnReset:     func() { d.OpenOnHover = false },
							}, func() {
								toggle.Switch(c, &d.OpenOnHover, toggle.SwitchOptions{Label: quotaPoolCopy(locale, "FieldHoverOpen")})
							})

							colorKey := "semantic"
							if d.CustomTint {
								colorKey = "custom"
							}
							sc.Row(c.Key("row-color"), settings.RowOptions{
								Title:       quotaPoolCopy(locale, "FieldColorMode"),
								Description: quotaPoolCopy(locale, "FieldColorModeDesc"),
								Modified:    d.CustomTint,
								OnReset:     func() { d.CustomTint = false },
							}, func() {
								segmented.Segmented(c, &colorKey, []segmented.SegmentOption{
									{ID: "semantic", Label: quotaPoolCopy(locale, "ColorSemantic")},
									{ID: "custom", Label: quotaPoolCopy(locale, "ColorCustom")},
								}, segmented.Options{
									Label: quotaPoolCopy(locale, "FieldColorMode"),
									Size:  button.Small,
									OnChange: func(id string) {
										d.CustomTint = id == "custom"
									},
								})
							})
						})

						// Section 2: Subscriptions & bucket splitting.
						settings.Section(c.Key("qp-sec-pools"), settings.SectionOptions{
							Title:         quotaPoolCopy(locale, "SecPools"),
							ModifiedCount: bucketsModified,
							OnReset: func() {
								d.SplitAGYSecondary = false
								d.ShowAGY = true
								d.ShowCodex = true
								d.ShowOpenCode = true
								d.ShowKimi = true
								d.ShowClaude = true
								d.ShowQwen = false
								d.ExpandTwelve = false
							},
						}, func(sc *settings.Scope) {
							sc.Row(c.Key("row-split-agy"), settings.RowOptions{
								Title:       quotaPoolCopy(locale, "FieldSplitAGY"),
								Description: quotaPoolCopy(locale, "FieldSplitAGYDesc"),
								Modified:    d.SplitAGYSecondary,
								OnReset:     func() { d.SplitAGYSecondary = false },
							}, func() {
								toggle.Switch(c, &d.SplitAGYSecondary, toggle.SwitchOptions{Label: quotaPoolCopy(locale, "FieldSplitAGY")})
							})

							sc.Row(c.Key("row-expand-12"), settings.RowOptions{
								Title:       quotaPoolCopy(locale, "FieldDenseList"),
								Description: quotaPoolCopy(locale, "FieldDenseListDesc"),
								Modified:    d.ExpandTwelve,
								OnReset:     func() { d.ExpandTwelve = false },
							}, func() {
								toggle.Switch(c, &d.ExpandTwelve, toggle.SwitchOptions{Label: quotaPoolCopy(locale, "FieldDenseList")})
							})

							sc.Block(c.Key("row-providers"), settings.BlockOptions{}, func() {
								ui.Column(c).FillWidth().Gap(8).Children(func() {
									ui.Text(c, quotaPoolCopy(locale, "FieldVisibleProviders")).FontSize(theme.FontCaption).FontWeight(500).TextColor(t.TextMuted)
									ui.Row(c).FillWidth().Wrap().Gap(14).AlignItems(ui.Center).Children(func() {
										providerSwitch := func(key, title string, ptr *bool) {
											c.Key("prov-" + key)
											ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
												toggle.Switch(c, ptr, toggle.SwitchOptions{Label: title})
												ui.Text(c, title).FontSize(theme.FontCaption)
											})
										}
										providerSwitch("agy", "Antigravity", &d.ShowAGY)
										providerSwitch("codex", "Codex", &d.ShowCodex)
										providerSwitch("opencode", "OpenCode", &d.ShowOpenCode)
										providerSwitch("kimi", "Kimi", &d.ShowKimi)
										providerSwitch("claude", "Claude", &d.ShowClaude)
										providerSwitch("qwen", "Qwen", &d.ShowQwen)
									})
								})
							})
						})

						// Section 3: Reserve level calibration (collapsible disclosure).
						settings.Section(c.Key("qp-sec-levels"), settings.SectionOptions{
							Title: quotaPoolCopy(locale, "SecLevels"),
						}, func(sc *settings.Scope) {
							summary := fmt.Sprintf("AGY %d%% · Codex %d%%/%d%%",
								int(math.Round(d.AGYPrimary)),
								int(math.Round(d.CodexPrimary)),
								int(math.Round(d.CodexSecondary)),
							)
							sc.DisclosureRow(c.Key("row-levels-disclosure"), &d.LevelsExpanded, settings.DisclosureRowOptions{
								Title:   quotaPoolCopy(locale, "FieldCalibrateLevels"),
								Summary: summary,
							}, func() {
								ui.Column(c).FillWidth().Gap(10).Children(func() {
									sc.StackedRow(c.Key("sl-wb-agy"), settings.StackedRowOptions{
										Title:    "Antigravity · 5h",
										Value:    fmt.Sprintf("%d%%", int(math.Round(d.AGYPrimary))),
										Modified: math.Round(d.AGYPrimary) != 85,
										OnReset:  func() { d.AGYPrimary = 85 },
									}, func() {
										slider.ElasticSlider(c, &d.AGYPrimary, 0, 100, slider.ElasticSliderOptions{
											Label: "Antigravity 5h", Step: 1, Slim: true,
										})
									})
									sc.StackedRow(c.Key("sl-wb-codex-5h"), settings.StackedRowOptions{
										Title:    "Codex · 5h",
										Value:    fmt.Sprintf("%d%%", int(math.Round(d.CodexPrimary))),
										Modified: math.Round(d.CodexPrimary) != 8,
										OnReset:  func() { d.CodexPrimary = 8 },
									}, func() {
										slider.ElasticSlider(c, &d.CodexPrimary, 0, 100, slider.ElasticSliderOptions{
											Label: "Codex 5h", Step: 1, Slim: true,
										})
									})
									sc.StackedRow(c.Key("sl-wb-codex-7d"), settings.StackedRowOptions{
										Title:    "Codex · 7d",
										Value:    fmt.Sprintf("%d%%", int(math.Round(d.CodexSecondary))),
										Modified: math.Round(d.CodexSecondary) != 39,
										OnReset:  func() { d.CodexSecondary = 39 },
									}, func() {
										slider.ElasticSlider(c, &d.CodexSecondary, 0, 100, slider.ElasticSliderOptions{
											Label: "Codex 7d", Step: 1, Slim: true,
										})
									})
								})
							})
						})
					})
				})
			})
		})
}

func (s *State) quotaPoolWorkbenchOriginalSize(c *ui.Context) {
	w, h := c.Size()
	c.Key("quotapool-workbench-original-size-stage")
	ui.Column(c).Fill().Background(c.Theme().Background).Children(func() {
		s.originalSizeHeader(c, "quotapool-workbench-original-size-back", w, h)
		c.Key("quotapool-workbench-full")
		bodyH := max(float32(240), h-44)
		ui.Box(c).Width(w).Height(bodyH).Clip().Children(func() {
			renderQuotaPoolWorkbench(c, &s.QuotaPools.WorkbenchForm, w, bodyH, false)
		})
	})
	if c.Shortcut(0, ui.KeyEscape) && !c.ShortcutRepeated() {
		s.closeOriginalSize()
	}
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
				ui.Text(c, quotaPoolCopy(c.Locale(), "ContractBody")).FontSize(theme.FontBody).LineHeight(1.7)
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
				ui.Text(c, quotaPoolCopy(c.Locale(), "RailContract")).FontSize(theme.FontBody).LineHeight(1.7)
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
				ui.Text(c, quotaPoolCopy(c.Locale(), "WorkbenchContract")).FontSize(theme.FontBody).LineHeight(1.7)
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
