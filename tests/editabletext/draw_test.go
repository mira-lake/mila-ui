package editabletext_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/editabletext"
)

func TestEditorAvailabilityAndCapture(t *testing.T) {
	f, h := setup(t)
	disabled := ui.NewSignal(false)
	f.root.Disabled(disabled)
	h.Frame()
	first, second := h.MustFind("First").Center(), h.MustFind("Second").Center()
	for _, button := range []int{1, 2} {
		h.Press(first, 0)
		h.PressButton(second, button, 1)
		h.ReleaseButton(second, 0)
		h.ReleaseButton(second, button)
		if f.state[0].Editing() || f.state[1].Editing() {
			t.Fatalf("button %d transferred the edit press", button)
		}
	}
	disabled.Set(true)
	h.Frame()
	h.ClickAt(second)
	if f.state[1].Editing() {
		t.Fatal("disabled reader entered edit mode")
	}
	disabled.Set(false)
	h.Frame()
	h.ClickAt(second)
	if !f.state[1].Editing() {
		t.Fatal("first enabled click was lost")
	}
	h.Type("new draft")
	confirm := h.MustFind("Confirm text: Second").Center()
	for _, button := range []int{1, 2} {
		h.Press(second, 0)
		h.PressButton(confirm, button, 1)
		h.ReleaseButton(confirm, 0)
		h.ReleaseButton(confirm, button)
		if len(f.changes) != 0 || !f.state[1].Editing() {
			t.Fatalf("button %d confirmed a different press", button)
		}
	}
	h.Key(0, ui.KeyEnter)
	want := editabletext.Change{ID: "thread-2/title", Revision: 3, Value: "new draft"}
	if len(f.changes) != 1 || f.changes[0] != want {
		t.Fatalf("subsequent confirmation = %+v", f.changes)
	}
}

func TestReaderClickBeforeEnabledPaint(t *testing.T) {
	f, h := setup(t)
	disabled := ui.NewSignal(true)
	f.root.Disabled(disabled)
	h.Frame()
	p := h.MustFind("Second").Center()
	disabled.Set(false)
	h.ClickAt(p)
	if !f.state[1].Editing() {
		t.Fatal("previous paint blocked the enabled reader")
	}
}
