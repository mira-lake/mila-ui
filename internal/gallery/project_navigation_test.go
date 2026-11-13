package gallery

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestProjectNavigationCompositionAndEvidence(t *testing.T) {
	for _, width := range []int{390, 1440} {
		for _, dark := range []bool{false, true} {
			s := New()
			s.ComponentsOnly, s.Dark = true, dark
			s.RestoreBrowserLocation("#components/ProjectNavigation-01")
			tt := ui.NewTesterWith(s.View, width, 1000, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			d := &s.Sidebar.Forms[projectNavigationFormIndex]
			if !tt.HasText("studio-app") || !tt.HasText("侧栏留白与层级") {
				t.Fatal("project/conversation composition is absent")
			}
			if r, ok := tt.Find("studio-app"); ok {
				tt.Move(r.X+r.W/2, r.Y+r.H/2)
			} else {
				t.Fatal("project missing")
			}
			if err := tt.Click("新建会话 · studio-app"); err != nil {
				t.Fatal(err)
			}
			if d.Last != "new · project-studio" || !d.Nodes[0].Expanded || d.Changes != 0 {
				t.Fatal("project action folded or selected its row")
			}
			if r, ok := tt.Find("设计记录与整理"); ok {
				tt.Move(r.X+r.W/2, r.Y+r.H/2)
			} else {
				t.Fatal("conversation missing")
			}
			if err := tt.Click("归档 · 设计记录与整理"); err != nil {
				t.Fatal(err)
			}
			if d.Last != "archive · conversation-notes" || d.Selected != "conversation-spacing" || !d.Observations["conversation-notes"].Unread {
				t.Fatal("archive action changed selection or acknowledged unread")
			}
			if s.Sidebar.Previews[projectNavigationFormIndex].Last != "" {
				t.Fatal("detail actions leaked into the card preview")
			}
			original := d.Observations["conversation-guide"]
			delete(d.Observations, "conversation-guide")
			if err := tt.Click("docs-site"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if r, ok := tt.Find("使用指南"); ok {
				tt.Move(r.X+r.W/2, r.Y+r.H/2)
			} else {
				t.Fatalf("expanded=%t label=%q", d.Nodes[1].Expanded, d.ItemLabels["conversation-guide"])
			}
			if err := tt.Click("归档 · 使用指南"); err != nil {
				t.Fatal(err)
			}
			if d.Last != "archive · conversation-guide" || d.Selected != "conversation-spacing" {
				t.Fatal("a conversation without observations lost its archive action")
			}
			if _, ok := tt.Find("新建会话 · 使用指南"); ok {
				t.Fatal("unknown conversation exposed a project action")
			}
			if err := tt.Click("docs-site"); err != nil {
				t.Fatal(err)
			}
			d.Observations["conversation-guide"] = original
			tt.Frame()
			tt.Move(float32(width)-2, 60)
			shot(t, tt, fmt.Sprintf("project-list-%d-dark-%t-rest", width, dark))
			row, _ := tt.AccessByRole(ui.RoleTreeItem, "studio-app")
			tt.Move(row.Bounds.X+row.Bounds.W/2, row.Bounds.Y+row.Bounds.H/2)
			shot(t, tt, fmt.Sprintf("project-list-%d-dark-%t-project-hover", width, dark))
			r, ok := tt.Find("设计记录与整理")
			if !ok {
				t.Fatal("conversation missing after actions")
			}
			tt.Move(r.X+r.W/2, r.Y+r.H/2)
			shot(t, tt, fmt.Sprintf("project-list-%d-dark-%t-session-hover", width, dark))
			s.Close()
		}
	}
}

func TestProjectNavigationStatusPaintsWithoutRebuildAndStopsHidden(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ProjectNavigation-01")
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) { builds++; s.View(c) }, 1280, 900)
	tt.Advance(time.Second)
	before := builds
	tt.Advance(2 * time.Second)
	if builds != before || !tt.FramePending() {
		t.Fatal("the composed running status stopped or rebuilt the view")
	}
	s.RestoreBrowserLocation("#components/Sidebar-07")
	tt.Frame()
	tt.Advance(time.Second)
	before = builds
	tt.Advance(time.Second)
	if builds != before || tt.FramePending() {
		t.Fatal("hidden project list kept requesting frames")
	}
}
