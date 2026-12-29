package sendbutton_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"

	"github.com/mira-lake/mila-ui/x/sendbutton"
)

func TestStopKeyCannotSend(t *testing.T) {
	for _, phase := range []sendbutton.Status{sendbutton.Streaming, sendbutton.Submitting} {
		for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
			preview := ui.NewSignal(true)
			status := ui.NewSignal(phase)
			var sent, stopped int
			h := testkit.New(t, func() {
				ui.Watch(preview.Get, func(on, _ bool) {
					if !on {
						status.Set(sendbutton.Idle)
					}
				})
				sendbutton.Button(sendbutton.Options{
					Status: status.Get,
					Labels: sendLabels(),
					OnSend: func() { sent++ },
					OnStop: func() { stopped++ },
				}).OnKey(func(ui.KeyEvent) bool {
					preview.Set(false)
					return false
				})
			})
			if phase == sendbutton.Streaming {
				h.MustFocus("Stop generating")
			} else {
				h.MustFocus("Sending message")
			}
			h.Key(0, key)
			if status.Peek() != sendbutton.Idle || sent != 0 || stopped != 0 {
				t.Errorf("phase=%v key=%v status=%v sent=%d stopped=%d", phase, key, status.Peek(), sent, stopped)
			}
			h.Key(0, key)
			if sent != 1 || stopped != 0 {
				t.Errorf("fresh activation sent=%d stopped=%d", sent, stopped)
			}
		}
	}
}
