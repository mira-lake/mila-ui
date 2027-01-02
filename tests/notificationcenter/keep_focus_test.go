package notificationcenter_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/notificationcenter"
)

func TestNotificationCenterKeepFocusToolbarPreservesEditorFocus(t *testing.T) {
	for _, action := range []string{"escape", "close-button"} {
		t.Run(action, func(t *testing.T) {
			state := notificationcenter.NewState()
			text := ui.NewSignal("draft")
			var bell, editor ui.Element

			h := testkit.New(t, func() {
				ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
					ui.Row().KeepFocus().Children(func() {
						bell = notificationcenter.Center(state, notificationcenter.Options{})
					})
					editor = ui.TextInput(text).Label("Editor").Style(s.Width(240), s.Height(32))
				})
			}, testkit.WithSize(640, 720), testkit.WithReduceMotion(true))
			h.SetLocale("en")

			editor.Focus()
			h.Frame()
			if !editor.Focused() {
				t.Fatal("editor did not receive initial focus")
			}

			h.ClickAt(bell.Bounds().Center())
			h.Advance(100 * time.Millisecond)
			if !state.Open.Peek() {
				t.Fatal("notification center did not open")
			}

			if action == "escape" {
				h.Key(0, ui.KeyEscape)
			} else {
				click(t, h.Tester, "Close notifications")
			}
			h.Advance(100 * time.Millisecond)

			if state.Open.Peek() {
				t.Fatalf("notification center stayed open after %s", action)
			}
			if !editor.Focused() || bell.Focused() {
				t.Fatalf("KeepFocus editor lost focus on %s: editorFocused=%t bellFocused=%t",
					action, editor.Focused(), bell.Focused())
			}
		})
	}
}

func TestNotificationCenterCloseButtonRestoresTriggerFocus(t *testing.T) {
	for _, openMode := range []string{"trigger", "programmatic"} {
		t.Run(openMode, func(t *testing.T) {
			state := notificationcenter.NewState()
			var bell ui.Element

			h := testkit.New(t, func() {
				ui.Column().Style(s.Padding(16)).Children(func() {
					bell = notificationcenter.Center(state, notificationcenter.Options{})
				})
			}, testkit.WithSize(640, 720), testkit.WithReduceMotion(true))
			h.SetLocale("en")

			if openMode == "trigger" {
				h.ClickAt(bell.Bounds().Center())
			} else {
				state.SetOpen(true)
			}
			h.Advance(100 * time.Millisecond)
			if !state.Open.Peek() {
				t.Fatal("notification center did not open")
			}

			click(t, h.Tester, "Close notifications")
			h.Advance(100 * time.Millisecond)

			if state.Open.Peek() {
				t.Fatal("notification center stayed open")
			}
			if !bell.Focused() {
				t.Fatalf("close button did not restore bell focus (%s open)", openMode)
			}
		})
	}
}
