package gallery

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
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
			doc := s.documentState()
			doc.Scroll.ScrollTo(0, doc.Scroll.Y()-160)
		} else {
			doc := s.documentState()
			doc.Scroll.ScrollTo(0, doc.Scroll.Y()+160)
		}
		tt.Frame()
	}
	t.Fatalf("checklist setting did not become visible: %s", label)
}

func TestTaskChecklistGalleryCompositionAndIndependentSettings(t *testing.T) {
	entry, ok := LookupCatalogID("task-checklist")
	if !ok || entry.Legacy || entry.NavigationGroup != "内容与集合" || entry.NavigationModule != "任务清单" || entry.sections == nil {
		t.Fatal("task checklist is not discoverable as a scenario composition")
	}
	for _, width := range []int{390, 1440} {
		for _, dark := range []bool{false, true} {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly, s.Dark = true, dark
			s.RestoreBrowserLocation("#components/task-checklist")
			tt := newGalleryTester(t, s.View, float32(width), 844)
			first, visible := tt.AccessByRole(ui.RoleStatus, "核对文案与图标，已完成")
			if !visible || first.Bounds.X < 0 || first.Bounds.X+first.Bounds.W > float32(width) || first.Bounds.Y+first.Bounds.H > 844 {
				t.Fatalf("first task not visible: %v", first.Bounds)
			}
			mustClick(t, tt, "查看：核对文案与图标")
			if s.TaskChecklist.Standard.LastID.Peek() != "copy" || (*s.TaskChecklist.Standard.States.Peek())[1] != status.StatusRunning {
				t.Fatal("view action changed task state or targeted another task")
			}
			clickChecklistSetting(t, tt, s, "显示说明：标准任务清单")
			clickChecklistSetting(t, tt, s, "标记当前项完成：标准任务清单")
			clickChecklistSetting(t, tt, s, "反转顺序：标准任务清单")
			d := &s.TaskChecklist.Standard
			if d.Details.Peek() || !d.Reversed.Peek() || (*d.States.Peek())[1] != status.StatusDone || (*s.TaskChecklist.Narrow.States.Peek())[1] != status.StatusRunning {
				t.Fatal("settings reset state, used visual order, or leaked into the narrow example")
			}
			o := checklistOptions(d, "zh-Hans", false)
			o.OnAction = func(string) {}
			code := checklistCode(o)
			if strings.Contains(code, "确认说明换行后") || !strings.Contains(code, `ID: "layout"`) || !strings.Contains(code, "Action: inspectOriginalTask") {
				t.Fatal("usage does not match changed layout/action settings")
			}
			if _, err := parser.ParseFile(token.NewFileSet(), "checklist.go", "package example\nfunc view() {\n"+code+"\n}", 0); err != nil {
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
			if (*d.States.Peek())[1] != status.StatusDone || !d.Reversed.Peek() || !tt.HasText("This list: 1 of 4 completed") {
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
		tt := newGalleryTester(t, func() {
			ui.Column().Style(style.Width(float32(width)), style.Height(152), style.Overflow(style.Clip)).Children(func() { s.browserPreview(entry) })
		}, float32(width), 152)
		last, ok := tt.AccessByRole(ui.RoleStatus, "回看整体间距，等待中")
		if !ok || last.Bounds.H < 28 || last.Bounds.Y+last.Bounds.H > 152 {
			t.Fatalf("directory card clipped the second task at %d: %+v", width, last)
		}
	}
}

func TestTaskChecklistStepperProjectionUsesCurrentFactsAndDisabledActions(t *testing.T) {
	d := newStepperDemo(7)
	d.Reduced.Set(true)
	tt := newGalleryTester(t, func() {
		ui.Column().Style(style.Width(360)).Children(func() { renderStepper(7, &d) })
	}, 390, 650)
	tt.SetLocale("en")
	first := d.Model.StepItems()[0]
	label := stepCopy("en", "Inspect") + ": " + first.Title
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
	if d.InspectedID.Peek() != first.ID || d.Model.StepItems()[0].State != first.State || !tt.HasText("This list: 1 of 4 completed") {
		t.Fatal("projected action changed host state or lost the original task ID")
	}
	d.Disabled.Set(true)
	d.InspectedID.Set("")
	tt.Frame()
	action, ok := tt.AccessByRole(ui.RoleButton, label)
	if !ok || !action.Disabled {
		t.Fatalf("projection did not inherit its returned group's disabled setting: %+v", action)
	}
	tt.ClickAt(action.Bounds.Center())
	tt.Key(0, ui.KeyEnter)
	if d.InspectedID.Peek() != "" {
		t.Fatal("disabled projection delivered an inspection")
	}
	d.Disabled.Set(false)
	d.Details.Set(false)
	d.advance()
	tt.Frame()
	if !tt.HasText("This list: 2 of 4 completed") {
		t.Fatal("explicit host advance was not reflected in the checklist projection")
	}
	current := d.Model.StepItems()[2]
	marker, ok := tt.AccessByRole(ui.RoleStatus, current.Title+", In progress")
	if !ok || marker.Description != "" {
		t.Fatalf("hidden projection detail was retained: %+v", marker)
	}
	if err := tt.Click(stepCopy("en", "Inspect") + ": " + current.Title); err != nil {
		t.Fatal(err)
	}
	if d.InspectedID.Peek() != current.ID || d.Model.StepItems()[2].State != status.StatusRunning {
		t.Fatal("updated projection activated another task or completed it")
	}
}

func TestTaskChecklistGalleryCopiedUsage(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/TaskChecklist-01")
	tt := newGalleryTester(t, s.View, 1440, 844)
	clickChecklistSetting(t, tt, s, "反转顺序：标准任务清单")
	clickChecklistSetting(t, tt, s, "复制：TaskChecklist-01 · Go")
	standard := tt.Clipboard()
	if standard == "" || !strings.Contains(standard, checklistDemoCode(&s.TaskChecklist.Standard, "zh-Hans", false)) {
		t.Fatal("copy missed the current reordered checklist")
	}
	tt.SetClipboard("")

	s.RestoreBrowserLocation("#components/TaskChecklist-02")
	tt.Frame()
	tt.SetLocale("en")
	clickChecklistSetting(t, tt, s, "Show descriptions")
	clickChecklistSetting(t, tt, s, "Simulate current failure")
	d := &s.Steppers.Forms[7]
	items := d.Model.StepItems()
	if d.Details.Peek() || items[1].State != status.StatusFailed {
		t.Fatal("live checklist did not adopt the current settings or failure")
	}
	label := stepCopy("en", "Inspect") + ": " + items[0].Title
	clickChecklistSetting(t, tt, s, label)
	if d.InspectedID.Peek() != items[0].ID {
		t.Fatal("actual live checklist inspected a different row")
	}
	clickChecklistSetting(t, tt, s, "Copy: TaskChecklist-02 · Go")
	live := tt.Clipboard()
	if live == "" || live != stepperCode(7, d, "en") {
		t.Fatal("copy missed the current live checklist")
	}
	testCopiedUsage(t, `package input_test
import (
	"testing"
	"github.com/egoist/mygo/ui"
)
func TestCopiedTaskChecklists(t *testing.T) {
	t.Run("standard", func(t *testing.T) {
		taskGroupWindowKey := "review"
		var inspected string
		inspectOriginalTask := func(id string) { inspected = id }
		tt := ui.NewTester(func() {
`+standard+`
		}, 640, 600)
		defer tt.Close()
		if !tt.HasText("当前清单：1 / 4 已完成") {
			t.Fatal("copied summary differs from the preview")
		}
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyEnter)
		if inspected != "spacing" {
			t.Fatalf("copied reorder activated %q, want spacing", inspected)
		}
	})
	t.Run("live", func(t *testing.T) {
		var model stepper.State
		var planInitialized bool
		taskGroupWindowKey := "live-plan"
		var inspected string
		inspectOriginalTask := func(id string) { inspected = id }
		tt := ui.NewTester(func() {
`+live+`
		}, 640, 600)
		defer tt.Close()
		tt.SetLocale("en")
		if !tt.HasText("This list: 1 of 4 completed") {
			t.Fatal("copied live summary differs from the preview")
		}
		title := model.StepItems()[1].Title
		if !model.Update("build", status.StatusRunning, "Latest host detail") {
			t.Fatal("copied model lost the original build row")
		}
		tt.Frame()
		row, ok := tt.AccessByRole(ui.RoleStatus, title+", In progress")
		if !ok || row.Description != "" || model.StepItems()[1].Detail != "Latest host detail" {
			t.Fatalf("copied view leaked hidden detail or changed host facts: %+v", row)
		}
		if err := tt.Click("View: " + title); err != nil {
			t.Fatal(err)
		}
		if inspected != "build" {
			t.Fatalf("copied view activated %q, want build", inspected)
		}
		if err := model.Replace(nil, ""); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if !tt.HasText("No checklist items supplied") || len(model.StepItems()) != 0 {
			t.Fatal("copied view resurrected its sample after an empty host snapshot")
		}
	})
}
`, "TestCopiedTaskChecklists")
}

func TestChecklistSettingsSurvivePresentationSwitch(t *testing.T) {
	family := newTaskChecklists()
	standard, module := family.detail("zh-Hans", false), family.detail("zh-Hans", true)
	showModule := ui.NewSignal(false)
	tt := newGalleryTester(t, func() {
		ui.Column().Style(style.Width(style.Fill)).Children(func() {
			ui.DynamicOn(showModule.Get, func(moduleOpen bool) {
				stage := standard.Stages[0]
				if moduleOpen {
					stage = module.Stages[0]
				}
				stage.Preview(640)
				stage.Settings()
				stage.Feedback()
			})
		})
	}, 800, 800)
	mustClick(t, tt, "查看：核对文案与图标")
	feedback := galleryText("zh-Hans", "checklistFeedback", map[string]any{"task": "核对文案与图标"})
	if !tt.HasText(feedback) {
		t.Fatal("original task feedback missing")
	}
	before := standard.BuildCode()
	mustClick(t, tt, "反转顺序：标准任务清单")
	if standard.BuildCode() == before {
		t.Fatal("reordering did not update the source")
	}
	showModule.Set(true)
	tt.Frame()
	if tt.HasText(feedback) || family.moduleStandard.Reversed.Peek() {
		t.Fatal("module inherited detail feedback or settings")
	}
	showModule.Set(false)
	tt.Frame()
	if !tt.HasText(feedback) || !family.Standard.Reversed.Peek() {
		t.Fatal("detail lost its task receipt or order")
	}
}
