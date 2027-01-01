package sidebarexamples_test

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	sidebarexamples "github.com/mira-lake/mila-ui/examples/sidebar"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/sidebar"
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
				Runtime:      session.RuntimeAgent,
				Status:       sidebar.SessionStatus{Tone: session.Running},
			}},
		}},
	}}
}

func TestProjectNavigationExamplesSmoke(t *testing.T) {
	t.Run("Sidebar-10", func(t *testing.T) {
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

		var label string
		for _, row := range tt.AccessAll() {
			if strings.HasPrefix(row.Name, "Sidebar spacing and hierarchy · ") && strings.HasSuffix(row.Name, " · Unread replies") {
				label = strings.TrimSuffix(row.Name, " · Unread replies")
			}
		}
		if label == "" {
			t.Fatal("missing unread label")
		}
		model.Observations[lastRead] = sidebar.SessionStatus{Tone: session.Running}
		model.Invalidate()
		tt.Frame()
		if _, ok := tt.AccessNamed(label); !ok {
			t.Fatal("read receipt did not update label")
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

	t.Run("Session-03", func(t *testing.T) {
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
			t.Fatalf("missing runtime tag in Session-03: %v", tt.Texts())
		}
	})

	t.Run("Sidebar-11", func(t *testing.T) {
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

	t.Run("WorkspaceTree-01", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		model := &sidebarexamples.WorkspaceModel{SelectedID: "sess-1"}
		model.Prefs.DisableHoverCard = true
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

		if !model.Prefs.DisableHoverCard {
			t.Fatal("hover preference overwritten")
		}
		if !tt.HasText("Review sidebar layout") {
			t.Fatalf("missing session in WorkspaceTree: %v", tt.Texts())
		}
	})

	t.Run("WorkspaceTree-02", func(t *testing.T) {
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

		model.Prefs.HideWorktrees = true
		model.Filter.Invalidate()
		tt.Frame()
		if sw, ok := tt.AccessByRole(ui.RoleSwitch, "Show Git worktrees"); !ok || sw.Checked {
			t.Fatalf("stale switch: found=%v checked=%v", ok, sw.Checked)
		}
		if err := tt.Click("Minimal"); err != nil {
			t.Fatalf("select Minimal semantics: %v", err)
		}
		if dotSemantics.Peek() != "minimal" {
			t.Fatalf("dotSemantics = %q, want minimal", dotSemantics.Peek())
		}
	})
}

func TestProjectNavigationHostRows(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{})
	model := sidebarexamples.ProjectNavModel{
		Nodes: []sidebar.SidebarNode{{ID: "project", Label: "Project", Expanded: true, Children: []sidebar.SidebarNode{{ID: "session", Label: "Notes"}}}},
	}
	defer model.Close()
	selected := ui.NewSignal("session")
	tt := ui.NewTester(func() {
		theme.AdoptAppearance(app)
		sidebarexamples.ProjectNavigation01(&model, selected, func(string) {}, func(string) {}, func(string, string) {}, func(string, uint64, func(error)) {}, func() {})
	}, 480, 480)
	defer tt.Close()
	tt.Frame()
	for _, label := range []string{"Notes", "New conversation · Project", "Archive · Notes"} {
		if _, ok := tt.Find(label); !ok {
			t.Errorf("missing %q", label)
		}
	}
	for _, row := range tt.AccessAll() {
		if row.Role == ui.RoleTreeItem && strings.HasPrefix(row.Name, "Notes · ") {
			return
		}
	}
	t.Error("missing session name on tree item")
}

func TestProjectNavigationArchiveReceipt(t *testing.T) {
	for _, retire := range []bool{false, true} {
		name := "hidden"
		if retire {
			name = "closed"
		}
		t.Run(name, func(t *testing.T) {
			ui.TakeTurn(t)
			app := theme.NewAppearance(theme.AppearanceOptions{})
			var model sidebarexamples.ProjectNavModel
			selected := ui.NewSignal("conversation-spacing")
			shown := ui.NewSignal(true)
			var complete func(error)
			homes := 0
			tt := ui.NewTester(func() {
				theme.AdoptAppearance(app)
				ui.Show(shown.Get, func() {
					sidebarexamples.ProjectNavigation01(&model, selected, func(string) {}, func(string) {}, func(string, string) {}, func(_ string, _ uint64, done func(error)) { complete = done }, func() { homes++ })
				})
			}, 640, 640)
			defer tt.Close()
			tt.SetLocale("en")
			tt.Frame()
			r, ok := tt.Find("Sidebar spacing and hierarchy")
			if !ok {
				t.Fatal("missing session")
			}
			tt.MoveTo(ui.Point{X: r.X + 10, Y: r.Y + r.H/2})
			if err := tt.Click("Archive · Sidebar spacing and hierarchy"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(2500 * time.Millisecond)
			if complete == nil {
				t.Fatal("archive not requested")
			}
			if retire {
				model.Close()
			} else {
				defer model.Close()
				shown.Set(false)
				tt.Frame()
			}
			complete(nil)
			tt.Frame()
			if retire {
				if homes != 0 || selected.Peek() == "" || model.Archived["conversation-spacing"] {
					t.Fatal("closed model processed archive")
				}
			} else {
				shown.Set(true)
				tt.Frame()
				if homes != 1 || selected.Peek() != "" || !model.Archived["conversation-spacing"] {
					t.Fatal("hidden model dropped archive")
				}
			}
		})
	}
}

func TestProjectNavigationCollapseAndScrollArchiveSelected(t *testing.T) {
	for _, mode := range []string{"collapse", "scroll"} {
		t.Run(mode, func(t *testing.T) {
			ui.TakeTurn(t)
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
			var model sidebarexamples.ProjectNavModel
			defer model.Close()
			selected := ui.NewSignal("conversation-spacing")
			homes := 0
			tt := ui.NewTesterWith(func() {
				theme.AdoptAppearance(app)
				sidebarexamples.ProjectNavigation01(
					&model,
					selected,
					func(id string) { selected.Set(id) },
					func(string) {},
					func(string, string) {},
					func(_ string, _ uint64, complete func(error)) { complete(nil) },
					func() { homes++ },
				)
			}, 420, 420, ui.TesterOptions{ReduceMotion: true})
			defer tt.Close()
			tt.SetLocale("en")
			tt.Frame()

			if mode == "scroll" {
				model.ShowAll["project-studio"] = true
				model.Nodes[1].Expanded = true
				model.Invalidate()
				tt.Frame()
			}
			r, ok := tt.Find("Sidebar spacing and hierarchy")
			if !ok {
				t.Fatal("missing selected conversation")
			}
			tt.MoveTo(ui.Point{X: r.X + 10, Y: r.Y + r.H/2})
			if err := tt.Click("Archive · Sidebar spacing and hierarchy"); err != nil {
				t.Fatalf("start archive: %v", err)
			}
			if mode == "collapse" {
				if err := tt.Click("studio-app"); err != nil {
					t.Fatalf("collapse project: %v", err)
				}
			} else {
				model.Scroll.ScrollTo(0, model.Scroll.MaxY())
				tt.Frame()
			}
			tt.Advance(2500 * time.Millisecond)
			if !model.Archived["conversation-spacing"] || selected.Peek() != "" || homes != 1 {
				t.Fatalf("%s did not archive selected session and navigate home: archived=%v sel=%q homes=%d",
					mode, model.Archived["conversation-spacing"], selected.Peek(), homes)
			}
			tt.Advance(700 * time.Millisecond)
			for _, child := range model.Nodes[0].Children {
				if child.ID == "conversation-spacing" {
					t.Fatalf("%s did not remove archived session before revealing list", mode)
				}
			}
			if mode == "collapse" {
				if err := tt.Click("studio-app"); err != nil {
					t.Fatalf("expand project: %v", err)
				}
			} else {
				model.Scroll.ScrollTo(0, 0)
				tt.Frame()
			}
			if tt.HasText("Sidebar spacing and hierarchy") {
				t.Fatalf("%s showed archived session after returning", mode)
			}
		})
	}
}
