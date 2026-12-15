package threadinfoexamples_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	threadinfoexamples "github.com/mira-lake/mila-ui/examples/threadinfo"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
)

func TestThreadInfoExamplesSmoke(t *testing.T) {
	now := time.Date(2026, time.September, 10, 14, 30, 0, 0, time.UTC)

	t.Run("ThreadInfo-01", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		var state threadinfoexamples.PanelState
		snapshot := threadpanel.OverviewData{
			Now:       now,
			Directory: "/workspace/app",
			Collaborators: []threadpanel.OverviewCollaborator{
				{ID: "worker-1", Title: "Review worker", Tone: status.SessionRunning},
			},
		}
		data := ui.NewSignal(&snapshot)
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Size(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				threadinfoexamples.ThreadInfo01(&state, data, func(string) {}, func() {}, func() {}, func() {})
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		if !tt.HasText("Review worker") {
			t.Fatalf("missing collaborator row in Overview: %v", tt.Texts())
		}
	})

	t.Run("ThreadInfo-02", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		var state threadinfoexamples.PanelState
		snapshot := threadpanel.GitData{
			Branch:        "feat/review-markers",
			BaseBranch:    "main",
			SyncState:     threadpanel.GitSyncAheadBehind,
			Ahead:         1,
			ShowCommitBox: true,
			PrimaryAction: threadpanel.GitPrimaryAction{ID: "commit", Label: "Commit"},
			Commits: []threadpanel.GitCommit{
				{SHA: "a1b2c3d", Subject: "Bind viewed markers to revisions", Author: "Dev", Timestamp: now.Add(-10 * time.Minute)},
			},
			Now: now,
		}
		data := ui.NewSignal(&snapshot)
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Height(600), style.Padding(theme.SpaceGroup)).Children(func() {
				threadinfoexamples.ThreadInfo02(
					&state, data,
					func(string) {}, func(string, string) {}, func(string) {}, func() {},
					func(string, bool) {}, func(string) {}, func() {}, func(string) {},
					func(string, string) {}, func(string) {},
				)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		if !tt.HasText("feat/review-markers") {
			t.Fatalf("missing branch name in GitPanel: %v", tt.Texts())
		}
	})

	t.Run("ThreadInfo-03", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		var state threadinfoexamples.PanelState
		var prefs threadinfoexamples.PanelPrefs
		snapshot := threadpanel.ChangesData{
			Scope:        threadpanel.ChangeScopeUncommitted,
			BaseLabel:    "main",
			HeadLabel:    "Worktree",
			RootPath:     "/workspace/app",
			AllowStaging: true,
			Files: []threadpanel.ChangeFile{
				{Path: "view.go", Revision: "rev-1", Added: 4, Deleted: 1, Language: "go", OldText: "package p\n", NewText: "package p\n// updated\n"},
			},
		}
		data := ui.NewSignal(&snapshot)
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Height(600), style.Padding(theme.SpaceGroup)).Children(func() {
				threadinfoexamples.ThreadInfo03(
					&state, &prefs, data,
					func(threadpanel.ChangesPrefs) {}, func(threadpanel.ChangeScope) {},
					func(string) {}, func(string) {}, func(string) {}, func(string) {},
					func(string, string, bool) {}, func(threadpanel.ChangeSelectionRef) {},
					func(threadpanel.ChangeReviewNote) {}, func(threadpanel.ChangeReviewNote) {},
					func(string) {}, func([]threadpanel.ChangeReviewNote) {},
					func(string) {}, func(string) {},
				)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		if !tt.HasText("view.go") {
			t.Fatalf("missing changed file in ChangesPanel: %v", tt.Texts())
		}
	})

	t.Run("ThreadInfo-04", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		var state threadinfoexamples.PanelState
		snapshot := threadpanel.ArtifactsData{
			Now: now,
			Items: []threadpanel.Artifact{{
				ID:    "specification",
				Title: "Review Markers",
				Kind:  threadpanel.ArtifactKindDoc,
				Revisions: []threadpanel.ArtifactRevision{{
					ID:        "1",
					Path:      "/workspace/app/spec.md",
					SizeLabel: "2.1 KB",
					UpdatedAt: now.Add(-5 * time.Minute),
					Content:   "# Review Markers\n\nRevision-bound viewed state.",
				}},
			}},
		}
		data := ui.NewSignal(&snapshot)
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Height(600), style.Padding(theme.SpaceGroup)).Children(func() {
				threadinfoexamples.ThreadInfo04(
					&state, data,
					func(string) {}, func(string, string) {}, func(string, string) {}, func(string, string) {},
				)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		if !tt.HasText("Review Markers") {
			t.Fatalf("missing artifact title in ArtifactsPanel: %v", tt.Texts())
		}
	})

	t.Run("ThreadInfo-05", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		var state threadinfoexamples.PanelState
		var prefs threadinfoexamples.PanelPrefs
		snapshot := threadpanel.FilesData{
			RootPath:  "/workspace/app",
			OpenFiles: []string{"README.md"},
			Tree: []*filetree.FileNode{
				{ID: "readme", Name: "README.md", Path: "README.md"},
			},
			Document: &threadpanel.FileDocument{
				Path:     "README.md",
				Revision: "r1",
				Language: "markdown",
				Content:  "# Workspace\n\nFiles panel example.\n",
			},
		}
		data := ui.NewSignal(&snapshot)
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Size(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				threadinfoexamples.ThreadInfo05(
					&state, &prefs, data,
					func(threadpanel.FilesPrefs) {},
					func(string) {}, func(string) {}, func([]string) {},
					func(string) {}, func(string) {},
					func(string, string) {}, func(string, string) {}, func(string) {},
				)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		if !tt.HasText("README.md") {
			t.Fatalf("missing open file tab in FilesPanel: %v", tt.Texts())
		}
	})

	t.Run("ThreadInfo-06", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		var state threadinfoexamples.PanelState
		var prefs threadinfoexamples.PanelPrefs
		snapshot := threadpanel.CollaborationData{
			CurrentID: "current",
			Now:       now,
			Members: []threadpanel.CollabMember{
				{ID: "parent", Title: "Planning", Relation: threadpanel.CollabRelationParent, Tone: status.SessionIdle},
				{ID: "current", ParentID: "parent", Title: "Review markers", Relation: threadpanel.CollabRelationCurrent, Tone: status.SessionRunning},
				{ID: "worker", ParentID: "current", Title: "Lint sweep", Relation: threadpanel.CollabRelationSubagent, Subscription: threadpanel.CollabSubscriptionSubscribed, Tone: status.SessionRunning, CanStop: true},
			},
		}
		data := ui.NewSignal(&snapshot)
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Height(600), style.Padding(theme.SpaceGroup)).Children(func() {
				threadinfoexamples.ThreadInfo06(
					&state, &prefs, data,
					func(threadpanel.CollaborationPrefs) {},
					func(string) {}, func(string) {}, func(string, bool) {}, func(string) {},
				)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		if !tt.HasText("Lint sweep") {
			t.Fatalf("missing subagent row in CollaborationPanel: %v", tt.Texts())
		}
	})
}
