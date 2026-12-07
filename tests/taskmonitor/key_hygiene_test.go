package taskmonitor_test

import (
	"fmt"
	"hash/fnv"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/taskmonitor"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTaskMonitorAdversarialKeysAndBoundedPopoverHeight(t *testing.T) {
	dirtyID := "bad\x00task\n{1}"
	h := fnv.New64a()
	_, _ = h.Write([]byte(dirtyID))
	hashLookalike := fmt.Sprintf("h-%016x", h.Sum64())
	longID := strings.Repeat("task-segment-", 6)

	tasks := []taskmonitor.Task{
		{ID: "editor", Title: "Editor task", Kind: taskmonitor.TaskCommand, Status: taskmonitor.TaskRunning, Elapsed: "1s", CanOpen: true, CanStop: true},
		{ID: dirtyID, Title: "Dirty ID task", Kind: taskmonitor.TaskBuild, Status: taskmonitor.TaskRunning, Elapsed: "2s", CanOpen: true, CanStop: true},
		{ID: hashLookalike, Title: "Hash lookalike task", Kind: taskmonitor.TaskCommand, Status: taskmonitor.TaskWaiting, Elapsed: "3s", CanOpen: true, CanStop: true},
		{ID: longID, Title: "Long ID task", Kind: taskmonitor.TaskSchedule, Status: taskmonitor.TaskFailed, Elapsed: "4s", CanDismiss: true},
		{ID: "", Title: "Anonymous task A", Kind: taskmonitor.TaskCommand, Status: taskmonitor.TaskCompleted, Elapsed: "5s", CanDismiss: true},
		{ID: "", Title: "Anonymous task B", Kind: taskmonitor.TaskCommand, Status: taskmonitor.TaskCompleted, Elapsed: "6s", CanDismiss: true},
	}
	for i := range 8 {
		tasks = append(tasks, taskmonitor.Task{
			ID:         fmt.Sprintf("extra-%d", i),
			Title:      fmt.Sprintf("Extra task %d", i),
			Kind:       taskmonitor.TaskCommand,
			Status:     taskmonitor.TaskCompleted,
			Elapsed:    "1s",
			CanDismiss: true,
		})
	}

	var popState, panelState taskmonitor.State
	popState.Open = true
	tt := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(24).Children(func() {
			ui.Box(c).Grow(1)
			ui.Row(c).FillWidth().Justify(ui.End).Children(func() {
				c.Key("pop")
				taskmonitor.Popover(c, &popState, taskmonitor.Options{
					Title:           "Jobs",
					Tasks:           tasks,
					ReduceMotion:    true,
					OnOpen:          func(string) {},
					OnStop:          func(string) {},
					OnDismiss:       func(string) {},
					OnClearFinished: func() {},
				})
			})
			c.Key("panel")
			taskmonitor.Panel(c, &panelState, taskmonitor.Options{
				Title:        "Panel jobs",
				Tasks:        tasks,
				ReduceMotion: true,
			})
		})
	}, 640, 800, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	popup, ok := tt.AccessByRole(ui.RolePopup, "Jobs")
	if !ok {
		t.Fatal("missing open taskmonitor popover")
	}
	if popup.Bounds.H > 341 {
		t.Fatalf("tall popover height = %.1f DIP, want <= 340 DIP so it stays compact and scrollable", popup.Bounds.H)
	}
	if !tt.HasText("Editor task") || !tt.HasText("Dirty ID task") || !tt.HasText("Hash lookalike task") {
		t.Fatalf("missing adversarial task rows, texts=%v", tt.Texts())
	}
}
