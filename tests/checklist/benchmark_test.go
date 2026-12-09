package checklist_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/checklist"
	"github.com/mira-lake/mila-ui/ui/status"
)

// BenchmarkTaskChecklistRebuild forces a warm software build/layout/paint, not
// idle scheduling, cold construction, GPU work or browser input latency.
func BenchmarkTaskChecklistRebuild(b *testing.B) {
	for _, count := range []int{4, 32} {
		for _, actions := range []bool{false, true} {
			b.Run(fmt.Sprintf("items=%d/details-actions=%t", count, actions), func(b *testing.B) {
				items := make([]checklist.TaskChecklistItem, count)
				for i := range items {
					items[i] = checklist.TaskChecklistItem{ID: fmt.Sprint(i), Title: "Review task", State: status.StatusPending}
					if actions {
						items[i].Detail, items[i].ActionLabel = "Check the supplied task facts.", "View"
					}
				}
				tt := ui.NewTester(func(c *ui.Context) {
					ui.Column(c).Width(640).Children(func() {
						checklist.TaskChecklist(c, checklist.TaskChecklistOptions{
							Items: items, ShowSummary: true, ReduceMotion: true, OnAction: func(string) {},
						})
					})
				}, 660, 500)
				b.ReportAllocs()
				b.ResetTimer()
				for b.Loop() {
					tt.Frame()
				}
			})
		}
	}
}
