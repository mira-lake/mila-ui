package gallery

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/status"
)

func clickChecklistSetting(t *testing.T, tt *ui.Tester, s *State, label string) {
	t.Helper()
	for range 12 {
		r, found := tt.Find(label)
		if found && r.Y > 110 && r.Y+r.H < 830 {
			mustClick(t, tt, label)
			return
		}
		if found && r.Y <= 110 {
			s.documentState().Scroll.Y -= 160
		} else {
			s.documentState().Scroll.Y += 160
		}
		tt.Frame()
	}
	t.Fatalf("checklist setting did not become visible: %s", label)
}

func TestTaskChecklistGalleryCompositionAndIndependentSettings(t *testing.T) {
	entry, ok := LookupCatalogID("task-checklist")
	if !ok || entry.Legacy || entry.NavigationGroup != "基础控件" || entry.NavigationModule != "任务清单" || entry.sections == nil {
		t.Fatal("task checklist is not discoverable as a scenario composition")
	}
	for _, width := range []int{390, 1440} {
		for _, dark := range []bool{false, true} {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly, s.Dark = true, dark
			s.RestoreBrowserLocation("#components/task-checklist")
			tt := ui.NewTester(s.View, width, 844)
			first, visible := tt.AccessByRole(ui.RoleStatus, "核对文案与图标，已完成")
			if !visible || first.Bounds.X < 0 || first.Bounds.X+first.Bounds.W > float32(width) || first.Bounds.Y+first.Bounds.H > 844 {
				t.Fatalf("first task not visible: %v", first.Bounds)
			}
			mustClick(t, tt, "查看：核对文案与图标")
			if s.TaskChecklist.Standard.LastID != "copy" || s.TaskChecklist.Standard.States[1] != status.StatusRunning {
				t.Fatal("view action changed task state or targeted another task")
			}
			clickChecklistSetting(t, tt, s, "显示说明：标准任务清单")
			clickChecklistSetting(t, tt, s, "标记当前项完成：标准任务清单")
			clickChecklistSetting(t, tt, s, "反转顺序：标准任务清单")
			d := &s.TaskChecklist.Standard
			if d.Details || !d.Reversed || d.States[1] != status.StatusDone || s.TaskChecklist.Narrow.States[1] != status.StatusRunning {
				t.Fatal("settings reset state, used visual order, or leaked into the narrow example")
			}
			o := checklistOptions(d, "zh-Hans", false)
			o.Action = func(string) {}
			code := checklistCode(o)
			if strings.Contains(code, "确认说明换行后") || !strings.Contains(code, `ID: "layout"`) || !strings.Contains(code, "Action: inspectOriginalTask") {
				t.Fatal("usage does not match changed layout/action settings")
			}
			if _, err := parser.ParseFile(token.NewFileSet(), "checklist.go", "package example\nfunc view(c *ui.Context) {\n"+code+"\n}", 0); err != nil {
				t.Fatal(err)
			}
			if width < 1200 {
				mustClick(t, tt, "本页目录")
			}
			mustClick(t, tt, "跳转到窄容器清单")
			tt.Frame()
			group, ok := tt.AccessByRole(ui.RoleGroup, "当前待办")
			if !ok || group.Bounds.W > 300 || group.Bounds.X+group.Bounds.W > float32(width)+1 {
				t.Fatalf("narrow composition exceeds its parent: %v", group.Bounds)
			}
			tt.SetLocale("en")
			if d.States[1] != status.StatusDone || !d.Reversed || !tt.HasText("This list: 1 of 4 completed") {
				t.Fatal("locale change reset state or missed translated native summary")
			}
		}
	}
}

func TestTaskChecklistDirectoryPreviewFitsItsRealSlot(t *testing.T) {
	s := New()
	defer s.Close()
	entry, _ := LookupCatalogID("task-checklist")
	for _, width := range []int{208, 310} {
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Size(float32(width), 152).Clip().Children(func() { s.browserPreview(c, entry) })
		}, width, 152)
		last, ok := tt.AccessByRole(ui.RoleStatus, "回看整体间距，等待中")
		if !ok || last.Bounds.H < 28 || last.Bounds.Y+last.Bounds.H > 152 {
			t.Fatalf("directory card clipped the second task at %d: %+v", width, last)
		}
	}
}

func TestTaskChecklistStepperProjectionUsesCurrentFactsAndDisabledActions(t *testing.T) {
	d := newStepperDemo(7)
	d.Reduced = true
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(360).Children(func() { renderStepper(c, 7, &d) })
	}, 390, 650)
	tt.SetLocale("en")
	first := d.Model.Items[0]
	label := stepCopy("en", "Inspect") + ": " + first.Title
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
	if d.InspectedID != first.ID || d.Model.Items[0].State != first.State || !tt.HasText("This list: 1 of 4 completed") {
		t.Fatal("projected action changed host state or lost the original task ID")
	}
	d.Disabled, d.InspectedID = true, ""
	tt.Frame()
	action, ok := tt.AccessByRole(ui.RoleButton, label)
	if !ok || !action.Disabled {
		t.Fatalf("projection did not inherit its returned group's disabled setting: %+v", action)
	}
	tt.ClickAt(action.Bounds.X+action.Bounds.W/2, action.Bounds.Y+action.Bounds.H/2)
	tt.Key(0, ui.KeyEnter)
	if d.InspectedID != "" {
		t.Fatal("disabled projection delivered an inspection")
	}
	d.Disabled, d.Details = false, false
	d.advance()
	tt.Frame()
	if !tt.HasText("This list: 2 of 4 completed") {
		t.Fatal("explicit host advance was not reflected in the checklist projection")
	}
	current := d.Model.Items[2]
	marker, ok := tt.AccessByRole(ui.RoleStatus, current.Title+", In progress")
	if !ok || marker.Description != "" {
		t.Fatalf("hidden projection detail was retained: %+v", marker)
	}
	if err := tt.Click(stepCopy("en", "Inspect") + ": " + current.Title); err != nil {
		t.Fatal(err)
	}
	if d.InspectedID != current.ID || d.Model.Items[2].State != status.StatusRunning {
		t.Fatal("updated projection activated another task or completed it")
	}
}
