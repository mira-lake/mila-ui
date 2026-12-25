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
