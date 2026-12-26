package threadpanel_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/threadpanel"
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

	t.Run("Overview", func(t *testing.T) {
		data := ui.NewSignal(&threadpanel.OverviewData{
			Collaborators: []threadpanel.OverviewCollaborator{
				{ID: "s1", Title: "Subsession 1", Tone: session.Running},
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

	t.Run("CollaborationPanel", func(t *testing.T) {
		data := ui.NewSignal(&threadpanel.CollaborationData{
			CurrentID: "cur",
			Members: []threadpanel.CollabMember{
				{ID: "cur", Title: "Current", Relation: session.CollabRelationCurrent},
				{ID: "c1", ParentID: "cur", Title: "Child 1", Relation: session.CollabRelationChildSession, Tone: session.Running},
			},
		})
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				var st threadpanel.CollaborationState
				return threadpanel.CollaborationPanel(&st, data, threadpanel.CollaborationOptions{})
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
			Relation: session.CollabRelationChildSession, Tone: session.Idle,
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
