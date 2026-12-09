package diffviewer_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func BenchmarkTurnChangesWarmFrame(b *testing.B) {
	b.Run("50", func(b *testing.B) {
		const n = 50
		files := make([]diffviewer.FileChange, n)
		kinds := []diffviewer.FileChangeKind{
			diffviewer.FileModified,
			diffviewer.FileAdded,
			diffviewer.FileDeleted,
			diffviewer.FileRenamed,
		}
		for i := range n {
			files[i] = diffviewer.FileChange{
				ID:   fmt.Sprintf("file-%02d", i),
				Path: fmt.Sprintf("ui/module%02d/component_%02d.go", i/5, i),
				Kind: kinds[i%len(kinds)],
				Stats: diffviewer.DiffStatsOptions{
					Added:   uint64(10 + i*3),
					Deleted: uint64(2 + i),
					Status:  diffviewer.StatsComplete,
				},
			}
			if files[i].Kind == diffviewer.FileRenamed {
				files[i].PreviousPath = fmt.Sprintf("ui/legacy/component_%02d.go", i)
			}
		}
		state := diffviewer.TurnChangesState{Expanded: true, ShowAll: true}
		app := theme.NewAppearance(theme.AppearanceOptions{})
		tt := ui.NewTester(func(c *ui.Context) {
			theme.Adopt(c, app)
			diffviewer.TurnChanges(c.Key("bench-turn-changes"), &state, files, diffviewer.TurnChangesOptions{
				ReduceMotion: true,
			})
		}, 680, 560)
		tt.Frame()
		b.ReportAllocs()
		b.ResetTimer()
		for b.Loop() {
			tt.Frame()
		}
	})
}
