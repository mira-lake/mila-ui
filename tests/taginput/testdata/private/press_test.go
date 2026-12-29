package taginput

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
)

func TestChipPointerFocusAndComposition(t *testing.T) {
	ui.TakeTurn(t)
	kb := &tagKeyboard{chips: make(map[tagKey]ui.Element), ime: &imeTracker{}}
	var chip ui.Element
	pressed := ui.NewSignal(false)
	h := ui.NewTester(func() {
		ui.Column().Children(func() {
			kb.input = ui.TextInputBase(ui.NewSignal(""))
			kb.input.Label("Editor")
			chip = ui.Button("Remove")
			kb.bindChip(tagKey{ID: "alpha"}, chip, &tagEdits{canEdit: func() bool { return true }}, ui.NewSignal(false), pressed, new(mount.RowClicks[tagKey]))
		})
	}, 420, 240)
	defer h.Close()
	h.Key(0, ui.KeyTab)
	if !kb.input.FocusVisible() {
		t.Fatal("missing keyboard focus")
	}
	at := chip.Bounds().Center()
	h.Press(at, 0)
	if !chip.Focused() || chip.FocusVisible() {
		t.Error("pointer press kept the keyboard focus ring")
	}
	h.Release(ui.Point{X: 400, Y: 220})
	if err := h.Focus("Editor"); err != nil {
		t.Fatal(err)
	}
	h.Compose("ni", 2)
	h.Press(at, 0)
	if pressed.Peek() || !kb.input.Focused() {
		t.Error("composition allowed chip press feedback")
	}
}
