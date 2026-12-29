package sendbutton_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/sendbutton"
)

func TestStopKeyCannotSend(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		preview := ui.NewSignal(true)
		status := ui.NewSignal(sendbutton.Streaming)
		var sent int
		h := testkit.New(t, func() {
			ui.Watch(preview.Get, func(on, _ bool) {
				if !on {
					status.Set(sendbutton.Idle)
				}
			})
			sendbutton.Button(sendbutton.Options{
				Status: status.Get,
				Labels: sendbutton.Labels{
					Stop: prop.Str("Stop"),
				},
				OnSend: func() { sent++ },
				OnStop: func() {},
			}).OnKey(func(ui.KeyEvent) bool {
				preview.Set(false)
				return false
			})
		})
		h.MustFocus("Stop")
		h.Key(0, key)
		if status.Peek() != sendbutton.Idle || sent != 0 {
			t.Error("stop key dispatched a send or preview did not end")
		}
	}
}
