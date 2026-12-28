package colorpicker_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/colorpicker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestColorPickerRemovedSwatchPreservesColorDuringExit(t *testing.T) {
	st := colorpicker.NewState(true, colorpicker.FormatHex)
	col := ui.NewSignal(s.RGB(255, 0, 0))
	swatches := ui.NewSignalFunc([]s.Color{s.RGB(255, 0, 0), s.RGB(0, 0, 255)}, nil)

	tt := testkit.New(t, func() {
		ui.Box().Style(s.Padding(24)).Children(func() {
			colorpicker.ColorPicker(st, col, colorpicker.Options{
				Label:    prop.Str("Accent"),
				Swatches: swatches.Get,
				OnSwatchesChange: func(next []s.Color) {
					swatches.Set(next)
				},
			})
		})
	}, testkit.WithSize(420, 520), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")
	tt.Frame()

	redSwatch, ok := tt.AccessByRole(ui.RoleButton, "Select swatch #FF0000")
	if !ok {
		t.Fatalf("red swatch not found; texts=%v", tt.Texts())
	}
	cx := int(redSwatch.Bounds.X + redSwatch.Bounds.W/2)
	cy := int(redSwatch.Bounds.Y + redSwatch.Bounds.H/2)

	swatches.Set([]s.Color{s.RGB(0, 0, 255)})
	tt.Advance(40 * time.Millisecond)
	px := tt.Image().RGBAAt(cx, cy)
	t.Logf("mid-exit pixel at removed red swatch center (%d,%d) = %v", cx, cy, px)
	if int(px.R)-int(px.G) < 30 || int(px.R)-int(px.B) < 30 {
		t.Fatalf("removed red swatch flashed neutral/checkerboard during exit animation: px=%v", px)
	}
}

func TestColorPickerInvalidInputToggleAvoidsRemountChurn(t *testing.T) {
	st := colorpicker.NewState(true, colorpicker.FormatHex)
	col := ui.NewSignal(s.RGB(34, 102, 238))

	tt := testkit.New(t, func() {
		ui.Box().Style(s.Padding(24)).Children(func() {
			colorpicker.ColorPicker(st, col, colorpicker.Options{
				Label: prop.Str("Accent"),
			})
		})
	}, testkit.WithSize(420, 520), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	inputNode, ok := tt.AccessByRole(ui.RoleTextField, "Color value")
	if !ok {
		t.Fatal("color input missing")
	}
	tt.ClickAt(ui.Point{X: inputNode.Bounds.X + inputNode.Bounds.W/2, Y: inputNode.Bounds.Y + inputNode.Bounds.H/2})
	tt.Frame()

	toggle := func() {
		tt.Key(ui.Ctrl, ui.KeyA)
		tt.Type("zzz-invalid")
		tt.Frame()
		tt.Key(ui.Ctrl, ui.KeyA)
		tt.Type("#2266EE")
		tt.Frame()
	}
	toggle()
	allocs := testing.AllocsPerRun(5, toggle)
	t.Logf("invalid/valid toggle allocs=%.0f", allocs)

	// Confirm error message still attaches when invalid and clears when valid.
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("zzz-invalid")
	tt.Frame()
	invNode, ok := tt.AccessByRole(ui.RoleTextField, "Color value")
	if !ok || !invNode.Invalid {
		t.Fatalf("expected invalid text field: ok=%v node=%+v", ok, invNode)
	}
	if len(invNode.ErrorMessage) == 0 && invNode.Description == "" {
		t.Fatalf("expected error relation/description while invalid: %+v", invNode)
	}
	t.Logf("invalid node ErrorMessage=%v Description=%q", invNode.ErrorMessage, invNode.Description)
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("#2266EE")
	tt.Frame()
	validNode, ok := tt.AccessByRole(ui.RoleTextField, "Color value")
	if !ok || validNode.Invalid {
		t.Fatalf("expected valid text field: ok=%v node=%+v", ok, validNode)
	}
	if validNode.Description != "" {
		t.Fatalf("expected cleared error description when valid, got %q", validNode.Description)
	}
	if allocs > 75 {
		t.Fatalf("toggling invalid/valid allocated %.0f allocs per cycle (expected persistent hidden error node without remount churn)", allocs)
	}
}

func TestColorPickerSwatchCompetingPressHijackBlockedAndKeyboardWorks(t *testing.T) {
	st := colorpicker.NewState(true, colorpicker.FormatHex)
	col := ui.NewSignal(s.RGB(255, 0, 0))
	swatches := []s.Color{s.RGB(255, 0, 0), s.RGB(0, 0, 255)}

	tt := testkit.New(t, func() {
		ui.Box().Style(s.Padding(24)).Children(func() {
			colorpicker.ColorPicker(st, col, colorpicker.Options{
				Label:    prop.Str("Accent"),
				Swatches: func() []s.Color { return swatches },
			})
		})
	}, testkit.WithSize(420, 520), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	red, ok := tt.AccessByRole(ui.RoleButton, "Select swatch #FF0000")
	if !ok {
		t.Fatal("red swatch missing")
	}
	blue, ok := tt.AccessByRole(ui.RoleButton, "Select swatch #0000FF")
	if !ok {
		t.Fatal("blue swatch missing")
	}
	pRed := red.Bounds.Center()
	pBlue := blue.Bounds.Center()

	// Left-press Red, right-press Blue (competing capture steal), release Left on Blue:
	// must NOT select Blue.
	tt.Press(pRed, 0)
	tt.PressButton(pBlue, 1, 1)
	tt.Release(pBlue)
	tt.ReleaseButton(pBlue, 1)
	tt.Frame()
	if col.Peek() != s.RGB(255, 0, 0) {
		t.Fatalf("competing secondary press hijack selected swatch: got %v", col.Peek())
	}

	tt.MustFocus("Select swatch #0000FF")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if col.Peek() != s.RGB(0, 0, 255) {
		t.Fatalf("keyboard Enter after competing press did not select blue swatch: got %v", col.Peek())
	}
}

func TestColorPickerScrolledSwatchesRemainVisibleDuringExit(t *testing.T) {
	st := colorpicker.NewState(false, colorpicker.FormatHex)
	col := ui.NewSignal(s.Hex("#2F6BFF"))
	palette := make([]s.Color, 256)
	for i := range palette {
		palette[i] = s.RGB(255, 0, 0)
	}
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
			colorpicker.ColorPicker(st, col, colorpicker.Options{Label: prop.Str("Accent"), Swatches: func() []s.Color { return palette }})
		})
	}, testkit.WithSize(440, 560), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")
	// The first visible row is partially clipped at the intermediate offset.
	for _, dy := range []float32{301, 100000} {
		st.SetOpen(true)
		tt.Advance(time.Second)
		panel := pickerPart(t, tt, ui.RolePopup, "Accent").Bounds
		tt.Scroll(panel.Center(), 0, dy)
		tt.Advance(time.Second)
		st.SetOpen(false)
		tt.Frame()
		px := tt.Image().RGBAAt(int(panel.X)+24, int(panel.Y)+8)
		if int(px.R)-int(px.B) < 100 {
			t.Errorf("scroll %v: top swatch missing during exit, pixel %v", dy, px)
		}
		tt.Advance(time.Second)
	}
}
