package taskmonitor_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/taskmonitor"
)

func TestProcessModeBadgeCountsOnlyRunningAndPreservesHideWhenEmpty(t *testing.T) {
	var state taskmonitor.State
	source := ui.NewSignalFunc([]taskmonitor.Task{
		{ID: "build", Title: "Background build", Kind: taskmonitor.TaskBuild, Status: taskmonitor.TaskRunning, Elapsed: "12s", CanOpen: true, CanStop: true},
		{ID: "preview", Title: "Web preview · port 8080", Kind: taskmonitor.TaskCommand, Status: taskmonitor.TaskRunning, Elapsed: "4m", CanOpen: true, CanStop: true},
		{ID: "unknown", Title: "Remote preview · port 8080", Kind: taskmonitor.TaskCommand, Status: taskmonitor.TaskUnknown, Elapsed: "stale 9m", CanOpen: true, CanStop: true, CanDismiss: true},
		{ID: "failed", Title: "Lint check script", Kind: taskmonitor.TaskCommand, Status: taskmonitor.TaskFailed, Elapsed: "3s", CanOpen: true, CanDismiss: true},
		{ID: "done", Title: "sleep 60 && ./scripts/smoke.sh", Kind: taskmonitor.TaskCommand, Status: taskmonitor.TaskCompleted, Elapsed: "61s", CanOpen: true, CanDismiss: true},
	}, nil)

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
			ui.Box().Style(s.Grow(1))
			ui.Row().Style(s.Width(s.Fill)).Children(func() {
				ui.Box().Style(s.Grow(1))
				taskmonitor.Popover(&state, source, taskmonitor.Options{
					ProcessMode:   true,
					HideWhenEmpty: true,
				})
			})
		})
	}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))

	// Bilingual trigger title, running-only count, description, and hover tooltip.
	tt.SetLocale("zh-Hans")
	triggerZH, ok := tt.AccessByRole(ui.RoleButton, "后台进程")
	if !ok {
		t.Fatal("missing Chinese process mode trigger")
	}
	if triggerZH.Description != "2 个后台进程正在运行" {
		t.Fatalf("zh trigger description = %q, want %q", triggerZH.Description, "2 个后台进程正在运行")
	}
	if !tt.HasText("2") {
		t.Fatalf("zh trigger missing running count 2: texts=%v", tt.Texts())
	}
	tt.MoveTo(triggerZH.Bounds.Center())
	tt.Advance(time.Second)
	if !tt.HasText("2 个后台进程正在运行") {
		t.Fatalf("zh trigger hover tooltip missing running count copy: texts=%v", tt.Texts())
	}
	tt.MoveTo(ui.Point{X: 10, Y: 10})
	tt.Advance(time.Second)

	tt.SetLocale("en")
	triggerEN, ok := tt.AccessByRole(ui.RoleButton, "Background processes")
	if !ok {
		t.Fatal("missing English process mode trigger")
	}
	if triggerEN.Description != "2 background processes running" {
		t.Fatalf("en trigger description = %q, want %q", triggerEN.Description, "2 background processes running")
	}

	// One running process uses singular English phrasing and badge count "1".
	source.Set([]taskmonitor.Task{
		{ID: "preview", Title: "Web preview · port 8080", Kind: taskmonitor.TaskCommand, Status: taskmonitor.TaskRunning, Elapsed: "4m", CanOpen: true, CanStop: true},
		{ID: "failed", Title: "Lint check script", Kind: taskmonitor.TaskCommand, Status: taskmonitor.TaskFailed, Elapsed: "3s", CanOpen: true, CanDismiss: true},
	})
	tt.Frame()
	triggerEN, ok = tt.AccessByRole(ui.RoleButton, "Background processes")
	if !ok || triggerEN.Description != "1 background process running" || !tt.HasText("1") {
		t.Fatalf("1 running process: ok=%v desc=%q texts=%v", ok, triggerEN.Description, tt.Texts())
	}

	// Zero running processes with failed, waiting, unknown, and finished records:
	// trigger stays visible (for inspecting records) but renders NO badge number.
	source.Set([]taskmonitor.Task{
		{ID: "wait", Title: "Unstarted approval", Kind: taskmonitor.TaskSchedule, Status: taskmonitor.TaskWaiting, CanStop: true},
		{ID: "unknown", Title: "Remote preview · port 8080", Kind: taskmonitor.TaskCommand, Status: taskmonitor.TaskUnknown},
		{ID: "failed", Title: "Lint check script", Kind: taskmonitor.TaskCommand, Status: taskmonitor.TaskFailed, CanDismiss: true},
		{ID: "done", Title: "Format script", Kind: taskmonitor.TaskCommand, Status: taskmonitor.TaskCompleted, CanDismiss: true},
		{ID: "stopped", Title: "Dev server", Kind: taskmonitor.TaskCommand, Status: taskmonitor.TaskCanceled, CanDismiss: true},
	})
	tt.Frame()
	triggerEN, ok = tt.AccessByRole(ui.RoleButton, "Background processes")
	if !ok {
		t.Fatal("trigger should remain visible while non-running records exist")
	}
	if triggerEN.Description != "1 background process status unknown" {
		t.Fatalf("zero-running with unknown description = %q, want %q", triggerEN.Description, "1 background process status unknown")
	}
	for _, forbidden := range []string{"0", "1", "2", "3", "4", "5"} {
		if tt.HasText(forbidden) {
			t.Fatalf("process mode trigger fell back to badge number %q when running == 0: texts=%v", forbidden, tt.Texts())
		}
	}

	// Zero running and zero unknown (only finished records): still no badge number.
	source.Set([]taskmonitor.Task{
		{ID: "failed", Title: "Lint check script", Kind: taskmonitor.TaskCommand, Status: taskmonitor.TaskFailed, CanDismiss: true},
		{ID: "done", Title: "Format script", Kind: taskmonitor.TaskCommand, Status: taskmonitor.TaskCompleted, CanDismiss: true},
	})
	tt.Frame()
	triggerEN, ok = tt.AccessByRole(ui.RoleButton, "Background processes")
	if !ok || triggerEN.Description != "No running background processes · 2 records" {
		t.Fatalf("finished-only trigger: ok=%v desc=%q", ok, triggerEN.Description)
	}
	for _, forbidden := range []string{"0", "1", "2"} {
		if tt.HasText(forbidden) {
			t.Fatalf("process mode trigger showed badge number %q for finished-only records: texts=%v", forbidden, tt.Texts())
		}
	}

	// Open popover to inspect finished records, then empty the list to verify HideWhenEmpty.
	if err := tt.Click("Background processes"); err != nil {
		t.Fatal(err)
	}
	if !state.Open() || !tt.HasText("Lint check script") {
		t.Fatal("finished records should remain inspectable when running == 0")
	}
	source.Set(nil)
	tt.Frame()
	if state.Open() {
		t.Fatal("HideWhenEmpty should close open popover when all records are gone")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Background processes"); ok {
		t.Fatal("HideWhenEmpty should hide trigger when all records are gone")
	}
}

func TestProcessModeUnknownStatusActionsAndWording(t *testing.T) {
	var state taskmonitor.State
	state.SetOpen(true)

	var opened, stopped, dismissed []string
	cleared := 0
	tasks := ui.NewSignalFunc([]taskmonitor.Task{
		{ID: "done", Title: "Format script", Kind: taskmonitor.TaskCommand, Status: taskmonitor.TaskCompleted, Elapsed: "0.8s", CanOpen: true, CanDismiss: true},
		{ID: "stopped", Title: "Triggered sync", Kind: taskmonitor.TaskSchedule, Status: taskmonitor.TaskCanceled, Elapsed: "2.1s", CanDismiss: true},
		{ID: "unknown", Title: "Remote preview · port 8080", Kind: taskmonitor.TaskCommand, Status: taskmonitor.TaskUnknown, Elapsed: "99m stale", Summary: "Host disconnected", CanOpen: true, CanStop: true, CanDismiss: true},
		{ID: "waiting", Title: "Pending plan", Kind: taskmonitor.TaskSchedule, Status: taskmonitor.TaskWaiting, CanStop: true, CanDismiss: true},
		{ID: "run", Title: "Web preview · port 8080", Kind: taskmonitor.TaskCommand, Status: taskmonitor.TaskRunning, Elapsed: "4m 12s", CanOpen: true, CanStop: true, CanDismiss: true},
		{ID: "run-readonly", Title: "Shared server", Kind: taskmonitor.TaskCommand, Status: taskmonitor.TaskRunning, Elapsed: "1m", CanOpen: true, CanStop: false},
		{ID: "fail", Title: "Lint script", Kind: taskmonitor.TaskCommand, Status: taskmonitor.TaskFailed, Elapsed: "3.9s", CanOpen: true, CanDismiss: true},
	}, nil)

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
			ui.Box().Style(s.Grow(1))
			ui.Row().Style(s.Width(s.Fill)).Children(func() {
				ui.Box().Style(s.Grow(1))
				taskmonitor.Popover(&state, tasks, taskmonitor.Options{
					ProcessMode:     true,
					OnOpen:          func(id string) { opened = append(opened, id) },
					OnStop:          func(id string) { stopped = append(stopped, id) },
					OnDismiss:       func(id string) { dismissed = append(dismissed, id) },
					OnClearFinished: func() { cleared++ },
				})
			})
		})
	}, testkit.WithSize(720, 620), testkit.WithReduceMotion(true))

	// Verify English wording, ordering, status labels, and action gating.
	tt.SetLocale("en")
	runRow, okRun := tt.AccessByRole(ui.RoleListItem, "Web preview · port 8080, Command, Running")
	waitRow, okWait := tt.AccessByRole(ui.RoleListItem, "Pending plan, Scheduled, Waiting")
	unkRow, okUnk := tt.AccessByRole(ui.RoleListItem, "Remote preview · port 8080, Command, Status unknown")
	failRow, okFail := tt.AccessByRole(ui.RoleListItem, "Lint script, Command, Failed")
	doneRow, okDone := tt.AccessByRole(ui.RoleListItem, "Format script, Command, Exited")
	stopRow, okStop := tt.AccessByRole(ui.RoleListItem, "Triggered sync, Scheduled, Stopped")
	if !okRun || !okWait || !okUnk || !okFail || !okDone || !okStop {
		t.Fatalf("missing process mode rows: run=%v wait=%v unk=%v fail=%v done=%v stop=%v",
			okRun, okWait, okUnk, okFail, okDone, okStop)
	}
	if !(runRow.Bounds.Y < waitRow.Bounds.Y && waitRow.Bounds.Y < unkRow.Bounds.Y &&
		unkRow.Bounds.Y < failRow.Bounds.Y && failRow.Bounds.Y < doneRow.Bounds.Y && doneRow.Bounds.Y < stopRow.Bounds.Y) {
		t.Fatalf("unexpected priority order Y: run=%.1f wait=%.1f unk=%.1f fail=%.1f done=%.1f stop=%.1f",
			runRow.Bounds.Y, waitRow.Bounds.Y, unkRow.Bounds.Y, failRow.Bounds.Y, doneRow.Bounds.Y, stopRow.Bounds.Y)
	}

	// Unknown row visibly renders "Status unknown" and suppresses stale elapsed text.
	if !tt.HasText("Status unknown") || tt.HasText("99m stale") {
		t.Fatalf("unknown row should render Status unknown without stale elapsed: texts=%v", tt.Texts())
	}

	// Unknown row: only View output is available; Stop and Remove record must NOT exist.
	tt.MoveTo(ui.Point{X: unkRow.Bounds.X + 20, Y: unkRow.Bounds.Y + unkRow.Bounds.H/2})
	if err := tt.Click("View output: Remote preview · port 8080"); err != nil {
		t.Fatalf("unknown row should still allow View output: %v", err)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Stop process: Remote preview · port 8080"); ok {
		t.Fatal("TaskUnknown must not expose Stop process even when CanStop is true")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Remove record: Remote preview · port 8080"); ok {
		t.Fatal("TaskUnknown must not expose Remove record even when CanDismiss is true")
	}

	// Waiting row in ProcessMode must not expose Stop process or Remove record.
	if _, ok := tt.AccessByRole(ui.RoleButton, "Stop process: Pending plan"); ok {
		t.Fatal("TaskWaiting must not expose Stop process in ProcessMode")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Remove record: Pending plan"); ok {
		t.Fatal("TaskWaiting must not expose Remove record")
	}

	// Running row with CanStop: false respects permission switch.
	if _, ok := tt.AccessByRole(ui.RoleButton, "Stop process: Shared server"); ok {
		t.Fatal("running process with CanStop=false must not expose Stop process")
	}

	// Running row with CanStop: true exposes Stop process and NOT Remove record.
	tt.MoveTo(ui.Point{X: runRow.Bounds.X + 20, Y: runRow.Bounds.Y + runRow.Bounds.H/2})
	if err := tt.Click("Stop process: Web preview · port 8080"); err != nil {
		t.Fatal(err)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Remove record: Web preview · port 8080"); ok {
		t.Fatal("running process must not expose Remove record even when CanDismiss is true")
	}

	// Finished row exposes Remove record.
	tt.MoveTo(ui.Point{X: failRow.Bounds.X + 20, Y: failRow.Bounds.Y + failRow.Bounds.H/2})
	if err := tt.Click("Remove record: Lint script"); err != nil {
		t.Fatal(err)
	}

	// Clear finished footer uses process-mode wording and fires callback.
	if err := tt.Click("Clear finished records"); err != nil {
		t.Fatal(err)
	}

	if len(opened) != 1 || opened[0] != "unknown" || len(stopped) != 1 || stopped[0] != "run" || len(dismissed) != 1 || dismissed[0] != "fail" || cleared != 1 {
		t.Fatalf("callbacks: opened=%v stopped=%v dismissed=%v cleared=%d", opened, stopped, dismissed, cleared)
	}

	// Verify Chinese wording consistency across rows, actions, footer, and close button.
	tt.SetLocale("zh-Hans")
	if _, ok := tt.AccessByRole(ui.RoleListItem, "Remote preview · port 8080，命令，状态未知"); !ok {
		t.Fatal("missing Chinese unknown row accessible label")
	}
	if !tt.HasText("状态未知") {
		t.Fatal("missing visible Chinese 状态未知 text")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "停止进程：Web preview · port 8080"); !ok {
		t.Fatal("missing Chinese Stop process action")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "移除记录：Lint script"); !ok {
		t.Fatal("missing Chinese Remove record action")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "清除已结束的记录"); !ok {
		t.Fatal("missing Chinese Clear finished records button")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "关闭面板"); !ok {
		t.Fatal("missing Chinese Close panel button")
	}

	// When only TaskUnknown remains, Clear finished records must hide so unknown is never cleared.
	tasks.Set([]taskmonitor.Task{
		{ID: "unknown", Title: "Remote preview · port 8080", Kind: taskmonitor.TaskCommand, Status: taskmonitor.TaskUnknown, CanOpen: true, CanDismiss: true},
	})
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "清除已结束的记录"); ok {
		t.Fatal("Clear finished records must not render when only TaskUnknown items remain")
	}

	// Empty state in ProcessMode.
	tasks.Set(nil)
	tt.Frame()
	if !tt.HasText("暂无后台进程") {
		t.Fatalf("missing Chinese empty state: texts=%v", tt.Texts())
	}
	tt.SetLocale("en")
	if !tt.HasText("No background processes") {
		t.Fatalf("missing English empty state: texts=%v", tt.Texts())
	}

	// Close panel button closes popover without invoking any stop/dismiss/clear callback.
	if err := tt.Click("Close panel"); err != nil {
		t.Fatal(err)
	}
	if state.Open() {
		t.Fatal("Close panel should dismiss popover")
	}
}

func TestDefaultModePreservesUnknownSafetyAndGenericWording(t *testing.T) {
	var state taskmonitor.State
	tasks := []taskmonitor.Task{
		{ID: "unk", Title: "Remote sync", Kind: taskmonitor.TaskCommand, Status: taskmonitor.TaskUnknown, Elapsed: "10s", CanOpen: true, CanStop: true, CanDismiss: true},
	}
	tt := testkit.New(t, func() {
		taskmonitor.Panel(&state, tasks, taskmonitor.Options{
			OnOpen:          func(string) {},
			OnStop:          func(string) {},
			OnDismiss:       func(string) {},
			OnClearFinished: func() {},
		})
	}, testkit.WithSize(360, 320), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	if _, ok := tt.AccessByRole(ui.RoleDisclosure, "Background tasks"); !ok {
		t.Fatal("default mode should keep Background tasks heading")
	}
	if _, ok := tt.AccessByRole(ui.RoleListItem, "Remote sync, Command, Status unknown"); !ok {
		t.Fatal("default mode should expose Status unknown for TaskUnknown")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Stop task: Remote sync"); ok {
		t.Fatal("default mode must not allow stopping TaskUnknown")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Dismiss task: Remote sync"); ok {
		t.Fatal("default mode must not allow dismissing TaskUnknown")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Clear finished"); ok {
		t.Fatal("default mode must not count TaskUnknown as finished")
	}
}
