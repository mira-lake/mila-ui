package floatinput_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/floatinput"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestFloatRevealSpaceOwnership(t *testing.T) {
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
					floatinput.Input(p.val, floatinput.Options{
						Label: prop.Str("Secret"), Password: true, Reveal: p.rev,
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

func TestFloatRevealPointerOwnership(t *testing.T) {
	for _, gesture := range []string{"transfer", "mixed", "secondary-first", "leave", "remount"} {
		t.Run(gesture, func(t *testing.T) {
			a, b := ui.NewSignal(false), ui.NewSignal(false)
			active := ui.NewSignal(a)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(300), s.Gap(8)).Children(func() {
					ui.Button("Other")
					ui.DynamicOn(active.Get, func(reveal *ui.Signal[bool]) {
						floatinput.Input(ui.NewSignal("secret"), floatinput.Options{Label: prop.Str("Secret"), Password: true, Reveal: reveal})
					})
				})
			}, testkit.WithSize(340, 140), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()
			other := h.MustAccessByRole(ui.RoleButton, "Other").Bounds.Center()
			btn := h.MustAccessByRole(ui.RoleButton, "Show password").Bounds.Center()
			switch gesture {
			case "transfer":
				h.PressButton(other, 0, 1)
				h.PressButton(btn, 1, 1)
			case "mixed":
				h.PressButton(btn, 0, 1)
				h.PressButton(btn, 1, 1)
			case "secondary-first":
				h.PressButton(btn, 1, 1)
				h.PressButton(btn, 0, 1)
			case "leave":
				h.PressButton(btn, 0, 1)
				h.MoveTo(other)
				h.MoveTo(btn)
			case "remount":
				h.PressButton(btn, 0, 1)
				active.Set(b)
				h.Frame()
			}
			h.ReleaseButton(btn, 0)
			if gesture != "leave" && gesture != "remount" {
				h.ReleaseButton(btn, 1)
			}
			h.Frame()
			if a.Peek() || b.Peek() {
				t.Fatal("invalid gesture revealed password")
			}
			h.MustClick("Show password")
			if !active.Peek().Peek() {
				t.Fatal("fresh click did not reveal password")
			}
		})
	}
}

func TestFloatRevealDisabledBeforeRelease(t *testing.T) {
	disabled, reveal := ui.NewSignal(false), ui.NewSignal(false)
	h := testkit.New(t, func() {
		floatinput.Input(ui.NewSignal("secret"), floatinput.Options{Password: true, Reveal: reveal}).Element.Disabled(disabled)
	}, testkit.WithSize(320, 100), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	p := h.MustFind("Show password").Center()
	h.Press(p, 0)
	disabled.Set(true)
	h.Release(p)
	if reveal.Peek() {
		t.Fatal("revealed disabled password")
	}
}

func TestPasswordHeldEnter(t *testing.T) {
	visible := ui.NewSignal(true)
	value := ui.NewSignal("secret")

	h := testkit.New(t, func() {
		floatinput.Input(value, floatinput.Options{
			Label:    prop.Str("Secret"),
			Password: true,
			Reveal:   visible,
		})
	})

	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyTab)
	h.KeyPress(0, ui.KeyEnter)
	if visible.Peek() {
		t.Fatal("hide failed on initial Enter")
	}

	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRelease(0, ui.KeyEnter)
	if visible.Peek() {
		t.Fatal("held Enter repeat revealed password again")
	}
	h.Key(0, ui.KeyEnter)
	if !visible.Peek() {
		t.Fatal("fresh Enter did not reveal password")
	}
}

func TestPasswordHostHideDuringPress(t *testing.T) {
	r := ui.NewSignal(true)
	v := ui.NewSignal("pass")

	h := testkit.New(t, func() {
		floatinput.Input(v, floatinput.Options{
			Password: true,
			Reveal:   r,
		})
	}, testkit.WithSize(360, 140))

	h.SetLocale("en")
	p := h.MustAccessByRole(
		ui.RoleButton, "Hide password",
	).Bounds.Center()

	h.Press(p, 0)
	r.Set(false)
	h.Frame()
	h.Release(p)

	if r.Peek() {
		t.Fatal("Hide revealed the password")
	}
	h.ClickAt(p)
	if !r.Peek() {
		t.Fatal("fresh click did not reveal password")
	}
	h.ClickAt(p)
	if r.Peek() {
		t.Fatal("second click did not hide password")
	}
}
