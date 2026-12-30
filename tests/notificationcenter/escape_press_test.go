package notificationcenter_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	n "github.com/mira-lake/mila-ui/ui/notificationcenter"
	"github.com/mira-lake/mila-ui/ui/surface"
)

func TestNotificationCenterEscapePress(t *testing.T) {
	d := ui.NewSignal(true)
	state := n.NewState()

	h := testkit.New(t, func() {
		surface.Dialog(d, surface.DialogOptions{Width: 760}, func() {
			ui.Button("start").AutoFocus()
			n.Center(state, n.Options{})
		}, nil, nil)
	}, testkit.WithSize(820, 840), testkit.WithReduceMotion(true))
	h.MustFocus("start")
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyEnter)
	h.Advance(time.Second)

	if !state.Open.Peek() {
		t.Fatal("center did not open")
	}
	h.KeyPress(0, ui.KeyEscape)
	if !d.Peek() || state.Open.Peek() {
		t.Fatal("first Escape did not dismiss only the child")
	}

	h.KeyRepeat(0, ui.KeyEscape)
	h.KeyRelease(0, ui.KeyEscape)
	if !d.Peek() {
		t.Fatal("repeat closed Dialog")
	}
	h.Key(0, ui.KeyEnter)
	if !state.Open.Peek() {
		t.Fatal("did not reopen")
	}
	h.Key(0, ui.KeyEscape)
	if state.Open.Peek() || !d.Peek() {
		t.Fatal("single Escape should dismiss child")
	}
	h.Key(0, ui.KeyEscape)
	if d.Peek() {
		t.Fatal("fresh Escape did not reach dialog")
	}
}
