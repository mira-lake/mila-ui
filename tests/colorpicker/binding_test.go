package colorpicker_test

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/colorpicker"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func pickerPart(t *testing.T, tt *ui.Tester, role ui.Role, name string) ui.AccessInfo {
	t.Helper()
	node, ok := tt.AccessByRole(role, name)
	if !ok {
		t.Fatalf("missing %v %q", role, name)
	}
	return node
}

func TestRebindingDuringDragCancelsCapture(t *testing.T) {
	for _, slider := range []string{"Saturation and brightness", "Hue", "Opacity"} {
		for _, binding := range []string{"different-value", "same-value"} {
			t.Run(slider+"/"+binding, func(t *testing.T) {
				state := colorpicker.State{Open: true}
				a, b := ui.Hex("#3B82F6"), ui.Hex("#EF4444")
				originalA := a
				target := &a
				changes := make(map[*ui.Color]int)
				tt := ui.NewTester(func(c *ui.Context) {
					bound := target
					colorpicker.ColorPicker(c, &state, bound, colorpicker.Options{
						ReduceMotion: true, OnChange: func(ui.Color) { changes[bound]++ },
					})
				}, 420, 560)
				tt.SetLocale("en")
				box := pickerPart(t, tt, ui.RoleSlider, slider).Bounds
				x, y := box.X+box.W*0.2, box.Y+box.H/2
				tt.Press(x, y)
				if a == originalA || changes[&a] == 0 {
					t.Fatalf("press did not edit first binding: %v, changes=%v", a, changes)
				}
				held, firstChanges := a, changes[&a]
				if binding == "same-value" {
					b = a
				}
				originalB := b
				target = &b
				tt.Frame()
				x = box.X + box.W*0.8
				tt.Move(x, y)
				tt.Release(x, y)
				if a != held || changes[&a] != firstChanges || b != originalB || changes[&b] != 0 {
					t.Fatalf("retired drag edited a binding: a=%v b=%v changes=%v", a, b, changes)
				}
				tt.ClickAt(x, y)
				if b == originalB || changes[&b] != 1 || a != held || changes[&a] != firstChanges {
					t.Fatalf("fresh input: a=%v b=%v changes=%v", a, b, changes)
				}
			})
		}
	}
}

func TestRebindingRetiresFocusedDraft(t *testing.T) {
	for _, hex := range []string{"#3B82F6", "#EF4444"} {
		t.Run(hex, func(t *testing.T) {
			state := colorpicker.State{Open: true}
			state.SetDraft("pending")
			a, b := ui.Hex("#3B82F6"), ui.Hex(hex)
			target := &a
			changes := 0
			tt := ui.NewTester(func(c *ui.Context) {
				colorpicker.ColorPicker(c, &state, target, colorpicker.Options{
					ReduceMotion: true, OnChange: func(ui.Color) { changes++ },
				})
			}, 420, 560)
			tt.SetLocale("en")
			if !state.Invalid() || state.Draft() != "pending" {
				t.Fatal("first mount discarded the caller's pending draft")
			}
			if err := tt.Click("Color value"); err != nil {
				t.Fatal(err)
			}
			tt.Key(ui.Ctrl, ui.KeyA)
			tt.Type("not-a-color")
			if !state.Invalid() || !tt.Focused("Color value") {
				t.Fatal("expected a focused invalid editor")
			}
			target = &b
			tt.Frame()
			tt.Type("abc")
			editor := pickerPart(t, tt, ui.RoleTextField, "Color value")
			if editor.Focused || editor.Invalid || editor.Value != hex || state.Invalid() || state.Draft() != hex || changes != 0 {
				t.Fatalf("after rebind: editor=%+v draft=%q changes=%d", editor, state.Draft(), changes)
			}
			if err := tt.Click("Color value"); err != nil {
				t.Fatal(err)
			}
			tt.Key(ui.Ctrl, ui.KeyA)
			tt.Type("#123456")
			if b != ui.Hex("#123456") || a != ui.Hex("#3B82F6") || changes != 1 {
				t.Fatalf("new editor: a=%v b=%v changes=%d", a, b, changes)
			}
		})
	}
}

func TestPickerUsesWindowAppearanceForTriggerPopupAndMenu(t *testing.T) {
	adopted := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	foreign := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight, HighContrast: true, OverlayOpacity: .4})
	state := colorpicker.State{}
	value := ui.Oklch(.75, .35, 145).Alpha(.5)
	original := value
	appearance := foreign
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(adopted.Theme)
		colorpicker.ColorPicker(c, &state, &value, colorpicker.Options{
			Label: "Accent", Appearance: appearance, ReduceMotion: true,
			Swatches: []ui.Color{value}, OnSwatchesChange: func([]ui.Color) {},
		})
	}, 420, 560)
	tt.SetLocale("en")

	checkFace := func(role ui.Role, name string, inset float32, want ui.Color) {
		t.Helper()
		box := pickerPart(t, tt, role, name).Bounds
		img := tt.Image()
		got := img.RGBAAt(int(math.Round(float64(box.X+box.W)))-int(inset), int(box.Y+box.H/2))
		if got.R != want.R || got.G != want.G || got.B != want.B || got.A != 255 {
			t.Fatalf("%v at inset %v = %v, want %v", role, inset, got, want)
		}
	}
	openMenu := func() {
		t.Helper()
		if err := tt.RightClick("Select swatch " + colorpicker.FormatColor(value, colorpicker.FormatHex)); err != nil {
			t.Fatal(err)
		}
	}
	window := theme.TokensFor(adopted.Theme)
	checkFace(ui.RoleColorWell, "Accent", 6, window.Action.Secondary)
	state.Open = true
	tt.Frame()
	checkFace(ui.RolePopup, "Accent", 4, window.Surface.Overlay)
	openMenu()
	checkFace(ui.RoleMenu, "", 3, window.Surface.Overlay)
	checkFace(ui.RoleMenu, "", 1, window.Border.Floating)

	tt.Key(0, ui.KeyEscape)
	adopted = theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark, HighContrast: true})
	adopted.Overlay = ui.RGB(75, 55, 78)
	appearance = adopted
	tt.Frame()
	checkFace(ui.RolePopup, "Accent", 4, adopted.Overlay)
	openMenu()
	checkFace(ui.RoleMenu, "", 3, adopted.Overlay)
	checkFace(ui.RoleMenu, "", 1, theme.TokensForAppearance(adopted).Border.Control)
	if opacity := pickerPart(t, tt, ui.RoleSlider, "Opacity").Value; value != original || opacity != "50%" {
		t.Fatalf("rendering translucent wide-gamut color: value=%v opacity=%s", value, opacity)
	}
}

func TestChannelSlidersMirrorPointerAndShiftArrows(t *testing.T) {
	state := colorpicker.State{Open: true}
	value := ui.Hex("#FF0000")
	tt := ui.NewTester(func(c *ui.Context) {
		colorpicker.ColorPicker(c, &state, &value, colorpicker.Options{ReduceMotion: true})
	}, 420, 560)
	tt.SetLocale("en")
	tt.SetDirection(ui.RightToLeft)
	for _, tc := range []struct{ name, end, stepped string }{
		{"Hue", "360°", "350°"}, {"Opacity", "100%", "90%"},
	} {
		box := pickerPart(t, tt, ui.RoleSlider, tc.name).Bounds
		tt.ClickAt(box.X+2, box.Y+box.H/2)
		if got := pickerPart(t, tt, ui.RoleSlider, tc.name).Value; got != tc.end {
			t.Fatalf("RTL %s left edge = %s, want %s", tc.name, got, tc.end)
		}
		tt.Key(ui.Shift, ui.KeyRight)
		if got := pickerPart(t, tt, ui.RoleSlider, tc.name).Value; got != tc.stepped {
			t.Fatalf("RTL %s Shift+Right = %s, want %s", tc.name, got, tc.stepped)
		}
		tt.Key(ui.Shift, ui.KeyLeft)
		if got := pickerPart(t, tt, ui.RoleSlider, tc.name).Value; got != tc.end {
			t.Fatalf("RTL %s Shift+Left = %s, want %s", tc.name, got, tc.end)
		}
	}
}
