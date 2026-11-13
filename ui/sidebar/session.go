package sidebar

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/status"
	"strconv"
	"strings"
)

// SessionScope selects which conversation subset is shown in SessionSidebar.
type SessionScope string

const (
	ScopeAll    SessionScope = "all"
	ScopeActive SessionScope = "active"
	ScopeUnread SessionScope = "unread"
)

// SessionItem describes one conversation entry (and optional nested subagent or
// child sessions) inside a SessionProject. Retain []SessionProject with the
// window or host model so Expanded states persist across rebuilds.
type SessionItem struct {
	ID    string
	Title string
	// Program is the host-supplied execution program label. Empty keeps the icon.
	Program    string
	Emoji      string
	Icon       *ui.SVG
	Tone       status.SessionTone
	StatusText string
	Unread     bool
	Pinned     bool
	Disabled   bool
	Expanded   bool
	Children   []SessionItem
}

// SessionProject groups conversations under one workspace directory or project
// heading in SessionSidebar. Retain []SessionProject with the host model so
// Expanded and ShowAll states persist across rebuilds.
type SessionProject struct {
	ID         string
	Name       string
	Directory  string
	Expanded   bool
	ShowAll    bool
	Unassigned bool
	Disabled   bool
	// TotalCount overrides len(Sessions) when the host only loads a partial window.
	TotalCount int
	Sessions   []SessionItem
}

// SessionSidebarOptions configures a project and session navigation rail.
type SessionSidebarOptions struct {
	// TreeGuides draws parent/child connectors with 20-DIP indentation and
	// emphasizes ancestors of SelectedID. It changes presentation only; session
	// identity, status and disclosure remain caller-owned.
	TreeGuides          bool
	Label               string
	SelectedID          string
	Disabled            bool
	ReduceMotion        bool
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
	VisibleLimit        int
	AllSessionsLabel    string
	ArchiveLabel        string
	ArchiveCount        int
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
	Trailing         func(c *ui.Context, sessionID string, row ui.Element)
	ProjectTrailing  func(c *ui.Context, projectID string, row ui.Element)
}

type sessionSidebarPalette struct {
	bg, selectedBg, hoverBg, scopeBg ui.Color
	clay                             ui.Color
	fg, secondary                    ui.Color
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
			fg:         t.Text,
			secondary:  t.TextMuted,
		}
	}
	return sessionSidebarPalette{
		bg:         ui.Hex("#f3f2ef"),
		selectedBg: ui.Hex("#eae9e4"),
		hoverBg:    ui.Hex("#292825").Alpha(.045),
		scopeBg:    ui.Hex("#e5e4df"),
		clay:       ui.Hex("#c6613f"),
		fg:         t.Text,
		secondary:  t.TextMuted,
	}
}

func sessionMatchesFilter(item SessionItem, scope SessionScope, query string) bool {
	matchesScope := true
	switch scope {
	case ScopeActive:
		matchesScope = false
		switch item.Tone {
		case status.SessionRunning, status.SessionWaiting, status.SessionInterrupting, status.SessionAgents:
			matchesScope = true
		}
	case ScopeUnread:
		matchesScope = item.Unread || item.Tone == status.SessionUnread
	}
	if matchesScope && (query == "" || strings.Contains(strings.ToLower(item.Title), query)) {
		return true
	}
	for i := range item.Children {
		if sessionMatchesFilter(item.Children[i], scope, query) {
			return true
		}
	}
	return false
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
	fg := pal.secondary
	if active {
		fg = pal.clay
		btn.Background(pal.clay.Alpha(.12))
	} else if btn.Hovered() {
		fg = pal.fg
		btn.Background(pal.hoverBg)
	} else {
		btn.Background(ui.Transparent)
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

func defaultStr(v, fallback string) string {
	if v != "" {
		return v
	}
	return fallback
}

// SessionSidebar builds a project and session navigation rail with caller-owned state.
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
	scopeActiveLabel := defaultStr(o.ScopeActiveLabel, "有动态")
	scopeUnreadLabel := defaultStr(o.ScopeUnreadLabel, "未读")
	newSessionLabel := defaultStr(o.NewSessionLabel, "新建会话")
	searchPlaceholder := defaultStr(o.SearchPlaceholder, "搜索会话…")
	clearSearchLabel := defaultStr(o.ClearSearchLabel, "清除搜索")
	projectsHeading := defaultStr(o.ProjectsHeading, "项目")
	libraryLabel := defaultStr(o.ProjectLibraryLabel, "项目库")
	addProjectLabel := defaultStr(o.AddProjectLabel, "添加项目")
	newInProjectLabel := defaultStr(o.NewInProjectLabel, "新建会话")
	allSessionsLabel := defaultStr(o.AllSessionsLabel, "全部会话")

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
		// 1. Header: editorial brand line + scope filters + optional search bar.
		c.Key("header")
		ui.Column(c).FillWidth().MinWidth(0).Shrink(0).Padding(10, 12, 8, 12).Children(func() {
			c.Key("brand-line")
			ui.Row(c).FillWidth().MinHeight(40).AlignItems(ui.Center).Gap(8).Padding(0, 2, 0, 4).Children(func() {
				c.Key("brand-home")
				brandRow := ui.Row(c).AlignItems(ui.Center).Gap(9).Grow(1).MinWidth(0).MinHeight(38).Radius(6).Padding(0, 4, 0, 0).Background(ui.Transparent)
				if o.OnHome != nil {
					brandRow.Focusable().Role(ui.RoleButton).Label(homeLabel).OnClick(o.OnHome)
					if brandRow.Hovered() {
						brandRow.Background(pal.hoverBg)
					}
					focusStroke(brandRow, c.Theme().Focus, 6)
				}
				brandRow.Children(func() {
					if o.BrandImage != nil {
						ui.Image(c, o.BrandImage).Size(36, 36).Fit(ui.Contain).Shrink(0)
					} else {
						mark := o.BrandIcon
						if mark == nil {
							mark = icons.Bird()
						}
						ui.Row(c).Size(34, 34).Radius(8).Shrink(0).AlignItems(ui.Center).Justify(ui.Center).
							Background(pal.clay.Alpha(.14)).AccessHidden(true).Children(func() {
							ui.Icon(c, mark).Size(18, 18).TextColor(pal.clay)
						})
					}
					ui.Row(c).AlignItems(ui.Baseline).Gap(7).MinWidth(0).Children(func() {
						ui.Text(c, brandTitle).Font("Georgia, Times New Roman, serif").FontSize(26).FontWeight(400).LetterSpacing(-0.8).TextColor(pal.fg).NoWrap()
						if brandSubtitle != "" {
							ui.Text(c, brandSubtitle).FontSize(11).LetterSpacing(0.25).TextColor(pal.secondary).NoWrap()
						}
					})
				})
				c.Key("toggle-sidebar")
				sessionIconButton(c, pal, icons.PanelLeft(), 16, 28, 28, toggleLabel, false, o.OnToggleSidebar)
			})

			c.Key("filters")
			ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(6).Margin(15, 0, 0, 0).Padding(0, 2, 0, 0).Children(func() {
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
							Focusable().Role(ui.RoleButton).Label(entry.label).AccessSelected(active)
						if active {
							pill.Background(pal.scopeBg)
						} else if pill.Hovered() {
							pill.Background(pal.hoverBg)
						} else {
							pill.Background(ui.Transparent)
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
							color := pal.secondary
							if active || pill.Hovered() {
								color = pal.fg
							}
							ui.Text(c, entry.label).FontSize(11).TextColor(color).NoWrap().AccessHidden(true)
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
					ui.Icon(c, icons.Search()).Size(13, 13).TextColor(pal.secondary).Shrink(0).AccessHidden(true)
					c.Key("query")
					input.StyleInput(c, ui.TextInput(c, o.SearchQuery).Placeholder(searchPlaceholder).Label(projectsHeading)).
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
			Padding(4, 10, 14, 10).
			ScrollbarInsets(4, 0, 4, 0)
		if o.Scroll != nil {
			scroller.TrackScroll(o.Scroll)
		}
		scroller.Children(func() {
			c.Key("list-heading")
			ui.Row(c).FillWidth().MinHeight(28).AlignItems(ui.Center).Gap(2).Padding(2, 1, 3, 6).Children(func() {
				ui.Text(c, projectsHeading).FontSize(11).TextColor(pal.secondary).Grow(1).MinWidth(0).NoWrap()
				c.Key("library")
				sessionIconButton(c, pal, icons.FolderOpen(), 13, 24, 24, libraryLabel, false, o.OnProjectLibrary)
				c.Key("add-project")
				sessionIconButton(c, pal, icons.Plus(), 13, 24, 24, addProjectLabel, false, o.OnAddProject)
			})

			renderedProjects := 0
			for pi := range projects {
				p := &projects[pi]
				var matched []int
				for si := range p.Sessions {
					if sessionMatchesFilter(p.Sessions[si], scope, query) {
						matched = append(matched, si)
					}
				}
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
					// Project group heading: left chevron (11) + Folder (13) + Name + Count + Plus (24x26)
					c.Key("heading")
					headingRow := ui.Row(c).FillWidth().MinHeight(32).AlignItems(ui.Center).Gap(2).Padding(2, 0)
					headingRow.Children(func() {
						c.Key("toggle")
						expanded := p.Expanded || filtered
						toggleLabel := fmt.Sprintf("%s · %d", p.Name, displayCount)
						btn := ui.Row(c).Grow(1).MinWidth(0).Height(30).Padding(0, 6, 0, 5).Gap(6).Radius(6).
							AlignItems(ui.Center).Focusable().Role(ui.RoleButton).Label(toggleLabel).Expanded(expanded)
						if p.Directory != "" {
							btn.Tooltip(p.Directory)
						} else {
							btn.Tooltip(p.Name)
						}
						if btn.Hovered() {
							btn.Background(pal.hoverBg)
						} else {
							btn.Background(ui.Transparent)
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
							ui.Icon(c, icons.ChevronDown()).Size(11, 11).Shrink(0).Rotate(angle).TextColor(pal.secondary).AccessHidden(true)
							if !p.Unassigned {
								ui.Icon(c, icons.Folder()).Size(13, 13).Shrink(0).TextColor(pal.secondary).AccessHidden(true)
							}
							nameColor := pal.secondary
							if btn.Hovered() {
								nameColor = pal.fg
							}
							ui.Text(c, p.Name).FontSize(12).TextColor(nameColor).Grow(1).MinWidth(0).NoWrap().Ellipsis("…").AccessHidden(true)
							ui.Text(c, strconv.Itoa(displayCount)).FontSize(11).FontFeatures("tnum").TextColor(pal.secondary).Shrink(0).NoWrap().AccessHidden(true)
						})

						if !p.Unassigned {
							c.Key("new-in-project")
							projID := p.ID
							addLabel := newInProjectLabel + " · " + p.Name
							sessionIconButton(c, pal, icons.Plus(), 13, 24, 26, addLabel, false, func() {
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
						// Even when collapsed, keep an active session inside the project visible.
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
						for pos := limit; pos < len(matched); pos++ {
							idx := matched[pos]
							s := &p.Sessions[idx]
							if s.ID == o.SelectedID || sessionSubtreeContains(s.Children, o.SelectedID) {
								visibleIndices[limit-1] = idx
								break
							}
						}
					}
					if !filtered {
						hiddenCount = max(len(matched)-len(visibleIndices), p.TotalCount-countProjectSessions(p.Sessions))
					}

					c.Key("sessions")
					tree := ui.TreeBase(c)
					treeLabel := p.Name
					if o.Label != "" && renderedProjects == 1 {
						treeLabel = o.Label
					}
					tree.Root.Label(treeLabel).FillWidth().MinWidth(0).Gap(2).Children(func() {
						var renderItem func(item *SessionItem, path []bool)
						renderItem = func(item *SessionItem, path []bool) {
							selectedDescendant := sessionSubtreeContains(item.Children, o.SelectedID)
							lastVisible := len(item.Children) - 1
							if filtered {
								lastVisible = -1
								for ci := range item.Children {
									if sessionMatchesFilter(item.Children[ci], scope, query) {
										lastVisible = ci
									}
								}
							}
							var open *bool
							if len(item.Children) > 0 {
								open = &item.Expanded
								// Reveal matching/selected descendants without overwriting the
								// host's disclosure preference when the temporary path ends.
								if selectedDescendant || (filtered && lastVisible >= 0) {
									visible := true
									open = &visible
								}
							}
							c.Key(item.ID)
							part := tree.Item(open)
							depth := part.Depth()
							selected := item.ID == o.SelectedID
							ancestor := o.TreeGuides && selectedDescendant
							rowLabel := item.Title
							if item.StatusText != "" {
								rowLabel += " · " + item.StatusText
							} else if item.Unread {
								rowLabel += " · 未读"
							}

							// Keep the icon/program, truncating title and status in separate slots.
							// The icon fallback aligns with the project folder; program labels use 54 DIPs.
							row := part.Row.FillWidth().MinWidth(0).MinHeight(35).Padding(0, 6, 0, 5).Gap(6).
								Radius(7).AlignItems(ui.Center).Disabled(item.Disabled).
								Label(rowLabel).Tooltip(item.Title).AccessSelected(selected)
							if selected {
								row.Background(pal.selectedBg)
								clay := pal.clay
								rtl := c.Direction() == ui.RightToLeft
								row.DrawOver(func(pt *ui.Painter, r ui.Rect) {
									x := r.X
									if rtl {
										x += r.W - 2.5
									}
									pt.Fill(ui.Rect{X: x, Y: r.Y + (r.H-15)/2, W: 2.5, H: 15}, clay, 1.5)
								})
							} else if row.Hovered() {
								row.Background(pal.hoverBg)
							} else {
								row.Background(ui.Transparent)
							}
							focusStroke(row, c.Theme().Focus, 6)
							if o.TreeGuides {
								drawTreeGuides(c, row, path, selected || ancestor, open != nil && *open && lastVisible >= 0, treeGuideStyle{inset: 10.5, step: 20, elbow: 10, gap: 2, stem: 7, stroke: pal.secondary.Alpha(.3), active: pal.clay.Alpha(.7)})
							}
							sessionID := item.ID
							row.OnClick(func() {
								if sessionID != o.SelectedID && o.OnSelect != nil {
									o.OnSelect(sessionID)
								}
							})

							row.Children(func() {
								if depth > 0 {
									indent := float32(depth) * 14
									if o.TreeGuides {
										indent = float32(depth)*20 - 6
									}
									ui.Box(c).Size(indent, 1).Shrink(0).AccessHidden(true)
								}

								if open != nil {
									c.Key("fold")
									foldBtn := ui.Row(c).Size(11, 24).Shrink(0).Radius(4).AlignItems(ui.Center).Justify(ui.Center).
										OnClick(func() { *open = !*open }).AccessHidden(true)
									if foldBtn.Hovered() {
										foldBtn.Background(pal.hoverBg)
									} else {
										foldBtn.Background(ui.Transparent)
									}
									glyph := icons.ChevronRight()
									if *open {
										glyph = icons.ChevronDown()
									}
									foldBtn.Children(func() {
										ui.Icon(c, glyph).Size(11, 11).TextColor(pal.secondary)
									})
								} else {
									ui.Box(c).Size(11, 1).Shrink(0).AccessHidden(true)
								}

								// Provider mark aligned directly beneath project Folder icon (13x13, neutral tone).
								markIcon := item.Icon
								if markIcon == nil {
									markIcon = icons.MessageSquare()
								}
								iconColor := pal.secondary
								if selected {
									iconColor = pal.secondary
								}
								if item.Program != "" {
									status.SessionProgramTag(c, item.Program, status.SessionHasUnread(item.Tone, item.Unread)).Width(54).Shrink(0)
								} else {
									if status.SessionHasUnread(item.Tone, item.Unread) {
										iconColor = status.SessionUnreadColor(t)
									}
									ui.Row(c).Size(13, 18).Shrink(0).AlignItems(ui.Center).Justify(ui.Center).AccessHidden(true).Children(func() {
										ui.Icon(c, markIcon).Size(13, 13).TextColor(iconColor)
									})
								}

								titleText := item.Title
								if item.Emoji != "" {
									titleText = item.Emoji + " " + titleText
								}
								titleColor := pal.secondary
								if selected || ancestor || row.Hovered() {
									titleColor = pal.fg
								}
								weight := 400
								if ancestor {
									weight = 600
								}
								ui.Text(c, titleText).FontSize(13).FontWeight(weight).TextColor(titleColor).
									Grow(1).MinWidth(0).SingleLine().Ellipsis("…").AccessHidden(true)

								status.SessionStatusDot(c, status.SessionStatusOptions{Tone: item.Tone, Unread: item.Unread, Label: item.StatusText, ReduceMotion: o.ReduceMotion})
							})

							if o.Trailing != nil {
								o.Trailing(c, item.ID, row)
							}

							if len(item.Children) > 0 {
								part.Group(func() {
									for ci := range item.Children {
										if !filtered || sessionMatchesFilter(item.Children[ci], scope, query) {
											var childPath []bool
											if o.TreeGuides {
												childPath = make([]bool, len(path)+1)
												copy(childPath, path)
												childPath[len(path)] = ci != lastVisible
											}
											renderItem(&item.Children[ci], childPath)
										}
									}
								})
							}
						}

						for _, idx := range visibleIndices {
							renderItem(&p.Sessions[idx], nil)
						}
					})

					if expanded && hiddenCount > 0 {
						c.Key("show-all")
						projID := p.ID
						moreCopy := fmt.Sprintf("%s · %d", allSessionsLabel, totalCount)
						moreBtn := ui.Row(c).Height(28).Margin(2, 0, 0, 0).Padding(0, 8, 0, 22).Gap(4).Radius(6).
							AlignItems(ui.Center).Focusable().Role(ui.RoleButton).Label(moreCopy + " · " + p.Name)
						if moreBtn.Hovered() {
							moreBtn.Background(pal.hoverBg)
						} else {
							moreBtn.Background(ui.Transparent)
						}
						focusStroke(moreBtn, c.Theme().Focus, 6)
						moreBtn.OnClick(func() {
							p.ShowAll = true
							if o.OnShowAll != nil {
								o.OnShowAll(projID)
							}
						})
						moreBtn.Children(func() {
							color := pal.secondary
							if moreBtn.Hovered() {
								color = pal.fg
							}
							ui.Text(c, moreCopy).FontSize(12).TextColor(color).NoWrap().AccessHidden(true)
							ui.Icon(c, icons.ChevronRight()).Size(11, 11).TextColor(pal.secondary).AccessHidden(true)
						})
					}
				})
			}

			if o.ArchiveLabel != "" {
				c.Key("archive-footer")
				ui.Column(c).FillWidth().Margin(16, 0, 0, 0).Padding(8, 0, 2, 0).
					BorderWidth(1, 0, 0, 0).BorderColor(t.Border.Alpha(.45)).Children(func() {
					arch := ui.Row(c).FillWidth().Height(32).Padding(0, 6, 0, 5).Gap(7).Radius(6).
						AlignItems(ui.Center).Focusable().Role(ui.RoleButton).Label(o.ArchiveLabel)
					if arch.Hovered() {
						arch.Background(pal.hoverBg)
					} else {
						arch.Background(ui.Transparent)
					}
					focusStroke(arch, c.Theme().Focus, 6)
					if o.OnArchive != nil {
						arch.OnClick(o.OnArchive)
					}
					arch.Children(func() {
						ui.Box(c).Size(11, 1).Shrink(0).AccessHidden(true)
						ui.Icon(c, icons.Archive()).Size(13, 13).Shrink(0).TextColor(pal.secondary).AccessHidden(true)
						ui.Text(c, o.ArchiveLabel).FontSize(12).TextColor(pal.secondary).Grow(1).MinWidth(0).NoWrap().Ellipsis("…").AccessHidden(true)
						if o.ArchiveCount > 0 {
							ui.Text(c, strconv.Itoa(o.ArchiveCount)).FontSize(11).FontFeatures("tnum").TextColor(pal.secondary).Shrink(0).AccessHidden(true)
						}
					})
				})
			}
		})
	})
	return root
}
