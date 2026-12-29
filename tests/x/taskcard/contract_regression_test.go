package taskcard_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/taskcard"
)

func TestTaskCardBlocksClicksWhileWindowHidden(t *testing.T) {
	t.Run("plain-header-toggle", func(t *testing.T) {
		state := taskcard.NewState()
		h := testkit.New(t, func() {
			taskcard.Card(state, taskcard.Options{
				Attempt: taskcard.Attempt{
					TaskID:      "task-2",
					ID:          "att-2",
					Title:       "Run migration",
					Target:      "Worker B",
					Instruction: "Apply schema changes",
				},
			})
		}, testkit.WithSize(440, 200), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		tt := h.Tester
		tt.SetLocale("en")
		tt.Frame()

		hdr, ok := tt.AccessByRole(ui.RoleButton, "Run migration")
		if !ok {
			t.Fatal("missing header toggle button")
		}
		tt.ClickAt(ui.Point{X: hdr.Bounds.X + hdr.Bounds.W/2, Y: hdr.Bounds.Y + hdr.Bounds.H/2})
		tt.Frame()
		if !state.IsExpanded() {
			t.Fatal("precondition failed: header click did not expand card")
		}
		tt.SetWindowHidden(true)
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if !state.IsExpanded() {
			t.Fatal("header toggle changed expanded state while window was hidden")
		}
	})

	t.Run("plain-intent-button", func(t *testing.T) {
		state := taskcard.NewState()
		var intents []taskcard.Intent
		h := testkit.New(t, func() {
			taskcard.Card(state, taskcard.Options{
				Attempt: taskcard.Attempt{
					TaskID:      "task-2",
					ID:          "att-2",
					Title:       "Run migration",
					Target:      "Worker B",
					Instruction: "Apply schema changes",
				},
				Actions: taskcard.Actions{
					Details:  prop.Str("Envelope details"),
					OnIntent: func(in taskcard.Intent) { intents = append(intents, in) },
				},
			})
		}, testkit.WithSize(440, 200), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		tt := h.Tester
		tt.SetLocale("en")
		tt.Frame()

		if err := tt.Focus("Envelope details"); err != nil {
			t.Fatalf("focus details button: %v", err)
		}
		tt.Frame()
		tt.SetWindowHidden(true)
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if len(intents) != 0 {
			t.Fatalf("intent action fired while window was hidden: %+v", intents)
		}
	})
}

func TestTaskIntentAcrossWindowHide(t *testing.T) {
	count := 0
	h := testkit.New(t, func() {
		taskcard.Card(taskcard.NewState(), taskcard.Options{
			Attempt: taskcard.Attempt{TaskID: "task", ID: "attempt", Title: "Start job", Target: "Worker", Instruction: "Apply changes"},
			Actions: taskcard.Actions{Details: prop.Str("Details"), OnIntent: func(taskcard.Intent) { count++ }},
		})
	}, testkit.WithSize(440, 200))
	p := h.MustAccessByRole(ui.RoleButton, "Details").Bounds.Center()
	h.Press(p, 0)
	h.SetWindowHidden(true)
	h.Frame()
	h.SetWindowHidden(false)
	h.Frame()
	h.Release(p)
	if count != 0 {
		t.Fatal("released a stale intent after the window was restored")
	}
	h.MustClick("Details")
	if count != 1 {
		t.Fatal("fresh click did not deliver intent")
	}
}

func TestTaskCopyAcrossWindowHide(t *testing.T) {
	h := testkit.New(t, func() {
		taskcard.Card(nil, taskcard.Options{Attempt: taskcard.Attempt{Title: "Job", Instruction: "Apply changes"}, Labels: taskcard.Labels{Copy: prop.Str("Copy task")}})
	}, testkit.WithSize(440, 240))
	h.MustFocus("Copy task")
	h.SetClipboard("previous")
	h.SetWindowHidden(true)
	h.Key(0, ui.KeyEnter)
	if h.Clipboard() != "previous" {
		t.Fatal("copied while hidden")
	}
}

func TestTaskToolSessionAcrossWindowHide(t *testing.T) {
	count := 0
	h := testkit.New(t, func() {
		taskcard.Card(taskcard.NewState(), taskcard.Options{
			ToolName: prop.Str("Dispatch"),
			Attempt:  taskcard.Attempt{TaskID: "task", ID: "attempt", TargetID: "session", Title: "Job", Target: "Worker", Instruction: "Apply changes"},
			Actions:  taskcard.Actions{Session: prop.Str("Open session"), OnIntent: func(taskcard.Intent) { count++ }},
		})
	}, testkit.WithSize(440, 200), testkit.WithReduceMotion(true))
	p := h.MustAccessByRole(ui.RoleButton, "Open session").Bounds.Center()
	h.Press(p, 0)
	h.SetWindowHidden(true)
	h.Frame()
	h.SetWindowHidden(false)
	h.Frame()
	h.Release(p)
	if count != 0 {
		t.Fatal("opened session after the window was restored")
	}
	h.MustClick("Open session")
	if count != 1 {
		t.Fatal("fresh click did not open session")
	}
}

func TestTaskFocusSurvivesWindowSwitch(t *testing.T) {
	for _, name := range []string{"Copy task", "Open session"} {
		t.Run(name, func(t *testing.T) {
			h := testkit.New(t, func() {
				o := taskcard.Options{
					Attempt: taskcard.Attempt{TaskID: "task", ID: "attempt", TargetID: "session", Title: "Job", Instruction: "Apply changes"},
					Labels:  taskcard.Labels{Copy: prop.Str("Copy task")},
					Actions: taskcard.Actions{Session: prop.Str("Open session"), OnIntent: func(taskcard.Intent) {}},
				}
				if name == "Open session" {
					o.ToolName = prop.Str("Dispatch")
				}
				taskcard.Card(nil, o)
			}, testkit.WithSize(440, 240))
			h.MustFocus(name)
			h.SetWindowActive(false)
			h.Frame()
			if btn, ok := h.AccessByRole(ui.RoleButton, name); !ok || btn.Disabled {
				t.Error("action hidden or disabled while inactive")
			}
			h.SetWindowActive(true)
			h.Frame()
			if !h.Focused(name) {
				t.Error("task action lost focus")
			}
		})
	}
}

func TestTaskDisclosureAcrossWindowHide(t *testing.T) {
	st := taskcard.NewState()
	h := testkit.New(t, func() {
		taskcard.Card(st, taskcard.Options{Attempt: taskcard.Attempt{Title: "Job", Instruction: "Apply changes"}})
	}, testkit.WithSize(440, 240))
	p := h.MustAccessByRole(ui.RoleButton, "Job").Bounds.Center()
	h.Press(p, 0)
	h.SetWindowHidden(true)
	h.Frame()
	h.SetWindowHidden(false)
	h.Frame()
	h.Release(p)
	if st.IsExpanded() {
		t.Fatal("stale press expanded the task")
	}
	h.MustClick("Job")
	if !st.IsExpanded() {
		t.Fatal("fresh click did not expand the task")
	}
}

func TestTaskClicksInInactiveWindow(t *testing.T) {
	for _, name := range []string{"Open session", "Details", "Job"} {
		t.Run(name, func(t *testing.T) {
			st := taskcard.NewState()
			count := 0
			h := testkit.New(t, func() {
				o := taskcard.Options{
					Attempt: taskcard.Attempt{TaskID: "task", ID: "attempt", TargetID: "session", Title: "Job", Target: "Worker", Instruction: "Apply changes"},
					Actions: taskcard.Actions{Details: prop.Str("Details"), Session: prop.Str("Open session"), OnIntent: func(taskcard.Intent) { count++ }},
				}
				if name == "Open session" {
					o.ToolName = prop.Str("Dispatch")
				}
				taskcard.Card(st, o)
			}, testkit.WithSize(440, 260), testkit.WithReduceMotion(true))
			p := h.MustAccessByRole(ui.RoleButton, name).Bounds.Center()
			h.Press(p, 0)
			h.SetFocused(false)
			h.SetFocused(true)
			h.Release(p)
			if count != 0 || st.IsExpanded() {
				t.Fatal("interrupted click reached the task")
			}

			h.SetWindowActive(false)
			h.MustClick(name)
			if name == "Job" {
				if !st.IsExpanded() {
					t.Fatal("inactive click did not expand task")
				}
			} else if count != 1 {
				t.Fatalf("inactive click delivered %d intents", count)
			}

			p = h.MustAccessByRole(ui.RoleButton, name).Bounds.Center()
			h.Press(p, 0)
			h.SetWindowActive(true)
			h.Release(p)
			if name == "Job" {
				if st.IsExpanded() {
					t.Error("activating click did not collapse task")
				}
			} else if count != 2 {
				t.Errorf("got %d total intents after activating click", count)
			}
		})
	}
}
