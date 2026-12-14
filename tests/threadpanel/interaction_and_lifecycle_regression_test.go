package threadpanel_test

import (
	"image"
	"image/color"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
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
					Tone:     status.SessionRunning,
					Summary:  "Hover details alpha",
				},
				{
					ID:       "c2",
					Title:    "Agent Beta",
					Relation: threadpanel.CollabRelationSubagent,
					Tone:     status.SessionIdle,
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
			{ID: "c1", Title: "Worker One", Relation: threadpanel.CollabRelationSubagent, Tone: status.SessionRunning},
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

func TestFileViewAndFilesPanelPreviewIdentityAndLightboxReset(t *testing.T) {
	img1 := solidTestBitmap(32, 32, color.RGBA{R: 220, G: 40, B: 40, A: 255})
	img2 := solidTestBitmap(32, 32, color.RGBA{R: 40, G: 40, B: 220, A: 255})

	t.Run("FileViewImageAndHTML", func(t *testing.T) {
		var state threadpanel.FileViewState
		rootSig := ui.NewSignal("/ws-a")
		docSig := ui.NewSignal(&threadpanel.FileDocument{
			Path:         "logo.png",
			Revision:     "r1",
			Image:        img1,
			ImageCaption: "cap-1",
		})
		var htmlRenders []string
		tt := panelTester(t, func() {
			threadpanel.FileView(&state, docSig, threadpanel.FileViewOptions{
				RootPath: rootSig.Get,
				RenderHTML: func(d threadpanel.FileDocument) {
					htmlRenders = append(htmlRenders, rootSig.Peek()+":"+d.Revision+":"+d.Content)
					ui.Text("html:" + d.Content)
				},
			})
		}, 600, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		openLightbox := func() {
			t.Helper()
			state.ImageViewer.Open(imageviewer.Item{
				Origin: imageviewer.Origin{Source: "threadpanel-file-view", Item: "logo.png"},
				Image:  docSig.Peek().Image,
				Title:  "logo.png",
			})
			tt.Frame()
			if !state.ImageViewer.IsOpen() {
				t.Fatal("expected lightbox open")
			}
		}

		// Same path & revision, new image source -> closes lightbox and updates preview.
		openLightbox()
		docSig.Set(&threadpanel.FileDocument{Path: "logo.png", Revision: "r1", Image: img2, ImageCaption: "cap-1"})
		tt.Frame()
		if state.ImageViewer.IsOpen() {
			t.Fatal("swapping image source did not close open lightbox")
		}

		// Cross-workspace root switch with identical path/rev/image -> closes lightbox.
		openLightbox()
		rootSig.Set("/ws-b")
		tt.Frame()
		if state.ImageViewer.IsOpen() {
			t.Fatal("root switch did not close open lightbox")
		}

		// Same path, new revision -> closes lightbox.
		openLightbox()
		docSig.Set(&threadpanel.FileDocument{Path: "logo.png", Revision: "r2", Image: img2, ImageCaption: "cap-1"})
		tt.Frame()
		if state.ImageViewer.IsOpen() {
			t.Fatal("revision bump did not close open lightbox")
		}

		// HTML preview swaps by revision, root, and immutable document source.
		docSig.Set(&threadpanel.FileDocument{Path: "index.html", Revision: "h1", Content: "v1"})
		tt.Frame()
		docSig.Set(&threadpanel.FileDocument{Path: "index.html", Revision: "h2", Content: "v2"})
		tt.Frame()
		rootSig.Set("/ws-c")
		tt.Frame()
		docSig.Set(&threadpanel.FileDocument{Path: "index.html", Revision: "h2", Content: "v3"})
		tt.Frame()
		if !tt.HasText("html:v3") || len(htmlRenders) < 4 {
			t.Fatalf("HTML preview missed updates: renders=%v hasV3=%v", htmlRenders, tt.HasText("html:v3"))
		}
	})

	t.Run("FilesPanelImageAndHTML", func(t *testing.T) {
		var state threadpanel.FilesState
		dataSig := ui.NewSignal(&threadpanel.FilesData{
			RootPath: "/ws-a",
			Document: &threadpanel.FileDocument{Path: "logo.png", Revision: "r1", Image: img1},
		})
		tt := panelTester(t, func() {
			threadpanel.FilesPanel(&state, dataSig, threadpanel.FilesOptions{
				Width: 640,
				Prefs: &threadpanel.FilesPrefs{TreeClosed: true},
			})
		}, 640, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		state.ImageViewer.Open(imageviewer.Item{
			Origin: imageviewer.Origin{Source: "threadpanel-files", Item: "logo.png"},
			Image:  img1,
			Title:  "logo.png",
		})
		tt.Frame()
		if !state.ImageViewer.IsOpen() {
			t.Fatal("expected FilesPanel lightbox open")
		}
		dataSig.Set(&threadpanel.FilesData{
			RootPath: "/ws-a",
			Document: &threadpanel.FileDocument{Path: "logo.png", Revision: "r1", Image: img2},
		})
		tt.Frame()
		if state.ImageViewer.IsOpen() {
			t.Fatal("FilesPanel image source swap did not close open lightbox")
		}

		// HTML RenderPreview swap with identical path & revision must render the new closure.
		dataSig.Set(&threadpanel.FilesData{
			RootPath: "/ws-a",
			Document: &threadpanel.FileDocument{
				Path:          "preview.html",
				Revision:      "h1",
				RenderPreview: func() { ui.Text("preview-v1") },
			},
		})
		tt.Frame()
		if !tt.HasText("preview-v1") {
			t.Fatal("missing initial HTML RenderPreview")
		}
		dataSig.Set(&threadpanel.FilesData{
			RootPath: "/ws-a",
			Document: &threadpanel.FileDocument{
				Path:          "preview.html",
				Revision:      "h1",
				RenderPreview: func() { ui.Text("preview-v2") },
			},
		})
		tt.Frame()
		if !tt.HasText("preview-v2") || tt.HasText("preview-v1") {
			t.Fatalf("FilesPanel HTML RenderPreview stayed stale: texts=%v", tt.Texts())
		}

		// Cross-root switch with identical path & revision must re-render.
		dataSig.Set(&threadpanel.FilesData{
			RootPath: "/ws-b",
			Document: &threadpanel.FileDocument{
				Path:          "preview.html",
				Revision:      "h1",
				RenderPreview: func() { ui.Text("preview-root-b") },
			},
		})
		tt.Frame()
		if !tt.HasText("preview-root-b") {
			t.Fatalf("FilesPanel cross-root HTML preview stayed stale: texts=%v", tt.Texts())
		}
	})
}

func TestFilesPanelRootSwitchPreservesViewerResizeTracking(t *testing.T) {
	var state threadpanel.FilesState
	data := ui.NewSignal(&threadpanel.FilesData{
		RootPath: "/repo-a",
		Document: &threadpanel.FileDocument{Path: "main.go", Revision: "1", Content: "package a\n"},
	})
	tt := panelTester(t, func() {
		threadpanel.FilesPanel(&state, data, threadpanel.FilesOptions{
			Prefs: &threadpanel.FilesPrefs{TreeClosed: true},
		})
	}, 720, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	// Switch root while panel stays mounted (bodyMode unchanged).
	data.Set(&threadpanel.FilesData{
		RootPath: "/repo-b",
		Document: &threadpanel.FileDocument{Path: "main.go", Revision: "1", Content: "package b\n"},
	})
	tt.Frame()
	tt.Frame()

	before, ok := tt.AccessByRole(ui.RoleTextField, "main.go")
	if !ok {
		t.Fatal("missing editor after root switch")
	}

	tt.Resize(720, 700)
	tt.Frame()
	tt.Frame()

	after, ok := tt.AccessByRole(ui.RoleTextField, "main.go")
	if !ok {
		t.Fatal("missing editor after resize")
	}
	if after.Bounds.H <= before.Bounds.H+150 {
		t.Fatalf("viewer resize tracking died after root switch: beforeH=%.1f afterH=%.1f", before.Bounds.H, after.Bounds.H)
	}
}

func TestFileViewExplicitSaveClearsDirtyAndRefreshKeepsFocus(t *testing.T) {
	var state threadpanel.FileViewState
	var saves []string
	docSig := ui.NewSignal(&threadpanel.FileDocument{
		Path:     "main.go",
		Revision: "r1",
		Content:  "package main\n",
	})
	tt := panelTester(t, func() {
		threadpanel.FileView(&state, docSig, threadpanel.FileViewOptions{
			OnSave: func(path, content string) {
				// Host intentionally does not echo a new snapshot immediately.
				saves = append(saves, path+":"+content)
			},
		})
	}, 640, 400, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	field, ok := tt.AccessByRole(ui.RoleTextField, "main.go")
	if !ok {
		t.Fatal("missing FileView code editor")
	}
	tt.ClickAt(field.Bounds.Center())
	tt.Type("// edit\n")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Save"); !ok {
		t.Fatal("expected Save button when code buffer is dirty")
	}
	if _, ok := tt.Find("Unsaved changes"); !ok {
		t.Fatal("expected dirty dot when code buffer is dirty")
	}

	// Explicit save via button must clear dirty dot and Save button without a new host snapshot.
	if err := tt.Click("Save"); err != nil {
		t.Fatalf("click Save: %v", err)
	}
	tt.Frame()
	if len(saves) != 1 {
		t.Fatalf("saves=%d, want 1", len(saves))
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Save"); ok {
		t.Fatal("Save button remained visible after explicit save")
	}
	if _, ok := tt.Find("Unsaved changes"); ok {
		t.Fatal("dirty dot remained visible after explicit save")
	}

	// Dirty draft + newer host revision + plain Refresh must keep editor focused.
	tt.ClickAt(field.Bounds.Center())
	tt.Type("// draft\n")
	tt.Frame()
	if !state.Code.Focused() {
		t.Fatal("expected editor focused before host revision update")
	}
	docSig.Set(&threadpanel.FileDocument{
		Path:     "main.go",
		Revision: "r2",
		Content:  "package remote\n",
	})
	tt.Frame()
	if !state.Code.Focused() {
		t.Fatal("host revision update blurred focused dirty editor")
	}
	state.Refresh()
	tt.Frame()
	if !state.Code.Focused() {
		t.Fatal("plain Refresh blurred focused dirty editor")
	}
	if !strings.Contains(state.Code.Buffer.String(), "// draft") {
		t.Fatalf("dirty draft was lost: %q", state.Code.Buffer.String())
	}
}

func TestFilesPanelRevealActiveInitiallyHiddenAndClosedLastDoc(t *testing.T) {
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

	t.Run("InitiallyHiddenPanel", func(t *testing.T) {
		var state threadpanel.FilesState
		hidden := ui.NewSignal(true)
		data := ui.NewSignal(&threadpanel.FilesData{
			Tree:      makeTree(),
			OpenFiles: []string{"src/app.go"},
			Document:  &threadpanel.FileDocument{Path: "src/app.go", Revision: "1", Content: "package src\n"},
		})
		tt := panelTester(t, func() {
			ui.Column().Style(s.Size(s.Fill)).Hidden(hidden).Children(func() {
				threadpanel.FilesPanel(&state, data, threadpanel.FilesOptions{
					Width: 720,
				})
			})
		}, 760, 500, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		// RevealActive while initially hidden (sawInView never true) must be ignored.
		state.RevealActive(true)
		tt.Frame()
		if len(state.Tree.Nodes) > 0 && state.Tree.Nodes[0].Expanded {
			t.Fatal("RevealActive bypassed hidden check when panel started hidden")
		}

		// Showing panel later must not replay stale reveal.
		hidden.Set(false)
		tt.Frame()
		tt.Frame()
		if len(state.Tree.Nodes) > 0 && state.Tree.Nodes[0].Expanded {
			t.Fatal("stale RevealActive replayed when initially-hidden panel became visible")
		}

		// RevealActive while actually visible expands the parent directory.
		state.RevealActive(true)
		tt.Frame()
		if len(state.Tree.Nodes) == 0 || !state.Tree.Nodes[0].Expanded {
			t.Fatal("RevealActive did not expand parent dir once panel became visible")
		}
	})

	t.Run("ClosedLastDocumentDoesNotFallbackToSelectedPath", func(t *testing.T) {
		var state threadpanel.FilesState
		data := ui.NewSignal(&threadpanel.FilesData{
			Tree:      makeTree(),
			OpenFiles: []string{"src/app.go"},
			Document:  &threadpanel.FileDocument{Path: "src/app.go", Revision: "1", Content: "package src\n"},
		})
		tt := panelTester(t, func() {
			threadpanel.FilesPanel(&state, data, threadpanel.FilesOptions{Width: 720})
		}, 760, 500, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		// Close the last document.
		data.Set(&threadpanel.FilesData{Tree: makeTree(), OpenFiles: nil, Document: nil})
		tt.Frame()
		tt.Frame()

		state.RevealActive(true)
		tt.Frame()
		if len(state.Tree.Nodes) > 0 && state.Tree.Nodes[0].Expanded {
			t.Fatal("RevealActive fell back to stale SelectedPath after closing last document")
		}
	})

	t.Run("LatestToggleStateBeforeFlush", func(t *testing.T) {
		var state threadpanel.FilesState
		prefs := threadpanel.FilesPrefs{TreeClosed: false}
		data := ui.NewSignal(&threadpanel.FilesData{
			Tree:      makeTree(),
			OpenFiles: []string{"src/app.go"},
			Document:  &threadpanel.FileDocument{Path: "src/app.go", Revision: "1", Content: "package src\n"},
		})
		tt := panelTester(t, func() {
			threadpanel.FilesPanel(&state, data, threadpanel.FilesOptions{
				Width: 720,
				Prefs: &prefs,
			})
		}, 760, 500, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		// Close tree in prefs and call RevealActive immediately before flush.
		prefs.TreeClosed = true
		state.RevealActive(true)
		tt.Frame()
		if len(state.Tree.Nodes) > 0 && state.Tree.Nodes[0].Expanded {
			t.Fatal("RevealActive ignored latest TreeClosed toggle before flush")
		}
	})
}

func TestThreadPanelsPreserveInputsScrollContainersAndIMEAcrossUpdates(t *testing.T) {
	t.Run("OverviewSearchInputs", func(t *testing.T) {
		var state threadpanel.OverviewState
		mode := ui.NewSignal(theme.AppearanceLight)
		makeData := func(extra string) *threadpanel.OverviewData {
			return &threadpanel.OverviewData{
				Collaborators: []threadpanel.OverviewCollaborator{
					{ID: "c1", Title: "Planner " + extra, Relation: threadpanel.CollabRelationSubagent, Tone: status.SessionRunning},
				},
				Artifacts: []threadpanel.Artifact{
					{ID: "a1", Title: "Design " + extra, Kind: threadpanel.ArtifactKindDoc},
				},
			}
		}
		data := ui.NewSignal(makeData("v1"))
		tt := panelTester(t, func() {
			theme.Adopt(mode)
			threadpanel.Overview(&state, data, threadpanel.OverviewOptions{})
		}, 420, 620, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		// Hover Collaboration card header to reveal search trigger, then open search input.
		collabHdr, ok := tt.Find("Collaboration")
		if !ok {
			t.Fatal("missing Collaboration header")
		}
		tt.MoveTo(collabHdr.Center())
		tt.Frame()
		if err := tt.Click("Search collaboration"); err != nil {
			t.Fatalf("open collaboration search: %v; access=%v", err, formatAccess(tt))
		}
		tt.Frame()
		searchField, ok := tt.AccessByRole(ui.RoleTextField, "Search collaboration")
		if !ok {
			t.Fatal("missing collaboration search field")
		}
		tt.ClickAt(searchField.Bounds.Center())
		tt.Compose("pla", 3)
		tt.Frame()
		clientBefore := tt.TextInputState().Client
		if clientBefore == nil {
			t.Fatal("missing active text input client on Overview search input")
		}

		// Trigger data, theme, and locale updates while composing.
		data.Set(makeData("v2"))
		tt.Frame()
		mode.Set(theme.AppearanceDark)
		tt.Frame()
		tt.SetLocale("zh-Hans")
		tt.Frame()

		if tt.TextInputState().Client != clientBefore {
			t.Fatal("Overview collaboration SearchInput remounted across data/theme/locale updates")
		}
		tt.Type("Planner")
		tt.Frame()
		if !strings.Contains(state.CollaborationQuery, "Planner") {
			t.Fatalf("Overview search IME commit lost: query=%q", state.CollaborationQuery)
		}
	})

	t.Run("ChangesScrollAndAnnotationIME", func(t *testing.T) {
		var state threadpanel.ChangesState
		mode := ui.NewSignal(theme.AppearanceLight)
		makeData := func(extraFile bool) *threadpanel.ChangesData {
			files := []threadpanel.ChangeFile{
				{
					Path:     "internal/core/engine.go",
					Revision: "rev-1",
					Added:    2,
					Deleted:  1,
					OldText:  "package core\n\nfunc Run() int {\n\treturn 1\n}\n",
					NewText:  "package core\n\nfunc Run() int {\n\treturn 2\n}\n",
					Language: "go",
				},
			}
			if extraFile {
				files = append(files, threadpanel.ChangeFile{
					Path:     "internal/core/extra.go",
					Revision: "rev-extra",
					Added:    1,
					OldText:  "package core\n",
					NewText:  "package core\nvar x = 1\n",
					Language: "go",
				})
			}
			return &threadpanel.ChangesData{
				Scope: threadpanel.ChangeScopeUncommitted,
				Files: files,
			}
		}
		var panelRoot ui.Element
		data := ui.NewSignal(makeData(false))
		state.SetExpanded("internal/core/engine.go", true)
		tt := panelTester(t, func() {
			theme.Adopt(mode)
			panelRoot = threadpanel.ChangesPanel(&state, data, threadpanel.ChangesOptions{
				Width:     860,
				OnAddNote: func(threadpanel.ChangeReviewNote) {},
			})
		}, 860, 620, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		// Open inline draft annotation input on line 4.
		var lineY, textX float32
		for _, a := range tt.AccessAll() {
			if a.Name == "\treturn 1" && a.Bounds.H > 0 {
				textX, lineY = a.Bounds.X, a.Bounds.Y+a.Bounds.H/2
				break
			}
		}
		if lineY == 0 {
			t.Fatal("missing diff line to open annotation")
		}
		tt.MoveTo(ui.Point{X: textX + 40, Y: lineY})
		tt.Frame()
		tt.ClickAt(ui.Point{X: max(float32(4), textX-12), Y: lineY})
		tt.Frame()
		if err := tt.Click("Add note"); err != nil {
			t.Fatalf("open annotation draft: %v", err)
		}
		tt.Frame()

		noteField, ok := tt.AccessByRole(ui.RoleTextField, "Add note")
		if !ok {
			t.Fatal("missing inline annotation input")
		}
		tt.ClickAt(noteField.Bounds.Center())
		tt.Compose("zhu", 3)
		tt.Frame()
		rootBefore := panelRoot
		clientBefore := tt.TextInputState().Client
		streamScrollBefore := state.Scroll
		if clientBefore == nil || streamScrollBefore == nil {
			t.Fatal("missing annotation client or stream scroll state")
		}

		// Trigger data and theme updates while composing: annotation TextArea & IME preedit survive.
		data.Set(makeData(true))
		tt.Frame()
		if tt.TextInputState().Client != clientBefore {
			t.Fatal("ChangesPanel annotation input remounted on data update")
		}
		mode.Set(theme.AppearanceDark)
		tt.Frame()
		if tt.TextInputState().Client != clientBefore {
			t.Fatal("ChangesPanel annotation input remounted on theme update")
		}
		tt.Type("批注")
		tt.Frame()
		afterCommit, ok := tt.AccessByRole(ui.RoleTextField, "Add note")
		if !ok || !strings.Contains(afterCommit.Value, "批注") {
			t.Fatalf("annotation IME commit lost across data/theme updates; ok=%v value=%q", ok, afterCommit.Value)
		}

		// Locale update preserves ChangesPanel root, scroll container, and draft text.
		tt.SetLocale("zh-Hans")
		tt.Frame()
		if panelRoot != rootBefore {
			t.Fatal("ChangesPanel root remounted on locale update")
		}
		if state.Scroll != streamScrollBefore {
			t.Fatal("ChangesPanel stream scroll state was replaced on locale update")
		}
		afterLocale, ok := tt.AccessByRole(ui.RoleTextField, "添加批注")
		if !ok || !strings.Contains(afterLocale.Value, "批注") {
			t.Fatalf("annotation draft text lost on locale update; ok=%v value=%q", ok, afterLocale.Value)
		}
	})

	t.Run("ArtifactsScrollStability", func(t *testing.T) {
		var state threadpanel.ArtifactsState
		mode := ui.NewSignal(theme.AppearanceLight)
		makeData := func(suffix string) *threadpanel.ArtifactsData {
			items := make([]threadpanel.Artifact, 0, 12)
			for i := range 12 {
				id := "art-" + string(rune('a'+i))
				items = append(items, threadpanel.Artifact{
					ID:    id,
					Title: "Artifact " + id + " " + suffix,
					Kind:  threadpanel.ArtifactKindDoc,
					Revisions: []threadpanel.ArtifactRevision{
						{ID: "r1", Path: id + ".md", Content: "# " + id + "\n\n" + strings.Repeat("body line\n", 20)},
					},
				})
			}
			return &threadpanel.ArtifactsData{Items: items}
		}
		data := ui.NewSignal(makeData("v1"))
		state.SelectedID = "art-a"
		tt := panelTester(t, func() {
			theme.Adopt(mode)
			threadpanel.ArtifactsPanel(&state, data, threadpanel.ArtifactsOptions{Width: 760})
		}, 760, 320, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		if state.ListScroll == nil || state.PreviewScroll == nil {
			t.Fatal("missing ArtifactsPanel scroll states")
		}
		listScrollBefore := state.ListScroll
		previewScrollBefore := state.PreviewScroll
		state.ListScroll.ScrollTo(0, 60)
		state.PreviewScroll.ScrollTo(0, 80)
		tt.Frame()

		data.Set(makeData("v2"))
		tt.Frame()
		mode.Set(theme.AppearanceDark)
		tt.Frame()
		tt.SetLocale("zh-Hans")
		tt.Frame()

		if state.ListScroll != listScrollBefore || state.PreviewScroll != previewScrollBefore {
			t.Fatal("ArtifactsPanel scroll states replaced across updates")
		}
		if ui.Untrack(state.ListScroll.Y) == 0 || ui.Untrack(state.PreviewScroll.Y) == 0 {
			t.Fatalf("ArtifactsPanel scroll offsets reset: listY=%.1f previewY=%.1f", ui.Untrack(state.ListScroll.Y), ui.Untrack(state.PreviewScroll.Y))
		}
	})
}

func TestFilesPanelImagePreviewRefreshesOnWidthOnlyResize(t *testing.T) {
	var state threadpanel.FilesState
	bmp := solidTestBitmap(800, 400, color.RGBA{R: 60, G: 140, B: 220, A: 255})
	data := ui.NewSignal(&threadpanel.FilesData{
		RootPath: "/ws",
		Document: &threadpanel.FileDocument{
			Path:  "banner.png",
			Kind:  threadpanel.FileKindImage,
			Image: bmp,
		},
	})
	tt := panelTester(t, func() {
		threadpanel.FilesPanel(&state, data, threadpanel.FilesOptions{
			Prefs: &threadpanel.FilesPrefs{TreeClosed: true},
		})
	}, 360, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	findThumb := func() ui.AccessInfo {
		t.Helper()
		for _, a := range tt.AccessAll() {
			if a.Role == ui.RoleButton && strings.Contains(a.Name, "banner.png") && a.Bounds.Y > 80 {
				return a
			}
		}
		t.Fatalf("missing image thumbnail button; access=%v", formatAccess(tt))
		return ui.AccessInfo{}
	}
	thumbBefore := findThumb()

	// Width-only resize (height unchanged at 520) must refresh the thumbnail frame width.
	tt.Resize(760, 520)
	tt.Frame()
	tt.Frame()

	thumbAfter := findThumb()
	if thumbAfter.Bounds.W <= thumbBefore.Bounds.W+100 {
		t.Fatalf("image thumbnail width did not refresh on width-only resize: before=%.1f after=%.1f", thumbBefore.Bounds.W, thumbAfter.Bounds.W)
	}
}

func TestArtifactViewRevisionLookupDeduplicated(t *testing.T) {
	var state threadpanel.ArtifactViewState
	revs := []threadpanel.ArtifactRevision{
		{ID: "r1", Path: "docs/v1.md", Content: "first body", Summary: "first summary", SizeLabel: "1 KB"},
		{ID: "r2", Path: "docs/v2.md", Content: "second body", Summary: "second summary", SizeLabel: "2 KB"},
		{ID: "r3", Path: "docs/v3.md", Content: "third body", Summary: "third summary", SizeLabel: "3 KB"},
	}
	revSig := ui.NewSignal(revs[0])
	revReads := 0
	art := ui.NewSignal(&threadpanel.Artifact{
		ID:        "spec",
		Title:     "Architecture Spec",
		Kind:      threadpanel.ArtifactKindPage,
		Revisions: revs,
	})
	_ = icons.FileText()
	tt := panelTester(t, func() {
		threadpanel.ArtifactView(&state, art, threadpanel.ArtifactViewOptions{
			Revision: func() threadpanel.ArtifactRevision {
				revReads++
				return revSig.Get()
			},
		})
	}, 640, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	revReads = 0
	revSig.Set(revs[1])
	tt.Frame()
	if revReads != 1 {
		t.Fatalf("o.Revision read %d times on revision switch, want 1", revReads)
	}
	if !tt.HasText("docs/v2.md") || !tt.HasText("second summary") || !tt.HasText("2 KB") {
		t.Fatalf("ArtifactView fields did not update to r2: texts=%v", tt.Texts())
	}
}
