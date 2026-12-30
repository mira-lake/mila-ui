package taginput_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/taginput"
)

func TestReadOnlyKeepsFocusInside(t *testing.T) {
	st := taginput.NewState("")
	tags := ui.NewSignalFunc([]string{"A"}, slices.Equal)
	ro := ui.NewSignal(false)
	var before ui.Element
	h := testkit.New(t, func() {
		ui.Shortcut(0, ui.KeyF8, func() { ro.Set(true) })
		ui.Column().Children(func() {
			before = ui.Button("Before")
			taginput.Input(st, tags, taginput.Options{Label: prop.Str("Tags"), ReadOnly: ro.Get})
			ui.Button("After")
		})
	}, testkit.WithSize(460, 380), testkit.WithReduceMotion(true))
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyF8)
	if !h.Focused("Before") {
		t.Fatal("read-only mode took outside focus")
	}
	ro.Set(false)
	h.Frame()
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyTab)
	h.Type("next")
	h.Key(0, ui.KeyEnter)
	if !slices.Equal(tags.Peek(), []string{"A", "next"}) {
		t.Fatal("Enter did not add tag")
	}
	h.Key(0, ui.KeyLeft)
	if h.Focused("Tags") {
		t.Fatal("Left did not focus the chip")
	}
	h.Key(0, ui.KeyF8)
	h.SettleFrames(3)
	if !h.Focused("Tags") {
		t.Fatal("read-only field did not receive focus")
	}
	h.Key(0, ui.KeyTab)
	if !h.Focused("After") {
		t.Fatal("Tab did not advance to the next control")
	}

	ro.Set(false)
	h.Frame()
	h.SetLocale("en")
	h.MustClick("Remove A")
	if !slices.Equal(tags.Peek(), []string{"next"}) || !h.Focused("Tags") {
		t.Fatal("click did not remove the chip and return to the editor")
	}
	// Focus inherits the window's keyboard ring policy.
	before.Focus()
	if !before.Focused() || before.FocusVisible() {
		t.Fatal("pointer action enabled keyboard focus rings")
	}
}
