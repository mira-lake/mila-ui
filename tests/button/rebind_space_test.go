package button_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
)

func TestBindClickRebindSpace(t *testing.T) {
	selected := ui.NewSignal("first")
	var archived []string
	h := testkit.New(t, func() {
		b := button.Button("Archive", button.Options{})
		ui.DynamicOn(selected.Get, func(id string) {
			button.BindClick(b, func() func() bool {
				return func() bool { return id == selected.Peek() }
			}, func() { archived = append(archived, id) })
		})
	})
	h.MustFocus("Archive")
	h.KeyPress(0, ui.KeySpace)
	selected.Set("second")
	h.Frame()
	if !h.Focused("Archive") {
		t.Fatal("button lost focus across rebind")
	}
	h.KeyRelease(0, ui.KeySpace)
	if len(archived) != 0 {
		t.Errorf("stale Space press archived %v", archived)
	}
	h.Key(0, ui.KeySpace)
	if len(archived) != 1 || archived[0] != "second" {
		t.Fatalf("after fresh Space press archived %v", archived)
	}
}
