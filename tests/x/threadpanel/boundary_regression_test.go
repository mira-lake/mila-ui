package threadpanel_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func TestThreadPanelEmptyIDIsolationAndNonFiniteDimensions(t *testing.T) {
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

	// CollaborationPanel FitViewport with mixed anonymous and duplicate IDs stays stable.
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	var collabState threadpanel.CollaborationState
	defer collabState.Reset()
	collabData := threadpanel.CollaborationData{
		CurrentID: "cur",
		Now:       now,
		Members: []threadpanel.CollabMember{
			{ID: "cur", Title: "Focal", Relation: session.CollabRelationCurrent, Tone: session.Running},
			{ID: "", ParentID: "cur", Title: "Anon One", Relation: session.CollabRelationChildSession, Tone: session.Running},
			{ID: "w1", ParentID: "cur", Title: "Worker One", Relation: session.CollabRelationChildSession, Tone: session.Running},
			{ID: "w1", ParentID: "cur", Title: "Worker One Duplicate", Relation: session.CollabRelationChildSession, Tone: session.Error},
		},
	}
	colTT := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
		threadpanel.CollaborationPanel(&collabState, ui.NewSignal(&collabData), threadpanel.CollaborationOptions{
			FitViewport: true,
		})
	}, 360, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	colTT.SetLocale("en")
	colTT.Frame()
	if !colTT.HasText("Worker One") || colTT.HasText("Worker One Duplicate") {
		t.Fatalf("unexpected CollaborationPanel duplicate handling, texts=%v", colTT.Texts())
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
		threadpanel.Overview(&state, ui.NewSignal(&data), threadpanel.OverviewOptions{})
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
