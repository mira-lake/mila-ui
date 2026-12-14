package threadpanel_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checklist"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
)

func firstAccessByRole(t *testing.T, h *testkit.Harness, role ui.AccessRole) ui.AccessInfo {
	t.Helper()
	for _, info := range h.AccessAll() {
		if info.Role == role {
			return info
		}
	}
	t.Fatalf("no accessibility node with role %v found", role)
	return ui.AccessInfo{}
}

func hasAccessLabel(h *testkit.Harness, label string) bool {
	for _, info := range h.AccessAll() {
		if info.Name == label {
			return true
		}
	}
	return false
}

func TestV1DisabledContracts(t *testing.T) {
	t.Run("CachePolicyControl", func(t *testing.T) {
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				var st threadpanel.CachePolicyState
				mode := ui.NewSignal(threadpanel.CachePolicyOff)
				return threadpanel.CachePolicyControl(&st, threadpanel.CachePolicyOptions{
					Mode: mode.Get,
					OnChange: func(next threadpanel.CachePolicyMode) {
						fires++
						mode.Set(next)
					},
				})
			},
			Trigger: func(h *testkit.Harness) {
				info := h.MustFindAccess("Enable auto compact")
				h.ClickAt(testkit.AccessCenter(info))
			},
			Fires: func() int { return fires },
		})
	})

	t.Run("PanelHeader", func(t *testing.T) {
		active := ui.NewSignal("git")
		fires := 0
		tabs := []threadpanel.PanelTab{
			{ID: "overview", Label: "Overview"},
			{ID: "git", Label: "Git"},
		}
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return threadpanel.PanelHeader(active, tabs, threadpanel.PanelHeaderOptions{
					OnSelect: func(id string) {
						fires++
						active.Set(id)
					},
				})
			},
			Trigger: func(h *testkit.Harness) {
				info := h.MustFindAccess("Overview")
				h.ClickAt(testkit.AccessCenter(info))
			},
			Fires: func() int { return fires },
		})
	})

	t.Run("PanelFeedbackBar", func(t *testing.T) {
		msg := ui.NewSignal("Saved changes")
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return threadpanel.PanelFeedbackBar(msg, threadpanel.PanelFeedbackBarOptions{
					DismissLabel: prop.Str("Dismiss notice"),
					OnDismiss:    func() { fires++ },
				})
			},
			Trigger: func(h *testkit.Harness) {
				info := h.MustFindAccess("Dismiss notice")
				h.ClickAt(testkit.AccessCenter(info))
			},
			Fires: func() int { return fires },
		})
	})

	t.Run("SessionEnvFooter", func(t *testing.T) {
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return threadpanel.SessionEnvFooter(threadpanel.SessionEnvFooterOptions{
					Node:      prop.Str("node-a"),
					Project:   prop.Str("mila-ui"),
					Branch:    prop.Str("main"),
					HideLabel: prop.Str("Hide env strip"),
					OnHide:    func() { fires++ },
				})
			},
			Trigger: func(h *testkit.Harness) {
				info := h.MustFindAccess("Hide env strip")
				h.ClickAt(testkit.AccessCenter(info))
			},
			Fires: func() int { return fires },
		})
	})

	t.Run("SessionEnvRestoreButton", func(t *testing.T) {
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return threadpanel.SessionEnvRestoreButton(threadpanel.SessionEnvRestoreOptions{
					Label:     prop.Str("Show env strip"),
					OnRestore: func() { fires++ },
				})
			},
			Trigger: func(h *testkit.Harness) {
				info := h.MustFindAccess("Show env strip")
				h.ClickAt(testkit.AccessCenter(info))
			},
			Fires: func() int { return fires },
		})
	})

	t.Run("CompanionPane", func(t *testing.T) {
		prefs := threadpanel.CompanionPrefs{}
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				var st threadpanel.CompanionState
				return threadpanel.CompanionPane(&st, threadpanel.CompanionOptions{
					Prefs: &prefs,
					Cards: []threadpanel.CompanionCard{
						{
							ID:    "env",
							Title: "Environment",
							Render: func() {
								ui.Text("Local")
							},
						},
					},
					AvailableWidth: func() float32 { return 1200 },
				})
			},
		})
	})

	t.Run("EnvironmentCard", func(t *testing.T) {
		expanded := ui.NewSignal(false)
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return threadpanel.EnvironmentCard(expanded, threadpanel.EnvironmentCardOptions{
					Summary:     prop.Str("local · main"),
					Environment: prop.Str("Local"),
					Branch:      prop.Str("main"),
				})
			},
		})
	})

	t.Run("CompanionCollabCard", func(t *testing.T) {
		expanded := ui.NewSignal(true)
		fires := 0
		workers := []threadpanel.WorkerItem{
			{ID: "w1", Title: "Worker 1", Tone: status.SessionRunning},
		}
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return threadpanel.CompanionCollabCard(expanded, workers, threadpanel.CompanionCollabCardOptions{
					OnClickWorker: func(string) { fires++ },
				})
			},
			Trigger: func(h *testkit.Harness) {
				info := h.MustFindAccess("Worker 1")
				h.ClickAt(testkit.AccessCenter(info))
			},
			Fires: func() int { return fires },
		})
	})

	t.Run("CompanionPlanCard", func(t *testing.T) {
		expanded := ui.NewSignal(false)
		items := []checklist.TodoItem{
			{ID: "1", Title: "Migrate panel", Status: checklist.TodoInProgress},
		}
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return threadpanel.CompanionPlanCard(expanded, items, threadpanel.CompanionPlanCardOptions{})
			},
		})
	})

	t.Run("LaunchCanvas", func(t *testing.T) {
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				var st threadpanel.LaunchState
				return threadpanel.LaunchCanvas(&st, threadpanel.LaunchCanvasOptions{
					Composer: func() {
						button.Button("Start session", button.Options{}).OnClick(func() { fires++ })
					},
				})
			},
			Trigger: func(h *testkit.Harness) {
				info := h.MustFindAccess("Start session")
				h.ClickAt(testkit.AccessCenter(info))
			},
			Fires: func() int { return fires },
		})
	})

	t.Run("Overview", func(t *testing.T) {
		data := ui.NewSignal(&threadpanel.OverviewData{
			Collaborators: []threadpanel.OverviewCollaborator{
				{ID: "s1", Title: "Subsession 1", Tone: status.SessionRunning},
			},
		})
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				var st threadpanel.OverviewState
				return threadpanel.Overview(&st, data, threadpanel.OverviewOptions{})
			},
		})
	})

	t.Run("GitPanel", func(t *testing.T) {
		data := ui.NewSignal(&threadpanel.GitData{
			Branch:        "main",
			ChangedCount:  2,
			ShowCommitBox: true,
			PrimaryAction: threadpanel.GitPrimaryAction{
				ID:    "commit",
				Label: "Commit",
			},
		})
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				var st threadpanel.GitState
				return threadpanel.GitPanel(&st, data, threadpanel.GitOptions{})
			},
		})
	})

	t.Run("ChangesPanel", func(t *testing.T) {
		data := ui.NewSignal(&threadpanel.ChangesData{
			Scope: threadpanel.ChangeScopeUncommitted,
			Files: []threadpanel.ChangeFile{
				{
					Path:    "main.go",
					Kind:    threadpanel.ChangeFileModified,
					OldText: "a\n",
					NewText: "b\n",
					Added:   1,
					Deleted: 1,
				},
			},
		})
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				var st threadpanel.ChangesState
				return threadpanel.ChangesPanel(&st, data, threadpanel.ChangesOptions{})
			},
		})
	})

	t.Run("ArtifactsPanel", func(t *testing.T) {
		data := ui.NewSignal(&threadpanel.ArtifactsData{
			Items: []threadpanel.Artifact{
				{
					ID:    "a1",
					Title: "Plan",
					Kind:  threadpanel.ArtifactKindDoc,
					Revisions: []threadpanel.ArtifactRevision{
						{ID: "v1", Content: "# Plan"},
					},
				},
			},
		})
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				var st threadpanel.ArtifactsState
				return threadpanel.ArtifactsPanel(&st, data, threadpanel.ArtifactsOptions{})
			},
		})
	})

	t.Run("FilesPanel", func(t *testing.T) {
		data := ui.NewSignal(&threadpanel.FilesData{
			OpenFiles: []string{"main.go"},
			Document: &threadpanel.FileDocument{
				Path:     "main.go",
				Kind:     threadpanel.FileKindCode,
				Language: "go",
				Content:  "package main\n",
			},
		})
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				var st threadpanel.FilesState
				return threadpanel.FilesPanel(&st, data, threadpanel.FilesOptions{})
			},
		})
	})

	t.Run("CollaborationPanel", func(t *testing.T) {
		data := ui.NewSignal(&threadpanel.CollaborationData{
			CurrentID: "cur",
			Members: []threadpanel.CollabMember{
				{ID: "cur", Title: "Current", Relation: threadpanel.CollabRelationCurrent},
				{ID: "c1", ParentID: "cur", Title: "Child 1", Relation: threadpanel.CollabRelationChildSession, Tone: status.SessionRunning},
			},
		})
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				var st threadpanel.CollaborationState
				return threadpanel.CollaborationPanel(&st, data, threadpanel.CollaborationOptions{})
			},
		})
	})

	t.Run("FileView", func(t *testing.T) {
		doc := ui.NewSignal(&threadpanel.FileDocument{
			Path:     "main.go",
			Kind:     threadpanel.FileKindCode,
			Language: "go",
			Content:  "package main\n",
		})
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				var st threadpanel.FileViewState
				return threadpanel.FileView(&st, doc, threadpanel.FileViewOptions{})
			},
		})
	})

	t.Run("DiffView", func(t *testing.T) {
		file := ui.NewSignal(&threadpanel.ChangeFile{
			Path:    "main.go",
			Kind:    threadpanel.ChangeFileModified,
			OldText: "line1\nline2\n",
			NewText: "line1\nline2_changed\n",
			Added:   1,
			Deleted: 1,
		})
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				var st threadpanel.DiffViewState
				return threadpanel.DiffView(&st, file, threadpanel.DiffViewOptions{})
			},
		})
	})

	t.Run("ArtifactView", func(t *testing.T) {
		art := ui.NewSignal(&threadpanel.Artifact{
			ID:    "a1",
			Title: "Snippet",
			Kind:  threadpanel.ArtifactKindData,
			Revisions: []threadpanel.ArtifactRevision{
				{ID: "v1", Path: "main.go", Language: "go", Content: "package main\n"},
			},
		})
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				var st threadpanel.ArtifactViewState
				return threadpanel.ArtifactView(&st, art, threadpanel.ArtifactViewOptions{})
			},
		})
	})
}

func TestV1WholePanelRebuildElimination(t *testing.T) {
	t.Run("GitPanelPreservesCommitDraftAcrossThemeAndDataUpdate", func(t *testing.T) {
		var st threadpanel.GitState
		data := ui.NewSignal(&threadpanel.GitData{
			Branch:        "main",
			ChangedCount:  2,
			ShowCommitBox: true,
			PrimaryAction: threadpanel.GitPrimaryAction{
				ID:    "commit",
				Label: "Commit",
			},
		})
		h := testkit.New(t, func() {
			threadpanel.GitPanel(&st, data, threadpanel.GitOptions{
				Width: 420,
			})
		}, testkit.WithSize(460, 560), testkit.WithReduceMotion(true))
		h.SettleFrames(2)

		ta := firstAccessByRole(t, h, ui.RoleTextField)
		h.ClickAt(testkit.AccessCenter(ta))
		h.Type("draft commit body")
		h.SettleFrames(2)

		if got := st.CommitMessage; got != "draft commit body" {
			t.Fatalf("CommitMessage before updates = %q, want %q", got, "draft commit body")
		}

		// Mutate theme and data signal; the commit editor must stay mounted and
		// retain its typed draft and focus without tearing down the panel.
		h.SetMode(theme.AppearanceDark)
		data.Set(&threadpanel.GitData{
			Branch:        "main",
			ChangedCount:  5,
			ShowCommitBox: true,
			PrimaryAction: threadpanel.GitPrimaryAction{
				ID:    "commit",
				Label: "Commit",
			},
		})
		h.SettleFrames(2)

		if got := st.CommitMessage; got != "draft commit body" {
			t.Fatalf("CommitMessage after updates = %q, want %q", got, "draft commit body")
		}
		after := firstAccessByRole(t, h, ui.RoleTextField)
		if !after.Focused {
			t.Fatalf("commit TextField lost focus on theme/data update (remounted)")
		}
		h.Type(" +more")
		h.SettleFrames(2)
		if got := st.CommitMessage; got != "draft commit body +more" {
			t.Fatalf("CommitMessage after continued typing = %q, want %q", got, "draft commit body +more")
		}
		h.AssertClean()
	})

	t.Run("ArtifactsPanelPreservesSearchInputAcrossThemeAndDataUpdate", func(t *testing.T) {
		var st threadpanel.ArtifactsState
		data := ui.NewSignal(&threadpanel.ArtifactsData{
			Items: []threadpanel.Artifact{
				{ID: "a1", Title: "Alpha Spec", Kind: threadpanel.ArtifactKindDoc, Revisions: []threadpanel.ArtifactRevision{{ID: "v1", Content: "alpha"}}},
				{ID: "a2", Title: "Beta Notes", Kind: threadpanel.ArtifactKindDoc, Revisions: []threadpanel.ArtifactRevision{{ID: "v1", Content: "beta"}}},
			},
		})
		h := testkit.New(t, func() {
			threadpanel.ArtifactsPanel(&st, data, threadpanel.ArtifactsOptions{
				Width: 640,
			})
		}, testkit.WithSize(680, 520), testkit.WithReduceMotion(true))
		h.SettleFrames(2)

		inp := firstAccessByRole(t, h, ui.RoleTextField)
		h.ClickAt(testkit.AccessCenter(inp))
		h.Type("Alpha")
		h.SettleFrames(2)

		h.SetMode(theme.AppearanceDark)
		data.Set(&threadpanel.ArtifactsData{
			Items: []threadpanel.Artifact{
				{ID: "a1", Title: "Alpha Spec", Kind: threadpanel.ArtifactKindDoc, Revisions: []threadpanel.ArtifactRevision{{ID: "v1", Content: "alpha updated"}}},
				{ID: "a2", Title: "Beta Notes", Kind: threadpanel.ArtifactKindDoc, Revisions: []threadpanel.ArtifactRevision{{ID: "v1", Content: "beta"}}},
				{ID: "a3", Title: "Alpha Addendum", Kind: threadpanel.ArtifactKindDoc, Revisions: []threadpanel.ArtifactRevision{{ID: "v1", Content: "extra"}}},
			},
		})
		h.SettleFrames(2)

		after := firstAccessByRole(t, h, ui.RoleTextField)
		if !after.Focused {
			t.Fatalf("ArtifactsPanel search input lost focus on theme/data update (remounted)")
		}
		if st.Query != "Alpha" {
			t.Fatalf("Query = %q, want %q", st.Query, "Alpha")
		}
		h.Type("!")
		h.SettleFrames(2)
		if st.Query != "Alpha!" {
			t.Fatalf("Query after continued typing = %q, want %q", st.Query, "Alpha!")
		}
		h.AssertClean()
	})

	t.Run("CollaborationPanelPreservesSearchInputAcrossThemeAndDataUpdate", func(t *testing.T) {
		var st threadpanel.CollaborationState
		base := sampleCollabData()
		data := ui.NewSignal(&base)
		h := testkit.New(t, func() {
			threadpanel.CollaborationPanel(&st, data, threadpanel.CollaborationOptions{})
		}, testkit.WithSize(460, 620), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.SettleFrames(2)

		searchBtn := h.MustFindAccess("Search collaboration")
		h.ClickAt(testkit.AccessCenter(searchBtn))
		h.SettleFrames(2)
		inp := firstAccessByRole(t, h, ui.RoleTextField)
		h.ClickAt(testkit.AccessCenter(inp))
		h.Type("Schema")
		h.SettleFrames(2)

		h.SetMode(theme.AppearanceDark)
		updated := sampleCollabData()
		updated.Members = append(updated.Members, threadpanel.CollabMember{
			ID: "extra", ParentID: updated.CurrentID, Title: "Schema checker",
			Relation: threadpanel.CollabRelationChildSession, Tone: status.SessionIdle,
		})
		data.Set(&updated)
		h.SettleFrames(2)

		after := firstAccessByRole(t, h, ui.RoleTextField)
		if !after.Focused {
			t.Fatalf("CollaborationPanel search input lost focus on theme/data update (remounted)")
		}
		h.Type(" diff")
		h.SettleFrames(2)
		if st.Query != "Schema diff" {
			t.Fatalf("CollaborationState.Query = %q, want %q", st.Query, "Schema diff")
		}
		h.AssertClean()
	})

	t.Run("ChangesPanelPreservesFilterInputAcrossThemeAndDataUpdate", func(t *testing.T) {
		var st threadpanel.ChangesState
		data := ui.NewSignal(&threadpanel.ChangesData{
			Scope: threadpanel.ChangeScopeUncommitted,
			Files: []threadpanel.ChangeFile{
				{Path: "pkg/alpha.go", Kind: threadpanel.ChangeFileModified, OldText: "a\n", NewText: "b\n", Added: 1, Deleted: 1},
				{Path: "pkg/beta.go", Kind: threadpanel.ChangeFileModified, OldText: "c\n", NewText: "d\n", Added: 1, Deleted: 1},
			},
		})
		h := testkit.New(t, func() {
			threadpanel.ChangesPanel(&st, data, threadpanel.ChangesOptions{
				Width: 760,
			})
		}, testkit.WithSize(800, 520), testkit.WithReduceMotion(true))
		h.SettleFrames(2)

		inp := firstAccessByRole(t, h, ui.RoleTextField)
		h.ClickAt(testkit.AccessCenter(inp))
		h.Type("alp")
		h.SettleFrames(2)

		h.SetMode(theme.AppearanceDark)
		data.Set(&threadpanel.ChangesData{
			Scope: threadpanel.ChangeScopeUncommitted,
			Files: []threadpanel.ChangeFile{
				{Path: "pkg/alpha.go", Kind: threadpanel.ChangeFileModified, OldText: "a\n", NewText: "bb\n", Added: 1, Deleted: 1},
				{Path: "pkg/beta.go", Kind: threadpanel.ChangeFileModified, OldText: "c\n", NewText: "d\n", Added: 1, Deleted: 1},
				{Path: "pkg/alpha_test.go", Kind: threadpanel.ChangeFileAdded, NewText: "t\n", Added: 1},
			},
		})
		h.SettleFrames(2)

		after := firstAccessByRole(t, h, ui.RoleTextField)
		if !after.Focused {
			t.Fatalf("ChangesPanel filter input lost focus on theme/data update (remounted)")
		}
		h.Type("ha")
		h.SettleFrames(2)
		if st.FilterQuery != "alpha" {
			t.Fatalf("ChangesState.FilterQuery = %q, want %q", st.FilterQuery, "alpha")
		}
		h.AssertClean()
	})
}

func TestV1FilesRevealActiveContracts(t *testing.T) {
	makeTree := func() []*filetree.FileNode {
		return []*filetree.FileNode{
			{
				ID:        "src",
				Path:      "src",
				Name:      "src",
				Directory: true,
				Loaded:    true,
				Children: []*filetree.FileNode{
					{ID: "src/app.go", Path: "src/app.go", Name: "app.go"},
				},
			},
		}
	}

	t.Run("ClosedTreeDoesNotReplayOnLaterOpen", func(t *testing.T) {
		var st threadpanel.FilesState
		prefs := threadpanel.FilesPrefs{TreeClosed: true}
		data := ui.NewSignal(&threadpanel.FilesData{
			Tree:      makeTree(),
			OpenFiles: []string{"src/app.go"},
			Document: &threadpanel.FileDocument{
				Path:     "src/app.go",
				Kind:     threadpanel.FileKindCode,
				Language: "go",
				Content:  "package src\n",
			},
		})
		h := testkit.New(t, func() {
			threadpanel.FilesPanel(&st, data, threadpanel.FilesOptions{
				Prefs: &prefs,
				Width: 720,
			})
		}, testkit.WithSize(760, 520), testkit.WithReduceMotion(true))
		h.SettleFrames(2)

		// Request reveal while the tree pane is closed. It must not leave a stale
		// pending reveal that steals selection/expansion when the tree opens later.
		st.RevealActive(true)
		h.SettleFrames(2)

		prefs.TreeClosed = false
		st.Refresh()
		h.SettleFrames(2)

		if len(st.Tree.Nodes) > 0 && st.Tree.Nodes[0].Expanded {
			t.Fatalf("RevealActive replayed after tree opened later; dir expanded=%v", st.Tree.Nodes[0].Expanded)
		}

		// Calling RevealActive while the tree is visible locates the active file cleanly.
		st.RevealActive(true)
		h.SettleFrames(2)
		if len(st.Tree.Nodes) == 0 || !st.Tree.Nodes[0].Expanded {
			t.Fatalf("RevealActive while visible did not expand parent dir")
		}
		h.AssertClean()
	})

	t.Run("UnmountedRevealDoesNotReplayOnNextMount", func(t *testing.T) {
		var st threadpanel.FilesState
		prefs := threadpanel.FilesPrefs{TreeClosed: false}
		data := ui.NewSignal(&threadpanel.FilesData{
			Tree:      makeTree(),
			OpenFiles: []string{"src/app.go"},
			Document: &threadpanel.FileDocument{
				Path:     "src/app.go",
				Kind:     threadpanel.FileKindCode,
				Language: "go",
				Content:  "package src\n",
			},
		})

		// Call RevealActive before the panel is mounted; it must not replay on mount.
		st.RevealActive(true)

		h := testkit.New(t, func() {
			threadpanel.FilesPanel(&st, data, threadpanel.FilesOptions{
				Prefs: &prefs,
				Width: 720,
			})
		}, testkit.WithSize(760, 520), testkit.WithReduceMotion(true))
		h.SettleFrames(2)

		if len(st.Tree.Nodes) > 0 && st.Tree.Nodes[0].Expanded {
			t.Fatalf("unmounted RevealActive replayed on mount; dir expanded=%v", st.Tree.Nodes[0].Expanded)
		}
		h.AssertClean()
	})
}

func TestV1ReactiveEmptyToNonEmpty(t *testing.T) {
	t.Run("PanelFeedbackBar", func(t *testing.T) {
		msg := ui.NewSignal("")
		dismissed := 0
		h := testkit.New(t, func() {
			threadpanel.PanelFeedbackBar(msg, threadpanel.PanelFeedbackBarOptions{
				DismissLabel: prop.Str("Dismiss bar"),
				OnDismiss:    func() { dismissed++ },
			})
		}, testkit.WithSize(360, 120), testkit.WithReduceMotion(true))
		h.SettleFrames(2)

		if hasAccessLabel(h, "Dismiss bar") {
			t.Fatalf("expected feedback bar hidden while message is empty")
		}

		msg.Set("Applied patch")
		h.SettleFrames(2)
		if !h.HasText("Applied patch") {
			t.Fatalf("expected feedback bar to display text after transitioning non-empty")
		}
		btn := h.MustFindAccess("Dismiss bar")
		h.ClickAt(testkit.AccessCenter(btn))
		h.SettleFrames(1)
		if dismissed != 1 {
			t.Fatalf("dismissed = %d, want 1", dismissed)
		}

		msg.Set("")
		h.SettleFrames(2)
		if hasAccessLabel(h, "Dismiss bar") {
			t.Fatalf("expected feedback bar hidden after returning to empty")
		}
		h.AssertClean()
	})

	t.Run("SessionEnvFooter", func(t *testing.T) {
		node := ui.NewSignal("")
		branch := ui.NewSignal("")
		hidden := 0
		h := testkit.New(t, func() {
			threadpanel.SessionEnvFooter(threadpanel.SessionEnvFooterOptions{
				Node:      node.Get,
				Branch:    branch.Get,
				HideLabel: prop.Str("Hide footer"),
				OnHide:    func() { hidden++ },
			})
		}, testkit.WithSize(420, 100), testkit.WithReduceMotion(true))
		h.SettleFrames(2)

		if hasAccessLabel(h, "Hide footer") {
			t.Fatalf("expected env footer hidden while all segments are empty")
		}

		node.Set("node-a")
		branch.Set("feat/v1")
		h.SettleFrames(2)
		if !h.HasText("node-a") || !h.HasText("feat/v1") {
			t.Fatalf("expected env footer segments after transitioning non-empty")
		}
		btn := h.MustFindAccess("Hide footer")
		h.ClickAt(testkit.AccessCenter(btn))
		h.SettleFrames(1)
		if hidden != 1 {
			t.Fatalf("hidden = %d, want 1", hidden)
		}
		h.AssertClean()
	})
}

func TestV1VersionTagFormatting(t *testing.T) {
	t.Run("OverviewDoesNotDoublePrefixVersion", func(t *testing.T) {
		var st threadpanel.OverviewState
		data := ui.NewSignal(&threadpanel.OverviewData{
			Artifacts: []threadpanel.Artifact{
				{ID: "a1", Title: "Design Doc", Kind: threadpanel.ArtifactKindDoc, Revisions: []threadpanel.ArtifactRevision{{ID: "v2", Content: "# v2"}}},
				{ID: "a2", Title: "Release Plan", Kind: threadpanel.ArtifactKindDoc, Revisions: []threadpanel.ArtifactRevision{{ID: "3", Content: "# 3"}}},
			},
		})
		h := testkit.New(t, func() {
			threadpanel.Overview(&st, data, threadpanel.OverviewOptions{})
		}, testkit.WithSize(460, 480), testkit.WithReduceMotion(true))
		h.SettleFrames(2)

		if h.HasText("vv2") {
			t.Fatalf("Overview double-prefixed version tag to 'vv2'")
		}
		if !h.HasText("v2") {
			t.Fatalf("Overview missing normalized 'v2' tag")
		}
		if !h.HasText("v3") {
			t.Fatalf("Overview missing 'v3' tag for numeric version '3'")
		}
		h.AssertClean()
	})

	t.Run("ArtifactViewFormatsActualRevisionID", func(t *testing.T) {
		var st threadpanel.ArtifactViewState
		revSig := ui.NewSignal(threadpanel.ArtifactRevision{
			ID:      "rev-2",
			Path:    "notes.md",
			Content: "# Revision 2",
		})
		art := ui.NewSignal(&threadpanel.Artifact{
			ID:    "a1",
			Title: "Notes",
			Kind:  threadpanel.ArtifactKindDoc,
			Revisions: []threadpanel.ArtifactRevision{
				{ID: "rev-1", Path: "notes.md", Content: "# Revision 1"},
				{ID: "rev-2", Path: "notes.md", Content: "# Revision 2"},
			},
		})
		h := testkit.New(t, func() {
			threadpanel.ArtifactView(&st, art, threadpanel.ArtifactViewOptions{
				Revision: revSig.Get,
			})
		}, testkit.WithSize(560, 400), testkit.WithReduceMotion(true))
		h.SettleFrames(2)

		joined := strings.Join(h.Texts(), " | ")
		if !strings.Contains(joined, "rev-2") {
			t.Fatalf("ArtifactView did not render actual revision ID 'rev-2'; texts=%q", joined)
		}
		if strings.Contains(joined, "v1") {
			t.Fatalf("ArtifactView unexpectedly rendered hardcoded 'v1'; texts=%q", joined)
		}
		h.AssertClean()
	})
}
