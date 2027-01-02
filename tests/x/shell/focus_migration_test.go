package shell_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/x/shell"
)

func hasAnyFocusedNode(h *testkit.Harness) bool {
	for _, a := range h.AccessAll() {
		if a.Focused {
			return true
		}
	}
	return false
}

func TestShellCollapseNavigationMigratesFocus(t *testing.T) {
	for _, reduceMotion := range []bool{true, false} {
		name := "reduced-motion"
		if !reduceMotion {
			name = "animated"
		}
		t.Run(name, func(t *testing.T) {
			prefs := ui.NewSignal(shell.Prefs{NavigationWidth: 260, ToolWidth: 280})
			var rootEl ui.Element
			h := testkit.New(t, func() {
				rootEl = ui.Current().Root()
				shell.Layout(shell.Options{Width: 1080, Prefs: prefs}, shell.Slots{
					NavigationRail: func() { button.Button("Rail Action", button.Options{}) },
					Navigation:     func() { button.Button("Nav Action", button.Options{}) },
					Conversation:   func() { button.Button("Conv Action", button.Options{}) },
					Tool:           func() { button.Button("Tool Action", button.Options{}) },
				}).Style(s.Height(420))
			}, testkit.WithSize(1080, 420), testkit.WithReduceMotion(reduceMotion))

			h.MustFocus("Nav Action")
			h.Frame()
			if !h.Focused("Nav Action") {
				t.Fatal("expected Nav Action focused before collapse")
			}

			p := prefs.Peek()
			p.NavigationClosed = true
			prefs.Set(p)
			h.SettleFrames(3)

			if !ui.Untrack(rootEl.FocusWithin) || !hasAnyFocusedNode(h) {
				t.Fatal("collapsing focused Navigation pane dropped window focus to nil")
			}
			// Tabbing from the migrated conversation anchor should immediately enter Conversation.
			h.Key(0, ui.KeyTab)
			h.Frame()
			if !h.Focused("Conv Action") {
				t.Fatalf("expected Tab after Navigation collapse to focus Conv Action, focused=%v", h.AccessAll())
			}
		})
	}
}

func TestShellCollapseToolMigratesFocus(t *testing.T) {
	prefs := ui.NewSignal(shell.Prefs{NavigationWidth: 260, ToolWidth: 280})
	var rootEl ui.Element
	h := testkit.New(t, func() {
		rootEl = ui.Current().Root()
		shell.Layout(shell.Options{Width: 1080, Prefs: prefs}, shell.Slots{
			NavigationRail: func() { button.Button("Rail Action", button.Options{}) },
			Navigation:     func() { button.Button("Nav Action", button.Options{}) },
			Conversation:   func() { button.Button("Conv Action", button.Options{}) },
			Tool:           func() { button.Button("Tool Action", button.Options{}) },
		}).Style(s.Height(420))
	}, testkit.WithSize(1080, 420), testkit.WithReduceMotion(true))

	h.MustFocus("Tool Action")
	h.Frame()
	if !h.Focused("Tool Action") {
		t.Fatal("expected Tool Action focused before collapse")
	}

	p := prefs.Peek()
	p.ToolClosed = true
	prefs.Set(p)
	h.SettleFrames(3)

	if !ui.Untrack(rootEl.FocusWithin) || !hasAnyFocusedNode(h) {
		t.Fatal("collapsing focused Tool pane dropped window focus to nil")
	}
	h.Key(0, ui.KeyTab)
	h.Frame()
	if !h.Focused("Conv Action") {
		t.Fatal("expected Tab after Tool collapse to focus Conv Action")
	}
}

func TestShellSinglePaneSwitchMigratesFocus(t *testing.T) {
	cases := []struct {
		name      string
		from      shell.Pane
		to        shell.Pane
		startBtn  string
		expectTab string
	}{
		{"navigation-to-conversation", shell.PaneNavigation, shell.PaneConversation, "Nav Action", "Conv Action"},
		{"tool-to-conversation", shell.PaneTool, shell.PaneConversation, "Tool Action", "Conv Action"},
		{"conversation-to-navigation", shell.PaneConversation, shell.PaneNavigation, "Conv Action", "Nav Action"},
		{"conversation-to-tool", shell.PaneConversation, shell.PaneTool, "Conv Action", "Tool Action"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			pane := ui.NewSignal(tc.from)
			var rootEl ui.Element
			h := testkit.New(t, func() {
				rootEl = ui.Current().Root()
				shell.Layout(shell.Options{Width: 640, Pane: pane.Get}, shell.Slots{
					NavigationRail: func() { button.Button("Rail Action", button.Options{}) },
					Navigation:     func() { button.Button("Nav Action", button.Options{}) },
					Conversation:   func() { button.Button("Conv Action", button.Options{}) },
					Tool:           func() { button.Button("Tool Action", button.Options{}) },
				}).Style(s.Height(420))
			}, testkit.WithSize(640, 420), testkit.WithReduceMotion(true))

			h.MustFocus(tc.startBtn)
			h.Frame()
			if !h.Focused(tc.startBtn) {
				t.Fatalf("expected %q focused before pane switch", tc.startBtn)
			}

			pane.Set(tc.to)
			h.SettleFrames(3)

			if !ui.Untrack(rootEl.FocusWithin) || !hasAnyFocusedNode(h) {
				t.Fatalf("switching pane %v -> %v dropped window focus to nil", tc.from, tc.to)
			}
			h.Key(0, ui.KeyTab)
			h.Frame()
			if !h.Focused(tc.expectTab) {
				t.Fatalf("expected Tab after switching to %v to focus %q", tc.to, tc.expectTab)
			}
		})
	}
}

func TestShellCollapseFocusRespectsHostOverride(t *testing.T) {
	prefs := ui.NewSignal(shell.Prefs{NavigationWidth: 260, ToolWidth: 280})
	var dest ui.Element
	h := testkit.New(t, func() {
		shell.Layout(shell.Options{Width: 1080, Prefs: prefs}, shell.Slots{
			NavigationRail: func() { button.Button("Rail Action", button.Options{}) },
			Navigation:     func() { button.Button("Nav Action", button.Options{}) },
			Conversation:   func() { button.Button("Conv Action", button.Options{}) },
			Tool:           func() { dest = button.Button("Host Target", button.Options{}) },
		}).Style(s.Height(420))
	}, testkit.WithSize(1080, 420), testkit.WithReduceMotion(true))

	h.MustFocus("Nav Action")
	h.Frame()

	p := prefs.Peek()
	p.NavigationClosed = true
	prefs.Set(p)
	dest.Focus()
	h.SettleFrames(3)

	if !h.Focused("Host Target") {
		t.Fatal("collapsing Navigation clobbered explicit host dest.Focus()")
	}
}

func TestShellCollapseFocusRespectsActiveOverlay(t *testing.T) {
	prefs := ui.NewSignal(shell.Prefs{NavigationWidth: 260, ToolWidth: 280})
	dialogOpen := ui.NewSignal(false)
	h := testkit.New(t, func() {
		shell.Layout(shell.Options{Width: 1080, Prefs: prefs}, shell.Slots{
			NavigationRail: func() { button.Button("Rail Action", button.Options{}) },
			Navigation:     func() { button.Button("Nav Action", button.Options{}) },
			Conversation:   func() { button.Button("Conv Action", button.Options{}) },
			Tool:           func() { button.Button("Tool Action", button.Options{}) },
		}).Style(s.Height(420))
		surface.Dialog(dialogOpen, surface.DialogOptions{Title: prop.Str("Confirm")}, func() {
			button.Button("Dialog Confirm", button.Options{}).AutoFocus()
		}, nil, nil)
	}, testkit.WithSize(1080, 420), testkit.WithReduceMotion(true))

	h.MustFocus("Nav Action")
	h.Frame()

	dialogOpen.Set(true)
	h.SettleFrames(2)
	if !h.Focused("Dialog Confirm") {
		t.Fatal("expected Dialog Confirm focused when overlay opened")
	}

	p := prefs.Peek()
	p.NavigationClosed = true
	prefs.Set(p)
	h.SettleFrames(3)

	if !h.Focused("Dialog Confirm") {
		t.Fatal("collapsing Navigation stole focus away from open modal Dialog")
	}
}

func TestShellCollapseUnfocusedPaneDoesNotStealFocus(t *testing.T) {
	prefs := ui.NewSignal(shell.Prefs{NavigationWidth: 260, ToolWidth: 280})
	h := testkit.New(t, func() {
		shell.Layout(shell.Options{Width: 1080, Prefs: prefs}, shell.Slots{
			NavigationRail: func() { button.Button("Rail Action", button.Options{}) },
			Navigation:     func() { button.Button("Nav Action", button.Options{}) },
			Conversation:   func() { button.Button("Conv Action", button.Options{}) },
			Tool:           func() { button.Button("Tool Action", button.Options{}) },
		}).Style(s.Height(420))
	}, testkit.WithSize(1080, 420), testkit.WithReduceMotion(true))

	h.MustFocus("Tool Action")
	h.Frame()
	if !h.Focused("Tool Action") {
		t.Fatal("expected Tool Action focused")
	}

	p := prefs.Peek()
	p.NavigationClosed = true
	prefs.Set(p)
	h.SettleFrames(3)

	if !h.Focused("Tool Action") {
		t.Fatal("collapsing unfocused Navigation pane stole focus from Tool Action")
	}
}
