package sidebar_test

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
	"testing"
)

func TestSessionSidebarSelectionScopesOverflowAndCleanEmptyProject(t *testing.T) {
	projects := []sidebar.SessionProject{
		{
			ID: "p-main", Name: "studio-app", Directory: "/workspace/studio-app", Expanded: true,
			Sessions: []sidebar.SessionItem{
				{ID: "s1", Title: "会话一", Icon: brands.OpenAI(), Tone: status.SessionRunning, StatusText: "运行中"},
				{ID: "s2", Title: "会话二", Icon: brands.Claude(), Tone: status.SessionIdle},
				{ID: "s3", Title: "会话三", Icon: brands.Claude(), Tone: status.SessionUnread, Unread: true, StatusText: "未读"},
				{ID: "s4", Title: "studio-app-ui设计", Icon: brands.OpenAI(), Tone: status.SessionRunning},
				{ID: "s5", Title: "会话五", Icon: icons.Sparkles(), Tone: status.SessionWaiting, StatusText: "等待输入"},
				{ID: "s6", Title: "第六条折叠会话", Icon: brands.Kimi(), Tone: status.SessionIdle},
			},
		},
		{
			ID: "p-empty", Name: "infra-platform", Expanded: true,
			Sessions: []sidebar.SessionItem{},
		},
	}
	selected := "s4"
	scope := sidebar.ScopeAll
	searchOpen := false
	query := ""
	createdIn := ""
	menus := map[string]*menu.ActionMenuState{}
	lastAction := ""

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		sidebar.SessionSidebar(c, projects, sidebar.SessionSidebarOptions{
			Label:        "项目会话侧栏",
			SelectedID:   selected,
			Scope:        &scope,
			SearchOpen:   &searchOpen,
			SearchQuery:  &query,
			ArchiveLabel: "已归档",
			ArchiveCount: 78,
			OnSelect:     func(id string) { selected = id },
			OnNewInProject: func(projectID string) {
				createdIn = projectID
			},
			Trailing: func(c *ui.Context, id string, row ui.Element) {
				if menus[id] == nil {
					menus[id] = new(menu.ActionMenuState)
				}
				c.Key("actions")
				menu.ActionMenu(c, menus[id], menu.ActionMenuOptions{
					ObjectID: id, Title: id, TriggerLabel: "操作 · " + id, CancelLabel: "取消",
					ContextOnly: true,
					Actions: []menu.ActionItem{
						{ID: "rename", Label: "重命名", Invoke: func(orig string) { lastAction = "rename:" + orig }},
					},
				}, row)
			},
		}).Width(340).Height(890)
	}, 380, 940)

	// Top 5 sessions shown initially; 6th folded behind "全部会话 · 6".
	if tt.HasText("第六条折叠会话") || !tt.HasText("全部会话 · 6") {
		t.Fatal("expected 6th session folded behind show-all button initially")
	}
	// Empty project must not render defensive placeholder prose.
	if tt.HasText("暂无会话") || tt.HasText("在此新建会话") {
		t.Fatal("empty project rendered unexpected defensive placeholder prose")
	}
	if err := tt.Click("新建会话 · infra-platform"); err != nil {
		t.Fatal(err)
	}
	if createdIn != "p-empty" {
		t.Fatalf("expected create in p-empty, got %q", createdIn)
	}

	// Expanding "全部会话 · 6" reveals the 6th session.
	if err := tt.Click("全部会话 · 6 · studio-app"); err != nil {
		t.Fatal(err)
	}
	if !projects[0].ShowAll || !tt.HasText("第六条折叠会话") {
		t.Fatal("show-all did not reveal remaining sessions")
	}

	// Scope filtering to Unread leaves only s3.
	if err := tt.Click("未读"); err != nil {
		t.Fatal(err)
	}
	if scope != sidebar.ScopeUnread || !tt.HasText("会话三") || tt.HasText("会话二") {
		t.Fatal("unread scope did not filter sessions")
	}
	if err := tt.Click("全部"); err != nil {
		t.Fatal(err)
	}

	// Right-click ActionMenu works without selecting a different session or rendering ⋯.
	if err := tt.RightClick("会话三 · 未读"); err != nil {
		t.Fatal(err)
	}
	if selected != "s4" {
		t.Fatalf("right-click changed selected session to %q", selected)
	}
	if err := tt.Click("重命名"); err != nil {
		t.Fatal(err)
	}
	if lastAction != "rename:s3" {
		t.Fatalf("unexpected menu action: %q", lastAction)
	}
}

func TestSessionSidebarRevealsTemporaryNestedPaths(t *testing.T) {
	for _, mode := range []string{"query", "active", "unread", "selected"} {
		t.Run(mode, func(t *testing.T) {
			projects := []sidebar.SessionProject{{ID: "p", Name: "Project", Sessions: []sidebar.SessionItem{
				{ID: "parent", Title: "Parent", Children: []sidebar.SessionItem{
					{ID: "middle", Title: "Middle", Children: []sidebar.SessionItem{
						{ID: "child", Title: "Needle", Tone: status.SessionRunning, Unread: true},
					}},
				}},
			}}}
			scope, query, selected := sidebar.ScopeAll, "", ""
			switch mode {
			case "query":
				query = "needle"
			case "active":
				scope = sidebar.ScopeActive
			case "unread":
				scope = sidebar.ScopeUnread
			case "selected":
				selected = "child"
			}
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				sidebar.SessionSidebar(c, projects, sidebar.SessionSidebarOptions{Scope: &scope, SearchQuery: &query, SelectedID: selected}).Width(340).Height(850)
			}, 380, 900)
			if !tt.HasText("Needle") {
				t.Fatal("matching or selected descendant remained hidden")
			}
			parent := &projects[0].Sessions[0]
			if parent.Expanded || parent.Children[0].Expanded || projects[0].Expanded {
				t.Fatal("temporary reveal overwrote the host's folds")
			}
			scope, query, selected = sidebar.ScopeAll, "", ""
			tt.Frame()
			tt.Frame()
			if tt.HasText("Needle") {
				t.Fatal("temporary path remained visible after clearing its cause")
			}
			projects[0].Expanded = true
			parent.Expanded = true
			parent.Children[0].Expanded = true
			tt.Frame()
			if !tt.HasText("Needle") {
				t.Fatal("host disclosure no longer opens the subtree")
			}
		})
	}
}

func TestSessionSidebarPartialSnapshotsKeepHostLoadAction(t *testing.T) {
	for _, loaded := range []int{0, 1, 5, 6} {
		t.Run(fmt.Sprint(loaded), func(t *testing.T) {
			projects := []sidebar.SessionProject{{ID: "p", Name: "Project", Expanded: true, TotalCount: 20}}
			for i := 0; i < loaded; i++ {
				projects[0].Sessions = append(projects[0].Sessions, sidebar.SessionItem{ID: fmt.Sprint(i), Title: fmt.Sprintf("Session %d", i)})
			}
			calls := 0
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				sidebar.SessionSidebar(c, projects, sidebar.SessionSidebarOptions{OnShowAll: func(id string) {
					if id != "p" {
						t.Fatalf("load requested for %q", id)
					}
					calls++
				}}).Width(340).Height(850)
			}, 380, 900)
			for i := 0; i < 2; i++ {
				if err := tt.Click("全部会话 · 20 · Project"); err != nil {
					t.Fatal(err)
				}
				tt.Frame()
			}
			if calls != 2 || !projects[0].ShowAll {
				t.Fatalf("load intent lost: calls=%d", calls)
			}
			projects[0].TotalCount = loaded
			tt.Frame()
			if tt.HasText(fmt.Sprintf("全部会话 · %d", loaded)) {
				t.Fatal("load action survived a complete snapshot")
			}
		})
	}
}
