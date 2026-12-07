package gallery

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func clickTaskMonitorPopover(t *testing.T, tt *ui.Tester) {
	t.Helper()
	btn, ok := tt.AccessByRole(ui.RoleButton, "后台任务")
	if !ok || btn.HasPopup != ui.PopupDialog {
		t.Fatalf("background task monitor popover trigger not found: ok=%v btn=%+v", ok, btn)
	}
	tt.ClickAt(btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2)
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
	tt := ui.NewTester(s.View, 1200, 900)

	if !tt.HasText("运行测试套件") {
		t.Fatal("detail page should render sidebar panel task rows by default")
	}

	// Open popover on detail page and verify owner isolation from module/preview.
	clickTaskMonitorPopover(t, tt)
	if !s.TaskMonitor.popover.Open || s.TaskMonitorModule.popover.Open || s.TaskMonitorPreview.popover.Open {
		t.Fatalf("unexpected popover states: detail=%v module=%v preview=%v",
			s.TaskMonitor.popover.Open, s.TaskMonitorModule.popover.Open, s.TaskMonitorPreview.popover.Open)
	}

	// Switch to module stage and verify independent state.
	s.RestoreBrowserLocation("#components/module/task-monitor")
	tt.Frame()
	if s.TaskMonitorModule.popover.Open {
		t.Fatal("module stage popover should start closed independently of detail state")
	}
	clickTaskMonitorPopover(t, tt)
	if !s.TaskMonitorModule.popover.Open {
		t.Fatal("module stage popover should open on click")
	}
}

func TestTaskMonitorPopoverDoesNotCoverPageTitle(t *testing.T) {
	stageTitle := galleryText("zh-Hans", "taskMonitorExample")
	for _, width := range []int{1200, 1440} {
		s := New()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/TaskMonitor-01")
		tt := ui.NewTester(s.View, width, 900)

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
