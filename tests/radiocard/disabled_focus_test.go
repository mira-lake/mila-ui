package radiocard_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/radiocard"
)

func TestDisabledChoiceHandsOffFocus(t *testing.T) {
	sel := ui.NewSignal("A")
	lock := ui.NewSignal(false)
	changes := 0

	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			ui.Button("Before")
			radiocard.RadioCards(sel, func() []radiocard.Option {
				return []radiocard.Option{
					{ID: "A", Label: "A"},
					{ID: "B", Label: "B", Disabled: lock.Get()},
					{ID: "C", Label: "C"},
				}
			}, radiocard.Options{
				OnChange: func(id string) { changes++; lock.Set(id == "B") },
			})
			ui.Button("After")
		})
	}, testkit.WithSize(640, 360), testkit.WithReduceMotion(true))

	h.Key(0, ui.KeyTab)
	if !h.Focused("Before") {
		t.Fatal("expected focus on Before")
	}
	h.Key(0, ui.KeyTab)

	h.Key(0, ui.KeyRight)
	if changes != 1 || !h.MustAccessByRole(ui.RoleRadio, "B").Checked || sel.Peek() != "B" || !h.Focused("C") {
		t.Fatalf("choice=%q, want B with focus on C", sel.Peek())
	}
	h.Key(0, ui.KeyRight)
	if changes != 2 || sel.Peek() != "A" || !h.Focused("A") {
		t.Fatalf("arrow did not resume: %q", sel.Peek())
	}
	h.Key(0, ui.KeyTab)

	if !h.Focused("After") {
		t.Fatal("Tab did not leave group")
	}
	lock.Set(true)
	h.Frame()
	if !h.Focused("After") {
		t.Fatal("disable stole external focus")
	}
	lock.Set(false)
	h.Frame()
	h.MustClick("B")
	if changes != 3 || sel.Peek() != "B" || !h.Focused("C") {
		t.Fatalf("pointer selection=%q, changes=%d", sel.Peek(), changes)
	}
	h.Key(ui.Shift, ui.KeyTab)
	if !h.Focused("Before") {
		t.Fatal("Shift+Tab did not leave group")
	}
}

func TestDisabledChoiceSkipsPeerStillEnabling(t *testing.T) {
	sel, lock := ui.NewSignal("A"), ui.NewSignal(false)
	h := testkit.New(t, func() {
		radiocard.RadioCards(sel, func() []radiocard.Option {
			return []radiocard.Option{
				{ID: "A", Label: "A"},
				{ID: "B", Label: "B", Disabled: lock.Get()},
				{ID: "C", Label: "C", Disabled: !lock.Get()},
			}
		}, radiocard.Options{OnChange: func(string) { lock.Set(true) }})
	}, testkit.WithSize(640, 260))
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyRight)
	if sel.Peek() != "B" || !h.Focused("A") && !h.Focused("C") {
		t.Fatalf("lost focus during availability change, selection=%q", sel.Peek())
	}
}
