package changespanel_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/changespanel"
)

func BenchmarkChangesPanelClosedMenus(b *testing.B) {
	files := make([]changespanel.File, 60)
	for i := range files {
		files[i] = changespanel.File{
			Path:    fmt.Sprintf("pkg/service_%02d/file_%02d.go", i/6, i),
			Kind:    changespanel.FileModified,
			Added:   uint64(10 + i),
			Deleted: uint64(3 + i%7),
			OldText: "package service\n\nfunc Run() int { return 1 }\n",
			NewText: "package service\n\nfunc Run() int { return 2 }\n",
		}
	}
	var state changespanel.State
	prefs := changespanel.Prefs{}
	data := changespanel.Data{
		Scope:     changespanel.ScopeUncommitted,
		BaseLabel: "main",
		HeadLabel: "feat/perf",
		Files:     files,
	}
	opts := changespanel.Options{
		Prefs: &prefs,
		Width: 760,
	}
	tt := panelTester(b, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		changespanel.Panel(&state, ui.NewSignal(&data), opts)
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
