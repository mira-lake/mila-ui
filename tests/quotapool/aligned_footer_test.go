package quotapool_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/quotapool"
)

func TestBottomAlignedRailFirstOpenRetainsFooter(t *testing.T) {
	for _, count := range []int{1, 6} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			pools := make([]quotapool.Pool, count)
			for i := range pools {
				label := fmt.Sprintf("Reserve %d", i)
				pools[i] = quotapool.Pool{ID: label, Label: label, Primary: 75}
			}
			var state quotapool.RailState
			builds := 0
			tt := testkit.New(t, func() {
				quotapool.Rail(&state, pools, quotapool.RailOptions{
					AlignBottom: true,
					RenderCardFooter: func(ui.Reader[quotapool.Pool]) {
						builds++
						ui.Text("Footnote")
					},
				})
			}, testkit.WithSize(640, 720), testkit.WithReduceMotion(true))
			last := tt.MustAccessByRole(ui.RoleButton, pools[count-1].Label).Bounds
			if gap := 720 - last.Y - last.H; gap < 6 || gap > 14 {
				t.Fatalf("first layout left a bottom gap of %v DIP", gap)
			}
			clickPool(t, tt, pools[0].Label)
			tt.Advance(250 * time.Millisecond)
			if builds != 1 || !tt.HasText("Footnote") {
				t.Fatalf("footer built %d times on first open, visible=%t", builds, tt.HasText("Footnote"))
			}
		})
	}
}

func TestHorizontalRailAlignsAtLogicalEnd(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		t.Run(fmt.Sprintf("rtl=%t", rtl), func(t *testing.T) {
			var state quotapool.RailState
			align := ui.NewSignal(true)
			pools := []quotapool.Pool{{ID: "one", Label: "Reserve", Primary: 75}}
			tt := testkit.New(t, func() {
				ui.DynamicOn(align.Get, func(end bool) {
					quotapool.Rail(&state, pools, quotapool.RailOptions{
						AlignBottom: end, Horizontal: true,
					})
				})
			}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
			if rtl {
				tt.SetDirection(ui.RightToLeft)
			}
			for _, end := range []bool{true, false, true} {
				align.Set(end)
				tt.Frame()
				button := tt.MustAccessByRole(ui.RoleButton, "Reserve").Bounds
				gap := button.X
				if end != rtl {
					gap = 480 - button.X - button.W
				}
				if gap < 6 || gap > 14 {
					t.Fatalf("align to end %v left a gap of %v DIP, button=%v", end, gap, button)
				}
			}
		})
	}
}
