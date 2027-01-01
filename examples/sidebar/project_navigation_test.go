package sidebarexamples_test

import (
	"errors"
	"slices"
	"strconv"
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
	"github.com/mira-lake/mila-ui/ui/undobutton"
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
			model.WatchArchives()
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
		model.WatchArchives()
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
				model.WatchArchives()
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
				if homes != 0 || selected.Peek() == "" || model.ArchiveState("conversation-spacing").Phase() == undobutton.Succeeded {
					t.Fatal("closed model processed archive")
				}
			} else {
				shown.Set(true)
				tt.Frame()
				if homes != 1 || selected.Peek() != "" || model.ArchiveState("conversation-spacing").Phase() != undobutton.Succeeded {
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
				model.WatchArchives()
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
			if model.ArchiveState("conversation-spacing").Phase() != undobutton.Succeeded || selected.Peek() != "" || homes != 1 {
				t.Fatalf("%s did not archive selected session and navigate home: archived=%v sel=%q homes=%d",
					mode, model.ArchiveState("conversation-spacing").Phase() == undobutton.Succeeded, selected.Peek(), homes)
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

func TestProjectNavigationReviewFixes(t *testing.T) {
	t.Run("same-source-append-reallocation-keeps-countdown", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		model := sidebarexamples.ProjectNavModel{
			Nodes: []sidebar.SidebarNode{{
				ID: "p1", Label: "studio-app", Expanded: true,
				Children: []sidebar.SidebarNode{{ID: "s1", Label: "Alpha"}},
			}},
		}
		defer model.Close()
		selected := ui.NewSignal("s1")
		commits := 0
		tt := ui.NewTesterWith(func() {
			theme.AdoptAppearance(app)
			model.WatchArchives()
			sidebarexamples.ProjectNavigation01(
				&model, selected, func(id string) { selected.Set(id) }, func(string) {}, func(string, string) {},
				func(_ string, _ uint64, complete func(error)) { commits++; complete(nil) },
				func() {},
			)
		}, 420, 420, ui.TesterOptions{ReduceMotion: true})
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		r, ok := tt.Find("Alpha")
		if !ok {
			t.Fatal("missing Alpha")
		}
		tt.MoveTo(ui.Point{X: r.X + 10, Y: r.Y + r.H/2})
		if err := tt.Click("Archive · Alpha"); err != nil {
			t.Fatal(err)
		}
		// Append enough siblings to force backing-array reallocation on the same source.
		for i := range 16 {
			model.Nodes[0].Children = append(model.Nodes[0].Children, sidebar.SidebarNode{
				ID: "extra-" + string(rune('a'+i)), Label: "Extra",
			})
		}
		model.Invalidate()
		tt.Frame()
		tt.Advance(2500 * time.Millisecond)
		if commits != 1 {
			t.Fatalf("same-source slice reallocation canceled countdown: commits=%d", commits)
		}
	})

	t.Run("reset-after-commit-rejects-stale-receipt-and-reinsert-keeps-row", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		model := sidebarexamples.ProjectNavModel{
			Nodes: []sidebar.SidebarNode{{
				ID: "p1", Label: "studio-app", Expanded: true,
				Children: []sidebar.SidebarNode{{ID: "s1", Label: "Alpha"}},
			}},
		}
		defer model.Close()
		selected := ui.NewSignal("s1")
		homes := 0
		var receipts []func(error)
		tt := ui.NewTesterWith(func() {
			theme.AdoptAppearance(app)
			model.WatchArchives()
			sidebarexamples.ProjectNavigation01(
				&model, selected, func(id string) { selected.Set(id) }, func(string) {}, func(string, string) {},
				func(_ string, _ uint64, complete func(error)) { receipts = append(receipts, complete) },
				func() { homes++ },
			)
		}, 420, 420, ui.TesterOptions{ReduceMotion: true})
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		r, _ := tt.Find("Alpha")
		tt.MoveTo(ui.Point{X: r.X + 10, Y: r.Y + r.H/2})
		if err := tt.Click("Archive · Alpha"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(2500 * time.Millisecond)
		if len(receipts) != 1 {
			t.Fatalf("expected 1 receipt, got %d", len(receipts))
		}
		// Explicitly reset the same state before delivering the stale receipt.
		model.Archives["s1"].Reset()
		tt.Frame()
		receipts[0](nil)
		tt.Frame()
		if homes != 0 || selected.Peek() != "s1" || model.ArchiveState("s1").Phase() == undobutton.Succeeded {
			t.Fatalf("stale receipt after Reset applied archive: homes=%d sel=%q archived=%v", homes, selected.Peek(), model.ArchiveState("s1").Phase() == undobutton.Succeeded)
		}

		// Now complete a fresh archive, let it settle and remove the row, then re-insert same ID:
		// the newly inserted record must NOT be immediately deleted by a stale Archived marker.
		r, _ = tt.Find("Alpha")
		tt.MoveTo(ui.Point{X: r.X + 10, Y: r.Y + r.H/2})
		if err := tt.Click("Archive · Alpha"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(2500 * time.Millisecond)
		receipts[1](nil)
		tt.Advance(700 * time.Millisecond)
		if len(model.Nodes[0].Children) != 0 {
			t.Fatalf("settled row not removed: %d", len(model.Nodes[0].Children))
		}
		model.Nodes[0].Children = append(model.Nodes[0].Children, sidebar.SidebarNode{ID: "s1", Label: "Alpha Reborn"})
		model.Invalidate()
		tt.Frame()
		if len(model.Nodes[0].Children) != 1 || !tt.HasText("Alpha Reborn") {
			t.Fatalf("re-inserted same ID was deleted by stale removal marker: children=%d", len(model.Nodes[0].Children))
		}
	})

	t.Run("whole-page-unmount-settles-before-remount", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		var model sidebarexamples.ProjectNavModel
		defer model.Close()
		selected := ui.NewSignal("conversation-spacing")
		shown := ui.NewSignal(true)
		homes := 0
		tt := ui.NewTesterWith(func() {
			theme.AdoptAppearance(app)
			model.WatchArchives()
			ui.Show(shown.Get, func() {
				sidebarexamples.ProjectNavigation01(
					&model, selected, func(id string) { selected.Set(id) }, func(string) {}, func(string, string) {},
					func(_ string, _ uint64, complete func(error)) { complete(nil) },
					func() { homes++ },
				)
			})
		}, 420, 420, ui.TesterOptions{ReduceMotion: true})
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		r, _ := tt.Find("Sidebar spacing and hierarchy")
		tt.MoveTo(ui.Point{X: r.X + 10, Y: r.Y + r.H/2})
		if err := tt.Click("Archive · Sidebar spacing and hierarchy"); err != nil {
			t.Fatal(err)
		}
		shown.Set(false)
		tt.Frame()
		tt.Advance(3200 * time.Millisecond)
		if homes != 1 || selected.Peek() != "" {
			t.Fatalf("whole-page unmount did not commit: homes=%d sel=%q", homes, selected.Peek())
		}
		if len(model.Nodes[0].Children) != 6 {
			t.Fatalf("whole-page unmount did not prune settled row before remount: children=%d, want 6", len(model.Nodes[0].Children))
		}
		shown.Set(true)
		tt.Frame()
		if tt.HasText("Sidebar spacing and hierarchy") {
			t.Fatal("archived session reappeared after remount")
		}
	})

	t.Run("folded-archive-failure-announces-with-name-once", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		var model sidebarexamples.ProjectNavModel
		defer model.Close()
		selected := ui.NewSignal("conversation-spacing")
		var complete func(error)
		tt := ui.NewTesterWith(func() {
			theme.AdoptAppearance(app)
			model.WatchArchives()
			sidebarexamples.ProjectNavigation01(
				&model, selected, func(id string) { selected.Set(id) }, func(string) {}, func(string, string) {},
				func(_ string, _ uint64, done func(error)) { complete = done },
				func() {},
			)
		}, 420, 420, ui.TesterOptions{ReduceMotion: true})
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		r, _ := tt.Find("Review component interactions")
		tt.MoveTo(ui.Point{X: r.X + 10, Y: r.Y + r.H/2})
		if err := tt.Click("Archive · Review component interactions"); err != nil {
			t.Fatal(err)
		}
		if err := tt.Click("studio-app"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(2500 * time.Millisecond)
		_ = tt.Announcements()
		complete(errors.New("network error"))
		tt.Frame()
		got := tt.Announcements()
		found := 0
		for _, msg := range got {
			if strings.Contains(msg, "Review component interactions") {
				found++
			}
		}
		if found != 1 {
			t.Fatalf("folded archive failure announcements = %v, want 1 message mentioning session title", got)
		}
		// Re-expanding must not duplicate the failure announcement.
		if err := tt.Click("studio-app"); err != nil {
			t.Fatal(err)
		}
		if extra := tt.Announcements(); len(extra) != 0 {
			t.Fatalf("re-expanding duplicated failure announcement: %v", extra)
		}
	})

	t.Run("visible-archive-failure-does-not-duplicate-announcement", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		var model sidebarexamples.ProjectNavModel
		defer model.Close()
		selected := ui.NewSignal("conversation-spacing")
		var complete func(error)
		tt := ui.NewTesterWith(func() {
			theme.AdoptAppearance(app)
			model.WatchArchives()
			sidebarexamples.ProjectNavigation01(
				&model, selected, func(id string) { selected.Set(id) }, func(string) {}, func(string, string) {},
				func(_ string, _ uint64, done func(error)) { complete = done },
				func() {},
			)
		}, 420, 420, ui.TesterOptions{ReduceMotion: true})
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		r, _ := tt.Find("Review component interactions")
		tt.MoveTo(ui.Point{X: r.X + 10, Y: r.Y + r.H/2})
		if err := tt.Click("Archive · Review component interactions"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(2500 * time.Millisecond)
		_ = tt.Announcements()
		complete(errors.New("network error"))
		tt.Frame()
		if got := tt.Announcements(); len(got) != 1 {
			t.Fatalf("visible archive failure announcements = %v, want exactly 1 (no duplicate)", got)
		}
	})

	t.Run("replace-source-invalidates-pending-feedback-unmounted-and-reentry", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		nodesA := func() []sidebar.SidebarNode {
			return []sidebar.SidebarNode{{
				ID: "proj-a", Label: "project-a", Expanded: true,
				Children: []sidebar.SidebarNode{{ID: "shared-id", Label: "Session A"}},
			}}
		}
		nodesB := func() []sidebar.SidebarNode {
			return []sidebar.SidebarNode{{
				ID: "proj-b", Label: "project-b", Expanded: true,
				Children: []sidebar.SidebarNode{{ID: "shared-id", Label: "Session B"}},
			}}
		}
		model := sidebarexamples.ProjectNavModel{Nodes: nodesA()}
		defer model.Close()
		selected := ui.NewSignal("shared-id")
		shown := ui.NewSignal(true)
		homes := 0
		var receipts []func(error)
		tt := ui.NewTesterWith(func() {
			theme.AdoptAppearance(app)
			model.WatchArchives()
			ui.Show(shown.Get, func() {
				sidebarexamples.ProjectNavigation01(
					&model, selected, func(id string) { selected.Set(id) }, func(string) {}, func(string, string) {},
					func(_ string, _ uint64, done func(error)) { receipts = append(receipts, done) },
					func() { homes++ },
				)
			})
		}, 420, 420, ui.TesterOptions{ReduceMotion: true})
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		// 1. ReplaceSource during Pending (even reusing same backing array slot) cancels countdown.
		r, _ := tt.Find("Session A")
		tt.MoveTo(ui.Point{X: r.X + 10, Y: r.Y + r.H/2})
		if err := tt.Click("Archive · Session A"); err != nil {
			t.Fatal(err)
		}
		if err := tt.Click("project-a"); err != nil {
			t.Fatal(err)
		}
		reused := model.Nodes
		reused[0].ID, reused[0].Label = "proj-b", "project-b"
		reused[0].Children = append(reused[0].Children[:0], sidebar.SidebarNode{ID: "shared-id", Label: "Session B"})
		model.ReplaceSource(reused)
		tt.Advance(3000 * time.Millisecond)
		if len(receipts) != 0 {
			t.Fatalf("ReplaceSource during Pending sent %d requests", len(receipts))
		}

		// 2. ReplaceSource during 600ms success feedback clears Archived so new source keeps same ID.
		model.ReplaceSource(nodesA())
		tt.Frame()
		r, _ = tt.Find("Session A")
		tt.MoveTo(ui.Point{X: r.X + 10, Y: r.Y + r.H/2})
		if err := tt.Click("Archive · Session A"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(2500 * time.Millisecond)
		receipts[len(receipts)-1](nil)
		tt.Frame()
		model.ReplaceSource(nodesB())
		tt.Advance(700 * time.Millisecond)
		if len(model.Nodes[0].Children) != 1 || model.Nodes[0].Children[0].Label != "Session B" {
			t.Fatalf("ReplaceSource during feedback deleted new source row: %+v", model.Nodes[0].Children)
		}

		// 3. Commit on B, unmount, ReplaceSource(A), deliver B's stale receipt, remount A -> Idle.
		r, _ = tt.Find("Session B")
		tt.MoveTo(ui.Point{X: r.X + 10, Y: r.Y + r.H/2})
		if err := tt.Click("Archive · Session B"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(2500 * time.Millisecond)
		staleB := receipts[len(receipts)-1]
		shown.Set(false)
		tt.Frame()
		model.ReplaceSource(nodesA())
		staleB(nil)
		shown.Set(true)
		tt.Frame()
		if model.ArchiveState("shared-id").Phase() != undobutton.Idle || len(model.Nodes[0].Children) != 1 {
			t.Fatalf("unmounted ReplaceSource left stale state: phase=%v children=%d",
				model.ArchiveState("shared-id").Phase(), len(model.Nodes[0].Children))
		}

		// 4. Commit on A, ReplaceSource(B), ReplaceSource(A), deliver old A receipt -> ignored, no home nav.
		selected.Set("shared-id")
		homesBefore := homes
		r, _ = tt.Find("Session A")
		tt.MoveTo(ui.Point{X: r.X + 10, Y: r.Y + r.H/2})
		if err := tt.Click("Archive · Session A"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(2500 * time.Millisecond)
		staleA := receipts[len(receipts)-1]
		model.ReplaceSource(nodesB())
		tt.Frame()
		model.ReplaceSource(nodesA())
		tt.Frame()
		staleA(nil)
		tt.Advance(700 * time.Millisecond)
		if homes != homesBefore || len(model.Nodes[0].Children) != 1 || selected.Peek() != "shared-id" {
			t.Fatalf("stale A receipt after A->B->A applied archive: homes=%d->%d children=%d sel=%q",
				homesBefore, homes, len(model.Nodes[0].Children), selected.Peek())
		}
	})
}

func TestProjectArchiveOwnership(t *testing.T) {
	for _, scenario := range []string{
		"page-first", "delete-pending", "delete-request", "delete-feedback",
		"switch-on-success", "close-on-success", "switch-on-selection",
		"close-on-reset", "replace-on-reset",
		"hidden-failure", "clipped-failure", "retired-rows", "pressed-switch", "remount",
	} {
		t.Run(scenario, func(t *testing.T) {
			ui.TakeTurn(t)
			app := theme.NewAppearance(theme.AppearanceOptions{})
			nodes := func(label string) []sidebar.SidebarNode {
				return []sidebar.SidebarNode{{ID: "p", Label: "Project", Expanded: true, Children: []sidebar.SidebarNode{
					{ID: "a", Label: label}, {ID: "b", Label: "Beta"},
				}}}
			}
			model := sidebarexamples.ProjectNavModel{Nodes: nodes("Alpha")}
			defer model.Close()
			onReset := scenario == "close-on-reset" || scenario == "replace-on-reset"
			resetSeen := false
			shown, selected := ui.NewSignal(true), ui.NewSignal("a")
			var receipt func(error)
			homes := 0
			tt := ui.NewTesterWith(func() {
				theme.AdoptAppearance(app)
				ui.Show(shown, func() {
					sidebarexamples.ProjectNavigation01(&model, selected, func(string) {}, func(string) {}, func(string, string) {},
						func(_ string, _ uint64, done func(error)) { receipt = done }, func() { homes++ })
				})
				// The root can install its observer after the page mounts.
				model.WatchArchives()
				if onReset {
					ui.Watch(model.ArchiveState("a").Phase, func(phase, prev undobutton.Phase) {
						if prev == undobutton.Pending && phase == undobutton.Idle {
							resetSeen = true
							if scenario == "close-on-reset" {
								model.Close()
							} else {
								model.ReplaceSource(nil)
							}
						}
					})
				}
				if scenario == "switch-on-success" || scenario == "close-on-success" {
					ui.Watch(model.ArchiveState("a").Phase, func(phase, _ undobutton.Phase) {
						if phase == undobutton.Succeeded {
							if scenario == "switch-on-success" {
								model.ReplaceSource(nodes("New"))
							} else {
								model.Close()
							}
						}
					})
				}
				if scenario == "switch-on-selection" {
					ui.Watch(selected.Get, func(id, _ string) {
						if id == "" {
							model.ReplaceSource(nodes("New"))
						}
					})
				}
			}, 480, 520, ui.TesterOptions{ReduceMotion: true})
			defer tt.Close()
			tt.SetLocale("en")
			tt.Frame()
			r, ok := tt.Find("Alpha")
			if !ok {
				t.Fatal("missing original session")
			}
			tt.MoveTo(r.Center())
			b, ok := tt.Find("Archive · Alpha")
			if !ok {
				t.Fatal("missing archive button")
			}
			if scenario == "pressed-switch" {
				model.ReplaceSource(nodes("Next"))
				tt.Frame()
				tt.Press(b.Center(), 0)
				model.ReplaceSource(nodes("New"))
				tt.Frame()
				tt.Release(b.Center())
				tt.Advance(3 * time.Second)
				if receipt != nil {
					t.Fatal("old press activated a replacement")
				}
				return
			}
			if err := tt.Click("Archive · Alpha"); err != nil {
				t.Fatal(err)
			}
			if onReset {
				model.ReplaceSource(nodes("Next"))
				if !resetSeen || len(model.Archives) != 0 || len(model.RowMenus) != 0 {
					t.Fatalf("reset observed=%t, retained %d archives and %d menus", resetSeen, len(model.Archives), len(model.RowMenus))
				}
				return
			}
			if scenario == "remount" {
				op := model.Archives["a"]
				shown.Set(false)
				tt.Frame()
				shown.Set(true)
				tt.Frame()
				if op == nil || model.Archives["a"] != op {
					t.Fatal("remount replaced the countdown")
				}
				return
			}
			replace := func() {
				model.Nodes[0].Children = model.Nodes[0].Children[1:]
				model.Invalidate()
				tt.Frame()
				model.Nodes = nodes("New")
				model.Invalidate()
				tt.Frame()
			}
			switch scenario {
			case "page-first":
				shown.Set(false)
				tt.Frame()
			case "delete-pending":
				replace()
			case "retired-rows":
				model.ReplaceSource([]sidebar.SidebarNode{})
				tt.Frame()
				if len(model.Archives) != 0 || len(model.RowMenus) != 0 {
					t.Fatalf("retained %d archives, %d menus", len(model.Archives), len(model.RowMenus))
				}
				return
			}
			tt.Advance(2600 * time.Millisecond)
			if scenario == "delete-pending" {
				if receipt != nil {
					t.Fatal("sent the removed session's request for its replacement")
				}
				return
			}
			if receipt == nil {
				t.Fatal("missing archive request")
			}
			switch scenario {
			case "delete-request":
				replace()
			case "hidden-failure", "clipped-failure":
				if scenario == "hidden-failure" {
					tt.SetWindowHidden(true)
				} else {
					model.ShowAll["p"] = true
					for i := range 20 {
						model.Nodes[0].Children = append(model.Nodes[0].Children, sidebar.SidebarNode{ID: strconv.Itoa(i), Label: "Session"})
					}
					model.Invalidate()
					tt.Frame()
					model.Scroll.ScrollTo(0, b.Y+b.H+1)
				}
				tt.Frame()
				_ = tt.Announcements()
				receipt(errors.New("archive failed"))
				tt.SetWindowHidden(false)
				tt.Frame()
				if got := tt.Announcements(); len(got) != 1 || got[0] != "Archive failed · Alpha" {
					t.Fatalf("invisible archive failure announcements: %v", got)
				}
				return
			}
			receipt(nil)
			if scenario == "delete-feedback" {
				replace()
			}
			tt.Advance(time.Second)
			present := slices.ContainsFunc(model.Nodes[0].Children, func(n sidebar.SidebarNode) bool { return n.ID == "a" })
			if scenario == "page-first" {
				if present || homes != 1 {
					t.Fatal("archive not settled by the window after page cleanup")
				}
				return
			}
			wantHomes := 0
			if scenario == "delete-feedback" {
				wantHomes = 1
			}
			if !present || homes != wantHomes {
				t.Fatalf("stale receipt: session present=%v homes=%d", present, homes)
			}
		})
	}
}
