package taskmonitor_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/taskmonitor"
)

func TestPopoverKeepFocusToolbarPreservesEditorFocusOnDismiss(t *testing.T) {
	tasks := []taskmonitor.Task{
		{ID: "build", Title: "Build project", Status: taskmonitor.TaskRunning, CanStop: true},
	}
	for _, reduced := range []bool{true, false} {
		modeName := "normal-motion"
		if reduced {
			modeName = "reduced-motion"
		}
		for _, action := range []string{"escape-after-panel-focus", "escape-without-panel-focus", "close-button"} {
			t.Run(modeName+"/"+action, func(t *testing.T) {
				var st taskmonitor.State
				text := ui.NewSignal("draft message")
				h := testkit.New(t, func() {
					ui.Column().Style(s.Size(s.Fill), s.Padding(24), s.Gap(12), s.Justify(s.End)).Children(func() {
						ui.TextInput(text).Label("Editor").Style(s.Width(280), s.Height(32))
						ui.Row().KeepFocus().Style(s.Gap(8)).Children(func() {
							taskmonitor.Popover(&st, tasks, taskmonitor.Options{
								Title:  prop.Str("Background tasks"),
								OnStop: func(string) {},
							})
						})
					})
				}, testkit.WithSize(640, 480), testkit.WithReduceMotion(reduced))
				h.SetLocale("en")

				h.MustClick("Editor")
				if !h.Focused("Editor") {
					t.Fatal("editor did not receive initial focus")
				}
				h.MustClick("Background tasks")
				if !st.Open() {
					t.Fatal("taskmonitor popover did not open")
				}

				switch action {
				case "escape-after-panel-focus":
					h.MustFocus("Close background tasks")
					h.Key(0, ui.KeyEscape)
				case "escape-without-panel-focus":
					h.Key(0, ui.KeyEscape)
				case "close-button":
					h.MustClick("Close background tasks")
				}
				h.SettleFrames(16)

				if st.Open() {
					t.Fatalf("%s did not close popover", action)
				}
				if !h.Focused("Editor") {
					t.Fatalf("%s stole focus from Editor (trigger focused=%v)", action, h.Focused("Background tasks"))
				}
			})
		}
	}
}

func TestPopoverNormalTriggerDismissRestoresTriggerFocus(t *testing.T) {
	tasks := []taskmonitor.Task{
		{ID: "build", Title: "Build project", Status: taskmonitor.TaskRunning, CanStop: true},
	}
	for _, reduced := range []bool{true, false} {
		modeName := "normal-motion"
		if reduced {
			modeName = "reduced-motion"
		}
		for _, tc := range []struct {
			name     string
			keyboard bool
			action   string
		}{
			{"click-escape", false, "escape"},
			{"click-close-button", false, "close-button"},
			{"keyboard-escape", true, "escape"},
			{"keyboard-close-button", true, "close-button"},
		} {
			t.Run(modeName+"/"+tc.name, func(t *testing.T) {
				var st taskmonitor.State
				h := testkit.New(t, func() {
					ui.Column().Style(s.Size(s.Fill), s.Padding(24), s.Justify(s.End)).Children(func() {
						taskmonitor.Popover(&st, tasks, taskmonitor.Options{
							Title:  prop.Str("Background tasks"),
							OnStop: func(string) {},
						})
					})
				}, testkit.WithSize(640, 480), testkit.WithReduceMotion(reduced))
				h.SetLocale("en")

				if tc.keyboard {
					h.MustFocus("Background tasks")
					h.Key(0, ui.KeyEnter)
				} else {
					h.MustClick("Background tasks")
				}
				if !st.Open() {
					t.Fatal("popover did not open")
				}

				if tc.action == "escape" {
					h.MustFocus("Close background tasks")
					h.Key(0, ui.KeyEscape)
				} else {
					h.MustClick("Close background tasks")
				}
				h.SettleFrames(16)

				if st.Open() {
					t.Fatalf("%s did not close popover", tc.action)
				}
				if !h.Focused("Background tasks") {
					t.Fatalf("%s did not restore focus to trigger", tc.action)
				}
			})
		}
	}
}

func TestPopoverPreservesExternalFocusOnDismiss(t *testing.T) {
	tasks := []taskmonitor.Task{
		{ID: "build", Title: "Build project", Status: taskmonitor.TaskRunning, CanStop: true},
	}
	for _, action := range []string{"escape", "close-button"} {
		t.Run(action, func(t *testing.T) {
			var st taskmonitor.State
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(24), s.Gap(12), s.Justify(s.End)).Children(func() {
					ui.Button("Outside")
					taskmonitor.Popover(&st, tasks, taskmonitor.Options{
						Title:  prop.Str("Background tasks"),
						OnStop: func(string) {},
					})
				})
			}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
			h.SetLocale("en")

			h.MustFocus("Outside")
			st.SetOpen(true)
			h.SettleFrames(4)
			if !st.Open() {
				t.Fatal("popover did not open")
			}

			if action == "escape" {
				h.MustFocus("Close background tasks")
				h.Key(0, ui.KeyEscape)
			} else {
				h.MustClick("Close background tasks")
			}
			h.SettleFrames(4)

			if st.Open() {
				t.Fatalf("%s did not close popover", action)
			}
			if !h.Focused("Outside") {
				t.Fatalf("%s stole focus from Outside (trigger focused=%v)", action, h.Focused("Background tasks"))
			}
		})
	}
}

func TestPopoverProgrammaticOpenFromUnfocusedWindowRestoresTriggerFocus(t *testing.T) {
	tasks := []taskmonitor.Task{
		{ID: "build", Title: "Build project", Status: taskmonitor.TaskRunning, CanStop: true},
	}
	for _, reduced := range []bool{true, false} {
		modeName := "normal-motion"
		if reduced {
			modeName = "reduced-motion"
		}
		for _, action := range []string{"escape", "close-button"} {
			t.Run(modeName+"/"+action, func(t *testing.T) {
				var st taskmonitor.State
				h := testkit.New(t, func() {
					ui.Column().Style(s.Size(s.Fill), s.Padding(24), s.Justify(s.End)).Children(func() {
						taskmonitor.Popover(&st, tasks, taskmonitor.Options{
							Title:  prop.Str("Background tasks"),
							OnStop: func(string) {},
						})
					})
				}, testkit.WithSize(640, 480), testkit.WithReduceMotion(reduced))
				h.SetLocale("en")

				st.SetOpen(true)
				h.SettleFrames(4)
				if !st.Open() {
					t.Fatal("programmatic SetOpen did not open popover")
				}

				if action == "escape" {
					h.MustFocus("Close background tasks")
					h.Key(0, ui.KeyEscape)
				} else {
					h.MustClick("Close background tasks")
				}
				h.SettleFrames(16)

				if st.Open() {
					t.Fatalf("%s did not close popover", action)
				}
				if !h.Focused("Background tasks") {
					t.Fatalf("%s from unfocused programmatic open dropped focus instead of restoring trigger", action)
				}
			})
		}
	}

	t.Run("outside-click-and-programmatic-dismiss-do-not-steal", func(t *testing.T) {
		var st taskmonitor.State
		var ctx *ui.Context
		h := testkit.New(t, func() {
			ctx = ui.Current()
			ui.Column().Style(s.Size(s.Fill), s.Padding(24), s.Justify(s.SpaceBetween)).Children(func() {
				ui.Button("Outside")
				taskmonitor.Popover(&st, tasks, taskmonitor.Options{
					Title:  prop.Str("Background tasks"),
					OnStop: func(string) {},
				})
			})
		}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		st.SetOpen(true)
		h.SettleFrames(4)
		h.MustClick("Outside")
		h.SettleFrames(4)
		if st.Open() || !h.Focused("Outside") || h.Focused("Background tasks") {
			t.Fatalf("outside click: open=%v outsideFocused=%v triggerFocused=%v", st.Open(), h.Focused("Outside"), h.Focused("Background tasks"))
		}

		ctx.Blur()
		h.Frame()
		st.SetOpen(true)
		h.SettleFrames(4)
		st.Dismiss()
		h.SettleFrames(4)
		if st.Open() || h.Focused("Background tasks") {
			t.Fatalf("programmatic Dismiss unexpectedly focused trigger: open=%v triggerFocused=%v", st.Open(), h.Focused("Background tasks"))
		}
	})
}
