package workbench

import (
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/quotapool"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	railIDWorkspace   = "workspace"
	railIDTasks       = "tasks"
	railIDAutomations = "automations"
	railIDExtensions  = "extensions"
	railIDUsage       = "usage"
	railIDSettings    = "settings"

	railQuotaPoolSize   float32 = 34
	quotaRefreshElapsed         = 650 * time.Millisecond
)

type quotaRefreshState struct {
	inFlight  map[string]time.Time
	syncedIDs map[string]bool
}

func (r *quotaRefreshState) start(id string, now time.Time) {
	if id == "" {
		return
	}
	if r.inFlight == nil {
		r.inFlight = make(map[string]time.Time)
	}
	r.inFlight[id] = now.Add(quotaRefreshElapsed)
}

func (r *quotaRefreshState) reset() {
	clear(r.inFlight)
	clear(r.syncedIDs)
}

func (r *quotaRefreshState) apply(c *ui.Context, locale string, pools []quotapool.Pool) {
	now := c.Now()
	var minRemain time.Duration
	for id, until := range r.inFlight {
		if remain := until.Sub(now); remain > 0 {
			if minRemain == 0 || remain < minRemain {
				minRemain = remain
			}
			continue
		}
		if r.syncedIDs == nil {
			r.syncedIDs = make(map[string]bool)
		}
		r.syncedIDs[id] = true
		delete(r.inFlight, id)
	}
	if minRemain > 0 {
		c.After(minRemain)
	}
	updatedNow := wbText(locale, "刚刚刷新", "Updated just now")
	for i := range pools {
		id := pools[i].ID
		if until, ok := r.inFlight[id]; ok && now.Before(until) {
			pools[i].Refreshing = true
		} else if r.syncedIDs != nil && r.syncedIDs[id] {
			pools[i].Updated = updatedNow
		}
	}
}

func floatPtr(v float64) *float64 { return &v }

func (s *State) ensureQuotaPools(locale string) {
	if len(s.quotaPools) > 0 && s.quotaLocale == locale {
		return
	}
	s.quotaLocale = locale
	s.quotaPools = []quotapool.Pool{
		{
			ID:           "codex",
			Label:        "Codex",
			Account:      "Plus",
			Updated:      wbText(locale, "2 分钟前", "2m ago"),
			Icon:         brands.OpenAI(),
			Primary:      74,
			HasSecondary: true,
			Secondary:    62,
			Active:       true,
			Groups: []quotapool.Group{{
				ID: "codex-std",
				Windows: []quotapool.Window{
					{ID: "5h", Label: wbText(locale, "5 小时窗口", "5h window"), Remaining: 74, Elapsed: floatPtr(32), Meta: wbText(locale, "3 小时后重置", "Resets in 3h")},
					{ID: "7d", Label: wbText(locale, "7 天窗口", "7d window"), Remaining: 62, Elapsed: floatPtr(41), Meta: wbText(locale, "周日重置", "Resets Sun")},
				},
			}},
		},
		{
			ID:           "claude",
			Label:        "Claude",
			Account:      "Max",
			Updated:      wbText(locale, "4 分钟前", "4m ago"),
			Icon:         brands.Claude(),
			Primary:      22,
			HasSecondary: true,
			Secondary:    54,
			Groups: []quotapool.Group{{
				ID: "claude-std",
				Windows: []quotapool.Window{
					{ID: "5h", Label: wbText(locale, "5 小时窗口", "5h window"), Remaining: 22, Elapsed: floatPtr(68), Meta: wbText(locale, "1.5 小时后重置", "Resets in 1.5h")},
					{ID: "7d", Label: wbText(locale, "7 天窗口", "7d window"), Remaining: 54, Elapsed: floatPtr(50), Meta: wbText(locale, "周三重置", "Resets Wed")},
				},
			}},
		},
		{
			ID:           "gemini",
			Label:        "Gemini",
			Account:      "Ultra",
			Updated:      wbText(locale, "5 分钟前", "5m ago"),
			Icon:         brands.Gemini(),
			Primary:      88,
			HasSecondary: true,
			Secondary:    81,
			Groups: []quotapool.Group{{
				ID: "gemini-std",
				Windows: []quotapool.Window{
					{ID: "5h", Label: wbText(locale, "5 小时窗口", "5h window"), Remaining: 88, Elapsed: floatPtr(18), Meta: wbText(locale, "4 小时后重置", "Resets in 4h")},
					{ID: "7d", Label: wbText(locale, "7 天窗口", "7d window"), Remaining: 81, Elapsed: floatPtr(28), Meta: wbText(locale, "周一重置", "Resets Mon")},
				},
			}},
		},
	}
}

func (s *State) renderNavRail(c *ui.Context, locale string, bg ui.Color, reduced bool) {
	pools := slices.Clone(s.quotaPools)
	s.quotaRefresh.apply(c, locale, pools)

	ui.Column(c).Fill().MinWidth(0).MinHeight(0).Background(bg).
		AlignItems(ui.Center).Label(wbText(locale, "导航轨", "Navigation Rail")).
		Children(func() {
			// Top 38-DIP band aligns horizontally with the navigation header and right-wing titlebar.
			ui.Box(c).FillWidth().Height(shellHeaderHeight).Shrink(0).Center().Children(func() {
				toggleLabel := wbText(locale, "收起侧边栏", "Collapse sidebar")
				if s.navClosed {
					toggleLabel = wbText(locale, "展开侧边栏", "Expand sidebar")
				}
				c.Key("wb-rail-toggle-nav")
				button.IconButton(c, toggleLabel, icons.PanelLeft(), button.Style{
					Variant:      button.Quiet,
					Size:         button.Small,
					ReduceMotion: reduced,
				}).Tooltip(toggleLabel).OnClick(func() {
					s.navClosed = !s.navClosed
				})
			})

			// Primary global destinations.
			ui.Column(c).FillWidth().Shrink(0).Padding(theme.SpaceMicro, 0).Gap(theme.SpaceMicro).AlignItems(ui.Center).Children(func() {
				s.renderRailNavButton(c, railIDWorkspace, wbText(locale, "主页", "Home"), icons.Home(), reduced, func() {
					s.activeRailID = railIDWorkspace
					if s.navClosed {
						s.navClosed = false
					}
				})
				s.renderRailNavButton(c, railIDTasks, wbText(locale, "任务", "Tasks"), icons.ListChecks(), reduced, func() {
					s.activeRailID = railIDTasks
				})
				s.renderRailNavButton(c, railIDAutomations, wbText(locale, "自动化", "Automations"), icons.Clock(), reduced, func() {
					s.activeRailID = railIDAutomations
				})
				s.renderRailNavButton(c, railIDExtensions, wbText(locale, "扩展", "Extensions"), icons.Blocks(), reduced, func() {
					s.activeRailID = railIDExtensions
				})
			})

			// Lower flexible region: live subscription quota pools anchored toward the bottom.
			ui.Box(c).FillWidth().Grow(1).MinHeight(80).Children(func() {
				c.Key("wb-rail-quotapool")
				quotapool.Rail(c, &s.quotaRail, pools, quotapool.RailOptions{
					Width:        shellRailWidth,
					PoolSize:     railQuotaPoolSize,
					Variant:      quotapool.VariantSubmergedLogo,
					AlignBottom:  true,
					ReduceMotion: reduced,
					DisplayMode:  s.quotaDisplayMode,
					OnDisplayModeChange: func(mode quotapool.DisplayMode) {
						s.quotaDisplayMode = mode
					},
					OnRefresh: func(pool quotapool.Pool) {
						s.quotaRefresh.start(pool.ID, c.Now())
					},
				})
			})

			// Usage dashboard entry grouped directly beneath the live quota pools, above the settings divider.
			ui.Box(c).FillWidth().Shrink(0).Padding(0, 0, theme.SpaceTight, 0).Center().Children(func() {
				s.renderRailNavButton(c, railIDUsage, wbText(locale, "用量", "Usage"), icons.Gauge(), reduced, func() {
					s.activeRailID = railIDUsage
				})
			})

			// Bottom utility anchor aligned horizontally with the sidebar archived footer band.
			hairline := theme.TokensOf(c).Mode != theme.AppearanceLight
			ui.Column(c).FillWidth().Shrink(0).Children(func() {
				divider.Divider(c, divider.Options{Hairline: hairline, Decorative: true})
				ui.Box(c).FillWidth().Height(shellFooterHeight).Shrink(0).Center().Children(func() {
					s.renderRailNavButton(c, railIDSettings, wbText(locale, "设置", "Settings"), icons.Settings(), reduced, func() {
						s.activeRailID = railIDSettings
					})
				})
			})
		})
}

func (s *State) renderRailNavButton(c *ui.Context, id, label string, icon *ui.SVG, reduced bool, onClick func()) {
	c.Key("wb-rail-" + id)
	button.IconButton(c, label, icon, button.Style{
		Variant:      button.Quiet,
		Size:         button.Medium,
		Selected:     s.activeRailID == id,
		ReduceMotion: reduced,
	}).Tooltip(label).OnClick(onClick)
}
