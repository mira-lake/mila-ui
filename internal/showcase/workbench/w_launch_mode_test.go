package workbench

import (
	"strings"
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
			opts := mode.prompt("en")
			opts.OnSubmit = func(ev composer.SubmitEvent) {
				submissions = append(submissions, ev.Text)
			}
			opts.OnEditor = func(ed *ui.TextAreaElement) {
				editor = ed
				mounts++
			}
			composer.Composer(&draft, opts)
			mode.render("en", true, func(_, _ string) {})
		})
	}, 760, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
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

func TestLaunchPromptSwitchToCLIDisablesPasteFoldingAndKeepsEditor(t *testing.T) {
	var draft composer.State
	t.Cleanup(draft.Close)
	var submissions []composer.SubmitEvent
	var editor *ui.TextAreaElement
	mounts := 0
	tt := newWorkbenchTester(t, func() {
		mode := newLaunchModeControl(launchModeChat, launchCLIKindAgent)
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			opts := mode.prompt("en")
			opts.OnSubmit = func(ev composer.SubmitEvent) {
				submissions = append(submissions, ev)
				draft.ClearDraft()
			}
			opts.OnEditor = func(ed *ui.TextAreaElement) {
				editor = ed
				mounts++
			}
			composer.Composer(&draft, opts)
			mode.render("en", true, func(_, _ string) {})
		})
	}, 760, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}

	// Switch Chat -> Shell without remounting the native editor.
	click("CLI mode")
	click("Shell")
	if editor == nil || !editor.Valid() || mounts != 1 {
		t.Fatalf("switch to Shell remounted editor: valid=%v mounts=%d", editor != nil && editor.Valid(), mounts)
	}

	script := "#!/usr/bin/env bash\n" + strings.Repeat("echo script-step-0123456789abcdefghijklmnopqrstuvwxyz\n", 14)
	if len(script) < 600 {
		t.Fatalf("test script too short: %d", len(script))
	}
	click("New session prompt")
	tt.SetClipboard(script)
	tt.Key(ui.Cmd, ui.KeyV)
	tt.Frame()

	if len(draft.PastedSnippets()) != 0 {
		t.Fatalf("Shell mode folded long paste into %d snippet(s): text=%q", len(draft.PastedSnippets()), draft.Text)
	}
	if draft.Text != script {
		t.Fatalf("Shell mode paste mismatch: got len=%d want len=%d", len(draft.Text), len(script))
	}
	if mounts != 1 {
		t.Fatalf("editor remounted during Shell paste: mounts=%d", mounts)
	}

	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if len(submissions) != 1 || submissions[0].Text != script || len(submissions[0].PastedSnippets) != 0 {
		t.Fatalf("Shell submit dropped or folded script: count=%d len=%d snippets=%d", len(submissions), len(submissions[0].Text), len(submissions[0].PastedSnippets))
	}

	// Switch Shell -> CLI agent mode and verify long multiline paste still submits verbatim.
	click("CLI mode")
	click("CLI")
	if mounts != 1 {
		t.Fatalf("switch to CLI remounted editor: mounts=%d", mounts)
	}
	click("New session prompt")
	tt.SetClipboard(script)
	tt.Key(ui.Cmd, ui.KeyV)
	tt.Frame()
	if len(draft.PastedSnippets()) != 0 || draft.Text != script {
		t.Fatalf("CLI mode folded long paste: snippets=%d len=%d", len(draft.PastedSnippets()), len(draft.Text))
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if len(submissions) != 2 || submissions[1].Text != script {
		t.Fatalf("CLI submit mismatch: count=%d", len(submissions))
	}

	// Switching back to Chat re-enables long-paste folding and inline anchors without remounting.
	click("Chat")
	if mounts != 1 {
		t.Fatalf("switch back to Chat remounted editor: mounts=%d", mounts)
	}
	click("New session prompt")
	tt.SetClipboard(script)
	tt.Key(ui.Cmd, ui.KeyV)
	tt.Frame()
	if len(draft.PastedSnippets()) != 1 || !strings.Contains(draft.Text, "[Paste 1]") {
		t.Fatalf("Chat mode did not re-enable long-paste folding: snippets=%d text=%q", len(draft.PastedSnippets()), draft.Text)
	}
}
