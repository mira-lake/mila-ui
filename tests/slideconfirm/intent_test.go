package slideconfirm_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/slideconfirm"
)

func TestEndThenBackwardRelease(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		for _, retreat := range []float32{0, 20} {
			t.Run(fmt.Sprintf("rtl=%v/retreat=%v", rtl, retreat), func(t *testing.T) {
				done := ui.NewSignal(false)
				var track ui.Element
				calls := 0

				h := testkit.New(t, func() {
					track = slideconfirm.Confirm(done, "Deploy", slideconfirm.Options{
						ArmedLabel: prop.Str("Release"),
						OnConfirm: func() {
							calls++
						},
					})
				}, testkit.WithSize(400, 120))

				if rtl {
					h.SetDirection(ui.RightToLeft)
					h.Frame()
				}
				h.Key(0, ui.KeyTab)
				h.Key(0, ui.KeyEnd)
				h.Advance(time.Second)

				now := func() float64 {
					return h.MustAccessByRole(ui.RoleSlider, "Deploy").Now
				}

				r := track.Bounds()
				p := ui.Point{
					X: r.X + r.W - 28,
					Y: r.Center().Y,
				}

				forward := float32(1)
				if rtl {
					p.X = r.X + 28
					forward = -1
				}
				h.Press(p, 0)
				start := now()

				// The initial forward movement is clamped at the end.
				h.MoveTo(ui.Point{X: p.X + 5*forward, Y: p.Y})
				peak := now()

				if !h.HasText("Release") {
					t.Fatal("forward movement did not arm prompt")
				}
				p.X -= retreat * forward
				h.MoveTo(p)
				end := now()
				if h.HasText("Release") {
					t.Error("release prompt still armed")
				}

				h.Release(p)
				h.Frame()

				if start != 100 || peak != 100 || (end == 100) != (retreat == 0) || end < 88 {
					t.Fatalf("unexpected path: %v, %v, %v", start, peak, end)
				}

				if done.Peek() || calls != 0 {
					t.Fatalf("progress=%v,%v,%v confirmed=%v calls=%d",
						start, peak, end, done.Peek(), calls)
				}
			})
		}
	}
}
