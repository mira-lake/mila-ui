package button_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
)

func TestMenuButtonHeldEnterAfterChoice(t *testing.T) {
	open := ui.NewSignal(false)
	log := ""

	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			ui.Button("Before")
			m := button.MenuButton(open, "More", button.Options{})
			m.Popup(func(ui.Element) {
				m.Item().Label("Send").OnClick(func() { log += "Send" }).Children(func() { ui.Text("Send") })
				m.Item().Label("Save").OnClick(func() { log += "Save" }).Children(func() { ui.Text("Save") })
			})
			ui.Button("After")
		})
	}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))

	h.Key(0, ui.KeyTab)
	if !h.Focused("Before") {
		t.Fatal("expected focus on Before")
	}
	h.Key(0, ui.KeyTab)
	if !h.Focused("More") {
		t.Fatal("expected focus on More")
	}

	h.Key(0, ui.KeyDown)
	h.Key(0, ui.KeyDown)

	h.KeyPress(0, ui.KeyEnter)
	h.Advance(500 * time.Millisecond)
	h.KeyRepeat(0, ui.KeyEnter)
	h.Advance(50 * time.Millisecond)
	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRelease(0, ui.KeyEnter)

	if log != "Save" {
		t.Fatalf("held Enter executed across menu sessions: log=%q", log)
	}
	h.Key(0, ui.KeyEnter)
	if !open.Peek() || !h.Focused("Send") {
		t.Fatal("fresh Enter did not reopen on first item")
	}
	h.Key(0, ui.KeyEnter)
	if log != "SaveSend" || open.Peek() {
		t.Fatalf("fresh choice: log=%q open=%t", log, open.Peek())
	}
}
