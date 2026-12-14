package colorpicker_test

import (
	"math"
	"runtime"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/colorpicker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func pickerPart(t *testing.T, tt *testkit.Harness, role ui.AccessRole, name string) ui.AccessInfo {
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
				state := colorpicker.NewState(true, colorpicker.FormatHex)
				a := ui.NewSignal(s.Hex("#3B82F6"))
				b := ui.NewSignal(s.Hex("#EF4444"))
				originalA := a.Peek()
				target := ui.NewSignal(a)
				changes := make(map[*ui.Signal[s.Color]]int)
				tt := testkit.New(t, func() {
					ui.DynamicOn(target.Get, func(col *ui.Signal[s.Color]) {
						colorpicker.ColorPicker(state, col, colorpicker.Options{
							OnChange: func(s.Color) { changes[col]++ },
						})
					})
				}, testkit.WithSize(420, 560), testkit.WithReduceMotion(true))
				tt.SetLocale("en")
				box := pickerPart(t, tt, ui.RoleSlider, slider).Bounds
				pt1 := ui.Point{X: box.X + box.W*0.2, Y: box.Y + box.H/2}
				tt.Press(pt1, 0)
				if a.Peek() == originalA || changes[a] == 0 {
					t.Fatalf("press did not edit first binding: %v, changes=%v", a.Peek(), changes)
				}
				held, firstChanges := a.Peek(), changes[a]
				if binding == "same-value" {
					b.Set(a.Peek())
				}
				originalB := b.Peek()
				target.Set(b)
				tt.Frame()
				pt2 := ui.Point{X: box.X + box.W*0.8, Y: box.Y + box.H/2}
				tt.MoveTo(pt2)
				tt.Release(pt2)
				if a.Peek() != held || changes[a] != firstChanges || b.Peek() != originalB || changes[b] != 0 {
					t.Fatalf("retired drag edited a binding: a=%v b=%v changes=%v", a.Peek(), b.Peek(), changes)
				}
				tt.ClickAt(pt2)
				if b.Peek() == originalB || changes[b] != 1 || a.Peek() != held || changes[a] != firstChanges {
					t.Fatalf("fresh input: a=%v b=%v changes=%v", a.Peek(), b.Peek(), changes)
				}
			})
		}
	}
}

func TestRebindingRetiresFocusedDraft(t *testing.T) {
	for _, hex := range []string{"#3B82F6", "#EF4444"} {
		t.Run(hex, func(t *testing.T) {
			state := colorpicker.NewState(true, colorpicker.FormatHex)
			state.SetDraft("pending")
			a := ui.NewSignal(s.Hex("#3B82F6"))
			b := ui.NewSignal(s.Hex(hex))
			target := ui.NewSignal(a)
			changes := 0
			tt := testkit.New(t, func() {
				ui.DynamicOn(target.Get, func(col *ui.Signal[s.Color]) {
					colorpicker.ColorPicker(state, col, colorpicker.Options{
						OnChange: func(s.Color) { changes++ },
					})
				})
			}, testkit.WithSize(420, 560), testkit.WithReduceMotion(true))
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
			target.Set(b)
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
			if b.Peek() != s.Hex("#123456") || a.Peek() != s.Hex("#3B82F6") || changes != 1 {
				t.Fatalf("new editor: a=%v b=%v changes=%d", a.Peek(), b.Peek(), changes)
			}
		})
	}
}

func TestPickerUsesWindowAppearanceForTriggerPopupAndMenu(t *testing.T) {
	adopted := ui.NewSignal(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
	state := &colorpicker.State{}
	original := s.Oklch(.75, .35, 145).Alpha(.5)
	value := ui.NewSignal(original)
	tt := testkit.New(t, func() {
		theme.AdoptAppearance(adopted)
		colorpicker.ColorPicker(state, value, colorpicker.Options{
			Label:            prop.Str("Accent"),
			Swatches:         func() []s.Color { return []s.Color{value.Get()} },
			OnSwatchesChange: func([]s.Color) {},
		})
	}, testkit.WithSize(420, 560), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	checkFace := func(role ui.AccessRole, name string, inset float32, want s.Color) {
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
		if err := tt.RightClick("Select swatch " + colorpicker.FormatColor(value.Peek(), colorpicker.FormatHex)); err != nil {
			t.Fatal(err)
		}
	}
	window := adopted.Peek().Tokens()
	checkFace(ui.RoleColorWell, "Accent", 6, window.Action.Secondary)
	state.SetOpen(true)
	tt.Frame()
	checkFace(ui.RolePopup, "Accent", 4, window.Surface.Overlay)
	openMenu()
	checkFace(ui.RoleMenu, "", 3, window.Surface.Overlay)
	checkFace(ui.RoleMenu, "", 1, window.Border.Floating)

	tt.Key(0, ui.KeyEscape)
	hcApp := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark, HighContrast: true})
	hcApp.Overlay = s.RGB(75, 55, 78)
	adopted.Set(hcApp)
	tt.Frame()
	checkFace(ui.RolePopup, "Accent", 4, hcApp.Overlay)
	openMenu()
	checkFace(ui.RoleMenu, "", 3, hcApp.Overlay)
	checkFace(ui.RoleMenu, "", 1, hcApp.Tokens().Border.Control)
	if opacity := pickerPart(t, tt, ui.RoleSlider, "Opacity").Value; value.Peek() != original || opacity != "50%" {
		t.Fatalf("rendering translucent wide-gamut color: value=%v opacity=%s", value.Peek(), opacity)
	}
}

func TestChannelSlidersMirrorPointerAndShiftArrows(t *testing.T) {
	state := colorpicker.NewState(true, colorpicker.FormatHex)
	value := ui.NewSignal(s.Hex("#FF0000"))
	tt := testkit.New(t, func() {
		colorpicker.ColorPicker(state, value, colorpicker.Options{})
	}, testkit.WithSize(420, 560), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.SetDirection(ui.RightToLeft)
	for _, tc := range []struct{ name, end, stepped string }{
		{"Hue", "360°", "350°"}, {"Opacity", "100%", "90%"},
	} {
		box := pickerPart(t, tt, ui.RoleSlider, tc.name).Bounds
		tt.ClickAt(ui.Point{X: box.X + 2, Y: box.Y + box.H/2})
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

func TestColorPickerCallerObserveInputDoesNotBreakMouseOpen(t *testing.T) {
	state := &colorpicker.State{}
	col := ui.NewSignal(s.Hex("#3B82F6"))
	callerObserved := 0

	tt := testkit.New(t, func() {
		colorpicker.ColorPicker(state, col, colorpicker.Options{
			Label: prop.Str("Accent"),
		}).ObserveInput(func(ev ui.InputEvent) {
			if ev.Kind == ui.InputPointerUp {
				callerObserved++
			}
		})
	}, testkit.WithSize(420, 560), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	trig := pickerPart(t, tt, ui.RoleColorWell, "Accent")
	tt.ClickAt(trig.Bounds.Center())
	tt.Frame()
	if !state.Open() || callerObserved != 1 {
		t.Fatalf("caller ObserveInput broke ColorPicker mouse open: open=%v callerObserved=%d", state.Open(), callerObserved)
	}
}

func TestColorPickerNilSignalLockoutAndCallerDisabled(t *testing.T) {
	state := &colorpicker.State{}
	callerDis := ui.NewSignal(false)

	tt := testkit.New(t, func() {
		ui.Row().Style(s.Gap(8)).Children(func() {
			ui.Button("Before")
			colorpicker.ColorPicker(state, nil, colorpicker.Options{
				Label: prop.Str("Missing Color"),
			}).Disabled(callerDis)
			ui.Button("After")
		})
	}, testkit.WithSize(480, 160), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	trig := pickerPart(t, tt, ui.RoleColorWell, "Missing Color")
	if !trig.Disabled {
		t.Fatalf("nil-color ColorPicker not announced disabled: %+v", trig)
	}
	if err := tt.Focus("Before"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("After") {
		t.Fatal("Tab did not skip nil-color ColorPicker")
	}
	tt.ClickAt(trig.Bounds.Center())
	tt.Frame()
	if state.Open() {
		t.Fatal("clicking nil-color ColorPicker opened popover")
	}
	if got := tt.StaticEffects(); len(got) != 0 {
		t.Fatalf("nil-color ColorPicker triggered static effects: %v", got)
	}
}

func TestColorPickerRebindAfterOldSignalGCResetsStaleDraft(t *testing.T) {
	state := colorpicker.NewState(true, colorpicker.FormatHex)
	mounted := ui.NewSignal(true)
	var currentSig *ui.Signal[s.Color]
	mountA := func() {
		currentSig = ui.NewSignal(s.Hex("#3B82F6"))
	}
	mountA()

	tt := testkit.New(t, func() {
		ui.Show(mounted, func() {
			colorpicker.ColorPicker(state, currentSig, colorpicker.Options{
				Label: prop.Str("Brand"),
			})
		})
	}, testkit.WithSize(420, 560), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	if err := tt.Click("Color value"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("stale-draft")
	if !state.Invalid() || state.Draft() != "stale-draft" {
		t.Fatalf("expected invalid stale-draft, got invalid=%v draft=%q", state.Invalid(), state.Draft())
	}

	// Unmount and drop all strong references to the original signal, then GC.
	mounted.Set(false)
	currentSig = nil
	tt.Frame()
	for range 3 {
		runtime.GC()
	}

	// Remount onto a brand new signal carrying the SAME initial sRGB color.
	currentSig = ui.NewSignal(s.Hex("#3B82F6"))
	mounted.Set(true)
	tt.Frame()
	if state.Invalid() || state.Draft() != "#3B82F6" {
		t.Fatalf("remount after GC of old signal kept stale draft: invalid=%v draft=%q", state.Invalid(), state.Draft())
	}
}
