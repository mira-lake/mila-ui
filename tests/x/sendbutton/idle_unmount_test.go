package sendbutton_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/sendbutton"
)

func TestSendButtonZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	t.Run("idle-streaming-and-unmount", func(t *testing.T) {
		status := ui.NewSignal(sendbutton.Idle)
		empty := ui.NewSignal(false)
		sends, stops := 0, 0

		testkit.AssertStandardIdleAndUnmount(t, testkit.IdleUnmountConfig{
			Width:  280,
			Height: 140,
			Locale: "en",
			Build: func() {
				sendbutton.Button(sendbutton.Options{
					Status: status.Get,
					Empty:  empty.Get,
					Labels: sendLabels(),
					OnSend: func() { sends++ },
					OnStop: func() { stops++ },
				})
			},
			Interact: func(h *testkit.Harness) {
				h.MustClick("Send message")
				if sends != 1 {
					t.Fatalf("idle click sends = %d, want 1", sends)
				}
				status.Set(sendbutton.Streaming)
				h.Frame()
				testkit.Settle(t, h, 120)
				testkit.AssertZeroIdleRepaints(t, h, 100)
				h.MustClick("Stop generating")
				if stops != 1 {
					t.Fatalf("streaming click stops = %d, want 1", stops)
				}
				empty.Set(true)
				status.Set(sendbutton.Idle)
				h.Frame()
			},
			BeforeUnmount: func(h *testkit.Harness) {
				// Transition to Streaming right before teardown to verify clean unmount from active stop state.
				empty.Set(false)
				status.Set(sendbutton.Streaming)
				h.Frame()
			},
		})
	})

	t.Run("unmount-while-submitting", func(t *testing.T) {
		mounted := ui.NewSignal(true)
		status := ui.NewSignal(sendbutton.Idle)

		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
				ui.Show(mounted, func() {
					sendbutton.Button(sendbutton.Options{
						Status: status.Get,
						Labels: sendLabels(),
						OnSend: func() {},
						OnStop: func() {},
					})
				})
			})
		}, testkit.WithSize(240, 120))
		h.SetLocale("en")

		testkit.Settle(t, h, 120)
		testkit.AssertZeroIdleRepaints(t, h, 100)

		// Enter Submitting so the spinning arc is actively requesting frames, then unmount directly.
		status.Set(sendbutton.Submitting)
		h.Frame()
		if !h.MotionPending() {
			t.Fatal("submitting send button did not start arc motion before unmount")
		}
		testkit.AssertCleanUnmount(t, h, mounted)
	})
}
