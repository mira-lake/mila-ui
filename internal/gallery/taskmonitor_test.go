package gallery

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/taskmonitor"
)

func clickTaskMonitorPopover(t *testing.T, tt *ui.Tester) {
	t.Helper()
	btn, ok := tt.AccessByRole(ui.RoleButton, "后台进程")
	if !ok || btn.HasPopup != ui.PopupDialog {
		t.Fatalf("background process monitor popover trigger not found: ok=%v btn=%+v", ok, btn)
	}
	tt.ClickAt(btn.Bounds.Center())
}

func TestTaskMonitorGalleryDualSurfaceAndIndependentOwners(t *testing.T) {
	entry, ok := LookupCatalogCode("TaskMonitor-01")
	if !ok || entry.NavigationGroup != "AI 协同与编排" || entry.NavigationModule != "后台进程" || entry.key != "task-monitor" {
		t.Fatalf("unexpected catalog registration: ok=%v entry=%+v", ok, entry)
	}

	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/TaskMonitor-01")
	tt := newGalleryTester(t, s.View, 1200, 900)

	if !tt.HasText("后台编译 · 核心包") || !tt.HasText("网页预览 · 端口 8080") || !tt.HasText("状态未知") {
		t.Fatal("detail page should render sidebar panel process rows including 8080 preview and unknown state by default")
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
		popup, okP := tt.AccessByRole(ui.RolePopup, "后台进程")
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

func TestTaskMonitorReconnectAndClear(t *testing.T) {
	var d taskMonitorDemo
	tt := newGalleryTester(t, func() {
		ui.Column().Style(style.Width(style.Fill)).Children(func() {
			d.preview(760)
			d.settings()
		})
	}, 840, 860)
	tt.SetLocale("en")
	mustClick(t, tt, galleryText("en", "taskMonitorSettingHideEmpty"))
	for _, job := range *d.tasks.Peek() {
		if job.Status == taskmonitor.TaskRunning {
			mustClick(t, tt, galleryText("en", "taskMonitorActionComplete"))
		}
	}
	clearLabel := galleryText("en", "taskMonitorActionClear")
	mustClick(t, tt, clearLabel)
	if jobs := *d.tasks.Peek(); len(jobs) != 1 || jobs[0].Status != taskmonitor.TaskUnknown || jobs[0].CanDismiss {
		t.Fatalf("clear before reconnect should keep the unconfirmed process: %+v", jobs)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Background processes"); !ok {
		t.Fatal("unknown process lost its trigger")
	}
	mustClick(t, tt, galleryText("en", "taskMonitorActionReconnect"))
	if jobs := *d.tasks.Peek(); len(jobs) != 1 || jobs[0].Status != taskmonitor.TaskCompleted || !jobs[0].CanDismiss || jobs[0].summaryKey != "" {
		t.Fatalf("missing confirmed exit after reconnect: %+v", jobs)
	}
	mustClick(t, tt, clearLabel)
	if _, ok := tt.AccessByRole(ui.RoleButton, "Background processes"); ok || len(*d.tasks.Peek()) != 0 {
		t.Fatal("clearing the last confirmed record should hide the empty trigger")
	}
	mustClick(t, tt, galleryText("en", "taskMonitorActionAdd"))
	if _, ok := tt.AccessByRole(ui.RoleButton, "Background processes"); !ok {
		t.Fatal("a new process should restore the trigger")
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
	mustClick(t, tt, "Background processes")
	if !d.popover.Open() {
		t.Fatal("popup did not open")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if d.popover.Open() {
		t.Fatal("Escape left the task monitor open")
	}
	if err := tt.Hover("Background build · core packages"); err != nil {
		t.Fatal(err)
	}
	mustClick(t, tt, "Stop process: Background build · core packages")
	if got := *d.lastAction.Peek(); got.action != "Stop" || got.id != "build-core" {
		t.Fatalf("stop receipt = %+v", got)
	}
	mustClick(t, tt, galleryText("en", "taskMonitorSettingFlat"))
	if !d.flat.Peek() || (*d.tasks.Peek())[0].CanStop {
		t.Fatal("flat panel lost the stopped process")
	}
	mustClick(t, tt, "Background processes")
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleListItem, "Background build · core packages, Build, Stopped"); !ok {
		t.Fatal("popup missed stopped process")
	}
	if _, ok := tt.AccessByRole(ui.RoleListItem, "Remote preview server · port 8080, Command, Status unknown"); !ok {
		t.Fatal("popup missed unknown-status process")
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
	mustClick(t, tt, "Background processes")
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
	if !tt.HasText("后台编译 · 核心包") || (*d.tasks.Peek())[0].CanStop || d.lastAction.Peek().id != "build-core" {
		t.Fatal("switching languages replaced the stopped process or kept its previous title")
	}
}

func TestTaskMonitorBarLabelBilingual(t *testing.T) {
	const (
		zhWant = "当前会话 · 后台进程"
		enWant = "Current session · Background processes"
		zhOld  = "当前 Workspace · 后台进程"
		enOld  = "Workspace · Background processes"
	)
	if got := galleryText("zh-Hans", "taskMonitorBarLabel"); got != zhWant {
		t.Fatalf("zh-Hans taskMonitorBarLabel = %q, want %q", got, zhWant)
	}
	if got := galleryText("en", "taskMonitorBarLabel"); got != enWant {
		t.Fatalf("en taskMonitorBarLabel = %q, want %q", got, enWant)
	}

	// Verify TaskMonitor-01 detail page renders the localized bar label in both languages.
	for _, tc := range []struct {
		locale string
		want   string
		old    string
	}{
		{"zh-Hans", zhWant, zhOld},
		{"en", enWant, enOld},
	} {
		t.Run("detail/"+tc.locale, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/TaskMonitor-01")
			tt := newGalleryTester(t, s.View, 1200, 900)
			tt.SetLocale(tc.locale)
			tt.Frame()
			if !tt.HasText(tc.want) || tt.HasText(tc.old) {
				t.Fatalf("detail %s: want %q without %q, texts=%v", tc.locale, tc.want, tc.old, tt.Texts())
			}
		})
	}

	// Verify live locale switching updates the mounted TaskMonitor-01 stage and shared catalog preview.
	var d taskMonitorDemo
	tt := newGalleryTester(t, func() {
		ui.Column().Style(style.Width(style.Fill)).Children(func() {
			d.preview(760)
		})
	}, 840, 640)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if !tt.HasText(zhWant) || tt.HasText(zhOld) {
		t.Fatalf("mounted zh-Hans missing %q", zhWant)
	}
	tt.SetLocale("en")
	tt.Frame()
	if !tt.HasText(enWant) || tt.HasText(enOld) {
		t.Fatalf("mounted en missing %q after live locale switch", enWant)
	}

	// Verify shared browser_preview.go card preview for task-monitor follows both locales.
	s := New()
	t.Cleanup(s.Close)
	s.TaskMonitorPreview.init()
	ttPrev := newGalleryTester(t, func() {
		s.renderNamedPreview("task-monitor")
	}, 420, 220)
	ttPrev.SetLocale("zh-Hans")
	ttPrev.Frame()
	if !ttPrev.HasText(zhWant) || ttPrev.HasText(zhOld) {
		t.Fatalf("preview zh-Hans missing %q", zhWant)
	}
	ttPrev.SetLocale("en")
	ttPrev.Frame()
	if !ttPrev.HasText(enWant) || ttPrev.HasText(enOld) {
		t.Fatalf("preview en missing %q", enWant)
	}
}
