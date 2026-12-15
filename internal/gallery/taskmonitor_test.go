package gallery

import (
	"github.com/egoist/mygo/style"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func clickTaskMonitorPopover(t *testing.T, tt *ui.Tester) {
	t.Helper()
	btn, ok := tt.AccessByRole(ui.RoleButton, "后台任务")
	if !ok || btn.HasPopup != ui.PopupDialog {
		t.Fatalf("background task monitor popover trigger not found: ok=%v btn=%+v", ok, btn)
	}
	tt.ClickAt(btn.Bounds.Center())
}

func TestTaskMonitorGalleryDualSurfaceAndIndependentOwners(t *testing.T) {
	entry, ok := LookupCatalogCode("TaskMonitor-01")
	if !ok || entry.NavigationGroup != "AI 协同与编排" || entry.NavigationModule != "后台任务" || entry.ID != "task-monitor" {
		t.Fatalf("unexpected catalog registration: ok=%v entry=%+v", ok, entry)
	}

	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/TaskMonitor-01")
	tt := newGalleryTester(t, s.View, 1200, 900)

	if !tt.HasText("运行测试套件") {
		t.Fatal("detail page should render sidebar panel task rows by default")
	}
	if detail := s.taskMonitorSections(); detail.BuildCode != nil || detail.resolveCode() != compiledExample("TaskMonitor-01") {
		t.Fatalf("TaskMonitor-01 expected static compiled example, dynamic=%v", detail.BuildCode != nil)
	}

	// Open popover on detail page and verify owner isolation from module/preview.
	clickTaskMonitorPopover(t, tt)
	if !s.TaskMonitor.popover.Open() || s.TaskMonitorModule.popover.Open() || s.TaskMonitorPreview.popover.Open() {
		t.Fatalf("unexpected popover states: detail=%v module=%v preview=%v",
			s.TaskMonitor.popover.Open(), s.TaskMonitorModule.popover.Open(), s.TaskMonitorPreview.popover.Open())
	}

	// Switch to module stage and verify independent state.
	s.RestoreBrowserLocation("#components/module/task-monitor")
	tt.Frame()
	if s.TaskMonitorModule.popover.Open() || s.TaskMonitor.popover.Open() {
		t.Fatal("switching to the module should retire the old popover and start closed")
	}
	clickTaskMonitorPopover(t, tt)
	if !s.TaskMonitorModule.popover.Open() {
		t.Fatal("module stage popover should open on click")
	}
}

func TestTaskMonitorPopoverDoesNotCoverPageTitle(t *testing.T) {
	stageTitle := galleryText("zh-Hans", "taskMonitorExample")
	for _, width := range []int{1200, 1440} {
		s := New()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/TaskMonitor-01")
		tt := newGalleryTester(t, s.View, float32(width), 900)

		codeRect, okCode := tt.Find("TaskMonitor-01")
		if !okCode {
			s.Close()
			t.Fatalf("width=%d: missing page breadcrumb code TaskMonitor-01", width)
		}
		stageHeading, okStage := tt.AccessByRole(ui.RoleHeading, stageTitle)
		if !okStage {
			s.Close()
			t.Fatalf("width=%d: missing stage heading %q", width, stageTitle)
		}
		clickTaskMonitorPopover(t, tt)
		popup, okP := tt.AccessByRole(ui.RolePopup, "后台任务")
		if !okP {
			s.Close()
			t.Fatalf("width=%d: missing open TaskMonitor popup", width)
		}
		if popup.Bounds.Y < codeRect.Y+codeRect.H || popup.Bounds.Y < stageHeading.Bounds.Y+stageHeading.Bounds.H {
			s.Close()
			t.Fatalf("width=%d: popover overlapped page title/stage heading: popup=%+v code=%+v stage=%+v",
				width, popup.Bounds, codeRect, stageHeading.Bounds)
		}
		s.Close()
	}
}

func TestTaskMonitorMountedActionsAndEscape(t *testing.T) {
	var d taskMonitorDemo
	mounted, disabled := ui.NewSignal(true), ui.NewSignal(false)
	tt := newGalleryTester(t, func() {
		ui.Column().Style(style.Width(style.Fill)).Disabled(disabled).Children(func() {
			ui.Show(mounted, func() { d.preview(760); d.settings() })
		})
	}, 840, 860)
	tt.SetLocale("en")
	mustClick(t, tt, "Background tasks")
	if !d.popover.Open() {
		t.Fatal("popup did not open")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if d.popover.Open() {
		t.Fatal("Escape left the task monitor open")
	}
	if err := tt.Hover("Run test suite"); err != nil {
		t.Fatal(err)
	}
	mustClick(t, tt, "Stop task: Run test suite")
	if got := *d.lastAction.Peek(); got.action != "Stop" || got.id != "build-tests" {
		t.Fatalf("stop receipt = %+v", got)
	}
	mustClick(t, tt, galleryText("en", "taskMonitorSettingFlat"))
	if !d.flat.Peek() || (*d.tasks.Peek())[0].CanStop {
		t.Fatal("flat panel lost the stopped task")
	}
	mustClick(t, tt, "Background tasks")
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleListItem, "Run test suite, Build, Canceled"); !ok {
		t.Fatal("popup missed canceled task")
	}
	disabled.Set(true)
	tt.Frame()
	// The anchor retires its popup in the post-layout callback.
	tt.Frame()
	if d.popover.Open() {
		t.Fatal("disabled anchor retained popup ownership")
	}
	disabled.Set(false)
	tt.Frame()
	mustClick(t, tt, "Background tasks")
	mounted.Set(false)
	tt.Frame()
	if d.popover.Open() || tt.Timers() != 0 {
		t.Fatal("unmounted panel left the popup open or a timer running")
	}
	mounted.Set(true)
	tt.Frame()
	if d.popover.Open() || !d.flat.Peek() {
		t.Fatal("remount lost settings or reopened the monitor")
	}
	tt.SetLocale("zh-Hans")
	if !tt.HasText("运行测试套件") || (*d.tasks.Peek())[0].CanStop || d.lastAction.Peek().id != "build-tests" {
		t.Fatal("switching languages replaced the stopped task or kept its previous title")
	}
}
