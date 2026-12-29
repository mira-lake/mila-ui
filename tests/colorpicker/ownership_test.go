package colorpicker_test

import (
	"fmt"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/colorpicker"
)

func TestRejectedSwatchReorderKeepsFocus(t *testing.T) {
	state := colorpicker.NewState(true, colorpicker.FormatHex)
	col := ui.NewSignal(s.Hex("#112233"))
	swatches := ui.NewSignalFunc([]s.Color{col.Peek(), s.Hex("#445566")}, slices.Equal)
	proposals := 0
	tt := testkit.New(t, func() {
		colorpicker.ColorPicker(state, col, colorpicker.Options{
			Swatches:         swatches.Get,
			OnSwatchesChange: func(next []s.Color) { proposals++ },
		})
	}, testkit.WithSize(440, 580), testkit.WithReduceMotion(true))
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
	state := colorpicker.NewState(true, colorpicker.FormatHex)
	original := s.Oklch(0.75, 0.35, 145)
	if original == original.SRGB() {
		t.Fatal("test needs wide-gamut color")
	}
	col := ui.NewSignal(original)
	changes := 0
	tt := testkit.New(t, func() {
		colorpicker.ColorPicker(state, col, colorpicker.Options{
			OnChange: func(s.Color) { changes++ },
			Swatches: staticSwatches(original.SRGB()),
		})
	}, testkit.WithSize(440, 580), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	if err := tt.Click("Select swatch " + colorpicker.FormatColor(original, colorpicker.FormatHex)); err != nil {
		t.Fatal(err)
	}
	if col.Peek() != original || changes != 0 {
		t.Fatalf("selecting the already selected sRGB color lost host color: color=%+v changes=%d", col.Peek(), changes)
	}
	if err := tt.Click("Color value"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type(colorpicker.FormatColor(original, colorpicker.FormatRGB))
	if state.Invalid() || col.Peek() != original || changes != 0 {
		t.Fatalf("equivalent RGB edit: invalid=%t color=%+v changes=%d", state.Invalid(), col.Peek(), changes)
	}
}

func TestResetBeforeMountDoesNotFocusSwatch(t *testing.T) {
	state := colorpicker.NewState(true, colorpicker.FormatHex)
	col := ui.NewSignal(s.Hex("#112233"))
	state.ResetDraft(col.Peek())
	tt := testkit.New(t, func() {
		colorpicker.ColorPicker(state, col, colorpicker.Options{
			Swatches: staticSwatches(col.Peek()),
		})
	}, testkit.WithSize(440, 580), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	if tt.Focused("Select swatch #112233") {
		t.Fatal("resetting a draft before first mount focused a swatch")
	}
}

func TestRejectedSwatchDragCanChooseAnotherDestination(t *testing.T) {
	state := colorpicker.NewState(true, colorpicker.FormatHex)
	col := ui.NewSignal(s.Hex("#112233"))
	swatches := ui.NewSignalFunc([]s.Color{col.Peek(), s.Hex("#445566"), s.Hex("#778899")}, slices.Equal)
	var destinations []int
	tt := testkit.New(t, func() {
		colorpicker.ColorPicker(state, col, colorpicker.Options{
			Swatches: swatches.Get,
			OnSwatchesChange: func(next []s.Color) {
				for i, swatch := range next {
					if swatch == col.Peek() {
						destinations = append(destinations, i)
					}
				}
			},
		})
	}, testkit.WithSize(440, 580), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	swatch, ok := tt.AccessByRole(ui.RoleButton, "Select swatch #112233")
	if !ok {
		t.Fatal("first swatch missing")
	}
	x, y := swatch.Bounds.X+swatch.Bounds.W/2, swatch.Bounds.Y+swatch.Bounds.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.MoveTo(ui.Point{X: x + 34, Y: y})
	tt.Frame()
	tt.MoveTo(ui.Point{X: x + 37, Y: y}) // still targeting the same slot
	tt.MoveTo(ui.Point{X: x + 90, Y: y})
	tt.Release(ui.Point{X: x + 90, Y: y})
	if !slices.Equal(destinations, []int{1, 2}) {
		t.Fatalf("rejected drag proposals = %v, want [1 2]", destinations)
	}
}

func TestHostCanReplaceInteractiveColor(t *testing.T) {
	state := colorpicker.NewState(true, colorpicker.FormatHex)
	original := s.Hex("#112233")
	replacement := s.Hex("#2255CC")
	col := ui.NewSignal(original)
	proposals := 0
	tt := testkit.New(t, func() {
		colorpicker.ColorPicker(state, col, colorpicker.Options{
			OnChange: func(next s.Color) {
				if col.Peek() != next {
					t.Fatalf("callback ran before color adoption: color=%+v, next=%+v", col.Peek(), next)
				}
				proposals++
				col.Set(replacement)
			},
		})
	}, testkit.WithSize(440, 580), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	if err := tt.Click("Color value"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("#ff3300")
	if col.Peek() != replacement || state.Draft() != "#2255CC" || proposals != 1 {
		t.Fatalf("after host replaced text proposal: color=%+v, draft=%q, proposals=%d", col.Peek(), state.Draft(), proposals)
	}
	for _, slider := range []string{"Saturation and brightness", "Hue", "Opacity"} {
		proposals = 0
		node, ok := tt.AccessByRole(ui.RoleSlider, slider)
		if !ok {
			t.Fatalf("%s slider missing", slider)
		}
		pt := ui.Point{X: node.Bounds.X + node.Bounds.W*0.20, Y: node.Bounds.Y + node.Bounds.H/2}
		tt.Press(pt, 0)
		tt.Frame()
		tt.Release(pt)
		if col.Peek() != replacement || state.Draft() != "#2255CC" || proposals != 1 {
			t.Fatalf("%s slider: color=%+v, draft=%q, proposals=%d, want replaced color and one proposal", slider, col.Peek(), state.Draft(), proposals)
		}
		if tt.FrameRequested() || tt.Animating() {
			t.Fatalf("%s slider did not settle after release", slider)
		}
	}
}

func BenchmarkColorPickerWarmFrames(b *testing.B) {
	for _, count := range []int{0, 7, 1024} {
		b.Run(fmt.Sprint(count), func(b *testing.B) {
			state := colorpicker.NewState(count > 0, colorpicker.FormatHex)
			col := ui.NewSignal(s.Hex("#112233"))
			swatches := make([]s.Color, count)
			for i := range swatches {
				swatches[i] = s.RGB(uint8(i), uint8(i>>8), 0)
			}
			tt := testkit.New(b, func() {
				colorpicker.ColorPicker(state, col, colorpicker.Options{
					Swatches: staticSwatches(swatches...),
				})
			}, testkit.WithSize(440, 580), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			b.ReportAllocs()
			for b.Loop() {
				tt.Frame()
			}
		})
	}
}

func TestConsecutiveSwatchSaves(t *testing.T) {
	state := colorpicker.NewState(true, colorpicker.FormatHex)
	col := ui.NewSignal(s.Hex("#112233"))
	var palette []s.Color
	h := testkit.New(t, func() {
		colorpicker.ColorPicker(state, col, colorpicker.Options{Swatches: func() []s.Color { return palette }, OnSwatchesChange: func(next []s.Color) { palette = next }})
	}, testkit.WithSize(440, 580), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	for _, v := range []string{"#112233", "#445566"} {
		col.Set(s.Hex(v))
		h.Frame()
		if err := h.Click("Save current color"); err != nil {
			t.Fatal(err)
		}
	}
	if !slices.Equal(palette, []s.Color{s.Hex("#112233"), s.Hex("#445566")}) {
		t.Fatalf("saved palette=%v", palette)
	}
}

func TestSwatchSaveUnmount(t *testing.T) {
	shown := ui.NewSignal(true)
	state := colorpicker.NewState(true, colorpicker.FormatHex)
	col := ui.NewSignal(s.Hex("#112233"))
	h := testkit.New(t, func() {
		ui.Show(shown, func() {
			colorpicker.ColorPicker(state, col, colorpicker.Options{Swatches: staticSwatches(), MaxSwatches: 1, OnSwatchesChange: func([]s.Color) { shown.Set(false) }})
		})
	}, testkit.WithSize(440, 580), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.MustClick("Save current color")
	if shown.Peek() {
		t.Fatal("save did not unmount picker")
	}
}

func TestColorChangeRebindPreservesNewDraft(t *testing.T) {
	st := colorpicker.NewState(true, colorpicker.FormatHex)
	a, b := ui.NewSignal(s.Hex("#ff0000")), ui.NewSignal(s.Hex("#888888"))
	active := ui.NewSignal(a)
	h := testkit.New(t, func() {
		ui.DynamicOn(active.Get, func(col *ui.Signal[s.Color]) {
			colorpicker.ColorPicker(st, col, colorpicker.Options{OnChange: func(s.Color) { active.Set(b); ui.Flush(); st.SetDraft("new draft") }})
		})
	}, testkit.WithSize(440, 580), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.MustClick("Color value")
	h.Key(ui.Cmd, ui.KeyA)
	h.Type("#00ff00")
	if active.Peek() != b || st.Draft() != "new draft" {
		t.Fatalf("rebound=%t draft=%q", active.Peek() == b, st.Draft())
	}
}

func TestSwatchesReadExternalChanges(t *testing.T) {
	for _, reopen := range []bool{true, false} {
		t.Run(fmt.Sprintf("reopen=%t", reopen), func(t *testing.T) {
			st := colorpicker.NewState(true, colorpicker.FormatHex)
			col := ui.NewSignal(s.Hex("#445566"))
			var palette []s.Color
			h := testkit.New(t, func() {
				colorpicker.ColorPicker(st, col, colorpicker.Options{
					Swatches:         func() []s.Color { return palette },
					OnSwatchesChange: func(next []s.Color) { palette = next },
				})
			}, testkit.WithSize(440, 580), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			if reopen {
				st.SetOpen(false)
				h.Frame()
			}
			palette = []s.Color{s.Hex("#112233")}
			if reopen {
				st.SetOpen(true)
				h.Frame()
				if _, ok := h.AccessByRole(ui.RoleButton, "Select swatch #112233"); !ok {
					t.Error("reopened picker omitted imported swatch")
				}
			}
			h.MustClick("Save current color")
			if !slices.Equal(palette, []s.Color{s.Hex("#112233"), col.Peek()}) {
				t.Fatalf("saved palette=%v", palette)
			}
		})
	}
}

func TestColorChangeUnmountPreservesDraft(t *testing.T) {
	st := colorpicker.NewState(true, colorpicker.FormatHex)
	col := ui.NewSignal(s.Hex("#ff0000"))
	shown := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Show(shown, func() {
			colorpicker.ColorPicker(st, col, colorpicker.Options{OnChange: func(s.Color) {
				shown.Set(false)
				ui.Flush()
				col.Set(s.Hex("#888888"))
				st.SetDraft("keep")
			}})
		})
	}, testkit.WithSize(440, 580), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.MustClick("Color value")
	h.Key(ui.Cmd, ui.KeyA)
	h.Type("#00ff00")
	if shown.Peek() || st.Draft() != "keep" {
		t.Fatalf("shown=%t draft=%q", shown.Peek(), st.Draft())
	}
	// Returning to the original host color is still a change from the edit
	// that closed the picker, even if no frame showed that edit.
	col.Set(s.Hex("#ff0000"))
	shown.Set(true)
	h.Frame()
	if st.Draft() != "#FF0000" {
		t.Fatalf("remounted draft=%q", st.Draft())
	}
}
