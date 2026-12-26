package threadpanel_test

import (
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/changespanel"
	"github.com/mira-lake/mila-ui/x/filepanel"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func TestGitPanelActionHoldSwapBlocksDispatch(t *testing.T) {
	var state threadpanel.GitState
	var actions []string
	makeData := func(primaryID, primaryLabel, secID, secLabel string) *threadpanel.GitData {
		return &threadpanel.GitData{
			Branch:          "feat/work",
			BaseBranch:      "main",
			PrimaryAction:   threadpanel.GitPrimaryAction{ID: primaryID, Label: primaryLabel},
			SecondaryAction: &threadpanel.GitPrimaryAction{ID: secID, Label: secLabel},
		}
	}
	data := ui.NewSignal(makeData("commit", "Commit", "push", "Push"))
	tt := panelTester(t, func() {
		threadpanel.GitPanel(&state, data, threadpanel.GitOptions{
			OnPrimaryAction: func(id, _ string) {
				actions = append(actions, id)
			},
			OnSecondaryAction: func(id string) {
				actions = append(actions, id)
			},
		})
	}, 420, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	// Primary mouse hold: A -> B must block dispatch on release.
	btn, ok := tt.AccessByRole(ui.RoleButton, "Commit")
	if !ok {
		t.Fatal("missing primary button")
	}
	center := btn.Bounds.Center()
	tt.Press(center, 0)
	data.Set(makeData("pull", "Pull", "push", "Push"))
	ui.Flush()
	tt.Release(center)
	tt.Frame()
	if len(actions) != 0 {
		t.Fatalf("primary A->B mouse swap fired %v", actions)
	}

	// Primary mouse hold: A -> B -> A must block dispatch on release.
	data.Set(makeData("commit", "Commit", "push", "Push"))
	tt.Frame()
	btn, _ = tt.AccessByRole(ui.RoleButton, "Commit")
	center = btn.Bounds.Center()
	tt.Press(center, 0)
	data.Set(makeData("pull", "Pull", "push", "Push"))
	ui.Flush()
	data.Set(makeData("commit", "Commit", "push", "Push"))
	ui.Flush()
	tt.Release(center)
	tt.Frame()
	if len(actions) != 0 {
		t.Fatalf("primary A->B->A mouse swap fired %v", actions)
	}

	// Primary Space hold: A -> B -> A must block dispatch on key-up.
	if err := tt.Focus("Commit"); err != nil {
		t.Fatalf("focus primary: %v", err)
	}
	tt.KeyPress(0, ui.KeySpace)
	data.Set(makeData("pull", "Pull", "push", "Push"))
	ui.Flush()
	data.Set(makeData("commit", "Commit", "push", "Push"))
	ui.Flush()
	tt.KeyRelease(0, ui.KeySpace)
	tt.Frame()
	if len(actions) != 0 {
		t.Fatalf("primary A->B->A Space swap fired %v", actions)
	}

	// Secondary mouse hold: A -> B -> A must block dispatch on release.
	sec, ok := tt.AccessByRole(ui.RoleButton, "Push")
	if !ok {
		t.Fatal("missing secondary button")
	}
	secCenter := sec.Bounds.Center()
	tt.Press(secCenter, 0)
	data.Set(makeData("commit", "Commit", "sync", "Sync"))
	ui.Flush()
	data.Set(makeData("commit", "Commit", "push", "Push"))
	ui.Flush()
	tt.Release(secCenter)
	tt.Frame()
	if len(actions) != 0 {
		t.Fatalf("secondary A->B->A mouse swap fired %v", actions)
	}

	// Secondary Space hold: A -> B must block dispatch on key-up.
	if err := tt.Focus("Push"); err != nil {
		t.Fatalf("focus secondary: %v", err)
	}
	tt.KeyPress(0, ui.KeySpace)
	data.Set(makeData("commit", "Commit", "sync", "Sync"))
	ui.Flush()
	tt.KeyRelease(0, ui.KeySpace)
	tt.Frame()
	if len(actions) != 0 {
		t.Fatalf("secondary A->B Space swap fired %v", actions)
	}

	// Unswapped click still fires cleanly.
	data.Set(makeData("commit", "Commit", "push", "Push"))
	tt.Frame()
	if err := tt.Click("Commit"); err != nil {
		t.Fatalf("clean primary click failed: %v", err)
	}
	if err := tt.Click("Push"); err != nil {
		t.Fatalf("clean secondary click failed: %v", err)
	}
	if len(actions) != 2 || actions[0] != "commit" || actions[1] != "push" {
		t.Fatalf("clean actions = %v, want [commit push]", actions)
	}
}

func TestPanelGuardedClicksNoLayoutDoubleFlushAndSecondaryHijack(t *testing.T) {
	t.Run("OverviewRowWithHoverCard", func(t *testing.T) {
		var state threadpanel.OverviewState
		disabled := ui.NewSignal(false)
		var opened []string
		data := ui.NewSignal(&threadpanel.OverviewData{
			Collaborators: []threadpanel.OverviewCollaborator{
				{
					ID:       "c1",
					Title:    "Agent Alpha",
					Relation: session.CollabRelationSubagent,
					Tone:     session.Running,
					Summary:  "Hover details alpha",
				},
				{
					ID:       "c2",
					Title:    "Agent Beta",
					Relation: session.CollabRelationSubagent,
					Tone:     session.Idle,
					Summary:  "Hover details beta",
				},
			},
		})
		tt := panelTester(t, func() {
			ui.Column().Style(s.Size(s.Fill)).Disabled(disabled).Children(func() {
				threadpanel.Overview(&state, data, threadpanel.OverviewOptions{
					OnOpenSession: func(id string) {
						opened = append(opened, id)
					},
				})
			})
		}, 420, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		rowA, ok := tt.AccessByRole(ui.RoleTreeItem, "Agent Alpha")
		if !ok {
			t.Fatal("missing Agent Alpha row")
		}
		rowB, ok := tt.AccessByRole(ui.RoleTreeItem, "Agent Beta")
		if !ok {
			t.Fatal("missing Agent Beta row")
		}

		// HoverCard ObserveInput must stay intact.
		tt.MoveTo(rowA.Bounds.Center())
		tt.Advance(900 * time.Millisecond)
		if !tt.HasText("Hover details alpha") {
			t.Fatal("HoverCard did not open on Overview collaborator row")
		}

		// No-layout double-Flush disable/re-enable must veto held press.
		pA := ui.Point{X: rowA.Bounds.X + 40, Y: rowA.Bounds.Center().Y}
		tt.Press(pA, 0)
		disabled.Set(true)
		ui.Flush()
		disabled.Set(false)
		ui.Flush()
		tt.Release(pA)
		tt.Frame()
		if len(opened) != 0 {
			t.Fatalf("no-layout double-Flush disable leaked row click: %v", opened)
		}

		// Cross-button secondary hijack must veto release on row B.
		pB := ui.Point{X: rowB.Bounds.X + 40, Y: rowB.Bounds.Center().Y}
		tt.Press(pA, 0)
		tt.PressButton(pB, 1, 1)
		tt.Release(pB)
		tt.ReleaseButton(pB, 1)
		tt.Frame()
		if len(opened) != 0 {
			t.Fatalf("secondary hijack leaked row click: %v", opened)
		}

		// Clean click on row A still fires.
		tt.ClickAt(pA)
		tt.Frame()
		if len(opened) != 1 || opened[0] != "c1" {
			t.Fatalf("clean row click opened=%v, want [c1]", opened)
		}
	})

	t.Run("BusyGitButton", func(t *testing.T) {
		var state threadpanel.GitState
		disabled := ui.NewSignal(false)
		var actions []string
		var generated int
		data := ui.NewSignal(&threadpanel.GitData{
			Branch:        "main",
			ShowCommitBox: true,
			PrimaryAction: threadpanel.GitPrimaryAction{ID: "commit", Label: "Commit"},
		})
		state.CommitMessage = "ready"
		tt := panelTester(t, func() {
			ui.Column().Style(s.Size(s.Fill)).Disabled(disabled).Children(func() {
				threadpanel.GitPanel(&state, data, threadpanel.GitOptions{
					OnGenerateCommitMessage: func() { generated++ },
					OnPrimaryAction:         func(id, _ string) { actions = append(actions, id) },
				})
			})
		}, 420, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		genBtn, ok := tt.AccessByRole(ui.RoleButton, "AI Generate")
		if !ok {
			t.Fatal("missing AI Generate button")
		}
		commitBtn, ok := tt.AccessByRole(ui.RoleButton, "Commit")
		if !ok {
			t.Fatal("missing Commit button")
		}

		// No-layout double-Flush disable/re-enable must veto Commit.
		tt.Press(commitBtn.Bounds.Center(), 0)
		disabled.Set(true)
		ui.Flush()
		disabled.Set(false)
		ui.Flush()
		tt.Release(commitBtn.Bounds.Center())
		tt.Frame()
		if len(actions) != 0 {
			t.Fatalf("no-layout double-Flush leaked Busy button click: %v", actions)
		}

		// Cross-button secondary hijack from AI Generate onto Commit must veto.
		tt.Press(genBtn.Bounds.Center(), 0)
		tt.PressButton(commitBtn.Bounds.Center(), 1, 1)
		tt.Release(commitBtn.Bounds.Center())
		tt.ReleaseButton(commitBtn.Bounds.Center(), 1)
		tt.Frame()
		if len(actions) != 0 || generated != 0 {
			t.Fatalf("secondary hijack leaked click: actions=%v generated=%d", actions, generated)
		}
	})
}

func TestThreadPanelsLocaleSwitchPreservesRootIMEAndAdjacentFileViewDraft(t *testing.T) {
	var (
		fvState       filepanel.ViewState
		overviewState threadpanel.OverviewState
		changesState  changespanel.State
		artState      threadpanel.ArtifactsState
		filesState    filepanel.State
		gitState      threadpanel.GitState
		collabState   threadpanel.CollaborationState
		rootEl        ui.Element
		fvRoot        ui.Element
	)

	now := time.Date(2026, 4, 15, 12, 0, 0, 0, time.UTC)
	fvDoc := ui.NewSignal(&filepanel.Document{Path: "draft.go", Revision: "1", Content: "base\n"})
	overviewData := ui.NewSignal(&threadpanel.OverviewData{
		Now:     now,
		Project: "atlas",
		Machine: "node-a",
		Collaborators: []threadpanel.OverviewCollaborator{
			{ID: "c1", Title: "Worker One", Relation: session.CollabRelationSubagent, Tone: session.Running},
		},
		Artifacts: []threadpanel.Artifact{
			{ID: "a1", Title: "Spec", Kind: threadpanel.ArtifactKindDoc, Revisions: []threadpanel.ArtifactRevision{{ID: "r1", Path: "spec.md", Content: "# Spec"}}},
		},
	})
	changesData := ui.NewSignal(&changespanel.Data{
		Scope: changespanel.ScopeUncommitted,
		Files: []changespanel.File{
			{Path: "app.go", Revision: "1", Added: 2, Deleted: 1, OldText: "old\n", NewText: "new\n"},
		},
	})
	changesState.SetExpanded("app.go", true)
	artData := ui.NewSignal(&threadpanel.ArtifactsData{
		Now: now,
		Items: []threadpanel.Artifact{
			{ID: "a1", Title: "Spec", Kind: threadpanel.ArtifactKindDoc, Revisions: []threadpanel.ArtifactRevision{{ID: "r1", Path: "spec.md", Content: "# Spec", UpdatedAt: now}}},
		},
	})
	filesData := ui.NewSignal(&filepanel.Data{
		RootPath:  "/ws",
		OpenFiles: []string{"readme.go"},
		Document:  &filepanel.Document{Path: "readme.go", Revision: "1", Content: "package r\n"},
	})
	gitData := ui.NewSignal(&threadpanel.GitData{
		Now:           now,
		Branch:        "feat/x",
		BaseBranch:    "main",
		ChangedCount:  1,
		PrimaryAction: threadpanel.GitPrimaryAction{ID: "commit", Label: "Commit"},
	})
	collabData := ui.NewSignal(&threadpanel.CollaborationData{
		Now:       now,
		CurrentID: "cur",
		Members: []threadpanel.CollabMember{
			{ID: "cur", Title: "Current", Relation: session.CollabRelationCurrent},
			{ID: "sub", Title: "Subagent", ParentID: "cur", Relation: session.CollabRelationSubagent},
		},
	})

	tt := panelTester(t, func() {
		rootEl = ui.Row().Style(s.Size(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(260), s.Height(s.Fill)).Children(func() {
				fvRoot = filepanel.View(&fvState, fvDoc, filepanel.ViewOptions{})
			})
			ui.Column().Style(s.Width(220), s.Height(s.Fill)).Children(func() {
				threadpanel.Overview(&overviewState, overviewData, threadpanel.OverviewOptions{})
			})
			ui.Column().Style(s.Width(220), s.Height(s.Fill)).Children(func() {
				changespanel.Panel(&changesState, changesData, changespanel.Options{Width: 220})
			})
			ui.Column().Style(s.Width(220), s.Height(s.Fill)).Children(func() {
				threadpanel.ArtifactsPanel(&artState, artData, threadpanel.ArtifactsOptions{Width: 220})
			})
			ui.Column().Style(s.Width(220), s.Height(s.Fill)).Children(func() {
				filepanel.Panel(&filesState, filesData, filepanel.Options{Width: 220, Prefs: &filepanel.Prefs{TreeClosed: true}})
			})
			ui.Column().Style(s.Width(220), s.Height(s.Fill)).Children(func() {
				threadpanel.GitPanel(&gitState, gitData, threadpanel.GitOptions{OnOpenChanges: func() {}})
			})
			ui.Column().Style(s.Width(220), s.Height(s.Fill)).Children(func() {
				threadpanel.CollaborationPanel(&collabState, collabData, threadpanel.CollaborationOptions{})
			})
		})
	}, 1600, 600, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	// Type a dirty draft and start active IME preedit in the adjacent FileView.
	field, ok := tt.AccessByRole(ui.RoleTextField, "draft.go")
	if !ok {
		t.Fatal("missing adjacent FileView editor")
	}
	tt.ClickAt(field.Bounds.Center())
	tt.Type("dirty-")
	tt.Compose("pin", 3)
	tt.Frame()

	origRoot := rootEl
	origFVRoot := fvRoot
	origBuf := fvState.Code.Buffer
	if origBuf == nil || !strings.Contains(origBuf.String(), "dirty-") {
		t.Fatalf("missing initial FileView draft: %v", origBuf)
	}

	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	if rootEl != origRoot || fvRoot != origFVRoot {
		t.Fatalf("locale switch rebuilt root window (sameRoot=%v sameFVRoot=%v)", rootEl == origRoot, fvRoot == origFVRoot)
	}
	if fvState.Code.Buffer != origBuf || !strings.Contains(origBuf.String(), "dirty-") || !origBuf.CanUndo() {
		t.Fatalf("locale switch wiped adjacent FileView draft (sameBuf=%v text=%q canUndo=%v)", fvState.Code.Buffer == origBuf, origBuf.String(), origBuf.CanUndo())
	}
	if !fvState.Code.Focused() {
		t.Fatal("locale switch lost focus on active IME composition in adjacent FileView")
	}
	// Commit active IME preedit after locale switch to verify composition survived intact.
	tt.Type("拼")
	tt.Frame()
	if !strings.Contains(origBuf.String(), "dirty-拼") {
		t.Fatalf("IME commit after locale switch failed: buffer=%q", origBuf.String())
	}
}
