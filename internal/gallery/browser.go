package gallery

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

type browserState struct {
	UsageExpanded             bool
	Expanded                  map[string]bool
	CatalogScroll, InfoScroll ui.ScrollState
	InfoOpen                  bool
	NavigationOpen            bool
	PreviewCount              int
	PreviewDraft              string
	PreviewChecked            bool
	PreviewSegment            int
	Images                    map[int]ui.ImageSource
	ImageDark                 bool
	History                   []string
	HistoryAt                 int
	Navigate                  func(string, bool)
	Go                        func(int)
}

// BrowserLocation is a stable fragment; page indices retain their CLI meaning.
func (s *State) BrowserLocation() string {
	v := url.Values{}
	if s.Query != "" {
		v.Set("q", s.Query)
	}
	if s.Category != "" && s.Category != "全部分类" && s.Category != "全部组件" {
		v.Set("group", s.Category)
	}
	path := "components"
	if s.Mode == "" {
		path += "/" + strconv.Itoa(s.Page)
	}
	if len(v) > 0 {
		path += "?" + v.Encode()
	}
	return "#" + path
}

// RestoreBrowserLocation applies browser history without publishing a new entry.
func (s *State) RestoreBrowserLocation(fragment string) {
	u, err := url.Parse(strings.TrimPrefix(fragment, "#"))
	if err != nil {
		return
	}
	page := -1
	if n, found := strings.CutPrefix(u.Path, "components/"); found {
		parsed, err := strconv.Atoi(n)
		if err != nil {
			entry, ok := LookupCatalogID(n)
			if !ok {
				return
			}
			parsed = entry.Index
		}
		if parsed < 0 || parsed >= PageCount() {
			return
		}
		page = parsed
	} else if u.Path == "" {
		page = 1
	} else if u.Path != "components" {
		return
	}
	s.Mode = "catalog"
	if page >= 0 {
		if page != s.Page {
			s.Browser.InfoScroll.Y = 0
			s.Browser.UsageExpanded = false
		}
		s.Mode = ""
		s.Page = page
	}
	s.Query = u.Query().Get("q")
	s.Category = ""
	for _, group := range browserGroups {
		if u.Query().Get("group") == group {
			s.Category = group
		}
	}
	if page >= 0 {
		s.expandGroup(browserGroup(page))
	}
	s.Browser.InfoOpen = false
	s.Browser.NavigationOpen = false
}

// ConfigureBrowserNavigation connects only the showcase route to the platform.
func (s *State) ConfigureBrowserNavigation(navigate func(string, bool), goHistory func(int)) {
	s.Browser.Navigate = navigate
	s.Browser.Go = goHistory
}

func (s *State) expandGroup(group string) {
	if s.Browser.Expanded == nil {
		s.Browser.Expanded = map[string]bool{browserGroups[0]: true}
	}
	s.Browser.Expanded[group] = true
}

func (s *State) browserNavigate(page int, group string) {
	s.browserRemember(true)
	s.Mode = "catalog"
	if page >= 0 {
		if page != s.Page {
			s.Browser.InfoScroll.Y = 0
			s.Browser.UsageExpanded = false
		}
		s.Page = page
		s.Mode = ""
		s.expandGroup(browserGroup(page))
	}
	if group != "~" {
		s.Category = group
		s.Browser.CatalogScroll.Y = 0
	}
	s.Browser.InfoOpen = false
	s.Browser.NavigationOpen = false
	s.browserRemember(false)
}

func (s *State) browserRemember(replace bool) {
	b := &s.Browser
	loc := s.BrowserLocation()
	if len(b.History) == 0 {
		b.History = []string{loc}
		b.HistoryAt = 0
	} else if replace {
		b.History[b.HistoryAt] = loc
	} else if b.History[b.HistoryAt] != loc {
		b.History = append(b.History[:b.HistoryAt+1], loc)
		b.HistoryAt++
	}
	if b.Navigate != nil {
		b.Navigate(loc, replace)
	}
}

// BrowserBack and BrowserForward use the platform's history when connected.
func (s *State) BrowserBack()    { s.browserGo(-1) }
func (s *State) BrowserForward() { s.browserGo(1) }
func (s *State) browserGo(delta int) {
	b := &s.Browser
	if b.Go != nil {
		b.Go(delta)
		return
	}
	i := b.HistoryAt + delta
	if i < 0 || i >= len(b.History) {
		return
	}
	b.HistoryAt = i
	s.RestoreBrowserLocation(b.History[i])
}

func (s *State) browserView(c *ui.Context) {
	w, h := c.Size()
	// Keep navigation, the bounded example and its context adjacent. Spare
	// monitor width belongs outside their shared workspace, not between them.
	workspaceWidth := min(w, 216+exampleMeasure+48+288)
	narrow := w < 900
	wide := w >= 1200
	b := &s.Browser
	if b.Expanded == nil {
		b.Expanded = map[string]bool{browserGroups[0]: true}
	}
	if s.Category == "全部分类" {
		s.Category = ""
	}
	toolbarHeight := float32(56)
	if !narrow {
		b.NavigationOpen = false
	}
	if len(b.History) == 0 {
		b.History = []string{s.BrowserLocation()}
	}
	ui.Column(c).Fill().AlignItems(ui.Center).Background(c.Theme().Background).Children(func() {
		ui.Column(c).FillWidth().Height(toolbarHeight).AlignItems(ui.Center).Justify(ui.Center).BorderWidth(0, 0, 1, 0).BorderColor(c.Theme().Border.Alpha(.5)).Children(func() {
			ui.Row(c).Width(workspaceWidth).Height(36).Padding(0, 24).Gap(12).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "mila-ui").FontSize(18).FontWeight(600).TextColor(mila.Colors(s.Dark).Brand)
				if narrow {
					action(c, "browser-home", "组件目录", mila.ButtonStyle{Variant: mila.Quiet, Size: mila.Small}, func() { b.NavigationOpen = true })
				} else {
					action(c, "browser-home", "组件库", mila.ButtonStyle{Variant: mila.Quiet}, func() { s.browserNavigate(-1, "~") })
				}
				if !narrow {
					s.browserSearch(c)
				}
				ui.Box(c).Grow(1)
				if !narrow && s.PreviewVersion != "" {
					ui.Text(c, strings.Replace(s.PreviewVersion, "build-", "build ", 1)).FontSize(12).TextColor(c.Theme().TextMuted)
				}
				theme := "深色"
				if s.Dark {
					theme = "浅色"
				}
				action(c, "showcase-theme", theme, mila.ButtonStyle{Variant: mila.Quiet, Size: mila.Small}, func() {
					s.SettingsAppearance.Adopted = false
					mode := mila.AppearanceDark
					if s.Dark {
						mode = mila.AppearanceLight
					}
					s.AdoptAppearance(mila.NewAppearance(mila.AppearanceOptions{Mode: mode}))
				})
			})
		})
		ui.Row(c).Width(workspaceWidth).Height(max(float32(0), h-toolbarHeight)).AlignItems(ui.Stretch).Children(func() {
			if !narrow {
				s.browserNavigation(c)
			}
			available := workspaceWidth
			if !narrow {
				available -= 216
			}
			if s.Mode == "" && wide {
				available -= 288
			}
			ui.Column(c).Width(available).MinWidth(0).MinHeight(0).Children(func() {
				if narrow && s.Mode == "catalog" {
					s.browserCategoryControl(c)
				}
				c.Key("browser-catalog")
				ui.Scroll(c).Hidden(s.Mode != "catalog").TrackScroll(&b.CatalogScroll).FillWidth().Grow(1).MinHeight(0).Padding(24).Gap(24).Children(func() { s.browserCatalog(c, available-48) })
				c.Key("browser-detail")
				ui.Column(c).Hidden(s.Mode != "").FillWidth().Grow(1).MinHeight(0).Children(func() {
					ui.Row(c).FillWidth().Height(44).Shrink(0).Padding(0, 24).Gap(12).AlignItems(ui.Center).Children(func() {
						action(c, "browser-return", "返回目录", mila.ButtonStyle{Variant: mila.Quiet, Size: mila.Small}, func() { s.browserNavigate(-1, "~") })
						ui.Box(c).Grow(1)
						if !wide {
							action(c, "browser-info-open", "组件用法", mila.ButtonStyle{Size: mila.Small}, func() { b.InfoOpen = true })
						}
					})
					s.componentBody(c, componentViewportWidth(s.Page, available, 24), 24, available < 720)
				})
			})
			if s.Mode == "" && wide {
				c.Key("browser-info")
				ui.Scroll(c).Width(288).HeightPercent(100).Padding(24, 20).Gap(18).TrackScroll(&b.InfoScroll).BorderWidth(0, 0, 0, 1).BorderColor(c.Theme().Border.Alpha(.5)).Children(func() { s.browserInfo(c) })
			}
		})
		if narrow {
			c.Key("browser-navigation-surface")
			mila.Surface(c, &b.NavigationOpen, mila.SurfaceOptions{Label: "组件目录", Drawer: true, Appearance: s.Appearance}, func() {
				mila.PanelHeader(c, mila.PanelHeaderOptions{Title: "组件目录", Narrow: true, Close: func() { b.NavigationOpen = false }})
			}, func() {
				s.browserSearch(c)
				s.browserNavigationItems(c)
			}, nil, &s.NavScroll)
		}
		if !wide {
			c.Key("browser-info-surface")
			mila.Surface(c, &b.InfoOpen, mila.SurfaceOptions{Label: "当前组件用法", Drawer: true, Appearance: s.Appearance}, func() {
				mila.PanelHeader(c, mila.PanelHeaderOptions{Title: "组件用法", Narrow: narrow, Close: func() { b.InfoOpen = false }})
			}, func() { s.browserInfo(c) }, nil, &b.InfoScroll)
		}
	})
}

func (s *State) browserSearch(c *ui.Context) {
	c.Key("catalog-search")
	mila.StyleInput(c, ui.TextInput(c, &s.Query)).Label("搜索名称或用途").Placeholder("搜索组件或用途…").Grow(1).MinWidth(0).MaxWidth(420).OnChange(func() {
		s.Mode = "catalog"
		s.Browser.CatalogScroll.Y = 0
		s.browserRemember(true)
	})
}

func (s *State) browserCategoryControl(c *ui.Context) {
	ui.Row(c).FillWidth().Padding(8, 24).Gap(8).AlignItems(ui.Center).Children(func() {
		categories := append([]string{"全部组件"}, browserGroups...)
		label := s.Category
		if label == "" {
			label = "全部组件"
		}
		c.Key("browser-category")
		ui.Select(c, &label, categories).Label("按用途分类").Grow(1).MinWidth(0).OnChange(func() {
			group := label
			if group == "全部组件" {
				group = ""
			}
			s.browserNavigate(-1, group)
		})
	})
}

func (s *State) browserNavigation(c *ui.Context) {
	ui.Scroll(c).Width(216).HeightPercent(100).TrackScroll(&s.NavScroll).Padding(20, 12).Gap(16).BorderWidth(0, 1, 0, 0).BorderColor(c.Theme().Border.Alpha(.5)).Children(func() {
		s.browserNavigationItems(c)
	})
}

// Both presentations use the same grouped index and original selection.
func (s *State) browserNavigationItems(c *ui.Context) {
	s.browserNavButton(c, "browser-all", fmt.Sprintf("全部组件  %d", PageCount()), s.Mode == "catalog" && s.Category == "", func() { s.browserNavigate(-1, "") })
	ui.Text(c, "按用途浏览").FontSize(12).TextColor(c.Theme().TextMuted).Padding(0, 12)
	for gi, group := range browserGroups {
		entries := browserMatches(s.Query, group)
		c.Key(group)
		ui.Column(c).FillWidth().Gap(4).Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
				arrow := "›"
				if s.Browser.Expanded[group] {
					arrow = "⌄"
				}
				action(c, fmt.Sprintf("expand-%d", gi), arrow, mila.ButtonStyle{Variant: mila.Quiet, Size: mila.Small}, func() { s.Browser.Expanded[group] = !s.Browser.Expanded[group] })
				c.Key("group-filter")
				variant := mila.Quiet
				if s.Mode == "catalog" && s.Category == group {
					variant = mila.Primary
				}
				mila.StyleButton(c, ui.Button(c, group), mila.ButtonStyle{Variant: variant, Size: mila.Small}).Grow(1).Justify(ui.Start).Selected(s.Mode == "catalog" && s.Category == group).OnClick(func() { s.expandGroup(group); s.browserNavigate(-1, group) })
				ui.Text(c, strconv.Itoa(len(entries))).FontSize(12).TextColor(c.Theme().TextMuted)
			})
			if s.Browser.Expanded[group] || s.Query != "" {
				ui.Column(c).FillWidth().Padding(0, 0, 0, 24).Gap(2).Children(func() {
					for _, e := range entries {
						s.browserNavButton(c, fmt.Sprintf("nav%d", e.Index), browserName(e), s.Mode == "" && s.Page == e.Index, func() { s.browserNavigate(e.Index, "~") })
					}
				})
			}
		})
	}
}

func (s *State) browserNavButton(c *ui.Context, key, label string, selected bool, click func()) {
	c.Key(key)
	variant := mila.Quiet
	button := mila.StyleButton(c, ui.Button(c, label), mila.ButtonStyle{Variant: variant, Size: mila.Small}).FillWidth().Justify(ui.Start).OnClick(click)
	if selected {
		button.Background(c.Theme().Accent.Alpha(.1)).TextColor(c.Theme().Accent).Selected(true)
	}
}

func (s *State) browserCatalog(c *ui.Context, width float32) {
	matches := browserMatches(s.Query, s.Category)
	title := s.Category
	if title == "" {
		title = "组件"
	}
	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(12).Children(func() {
		ui.Text(c, title).FontSize(28).FontWeight(600)
		ui.Text(c, fmt.Sprintf("%d 个示例", len(matches))).FontSize(12).TextColor(c.Theme().TextMuted)
	})
	if s.Query != "" || s.Category != "" {
		ui.Row(c).FillWidth().Gap(8).Wrap().AlignItems(ui.Center).Children(func() {
			if s.Query != "" {
				ui.Text(c, "搜索「"+s.Query+"」").FontSize(14).TextColor(mila.Colors(s.Dark).Secondary)
			}
			action(c, "browser-reset", "清除筛选", mila.ButtonStyle{Variant: mila.Quiet, Size: mila.Small}, func() { s.Query = ""; s.browserNavigate(-1, "") })
		})
	}
	if len(matches) == 0 {
		ui.Text(c, "没有找到相关组件").FontSize(18)
		ui.Text(c, "换一个用途词，或清除筛选查看全部组件。").FontSize(14).TextColor(c.Theme().TextMuted)
		return
	}
	columns := max(1, int((width+16)/316))
	cardWidth := (width - float32(columns-1)*16) / float32(columns)
	for _, group := range browserGroups {
		var entries []CatalogEntry
		for _, e := range matches {
			if e.Category == group {
				entries = append(entries, e)
			}
		}
		if len(entries) == 0 {
			continue
		}
		c.Key(group)
		ui.Column(c).FillWidth().Gap(14).Children(func() {
			ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
				ui.Text(c, group).FontSize(18).FontWeight(600)
				ui.Text(c, strconv.Itoa(len(entries))).FontSize(12).TextColor(c.Theme().TextMuted)
			})
			ui.Row(c).FillWidth().Wrap().Gap(16).AlignItems(ui.Start).Children(func() {
				for _, e := range entries {
					c.Key(e.Index)
					ui.Column(c).Width(cardWidth).Gap(10).Children(func() {
						ui.Column(c).FillWidth().Height(184).Clip().Radius(mila.RadiusPanel).Border(1, c.Theme().Border.Alpha(.45)).Background(mila.Colors(s.Dark).Inset).Padding(16).Center().Children(func() { s.browserPreview(c, e) })
						ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
							c.Key("open")
							mila.StyleButton(c, ui.Button(c, browserName(e)), mila.ButtonStyle{Variant: mila.Quiet, Size: mila.Small}).Grow(1).MinWidth(0).Justify(ui.Start).Padding(0).OnClick(func() { s.browserNavigate(e.Index, "~") })
							label := "试用 ↗"
							if !liveBrowserPreview(e.Index) {
								label = "打开示例 ↗"
							}
							action(c, "example", label, mila.ButtonStyle{Variant: mila.Quiet, Size: mila.Small}, func() { s.browserNavigate(e.Index, "~") })
						})
						ui.Text(c, e.Purpose).FontSize(12).TextColor(mila.Colors(s.Dark).Secondary).MinHeight(34)
						if !liveBrowserPreview(e.Index) {
							ui.Text(c, "静态节选 · 打开后可操作").FontSize(12).TextColor(c.Theme().TextMuted)
						}
					})
				}
			})
		})
	}
}

func (s *State) browserInfo(c *ui.Context) {
	e := browserEntry(s.Page)
	ui.Text(c, "当前组件").FontSize(12).TextColor(c.Theme().TextMuted)
	ui.Text(c, browserName(e)).FontSize(18).FontWeight(600)
	ui.Text(c, e.Purpose).FontSize(14).TextColor(mila.Colors(s.Dark).Secondary)
	ui.Text(c, e.Category).FontSize(12).TextColor(c.Theme().Accent)
	ui.Text(c, "示例与状态").FontSize(14).FontWeight(600)
	ui.Text(c, "在示例中尝试已有变体、键盘操作和反馈。示例数据为本地合成数据。").FontSize(12).TextColor(mila.Colors(s.Dark).Secondary)
	ui.Text(c, "用法节选").FontSize(14).FontWeight(600)
	snippet := browserUsage[e.Doc]
	if snippet != "" {
		lines := strings.Split(snippet, "\n")
		excerpt := snippet
		if len(lines) > 10 {
			excerpt = strings.Join(lines[:10], "\n") + "\n// … 完整用法见下方"
		}
		showCode := func(value string) {
			ui.ScrollBoth(c).FillWidth().MaxHeight(280).Padding(12).Background(mila.Colors(s.Dark).Inset).Radius(c.Theme().Radius).Children(func() { ui.Text(c, value).Font("monospace").FontSize(12).Selectable() })
		}
		showCode(excerpt)
		if len(lines) > 10 {
			ui.Collapsible(c, "展开完整用法", &s.Browser.UsageExpanded, func() { showCode(snippet) })
		}
	} else {
		ui.Text(c, "完整类型与接线示例见下方文档。").FontSize(12)
	}
	service := c.Services()
	action(c, "browser-doc", "打开完整文档 ↗", mila.ButtonStyle{Variant: mila.Quiet, Size: mila.Small}, func() { service.OpenURL("https://github.com/mira-lake/mila-ui/blob/main/" + e.Doc) })
}
