package menubar_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/menubar"
)

func TestMenuBarPeerActivation(t *testing.T) {
	open := ui.NewSignal("")
	actions := ""
	submitted := 0
	h := testkit.New(t, func() {
		ui.Shortcut(0, ui.KeyEnter, func() { submitted++ })
		menubar.MenuBar(open, barMenus(nil), menubar.Options{OnAction: func(id string) { actions += id }})
	})
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyDown)
	for _, key := range []ui.Key{ui.KeyRight, ui.KeyLeft} {
		h.Key(0, key)
		h.Key(0, ui.KeyEnter)
		if open.Peek() != "" || submitted != 0 {
			t.Fatalf("peer command: open=%q actions=%q submitted=%d", open.Peek(), actions, submitted)
		}
		h.Key(0, ui.KeyDown)
	}
	if actions != "copynew" {
		t.Fatalf("commands=%q", actions)
	}
}

func TestMenuBarHeldCommand(t *testing.T) {
	open := ui.NewSignal("")
	ran := 0
	h := testkit.New(t, func() {
		menubar.MenuBar(open, barMenus(nil), menubar.Options{OnAction: func(string) { ran++ }})
	})
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyDown)
	h.KeyPress(0, ui.KeyEnter)
	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRelease(0, ui.KeyEnter)
	if open.Peek() != "" || ran != 1 {
		t.Fatalf("held command: open=%q ran=%d", open.Peek(), ran)
	}
	h.Key(0, ui.KeyEnter)
	if !h.Focused("New file") {
		t.Fatal("fresh Enter did not reopen File")
	}
}
