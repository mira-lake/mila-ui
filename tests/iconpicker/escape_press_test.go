package iconpicker_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/iconpicker"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestIconPickerEscapePress(t *testing.T) {
	outer := ui.NewSignal(true)
	v := ui.NewSignal("")
	st := iconpicker.NewState()
	var trig ui.Element
	h := testkit.New(t, func() {
		ui.Dialog(outer, func(ui.Element) {
			trig = iconpicker.Picker(v, st, iconpicker.Options{
				Label: prop.Str("Icon"),
			})
		})
	}, testkit.WithSize(540, 480), testkit.WithReduceMotion(true))
	h.Key(0, ui.KeyEnter)
	if !st.Open.Peek() {
		t.Fatal("expected icon picker to open")
	}
	h.Key(0, ui.KeyDown)

	h.KeyPress(0, ui.KeyEscape)
	h.Advance(500 * time.Millisecond)

	if !outer.Peek() || st.Open.Peek() || !trig.FocusWithin() {
		t.Fatalf("wrong first escape: outer=%t picker=%t triggerFocus=%t", outer.Peek(), st.Open.Peek(), trig.FocusWithin())
	}

	h.KeyRepeat(0, ui.KeyEscape)
	h.KeyRelease(0, ui.KeyEscape)
	h.Advance(time.Second)

	if !outer.Peek() {
		t.Fatal("held Escape repeat closed parent dialog")
	}
	h.Key(0, ui.KeyEnter)
	if !st.Open.Peek() {
		t.Fatal("did not reopen")
	}
	h.Key(0, ui.KeyEscape)
	if st.Open.Peek() || !outer.Peek() {
		t.Fatal("single Escape should dismiss child")
	}
	h.Key(0, ui.KeyEscape)
	if outer.Peek() {
		t.Fatal("fresh Escape did not reach dialog")
	}
}
