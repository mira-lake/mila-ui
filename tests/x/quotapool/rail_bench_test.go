package quotapool_test

import (
	"strconv"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/quotapool"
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

func BenchmarkRailHeaderUpdate(b *testing.B) {
	pools := benchmarkPools(100)
	data := ui.NewSignalFunc(pools, nil)
	var st quotapool.RailState
	st.Open(pools[1].ID)
	tt := testkit.New(b, func() { quotapool.Rail(&st, data, quotapool.RailOptions{}) }, testkit.WithSize(640, 480), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
	tt.SettleFrames(3)
	b.ReportAllocs()
	for b.Loop() {
		if pools[0].Updated == "" {
			pools[0].Updated = "now"
		} else {
			pools[0].Updated = ""
		}
		data.Notify()
		tt.Frame()
	}
}

func BenchmarkDetailWindowUpdate(b *testing.B) {
	p := benchmarkPools(1)[0]
	data := ui.NewSignalFunc(p, nil)
	tt := testkit.New(b, func() { quotapool.DetailCard(data.Get, quotapool.DetailCardOptions{MaxHeight: 350}) }, testkit.WithSize(640, 480), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
	tt.SettleFrames(3)
	before := tt.Stats().Bindings
	w := &p.Groups[0].Windows[0]
	b.ReportAllocs()
	for b.Loop() {
		w.Remaining = 175 - w.Remaining
		data.Notify()
		tt.Frame()
	}
	b.ReportMetric(float64(tt.Stats().Bindings-before)/float64(b.N), "bindings/op")
}

func BenchmarkQuotaAnimation(b *testing.B) {
	for _, kind := range []string{"indicator", "refresh"} {
		b.Run(kind, func(b *testing.B) {
			p := quotapool.Pool{Primary: 70, Color: s.RGB(30, 100, 220), SecondaryColor: s.RGB(30, 160, 160), Refreshing: true}
			data := ui.NewSignalFunc(p, nil)
			tt := testkit.New(b, func() {
				if kind == "indicator" {
					quotapool.Indicator(data.Get, quotapool.IndicatorOptions{})
				} else {
					quotapool.DetailCard(data.Get, quotapool.DetailCardOptions{OnRefresh: func() {}})
				}
			}, testkit.WithSize(420, 260), testkit.WithoutTheme())
			tt.SettleFrames(3)
			b.ReportAllocs()
			for b.Loop() {
				if kind == "indicator" {
					p.Primary = 150 - p.Primary
				} else if p.Updated == "" {
					p.Updated = "now"
				} else {
					p.Updated = ""
				}
				data.Set(p)
				tt.Advance(32 * time.Millisecond)
			}
		})
	}
}
