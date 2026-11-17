package colorpicker_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/colorpicker"
)

func TestRejectedSwatchReorderKeepsFocus(t *testing.T) {
	state := colorpicker.ColorPickerState{Open: true}
	color := ui.Hex("#112233")
	swatches := []ui.Color{color, ui.Hex("#445566")}
	proposals := 0
	tt := ui.NewTester(func(c *ui.Context) {
		colorpicker.ColorPicker(c, &state, &color, colorpicker.ColorPickerOptions{
			Swatches: swatches, ReduceMotion: true,
			OnSwatchesChange: func(next []ui.Color) { proposals++ },
		})
	}, 440, 580)
	tt.SetLocale("en")
	if err := tt.Click("Select swatch #112233"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Alt, ui.KeyRight)
	if proposals != 1 || !tt.Focused("Select swatch #112233") {
		t.Fatalf("after rejected reorder: proposals=%d original focused=%t", proposals, tt.Focused("Select swatch #112233"))
	}
}

func TestNoOpColorEditPreservesHostColor(t *testing.T) {
	state := colorpicker.ColorPickerState{Open: true}
	original := ui.Oklch(0.75, 0.35, 145)
	if original == original.SRGB() {
		t.Fatal("test needs wide-gamut color")
	}
	color := original
	changes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		colorpicker.ColorPicker(c, &state, &color, colorpicker.ColorPickerOptions{
			ReduceMotion: true, OnChange: func(ui.Color) { changes++ },
			Swatches: []ui.Color{original.SRGB()},
		})
	}, 440, 580)
	tt.SetLocale("en")
	if err := tt.Click("Select swatch " + colorpicker.FormatColor(original, colorpicker.FormatHex)); err != nil {
		t.Fatal(err)
	}
	if color != original || changes != 0 {
		t.Fatalf("selecting the already selected sRGB color lost host color: color=%+v changes=%d", color, changes)
	}
	if err := tt.Click("Color value"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type(colorpicker.FormatColor(original, colorpicker.FormatRGB))
	if state.Invalid() || color != original || changes != 0 {
		t.Fatalf("equivalent RGB edit: invalid=%t color=%+v changes=%d", state.Invalid(), color, changes)
	}
}

func TestResetBeforeMountDoesNotFocusSwatch(t *testing.T) {
	state := colorpicker.ColorPickerState{Open: true}
	color := ui.Hex("#112233")
	state.ResetDraft(color)
	tt := ui.NewTester(func(c *ui.Context) {
		colorpicker.ColorPicker(c, &state, &color, colorpicker.ColorPickerOptions{
			Swatches: []ui.Color{color}, ReduceMotion: true,
		})
	}, 440, 580)
	tt.SetLocale("en")
	if tt.Focused("Select swatch #112233") {
		t.Fatal("resetting a draft before first mount focused a swatch")
	}
}

func TestRejectedSwatchDragCanChooseAnotherDestination(t *testing.T) {
	state := colorpicker.ColorPickerState{Open: true}
	color := ui.Hex("#112233")
	swatches := []ui.Color{color, ui.Hex("#445566"), ui.Hex("#778899")}
	var destinations []int
	tt := ui.NewTester(func(c *ui.Context) {
		colorpicker.ColorPicker(c, &state, &color, colorpicker.ColorPickerOptions{
			Swatches: swatches, ReduceMotion: true,
			OnSwatchesChange: func(next []ui.Color) {
				for i, swatch := range next {
					if swatch == color {
						destinations = append(destinations, i)
					}
				}
			},
		})
	}, 440, 580)
	tt.SetLocale("en")
	swatch, ok := tt.AccessByRole(ui.RoleButton, "Select swatch #112233")
	if !ok {
		t.Fatal("first swatch missing")
	}
	x, y := swatch.Bounds.X+swatch.Bounds.W/2, swatch.Bounds.Y+swatch.Bounds.H/2
	tt.Press(x, y)
	tt.Move(x+34, y)
	tt.Frame()
	tt.Move(x+37, y) // still targeting the same slot
	tt.Move(x+90, y)
	tt.Release(x+90, y)
	if !slices.Equal(destinations, []int{1, 2}) {
		t.Fatalf("rejected drag proposals = %v, want [1 2]", destinations)
	}
}

func TestHostCanReplaceInteractiveColor(t *testing.T) {
	state := colorpicker.ColorPickerState{Open: true}
	original := ui.Hex("#112233")
	replacement := ui.Hex("#2255CC")
	color := original
	proposals := 0
	tt := ui.NewTester(func(c *ui.Context) {
		colorpicker.ColorPicker(c, &state, &color, colorpicker.ColorPickerOptions{
			ReduceMotion: true,
			OnChange: func(next ui.Color) {
				if color != next {
					t.Fatalf("callback ran before color adoption: color=%+v, next=%+v", color, next)
				}
				proposals++
				color = replacement
			},
		})
	}, 440, 580)
	tt.SetLocale("en")
	if err := tt.Click("Color value"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("#ff3300")
	if color != replacement || state.Draft() != "#2255CC" || proposals != 1 {
		t.Fatalf("after host replaced text proposal: color=%+v, draft=%q, proposals=%d", color, state.Draft(), proposals)
	}
	for _, slider := range []string{"Saturation and brightness", "Hue", "Opacity"} {
		proposals = 0
		node, ok := tt.AccessByRole(ui.RoleSlider, slider)
		if !ok {
			t.Fatalf("%s slider missing", slider)
		}
		x, y := node.Bounds.X+node.Bounds.W*0.20, node.Bounds.Y+node.Bounds.H/2
		tt.Press(x, y)
		tt.Frame()
		tt.Release(x, y)
		if color != replacement || state.Draft() != "#2255CC" || proposals != 1 {
			t.Fatalf("%s slider: color=%+v, draft=%q, proposals=%d, want replaced color and one proposal", slider, color, state.Draft(), proposals)
		}
		if tt.FramePending() {
			t.Fatalf("%s slider did not settle after release", slider)
		}
	}
}

func BenchmarkColorPickerWarmFrames(b *testing.B) {
	for _, count := range []int{0, 7, 1024} {
		b.Run(fmt.Sprint(count), func(b *testing.B) {
			state := colorpicker.ColorPickerState{Open: count > 0}
			color := ui.Hex("#112233")
			swatches := make([]ui.Color, count)
			for i := range swatches {
				swatches[i] = ui.Color{R: uint8(i), G: uint8(i >> 8), A: 255}
			}
			tt := ui.NewTester(func(c *ui.Context) {
				colorpicker.ColorPicker(c, &state, &color, colorpicker.ColorPickerOptions{
					Swatches: swatches, ReduceMotion: true,
				})
			}, 440, 580)
			tt.SetLocale("en")
			b.ReportAllocs()
			for b.Loop() {
				tt.Frame()
			}
		})
	}
}
