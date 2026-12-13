package input_test

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestInputFocusRingOffsetFromOuterBorder(t *testing.T) {
	for _, scale := range []float32{1, 1.5, 2} {
		t.Run(fmt.Sprint(scale), func(t *testing.T) {
			var slot ui.Element
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(20), theme.Style(func(tok *theme.Tokens) s.Attr {
					return s.Background(tok.Surface.Canvas)
				})).Children(func() {
					// A tight slot measures the whole control, including its border.
					slot = ui.Column().Style(s.Width(s.Fill))
					slot.Children(func() {
						input.Input(ui.NewSignal(""), input.Options{Label: prop.Str("Draft")})
					})
				})
			}, testkit.WithMode(theme.AppearanceBlack), testkit.WithSize(320, 100))
			h.SetScale(scale)
			h.Key(0, ui.KeyTab)
			if !h.Focused("Draft") {
				t.Fatal("input did not receive focus")
			}
			checkOuterFocusRing(t, h, slot.Bounds(), scale)
		})
	}
}

func TestCompositeFocusRingOffsetFromOuterBorder(t *testing.T) {
	for _, kind := range []string{"decimal", "number", "auto", "inside", "notch", "code"} {
		for _, scale := range []float32{1, 1.5, 2} {
			t.Run(fmt.Sprintf("%s/%g", kind, scale), func(t *testing.T) {
				label := "Draft"
				if kind == "code" {
					label = "Code, digit 1"
				}
				var slot ui.Element
				h := testkit.New(t, func() {
					ui.Column().Style(s.Size(s.Fill), s.Padding(20), theme.Style(func(tok *theme.Tokens) s.Attr {
						return s.Background(tok.Surface.Canvas)
					})).Children(func() {
						value := ui.NewSignal("1")
						switch kind {
						case "decimal":
							slot = input.DecimalInput(value, input.DecimalInputOptions{Label: prop.Str(label)})
						case "number":
							slot = ui.Column().Style(s.Width(s.Fill))
							slot.Children(func() {
								input.NumberInput(value, input.NumberOptions{Label: prop.Str(label)})
							})
						case "auto":
							slot = input.AutoValue(value, input.AutoValueOptions{Label: prop.Str(label)})
						case "inside", "notch":
							style := input.FloatInside
							if kind == "notch" {
								style = input.FloatNotch
							}
							slot = ui.Column().Style(s.Width(s.Fill))
							slot.Children(func() {
								input.FloatInput(value, input.FloatOptions{Label: prop.Str(label), Style: style})
							})
						case "code":
							input.CodeInput(input.NewCodeInput(2), input.CodeInputOptions{Label: prop.Str("Code")})
						}
					})
				}, testkit.WithMode(theme.AppearanceBlack), testkit.WithSize(320, 120), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.SetScale(scale)
				h.ClickAt(h.MustAccessByRole(ui.RoleTextField, label).Bounds.Center())
				field := h.MustAccessByRole(ui.RoleTextField, label)
				if !field.Focused {
					t.Fatal("input did not receive focus")
				}
				bounds := field.Bounds
				if kind != "code" {
					bounds = slot.Bounds()
				}
				checkOuterFocusRing(t, h, bounds, scale)
			})
		}
	}
}

func checkOuterFocusRing(t *testing.T, h *testkit.Harness, r ui.Rect, scale float32) {
	t.Helper()
	tok := h.Tokens().Peek()
	img := h.Image()
	left, top := int(r.X*scale), int(r.Y*scale)
	right, bottom := int((r.X+r.W)*scale), int((r.Y+r.H)*scale)
	cx, cy := (left+right)/2, (top+bottom)/2
	check := func(x, y int, want s.Color) {
		t.Helper()
		if got := img.RGBAAt(x, y); got != inputColor(want) {
			t.Errorf("pixel (%d,%d) = %v, want %v around %v", x, y, got, inputColor(want), r)
		}
	}
	gap, width := int(tok.Focus.Offset*scale), int(tok.Focus.Width*scale)
	for d := 0; d <= gap+width+1; d++ {
		want := tok.Surface.Canvas
		if d == 0 {
			want = tok.Border.Control
		} else if d > gap && d <= gap+width {
			want = tok.Focus.Ring
		}
		check(cx, top-d, want)
		check(cx, bottom-1+d, want)
		check(left-d, cy, want)
		check(right-1+d, cy, want)
	}
}
