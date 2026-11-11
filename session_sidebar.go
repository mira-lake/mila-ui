package mila

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/icons"
)

// SessionTone identifies the semantic status indicator shown on a session row.
type SessionTone string

const (
	SessionIdle         SessionTone = "idle"
	SessionRunning      SessionTone = "running"
	SessionWaiting      SessionTone = "waiting"
	SessionInterrupting SessionTone = "interrupting"
	SessionAgents       SessionTone = "agents"
	SessionUnread       SessionTone = "unread"
	SessionOffline      SessionTone = "offline"
	SessionError        SessionTone = "error"
	SessionUnknown      SessionTone = "unknown"
)

// SessionScope filters visible conversations inside SessionSidebar.
type SessionScope string

const (
	ScopeAll    SessionScope = "all"
	ScopeActive SessionScope = "active"
	ScopeUnread SessionScope = "unread"
)

// SessionItem is caller-owned metadata for one conversation row in SessionSidebar.
// Non-empty Children form an expandable nested sub-session branch.
type SessionItem struct {
	ID         string
	Title      string
	Emoji      string
	Icon       *ui.SVG
	Tone       SessionTone
	StatusText string
	Unread     bool
	Disabled   bool
	Expanded   bool
	Children   []SessionItem
}

// SessionProject is caller-owned metadata for one project section in SessionSidebar.
// Disclosure and "show all" overflow state live on Expanded and ShowAll so caller
// slices retain presentation across rebuilds.
type SessionProject struct {
	ID         string
	Name       string
	Directory  string
	TotalCount int
	Expanded   bool
	ShowAll    bool
	Unassigned bool
	Disabled   bool
	Sessions   []SessionItem
}

// SessionSidebarOptions configures a Workbench project and session navigation rail.
// Action menus attach through Trailing / ProjectTrailing (for example ObjectMenu
// with ContextOnly: true) so rows stay clean without inline overflow triggers.
type SessionSidebarOptions struct {
	Label               string
	SelectedID          string
	Disabled            bool
	VisibleLimit        int
	BrandImage          ui.ImageSource
	BrandIcon           *ui.SVG
	BrandTitle          string
	BrandSubtitle       string
	HomeLabel           string
	ToggleSidebarLabel  string
	Scope               *SessionScope
	ScopeAllLabel       string
	ScopeActiveLabel    string
	ScopeUnreadLabel    string
	NewSessionLabel     string
	SearchOpen          *bool
	SearchQuery         *string
	SearchPlaceholder   string
	ClearSearchLabel    string
	ProjectsHeading     string
	ProjectLibraryLabel string
	AddProjectLabel     string
	NewInProjectLabel   string
	AllSessionsLabel    string
	EmptyProjectText    string
	CreateHereLabel     string
	EmptyFilterText     string
	ResetFilterLabel    string
	ArchiveLabel        string
	ArchiveCount        int
	ProfileInitial      string
	ProfileName         string
	ProfileMachine      string
	ProfileLabel        string
	UsageLabel          string
	SearchLabel         string
	Scroll              *ui.ScrollState

	OnHome           func()
	OnToggleSidebar  func()
	OnScopeChange    func(SessionScope)
	OnNewSession     func()
	OnProjectLibrary func()
	OnAddProject     func()
	OnNewInProject   func(projectID string)
	OnShowAll        func(projectID string)
	OnSelect         func(sessionID string)
	OnArchive        func()
	OnProfile        func()
	OnUsage          func()
	OnSearch         func()
	Trailing         func(c *ui.Context, sessionID string, row ui.Element)
	ProjectTrailing  func(c *ui.Context, projectID string, row ui.Element)
}

type sessionSidebarPalette struct {
	bg, selectedBg, hoverBg, scopeBg ui.Color
	clay, clayText                   ui.Color
	fg, secondary, muted, faint      ui.Color
	avatarBg, avatarFg               ui.Color
	running, waiting, agents, unread ui.Color
	danger                           ui.Color
}

func sessionPalette(t *ui.Theme) sessionSidebarPalette {
	if t.Dark {
		bg := ui.Hex("#151514")
		if t.Background == ui.Hex("#000000") {
			bg = ui.Hex("#080808")
		}
		return sessionSidebarPalette{
			bg:         bg,
			selectedBg: ui.Hex("#30302e"),
			hoverBg:    ui.Hex("#ffffff").Alpha(.055),
			scopeBg:    ui.Hex("#30302e"),
			clay:       ui.Hex("#d97757"),
			clayText:   ui.Hex("#d97757"),
			fg:         ui.Hex("#e8e6e0"),
			secondary:  ui.Hex("#c2bfb6"),
			muted:      ui.Hex("#a6a49b"),
			faint:      ui.Hex("#929087"),
			avatarBg:   ui.Hex("#987f65").Alpha(.18),
			avatarFg:   ui.Hex("#c6ac93"),
			running:    ui.Hex("#75a9dd"),
			waiting:    ui.Hex("#d6aa62"),
			agents:     ui.Hex("#ae93de"),
			unread:     ui.Hex("#79bc92"),
			danger:     ui.Hex("#e78d8b"),
		}
	}
	return sessionSidebarPalette{
		bg:         ui.Hex("#f3f2ef"),
		selectedBg: ui.Hex("#eae9e4"),
		hoverBg:    ui.Hex("#292825").Alpha(.045),
		scopeBg:    ui.Hex("#e5e4df"),
		clay:       ui.Hex("#d97757"),
		clayText:   ui.Hex("#b8593b"),
		fg:         ui.Hex("#292825"),
		secondary:  ui.Hex("#4f4d46"),
		muted:      ui.Hex("#78756c"),
		faint:      ui.Hex("#96938a"),
		avatarBg:   ui.Hex("#987f65").Alpha(.16),
		avatarFg:   ui.Hex("#8a6849"),
		running:    ui.Hex("#327bb4"),
		waiting:    ui.Hex("#a97221"),
		agents:     ui.Hex("#8561bb"),
		unread:     ui.Hex("#377d53"),
		danger:     ui.Hex("#b73f3a"),
	}
}

func sessionMatchesFilter(item SessionItem, scope SessionScope, query string) bool {
	if query != "" && !strings.Contains(strings.ToLower(item.Title), query) {
		for i := range item.Children {
			if sessionMatchesFilter(item.Children[i], scope, query) {
				return true
			}
		}
		return false
	}
	switch scope {
	case ScopeActive:
		switch item.Tone {
		case SessionRunning, SessionWaiting, SessionInterrupting, SessionAgents:
			return true
		}
		for i := range item.Children {
			if sessionMatchesFilter(item.Children[i], scope, query) {
				return true
			}
		}
		return false
	case ScopeUnread:
		if item.Unread || item.Tone == SessionUnread {
			return true
		}
		for i := range item.Children {
			if sessionMatchesFilter(item.Children[i], scope, query) {
				return true
			}
		}
		return false
	default:
		return true
	}
}

func sessionSubtreeContains(items []SessionItem, target string) bool {
	if target == "" {
		return false
	}
	for i := range items {
		if items[i].ID == target || sessionSubtreeContains(items[i].Children, target) {
			return true
		}
	}
	return false
}

func countProjectSessions(items []SessionItem) int {
	n := len(items)
	for i := range items {
		n += countProjectSessions(items[i].Children)
	}
	return n
}

func focusStroke(el ui.Element, focus ui.Color, radius float32) {
	if el.FocusVisible() {
		el.DrawOver(func(p *ui.Painter, r ui.Rect) { p.Stroke(r, focus, radius, 1.5) })
	}
}

func sessionIconButton(c *ui.Context, pal sessionSidebarPalette, icon *ui.SVG, iconSize, w, h float32, label string, active bool, onClick func()) ui.Element {
	btn := ui.Row(c).Size(w, h).Shrink(0).Radius(6).AlignItems(ui.Center).Justify(ui.Center).
		Focusable().Role(ui.RoleButton).Label(label).Tooltip(label)
	fg := pal.muted
	if active {
		fg = pal.clay
		btn.Background(pal.clay.Alpha(.12))
	} else if btn.Hovered() || btn.FocusVisible() {
		fg = pal.fg
		btn.Background(pal.hoverBg)
	}
	focusStroke(btn, c.Theme().Focus, 6)
	if onClick != nil {
		btn.OnClick(onClick)
	}
	btn.Children(func() {
		ui.Icon(c, icon).Size(iconSize, iconSize).TextColor(fg).AccessHidden(true)
	})
	return btn
}

func renderSessionStatusDot(c *ui.Context, pal sessionSidebarPalette, tone SessionTone, unread bool) {
	effective := tone
	if effective == "" || effective == SessionIdle {
		if unread {
			effective = SessionUnread
		} else {
			effective = SessionIdle
		}
	}
	ui.Row(c).Size(12, 14).Shrink(0).AlignItems(ui.Center).Justify(ui.Center).AccessHidden(true).Children(func() {
		dot := ui.Box(c).Size(7, 7).Radius(4)
		switch effective {
		case SessionRunning:
			dot.Background(pal.running)
		case SessionWaiting, SessionInterrupting:
			dot.Background(pal.waiting)
		case SessionAgents:
			dot.Background(pal.agents)
		case SessionUnread:
			dot.Background(pal.unread)
		case SessionError:
			dot.Background(pal.danger)
		case SessionOffline:
			dot.Background(ui.Transparent).BorderWidth(1).BorderColor(pal.muted)
		case SessionUnknown:
			dot.Background(ui.Transparent).BorderWidth(1).BorderColor(pal.faint)
		default:
			dot.Background(pal.muted.Alpha(.48))
		}
	})
}

func defaultStr(v, fallback string) string {
	if v != "" {
		return v
	}
	return fallback
}

// SessionSidebar builds the Mila Workbench v0.2 project and session navigation rail.
// Set the returned element's width and height (or grow it inside an application shell).
func SessionSidebar(c *ui.Context, projects []SessionProject, o SessionSidebarOptions) ui.Element {
	t := c.Theme()
	pal := sessionPalette(t)

	limit := o.VisibleLimit
	if limit <= 0 {
		limit = 5
	}
	brandTitle := defaultStr(o.BrandTitle, "mila")
	brandSubtitle := o.BrandSubtitle
	if o.BrandTitle == "" && brandSubtitle == "" {
		brandSubtitle = "workbench"
	}
	homeLabel := defaultStr(o.HomeLabel, brandTitle+" "+brandSubtitle)
	toggleLabel := defaultStr(o.ToggleSidebarLabel, "收起侧栏")
	scopeAllLabel := defaultStr(o.ScopeAllLabel, "全部")
	scopeActiveLabel := defaultStr(o.ScopeActiveLabel, "活跃")
	scopeUnreadLabel := defaultStr(o.ScopeUnreadLabel, "未读")
	newSessionLabel := defaultStr(o.NewSessionLabel, "新建会话")
	searchPlaceholder := defaultStr(o.SearchPlaceholder, "搜索会话…")
	clearSearchLabel := defaultStr(o.ClearSearchLabel, "清除搜索")
	projectsHeading := defaultStr(o.ProjectsHeading, "项目")
	libraryLabel := defaultStr(o.ProjectLibraryLabel, "项目库")
	addProjectLabel := defaultStr(o.AddProjectLabel, "添加项目")
	newInProjectLabel := defaultStr(o.NewInProjectLabel, "新建会话")
	allSessionsLabel := defaultStr(o.AllSessionsLabel, "全部会话")
	emptyProjectText := defaultStr(o.EmptyProjectText, "暂无会话")
	createHereLabel := defaultStr(o.CreateHereLabel, "在此新建会话")
	emptyFilterText := defaultStr(o.EmptyFilterText, "没有匹配的会话")
	resetFilterLabel := defaultStr(o.ResetFilterLabel, "重置筛选")
	profileInitial := defaultStr(o.ProfileInitial, "L")
	profileName := defaultStr(o.ProfileName, "Alex")
	profileMachine := o.ProfileMachine
	if o.ProfileName == "" && profileMachine == "" {
		profileMachine = "West"
	}
	profileLabel := defaultStr(o.ProfileLabel, "工作区菜单 · "+profileName)
	usageLabel := defaultStr(o.UsageLabel, "用量概览")
	searchLabel := defaultStr(o.SearchLabel, "搜索会话")

	scope := ScopeAll
	if o.Scope != nil && *o.Scope != "" {
		scope = *o.Scope
	}
	query := ""
	if o.SearchQuery != nil {
		query = strings.TrimSpace(strings.ToLower(*o.SearchQuery))
	}
	filtered := scope != ScopeAll || query != ""
	searchVisible := (o.SearchOpen != nil && *o.SearchOpen) || query != ""

	root := ui.Column(c).FillWidth().MinWidth(0).Background(pal.bg).Disabled(o.Disabled)
	root.Children(func() {
		// 1. Header: brand line + scope filters + optional search bar.
		c.Key("header")
		ui.Column(c).FillWidth().MinWidth(0).Shrink(0).Padding(10, 12, 8, 12).Children(func() {
			c.Key("brand-line")
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
				c.Key("brand-home")
				brandRow := ui.Row(c).AlignItems(ui.Center).Gap(9).Grow(1).MinWidth(0).Radius(6).Padding(2, 4)
				if o.OnHome != nil {
					brandRow.Focusable().Role(ui.RoleButton).Label(homeLabel).OnClick(o.OnHome)
					if brandRow.Hovered() || brandRow.FocusVisible() {
						brandRow.Background(pal.hoverBg)
					}
					focusStroke(brandRow, c.Theme().Focus, 6)
				}
				brandRow.Children(func() {
					if o.BrandImage != nil {
						ui.Image(c, o.BrandImage).Size(34, 34).Fit(ui.Contain).Shrink(0)
					} else {
						mark := o.BrandIcon
						if mark == nil {
							mark = icons.Bird()
						}
						ui.Row(c).Size(32, 32).Radius(8).Shrink(0).AlignItems(ui.Center).Justify(ui.Center).
							Background(pal.clay.Alpha(.14)).AccessHidden(true).Children(func() {
							ui.Icon(c, mark).Size(18, 18).TextColor(pal.clay)
						})
					}
					ui.Row(c).AlignItems(ui.Baseline).Gap(6).MinWidth(0).Children(func() {
						ui.Text(c, brandTitle).Font("serif").FontSize(24).FontWeight(500).TextColor(pal.fg).NoWrap()
						if brandSubtitle != "" {
							ui.Text(c, brandSubtitle).FontSize(11).TextColor(pal.muted).NoWrap()
						}
					})
				})
				c.Key("toggle-sidebar")
				sessionIconButton(c, pal, icons.PanelLeft(), 16, 28, 28, toggleLabel, false, o.OnToggleSidebar)
			})

			c.Key("filters")
			ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(6).Margin(10, 0, 0, 0).Children(func() {
				c.Key("scopes")
				ui.Row(c).AlignItems(ui.Center).Gap(2).Children(func() {
					for _, entry := range []struct {
						id    SessionScope
						label string
					}{
						{ScopeAll, scopeAllLabel},
						{ScopeActive, scopeActiveLabel},
						{ScopeUnread, scopeUnreadLabel},
					} {
						c.Key(string(entry.id))
						active := scope == entry.id
						pill := ui.Row(c).Height(26).Padding(0, 9).Radius(6).AlignItems(ui.Center).Justify(ui.Center).
							Focusable().Role(ui.RoleButton).Label(entry.label).Selected(active)
						if active {
							pill.Background(pal.scopeBg)
						} else if pill.Hovered() || pill.FocusVisible() {
							pill.Background(pal.hoverBg)
						}
						focusStroke(pill, c.Theme().Focus, 6)
						targetScope := entry.id
						pill.OnClick(func() {
							if o.Scope != nil {
								*o.Scope = targetScope
							}
							if o.OnScopeChange != nil {
								o.OnScopeChange(targetScope)
							}
						})
						pill.Children(func() {
							color := pal.muted
							weight := 400
							if active {
								color = pal.fg
								weight = 500
							}
							ui.Text(c, entry.label).FontSize(11).FontWeight(weight).TextColor(color).NoWrap().AccessHidden(true)
						})
					}
				})
				c.Key("new-session")
				sessionIconButton(c, pal, icons.SquarePen(), 16, 28, 28, newSessionLabel, false, o.OnNewSession)
			})

			if searchVisible && o.SearchQuery != nil {
				c.Key("search-bar")
				ui.Row(c).FillWidth().Height(32).Margin(8, 0, 0, 0).Padding(0, 6, 0, 9).Gap(6).Radius(6).
					AlignItems(ui.Center).Background(t.Surface).BorderWidth(1).BorderColor(t.Border.Alpha(.7)).Children(func() {
					ui.Icon(c, icons.Search()).Size(13, 13).TextColor(pal.muted).Shrink(0).AccessHidden(true)
					c.Key("query")
					StyleInput(c, ui.TextInput(c, o.SearchQuery).Placeholder(searchPlaceholder).Label(searchLabel)).
						Grow(1).MinWidth(0).Height(28).Background(ui.Transparent).BorderWidth(0).Padding(0, 2).FontSize(12)
					c.Key("clear")
					sessionIconButton(c, pal, icons.X(), 13, 22, 22, clearSearchLabel, false, func() {
						*o.SearchQuery = ""
						if o.SearchOpen != nil {
							*o.SearchOpen = false
						}
					})
				})
			}
		})

		// 2. Scrollable project & session content.
		c.Key("scroll")
		scroller := ui.Scroll(c).FillWidth().Grow(1).MinHeight(0).
			Padding(2, 9, 14, 9).
			ScrollbarInsets(4, 0, 4, 0)
		if o.Scroll != nil {
			scroller.TrackScroll(o.Scroll)
		}
		scroller.Children(func() {
			c.Key("list-heading")
			ui.Row(c).FillWidth().Height(26).AlignItems(ui.Center).Gap(2).Padding(0, 2, 0, 8).Children(func() {
				ui.Text(c, projectsHeading).FontSize(11).TextColor(pal.faint).Grow(1).MinWidth(0).NoWrap()
				c.Key("library")
				sessionIconButton(c, pal, icons.FolderOpen(), 13, 23, 23, libraryLabel, false, o.OnProjectLibrary)
				c.Key("add-project")
				sessionIconButton(c, pal, icons.Plus(), 13, 23, 23, addProjectLabel, false, o.OnAddProject)
			})

			matchedTotal := 0
			renderedProjects := 0
			for pi := range projects {
				p := &projects[pi]
				var matched []int
				for si := range p.Sessions {
					if sessionMatchesFilter(p.Sessions[si], scope, query) {
						matched = append(matched, si)
					}
				}
				matchedTotal += len(matched)
				if filtered && len(matched) == 0 {
					continue
				}

				totalCount := countProjectSessions(p.Sessions)
				if p.TotalCount > totalCount {
					totalCount = p.TotalCount
				}
				displayCount := totalCount
				if filtered {
					displayCount = len(matched)
				}

				c.Key("project:" + p.ID)
				projCol := ui.Column(c).FillWidth().MinWidth(0).Disabled(p.Disabled)
				if renderedProjects > 0 {
					projCol.Margin(16, 0, 0, 0)
				}
				renderedProjects++

				projCol.Children(func() {
					// Project group heading: left chevron + Folder + Name + Count + Plus
					c.Key("heading")
					headingRow := ui.Row(c).FillWidth().MinHeight(30).AlignItems(ui.Center).Gap(2).Padding(1, 2)
					headingRow.Children(func() {
						c.Key("toggle")
						expanded := p.Expanded || filtered
						toggleLabel := fmt.Sprintf("%s · %d", p.Name, displayCount)
						btn := ui.Row(c).Grow(1).MinWidth(0).Height(28).Padding(0, 5, 0, 4).Gap(6).Radius(6).
							AlignItems(ui.Center).Focusable().Role(ui.RoleButton).Label(toggleLabel).Selected(expanded)
						if p.Directory != "" {
							btn.Tooltip(p.Directory)
						} else {
							btn.Tooltip(p.Name)
						}
						if btn.Hovered() || btn.FocusVisible() {
							btn.Background(pal.hoverBg)
						}
						focusStroke(btn, c.Theme().Focus, 6)
						if !filtered {
							btn.OnClick(func() { p.Expanded = !p.Expanded })
						}
						target := float32(0)
						if expanded {
							target = 1
						}
						progress := btn.AnimateTo("project-fold", target, ui.Smooth)
						angle := -90 * (1 - progress)
						if c.Direction() == ui.RightToLeft {
							angle = -angle
						}
						btn.Children(func() {
							ui.Icon(c, icons.ChevronDown()).Size(11, 11).Shrink(0).Rotate(angle).TextColor(pal.muted).AccessHidden(true)
							if !p.Unassigned {
								ui.Icon(c, icons.Folder()).Size(13, 13).Shrink(0).TextColor(pal.muted).AccessHidden(true)
							}
							nameColor := pal.muted
							if btn.Hovered() {
								nameColor = pal.fg
							}
							ui.Text(c, p.Name).FontSize(12).TextColor(nameColor).Grow(1).MinWidth(0).NoWrap().Ellipsis("…").AccessHidden(true)
							ui.Text(c, strconv.Itoa(displayCount)).FontSize(11).TextColor(pal.faint).Shrink(0).NoWrap().AccessHidden(true)
						})

						if !p.Unassigned {
							c.Key("new-in-project")
							projID := p.ID
							addLabel := newInProjectLabel + " · " + p.Name
							sessionIconButton(c, pal, icons.Plus(), 13, 22, 26, addLabel, false, func() {
								if o.OnNewInProject != nil {
									o.OnNewInProject(projID)
								}
							})
						}
					})
					if o.ProjectTrailing != nil {
						o.ProjectTrailing(c, p.ID, headingRow)
					}

					expanded := p.Expanded || filtered
					if !expanded {
						// Even when collapsed, keep the active session visible.
						hasSelected := false
						for _, idx := range matched {
							s := &p.Sessions[idx]
							if s.ID == o.SelectedID || sessionSubtreeContains(s.Children, o.SelectedID) {
								hasSelected = true
								break
							}
						}
						if !hasSelected {
							return
						}
					}

					if len(matched) == 0 {
						c.Key("empty")
						ui.Column(c).FillWidth().Padding(6, 4, 8, 23).Gap(3).Children(func() {
							ui.Text(c, emptyProjectText).FontSize(11).TextColor(pal.muted)
							c.Key("create-here")
							projID := p.ID
							link := ui.Row(c).Height(22).Padding(0, 4, 0, 0).Radius(4).AlignItems(ui.Center).
								Focusable().Role(ui.RoleButton).Label(createHereLabel + " · " + p.Name)
							focusStroke(link, c.Theme().Focus, 6)
							link.OnClick(func() {
								if o.OnNewInProject != nil {
									o.OnNewInProject(projID)
								}
							})
							link.Children(func() {
								color := pal.clayText
								if link.Hovered() {
									color = pal.clay
								}
								ui.Text(c, createHereLabel).FontSize(11).FontWeight(500).TextColor(color).AccessHidden(true)
							})
						})
						return
					}

					// Determine visible window (top VisibleLimit unless ShowAll or filtered).
					visibleIndices := matched
					hiddenCount := 0
					if !expanded {
						visibleIndices = nil
						for _, idx := range matched {
							s := &p.Sessions[idx]
							if s.ID == o.SelectedID || sessionSubtreeContains(s.Children, o.SelectedID) {
								visibleIndices = append(visibleIndices, idx)
							}
						}
					} else if !p.ShowAll && !filtered && len(matched) > limit {
						visibleIndices = append([]int(nil), matched[:limit]...)
						// Keep selected session visible inside the window if beyond limit.
						for pos := limit; pos < len(matched); pos++ {
							idx := matched[pos]
							s := &p.Sessions[idx]
							if s.ID == o.SelectedID || sessionSubtreeContains(s.Children, o.SelectedID) {
								visibleIndices[limit-1] = idx
								break
							}
						}
						hiddenCount = totalCount - len(visibleIndices)
						if hiddenCount < 1 {
							hiddenCount = len(matched) - len(visibleIndices)
						}
					}

					c.Key("sessions")
					tree := ui.TreeBase(c)
					treeLabel := p.Name
					if o.Label != "" && renderedProjects == 1 {
						treeLabel = o.Label
					}
					tree.Root.Label(treeLabel).FillWidth().MinWidth(0).Gap(2).Children(func() {
						var renderItem func(item *SessionItem, depth int)
						renderItem = func(item *SessionItem, depth int) {
							var open *bool
							if len(item.Children) > 0 {
								open = &item.Expanded
							}
							c.Key(item.ID)
							part := tree.Item(open)
							selected := item.ID == o.SelectedID
							rowLabel := item.Title
							if item.StatusText != "" {
								rowLabel += " · " + item.StatusText
							} else if item.Unread {
								rowLabel += " · 未读"
							}

							row := part.Row.FillWidth().MinWidth(0).MinHeight(34).Padding(0, 6, 0, 2).Gap(6).
								Radius(7).AlignItems(ui.Center).Level(depth + 1).Disabled(item.Disabled).
								Label(rowLabel).Tooltip(item.Title).Selected(selected)
							if selected {
								row.Background(pal.selectedBg)
							} else if row.Hovered() || row.FocusVisible() {
								row.Background(pal.hoverBg)
							}
							focusStroke(row, c.Theme().Focus, 6)
							sessionID := item.ID
							row.OnClick(func() {
								if sessionID != o.SelectedID && o.OnSelect != nil {
									o.OnSelect(sessionID)
								}
							})

							row.Children(func() {
								// Left 2.5x15 clay bar on selected row,
								// keeping identical X alignment on unselected rows.
								barColor := ui.Transparent
								if selected {
									barColor = pal.clay
								}
								ui.Box(c).Size(2.5, 15).Radius(2).Shrink(0).Background(barColor).AccessHidden(true)

								if depth > 0 {
									ui.Box(c).Size(float32(depth)*12, 1).Shrink(0).AccessHidden(true)
								}

								if open != nil {
									c.Key("fold")
									foldBtn := ui.Row(c).Size(14, 24).Shrink(0).Radius(4).AlignItems(ui.Center).Justify(ui.Center).
										OnClick(func() { *open = !*open }).AccessHidden(true)
									if foldBtn.Hovered() {
										foldBtn.Background(pal.hoverBg)
									}
									glyph := icons.ChevronRight()
									if *open {
										glyph = icons.ChevronDown()
									}
									foldBtn.Children(func() {
										ui.Icon(c, glyph).Size(11, 11).TextColor(pal.muted)
									})
								} else {
									// Align leaf session provider icon directly beneath project folder column.
									ui.Box(c).Size(12, 1).Shrink(0).AccessHidden(true)
								}

								// Program mark (icon slot, 18px wide).
								markIcon := item.Icon
								if markIcon == nil {
									markIcon = icons.MessageSquare()
								}
								iconColor := pal.muted
								if selected {
									iconColor = pal.fg
								} else if item.Unread || item.Tone == SessionUnread {
									iconColor = pal.unread
								}
								ui.Row(c).Size(18, 18).Shrink(0).AlignItems(ui.Center).Justify(ui.Center).AccessHidden(true).Children(func() {
									ui.Icon(c, markIcon).Size(13, 13).TextColor(iconColor)
								})

								titleText := item.Title
								if item.Emoji != "" {
									titleText = item.Emoji + " " + titleText
								}
								titleColor := pal.secondary
								if selected {
									titleColor = pal.fg
								}
								ui.Text(c, titleText).FontSize(13).TextColor(titleColor).
									Grow(1).MinWidth(0).NoWrap().Ellipsis("…").AccessHidden(true)

								renderSessionStatusDot(c, pal, item.Tone, item.Unread)
							})

							if o.Trailing != nil {
								o.Trailing(c, item.ID, row)
							}

							if len(item.Children) > 0 {
								part.Group(func() {
									for ci := range item.Children {
										if !filtered || sessionMatchesFilter(item.Children[ci], scope, query) {
											renderItem(&item.Children[ci], depth+1)
										}
									}
								})
							}
						}

						for _, idx := range visibleIndices {
							renderItem(&p.Sessions[idx], 0)
						}
					})

					if expanded && hiddenCount > 0 {
						c.Key("show-all")
						projID := p.ID
						moreCopy := fmt.Sprintf("%s · %d", allSessionsLabel, totalCount)
						moreBtn := ui.Row(c).Height(28).Margin(2, 0, 0, 0).Padding(0, 8, 0, 21).Gap(4).Radius(6).
							AlignItems(ui.Center).Focusable().Role(ui.RoleButton).Label(moreCopy + " · " + p.Name)
						if moreBtn.Hovered() || moreBtn.FocusVisible() {
							moreBtn.Background(pal.hoverBg)
						}
						focusStroke(moreBtn, c.Theme().Focus, 6)
						moreBtn.OnClick(func() {
							p.ShowAll = true
							if o.OnShowAll != nil {
								o.OnShowAll(projID)
							}
						})
						moreBtn.Children(func() {
							color := pal.muted
							if moreBtn.Hovered() {
								color = pal.fg
							}
							ui.Text(c, moreCopy).FontSize(11).TextColor(color).NoWrap().AccessHidden(true)
							ui.Icon(c, icons.ChevronRight()).Size(11, 11).TextColor(pal.faint).AccessHidden(true)
						})
					}
				})
			}

			if filtered && matchedTotal == 0 {
				c.Key("no-matches")
				ui.Column(c).FillWidth().Padding(28, 12).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Icon(c, icons.Search()).Size(18, 18).TextColor(pal.faint).AccessHidden(true)
					ui.Text(c, emptyFilterText).FontSize(12).TextColor(pal.muted)
					c.Key("reset-filters")
					StyleButton(c, ui.Button(c, resetFilterLabel), ButtonStyle{Size: Small, Variant: Quiet}).OnClick(func() {
						if o.Scope != nil {
							*o.Scope = ScopeAll
						}
						if o.SearchQuery != nil {
							*o.SearchQuery = ""
						}
						if o.OnScopeChange != nil {
							o.OnScopeChange(ScopeAll)
						}
					})
				})
			}

			if o.ArchiveLabel != "" {
				c.Key("archive-footer")
				ui.Column(c).FillWidth().Margin(16, 0, 0, 0).Padding(6, 2, 2, 2).
					BorderWidth(1, 0, 0, 0).BorderColor(t.Border.Alpha(.45)).Children(func() {
					arch := ui.Row(c).FillWidth().Height(30).Padding(0, 6).Gap(7).Radius(6).
						AlignItems(ui.Center).Focusable().Role(ui.RoleButton).Label(o.ArchiveLabel)
					if arch.Hovered() || arch.FocusVisible() {
						arch.Background(pal.hoverBg)
					}
					focusStroke(arch, c.Theme().Focus, 6)
					if o.OnArchive != nil {
						arch.OnClick(o.OnArchive)
					}
					arch.Children(func() {
						ui.Icon(c, icons.Archive()).Size(13, 13).Shrink(0).TextColor(pal.muted).AccessHidden(true)
						ui.Text(c, o.ArchiveLabel).FontSize(12).TextColor(pal.muted).Grow(1).MinWidth(0).NoWrap().Ellipsis("…").AccessHidden(true)
						if o.ArchiveCount > 0 {
							ui.Text(c, strconv.Itoa(o.ArchiveCount)).FontSize(11).TextColor(pal.faint).Shrink(0).AccessHidden(true)
						}
					})
				})
			}
		})

		// 3. Footer: Workspace profile bar + Usage & Search triggers.
		c.Key("footer")
		ui.Row(c).FillWidth().Shrink(0).AlignItems(ui.Center).Gap(4).Padding(8, 10, 10, 10).Children(func() {
			c.Key("profile")
			prof := ui.Row(c).Grow(1).MinWidth(0).Height(36).Padding(0, 6).Gap(7).Radius(7).
				AlignItems(ui.Center).Focusable().Role(ui.RoleButton).Label(profileLabel)
			if prof.Hovered() || prof.FocusVisible() {
				prof.Background(pal.hoverBg)
			}
			focusStroke(prof, c.Theme().Focus, 6)
			if o.OnProfile != nil {
				prof.OnClick(o.OnProfile)
			}
			prof.Children(func() {
				ui.Row(c).Size(24, 24).Radius(12).Shrink(0).AlignItems(ui.Center).Justify(ui.Center).
					Background(pal.avatarBg).AccessHidden(true).Children(func() {
					ui.Text(c, profileInitial).FontSize(12).FontWeight(500).TextColor(pal.avatarFg).NoWrap()
				})
				ui.Text(c, profileName).FontSize(13).FontWeight(500).TextColor(pal.fg).Shrink(0).NoWrap().AccessHidden(true)
				if profileMachine != "" {
					ui.Text(c, profileMachine).FontSize(11).TextColor(pal.muted).Grow(1).MinWidth(0).NoWrap().Ellipsis("…").AccessHidden(true)
				} else {
					ui.Box(c).Grow(1).AccessHidden(true)
				}
				ui.Icon(c, icons.ChevronDown()).Size(12, 12).Shrink(0).TextColor(pal.muted).AccessHidden(true)
			})

			c.Key("usage")
			sessionIconButton(c, pal, icons.Gauge(), 17, 30, 34, usageLabel, false, o.OnUsage)

			c.Key("search")
			sessionIconButton(c, pal, icons.Search(), 17, 30, 34, searchLabel, searchVisible || query != "", func() {
				if o.SearchOpen != nil {
					*o.SearchOpen = !*o.SearchOpen
				}
				if o.OnSearch != nil {
					o.OnSearch()
				}
			})
		})
	})
	return root
}
