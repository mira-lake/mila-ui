package colorpicker_test

import (
	"fmt"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/colorpicker"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func newSizedSwatchHost(t *testing.T, width, height float32, swatches []s.Color) *swatchHost {
	h := &swatchHost{
		state:    colorpicker.NewState(true, colorpicker.FormatHex),
		color:    ui.NewSignal(s.Hex("#123456")),
		swatches: ui.NewSignalFunc(slices.Clone(swatches), slices.Equal),
		max:      ui.NewSignal(0),
		readOnly: ui.NewSignal(false),
		disabled: ui.NewSignal(false),
		hidden:   ui.NewSignal(false),
	}
	h.tt = testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(8)).Disabled(h.disabled).Hidden(h.hidden).Children(func() {
			ui.DynamicOn(h.max.Get, func(maxN int) {
				colorpicker.ColorPicker(h.state, h.color, colorpicker.Options{
					Label:       prop.Str("Accent"),
					ReadOnly:    h.readOnly.Get,
					Swatches:    h.swatches.Get,
					MaxSwatches: maxN,
					OnChange:    func(s.Color) { h.changes++ },
					OnSwatchesChange: func(next []s.Color) {
						h.proposals++
						if !h.reject {
							h.swatches.Set(next)
						}
					},
				})
			})
		})
	}, testkit.WithSize(width, height), testkit.WithReduceMotion(true))
	h.tt.SetLocale("en")
	h.tt.Frame()
	return h
}

func TestWrappedSwatchGrid2DDragAndVerticalBounds(t *testing.T) {
	palette := []s.Color{
		s.Hex("#E11D48"),
		s.Hex("#EA580C"),
		s.Hex("#CA8A04"),
		s.Hex("#16A34A"),
		s.Hex("#0284C7"),
		s.Hex("#4F46E5"),
		s.Hex("#9333EA"),
	}

	t.Run("row0-to-row1-col0", func(t *testing.T) {
		h := newSizedSwatchHost(t, 240, 560, palette)
		p0 := swatchCenter(t, h.tt, palette[0], 0)
		p5 := swatchCenter(t, h.tt, palette[5], 0)
		if p5.Y <= p0.Y+20 {
			t.Fatalf("expected wrapped 2nd row at 240 DIP width: p0=%+v p5=%+v", p0, p5)
		}
		h.tt.Press(p0, 0)
		h.tt.MoveTo(p5)
		h.tt.Release(p5)
		want := []s.Color{palette[1], palette[2], palette[3], palette[4], palette[5], palette[0], palette[6]}
		if !slices.Equal(h.swatches.Peek(), want) {
			t.Fatalf("row0->row1 col0 got %v, want %v", h.swatches.Peek(), want)
		}
	})

	t.Run("row0-to-row1-col1", func(t *testing.T) {
		h := newSizedSwatchHost(t, 240, 560, palette)
		p0 := swatchCenter(t, h.tt, palette[0], 0)
		p6 := swatchCenter(t, h.tt, palette[6], 0)
		if p6.Y <= p0.Y+20 {
			t.Fatalf("expected wrapped 2nd row at 240 DIP width: p0=%+v p6=%+v", p0, p6)
		}
		h.tt.Press(p0, 0)
		h.tt.MoveTo(p6)
		h.tt.Release(p6)
		want := []s.Color{palette[1], palette[2], palette[3], palette[4], palette[5], palette[6], palette[0]}
		if !slices.Equal(h.swatches.Peek(), want) {
			t.Fatalf("row0->row1 col1 got %v, want %v", h.swatches.Peek(), want)
		}
	})

	t.Run("rtl-wrapped", func(t *testing.T) {
		h := newSizedSwatchHost(t, 240, 560, palette)
		h.tt.SetDirection(ui.RightToLeft)
		h.tt.Frame()
		p0 := swatchCenter(t, h.tt, palette[0], 0)
		p1 := swatchCenter(t, h.tt, palette[1], 0)
		p6 := swatchCenter(t, h.tt, palette[6], 0)
		if p0.X <= p1.X || p6.Y <= p0.Y+20 {
			t.Fatalf("expected RTL wrapped layout: p0=%+v p1=%+v p6=%+v", p0, p1, p6)
		}
		h.tt.Press(p0, 0)
		h.tt.MoveTo(p6)
		h.tt.Release(p6)
		want := []s.Color{palette[1], palette[2], palette[3], palette[4], palette[5], palette[6], palette[0]}
		if !slices.Equal(h.swatches.Peek(), want) {
			t.Fatalf("RTL wrapped drag got %v, want %v", h.swatches.Peek(), want)
		}
	})

	t.Run("vertical-escape-no-reorder", func(t *testing.T) {
		h := newSizedSwatchHost(t, 240, 560, palette)
		p0 := swatchCenter(t, h.tt, palette[0], 0)
		farAbove := ui.Point{X: p0.X + 58, Y: p0.Y - 190}
		h.tt.Press(p0, 0)
		h.tt.MoveTo(farAbove)
		h.tt.Release(farAbove)
		if h.proposals != 0 || !slices.Equal(h.swatches.Peek(), palette) || h.changes != 0 {
			t.Fatalf("vertical escape triggered mutation: proposals=%d changes=%d order=%v", h.proposals, h.changes, h.swatches.Peek())
		}
	})

	t.Run("fast-cross-slot-matches-smooth-drag", func(t *testing.T) {
		// Jump directly from slot 0 to 7 DIP left of slot 2 center; must land on slot 2
		// identically to dragging smoothly through slot 1.
		hFast := newSwatchHost(t, palette[:5])
		p0 := swatchCenter(t, hFast.tt, palette[0], 0)
		p2 := swatchCenter(t, hFast.tt, palette[2], 0)
		target := ui.Point{X: p2.X - 7, Y: p0.Y}
		hFast.tt.Press(p0, 0)
		hFast.tt.MoveTo(target)
		hFast.tt.Release(target)

		hSmooth := newSwatchHost(t, palette[:5])
		s0 := swatchCenter(t, hSmooth.tt, palette[0], 0)
		s1 := swatchCenter(t, hSmooth.tt, palette[1], 0)
		s2 := swatchCenter(t, hSmooth.tt, palette[2], 0)
		smoothTarget := ui.Point{X: s2.X - 7, Y: s0.Y}
		hSmooth.tt.Press(s0, 0)
		hSmooth.tt.MoveTo(s1)
		hSmooth.tt.MoveTo(smoothTarget)
		hSmooth.tt.Release(smoothTarget)

		want := []s.Color{palette[1], palette[2], palette[0], palette[3], palette[4]}
		if !slices.Equal(hFast.swatches.Peek(), want) || !slices.Equal(hSmooth.swatches.Peek(), want) {
			t.Fatalf("fast=%v smooth=%v, both want %v", hFast.swatches.Peek(), hSmooth.swatches.Peek(), want)
		}
	})
}

func TestSwatchDragSyncsAfterHostReorderAndKeyboardInterleaving(t *testing.T) {
	r, g, b := s.Hex("#FF0000"), s.Hex("#00FF00"), s.Hex("#0000FF")

	t.Run("host-reorders-after-layout", func(t *testing.T) {
		h := newSwatchHost(t, []s.Color{r, g, b})
		redPt := swatchCenter(t, h.tt, r, 0)
		h.tt.Press(redPt, 0)

		// Host updates swatches and layout commits so blue visibly occupies slot 1.
		h.swatches.Set([]s.Color{r, b, g})
		h.tt.Frame()
		h.tt.Frame()

		bluePt := swatchCenter(t, h.tt, b, 0)
		h.tt.MoveTo(bluePt)
		h.tt.Release(bluePt)

		want := []s.Color{b, r, g}
		if !slices.Equal(h.swatches.Peek(), want) {
			t.Fatalf("drag after settled host reorder got %v, want %v", h.swatches.Peek(), want)
		}
	})

	t.Run("alt-right-cancels-pointer-drag", func(t *testing.T) {
		h := newSwatchHost(t, []s.Color{r, g, b})
		redPt := swatchCenter(t, h.tt, r, 0)
		bluePt := swatchCenter(t, h.tt, b, 0)

		h.tt.Press(redPt, 0)
		h.tt.Key(ui.Alt, ui.KeyRight)
		if wantMid := []s.Color{g, r, b}; !slices.Equal(h.swatches.Peek(), wantMid) {
			t.Fatalf("Alt+Right order = %v, want %v", h.swatches.Peek(), wantMid)
		}
		h.tt.MoveTo(bluePt)
		h.tt.Release(bluePt)
		wantAfter := []s.Color{g, r, b}
		if !slices.Equal(h.swatches.Peek(), wantAfter) {
			t.Fatalf("pointer release after keyboard reorder mutated order to %v, want %v", h.swatches.Peek(), wantAfter)
		}
	})
}

func TestKeyboardAddSwatchAtMaxMovesFocusToNewTile(t *testing.T) {
	base := []s.Color{
		s.Hex("#E11D48"),
		s.Hex("#EA580C"),
		s.Hex("#CA8A04"),
		s.Hex("#16A34A"),
		s.Hex("#0284C7"),
		s.Hex("#4F46E5"),
	}

	t.Run("adopted-at-max", func(t *testing.T) {
		h := newSwatchHost(t, base)
		h.color.Set(s.Hex("#9333EA"))
		h.tt.Frame()
		if err := h.tt.Focus("Save current color"); err != nil {
			t.Fatal(err)
		}
		h.tt.Key(0, ui.KeyEnter)
		h.tt.Frame()
		if len(h.swatches.Peek()) != 7 {
			t.Fatalf("expected 7 swatches after add, got %d", len(h.swatches.Peek()))
		}
		if _, hasAdd := h.tt.AccessByRole(ui.RoleButton, "Save current color"); hasAdd {
			t.Fatal("Add button remained mounted at MaxSwatches")
		}
		if !h.tt.Focused("Select swatch #9333EA") {
			t.Fatal("focus was lost instead of moving to the newly added swatch")
		}
	})

	t.Run("rejected-at-max", func(t *testing.T) {
		h := newSwatchHost(t, base)
		h.reject = true
		h.color.Set(s.Hex("#9333EA"))
		h.tt.Frame()
		if err := h.tt.Focus("Save current color"); err != nil {
			t.Fatal(err)
		}
		h.tt.Key(0, ui.KeyEnter)
		h.tt.Frame()
		if !h.tt.Focused("Save current color") {
			t.Fatal("Add button lost focus when host rejected swatch add")
		}
	})

	t.Run("below-max-keeps-add-focus", func(t *testing.T) {
		h := newSwatchHost(t, base[:5])
		h.color.Set(s.Hex("#9333EA"))
		h.tt.Frame()
		if err := h.tt.Focus("Save current color"); err != nil {
			t.Fatal(err)
		}
		h.tt.Key(0, ui.KeyEnter)
		h.tt.Frame()
		if len(h.swatches.Peek()) != 6 || !h.tt.Focused("Save current color") {
			t.Fatalf("below max add: len=%d addFocused=%v", len(h.swatches.Peek()), h.tt.Focused("Save current color"))
		}
	})
}

func BenchmarkColorPickerSwatchReorder(b *testing.B) {
	for _, count := range []int{7, 1024} {
		b.Run(fmt.Sprint(count), func(b *testing.B) {
			st := colorpicker.NewState(true, colorpicker.FormatHex)
			col := ui.NewSignal(s.Hex("#112233"))
			orderA := make([]s.Color, count)
			for i := range orderA {
				orderA[i] = s.RGB(uint8(i), uint8(i>>8), 42)
			}
			orderB := slices.Clone(orderA)
			orderB[0], orderB[1] = orderB[1], orderB[0]
			swatches := ui.NewSignalFunc(orderA, slices.Equal)

			tt := testkit.New(b, func() {
				colorpicker.ColorPicker(st, col, colorpicker.Options{
					Swatches:         swatches.Get,
					MaxSwatches:      count + 1,
					OnSwatchesChange: swatches.Set,
				})
			}, testkit.WithSize(440, 580), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()

			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; b.Loop(); i++ {
				if i%2 == 0 {
					swatches.Set(orderB)
				} else {
					swatches.Set(orderA)
				}
				tt.Frame()
			}
		})
	}
}
