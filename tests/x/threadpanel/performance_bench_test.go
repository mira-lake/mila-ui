package threadpanel_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func BenchmarkGitPanelWorkingTreeUpdate(b *testing.B) {
	data := sampleGitData()
	for i := 0; i < 100; i++ {
		data.Commits = append(data.Commits, threadpanel.GitCommit{
			SHA: fmt.Sprintf("%040x", i), Subject: fmt.Sprintf("Change %d", i), Timestamp: data.Now,
		})
	}
	state := threadpanel.GitState{SelectedSHA: data.Commits[0].SHA}
	snapshots := [2]threadpanel.GitData{data, data}
	snapshots[1].ChangedCount++
	sig := ui.NewSignal(&snapshots[0])
	tt := panelTester(b, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceDark))
		threadpanel.GitPanel(&state, sig, threadpanel.GitOptions{
			Width: 760, FitViewport: true, OnOpenChanges: func() {},
		})
	}, 760, 800, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		sig.Set(&snapshots[1-i%2])
		tt.Frame()
	}
}

func BenchmarkArtifactsPanelListFrame(b *testing.B) {
	now := time.Date(2026, 11, 14, 18, 0, 0, 0, time.UTC)
	kinds := []threadpanel.ArtifactKind{
		threadpanel.ArtifactKindDoc,
		threadpanel.ArtifactKindData,
		threadpanel.ArtifactKindImage,
		threadpanel.ArtifactKindPage,
	}
	items := make([]threadpanel.Artifact, 100)
	for i := range items {
		revs := []threadpanel.ArtifactRevision{
			{
				ID:        "1",
				Path:      fmt.Sprintf("/workspace/deliverables/item-%03d-v1.md", i),
				SizeLabel: "12 KB",
				UpdatedAt: now.Add(-time.Duration(i%12+1) * time.Minute),
				Content:   "# Deliverable\n\nSummary body.",
			},
		}
		if i%3 == 0 {
			revs = append(revs, threadpanel.ArtifactRevision{
				ID:        "2",
				Path:      fmt.Sprintf("/workspace/deliverables/item-%03d-v2.md", i),
				SizeLabel: "14 KB",
				UpdatedAt: now.Add(-time.Duration(i%6+1) * time.Minute),
				Content:   "# Deliverable v2\n\nUpdated body.",
			})
		}
		items[i] = threadpanel.Artifact{
			ID:          fmt.Sprintf("art-%03d", i),
			Title:       fmt.Sprintf("Deliverable Report %03d", i),
			Kind:        kinds[i%len(kinds)],
			SourceAgent: fmt.Sprintf("agent-%02d", i%5),
			Revisions:   revs,
		}
	}
	var state threadpanel.ArtifactsState
	data := threadpanel.ArtifactsData{
		Items: items,
		Now:   now,
	}
	opts := threadpanel.ArtifactsOptions{
		Width: 760,
	}
	tt := panelTester(b, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.ArtifactsPanel(&state, ui.NewSignal(&data), opts)
	}, 760, 720, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		tt.Frame()
	}
}

func BenchmarkOverviewCollabTreeFrame(b *testing.B) {
	data := sampleOverviewData()
	tones := []session.Tone{
		session.Idle,
		session.Running,
		session.Waiting,
		session.Agents,
	}
	collabs := make([]threadpanel.OverviewCollaborator, 0, 60)
	for r := range 10 {
		rootID := fmt.Sprintf("root-%02d", r)
		collabs = append(collabs, threadpanel.OverviewCollaborator{
			ID:          rootID,
			Title:       fmt.Sprintf("Coordinate subsystem stream %02d and review deliverables", r),
			Tone:        tones[r%len(tones)],
			DefaultOpen: true,
		})
		for cIdx := range 5 {
			childID := fmt.Sprintf("child-%02d-%02d", r, cIdx)
			collabs = append(collabs, threadpanel.OverviewCollaborator{
				ID:       childID,
				ParentID: rootID,
				Title:    fmt.Sprintf("Verify component behavior %02d.%02d across modes", r, cIdx),
				Tone:     tones[(r+cIdx)%len(tones)],
			})
		}
	}
	data.Collaborators = collabs
	data.CurrentCollaboratorID = "root-00"

	var state threadpanel.OverviewState
	opts := threadpanel.OverviewOptions{}
	tt := panelTester(b, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.Overview(&state, ui.NewSignal(&data), opts)
	}, 360, 1400, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		tt.Frame()
	}
}
