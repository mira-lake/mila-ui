package workbench

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/composer"
)

func TestLaunchModeMenuSelectsShellAndRetainsChoice(t *testing.T) {
	var mode, kind string
	tt := newWorkbenchTester(t, func() {
		newLaunchModeControl(launchModeChat, launchCLIKindAgent).render("en", true, func(m, k string) {
			mode, kind = m, k
		})
	}, 480, 320)
	tt.Frame()
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	before, ok := tt.AccessByRole(ui.RoleRadioGroup, "Launch mode")
	if !ok {
		t.Fatal("missing launch mode")
	}
	click("CLI mode")
	click("Shell")
	after, ok := tt.AccessByRole(ui.RoleRadioGroup, "Launch mode")
	if !ok || before.Bounds != after.Bounds || mode != launchModeCLI || kind != launchCLIKindShell {
		t.Fatalf("menu selected %q/%q, bounds %v -> %v", mode, kind, before.Bounds, after.Bounds)
	}
	click("Chat")
	if mode != launchModeChat || kind != launchCLIKindShell {
		t.Fatalf("lost shell choice in chat, got %q/%q", mode, kind)
	}
	click("Shell")
	if mode != launchModeCLI || kind != launchCLIKindShell {
		t.Fatalf("shell segment selected %q/%q", mode, kind)
	}
	click("CLI mode")
	click("CLI")
	if mode != launchModeCLI || kind != launchCLIKindAgent {
		t.Fatalf("returning to agent selected %q/%q", mode, kind)
	}
}

func TestLaunchPromptSwitchKeepsNativeDraft(t *testing.T) {
	var draft composer.State
	t.Cleanup(draft.Close)
	var submissions []string
	var editor *ui.TextAreaElement
	mounts := 0
	tt := newWorkbenchTester(t, func() {
		mode := newLaunchModeControl(launchModeChat, launchCLIKindAgent)
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			composer.Composer(&draft, composer.Options{OptionsFunc: func() composer.Options {
				opts := mode.prompt("en", true)
				opts.OnSubmit = func(ev composer.SubmitEvent) {
					submissions = append(submissions, ev.Text)
				}
				opts.OnEditor = func(ed *ui.TextAreaElement) {
					editor = ed
					mounts++
				}
				return opts
			}})
			mode.render("en", true, func(_, _ string) {})
		})
	}, 760, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	click("New session prompt")
	tt.Key(0, ui.KeyEnter)
	if len(submissions) != 0 {
		t.Fatal("empty chat submitted")
	}
	tt.Type("unsent")
	click("CLI mode")
	click("Shell")
	if editor == nil || !editor.Valid() || mounts != 1 || draft.Text != "unsent" {
		t.Fatalf("mode switch disrupted draft %q, editor mounted %d times", draft.Text, mounts)
	}
	click("New session prompt")
	if !tt.Command("undo") || draft.Text != "" {
		t.Fatalf("lost editor history, draft %q", draft.Text)
	}
	tt.Key(0, ui.KeyEnter)
	if len(submissions) != 1 || submissions[0] != "" {
		t.Fatalf("empty shell submitted %v", submissions)
	}
	tt.Type("retry")
	tt.Key(0, ui.KeyEnter)
	if len(submissions) != 2 || submissions[1] != "retry" || draft.Text != "retry" {
		t.Fatalf("unaccepted submission lost draft %q, submissions %v", draft.Text, submissions)
	}
}
