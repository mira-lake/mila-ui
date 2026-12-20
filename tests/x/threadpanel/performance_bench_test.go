package threadpanel_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/filetree"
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

func BenchmarkFilesPanelTabsWarmFrame(b *testing.B) {
	openFiles := make([]string, 24)
	nodes := make([]*filetree.FileNode, 0, 24)
	for i := range openFiles {
		p := fmt.Sprintf("internal/module_%02d/handler_%02d.go", i/4, i)
		openFiles[i] = p
		nodes = append(nodes, &filetree.FileNode{
			ID:     p,
			Name:   fmt.Sprintf("handler_%02d.go", i),
			Path:   p,
			Loaded: true,
		})
	}
	var state threadpanel.FilesState
	prefs := threadpanel.FilesPrefs{TreeClosed: true}
	data := threadpanel.FilesData{
		RootPath:  "/workspace/project",
		Tree:      nodes,
		OpenFiles: openFiles,
		Document: &threadpanel.FileDocument{
			Path:     openFiles[0],
			Revision: "r1",
			Content:  "package handler\n\nfunc Handle() error {\n\treturn nil\n}\n",
		},
	}
	opts := threadpanel.FilesOptions{
		Prefs:        &prefs,
		Width:        680,
		OnSelectFile: func(string) {},
		OnCloseFile:  func(string) {},
	}
	tt := panelTester(b, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.FilesPanel(&state, ui.NewSignal(&data), opts)
	}, 680, 600, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		tt.Frame()
	}
}

func BenchmarkChangesPanelClosedMenus(b *testing.B) {
	files := make([]threadpanel.ChangeFile, 60)
	for i := range files {
		files[i] = threadpanel.ChangeFile{
			Path:    fmt.Sprintf("pkg/service_%02d/file_%02d.go", i/6, i),
			Kind:    threadpanel.ChangeFileModified,
			Added:   uint64(10 + i),
			Deleted: uint64(3 + i%7),
			OldText: "package service\n\nfunc Run() int { return 1 }\n",
			NewText: "package service\n\nfunc Run() int { return 2 }\n",
		}
	}
	var state threadpanel.ChangesState
	prefs := threadpanel.ChangesPrefs{}
	data := threadpanel.ChangesData{
		Scope:     threadpanel.ChangeScopeUncommitted,
		BaseLabel: "main",
		HeadLabel: "feat/perf",
		Files:     files,
	}
	opts := threadpanel.ChangesOptions{
		Prefs: &prefs,
		Width: 760,
	}
	tt := panelTester(b, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.ChangesPanel(&state, ui.NewSignal(&data), opts)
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

func BenchmarkFilesPanelLargeTreeWarmHit(b *testing.B) {
	// 1 root + 99 directories + 9,900 files = 10,000 nodes.
	tree, _ := makeLargeFilesTree(99, 100)
	var state threadpanel.FilesState
	b.Cleanup(state.Reset)
	prefs := threadpanel.FilesPrefs{}
	data := threadpanel.FilesData{
		RootPath:  "/workspace/large",
		Tree:      tree,
		OpenFiles: []string{"pkg/mod_000/file_000.go"},
		Document: &threadpanel.FileDocument{
			Path:     "pkg/mod_000/file_000.go",
			Revision: "r1",
			Content:  "package mod000\n\nfunc Hello() int { return 42 }\n",
		},
	}
	opts := threadpanel.FilesOptions{
		Prefs:        &prefs,
		Width:        760,
		OnSelectFile: func(string) {},
		OnCloseFile:  func(string) {},
	}
	tt := panelTester(b, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.FilesPanel(&state, ui.NewSignal(&data), opts)
	}, 760, 600, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		tt.Frame()
	}
}
