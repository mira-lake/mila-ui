package slideconfirm_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/slideconfirm"
)

func TestSlideConfirmZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	confirmed := ui.NewSignal(false)
	calls := 0

	testkit.AssertStandardIdleAndUnmount(t, testkit.IdleUnmountConfig{
		Width:  440,
		Height: 160,
		Locale: "en",
		Build: func() {
			slideconfirm.Confirm(confirmed, "Slide to delete", slideconfirm.Options{
				Variant:        slideconfirm.Danger,
				ArmedLabel:     prop.Str("Release to delete"),
				ConfirmedLabel: prop.Str("Deleted"),
				OnConfirm:      func() { calls++ },
			}).Key("slide-confirm")
		},
		Interact: func(h *testkit.Harness) {
			info := h.MustAccessByRole(ui.RoleSlider, "Slide to delete")
			start := slideHandleCenter(info.Bounds, false)

			// Partial drag retracts cleanly to rest.
			h.DragBetween(start.X, start.Y, start.X+info.Bounds.W*0.35, start.Y, 6)
			h.Advance(900 * time.Millisecond)
			if confirmed.Peek() || calls != 0 {
				t.Fatalf("partial drag confirmed unexpectedly: confirmed=%t calls=%d", confirmed.Peek(), calls)
			}

			// Full keyboard confirmation settles cleanly.
			h.Key(0, ui.KeyTab)
			h.Key(0, ui.KeyEnd)
			h.Key(0, ui.KeyEnter)
			h.Advance(900 * time.Millisecond)
			if !confirmed.Peek() || calls != 1 {
				t.Fatalf("keyboard confirm failed: confirmed=%t calls=%d", confirmed.Peek(), calls)
			}
		},
		BeforeUnmount: func(h *testkit.Harness) {
			// Reset and start a return spring right before unmount to verify clean teardown.
			confirmed.Set(false)
			h.Frame()
			info := h.MustAccessByRole(ui.RoleSlider, "Slide to delete")
			start := slideHandleCenter(info.Bounds, false)
			h.DragBetween(start.X, start.Y, start.X+info.Bounds.W*0.35, start.Y, 4)
			h.Advance(32 * time.Millisecond)
		},
	})
}
