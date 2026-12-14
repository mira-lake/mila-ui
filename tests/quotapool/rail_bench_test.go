package quotapool_test

import (
	"strconv"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/quotapool"
)

func BenchmarkRailOpenFrame(b *testing.B) { benchmarkRail(b, false) }

func BenchmarkRailScrollFrame(b *testing.B) { benchmarkRail(b, true) }

func benchmarkRail(b *testing.B, scroll bool) {
	for _, count := range []int{6, 12, 64} {
		b.Run(strconv.Itoa(count), func(b *testing.B) {
			pools := make([]quotapool.Pool, count)
			for i := range pools {
				label := "Pool " + strconv.Itoa(i)
				pools[i] = quotapool.Pool{ID: label, Label: label, Primary: 60}
			}
			var state quotapool.RailState
			state.Open(pools[1].ID)
			height := float32(480)
			if scroll {
				height = 165
			}
			tt := testkit.New(b, func() {
				quotapool.Rail(&state, pools, quotapool.RailOptions{})
			}, testkit.WithSize(640, height), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
			tt.Frame()
			if _, ok := tt.AccessByRole(ui.RoleDialog, pools[1].Label); !ok {
				b.Fatal("missing open detail card")
			}
			viewport := state.Scroll()
			if scroll && viewport.MaxY() < 30 {
				b.Fatal("rail does not overflow")
			}
			y := float32(10)
			b.ReportAllocs()
			for b.Loop() {
				if scroll {
					viewport.ScrollTo(0, y)
					y = 40 - y
				}
				tt.Frame()
			}
			if !state.Pinned() || scroll && viewport.Y() != 40-y {
				b.Fatal("unexpected scroll or dialog state")
			}
		})
	}
}

func benchmarkPools(n int) []quotapool.Pool {
	pools := make([]quotapool.Pool, n)
	for i := range pools {
		id := "Pool " + strconv.Itoa(i)
		p := quotapool.Pool{ID: id, Label: id, Primary: 71}
		for j := range 4 {
			g := quotapool.Group{ID: strconv.Itoa(j)}
			for k := range 25 {
				elapsed := float64(k + 1)
				label := "Window " + strconv.Itoa(k)
				g.Windows = append(g.Windows, quotapool.Window{ID: label, Label: label, Remaining: float64(99 - k), Elapsed: &elapsed})
			}
			p.Groups = append(p.Groups, g)
		}
		pools[i] = p
	}
	return pools
}

func BenchmarkRailEquivalentNotify(b *testing.B) {
	for _, count := range []int{64, 100} {
		b.Run(strconv.Itoa(count), func(b *testing.B) {
			pools := benchmarkPools(count)
			data := ui.NewSignalFunc(pools, nil)
			var st quotapool.RailState
			st.Open(pools[1].ID)
			tt := testkit.New(b, func() {
				quotapool.Rail(&st, data, quotapool.RailOptions{})
			}, testkit.WithSize(640, 480), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
			tt.SettleFrames(3)
			tt.MustAccessByRole(ui.RoleDialog, pools[1].Label)
			b.ReportAllocs()
			for b.Loop() {
				data.Notify()
				tt.Frame()
			}
		})
	}
}

func BenchmarkDetailEquivalentNotify(b *testing.B) {
	data := ui.NewSignalFunc(benchmarkPools(1)[0], nil)
	tt := testkit.New(b, func() {
		quotapool.DetailCard(data.Get, quotapool.DetailCardOptions{MaxHeight: 350})
	}, testkit.WithSize(640, 480), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
	tt.SettleFrames(3)
	b.ReportAllocs()
	for b.Loop() {
		data.Notify()
		tt.Frame()
	}
}
