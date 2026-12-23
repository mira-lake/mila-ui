package sidebar_test

import (
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

func sampleFilterProjects() []sidebar.WorkspaceProject {
	return []sidebar.WorkspaceProject{
		{
			ID: "p-main", Label: "studio-app", Expanded: true,
			Worktrees: []sidebar.WorkspaceWorktree{
				{
					ID: "wt-main", Branch: "main", Primary: true, Expanded: true,
					Sessions: []sidebar.WorkspaceSession{
						{
							ID: "s-run", Title: "Running task", ProviderIcon: icons.Terminal(),
							Runtime: session.RuntimeAgent,
							Status:  sidebar.SessionStatus{Tone: session.Running},
						},
						{
							ID: "s-unread", Title: "Unread summary", ProviderIcon: icons.Sparkles(),
							Runtime: session.RuntimeAgent,
							Status:  sidebar.SessionStatus{Tone: session.Idle, Unread: true},
						},
					},
				},
				{
					ID: "wt-feat", Branch: "feat/urgent", Expanded: false,
					Sessions: []sidebar.WorkspaceSession{
						{
							ID: "s-wait", Title: "Approval needed", ProviderIcon: icons.Bot(),
							Runtime: session.RuntimeAgent, ActiveWorkers: 2,
							Status: sidebar.SessionStatus{Tone: session.Waiting},
						},
						{
							ID: "s-err", Title: "Build failure", ProviderIcon: icons.Terminal(),
							Runtime: session.RuntimeCLI,
							Status:  sidebar.SessionStatus{Tone: session.Error},
						},
					},
				},
				{
					ID: "wt-empty", Branch: "chore/empty", Expanded: false,
				},
			},
		},
		{
			ID: "p-notes", Label: "notes", Expanded: true,
			Sessions: []sidebar.WorkspaceSession{
				{
					ID: "s-hib", Title: "Archived draft", ProviderIcon: icons.Sparkles(),
					Runtime: session.RuntimeCLI,
					Status:  sidebar.SessionStatus{Tone: session.Hibernated},
				},
			},
		},
	}
}

func TestWorkspaceFilterStateAttentionAndFacets(t *testing.T) {
	projects := sampleFilterProjects()
	if got := sidebar.AttentionCount(projects); got != 3 {
		t.Fatalf("AttentionCount = %d, want 3 (unread + waiting + error)", got)
	}
	if !sidebar.HasUnreadSessions(projects) {
		t.Fatal("HasUnreadSessions = false, want true")
	}

	// Zero-value WorkspaceFilterState and WorkspacePrefs start unfiltered with all facets enabled.
	var st sidebar.WorkspaceFilterState
	var prefs sidebar.WorkspacePrefs
	vis, filtering := st.FilterProjects(projects, prefs)
	if filtering || len(vis) != 2 {
		t.Fatalf("zero FilterProjects = (len=%d, filtering=%v), want (2, false)", len(vis), filtering)
	}

	// AttentionOnly keeps only sessions needing attention, auto-opens matched collapsed worktrees,
	// and orders error -> waiting -> unread by default.
	prefs.AttentionOnly = true
	vis, filtering = st.FilterProjects(projects, prefs)
	if !filtering || len(vis) != 1 || len(vis[0].Worktrees) != 2 {
		t.Fatalf("AttentionOnly filtered projects = %+v (filtering=%v)", vis, filtering)
	}
	featWT := vis[0].Worktrees[1]
	if featWT.Open == nil || !*featWT.Open {
		t.Fatal("AttentionOnly did not open collapsed matching worktree via FilterOpenOverrides")
	}
	if len(featWT.Sessions) != 2 || featWT.Sessions[0].ID != "s-err" || featWT.Sessions[1].ID != "s-wait" {
		t.Fatalf("AttentionOnly urgency order = %+v, want [s-err, s-wait]", featWT.Sessions)
	}

	// Collapsing a matched worktree under AttentionOnly persists across rebuilds.
	*featWT.Open = false
	vis2, _ := st.FilterProjects(projects, prefs)
	if vis2[0].Worktrees[1].Open == nil || *vis2[0].Worktrees[1].Open {
		t.Fatal("collapsed FilterOpenOverrides did not persist across rebuild")
	}

	// ClearSearch + ClearFilters resets attention mode, search, and all facets.
	st.SearchOpen = true
	st.SearchQuery = "approval"
	prefs.HideHibernated = true
	prefs.HideEmptyWorktrees = true
	st.ClearSearch()
	prefs.ClearFilters()
	if prefs.AttentionOnly || st.SearchOpen || st.SearchQuery != "" || prefs.HideHibernated || prefs.HideEmptyWorktrees {
		t.Fatalf("ClearFilters left stale state: st=%+v prefs=%+v", st, prefs)
	}

	// Sorting preserves caller-supplied external Open pointers instead of overwriting with &Expanded.
	extProjOpen, extWTOpen := true, true
	extProjects := []sidebar.WorkspaceProject{{
		ID: "p-ext", Label: "ext", Expanded: false, Open: &extProjOpen,
		Worktrees: []sidebar.WorkspaceWorktree{{
			ID: "wt-ext", Branch: "main", Expanded: false, Open: &extWTOpen,
			Sessions: []sidebar.WorkspaceSession{
				{ID: "b", Title: "Beta", Status: sidebar.SessionStatus{Tone: session.Idle}},
				{ID: "a", Title: "Alpha", Status: sidebar.SessionStatus{Tone: session.Idle}},
			},
		}},
	}}
	prefs.Sort = sidebar.WorkspaceSortName
	sorted, _ := st.FilterProjects(extProjects, prefs)
	if len(sorted) != 1 || sorted[0].Open != &extProjOpen || sorted[0].Worktrees[0].Open != &extWTOpen {
		t.Fatal("sorting replaced caller-supplied Open pointers with &Expanded")
	}
	if sorted[0].Worktrees[0].Sessions[0].ID != "a" {
		t.Fatalf("name sort order = %q first, want a", sorted[0].Worktrees[0].Sessions[0].ID)
	}
	prefs.Sort = ""

	// Single status group filter must not leak uncategorized tones.
	allTones := []sidebar.WorkspaceProject{{
		ID: "p-tones", Label: "tones", Expanded: true,
		Sessions: []sidebar.WorkspaceSession{
			{ID: "t-run", Title: "run", Status: sidebar.SessionStatus{Tone: session.Running}},
			{ID: "t-agents", Title: "agents", Status: sidebar.SessionStatus{Tone: session.Agents}},
			{ID: "t-wait", Title: "wait", Status: sidebar.SessionStatus{Tone: session.Waiting}},
			{ID: "t-int", Title: "int", Status: sidebar.SessionStatus{Tone: session.Interrupting}},
			{ID: "t-err", Title: "err", Status: sidebar.SessionStatus{Tone: session.Error}},
			{ID: "t-idle", Title: "idle", Status: sidebar.SessionStatus{Tone: session.Idle}},
			{ID: "t-unread", Title: "unread", Status: sidebar.SessionStatus{Tone: session.Unread}},
			{ID: "t-hib", Title: "hib", Status: sidebar.SessionStatus{Tone: session.Hibernated}},
			{ID: "t-off", Title: "off", Status: sidebar.SessionStatus{Tone: session.Offline}},
			{ID: "t-unk", Title: "unk", Status: sidebar.SessionStatus{Tone: session.Unknown}},
			{ID: "t-zero", Title: "zero", Status: sidebar.SessionStatus{}},
		},
	}}
	// Unfiltered keeps every tone including Offline, Unknown, and zero value.
	allVis, _ := st.FilterProjects(allTones, prefs)
	if len(allVis) != 1 || len(allVis[0].Sessions) != 11 {
		t.Fatalf("unfiltered tone count = %d, want 11", len(allVis[0].Sessions))
	}
	// Hibernated-only must match ONLY SessionHibernated.
	prefs.SetStatusIncluded(sidebar.WorkspaceStatusRunning, false)
	prefs.SetStatusIncluded(sidebar.WorkspaceStatusWaiting, false)
	prefs.SetStatusIncluded(sidebar.WorkspaceStatusIdle, false)
	hibOnly, _ := st.FilterProjects(allTones, prefs)
	if len(hibOnly) != 1 || len(hibOnly[0].Sessions) != 1 || hibOnly[0].Sessions[0].ID != "t-hib" {
		t.Fatalf("hibernated-only matched %+v, want only [t-hib]", hibOnly)
	}
	// Running-only matches Running + Agents.
	prefs.SetStatusIncluded(sidebar.WorkspaceStatusRunning, true)
	prefs.SetStatusIncluded(sidebar.WorkspaceStatusHibernated, false)
	runOnly, _ := st.FilterProjects(allTones, prefs)
	if len(runOnly) != 1 || len(runOnly[0].Sessions) != 2 {
		t.Fatalf("running-only matched %+v, want [t-run, t-agents]", runOnly)
	}
	// Waiting-only matches Waiting + Interrupting + Error.
	prefs.SetStatusIncluded(sidebar.WorkspaceStatusRunning, false)
	prefs.SetStatusIncluded(sidebar.WorkspaceStatusWaiting, true)
	waitOnly, _ := st.FilterProjects(allTones, prefs)
	if len(waitOnly) != 1 || len(waitOnly[0].Sessions) != 3 {
		t.Fatalf("waiting-only matched %+v, want [t-wait, t-int, t-err]", waitOnly)
	}
	// Idle-only matches Idle + Unread.
	prefs.SetStatusIncluded(sidebar.WorkspaceStatusWaiting, false)
	prefs.SetStatusIncluded(sidebar.WorkspaceStatusIdle, true)
	idleOnly, _ := st.FilterProjects(allTones, prefs)
	if len(idleOnly) != 1 || len(idleOnly[0].Sessions) != 2 {
		t.Fatalf("idle-only matched %+v, want [t-idle, t-unread]", idleOnly)
	}

	// PruneHiddenProjects drops stale IDs and normalizes empty maps to nil.
	prefs.SetProjectVisible("stale-proj", false)
	prefs.PruneHiddenProjects(projects)
	if prefs.HiddenProjects != nil {
		t.Fatalf("PruneHiddenProjects did not remove stale project ID: %+v", prefs.HiddenProjects)
	}
}

func TestWorkspaceHiddenProjectScope(t *testing.T) {
	projects := []sidebar.WorkspaceProject{{ID: "current", Label: "Current"}}
	var st sidebar.WorkspaceFilterState
	prefs := sidebar.WorkspacePrefs{HiddenProjects: map[string]bool{"other": true}}
	var host *ui.Context
	tt := testkit.New(t, func() {
		host = ui.Current()
		ui.Column().Style(style.Width(300)).Children(func() {
			sidebar.WorkspaceSectionBar(&st, projects, sidebar.WorkspaceSectionBarOptions{Prefs: &prefs})
			ui.Show(func() bool { st.Track(); return prefs.AttentionOnly }, func() {
				sidebar.WorkspaceEmptyFilterFooter(&st, sidebar.WorkspaceEmptyFilterOptions{
					Prefs:    &prefs,
					Projects: func() []sidebar.WorkspaceProject { return projects },
				})
			})
		})
	}, testkit.WithSize(460, 720), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("zh-Hans")
	tt.Frame()
	trigger, ok := tt.AccessByRole(ui.RoleMenuButton, "视图与筛选")
	if !ok {
		t.Fatal("missing view menu")
	}
	if trigger.Checked {
		t.Error("an unlisted project highlighted the view menu")
	}
	tt.ClickAt(trigger.Bounds.Center())
	tt.Advance(200 * time.Millisecond)
	if !st.ViewMenuOpen {
		t.Fatal("view menu did not open")
	}
	if _, ok := tt.AccessByRole(ui.RoleMenuItem, "重置"); ok {
		t.Error("an unlisted project exposed a reset action")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	host.Post(func() {
		prefs.AttentionOnly = true
		st.Invalidate()
	})
	tt.Frame()
	if !tt.HasText("暂无需要关注的会话") || tt.HasText("清空筛选") {
		t.Error("an unlisted project changed the attention-only empty state")
	}
}

func TestWorkspaceRestoreEmptyProjectID(t *testing.T) {
	for _, name := range []string{"catalog", "fallback"} {
		t.Run(name, func(t *testing.T) {
			var st sidebar.WorkspaceFilterState
			prefs := sidebar.WorkspacePrefs{HiddenProjects: map[string]bool{"": true}}
			opts := sidebar.WorkspaceEmptyFilterOptions{Prefs: &prefs}
			if name == "catalog" {
				opts.Projects = func() []sidebar.WorkspaceProject { return []sidebar.WorkspaceProject{{Label: "Untitled"}} }
			}
			tt := testkit.New(t, func() { sidebar.WorkspaceEmptyFilterFooter(&st, opts) },
				testkit.WithSize(320, 160), testkit.WithReduceMotion(true)).Tester
			tt.SetLocale("zh-Hans")
			tt.Frame()
			restore, ok := tt.AccessByRole(ui.RoleButton, "显示全部项目")
			if !ok {
				t.Fatal("missing recovery for a saved empty project ID")
			}
			tt.ClickAt(restore.Bounds.Center())
			tt.Frame()
			if !prefs.IsProjectVisible("") || tt.HasText("所有项目均已隐藏") {
				t.Fatal("a saved empty project ID remained hidden")
			}
		})
	}
}

func TestWorkspaceSectionBarAndEmptyFooter(t *testing.T) {
	projects := sampleFilterProjects()
	var st sidebar.WorkspaceFilterState
	var prefs sidebar.WorkspacePrefs
	hideSearch := false
	newProjClicks, newSessClicks := 0, 0

	var host *ui.Context
	var layout hostChanges
	tt := testkit.New(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		host = ui.Current()
		ui.Column().Style(style.Width(280), style.Height(420)).Children(func() {
			ui.Dynamic(func() {
				layout.track()
				sidebar.WorkspaceSectionBar(&st, projects, sidebar.WorkspaceSectionBarOptions{
					HideSearchButton: hideSearch,
					Prefs:            &prefs,
					DisplayControls:  sidebar.WorkspaceDisplayControls{Worktrees: true},
					OnNewProject:     func() { newProjClicks++ },
					OnNewSession:     func() { newSessClicks++ },
				})
			})
			ui.Show(func() bool {
				st.Track()
				vis, filtering := st.FilterProjects(projects, prefs)
				return filtering && len(vis) == 0
			}, func() {
				sidebar.WorkspaceEmptyFilterFooter(&st, sidebar.WorkspaceEmptyFilterOptions{
					Prefs: &prefs,
				})
			})
		})
	}, testkit.WithoutTheme(), testkit.WithSize(360, 460), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("zh-Hans")
	tt.Frame()

	// Default shows search button; clicking focuses search editor and Escape closes + restores trigger focus.
	searchBtn, ok := tt.AccessByRole(ui.RoleButton, "快速搜索")
	if !ok {
		t.Fatal("missing default quick search button in WorkspaceSectionBar")
	}
	tt.ClickAt(ui.Point{X: searchBtn.Bounds.X + searchBtn.Bounds.W/2, Y: searchBtn.Bounds.Y + searchBtn.Bounds.H/2})
	tt.Frame()
	if !st.SearchOpen || !tt.Focused("快速搜索") {
		t.Fatalf("opening search did not focus input editor: open=%v focused=%v", st.SearchOpen, tt.Focused("快速搜索"))
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Frame()
	if st.SearchOpen {
		t.Fatal("Escape inside focused search input did not close search")
	}
	if !tt.Focused("快速搜索") {
		t.Fatal("closing search via Escape did not restore focus to search trigger button")
	}

	hideSearch = true
	layout.publish()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "快速搜索"); ok {
		t.Fatal("HideSearchButton: true still rendered search button")
	}

	// AttentionOnly switches section heading to Priority with live count.
	prefs.AttentionOnly = true
	host.Post(st.Invalidate)
	tt.Frame()
	if !tt.HasText("待关注 · 3") {
		t.Fatal("AttentionOnly did not update section bar heading to 待关注 · 3")
	}

	// With no catalog getter, clear the attention filter first and then offer
	// an explicit recovery action for the remaining visibility preference.
	for _, p := range projects {
		prefs.SetProjectVisible(p.ID, false)
	}
	host.Post(st.Invalidate)
	tt.Frame()
	if !tt.HasText("当前筛选条件下没有匹配的会话") {
		t.Fatal("combined AttentionOnly + hidden projects wrongly rendered pure-attention empty copy")
	}
	clearCombo, ok := tt.AccessByRole(ui.RoleButton, "清空筛选")
	if !ok {
		t.Fatal("combined empty footer missing 清空筛选 button")
	}
	tt.ClickAt(ui.Point{X: clearCombo.Bounds.X + clearCombo.Bounds.W/2, Y: clearCombo.Bounds.Y + clearCombo.Bounds.H/2})
	tt.Frame()
	if prefs.AttentionOnly || prefs.HiddenProjectCount(projects) != len(projects) {
		t.Fatalf("clearing attention changed project visibility: %+v", prefs)
	}
	restore, ok := tt.AccessByRole(ui.RoleButton, "显示全部项目")
	if !ok || !tt.HasText("所有项目均已隐藏") || tt.HasText("清空筛选") {
		t.Fatalf("missing distinct project recovery action: %v", tt.Texts())
	}
	tt.ClickAt(restore.Bounds.Center())
	tt.Frame()
	if prefs.HiddenProjectCount(projects) != 0 || tt.HasText("所有项目均已隐藏") {
		t.Fatal("project recovery did not restore the list")
	}
	prefs.AttentionOnly = true

	// Empty attention view renders dedicated attention empty copy and return button.
	projects = []sidebar.WorkspaceProject{{
		ID: "p-idle", Label: "clean", Expanded: true,
		Sessions: []sidebar.WorkspaceSession{{
			ID: "s-idle", Title: "Quiet", Status: sidebar.SessionStatus{Tone: session.Idle},
		}},
	}}
	layout.publish()
	host.Post(st.Invalidate)
	tt.Frame()
	if !tt.HasText("暂无需要关注的会话") {
		t.Fatal("empty attention state missing dedicated message")
	}
	retBtn, ok := tt.AccessByRole(ui.RoleButton, "查看全部项目")
	if !ok {
		t.Fatal("empty attention state missing return button")
	}
	tt.ClickAt(ui.Point{X: retBtn.Bounds.X + retBtn.Bounds.W/2, Y: retBtn.Bounds.Y + retBtn.Bounds.H/2})
	tt.Frame()
	if prefs.AttentionOnly {
		t.Fatal("clicking 查看全部项目 did not turn off AttentionOnly")
	}

	// Action buttons fire callbacks.
	if err := tt.Click("新建项目"); err != nil {
		t.Fatalf("click new project: %v", err)
	}
	if err := tt.Click("新建会话"); err != nil {
		t.Fatalf("click new session: %v", err)
	}
	tt.Frame()
	if newProjClicks != 1 || newSessClicks != 1 {
		t.Fatalf("action counts = (%d, %d), want (1, 1)", newProjClicks, newSessClicks)
	}
}

func TestWorkspaceSectionBarCollapsibleAndManageHover(t *testing.T) {
	projects := sampleFilterProjects()
	var st sidebar.WorkspaceFilterState
	var prefs sidebar.WorkspacePrefs
	manageClicks := 0
	newProjClicks := 0

	tt := testkit.New(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		ui.Column().Style(style.Width(280), style.Height(120)).Children(func() {
			sidebar.WorkspaceSectionBar(&st, projects, sidebar.WorkspaceSectionBarOptions{
				HideSearchButton: true,
				Prefs:            &prefs,
				Collapsible:      true,
				OnManage:         func() { manageClicks++ },
				OnNewProject:     func() { newProjClicks++ },
			})
		})
	}, testkit.WithoutTheme(), testkit.WithSize(320, 160), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("zh-Hans")
	tt.Frame()

	collapseBtn, ok := tt.AccessByRole(ui.RoleButton, "项目")
	if !ok || !collapseBtn.Expanded {
		t.Fatalf("expected expanded collapse toggle for 项目: ok=%v node=%+v", ok, collapseBtn)
	}
	// Collapse trigger spans the full section bar width (280 - 16 padding = 264 DIP).
	if collapseBtn.Bounds.W < 240 {
		t.Fatalf("expected full-row collapse trigger width >= 240, got %.1f", collapseBtn.Bounds.W)
	}

	// Hovering the header row reveals the manage button and clicking it does not collapse.
	tt.MoveTo(ui.Point{X: collapseBtn.Bounds.X + collapseBtn.Bounds.W/2, Y: collapseBtn.Bounds.Y + collapseBtn.Bounds.H/2})
	tt.Frame()
	manageBtn, ok := tt.AccessByRole(ui.RoleButton, "管理项目")
	if !ok {
		t.Fatal("missing hover-revealed 管理项目 button")
	}
	tt.ClickAt(ui.Point{X: manageBtn.Bounds.X + manageBtn.Bounds.W/2, Y: manageBtn.Bounds.Y + manageBtn.Bounds.H/2})
	tt.Frame()
	if manageClicks != 1 || prefs.SectionCollapsed {
		t.Fatalf("manage click state = (clicks=%d, collapsed=%v), want (1, false)", manageClicks, prefs.SectionCollapsed)
	}

	// Clicking a right-side action button does not collapse the section.
	newProjBtn, ok := tt.AccessByRole(ui.RoleButton, "新建项目")
	if !ok {
		t.Fatal("missing 新建项目 button")
	}
	tt.ClickAt(ui.Point{X: newProjBtn.Bounds.X + newProjBtn.Bounds.W/2, Y: newProjBtn.Bounds.Y + newProjBtn.Bounds.H/2})
	tt.Frame()
	if newProjClicks != 1 || prefs.SectionCollapsed {
		t.Fatalf("new project click state = (clicks=%d, collapsed=%v), want (1, false)", newProjClicks, prefs.SectionCollapsed)
	}

	// Clicking the empty middle of the full-width row toggles collapse and reveals item count.
	tt.ClickAt(ui.Point{X: collapseBtn.Bounds.X + collapseBtn.Bounds.W*0.55, Y: collapseBtn.Bounds.Y + collapseBtn.Bounds.H/2})
	tt.Frame()
	if !prefs.SectionCollapsed {
		t.Fatal("clicking middle of full-row header did not collapse section")
	}
	collapseBtn, ok = tt.AccessByRole(ui.RoleButton, "项目")
	if !ok || collapseBtn.Expanded {
		t.Fatalf("expected collapsed state on 项目 button: ok=%v node=%+v", ok, collapseBtn)
	}
	if !tt.HasText("2") {
		t.Fatal("collapsed section did not display muted project count")
	}

	// Explicit non-nil CollapsedCount pointing to 0 (such as an active filter with 0 matches)
	// must display 0 rather than falling back to len(projects).
	zeroPrefs := sidebar.WorkspacePrefs{SectionCollapsed: true}
	zeroCount := 0
	ttZero := testkit.New(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		ui.Column().Style(style.Width(280), style.Height(120)).Children(func() {
			sidebar.WorkspaceSectionBar(&st, projects, sidebar.WorkspaceSectionBarOptions{
				HideSearchButton: true,
				Prefs:            &zeroPrefs,
				Collapsible:      true,
				CollapsedCount:   func() int { return zeroCount },
			})
		})
	}, testkit.WithoutTheme(), testkit.WithSize(320, 160), testkit.WithReduceMotion(true)).Tester
	ttZero.SetLocale("zh-Hans")
	ttZero.Frame()
	if !ttZero.HasText("0") || ttZero.HasText("2") {
		t.Fatal("explicit CollapsedCount=&0 fell back to len(projects) instead of rendering 0")
	}
}

func TestSessionActionMenuItemsAndDispatch(t *testing.T) {
	var state menu.ActionMenuState
	tone := session.Idle
	unread := false
	var gotID string
	var gotAction sidebar.SessionMenuActionID
	var data hostChanges

	tt := testkit.New(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		row := ui.Box().Style(style.Width(220), style.Height(34)).Label("Session Row")

		sidebar.SessionActionMenu(&state, sidebar.SessionMenuOptions{
			ObjectID:    "s-1",
			Title:       prop.Str("Refactor layout"),
			Tone:        func() session.Tone { data.track(); return tone },
			Unread:      func() bool { data.track(); return unread },
			ContextOnly: true,
			OnAction: func(id string, action sidebar.SessionMenuActionID) {
				gotID = id
				gotAction = action
			},
		}, row)
	}, testkit.WithoutTheme(), testkit.WithSize(400, 420), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("zh-Hans")
	tt.Frame()

	rowBounds, ok := tt.Find("Session Row")
	if !ok {
		t.Fatal("missing Session Row target")
	}
	tt.RightClickAt(ui.Point{X: rowBounds.X + rowBounds.W/2, Y: rowBounds.Y + rowBounds.H/2})
	tt.Advance(200 * time.Millisecond)

	if !tt.HasText("休眠会话") || !tt.HasText("长按删除") {
		t.Fatal("SessionActionMenu did not open expected zh-Hans items")
	}
	markRead, ok := tt.AccessByRole(ui.RoleMenuItem, "标为已读")
	if !ok || !markRead.Disabled {
		t.Fatalf("MarkRead item for read session: ok=%v disabled=%v, want (true, true)", ok, markRead.Disabled)
	}
	forkItem, ok := tt.AccessByRole(ui.RoleMenuItem, "Fork 会话")
	if !ok {
		t.Fatal("missing Fork menu item")
	}
	tt.ClickAt(ui.Point{X: forkItem.Bounds.X + forkItem.Bounds.W/2, Y: forkItem.Bounds.Y + forkItem.Bounds.H/2})
	tt.Frame()
	if gotID != "s-1" || gotAction != sidebar.SessionActionFork {
		t.Fatalf("OnAction = (%q, %q), want (s-1, fork)", gotID, gotAction)
	}

	// Hibernated + Unread session switches Hibernate -> Resume and enables MarkRead.
	tone = session.Hibernated
	unread = true
	data.publish()
	tt.Frame()
	tt.RightClickAt(ui.Point{X: rowBounds.X + rowBounds.W/2, Y: rowBounds.Y + rowBounds.H/2})
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("唤醒会话") {
		t.Fatal("hibernated session did not switch label to 唤醒会话")
	}
	markRead, ok = tt.AccessByRole(ui.RoleMenuItem, "标为已读")
	if !ok || markRead.Disabled {
		t.Fatalf("MarkRead item for unread session: ok=%v disabled=%v, want (true, false)", ok, markRead.Disabled)
	}

	// Zero-value inline SessionActionMenu keeps a localized fallback trigger label.
	var inlineState menu.ActionMenuState
	ttInline := testkit.New(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))

		sidebar.SessionActionMenu(&inlineState, sidebar.SessionMenuOptions{}, ui.Element{})
	}, testkit.WithoutTheme(), testkit.WithSize(260, 120), testkit.WithReduceMotion(true)).Tester
	ttInline.SetLocale("zh-Hans")
	ttInline.Frame()
	if _, ok := ttInline.AccessByRole(ui.RoleMenuButton, "会话操作菜单"); !ok {
		t.Fatal("zero-value inline SessionActionMenu missing fallback accessible label 会话操作菜单")
	}
}

func TestNilWorkspaceControlsConsumePendingKeyAndAvoidFlexGap(t *testing.T) {
	projects := []sidebar.WorkspaceProject{{ID: "p1", Label: "Alpha"}}
	for _, tc := range []struct {
		name  string
		build func(s *sidebar.WorkspaceFilterState) ui.Element
	}{
		{
			name: "WorkspaceSectionBar",
			build: func(s *sidebar.WorkspaceFilterState) ui.Element {
				return sidebar.WorkspaceSectionBar(s, projects, sidebar.WorkspaceSectionBarOptions{})
			},
		},
		{
			name: "WorkspaceEmptyFilterFooter",
			build: func(s *sidebar.WorkspaceFilterState) ui.Element {
				return sidebar.WorkspaceEmptyFilterFooter(s, sidebar.WorkspaceEmptyFilterOptions{})
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state sidebar.WorkspaceFilterState
			active := ui.NewSignal(&state)
			var col, sib ui.Element
			var host *ui.Context
			var gotValid bool
			sibMounts := 0
			tt := testkit.New(t, func() {
				host = ui.Current()
				col = ui.Column().Key("host-col").Style(style.Width(style.Fill), style.Gap(20))
				col.Children(func() {

					ui.DynamicOn(active.Get, func(current *sidebar.WorkspaceFilterState) {
						gotEl := tc.build(current)
						gotValid = gotEl.Valid()
					})
					sib = ui.Box().Style(style.Width(style.Fill), style.Height(24))
					sibMounts++

				})

			}, testkit.WithoutTheme(), testkit.WithSize(360, 240), testkit.WithReduceMotion(true)).Tester
			tt.SetLocale("en")
			tt.Frame()
			tt.Frame()
			if sibMounts != 1 {
				t.Fatalf("frame 1: sibMounts=%d, want 1", sibMounts)
			}

			active.Set(nil)
			tt.Frame()
			tt.Frame()
			if gotValid {
				t.Fatalf("nil %s returned a valid element", tc.name)
			}
			if sibMounts != 1 {
				t.Fatalf("nil %s leaked pending key and remounted sibling: mounts=%d", tc.name, sibMounts)
			}
			sibBounds, colBounds := sib.LayoutBounds(), col.LayoutBounds()
			if sibBounds.Y != colBounds.Y {
				t.Fatalf("nil %s added flex gap above sibling: sib.Y=%v col.Y=%v", tc.name, sibBounds.Y, colBounds.Y)
			}

			host.Post(func() { active.Set(&state) })
			tt.Frame()
			tt.Frame()
			if sibMounts != 1 {
				t.Fatalf("restored %s remounted sibling: mounts=%d", tc.name, sibMounts)
			}
			if !gotValid {
				t.Fatalf("restored %s returned invalid element", tc.name)
			}
		})
	}
}

func TestWorkspaceSectionBarViewMenuBorderOnlyUnderStrongOutline(t *testing.T) {
	modes := []struct {
		name string
		mode theme.AppearanceMode
	}{
		{"light", theme.AppearanceLight},
		{"dark", theme.AppearanceDark},
		{"black", theme.AppearanceBlack},
	}
	for _, mc := range modes {
		mode := mc.mode
		t.Run(mc.name, func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tok := app.Tokens()
			projects := sampleFilterProjects()
			var st sidebar.WorkspaceFilterState
			var prefs sidebar.WorkspacePrefs

			h := testkit.New(t, func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(style.Width(280), style.Height(420), style.Background(tok.Surface.Canvas)).Children(func() {
					sidebar.WorkspaceSectionBar(&st, projects, sidebar.WorkspaceSectionBarOptions{
						Prefs:           &prefs,
						DisplayControls: sidebar.WorkspaceDisplayControls{Worktrees: true},
					})
				})
			}, testkit.WithoutTheme(), testkit.WithSize(360, 460), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()
			h.Frame()

			closedBtn, ok := h.AccessByRole(ui.RoleMenuButton, "View and filter")
			if !ok {
				t.Fatal("missing View and filter button")
			}
			closedCrop := testkit.CropRGBA(h.Image(), closedBtn.Bounds)

			h.ClickAt(closedBtn.Bounds.Center())
			h.MoveTo(ui.Point{})
			h.Frame()
			h.Frame()

			openBtn, ok := h.AccessByRole(ui.RoleMenuButton, "View and filter")
			if !ok {
				t.Fatal("missing View and filter button while open")
			}
			if openBtn.Bounds != closedBtn.Bounds {
				t.Fatalf("%s: View and filter bounds shifted on open: closed=%+v open=%+v", mc.name, closedBtn.Bounds, openBtn.Bounds)
			}
			// Sample the top-center perimeter pixel of the trigger while open:
			// Light/Dark (SelectionOutline alpha == 0) must not paint Selection.Border
			// or inject a layout border; OLED Pure Black (alpha > 0) draws Selection.Border.
			topPx := h.Image().RGBAAt(int(openBtn.Bounds.X+openBtn.Bounds.W/2), int(openBtn.Bounds.Y))
			selBorder := tok.Selection.Border
			nearSelBorder := func(a, b uint8) bool {
				if a > b {
					return a-b <= 12
				}
				return b-a <= 12
			}
			hasSelBorder := nearSelBorder(topPx.R, selBorder.R) && nearSelBorder(topPx.G, selBorder.G) && nearSelBorder(topPx.B, selBorder.B)
			if tok.SelectionOutline().A == 0 {
				if hasSelBorder {
					t.Fatalf("%s: opening View and filter painted Selection.Border #%02x%02x%02x when SelectionOutline alpha is 0",
						mc.name, topPx.R, topPx.G, topPx.B)
				}
				// Compare the icon glyph bounding box inside the button before vs after open:
				// an unintended layout border would shrink or shift the inner icon.
				chanDiff := func(a, b uint8) uint8 {
					if a > b {
						return a - b
					}
					return b - a
				}
				iconSpan := func(crop *image.RGBA) (minX, minY, maxX, maxY int) {
					b := crop.Bounds()
					faceBg := crop.RGBAAt(b.Min.X+3, b.Min.Y+3)
					minX, minY, maxX, maxY = b.Max.X, b.Max.Y, b.Min.X, b.Min.Y
					for y := b.Min.Y + 3; y < b.Max.Y-3; y++ {
						for x := b.Min.X + 3; x < b.Max.X-3; x++ {
							p := crop.RGBAAt(x, y)
							if chanDiff(p.R, faceBg.R) > 16 || chanDiff(p.G, faceBg.G) > 16 || chanDiff(p.B, faceBg.B) > 16 {
								if x < minX {
									minX = x
								}
								if y < minY {
									minY = y
								}
								if x > maxX {
									maxX = x
								}
								if y > maxY {
									maxY = y
								}
							}
						}
					}
					return minX, minY, maxX, maxY
				}
				openCrop := testkit.CropRGBA(h.Image(), openBtn.Bounds)
				cx1, cy1, cx2, cy2 := iconSpan(closedCrop)
				ox1, oy1, ox2, oy2 := iconSpan(openCrop)
				if ox2 < ox1 || oy2 < oy1 || cx1 != ox1 || cy1 != oy1 || cx2 != ox2 || cy2 != oy2 {
					t.Fatalf("%s: open View and filter icon span shifted (closed=%d,%d..%d,%d open=%d,%d..%d,%d)",
						mc.name, cx1, cy1, cx2, cy2, ox1, oy1, ox2, oy2)
				}
			} else if !hasSelBorder {
				t.Fatalf("%s: opening View and filter did not draw Selection.Border (top edge=#%02x%02x%02x, want #%02x%02x%02x)",
					mc.name, topPx.R, topPx.G, topPx.B, selBorder.R, selBorder.G, selBorder.B)
			}
		})
	}
}
