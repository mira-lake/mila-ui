package workbench

import (
	"slices"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/quotapool"
	"github.com/mira-lake/mila-ui/ui/sidebar"
)

const (
	railIDWorkspace   = "workspace"
	railIDTasks       = "tasks"
	railIDAutomations = "automations"
	railIDExtensions  = "extensions"
	railIDUsage       = "usage"
	railIDSettings    = "settings"

	railQuotaPoolSize   float32 = 28
	quotaRefreshElapsed         = 650 * time.Millisecond
)

type quotaRequest struct{ cancel func() }

type quotaRefreshState struct {
	inFlight  map[string]*quotaRequest
	syncedIDs map[string]bool
	changed   *ui.Signal[struct{}]
}

// Each pool owns its deadline. Browsing another pool leaves earlier requests
// running, while refreshing the same pool replaces its previous deadline.
func (r *quotaRefreshState) start(id string) {
	if id == "" {
		return
	}
	if r.inFlight == nil {
		r.inFlight = make(map[string]*quotaRequest)
	}
	if prev := r.inFlight[id]; prev != nil {
		prev.cancel()
	}
	req := &quotaRequest{}
	r.inFlight[id] = req
	req.cancel = ui.Current().After(quotaRefreshElapsed, func() {
		if r.inFlight[id] != req {
			return
		}
		delete(r.inFlight, id)
		if r.syncedIDs == nil {
			r.syncedIDs = make(map[string]bool)
		}
		r.syncedIDs[id] = true
		r.changed.Notify()
	})
	r.changed.Notify()
}

func (r *quotaRefreshState) cancelPending() {
	for _, req := range r.inFlight {
		req.cancel()
	}
	clear(r.inFlight)
}

func (r *quotaRefreshState) reset() {
	r.cancelPending()
	clear(r.syncedIDs)
}

func (r *quotaRefreshState) bind(locale string, pools []quotapool.Pool) func() []quotapool.Pool {
	r.changed = ui.NewSignal(struct{}{})
	ui.OnCleanup(r.cancelPending)
	updated := wbText(locale, "刚刚刷新", "Updated just now")
	return func() []quotapool.Pool {
		r.changed.Get()
		out := slices.Clone(pools)
		for i := range out {
			id := out[i].ID
			if r.inFlight[id] != nil {
				out[i].Refreshing = true
			} else if r.syncedIDs[id] {
				out[i].Updated = updated
			}
		}
		return out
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
			Updated:      wbText(locale, "2m 前", "2m ago"),
			Icon:         brands.OpenAI(),
			Primary:      74,
			HasSecondary: true,
			Secondary:    62,
			Active:       true,
			Groups: []quotapool.Group{{
				ID: "codex-std",
				Windows: []quotapool.Window{
					{ID: "5h", Label: wbText(locale, "5h 窗口", "5h window"), Remaining: 74, Elapsed: floatPtr(32), Meta: wbText(locale, "3h 后重置", "Resets in 3h")},
					{ID: "7d", Label: wbText(locale, "7d 周期", "7d cycle"), Remaining: 62, Elapsed: floatPtr(41), Meta: wbText(locale, "周日重置", "Resets Sun")},
				},
			}},
		},
		{
			ID:           "claude",
			Label:        "Claude",
			Account:      "Max",
			Updated:      wbText(locale, "4m 前", "4m ago"),
			Icon:         brands.Claude(),
			Primary:      22,
			HasSecondary: true,
			Secondary:    54,
			Groups: []quotapool.Group{{
				ID: "claude-std",
				Windows: []quotapool.Window{
					{ID: "5h", Label: wbText(locale, "5h 窗口", "5h window"), Remaining: 22, Elapsed: floatPtr(68), Meta: wbText(locale, "1.5h 后重置", "Resets in 1.5h")},
					{ID: "7d", Label: wbText(locale, "7d 周期", "7d cycle"), Remaining: 54, Elapsed: floatPtr(50), Meta: wbText(locale, "周三重置", "Resets Wed")},
				},
			}},
		},
		{
			ID:           "gemini",
			Label:        "Gemini",
			Account:      "Ultra",
			Updated:      wbText(locale, "5m 前", "5m ago"),
			Icon:         brands.Gemini(),
			Primary:      88,
			HasSecondary: true,
			Secondary:    81,
			Groups: []quotapool.Group{{
				ID: "gemini-std",
				Windows: []quotapool.Window{
					{ID: "5h", Label: wbText(locale, "5h 窗口", "5h window"), Remaining: 88, Elapsed: floatPtr(18), Meta: wbText(locale, "4h 后重置", "Resets in 4h")},
					{ID: "7d", Label: wbText(locale, "7d 周期", "7d cycle"), Remaining: 81, Elapsed: floatPtr(28), Meta: wbText(locale, "周一重置", "Resets Mon")},
				},
			}},
		},
	}
}

func (s *State) renderNavRail(locale string, chrome ChromeStyle, bg style.Color, reduced bool) {
	var topHeader func()
	if chrome == ChromeWeb {
		topHeader = func() {
			s.renderSidebarToggleButton(locale, button.Small, reduced)
		}
	}

	item := func(id, label string, icon *ui.SVG) sidebar.NavRailItem {
		return sidebar.NavRailItem{ID: id, Label: label, Icon: icon, OnClick: func() {
			if s.closed {
				return
			}
			switch id {
			case railIDWorkspace:
				s.returnToWorkspaceHome()
			case railIDSettings:
				s.openSettings()
			default:
				s.activeRailID = id
			}
			s.workspaceChanged()
		}}
	}
	items := []sidebar.NavRailItem{
		item(railIDWorkspace, wbText(locale, "主页", "Home"), icons.Home()),
		item(railIDTasks, wbText(locale, "任务", "Tasks"), icons.ListChecks()),
		item(railIDAutomations, wbText(locale, "自动化", "Automations"), icons.Clock()),
		item(railIDExtensions, wbText(locale, "扩展", "Extensions"), icons.Blocks()),
	}
	active := ui.NewMemo(func() string {
		s.observeWorkspace()
		return s.activeRailID
	})
	wbWithReduced(reduced, func() {
		sidebar.NavRail(items, sidebar.NavRailOptions{
			ActiveID:     active.Get,
			Width:        shellRailWidth,
			HeaderHeight: shellHeaderHeight,
			FooterHeight: shellFooterHeight,
			TopHeader:    topHeader,
			Middle: func() {
				ui.Box().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(80)).Children(func() {
					mode := ui.NewSignal(uint8(s.quotaDisplayMode))
					pools := s.quotaRefresh.bind(locale, s.quotaPools)
					quotapool.Rail(&s.quotaRail, pools, quotapool.RailOptions{
						Width:           shellRailWidth,
						PoolSize:        railQuotaPoolSize,
						Variant:         quotapool.VariantSubmergedLogo,
						AlignBottom:     true,
						ReduceMotion:    reduced,
						DisplayModeFunc: func() quotapool.DisplayMode { return quotapool.DisplayMode(mode.Get()) },
						OnDisplayModeChange: func(next quotapool.DisplayMode) {
							s.quotaDisplayMode = next
							mode.Set(uint8(next))
						},
						OnRefresh: func(pool quotapool.Pool) {
							if !s.closed {
								s.quotaRefresh.start(pool.ID)
							}
						},
					}).Key("wb-rail-quotapool")
				})
			},
			LowerItems: func() []sidebar.NavRailItem {
				return []sidebar.NavRailItem{
					item(railIDUsage, wbText(locale, "用量", "Usage"), icons.Gauge()),
				}
			},
			FooterItems: func() []sidebar.NavRailItem {
				return []sidebar.NavRailItem{
					item(railIDSettings, wbText(locale, "设置", "Settings"), icons.Settings()),
				}
			},
		}).Label(wbText(locale, "导航轨", "Navigation Rail")).Key("wb-nav-rail").Style(navSurface(bg))
	}, style.Height(style.Fill), style.MinHeight(0), style.NoShrink(true))
}
