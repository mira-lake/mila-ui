package threadpanel_test

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
)

func TestThreadPanelEmptyIDIsolationAndNonFiniteDimensions(t *testing.T) {
	nan := float32(math.NaN())
	posInf := float32(math.Inf(1))

	// Empty-ID artifacts must never share SelectedVersions[""] state.
	artState := &threadpanel.ArtifactsState{
		SelectedVersions: map[string]string{"": "1"},
	}
	anonArt := threadpanel.Artifact{
		ID:    "",
		Title: "Anonymous Deliverable",
		Kind:  threadpanel.ArtifactKindDoc,
		Revisions: []threadpanel.ArtifactRevision{
			{ID: "1", Content: "v1"},
			{ID: "2", Content: "v2"},
		},
	}
	rev, isLatest := artState.ActiveRevision(anonArt)
	if rev.ID != "2" || !isLatest {
		t.Fatalf("empty-ID artifact must fall back to latest revision, got (%q, %v)", rev.ID, isLatest)
	}

	// Non-finite widths on FilesPanel and ChangesPanel degrade safely without NaN layout.
	var filesState threadpanel.FilesState
	defer filesState.Close()
	filesPrefs := threadpanel.FilesPrefs{TreeWidth: nan}
	filesData := threadpanel.FilesData{
		RootPath:  "/workspace/app",
		OpenFiles: []string{"main.go"},
		Document: &threadpanel.FileDocument{
			Path:     "main.go",
			Revision: "r1",
			Content:  "package main\n",
		},
	}
	ftt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.FilesPanel(&filesState, filesData, threadpanel.FilesOptions{
			Prefs:        &filesPrefs,
			Width:        nan,
			ReduceMotion: true,
		})
	}, 720, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	ftt.SetLocale("en")
	ftt.Frame()
	if !ftt.HasText("main.go") {
		t.Fatalf("FilesPanel failed to render with NaN prefs/width, texts=%v", ftt.Texts())
	}

	var changesState threadpanel.ChangesState
	changesPrefs := threadpanel.ChangesPrefs{IndexWidth: posInf}
	changesData := threadpanel.ChangesData{
		Scope: threadpanel.ChangeScopeUncommitted,
		Files: []threadpanel.ChangeFile{
			{Path: "pkg/a.go", Revision: "r1", Added: 2, Deleted: 1, OldText: "a\n", NewText: "b\n"},
		},
	}
	ctt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}))
		threadpanel.ChangesPanel(&changesState, changesData, threadpanel.ChangesOptions{
			Prefs:        &changesPrefs,
			Width:        720,
			ReduceMotion: true,
		})
	}, 720, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	ctt.SetLocale("en")
	ctt.Frame()
	if !ctt.HasText("a.go") {
		t.Fatalf("ChangesPanel failed to render with +Inf IndexWidth, texts=%v", ctt.Texts())
	}

	// CollaborationPanel FitViewport with mixed anonymous and duplicate IDs stays stable.
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	var collabState threadpanel.CollaborationState
	defer collabState.Close()
	collabData := threadpanel.CollaborationData{
		CurrentID: "cur",
		Now:       now,
		Members: []threadpanel.CollabMember{
			{ID: "cur", Title: "Focal", Relation: threadpanel.CollabRelationCurrent, Tone: status.SessionRunning},
			{ID: "", ParentID: "cur", Title: "Anon One", Relation: threadpanel.CollabRelationChildSession, Tone: status.SessionRunning},
			{ID: "w1", ParentID: "cur", Title: "Worker One", Relation: threadpanel.CollabRelationChildSession, Tone: status.SessionRunning},
			{ID: "w1", ParentID: "cur", Title: "Worker One Duplicate", Relation: threadpanel.CollabRelationChildSession, Tone: status.SessionError},
		},
	}
	colTT := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
		threadpanel.CollaborationPanel(&collabState, collabData, threadpanel.CollaborationOptions{
			FitViewport:  true,
			ReduceMotion: true,
		})
	}, 360, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	colTT.SetLocale("en")
	colTT.Frame()
	if !colTT.HasText("Worker One") || colTT.HasText("Worker One Duplicate") {
		t.Fatalf("unexpected CollaborationPanel duplicate handling, texts=%v", colTT.Texts())
	}
}

func TestFilesPanelRefServerAndSessionChangesInvalidateTreeSignature(t *testing.T) {
	for _, tc := range []struct {
		name      string
		mutateRef func(*filetree.FileRef)
		wantSrv   string
		wantSess  string
	}{
		{
			name:      "ServerOnly",
			mutateRef: func(r *filetree.FileRef) { r.Server = "srv-b" },
			wantSrv:   "srv-b",
			wantSess:  "sess-a",
		},
		{
			name:      "SessionOnly",
			mutateRef: func(r *filetree.FileRef) { r.Session = "sess-b" },
			wantSrv:   "srv-a",
			wantSess:  "sess-b",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state threadpanel.FilesState
			defer state.Close()

			baseRef := filetree.FileRef{
				Source:  "src-1",
				Server:  "srv-a",
				Session: "sess-a",
				Root:    "/workspace/app",
				Window:  "win-1",
				Path:    "mod",
			}
			data := threadpanel.FilesData{
				RootPath: "/workspace/app",
				Tree: []*filetree.FileNode{
					{
						ID:        "dir-mod",
						Name:      "mod",
						Path:      "mod",
						Directory: true,
						Loaded:    false,
						Ref:       baseRef,
					},
				},
			}
			var reads []filetree.FileTreeRead
			tt := panelTester(t, func() {
				theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
				threadpanel.FilesPanel(&state, threadpanel.FilesData{}, threadpanel.FilesOptions{Snapshot: func() (threadpanel.FilesData, threadpanel.FilesOptions) {
					return data, threadpanel.FilesOptions{
						Width:        760,
						ReduceMotion: true,
						OnReadDir:    func(read filetree.FileTreeRead) { reads = append(reads, read) },
					}
				}})
			}, 760, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale("en")
			tt.Frame()

			nextRef := baseRef
			tc.mutateRef(&nextRef)
			data.Tree = []*filetree.FileNode{
				{
					ID:        "dir-mod",
					Name:      "mod",
					Path:      "mod",
					Directory: true,
					Loaded:    false,
					Ref:       nextRef,
				},
			}
			state.Refresh()
			tt.Frame()

			if len(state.Tree.Nodes) != 1 {
				t.Fatalf("len(Tree.Nodes) = %d, want 1", len(state.Tree.Nodes))
			}
			if got := state.Tree.Nodes[0].Ref; got.Server != tc.wantSrv || got.Session != tc.wantSess {
				t.Fatalf("projected node Ref = %+v, want Server=%q Session=%q", got, tc.wantSrv, tc.wantSess)
			}
			if err := tt.Click("mod"); err != nil {
				t.Fatalf("click mod: %v", err)
			}
			tt.Frame()
			if len(reads) != 1 || reads[0].Item.Ref.Server != tc.wantSrv || reads[0].Item.Ref.Session != tc.wantSess {
				t.Fatalf("OnReadDir Ref = %+v, want Server=%q Session=%q", reads, tc.wantSrv, tc.wantSess)
			}
		})
	}
}

func TestOverviewAnonymousArtifactsDoNotSharePersistentState(t *testing.T) {
	var state threadpanel.OverviewState
	data := threadpanel.OverviewData{
		Artifacts: []threadpanel.Artifact{
			{
				ID:    "",
				Title: "Anon Spec A",
				Kind:  threadpanel.ArtifactKindDoc,
				Revisions: []threadpanel.ArtifactRevision{
					{ID: "1", Content: "a1"},
					{ID: "2", Content: "a2"},
				},
			},
			{
				ID:    "",
				Title: "Anon Spec B",
				Kind:  threadpanel.ArtifactKindDoc,
				Revisions: []threadpanel.ArtifactRevision{
					{ID: "4", Content: "b4"},
					{ID: "5", Content: "b5"},
				},
			},
		},
	}
	openArt := true
	state.Open = map[string]*bool{"artifacts": &openArt}

	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
		threadpanel.Overview(&state, data, threadpanel.OverviewOptions{
			ReduceMotion: true,
		})
	}, 420, 560, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	if !tt.HasText("Anon Spec A") || !tt.HasText("Anon Spec B") || !tt.HasText("v2") || !tt.HasText("v5") {
		t.Fatalf("expected both anonymous artifacts with distinct versions, texts=%v", tt.Texts())
	}
	if _, leaked := state.ArtifactVersions[""]; leaked {
		t.Fatalf("anonymous artifact wrote empty key into ArtifactVersions: %+v", state.ArtifactVersions)
	}
}
