package notification_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/notification"
)

func TestViewportAncestorDirection(t *testing.T) {
	var st notification.State
	var viewport ui.Element
	var parent ui.Element
	h := testkit.New(t, func() {
		parent = ui.Column().Style(s.Size(s.Fill))
		parent.Children(func() {
			viewport = notification.Viewport(&st, notification.ViewportOptions{Margin: notification.Insets{Left: 60, Right: 20}})
		})
	}, testkit.WithSize(820, 510), testkit.WithReduceMotion(true))
	h.SettleFrames(3)
	st.Show(notification.Notice{Title: "Saved", Tone: notification.Info, Duration: 10 * time.Second, ShowProgress: true})
	h.SettleFrames(3)
	h.Advance(5 * time.Second)
	r := viewport.Bounds()
	gutter := 820 - r.X - r.W - 20
	for _, dir := range []ui.Direction{ui.RightToLeft, ui.LeftToRight} {
		parent.Direction(dir)
		h.SettleFrames(3)
		r := viewport.Bounds()
		gap := 820 - r.X - r.W - 20
		if dir == ui.RightToLeft {
			gap = r.X - 60
		}
		if gap != gutter {
			t.Fatalf("%v viewport %v has gutter %v, want %v", dir, r, gap, gutter)
		}
		mark := h.Tokens().Peek().Status.Info.Mark
		left, right := r, r
		left.W, right.W = r.W/2, r.W/2
		right.X += left.W
		a, b := h.CountColorIn(left, mark, 1), h.CountColorIn(right, mark, 1)
		if a == b || (a < b) != (dir == ui.RightToLeft) {
			t.Fatalf("%v countdown fill pixels left=%d right=%d", dir, a, b)
		}
	}
}
