package checklist_test

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/checklist"
	"github.com/mira-lake/mila-ui/ui/status"
)

// BenchmarkTaskChecklistFrame measures a warm software frame, not idle
// scheduling, cold construction, GPU work or browser input latency.
func BenchmarkTaskChecklistFrame(b *testing.B) {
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
				h := testkit.New(b, func() {
					ui.Column().Style(s.Width(640)).Children(func() {
						checklist.TaskChecklist(checklist.TaskChecklistOptions{
							Items:        items,
							ShowSummary:  true,
							ReduceMotion: true,
							OnAction:     func(string) {},
						})
					})
				}, testkit.WithSize(660, 500))
				b.ReportAllocs()
				b.ResetTimer()
				for b.Loop() {
					h.Frame()
				}
			})
		}
	}
}
