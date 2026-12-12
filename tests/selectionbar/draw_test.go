package selectionbar_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/selectionbar"
)

func TestBarAvailabilityAndCapture(t *testing.T) {
	count := ui.NewSignal(2)
	disabled := ui.NewSignal(true)
	var actions, clears int
	h := testkit.New(t, func() {
		selectionbar.Bar(selectionbar.Options{
			CountFunc: count.Get,
			Actions:   []selectionbar.Action{{Label: "Archive", OnClick: func() { actions++ }}},
			OnClear:   func() { clears++ },
		}).Disabled(disabled)
	}, testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleMotion(0)
	a, b := h.MustFind("Archive").Center(), h.MustFind("Clear selection").Center()
	h.ClickAt(a)
	if actions != 0 {
		t.Fatal("disabled action fired")
	}
	disabled.Set(false)
	h.Frame()
	h.ClickAt(a)
	if actions != 1 {
		t.Fatal("first enabled click was lost")
	}
	for _, button := range []int{1, 2} {
		h.Press(a, 0)
		h.PressButton(b, button, 1)
		h.ReleaseButton(b, 0)
		h.ReleaseButton(b, button)
		if actions != 1 || clears != 0 {
			t.Fatalf("button %d transferred an action press", button)
		}
	}
	h.MustFocus("Clear selection")
	h.Key(0, ui.KeyEnter)
	if clears != 1 {
		t.Fatal("subsequent keyboard activation was blocked")
	}
	count.Set(0)
	disabled.Set(true)
	h.Frame()
	if h.Timers() != 0 {
		t.Fatalf("disabled bar retained %d timers", h.Timers())
	}
	h.SettleMotion(0)
	h.Frame()
	if h.FrameRequested() {
		t.Fatal("settled bar requested another frame")
	}
}
