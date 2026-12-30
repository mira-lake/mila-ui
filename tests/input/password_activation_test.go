package input_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestPasswordRevealSpaceOwnership(t *testing.T) {
	for _, change := range []string{"remount", "round-trip", "focus", "window"} {
		t.Run(change, func(t *testing.T) {
			type ownerPair struct {
				val *ui.Signal[string]
				rev *ui.Signal[bool]
			}
			a, b := ui.NewSignal("same"), ui.NewSignal("same")
			ra, rb := ui.NewSignal(false), ui.NewSignal(false)
			active := ui.NewSignal(ownerPair{val: a, rev: ra})
			h := testkit.New(t, func() {
				ui.DynamicOn(active.Get, func(p ownerPair) {
					input.PasswordInput(p.val, input.Options{
						Label: prop.Str("Secret"), Reveal: p.rev,
					})
				})
			}, testkit.WithSize(320, 100), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.MustFocus("Show password")
			h.KeyPress(0, ui.KeySpace)
			switch change {
			case "remount":
				active.Set(ownerPair{val: b, rev: rb})
			case "round-trip":
				active.Set(ownerPair{val: b, rev: rb})
				h.Frame()
				active.Set(ownerPair{val: a, rev: ra})
			}
			h.Frame()
			switch change {
			case "focus":
				h.MustFocus("Secret")
				h.KeyRelease(0, ui.KeySpace)
				h.MustFocus("Show password")
			case "window":
				// The key may be released in the other window.
				h.SetFocused(false)
				h.SetFocused(true)
			default:
				h.KeyRepeat(0, ui.KeySpace)
				h.KeyRelease(0, ui.KeySpace)
			}
			if ra.Peek() || rb.Peek() {
				t.Fatalf("old Space press survived: visible=%t/%t", ra.Peek(), rb.Peek())
			}
			if !h.Focused("Show password") {
				h.MustFocus("Show password")
			}
			h.Key(0, ui.KeySpace)
			if !active.Peek().rev.Peek() || ra.Peek() == rb.Peek() {
				t.Fatalf("new Space press missed its owner: visible=%t/%t", ra.Peek(), rb.Peek())
			}
			h.MustClick("Hide password")
			if ra.Peek() || rb.Peek() {
				t.Fatal("click did not restore masking")
			}
		})
	}
}

func TestPasswordRevealRetainsIntent(t *testing.T) {
	for _, action := range []string{"Enter", "pointer", "blur"} {
		t.Run(action, func(t *testing.T) {
			visible := ui.NewSignal(true)
			h := testkit.New(t, func() {
				ed := input.PasswordInput(ui.NewSignal("secret"), input.Options{Label: prop.Str("Secret"), Reveal: visible})
				if action == "blur" {
					ed.Element.OnFocus(func(on bool) {
						if !on {
							visible.Set(false)
						}
					})
				}
			}, testkit.WithSize(320, 100), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.MustFocus("Secret")
			pt := h.MustAccessByRole(ui.RoleButton, "Hide password").Bounds.Center()
			switch action {
			case "Enter":
				h.Key(0, ui.KeyTab)
				h.KeyPress(0, ui.KeyEnter)
				if visible.Peek() {
					t.Fatal("initial Enter did not hide password")
				}
				h.KeyRepeat(0, ui.KeyEnter)
				h.KeyRelease(0, ui.KeyEnter)
			case "pointer":
				h.Press(pt, 0)
				visible.Set(false)
				h.Release(pt)
			case "blur":
				h.ClickAt(pt)
			}
			if visible.Peek() {
				t.Fatal("hide action exposed password")
			}
			h.ClickAt(pt)
			if !visible.Peek() {
				t.Fatal("fresh click did not show password")
			}
			h.ClickAt(pt)
			if visible.Peek() {
				t.Fatal("second click did not hide password")
			}
		})
	}
}
