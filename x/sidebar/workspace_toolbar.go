package sidebar

import (
	"strconv"
	"strings"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/sidebarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// WorkspaceDisplayControls selects which optional view-menu display switches
// and visibility toggles are offered by [WorkspaceSectionBar]. All enabled
// controls read and update [WorkspacePrefs].
type WorkspaceDisplayControls struct {
	// Worktrees enables the view-menu toggle for showing Git worktree grouping rows.
	Worktrees bool
	// WorktreeGuides enables the view-menu toggle for vertical worktree guide hairlines.
	WorktreeGuides bool
	// WorktreeNodes enables the view-menu toggle for fixed-width host node badges on worktree rows.
	WorktreeNodes bool
	// WorkerBadges enables the view-menu toggle for active background worker count badges.
	WorkerBadges bool
	// RuntimeTag enables the view-menu toggle for session runtime tags.
	RuntimeTag bool
	// HoverCard enables the view-menu toggle for slow hover preview cards.
	HoverCard bool
	// RevealHighlight enables the view-menu toggle for one-shot row reveal sweep highlights.
	RevealHighlight bool
}

func (dc WorkspaceDisplayControls) displayProps(prefs WorkspacePrefs) (total, visible int) {
	return sidebarcore.DisplayControls(dc).DisplayProps(sidebarcore.Prefs(prefs))
}

func (dc WorkspaceDisplayControls) showAllDisplayProps(prefs *WorkspacePrefs) {
	sidebarcore.DisplayControls(dc).ShowAllDisplayProps((*sidebarcore.Prefs)(prefs))
}

// WorkspaceSectionBarOptions configures [WorkspaceSectionBar], the reusable
// section header, inline quick-search row, composable view/filter menu, and
// active-filter banner placed above a [WorkspaceTree].
type WorkspaceSectionBarOptions struct {
	// Title overrides the localized section title ("Projects", or "Priority"
	// while Prefs.AttentionOnly is true).
	Title prop.Text
	// AttentionCount optionally supplies a precomputed attention count when
	// Prefs.AttentionOnly is true, avoiding a second scan of projects. Nil falls
	// back to computing [AttentionCount](projects) on demand; non-nil uses the
	// explicit value (0 or negative omits the numeric suffix).
	AttentionCount prop.Int
	// HideSearchButton omits the inline search toggle button when an outer
	// header row already exposes a search trigger wired to state.SearchOpen.
	HideSearchButton bool
	// HideBottomBorder omits the bottom hairline divider below the bar.
	HideBottomBorder bool
	// Padding insets the bar (top, right, bottom, left). Zero value uses
	// theme.SpaceTight on all sides.
	Padding [4]float32
	// Prefs binds persistent sort, filter, visibility, display, and section
	// collapse preferences. Leave nil to fall back to state's internal copy.
	Prefs *WorkspacePrefs
	// OnPrefsChange reports a cloned snapshot whenever any user action in
	// WorkspaceSectionBar mutates Prefs.
	OnPrefsChange func(WorkspacePrefs)
	// DisplayControls selects which optional view-menu display switches and
	// visibility toggles are offered.
	DisplayControls WorkspaceDisplayControls
	// Collapsible turns the section title into a full-row collapsible section
	// toggle reading and mutating Prefs.SectionCollapsed. When expanded, a
	// subtle trailing chevron appears while hovering or focusing the header row;
	// when collapsed, the trailing chevron and optional item count remain visible.
	Collapsible bool
	// CollapsedCount optionally overrides the quiet item count shown beside the
	// trailing chevron while Prefs.SectionCollapsed is true. Nil derives
	// len(projects) (omitted when 0); non-nil renders non-negative values
	// (including 0) verbatim and suppresses the count when negative.
	CollapsedCount prop.Int
	// ManageLabel optionally overrides the accessible label and tooltip for the
	// hover-revealed management action button when OnManage is non-nil.
	ManageLabel prop.Text

	// OnManage is invoked when the user activates the hover-revealed section management action; nil hides it.
	OnManage func()
	// OnNewProject is invoked when the user activates the new-project toolbar action; nil hides it.
	OnNewProject func()
	// OnNewSession is invoked when the user activates the new-session toolbar action; nil hides it.
	OnNewSession func()
	// OnExpandAll is invoked when the user selects expand-all from the view menu; nil omits the entry.
	OnExpandAll func()
	// OnMarkAllRead is invoked when the user selects mark-all-read from the view menu; nil omits the entry.
	OnMarkAllRead func()
	// OnOpenSettings is invoked when the user selects open-settings from the view menu; nil omits the entry.
	OnOpenSettings func()
	// OnViewReset is invoked after the user resets view/filter preferences from the view menu.
	OnViewReset func()
	// OnClearFilters is invoked after the user clears active filters from the filter banner.
	OnClearFilters func()
	// OnSearchDismissed runs when the user closes the inline search row via
	// Escape so callers hosting an external search trigger can restore focus.
	OnSearchDismissed func()
}

func sectionStripPassThrough(float32, float32, ui.Rect) bool { return false }

// WorkspaceSectionBar renders the reusable project/priority section header,
// optional inline search input, composable view/filter dropdown menu, and
// active-filter summary strip for a [WorkspaceTree]. Passing a nil state
// returns an empty element.
func WorkspaceSectionBar[V ui.ListValue[WorkspaceProject]](state *WorkspaceFilterState, projects V, o WorkspaceSectionBarOptions) ui.Element {
	if state == nil {
		return ui.Element{}
	}
	list := readers.SplitList[WorkspaceProject](projects)
	return mountWorkspaceSectionBar(state, list.Getter(), o)
}

func mountWorkspaceSectionBar(state *WorkspaceFilterState, readProjects func() []WorkspaceProject, o WorkspaceSectionBarOptions) ui.Element {
	prefs := o.Prefs
	if prefs == nil {
		prefs = &state.fallbackPrefs
	}
	notify := func() {
		state.Invalidate()
		if o.OnPrefsChange != nil {
			o.OnPrefsChange(prefs.Clone())
		}
	}
	pad := finitePadding(o.Padding, [4]float32{theme.SpaceTight, theme.SpaceTight, theme.SpaceTight, theme.SpaceTight})
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceTight), s.Padding(pad[0], pad[1], pad[2], pad[3]))
	tok := paintutil.ObserveTheme(root)
	rtl := mount.WatchRTL(ui.Current(), root)
	reduced := motion.Reduced()
	active := ui.NewMemo(func() int { state.Track(); return prefs.ActiveViewFilterCount(nil) })

	cWeak := weak.Make(ui.Current())
	tr := func(key string, args map[string]any) string {
		return i18n.TextFor(i18n.ResolveLocaleIn(cWeak.Value()), key, args)
	}
	if !o.HideBottomBorder {
		root.Style(s.BorderWidth(0, 0, theme.BorderWidthBase, 0), s.BorderColor(func() s.Color { return tok.Get().Border.Hairline }))
	}
	title := ui.NewMemo(func() string {
		state.Track()
		if custom := strings.TrimSpace(prop.ReadText(o.Title)); custom != "" {
			return custom
		}
		if !prefs.AttentionOnly {
			return tr("workspaceNavProjects", nil)
		}
		var n int
		if o.AttentionCount != nil {
			n = o.AttentionCount()
		} else {
			n = AttentionCount(readProjects())
		}
		if n > 0 {
			return tr("workspaceNavPriorityCount", map[string]any{"count": n})
		}
		return tr("workspaceNavPriority", nil)
	})
	collapsedCount := ui.NewMemo(func() int {
		state.Track()
		if o.CollapsedCount != nil {
			return o.CollapsedCount()
		}
		n := len(readProjects())
		if n == 0 {
			return -1
		}
		return n
	})

	root.Children(func() {
		var trigger ui.Element
		var filterFocus mount.HandoffOnRemoval
		mountWorkspaceSectionHeader(state, prefs, readProjects, o, tok, reduced, rtl, active, title.Get, collapsedCount.Get, notify, &trigger, &filterFocus)
		mountWorkspaceSectionSearch(state, o, &trigger)
		mountWorkspaceSectionFilterBanner(state, prefs, o, tok, active, notify, &filterFocus)
	})
	return root
}

func mountWorkspaceSectionHeader(
	state *WorkspaceFilterState,
	prefs *WorkspacePrefs,
	readProjects func() []WorkspaceProject,
	o WorkspaceSectionBarOptions,
	tok ui.Reader[*theme.Tokens],
	reduced ui.Reader[bool],
	rtl ui.Reader[bool],
	active *ui.Memo[int],
	title func() string,
	collapsedCount func() int,
	notify func(),
	trigger *ui.Element,
	filterFocus *mount.HandoffOnRemoval,
) {
	row := ui.Box().Key("ws-bar-header").Style(s.Columns(s.Repeat(1, s.Fr(1))), s.Width(s.Fill), s.MinWidth(0), s.Height(30), paintutil.ControlRadius(tok))
	hovered := ui.NewSignal(false).OwnedWrite()
	row.OnHover(hovered.Set)
	collapsed := func() bool { state.Track(); return prefs.SectionCollapsed }
	row.Children(func() {
		var head ui.Element
		var manage ui.Element
		focused := ui.NewSignal(false)
		visible := func() bool { return hovered.Get() || focused.Get() }
		if o.Collapsible {
			head = button.Button(title, button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}, Content: func() {}}).Style(s.ColumnStart(1), s.RowStart(1), s.Width(s.Fill), s.Height(30), s.Padding(0)).Expanded(func() bool { return !collapsed() })
			mount.BindGuardedClick(head, nil, func() { prefs.SectionCollapsed = !prefs.SectionCollapsed; notify() })
			head.OnFocus(focused.Set)
			row.Style(s.Dynamic(func() s.Attr {
				if !hovered.Get() {
					return s.Attr{}
				}
				t := tok.Get()
				if t.Traits.StrokeElevation {
					return s.Of(s.BorderWidth(theme.BorderWidthBase), s.BorderColor(t.Action.GhostBorderHover))
				}
				return s.Background(t.Action.GhostHover)
			}))
		}
		face := ui.Row().Key("ws-bar-content").Style(s.ColumnStart(1), s.RowStart(1), s.Width(s.Fill), s.MinWidth(0), s.Height(30), s.PaddingStart(theme.SpaceTight), s.PaddingEnd(1), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(theme.SpaceMicro))
		if o.Collapsible {
			face.HitTest(sectionStripPassThrough)
		}
		face.Children(func() {
			left := ui.Row().Style(s.MinWidth(0), s.Shrink(1), s.Align(s.Center), s.Gap(theme.SpaceMicro))
			if o.Collapsible {
				left.HitTest(sectionStripPassThrough)
			}
			left.Children(func() {
				caption := func() float32 { return tok.Get().Typography.Caption }
				text := ui.Text(title).Style(s.FontSize(caption), s.FontWeight(600), s.TextColor(func() s.Color {
					if o.Collapsible && visible() {
						return tok.Get().Text.Primary
					}
					return tok.Get().Text.Secondary
				}), s.SingleLine(true), s.Ellipsis("…"))
				if o.Collapsible {
					text.IgnoreInput(true).AccessHidden(true)
					ink := func() s.Color {
						if visible() {
							return tok.Get().Text.Muted
						}
						return tok.Get().Text.Faint
					}
					ui.Box().Key("ws-bar-chev").Style(s.Width(theme.IconMicro), s.Height(theme.IconMicro), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Opacity(func() float32 {
						if collapsed() || visible() {
							return 1
						}
						return 0
					})).IgnoreInput(true).AccessHidden(true).Children(func() {
						chevron(func() bool { return !collapsed() }, reduced, rtl, theme.IconMicro, ink)
					})
					ui.Show(func() bool { return collapsed() && collapsedCount() >= 0 }, func() {
						ui.Text(func() string { return strconv.Itoa(collapsedCount()) }).Style(s.FontSize(caption), s.FontFeatures("tnum"), s.TextColor(ink), s.SingleLine(true), s.NoShrink(true)).IgnoreInput(true).AccessHidden(true)
					})
				}
				if o.OnManage != nil {
					cWeak := weak.Make(ui.Current())
					label := func() string {
						if t := strings.TrimSpace(prop.ReadText(o.ManageLabel)); t != "" {
							return t
						}
						return i18n.TextFor(i18n.ResolveLocaleIn(cWeak.Value()), "workspaceNavManageProjects", nil)
					}
					manage = button.IconButton(label, icons.ArrowUpRight(), button.Style{Variant: button.Quiet, Size: button.Compact}).Tooltip(label)
					mount.BindGuardedClick(manage, nil, o.OnManage)
					manage.OnFocus(focused.Set).Style(s.Opacity(func() float32 {
						if visible() {
							return 1
						}
						return 0
					}))
					dimQuietSectionButton(manage, tok, nil)
					if o.Collapsible {
						head.OnShortcut(0, ui.KeyTab, func() { manage.Focus(ui.FocusOptions{FocusVisible: true}) })
						manage.OnShortcut(ui.Shift, ui.KeyTab, func() { head.Focus(ui.FocusOptions{FocusVisible: true}) })
					}
				}
			})
			actions := ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(theme.SpaceHairline))
			if o.Collapsible {
				actions.HitTest(sectionStripPassThrough)
			}
			actions.Children(func() {
				if !o.HideSearchButton {
					searchActive := func() bool { state.Track(); return state.SearchOpen || strings.TrimSpace(state.SearchQuery) != "" }
					label := localized("workspaceNavSearch")
					ui.DynamicOn(func() button.Variant {
						if searchActive() {
							return button.Neutral
						}
						return button.Quiet
					}, func(v button.Variant) {
						b := button.Button(label, button.Options{Icon: icons.Search, Style: button.Style{Variant: v, Size: button.Small, IconOnly: true}}).Tooltip(label)
						mount.BindGuardedClick(b, nil, func() {
							if state.SearchOpen {
								state.ClearSearch()
							} else {
								state.SearchOpen = true
								state.Invalidate()
							}
						})
						*trigger = b
						ui.OnCleanup(func() {
							if *trigger == b {
								*trigger = ui.Element{}
							}
						})
						dimQuietSectionButton(b, tok, searchActive)
					})
				}
				open := ui.NewSignal(state.ViewMenuOpen).OwnedWrite()
				ui.Watch(func() bool { state.Track(); return state.ViewMenuOpen }, func(v, _ bool) { open.Set(v) })
				publishOpen := func(v bool) {
					if state.ViewMenuOpen != v {
						state.ViewMenuOpen = v
						state.Invalidate()
					}
				}
				ui.Watch(open.Get, func(v, _ bool) { publishOpen(v) })
				ui.OnCleanup(func() { publishOpen(false) })
				viewActive := ui.NewMemo(func() bool {
					if open.Get() {
						return true
					}
					state.Track()
					hidden := 0
					if len(prefs.HiddenProjects) > 0 {
						hidden = prefs.HiddenProjectCount(readProjects())
					}
					return isWorkspaceViewModified(*prefs, active.Get(), hidden, o.DisplayControls)
				})
				label := localized("workspaceNavViewMenu")
				menuBtn := menu.DropdownMenu(open, func() []menu.MenuGroup {
					state.Track()
					return workspaceViewMenuGroups(state, prefs, readProjects(), active.Get(), o, notify)
				}, menu.Options{
					Label: label, Placement: menu.BelowStart, Width: 264, MaxHeight: 520,
					Trigger:  button.Options{Icon: icons.ListFilter, Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true, Selected: viewActive.Get}},
					OnAction: func(id string) { handleWorkspaceViewMenuAction(prefs, id, o, notify) },
				})
				filterFocus.Bind(menuBtn)
				viewCtx := weak.Make(ui.Current())
				menuBtn.Tooltip(func() string {
					if n := active.Get(); n > 0 {
						return i18n.TextFor(i18n.ResolveLocaleIn(viewCtx.Value()), "workspaceNavViewMenuCount", map[string]any{"count": n})
					}
					return label()
				})
				menuBtn.Style(s.Dynamic(func() s.Attr {
					if open.Get() {
						if edge := tok.Get().SelectionOutline(); edge.A > 0 {
							return s.Of(s.BorderWidth(theme.BorderWidthBase), s.BorderColor(edge))
						}
					}
					return s.Attr{}
				}))
				dimQuietSectionButton(menuBtn, tok, viewActive.Get)
				add := func(key string, icon *ui.SVG, fn func()) {
					if fn != nil {
						l := localized(key)
						btn := button.Button(l, button.Options{Icon: func() *ui.SVG { return icon }, Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true}}).Tooltip(l)
						mount.BindGuardedClick(btn, nil, fn)
						dimQuietSectionButton(btn, tok, nil)
					}
				}
				add("workspaceNavNewProject", icons.FolderPlus(), o.OnNewProject)
				add("workspaceNavNewSession", icons.MessageSquarePlus(), o.OnNewSession)
			})
		})
	})
}

func mountWorkspaceSectionSearch(state *WorkspaceFilterState, o WorkspaceSectionBarOptions, trigger *ui.Element) {
	ui.Show(func() bool { state.Track(); return state.SearchOpen }, func() {
		query := ui.NewSignal(state.SearchQuery).OwnedWrite()
		ui.Watch(func() string { state.Track(); return state.SearchQuery }, func(q, _ string) { query.Set(q) })
		ui.Watch(query.Get, func(q, _ string) {
			if state.SearchQuery != q {
				state.SearchQuery = q
				state.Invalidate()
			}
		})
		searchRow := ui.Row().Key("ws-bar-search-row").Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceMicro))
		searchRow.OnShortcut(0, ui.KeyEscape, func() {
			state.ClearSearch()
			if trigger.Valid() {
				trigger.Focus()
			}
			if o.OnSearchDismissed != nil {
				o.OnSearchDismissed()
			}
		})
		searchRow.Children(func() {
			editor := input.SearchInput(query, input.SearchOptions{
				Label:              localized("workspaceNavSearch"),
				Placeholder:        localized("workspaceNavSearchPlaceholder"),
				ClearLabel:         localized("workspaceNavClearFilter"),
				Size:               button.Small,
				DisableEscapeClear: true,
			})
			editor.Element.OnKey(func(k ui.KeyEvent) bool {
				if k.Mods != 0 || (k.Key != ui.KeyDown && k.Key != ui.KeyEnter) || !editor.Focused() || editor.Composing() || sidebarcore.NormalizeQuery(query.Peek()) == "" || state == nil || state.searchKey == nil {
					return false
				}
				return state.searchKey(k)
			})
			editor.Focus()
		})
	})
}

func mountWorkspaceSectionFilterBanner(
	state *WorkspaceFilterState,
	prefs *WorkspacePrefs,
	o WorkspaceSectionBarOptions,
	tok ui.Reader[*theme.Tokens],
	active *ui.Memo[int],
	notify func(),
	filterFocus *mount.HandoffOnRemoval,
) {
	c := ui.Current()
	ui.Show(func() bool { return active.Get() > 0 }, func() {
		surface.Banner(surface.BannerOptions{
			Tone:       func() surface.BannerTone { return surface.BannerNeutral },
			Icon:       func() *ui.SVG { return icons.ListFilter() },
			Borderless: true,
			Message: func() string {
				return i18n.TextFor(i18n.ResolveLocaleIn(c), "workspaceNavActiveFilter", map[string]any{"count": active.Get()})
			},
			Actions: func() {
				ui.Spacer().Style(s.MinWidth(0))
				clearBtn := button.Button(localized("workspaceNavClearFilter"), button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Mini}}).Style(s.Padding(0, theme.SpaceMicro), paintutil.MicroSize(tok))
				filterFocus.Watch(clearBtn)
				mount.BindGuardedClick(clearBtn, nil, func() {
					state.ClearSearch()
					prefs.ClearFilters()
					notify()
					if o.OnClearFilters != nil {
						o.OnClearFilters()
					}
				})
			},
		}).Style(
			s.Width(s.Fill),
			s.Padding(theme.SpaceHairline, theme.SpaceTight),
			s.Radius(func() float32 { return tok.Get().Radius.Small }),
			s.Gap(theme.SpaceInline),
			s.Background(func() s.Color { return tok.Get().Surface.Inset }),
			s.BorderWidth(theme.BorderWidthBase),
			s.BorderColor(func() s.Color { return tok.Get().Border.Hairline }),
		)
	})
}

func localized(key string) func() string { return i18n.Live(ui.Current(), key) }

// WorkspaceEmptyFilterOptions configures [WorkspaceEmptyFilterFooter].
type WorkspaceEmptyFilterOptions struct {
	// Prefs binds persistent filter preferences cleared by the footer action.
	// Leave nil to fall back to state's internal copy.
	Prefs *WorkspacePrefs
	// Projects supplies the complete project list before filtering. The restore
	// action only reveals projects in this list. If nil, the footer can restore
	// all saved projects when visibility is the only restriction.
	Projects func() []WorkspaceProject
	// OnPrefsChange reports a cloned snapshot after a filter or visibility change.
	OnPrefsChange func(WorkspacePrefs)
	// OnClear is invoked after the user activates the footer's clear-filters action.
	OnClear func()
}

// WorkspaceEmptyFilterFooter renders the centered empty state shown when active
// filters or project visibility leave a [WorkspaceTree] empty. Restoring
// projects preserves the current session filters and search query.
// Passing a nil state emits a hidden zero-size placeholder and
// returns an empty element.
func WorkspaceEmptyFilterFooter(state *WorkspaceFilterState, o WorkspaceEmptyFilterOptions) ui.Element {
	if state == nil {
		ui.Box().Style(s.Position(s.Absolute), s.Width(0), s.Height(0)).Hidden(true).IgnoreInput(true).AccessHidden(true)
		return ui.Element{}
	}
	prefs := o.Prefs
	if prefs == nil {
		prefs = &state.fallbackPrefs
	}
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(theme.SpaceGroup), s.Gap(theme.SpaceTight), s.Align(s.Center))
	tok := paintutil.ObserveTheme(root)
	type emptyAction uint8
	const (
		clearFilters emptyAction = iota
		leaveAttention
		restoreProjects
	)
	action := func() emptyAction {
		state.Track()
		hasHidden := false
		if len(prefs.HiddenProjects) > 0 {
			if o.Projects != nil {
				projects := o.Projects()
				hidden := prefs.HiddenProjectCount(projects)
				if hidden > 0 && hidden == len(projects) {
					return restoreProjects
				}
				hasHidden = hidden > 0
			} else {
				hasHidden = sidebarcore.Prefs(*prefs).HasAnyHiddenProject()
				if hasHidden && strings.TrimSpace(state.SearchQuery) == "" && !prefs.HasActiveFilters(nil) {
					return restoreProjects
				}
			}
		}
		if sidebarcore.Prefs(*prefs).IsPureAttentionFilter(state.SearchQuery, hasHidden) {
			return leaveAttention
		}
		return clearFilters
	}
	return root.Children(func() {
		ui.DynamicOn(action, func(mode emptyAction) {
			message, label := "workspaceNavEmptyFilter", "workspaceNavClearFilter"
			switch mode {
			case restoreProjects:
				message, label = "workspaceNavAllProjectsHidden", "workspaceNavRestoreProjects"
			case leaveAttention:
				message, label = "workspaceNavEmptyAttention", "workspaceNavShowAllProjects"
			}
			ui.Text(localized(message)).Style(paintutil.CaptionSize(tok), paintutil.SecondaryText(tok))
			btn := button.Button(localized(label), button.Options{
				Icon:  icons.RotateCcw,
				Style: button.Style{Variant: button.Neutral, Size: button.Small},
			})
			mount.BindGuardedClick(btn, nil, func() {
				if mode != ui.Untrack(action) {
					return
				}
				switch mode {
				case restoreProjects:
					if o.Projects == nil {
						prefs.HiddenProjects = nil
					} else {
						prefs.ShowAllProjects(ui.Untrack(o.Projects))
					}
					state.Invalidate()
				case leaveAttention:
					prefs.AttentionOnly = false
					state.Invalidate()
				default:
					prefs.ClearFilters()
					state.ClearSearch()
				}
				if o.OnPrefsChange != nil {
					o.OnPrefsChange(prefs.Clone())
				}
				if mode != restoreProjects && o.OnClear != nil {
					o.OnClear()
				}
			})
		})
	})
}

func dimQuietSectionButton(b ui.Element, tok ui.Reader[*theme.Tokens], active func() bool) {
	b.Style(s.Dynamic(func() s.Attr {
		if active != nil && active() {
			return s.Attr{}
		}
		t := tok.Get()
		return s.Of(s.TextColor(t.Text.Faint), s.Hover(s.TextColor(t.Text.Primary)), s.Pressed(s.TextColor(t.Text.Primary)), s.FocusVisible(s.TextColor(t.Text.Primary)))
	}))
}
