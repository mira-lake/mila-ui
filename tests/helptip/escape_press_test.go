package helptip_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/helptip"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestHelpTipEscapePress(t *testing.T) {
	parent, open := ui.NewSignal(true), ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Dialog(parent, func(ui.Element) {
			helptip.HelpTip(helptip.Options{Label: prop.Str("Help"), Title: prop.Str("Details"), Open: open})
		})
	}, testkit.WithSize(520, 480), testkit.WithReduceMotion(true))
	for range 2 {
		h.Key(0, ui.KeyEnter)
		if !open.Peek() {
			t.Fatal("did not open")
		}
		h.KeyPress(0, ui.KeyEscape)
		h.KeyRepeat(0, ui.KeyEscape)
		h.KeyRelease(0, ui.KeyEscape)
		if open.Peek() || !parent.Peek() {
			t.Fatal("held Escape did not dismiss just the tip")
		}
	}
	h.Key(0, ui.KeyEscape)
	if parent.Peek() {
		t.Fatal("fresh Escape did not reach dialog")
	}
}

func TestHoverHelpTipEscapePress(t *testing.T) {
	h := newEnTester(t, func() {
		ui.Column().Children(func() {
			ui.Button("Before").AutoFocus()
			helptip.HelpTip(helptip.Options{Trigger: helptip.TriggerHover, Label: prop.Str("Hover help"), Title: prop.Str("Details")})
		})
	}, 520, 440)
	h.MoveTo(h.MustAccessByRole(ui.RoleButton, "Hover help").Bounds.Center())
	h.Advance(time.Second)
	if _, ok := h.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatal("hover help did not open")
	}
	h.Key(0, ui.KeyEscape)
	h.Advance(time.Second)
	if _, ok := h.AccessByRole(ui.RoleTooltip, ""); ok || !h.Focused("Before") {
		t.Fatal("Escape should dismiss hover help without moving focus")
	}
}

func TestHelpTipEscapeWithoutRoom(t *testing.T) {
	open := ui.NewSignal(false)
	events := 0
	h := newEnTester(t, func() {
		ui.Column().OnKey(func(k ui.KeyEvent) bool {
			if k.Key == ui.KeyEscape {
				events++
			}
			return false
		}).Children(func() {
			helptip.HelpTip(helptip.Options{Label: prop.Str("Help"), Title: prop.Str("Details"), Open: open})
		})
	}, 40, 20)
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyEnter)
	if _, mounted := h.AccessByRole(ui.RoleDialog, "Details"); !open.Peek() || mounted || !h.Focused("Help") {
		t.Fatal("expected a focused trigger without room for a panel")
	}
	h.KeyPress(0, ui.KeyEscape)
	h.KeyRepeat(0, ui.KeyEscape)
	h.KeyRepeat(0, ui.KeyEscape)
	h.KeyRelease(0, ui.KeyEscape)
	if events != 3 {
		t.Fatalf("host received %d Escape events, want 3", events)
	}
}
