package slideconfirm_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/slideconfirm"
)

func TestEndThenBackwardRelease(t *testing.T) {
	done := ui.NewSignal(false)
	var track ui.Element
	calls := 0

	h := testkit.New(t, func() {
		track = slideconfirm.Confirm(done, "Deploy", slideconfirm.Options{
			OnConfirm: func() {
				calls++
			},
		})
	}, testkit.WithSize(400, 120))

	// Arm via standard keyboard End shortcut.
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

	h.Press(p, 0)
	start := now()

	// Slight +5 DIP jitter at the right end (progress stays clamped at 100%).
	h.MoveTo(ui.Point{X: p.X + 5, Y: p.Y})
	peak := now()

	// Drag backward 20 DIP past grab start (net backward motion, progress=93%).
	p.X -= 20
	h.MoveTo(p)
	end := now()

	h.Release(p)
	h.Frame()

	if start != 100 || peak != 100 || end >= 100 || end < 88 {
		t.Fatalf("unexpected path: %v, %v, %v", start, peak, end)
	}

	if done.Peek() || calls != 0 {
		t.Fatalf("progress=%v,%v,%v confirmed=%v calls=%d",
			start, peak, end, done.Peek(), calls)
	}
}
