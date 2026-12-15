package sidebarexamples_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	sidebarexamples "github.com/mira-lake/mila-ui/examples/sidebar"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func sampleWorkspaceProjects() []sidebar.WorkspaceProject {
	return []sidebar.WorkspaceProject{{
		ID:       "proj-app",
		Label:    "studio-app",
		Expanded: true,
		Worktrees: []sidebar.WorkspaceWorktree{{
			ID:       "wt-main",
			Branch:   "main",
			Primary:  true,
			Expanded: true,
			Sessions: []sidebar.WorkspaceSession{{
				ID:           "sess-1",
				Title:        "Review sidebar layout",
				ProviderIcon: brands.OpenAI(),
				Runtime:      status.RuntimeAgent,
				Status:       sidebar.SessionStatus{Tone: status.SessionRunning},
			}},
		}},
	}}
}

func TestProjectNavigationExamplesSmoke(t *testing.T) {
	t.Run("ProjectNavigation-01", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		var model sidebarexamples.ProjectNavModel
		defer model.Close()
		selected := ui.NewSignal("conversation-spacing")
		navCalls := 0
		lastRead := ""
		homeCalls := 0
		var deferredReceipt func(error)
		deferArchive := false
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				sidebarexamples.ProjectNavigation01(
					&model,
					selected,
					func(id string) {
						navCalls++
						selected.Set(id)
					},
					func(id string) { lastRead = id },
					func(string, string) {},
					func(_ string, _ uint64, complete func(error)) {
						if deferArchive {
							deferredReceipt = complete
							return
						}
						complete(nil)
					},
					func() { homeCalls++ },
				)
			})
		}, 960, 720)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		if err := tt.Click("Show more · 2"); err != nil {
			t.Fatalf("click Show more: %v", err)
		}
		if !model.ShowAll["project-studio"] {
			t.Fatal("expected Show more to expand studio-app projection")
		}
		// A -> B -> A navigation must observe live selectedID updates.
		if err := tt.Click("Review component interactions"); err != nil {
			t.Fatalf("click B: %v", err)
		}
		if selected.Peek() != "conversation-review" || navCalls != 1 {
			t.Fatalf("after A->B: selected=%q navCalls=%d", selected.Peek(), navCalls)
		}
		if err := tt.Click("Sidebar spacing and hierarchy"); err != nil {
			t.Fatalf("click A: %v", err)
		}
		if selected.Peek() != "conversation-spacing" || navCalls != 2 || lastRead != "conversation-spacing" {
			t.Fatalf("after B->A: selected=%q navCalls=%d lastRead=%q", selected.Peek(), navCalls, lastRead)
		}

		// Late archive receipt for A after user navigated to B must not hijack B or call requestHome.
		deferArchive = true
		rowA, ok := tt.Find("Sidebar spacing and hierarchy")
		if !ok {
			t.Fatal("missing row A")
		}
		tt.MoveTo(ui.Point{X: rowA.X + 10, Y: rowA.Y + rowA.H/2})
		if err := tt.Click("Archive · Sidebar spacing and hierarchy"); err != nil {
			t.Fatalf("click archive A: %v", err)
		}
		tt.Advance(2500 * time.Millisecond)
		if deferredReceipt == nil {
			t.Fatal("expected deferred archive receipt for A")
		}
		selected.Set("conversation-review")
		tt.Frame()
		deferredReceipt(nil)
		tt.Frame()
		if selected.Peek() != "conversation-review" || homeCalls != 0 {
			t.Fatalf("late receipt hijacked navigation: selected=%q homeCalls=%d", selected.Peek(), homeCalls)
		}

		// Archiving the currently active item (B) calls requestHome exactly once.
		deferArchive = false
		tt.Advance(1000 * time.Millisecond)
		rowB, ok := tt.Find("Review component interactions")
		if !ok {
			t.Fatal("missing row B")
		}
		tt.MoveTo(ui.Point{X: rowB.X + 10, Y: rowB.Y + rowB.H/2})
		if err := tt.Click("Archive · Review component interactions"); err != nil {
			t.Fatalf("click archive B: %v", err)
		}
		tt.Advance(2500 * time.Millisecond)
		if selected.Peek() != "" || homeCalls != 1 {
			t.Fatalf("archiving current item: selected=%q homeCalls=%d, want empty and 1", selected.Peek(), homeCalls)
		}
	})

	t.Run("ProjectNavigation-02", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Row().Style(style.Gap(theme.SpaceInline), style.Padding(theme.SpaceGroup), style.Align(style.Center)).Children(func() {
				sidebarexamples.ProjectNavigation02()
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		if !tt.HasText("Agent") {
			t.Fatalf("missing runtime tag in ProjectNavigation-02: %v", tt.Texts())
		}
	})

	t.Run("ProjectNavigation-03", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		var scope hovercard.Scope
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Gap(theme.SpaceGroup), style.Padding(theme.SpaceGroup)).Children(func() {
				sBtn := button.Button("Session trigger", button.Options{})
				wBtn := button.Button("Worktree trigger", button.Options{})
				sidebarexamples.ProjectNavigation03(
					&scope, sBtn, wBtn, "Routing session",
					func(ids []string) []sidebar.SessionHoverField {
						fields := make([]sidebar.SessionHoverField, len(ids))
						for i, id := range ids {
							fields[i] = sidebar.SessionHoverField{ID: id, Label: id, Value: "ok"}
						}
						return fields
					},
					func() {},
				)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		if !tt.HasText("Routing session") || !tt.HasText("feat/session-nav") {
			t.Fatalf("missing inline hover card content: %v", tt.Texts())
		}
	})

	t.Run("ProjectNavigation-04", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		model := &sidebarexamples.WorkspaceModel{SelectedID: "sess-1"}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				sidebarexamples.ProjectNavigation04(
					model,
					sampleWorkspaceProjects,
					func() {},
					func(sidebar.WorkspaceProject, sidebar.WorkspaceWorktree, ui.Element) {},
					func(sidebar.WorkspaceProject, *sidebar.WorkspaceWorktree, sidebar.WorkspaceSession, ui.Element) {},
				)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		if !tt.HasText("Review sidebar layout") {
			t.Fatalf("missing session in WorkspaceTree: %v", tt.Texts())
		}
	})

	t.Run("ProjectNavigation-05", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		model := &sidebarexamples.WorkspaceModel{SelectedID: "sess-1"}
		dotSemantics := ui.NewSignal("full")
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Gap(theme.SpaceGroup), style.Padding(theme.SpaceGroup)).Children(func() {
				sidebarexamples.ProjectNavigation05(model, dotSemantics, sampleWorkspaceProjects)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		if err := tt.Click("Focused"); err != nil {
			t.Fatalf("select Focused semantics: %v", err)
		}
		if dotSemantics.Peek() != "focused" {
			t.Fatalf("dotSemantics = %q, want focused", dotSemantics.Peek())
		}
	})
}
