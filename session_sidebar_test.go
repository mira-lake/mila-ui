package mila_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"github.com/mira-lake/mila-ui/icons"
	"github.com/mira-lake/mila-ui/icons/brands"
)

func TestSessionSidebarSelectionScopesOverflowAndCleanEmptyProject(t *testing.T) {
	projects := []mila.SessionProject{
		{
			ID: "p-main", Name: "workspace", Directory: "/workspace/workspace", Expanded: true,
			Sessions: []mila.SessionItem{
				{ID: "s1", Title: "会话一", Icon: brands.OpenAI(), Tone: mila.SessionRunning, StatusText: "运行中"},
				{ID: "s2", Title: "会话二", Icon: brands.Claude(), Tone: mila.SessionIdle},
				{ID: "s3", Title: "会话三", Icon: brands.Claude(), Tone: mila.SessionUnread, Unread: true, StatusText: "未读"},
				{ID: "s4", Title: "workspace-ui设计", Icon: brands.OpenAI(), Tone: mila.SessionRunning},
				{ID: "s5", Title: "会话五", Icon: icons.Sparkles(), Tone: mila.SessionWaiting, StatusText: "等待输入"},
				{ID: "s6", Title: "第六条折叠会话", Icon: brands.Kimi(), Tone: mila.SessionIdle},
			},
		},
		{
			ID: "p-empty", Name: "studio-soviet-territory", Expanded: true,
			Sessions: []mila.SessionItem{},
		},
	}
	selected := "s4"
	scope := mila.ScopeAll
	searchOpen := false
	query := ""
	createdIn := ""
	menus := map[string]*mila.ObjectMenuState{}
	lastAction := ""

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(mila.Theme(false))
		mila.SessionSidebar(c, projects, mila.SessionSidebarOptions{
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
					menus[id] = new(mila.ObjectMenuState)
				}
				c.Key("actions")
				mila.ObjectMenu(c, menus[id], mila.ObjectMenuOptions{
					ObjectID: id, Title: id, TriggerLabel: "操作 · " + id, CancelLabel: "取消",
					ContextOnly: true,
					Actions: []mila.ObjectAction{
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
	if err := tt.Click("新建会话 · studio-soviet-territory"); err != nil {
		t.Fatal(err)
	}
	if createdIn != "p-empty" {
		t.Fatalf("expected create in p-empty, got %q", createdIn)
	}

	// Expanding "全部会话 · 6" reveals the 6th session.
	if err := tt.Click("全部会话 · 6 · workspace"); err != nil {
		t.Fatal(err)
	}
	if !projects[0].ShowAll || !tt.HasText("第六条折叠会话") {
		t.Fatal("show-all did not reveal remaining sessions")
	}

	// Scope filtering to Unread leaves only s3.
	if err := tt.Click("未读"); err != nil {
		t.Fatal(err)
	}
	if scope != mila.ScopeUnread || !tt.HasText("会话三") || tt.HasText("会话二") {
		t.Fatal("unread scope did not filter sessions")
	}
	if err := tt.Click("全部"); err != nil {
		t.Fatal(err)
	}

	// Right-click ObjectMenu works without selecting a different session or rendering ⋯.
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
			projects := []mila.SessionProject{{ID: "p", Name: "Project", Sessions: []mila.SessionItem{
				{ID: "parent", Title: "Parent", Children: []mila.SessionItem{
					{ID: "middle", Title: "Middle", Children: []mila.SessionItem{
						{ID: "child", Title: "Needle", Tone: mila.SessionRunning, Unread: true},
					}},
				}},
			}}}
			scope, query, selected := mila.ScopeAll, "", ""
			switch mode {
			case "query":
				query = "needle"
			case "active":
				scope = mila.ScopeActive
			case "unread":
				scope = mila.ScopeUnread
			case "selected":
				selected = "child"
			}
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(mila.Theme(false))
				mila.SessionSidebar(c, projects, mila.SessionSidebarOptions{Scope: &scope, SearchQuery: &query, SelectedID: selected}).Width(340).Height(850)
			}, 380, 900)
			if !tt.HasText("Needle") {
				t.Fatal("matching or selected descendant remained hidden")
			}
			parent := &projects[0].Sessions[0]
			if parent.Expanded || parent.Children[0].Expanded || projects[0].Expanded {
				t.Fatal("temporary reveal overwrote the host's folds")
			}
			scope, query, selected = mila.ScopeAll, "", ""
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
			projects := []mila.SessionProject{{ID: "p", Name: "Project", Expanded: true, TotalCount: 20}}
			for i := 0; i < loaded; i++ {
				projects[0].Sessions = append(projects[0].Sessions, mila.SessionItem{ID: fmt.Sprint(i), Title: fmt.Sprintf("Session %d", i)})
			}
			calls := 0
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(mila.Theme(false))
				mila.SessionSidebar(c, projects, mila.SessionSidebarOptions{OnShowAll: func(id string) {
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
