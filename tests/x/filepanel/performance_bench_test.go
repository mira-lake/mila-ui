package filepanel_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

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
	var state filepanel.State
	prefs := filepanel.Prefs{TreeClosed: true}
	data := filepanel.Data{
		RootPath:  "/workspace/project",
		Tree:      nodes,
		OpenFiles: openFiles,
		Document: &filepanel.Document{
			Path:     openFiles[0],
			Revision: "r1",
			Content:  "package handler\n\nfunc Handle() error {\n\treturn nil\n}\n",
		},
	}
	opts := filepanel.Options{
		Prefs:        &prefs,
		Width:        680,
		OnSelectFile: func(string) {},
		OnCloseFile:  func(string) {},
	}
	tt := panelTester(b, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		filepanel.Panel(&state, ui.NewSignal(&data), opts)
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

func BenchmarkFilesPanelLargeTreeWarmHit(b *testing.B) {
	// 1 root + 99 directories + 9,900 files = 10,000 nodes.
	tree, _ := makeLargeFilesTree(99, 100)
	var state filepanel.State
	b.Cleanup(state.Reset)
	prefs := filepanel.Prefs{}
	data := filepanel.Data{
		RootPath:  "/workspace/large",
		Tree:      tree,
		OpenFiles: []string{"pkg/mod_000/file_000.go"},
		Document: &filepanel.Document{
			Path:     "pkg/mod_000/file_000.go",
			Revision: "r1",
			Content:  "package mod000\n\nfunc Hello() int { return 42 }\n",
		},
	}
	opts := filepanel.Options{
		Prefs:        &prefs,
		Width:        760,
		OnSelectFile: func(string) {},
		OnCloseFile:  func(string) {},
	}
	tt := panelTester(b, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		filepanel.Panel(&state, ui.NewSignal(&data), opts)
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
