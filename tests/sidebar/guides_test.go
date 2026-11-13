package sidebar_test

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSessionTreeIndependentSelectionDisclosureAndKeyboard(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		t.Run(fmt.Sprint(rtl), func(t *testing.T) {
			projects := []sidebar.SessionProject{{ID: "p", Name: "Project", Expanded: true, Sessions: []sidebar.SessionItem{
				{ID: "parent", Title: "Coordinator", Expanded: true, Children: []sidebar.SessionItem{
					{ID: "agent", Title: "Agent", Children: []sidebar.SessionItem{{ID: "task", Title: "Task"}}},
					{ID: "review", Title: "Review"},
				}},
			}}}
			selected, calls := "parent", 0
			menus := map[string]*menu.ActionMenuState{}
			actedOn := ""
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				sidebar.SessionSidebar(c, projects, sidebar.SessionSidebarOptions{
					TreeGuides: true, SelectedID: selected, OnSelect: func(id string) { selected = id; calls++ },
					Trailing: func(c *ui.Context, id string, row ui.Element) {
						if menus[id] == nil {
							menus[id] = new(menu.ActionMenuState)
						}
						c.Key("actions")
						menu.ActionMenu(c, menus[id], menu.ActionMenuOptions{
							ObjectID: id, Title: id, ContextOnly: true,
							Actions: []menu.ActionItem{{ID: "inspect", Label: "Inspect session", Invoke: func(original string) { actedOn = original }}},
						}, row)
					},
				}).Width(300).Height(650)
			}, 320, 680)
			if rtl {
				tt.SetDirection(ui.RightToLeft)
			}
			if err := tt.Click("Agent"); err != nil {
				t.Fatal(err)
			}
			if selected != "agent" || projects[0].Sessions[0].Children[0].Expanded {
				t.Fatal("selecting a parent session changed disclosure")
			}
			forth, back := ui.KeyRight, ui.KeyLeft
			if rtl {
				forth, back = back, forth
			}
			tt.Key(0, forth)
			tt.Key(0, forth)
			if !tt.Focused("Task") || selected != "agent" {
				t.Fatal("native tree keys did not open and focus the nested task independently")
			}
			tt.Key(0, ui.KeyEnter)
			if selected != "task" || calls != 2 {
				t.Fatal("Enter did not select the original nested session")
			}
			if err := tt.RightClick("Task"); err != nil {
				t.Fatal(err)
			}
			if err := tt.Click("Inspect session"); err != nil {
				t.Fatal(err)
			}
			if actedOn != "task" || selected != "task" || calls != 2 {
				t.Fatal("nested object action lost its original ID or changed selection")
			}
			if err := tt.Click("Coordinator"); err != nil {
				t.Fatal(err)
			}
			row, _ := tt.AccessByRole(ui.RoleTreeItem, "Coordinator")
			x := row.Bounds.X + 10.5
			if rtl {
				x = row.Bounds.X + row.Bounds.W - 10.5
			}
			tt.ClickAt(x, row.Bounds.Y+row.Bounds.H/2)
			if projects[0].Sessions[0].Expanded || selected != "parent" || calls != 3 || tt.HasText("Task") {
				t.Fatal("disclosure arrow navigated or failed to fold the subtree")
			}
			tt.Key(0, forth)
			if !tt.HasText("Task") || !projects[0].Sessions[0].Children[0].Expanded {
				t.Fatal("reopening the parent lost nested disclosure")
			}
		})
	}
}

func TestSessionTreeFilterRequiresOneMatchingDescendant(t *testing.T) {
	projects := []sidebar.SessionProject{{ID: "p", Name: "Project", Expanded: true, Sessions: []sidebar.SessionItem{
		{ID: "parent", Title: "Needle parent", Children: []sidebar.SessionItem{
			{ID: "a", Title: "Unrelated active", Tone: status.SessionRunning},
			{ID: "b", Title: "Needle idle", Tone: status.SessionIdle},
		}},
	}}}
	scope, query := sidebar.ScopeActive, "needle"
	tt := ui.NewTester(func(c *ui.Context) {
		sidebar.SessionSidebar(c, projects, sidebar.SessionSidebarOptions{TreeGuides: true, Scope: &scope, SearchQuery: &query}).Width(300).Height(650)
	}, 320, 680)
	if tt.HasText("Needle parent") {
		t.Fatal("query and scope matched different sessions in one subtree")
	}
	projects[0].Sessions[0].Children[1].Tone = status.SessionRunning
	tt.Frame()
	if !tt.HasText("Needle parent") || !tt.HasText("Needle idle") || tt.HasText("Unrelated active") {
		t.Fatal("matching descendant did not reveal only its ancestor path")
	}
	if projects[0].Sessions[0].Expanded {
		t.Fatal("search changed the saved fold")
	}
}

func TestSessionTreeGuideGeometryAndEvidence(t *testing.T) {
	for _, width := range []int{280, 340} {
		for _, dark := range []bool{false, true} {
			for _, rtl := range []bool{false, true} {
				t.Run(fmt.Sprintf("%d/dark=%t/rtl=%t", width, dark, rtl), func(t *testing.T) {
					projects := []sidebar.SessionProject{{ID: "p", Name: "studio-app", Expanded: true, Sessions: []sidebar.SessionItem{
						{ID: "main", Title: "主会话 · 多代理协作", Expanded: true, Children: []sidebar.SessionItem{
							{ID: "agent", Title: "界面设计与交互", Expanded: true, Children: []sidebar.SessionItem{
								{ID: "task", Title: "层级布局与连接线 · 很长的任务标题", Tone: status.SessionRunning},
							}},
							{ID: "review", Title: "独立代码复核", Unread: true},
						}},
					}}}
					guides := true
					tt := ui.NewTester(func(c *ui.Context) {
						c.SetTheme(theme.Theme(dark))
						sidebar.SessionSidebar(c, projects, sidebar.SessionSidebarOptions{TreeGuides: guides, SelectedID: "task", ReduceMotion: true}).Width(float32(width)).Height(570)
					}, width, 570)
					if rtl {
						tt.SetDirection(ui.RightToLeft)
					}
					main, _ := tt.AccessByRole(ui.RoleTreeItem, "主会话 · 多代理协作")
					agent, _ := tt.AccessByRole(ui.RoleTreeItem, "界面设计与交互")
					review, _ := tt.AccessByRole(ui.RoleTreeItem, "独立代码复核 · 未读")
					if main.Level != 1 || agent.Level != 2 || review.Bounds.X != main.Bounds.X || review.Bounds.W != main.Bounds.W {
						t.Fatal("guide presentation changed native levels or full-width row targets")
					}
					// The final child ends its parent rail at the elbow. Compare
					// real raster output with guides disabled, away from all glyphs.
					x := review.Bounds.X + 10
					if rtl {
						x = review.Bounds.X + review.Bounds.W - 11
					}
					yTop, yBottom := int(review.Bounds.Y+3), int(review.Bounds.Y+review.Bounds.H-3)
					with := tt.Image()
					upper, lower := with.RGBAAt(int(x), yTop), with.RGBAAt(int(x), yBottom)
					if dir := os.Getenv("MILA_SIDEBAR_EVIDENCE"); dir != "" {
						path := filepath.Join(dir, fmt.Sprintf("agents-%d-dark-%t-rtl-%t.png", width, dark, rtl))
						file, err := os.Create(path)
						if err != nil {
							t.Fatal(err)
						}
						err = png.Encode(file, with)
						closeErr := file.Close()
						if err != nil || closeErr != nil {
							t.Fatalf("write evidence: %v / %v", err, closeErr)
						}
					}
					guides = false
					tt.Frame()
					without := tt.Image()
					if upper == without.RGBAAt(int(x), yTop) || lower != without.RGBAAt(int(x), yBottom) {
						t.Fatal("last-child connector is missing or continues below its elbow")
					}
				})
			}
		}
	}
}
