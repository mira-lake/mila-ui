package turnchanges_test

import (
	"fmt"
	"testing"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/turnchanges"
)

func BenchmarkCardWarmFrame(b *testing.B) {
	b.Run("50", func(b *testing.B) {
		const n = 50
		files := make([]turnchanges.FileChange, n)
		kinds := []turnchanges.FileChangeKind{
			turnchanges.FileModified,
			turnchanges.FileAdded,
			turnchanges.FileDeleted,
			turnchanges.FileRenamed,
		}
		for i := range n {
			files[i] = turnchanges.FileChange{
				ID:   fmt.Sprintf("file-%02d", i),
				Path: fmt.Sprintf("ui/module%02d/component_%02d.go", i/5, i),
				Kind: kinds[i%len(kinds)],
				Stats: diffviewer.DiffCounts{
					Added:   uint64(10 + i*3),
					Deleted: uint64(2 + i),
					Status:  diffviewer.StatsComplete,
				},
			}
			if files[i].Kind == turnchanges.FileRenamed {
				files[i].PreviousPath = fmt.Sprintf("ui/legacy/component_%02d.go", i)
			}
		}
		state := turnchanges.State{Expanded: true, ShowAll: true}
		app := theme.NewAppearance(theme.AppearanceOptions{ReduceMotion: true})
		tt := testkit.New(b, func() {
			theme.AdoptAppearance(app)
			turnchanges.Card(&state, files, turnchanges.Options{})
		}, testkit.WithSize(680, 560), testkit.WithoutTheme()).Tester
		tt.Frame()
		b.ReportAllocs()
		b.ResetTimer()
		for b.Loop() {
			tt.Frame()
		}
	})
}
