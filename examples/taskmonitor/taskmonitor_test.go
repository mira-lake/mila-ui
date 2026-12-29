package taskmonitorexamples_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	taskmonitorexamples "github.com/mira-lake/mila-ui/examples/taskmonitor"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/taskmonitor"
)

func TestTaskMonitor01Smoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	model := &taskmonitorexamples.Model{
		Tasks: ui.NewSignalFunc([]taskmonitor.Task{
			{
				ID:      "build-tests",
				Title:   "Run unit tests",
				Kind:    taskmonitor.TaskBuild,
				Status:  taskmonitor.TaskRunning,
				Elapsed: "14.2s",
				CanOpen: true,
				CanStop: true,
			},
			{
				ID:         "fmt-check",
				Title:      "Format check",
				Kind:       taskmonitor.TaskCommand,
				Status:     taskmonitor.TaskCompleted,
				Elapsed:    "0.8s",
				Summary:    "exit 0",
				CanOpen:    true,
				CanDismiss: true,
			},
		}, nil),
	}

	var opened, stopped, dismissed string
	cleared, expanded := 0, 0
	key := ui.NewSignal("first")
	model.Popover.SetOpen(true)
	tt := ui.NewTester(func() {
		theme.AdoptAppearance(app)
		ui.DynamicOn(key.Get, func(k string) {
			ui.Column().Key(k).Style(style.Exit(style.Opacity(0)), ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 130 * time.Millisecond}}), style.Width(360), style.Gap(theme.SpaceGroup), style.Padding(theme.SpaceGroup)).Children(func() {
				taskmonitorexamples.TaskMonitor01(
					model,
					func(id string) { opened = id },
					func(id string) { stopped = id },
					func(id string) { dismissed = id },
					func() { cleared++ },
					func() { expanded++ },
				)
			})
		})
	}, 960, 640)
	defer tt.Close()
	tt.SetLocale("en")
	tt.Frame()

	if !tt.HasText("Run unit tests") {
		t.Fatalf("missing running task row in panel: %v", tt.Texts())
	}
	key.Set("second")
	tt.Frame()
	tt.Advance(time.Second)
	if !model.Popover.Open() {
		t.Fatal("exiting monitor closed its replacement")
	}
	_, _, _, _, _ = opened, stopped, dismissed, cleared, expanded
}
