package diffviewer_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
)

func TestNumericColumnsShareTrailingEdges(t *testing.T) {
	tt := tester(t, func() {
		ui.Column().Children(func() {
			diffviewer.DiffStats(diffviewer.DiffCounts{Added: 318, Deleted: 74, Status: diffviewer.StatsComplete}, diffviewer.DiffStatsOptions{CountWidth: 36})
			diffviewer.DiffStats(diffviewer.DiffCounts{Added: 8, Deleted: 0, Status: diffviewer.StatsComplete}, diffviewer.DiffStatsOptions{CountWidth: 36})
		})
	}, 220, 100)
	for _, pair := range [][2]string{{"+318", "+8"}, {"−74", "−0"}} {
		a, okA := tt.Find(pair[0])
		b, okB := tt.Find(pair[1])
		if !okA || !okB || a.X+a.W != b.X+b.W {
			t.Fatalf("numeric column moved between rows: %v: %v %v", pair, a, b)
		}
	}
}
