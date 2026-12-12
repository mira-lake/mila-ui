package input_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/input"
)

func TestFloatAndPasswordRevealSpaceOwnership(t *testing.T) {
	for _, kind := range []string{"float", "password"} {
		for _, change := range []string{"value", "reveal", "both", "round-trip", "focus", "window"} {
			t.Run(kind+"/"+change, func(t *testing.T) {
				a, b := ui.NewSignal("same"), ui.NewSignal("same")
				ra, rb := ui.NewSignal(false), ui.NewSignal(false)
				value, reveal := ui.NewSignal(a), ui.NewSignal(ra)
				h := testkit.New(t, func() {
					if kind == "float" {
						input.FloatInput(nil, input.FloatOptions{
							Label: "Secret", Password: true, ReduceMotion: true,
							ValueFunc: value.Get, RevealFunc: reveal.Get,
						})
					} else {
						input.PasswordInput(nil, input.Options{
							Label: "Secret", ValueFunc: value.Get, RevealFunc: reveal.Get,
						})
					}
				}, testkit.WithSize(320, 100))
				h.SetLocale("en")
				h.MustFocus("Show password")
				h.KeyPress(0, ui.KeySpace)
				switch change {
				case "value":
					value.Set(b)
				case "reveal", "focus", "window":
					reveal.Set(rb)
				case "both", "round-trip":
					value.Set(b)
					reveal.Set(rb)
					if change == "round-trip" {
						h.Frame()
						value.Set(a)
						reveal.Set(ra)
					}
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
				if ra.Peek() || rb.Peek() || !h.Focused("Show password") {
					t.Fatalf("old Space press survived: visible=%t/%t focused=%t", ra.Peek(), rb.Peek(), h.Focused("Show password"))
				}
				h.Key(0, ui.KeySpace)
				if !reveal.Peek().Peek() || ra.Peek() == rb.Peek() {
					t.Fatalf("new Space press missed its owner: visible=%t/%t", ra.Peek(), rb.Peek())
				}
				h.MustClick("Hide password")
				if ra.Peek() || rb.Peek() {
					t.Fatal("click did not restore masking")
				}
			})
		}
	}
}
