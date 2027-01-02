package goal_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/x/goal"
)

func TestGoalKeepFocusToolbarPreservesEditorFocusOnDismiss(t *testing.T) {
	for _, reduced := range []bool{true, false} {
		modeName := "normal-motion"
		if reduced {
			modeName = "reduced-motion"
		}
		for _, action := range []string{"escape", "close-button"} {
			t.Run(modeName+"/"+action, func(t *testing.T) {
				var state goal.State
				text := ui.NewSignal("draft prompt")
				tt := testkit.NewDeferred(t, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(12), s.Justify(s.End)).Children(func() {
						ui.TextInput(text).Label("Editor").Style(s.Width(280), s.Height(32))
						ui.Row().KeepFocus().Style(s.Gap(8)).Children(func() {
							goal.Popover(&state, goal.Options{
								Status: testkit.Fixed(goal.Active),
								Title:  prop.Str("Ship release"),
							})
						})
					})
				}, 640, 480, testkit.WithReduceMotion(reduced))
				tt.SetLocale("en")

				tt.MustClick("Editor")
				if !tt.Focused("Editor") {
					t.Fatal("editor did not receive initial focus")
				}
				tt.MustClick("Goal")
				if !state.Open {
					t.Fatal("goal popover did not open")
				}

				if action == "escape" {
					tt.Key(0, ui.KeyEscape)
				} else {
					tt.MustClick("Close goal panel")
				}
				tt.SettleFrames(16)

				if state.Open {
					t.Fatalf("%s did not close goal popover", action)
				}
				if !tt.Focused("Editor") {
					t.Fatalf("%s stole focus from Editor (Goal focused=%v)", action, tt.Focused("Goal"))
				}
			})
		}
	}
}

func TestGoalNormalTriggerDismissRestoresTriggerFocus(t *testing.T) {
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
		t.Run(tc.name, func(t *testing.T) {
			var state goal.State
			tt := testkit.NewDeferred(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Justify(s.End)).Children(func() {
					goal.Popover(&state, goal.Options{
						Status: testkit.Fixed(goal.Active),
						Title:  prop.Str("Ship release"),
					})
				})
			}, 640, 480, testkit.WithReduceMotion(true))
			tt.SetLocale("en")

			if tc.keyboard {
				tt.MustFocus("Goal")
				tt.Key(0, ui.KeyEnter)
			} else {
				tt.MustClick("Goal")
			}
			if !state.Open {
				t.Fatal("goal popover did not open")
			}

			if tc.action == "escape" {
				tt.Key(0, ui.KeyEscape)
			} else {
				tt.MustClick("Close goal panel")
			}
			tt.SettleFrames(4)

			if state.Open {
				t.Fatalf("%s did not close goal popover", tc.action)
			}
			if !tt.Focused("Goal") {
				t.Fatalf("%s did not restore focus to Goal trigger", tc.action)
			}
		})
	}
}

func TestGoalKeepFocusCancelAndClearPreserveDestinationFocus(t *testing.T) {
	t.Run("cancel-in-keepfocus-toolbar", func(t *testing.T) {
		var state goal.State
		status := ui.NewSignal(goal.Active)
		text := ui.NewSignal("draft")
		tt := testkit.NewDeferred(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(12), s.Justify(s.End)).Children(func() {
				ui.TextInput(text).Label("Editor").Style(s.Width(280), s.Height(32))
				ui.Row().KeepFocus().Children(func() {
					goal.Popover(&state, goal.Options{
						Status:   status.Get,
						Title:    prop.Str("Ship release"),
						OnCancel: func() { status.Set(goal.Stopped) },
					})
				})
			})
		}, 640, 480, testkit.WithReduceMotion(true))
		tt.SetLocale("en")

		tt.MustClick("Editor")
		tt.MustClick("Goal")
		tt.MustClick("Cancel goal")
		tt.SettleFrames(4)

		if state.Open || status.Peek() != goal.Stopped {
			t.Fatalf("cancel failed: open=%v status=%v", state.Open, status.Peek())
		}
		if !tt.Focused("Editor") {
			t.Fatalf("cancel stole focus from Editor (Goal focused=%v)", tt.Focused("Goal"))
		}
	})

	t.Run("cancel-opens-dialog", func(t *testing.T) {
		var state goal.State
		dlgOpen := ui.NewSignal(false)
		tt := testkit.NewDeferred(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Justify(s.End)).Children(func() {
				goal.Popover(&state, goal.Options{
					Status:   testkit.Fixed(goal.Active),
					Title:    prop.Str("Ship release"),
					OnCancel: func() { dlgOpen.Set(true) },
				})
				surface.Dialog(dlgOpen, surface.DialogOptions{Title: prop.Str("Confirm stop")}, func() {
					ui.Button("Confirm stop").AutoFocus()
				}, nil, nil)
			})
		}, 640, 480, testkit.WithReduceMotion(true))
		tt.SetLocale("en")

		tt.MustClick("Goal")
		tt.MustClick("Cancel goal")
		tt.SettleFrames(4)

		if state.Open || !dlgOpen.Peek() {
			t.Fatalf("state: goalOpen=%v dlgOpen=%v", state.Open, dlgOpen.Peek())
		}
		if !tt.Focused("Confirm stop") {
			t.Fatalf("cancel stole focus from opened dialog (Goal focused=%v)", tt.Focused("Goal"))
		}
	})

	t.Run("clear-direct-focus", func(t *testing.T) {
		var state goal.State
		status := ui.NewSignal(goal.Completed)
		var dest ui.Element
		tt := testkit.NewDeferred(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(12), s.Justify(s.End)).Children(func() {
				dest = ui.Button("Destination")
				goal.Popover(&state, goal.Options{
					Status:  status.Get,
					Title:   prop.Str("Ship release"),
					OnClear: func() { dest.Focus() },
				})
			})
		}, 640, 480, testkit.WithReduceMotion(true))
		tt.SetLocale("en")

		tt.MustClick("Goal")
		tt.MustClick("Clear")
		tt.SettleFrames(4)

		if state.Open || !tt.Focused("Destination") {
			t.Fatalf("clear direct focus: open=%v destFocused=%v goalFocused=%v", state.Open, tt.Focused("Destination"), tt.Focused("Goal"))
		}
	})

	t.Run("clear-opens-dialog", func(t *testing.T) {
		var state goal.State
		dlgOpen := ui.NewSignal(false)
		tt := testkit.NewDeferred(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Justify(s.End)).Children(func() {
				goal.Popover(&state, goal.Options{
					Status:  testkit.Fixed(goal.Completed),
					Title:   prop.Str("Ship release"),
					OnClear: func() { dlgOpen.Set(true) },
				})
				surface.Dialog(dlgOpen, surface.DialogOptions{Title: prop.Str("Cleared")}, func() {
					ui.Button("Done").AutoFocus()
				}, nil, nil)
			})
		}, 640, 480, testkit.WithReduceMotion(true))
		tt.SetLocale("en")

		tt.MustClick("Goal")
		tt.MustClick("Clear")
		tt.SettleFrames(4)

		if state.Open || !dlgOpen.Peek() || !tt.Focused("Done") {
			t.Fatalf("clear dialog focus: goalOpen=%v dlgOpen=%v doneFocused=%v", state.Open, dlgOpen.Peek(), tt.Focused("Done"))
		}
	})
}

func TestGoalProgrammaticOpenFromUnfocusedWindowRestoresTriggerFocus(t *testing.T) {
	for _, reduced := range []bool{true, false} {
		modeName := "normal-motion"
		if reduced {
			modeName = "reduced-motion"
		}
		for _, action := range []string{"escape", "close-button"} {
			t.Run(modeName+"/"+action, func(t *testing.T) {
				var state goal.State
				tt := testkit.NewDeferred(t, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Justify(s.End)).Children(func() {
						goal.Popover(&state, goal.Options{
							Status: testkit.Fixed(goal.Active),
							Title:  prop.Str("Ship release"),
						})
					})
				}, 640, 480, testkit.WithReduceMotion(reduced))
				tt.SetLocale("en")

				state.SetOpen(true)
				tt.SettleFrames(4)
				if !state.Open {
					t.Fatal("programmatic SetOpen did not open goal popover")
				}

				if action == "escape" {
					tt.Key(0, ui.KeyEscape)
				} else {
					tt.MustClick("Close goal panel")
				}
				tt.SettleFrames(16)

				if state.Open {
					t.Fatalf("%s did not close goal popover", action)
				}
				if !tt.Focused("Goal") {
					t.Fatalf("%s from unfocused programmatic open dropped focus instead of restoring Goal trigger", action)
				}
			})
		}
	}

	t.Run("outside-click-and-programmatic-dismiss-do-not-steal", func(t *testing.T) {
		var state goal.State
		var ctx *ui.Context
		tt := testkit.NewDeferred(t, func() {
			ctx = ui.Current()
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Justify(s.SpaceBetween)).Children(func() {
				ui.Button("Outside")
				goal.Popover(&state, goal.Options{
					Status: testkit.Fixed(goal.Active),
					Title:  prop.Str("Ship release"),
				})
			})
		}, 640, 480, testkit.WithReduceMotion(true))
		tt.SetLocale("en")

		state.SetOpen(true)
		tt.SettleFrames(4)
		tt.MustClick("Outside")
		tt.SettleFrames(4)
		if state.Open || !tt.Focused("Outside") || tt.Focused("Goal") {
			t.Fatalf("outside click: open=%v outsideFocused=%v goalFocused=%v", state.Open, tt.Focused("Outside"), tt.Focused("Goal"))
		}

		// Programmatic Dismiss from unfocused window keeps focus unset.
		ctx.Blur()
		tt.Frame()
		state.SetOpen(true)
		tt.SettleFrames(4)
		state.Dismiss()
		tt.SettleFrames(4)
		if state.Open || tt.Focused("Goal") {
			t.Fatalf("programmatic Dismiss unexpectedly focused trigger: open=%v goalFocused=%v", state.Open, tt.Focused("Goal"))
		}
	})
}
