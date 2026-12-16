package holdbutton_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/holdbutton"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestHoldButtonZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	confirmed := ui.NewSignal(false)
	calls := 0

	testkit.AssertStandardIdleAndUnmount(t, testkit.IdleUnmountConfig{
		Width:  420,
		Height: 160,
		Locale: "en",
		Build: func() {
			holdbutton.Button(confirmed, "Hold to delete", holdbutton.Options{
				Style:          button.Style{Variant: button.Danger},
				Duration:       240 * time.Millisecond,
				ConfirmedLabel: prop.Str("Deleted"),
				OnConfirm:      func() { calls++ },
			}).Key("hold-btn")
		},
		Interact: func(h *testkit.Harness) {
			r := h.MustFind("Hold to delete")
			center := testkit.RectCenter(r)

			// Partial hold and release retracts and settles cleanly.
			h.Press(center, 0)
			h.Advance(100 * time.Millisecond)
			h.Release(center)
			h.Advance(400 * time.Millisecond)
			if confirmed.Peek() || calls != 0 {
				t.Fatalf("partial hold unexpectedly confirmed: confirmed=%t calls=%d", confirmed.Peek(), calls)
			}

			// Full hold confirms once and settles cleanly.
			h.Press(center, 0)
			h.Advance(260 * time.Millisecond)
			h.Release(center)
			h.Advance(400 * time.Millisecond)
			if !confirmed.Peek() || calls != 1 {
				t.Fatalf("full hold did not confirm: confirmed=%t calls=%d", confirmed.Peek(), calls)
			}
		},
		BeforeUnmount: func(h *testkit.Harness) {
			// Reset and start an active hold so teardown exercises in-flight cleanup.
			confirmed.Set(false)
			h.Frame()
			r := h.MustFind("Hold to delete")
			h.Press(testkit.RectCenter(r), 0)
			h.Advance(80 * time.Millisecond)
		},
	})
}
