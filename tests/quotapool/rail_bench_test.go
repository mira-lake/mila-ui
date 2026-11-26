package quotapool_test

import (
	"strconv"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/quotapool"
)

func BenchmarkRailOpenFrame(b *testing.B) {
	for _, count := range []int{6, 12, 64} {
		b.Run(strconv.Itoa(count), func(b *testing.B) {
			pools := make([]quotapool.Pool, count)
			for i := range pools {
				label := "Pool " + strconv.Itoa(i)
				pools[i] = quotapool.Pool{ID: label, Label: label, Primary: 60}
			}
			var state quotapool.RailState
			state.Open(pools[1].ID)
			tt := ui.NewTester(func(c *ui.Context) {
				quotapool.Rail(c, &state, pools, quotapool.RailOptions{ReduceMotion: true})
			}, 640, 480)
			tt.Frame()
			if _, ok := tt.AccessByRole(ui.RoleDialog, pools[1].Label); !ok {
				b.Fatal("missing open detail card")
			}
			b.ReportAllocs()
			for b.Loop() {
				tt.Frame()
			}
		})
	}
}
