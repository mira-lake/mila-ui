package threadpanel_test

import (
	"image"
	"image/color"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func solidTestBitmap(w, h int, c color.RGBA) *ui.Bitmap {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.SetRGBA(x, y, c)
		}
	}
	return ui.NewBitmap(img)
}

func TestChangesPanelCommitScopeOmitsAndBlocksRevert(t *testing.T) {
	var state threadpanel.ChangesState
	var reverted []string
	scopeData := func(scope threadpanel.ChangeScope) *threadpanel.ChangesData {
		return &threadpanel.ChangesData{
			Scope:        scope,
			AllowStaging: scope == threadpanel.ChangeScopeUncommitted,
			Files: []threadpanel.ChangeFile{
				{
					Path:     "internal/review/view.go",
					Revision: "rev-1",
					Added:    2,
					Deleted:  1,
					OldText:  "package review\nvar v = 1\n",
					NewText:  "package review\nvar v = 2\n",
				},
			},
		}
	}
	data := ui.NewSignal(scopeData(threadpanel.ChangeScopeCommit))
	tt := panelTester(t, func() {
		threadpanel.ChangesPanel(&state, data, threadpanel.ChangesOptions{
			Width: 720,
			OnRevertFile: func(path string) {
				reverted = append(reverted, path)
			},
		})
	}, 720, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	hdr, ok := tt.AccessByRole(ui.RoleButton, "internal/review/view.go")
	if !ok {
		t.Fatal("missing commit-scope file header")
	}
	tt.MoveTo(hdr.Bounds.Center())
	tt.Frame()
	menuBtn, ok := tt.AccessByRole(ui.RoleMenuButton, "File actions: internal/review/view.go")
	if !ok {
		t.Fatalf("missing file actions button in commit scope; access=%v", formatAccess(tt))
	}
	tt.ClickAt(menuBtn.Bounds.Center())
	tt.Frame()
	if _, ok := tt.Find("Revert file"); ok {
		t.Fatal("commit-scope file menu must not render Revert file")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()

	data.Set(scopeData(threadpanel.ChangeScopeUncommitted))
	tt.Frame()
	tt.Frame()
	hdr, ok = tt.AccessByRole(ui.RoleButton, "internal/review/view.go")
	if !ok {
		t.Fatal("missing uncommitted-scope file header")
	}
	tt.MoveTo(hdr.Bounds.Center())
	tt.Frame()
	menuBtn, ok = tt.AccessByRole(ui.RoleMenuButton, "File actions: internal/review/view.go")
	if !ok {
		t.Fatal("missing file actions button in uncommitted scope")
	}
	tt.ClickAt(menuBtn.Bounds.Center())
	tt.Frame()
	if err := tt.Click("Revert file"); err != nil {
		t.Fatalf("uncommitted-scope file menu missing Revert file: %v", err)
	}
	tt.Frame()
	if len(reverted) != 1 || reverted[0] != "internal/review/view.go" {
		t.Fatalf("uncommitted revert calls = %v, want [internal/review/view.go]", reverted)
	}
}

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
					Relation: threadpanel.CollabRelationSubagent,
					Tone:     session.Running,
					Summary:  "Hover details alpha",
				},
				{
					ID:       "c2",
					Title:    "Agent Beta",
					Relation: threadpanel.CollabRelationSubagent,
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

	t.Run("LeafPanelButton", func(t *testing.T) {
		var state threadpanel.ChangesState
		disabled := ui.NewSignal(false)
		data := ui.NewSignal(&threadpanel.ChangesData{
			Scope: threadpanel.ChangeScopeUncommitted,
			Files: []threadpanel.ChangeFile{
				{Path: "a.go", Revision: "1", OldText: "a\n", NewText: "b\n"},
				{Path: "b.go", Revision: "1", OldText: "c\n", NewText: "d\n"},
			},
		})
		tt := panelTester(t, func() {
			ui.Column().Style(s.Size(s.Fill)).Disabled(disabled).Children(func() {
				threadpanel.ChangesPanel(&state, data, threadpanel.ChangesOptions{Width: 680})
			})
		}, 680, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		btnA, ok := tt.AccessByRole(ui.RoleButton, "a.go")
		if !ok {
			t.Fatal("missing a.go header button")
		}
		btnB, ok := tt.AccessByRole(ui.RoleButton, "b.go")
		if !ok {
			t.Fatal("missing b.go header button")
		}

		tt.Press(btnA.Bounds.Center(), 0)
		disabled.Set(true)
		ui.Flush()
		disabled.Set(false)
		ui.Flush()
		tt.Release(btnA.Bounds.Center())
		tt.Frame()
		if state.IsExpanded("a.go") {
			t.Fatal("no-layout double-Flush disable leaked header toggle click")
		}

		tt.Press(btnA.Bounds.Center(), 0)
		tt.PressButton(btnB.Bounds.Center(), 1, 1)
		tt.Release(btnB.Bounds.Center())
		tt.ReleaseButton(btnB.Bounds.Center(), 1)
		tt.Frame()
		if state.IsExpanded("a.go") || state.IsExpanded("b.go") {
			t.Fatal("secondary hijack leaked header toggle click")
		}
	})
}

func TestFilesPanelCrossTabMiddleClickDoesNotCloseOtherTab(t *testing.T) {
	var state threadpanel.FilesState
	disabled := ui.NewSignal(false)
	var closed []string
	data := ui.NewSignal(&threadpanel.FilesData{
		OpenFiles: []string{"a.go", "b.go", "c.go"},
		Document:  &threadpanel.FileDocument{Path: "a.go", Revision: "1", Content: "package a\n"},
	})
	tt := panelTester(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Disabled(disabled).Children(func() {
			threadpanel.FilesPanel(&state, data, threadpanel.FilesOptions{
				Width: 720,
				Prefs: &threadpanel.FilesPrefs{TreeClosed: true},
				OnCloseFile: func(path string) {
					closed = append(closed, path)
				},
			})
		})
	}, 720, 400, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	tabA, ok := tt.AccessByRole(ui.RoleTab, "a.go")
	if !ok {
		t.Fatal("missing tab a.go")
	}
	tabB, ok := tt.AccessByRole(ui.RoleTab, "b.go")
	if !ok {
		t.Fatal("missing tab b.go")
	}

	// Middle-press on B, move to A, middle-release on A must NOT close A or B.
	tt.PressButton(tabB.Bounds.Center(), 2, 1)
	tt.MoveTo(tabA.Bounds.Center())
	tt.ReleaseButton(tabA.Bounds.Center(), 2)
	tt.Frame()
	if len(closed) != 0 {
		t.Fatalf("cross-tab middle release closed %v", closed)
	}

	// Middle-press on B, leave tab strip, re-enter B, release must NOT close B.
	tt.PressButton(tabB.Bounds.Center(), 2, 1)
	tt.MoveTo(ui.Point{X: 300, Y: 300})
	tt.MoveTo(tabB.Bounds.Center())
	tt.ReleaseButton(tabB.Bounds.Center(), 2)
	tt.Frame()
	if len(closed) != 0 {
		t.Fatalf("leave-and-return middle release closed %v", closed)
	}

	// Middle-press on B, disable mid-press, re-enable, release must NOT close B.
	tt.PressButton(tabB.Bounds.Center(), 2, 1)
	disabled.Set(true)
	tt.Frame()
	disabled.Set(false)
	tt.Frame()
	tt.ReleaseButton(tabB.Bounds.Center(), 2)
	tt.Frame()
	if len(closed) != 0 {
		t.Fatalf("disabled-mid-press middle release closed %v", closed)
	}

	// Same-tab middle-press and release closes B cleanly.
	tt.PressButton(tabB.Bounds.Center(), 2, 1)
	tt.ReleaseButton(tabB.Bounds.Center(), 2)
	tt.Frame()
	if len(closed) != 1 || closed[0] != "b.go" {
		t.Fatalf("same-tab middle click closed %v, want [b.go]", closed)
	}
}

func TestFilesPanelMiddleClickSameBatchAncestorDisableDoesNotCloseTab(t *testing.T) {
	var state threadpanel.FilesState
	disabled := ui.NewSignal(false)
	var closed []string
	var disableOnDown, disableOnUp bool
	var firedDown, firedUp bool

	data := ui.NewSignal(&threadpanel.FilesData{
		OpenFiles: []string{"a.go", "b.go"},
		Document:  &threadpanel.FileDocument{Path: "a.go", Revision: "1", Content: "package a\n"},
	})
	tt := panelTester(t, func() {
		outer := ui.Column().Style(s.Size(s.Fill)).Disabled(disabled)
		outer.ObserveInput(func(ev ui.InputEvent) {
			if ev.Button != 2 {
				return
			}
			switch ev.Kind {
			case ui.InputPointerDown:
				if disableOnDown {
					disableOnDown = false
					firedDown = true
					disabled.Set(true)
				}
			case ui.InputPointerUp:
				if disableOnUp {
					disableOnUp = false
					firedUp = true
					disabled.Set(true)
				}
			}
		})
		outer.Children(func() {
			threadpanel.FilesPanel(&state, data, threadpanel.FilesOptions{
				Width: 720,
				Prefs: &threadpanel.FilesPrefs{TreeClosed: true},
				OnCloseFile: func(path string) {
					closed = append(closed, path)
				},
			})
		})
	}, 720, 400, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	closeB, ok := tt.AccessByRole(ui.RoleButton, "Close: b.go")
	if !ok {
		t.Fatal("missing Close: b.go button")
	}

	// 1. Middle-press on the close icon, then an outer ObserveInput disables the
	// ancestor during the same InputPointerUp dispatch: tab must NOT close.
	tt.PressButton(closeB.Bounds.Center(), 2, 1)
	disableOnUp = true
	tt.ReleaseButton(closeB.Bounds.Center(), 2)
	tt.Frame()
	if !firedUp || !disabled.Peek() {
		t.Fatalf("outer ObserveInput did not disable ancestor on PointerUp: fired=%v disabled=%v", firedUp, disabled.Peek())
	}
	if len(closed) != 0 {
		t.Fatalf("same-batch PointerUp ancestor disable leaked middle-click close: %v", closed)
	}

	// 2. Outer ObserveInput disables the ancestor during InputPointerDown, then
	// ancestor re-enables before release: press must NOT have armed middle-close.
	disabled.Set(false)
	tt.Frame()
	disableOnDown = true
	tt.PressButton(closeB.Bounds.Center(), 2, 1)
	if !firedDown || !disabled.Peek() {
		t.Fatalf("outer ObserveInput did not disable ancestor on PointerDown: fired=%v disabled=%v", firedDown, disabled.Peek())
	}
	disabled.Set(false)
	tt.Frame()
	tt.ReleaseButton(closeB.Bounds.Center(), 2)
	tt.Frame()
	if len(closed) != 0 {
		t.Fatalf("same-batch PointerDown ancestor disable armed middle-click close: %v", closed)
	}

	// 3. Enabled middle-click on the close icon still closes b.go.
	tt.PressButton(closeB.Bounds.Center(), 2, 1)
	tt.ReleaseButton(closeB.Bounds.Center(), 2)
	tt.Frame()
	if len(closed) != 1 || closed[0] != "b.go" {
		t.Fatalf("enabled middle-click on close icon closed %v, want [b.go]", closed)
	}
}

func TestThreadPanelsLocaleSwitchPreservesRootIMEAndAdjacentFileViewDraft(t *testing.T) {
	var (
		fvState       threadpanel.FileViewState
		overviewState threadpanel.OverviewState
		changesState  threadpanel.ChangesState
		artState      threadpanel.ArtifactsState
		filesState    threadpanel.FilesState
		gitState      threadpanel.GitState
		collabState   threadpanel.CollaborationState
		rootEl        ui.Element
		fvRoot        ui.Element
	)

	now := time.Date(2026, 4, 15, 12, 0, 0, 0, time.UTC)
	fvDoc := ui.NewSignal(&threadpanel.FileDocument{Path: "draft.go", Revision: "1", Content: "base\n"})
	overviewData := ui.NewSignal(&threadpanel.OverviewData{
		Now:     now,
		Project: "atlas",
		Machine: "node-a",
		Collaborators: []threadpanel.OverviewCollaborator{
			{ID: "c1", Title: "Worker One", Relation: threadpanel.CollabRelationSubagent, Tone: session.Running},
		},
		Artifacts: []threadpanel.Artifact{
			{ID: "a1", Title: "Spec", Kind: threadpanel.ArtifactKindDoc, Revisions: []threadpanel.ArtifactRevision{{ID: "r1", Path: "spec.md", Content: "# Spec"}}},
		},
	})
	changesData := ui.NewSignal(&threadpanel.ChangesData{
		Scope: threadpanel.ChangeScopeUncommitted,
		Files: []threadpanel.ChangeFile{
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
	filesData := ui.NewSignal(&threadpanel.FilesData{
		RootPath:  "/ws",
		OpenFiles: []string{"readme.go"},
		Document:  &threadpanel.FileDocument{Path: "readme.go", Revision: "1", Content: "package r\n"},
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
			{ID: "cur", Title: "Current", Relation: threadpanel.CollabRelationCurrent},
			{ID: "sub", Title: "Subagent", ParentID: "cur", Relation: threadpanel.CollabRelationSubagent},
		},
	})

	tt := panelTester(t, func() {
		rootEl = ui.Row().Style(s.Size(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(260), s.Height(s.Fill)).Children(func() {
				fvRoot = threadpanel.FileView(&fvState, fvDoc, threadpanel.FileViewOptions{})
			})
			ui.Column().Style(s.Width(220), s.Height(s.Fill)).Children(func() {
				threadpanel.Overview(&overviewState, overviewData, threadpanel.OverviewOptions{})
			})
			ui.Column().Style(s.Width(220), s.Height(s.Fill)).Children(func() {
				threadpanel.ChangesPanel(&changesState, changesData, threadpanel.ChangesOptions{Width: 220})
			})
			ui.Column().Style(s.Width(220), s.Height(s.Fill)).Children(func() {
				threadpanel.ArtifactsPanel(&artState, artData, threadpanel.ArtifactsOptions{Width: 220})
			})
			ui.Column().Style(s.Width(220), s.Height(s.Fill)).Children(func() {
				threadpanel.FilesPanel(&filesState, filesData, threadpanel.FilesOptions{Width: 220, Prefs: &threadpanel.FilesPrefs{TreeClosed: true}})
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

func TestFilesAndFileViewCodeLocaleRemountDefersIMEAndRebindsWatchCode(t *testing.T) {
	for _, standalone := range []bool{false, true} {
		name := "FilesPanel"
		if standalone {
			name = "FileView"
		}
		t.Run(name, func(t *testing.T) {
			var (
				panelState threadpanel.FilesState
				viewState  threadpanel.FileViewState
				changes    []string
			)
			doc := &threadpanel.FileDocument{Path: "main.go", Revision: "1", Content: ""}
			prefs := &threadpanel.FilesPrefs{TreeClosed: true}
			onChange := func(_, content string) {
				changes = append(changes, content)
			}
			tt := panelTester(t, func() {
				if standalone {
					threadpanel.FileView(&viewState, ui.NewSignal(doc), threadpanel.FileViewOptions{
						Prefs:    prefs,
						OnChange: onChange,
					})
				} else {
					threadpanel.FilesPanel(&panelState, ui.NewSignal(&threadpanel.FilesData{Document: doc}), threadpanel.FilesOptions{
						Width:    700,
						Prefs:    prefs,
						OnChange: onChange,
					})
				}
			}, 700, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale("en")
			tt.Frame()
			tt.Frame()

			// Part A: switch locale while idle, then verify watchCode still observes composition & edits on the remounted editor.
			tt.SetLocale("zh-Hans")
			tt.Frame()
			tt.Frame()

			field, ok := tt.AccessByRole(ui.RoleTextField, "main.go")
			if !ok {
				t.Fatal("missing code editor after locale switch")
			}
			tt.ClickAt(field.Bounds.Center())
			tt.Compose("ni", 2)
			tt.Frame()
			if len(changes) != 0 {
				t.Fatalf("watchCode missed preedit after locale remount: changes=%q", changes)
			}

			// Part B: switch locale DURING active IME composition; remount must defer until composition ends.
			tt.SetLocale("en")
			tt.Frame()
			if len(changes) != 0 {
				t.Fatalf("locale switch during IME emitted premature change: %q", changes)
			}
			tt.Type("你")
			tt.Frame()
			if len(changes) != 1 || changes[0] != "你" {
				t.Fatalf("commit after deferred locale switch = %q, want [你]", changes)
			}

			// Subsequent composition after deferred locale remount must still be guarded.
			tt.Frame()
			field, ok = tt.AccessByRole(ui.RoleTextField, "main.go")
			if !ok {
				t.Fatal("missing code editor after deferred locale remount")
			}
			tt.ClickAt(field.Bounds.Center())
			tt.Compose("hao", 3)
			tt.Frame()
			if len(changes) != 1 {
				t.Fatalf("preedit after deferred remount leaked OnChange: %q", changes)
			}
			tt.Type("好")
			tt.Frame()
			if len(changes) != 2 || !strings.Contains(changes[1], "好") {
				t.Fatalf("commit after deferred remount = %q", changes)
			}
		})
	}
}

func TestFilesTabsRootPathSwitchCancelsInFlightCloseAndMiddleClick(t *testing.T) {
	var (
		state  threadpanel.FilesState
		closed []string
	)
	defer state.Reset()

	makeWorkspace := func(root, rev, body string) *threadpanel.FilesData {
		return &threadpanel.FilesData{
			RootPath:  root,
			OpenFiles: []string{"main.go", "util.go"},
			Document:  &threadpanel.FileDocument{Path: "main.go", Revision: rev, Content: body},
		}
	}
	dataSig := ui.NewSignal(makeWorkspace("/ws/a", "a1", "package a\n"))
	tt := panelTester(t, func() {
		threadpanel.FilesPanel(&state, dataSig, threadpanel.FilesOptions{
			Width: 700,
			Prefs: &threadpanel.FilesPrefs{TreeClosed: true},
			OnCloseFile: func(path string) {
				closed = append(closed, dataSig.Peek().RootPath+":"+path)
			},
		})
	}, 700, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	// 1. Left-press on Close button for main.go in workspace A, switch RootPath to B
	// (which also has main.go open), then release: B's main.go must NOT be closed.
	closeBtn, ok := tt.AccessByRole(ui.RoleButton, "Close: main.go")
	if !ok {
		t.Fatal("missing main.go close button in workspace A")
	}
	tt.Press(closeBtn.Bounds.Center(), 0)
	dataSig.Set(makeWorkspace("/ws/b", "b1", "package b\n"))
	tt.Frame()
	tt.Release(closeBtn.Bounds.Center())
	tt.Frame()
	if len(closed) != 0 {
		t.Fatalf("close press started on workspace A closed workspace B tab: %v", closed)
	}

	// Positive control: a fresh click on workspace B's close button still closes B's main.go.
	closeBtnB, ok := tt.AccessByRole(ui.RoleButton, "Close: main.go")
	if !ok {
		t.Fatal("missing main.go close button in workspace B")
	}
	tt.ClickAt(closeBtnB.Bounds.Center())
	tt.Frame()
	if len(closed) != 1 || closed[0] != "/ws/b:main.go" {
		t.Fatalf("fresh close click in workspace B = %v, want [/ws/b:main.go]", closed)
	}

	// 2. Middle-press on main.go tab in workspace A, switch RootPath to B, then release:
	// B's main.go must NOT be closed.
	closed = nil
	dataSig.Set(makeWorkspace("/ws/a", "a2", "package a\n"))
	tt.Frame()
	tt.Frame()

	tabA, ok := tt.AccessByRole(ui.RoleTab, "main.go")
	if !ok {
		t.Fatal("missing main.go tab in workspace A")
	}
	tt.PressButton(tabA.Bounds.Center(), 2, 0)
	dataSig.Set(makeWorkspace("/ws/b", "b2", "package b\n"))
	tt.Frame()
	tt.ReleaseButton(tabA.Bounds.Center(), 2)
	tt.Frame()
	if len(closed) != 0 {
		t.Fatalf("middle-click press started on workspace A closed workspace B tab: %v", closed)
	}

	// Positive control: a fresh middle-click on workspace B's tab still closes B's main.go.
	tabB, ok := tt.AccessByRole(ui.RoleTab, "main.go")
	if !ok {
		t.Fatal("missing main.go tab in workspace B")
	}
	tt.PressButton(tabB.Bounds.Center(), 2, 0)
	tt.ReleaseButton(tabB.Bounds.Center(), 2)
	tt.Frame()
	if len(closed) != 1 || closed[0] != "/ws/b:main.go" {
		t.Fatalf("fresh middle-click in workspace B = %v, want [/ws/b:main.go]", closed)
	}
}

func TestFilesTabOverflowPopoverUpdatesWidthWhileContinuouslyOverflowing(t *testing.T) {
	var state threadpanel.FilesState
	defer state.Reset()

	files := []string{
		"alpha_module.go",
		"beta_module.go",
		"gamma_module.go",
		"delta_module.go",
		"epsilon_module.go",
		"zeta_module.go",
		"eta_module.go",
		"theta_module.go",
	}
	dataSig := ui.NewSignal(&threadpanel.FilesData{
		RootPath:  "/ws/overflow",
		OpenFiles: files,
		Document:  &threadpanel.FileDocument{Path: files[0], Revision: "1", Content: "package p\n"},
	})

	tt := panelTester(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			threadpanel.FilesPanel(&state, dataSig, threadpanel.FilesOptions{
				Prefs: &threadpanel.FilesPrefs{TreeClosed: true},
			})
		})
	}, 240, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	openOverflowAndMeasureItem := func(label string) float32 {
		t.Helper()
		trigger, ok := tt.AccessByRole(ui.RoleButton, "All open files")
		if !ok {
			t.Fatalf("%s: missing overflow trigger button", label)
		}
		tt.ClickAt(trigger.Bounds.Center())
		tt.Frame()
		tt.Frame()
		item, ok := tt.AccessByRole(ui.RoleButton, files[0])
		if !ok {
			t.Fatalf("%s: missing overflow item %q", label, files[0])
		}
		w := item.Bounds.W
		tt.ClickAt(trigger.Bounds.Center())
		tt.Frame()
		tt.Frame()
		if _, stillOpen := tt.AccessByRole(ui.RoleButton, files[0]); stillOpen {
			t.Fatalf("%s: overflow popover did not close", label)
		}
		return w
	}

	wNarrow := openOverflowAndMeasureItem("narrow-240")

	// Resize to 400 DIP where the tab strip STILL overflows continuously.
	tt.Resize(400, 420)
	tt.Frame()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "All open files"); !ok {
		t.Fatal("expected overflow trigger to remain mounted at 400 DIP")
	}

	wWide := openOverflowAndMeasureItem("wide-400")
	// Expected popover width grows from min(300, max(200, 240-24)) = 216 DIP
	// to min(300, max(200, 400-24)) = 300 DIP (+84 DIP).
	if wWide-wNarrow < 70 {
		t.Fatalf("overflow popover retained stale width across resize: narrow item width=%.1f, wide item width=%.1f", wNarrow, wWide)
	}
}
