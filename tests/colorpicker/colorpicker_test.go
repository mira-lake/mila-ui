package colorpicker_test

import (
	"image/color"
	"math"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/colorpicker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func staticSwatches(colors ...s.Color) func() []s.Color {
	return func() []s.Color { return colors }
}

func staticBg(c s.Color) func() s.Color {
	return func() s.Color { return c }
}

func TestOpenCloseFocusReturnAndFlushHeaderGeometry(t *testing.T) {
	var state colorpicker.State
	col := ui.NewSignal(s.Hex("#2f6bff"))
	var openEvents []bool

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Children(func() {
			colorpicker.ColorPicker(&state, col, colorpicker.Options{
				Label:        prop.Str("Accent"),
				OnOpenChange: func(open bool) { openEvents = append(openEvents, open) },
			})
		})
	}, testkit.WithSize(420, 520), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")

	well, ok := tt.AccessByRole(ui.RoleColorWell, "Accent")
	if !ok {
		t.Fatal("RoleColorWell trigger not exposed")
	}
	if well.Expanded {
		t.Fatal("expected closed trigger initially")
	}

	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Accent") {
		t.Fatal("trigger is not keyboard focusable")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Advance(time.Second)

	if !state.Open() || !slices.Equal(openEvents, []bool{true}) {
		t.Fatalf("open state=%v events=%v", state.Open(), openEvents)
	}
	popup, ok := tt.AccessByRole(ui.RolePopup, "Accent")
	if !ok {
		t.Fatal("expanded color picker popup not found")
	}
	// Panel attaches below the trigger without covering it or duplicating a header.
	if math.Abs(float64(popup.Bounds.X-well.Bounds.X)) > 2 || popup.Bounds.Y < well.Bounds.Y+well.Bounds.H+4 {
		t.Fatalf("popup bounds %+v not anchored below trigger %+v", popup.Bounds, well.Bounds)
	}
	if _, dup := tt.AccessByRole(ui.RoleButton, "Collapse color picker"); dup {
		t.Fatal("expanded panel should not duplicate the trigger header")
	}

	// Escape with clean canonical draft closes immediately and restores focus to trigger.
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if state.Open() || !slices.Equal(openEvents, []bool{true, false}) {
		t.Fatalf("Escape did not close cleanly: open=%v events=%v", state.Open(), openEvents)
	}
	if !tt.Focused("Accent") {
		t.Fatal("closing popover did not return focus to RoleColorWell trigger")
	}
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("settled closed picker still requests animation frames")
	}
}

func TestOLEDColorPickerUsesShadowFreeFloatingSurface(t *testing.T) {
	backdrop := s.RGB(192, 192, 192)
	var state colorpicker.State
	col := ui.NewSignal(s.Hex("#2f6bff"))
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(16), s.Background(backdrop)).Children(func() {
			colorpicker.ColorPicker(&state, col, colorpicker.Options{
				Label: prop.Str("Accent"),
			})
		})
	}, testkit.WithSize(420, 560), testkit.WithMode(theme.AppearanceBlack), testkit.WithReduceMotion(true))
	closed := tt.Image()
	state.SetOpen(true)
	tt.Frame()
	popup, ok := tt.AccessByRole(ui.RolePopup, "Accent")
	if !ok {
		t.Fatal("open picker popup missing")
	}
	x, y := int(popup.Bounds.X+popup.Bounds.W/2), int(popup.Bounds.Y+popup.Bounds.H+8)
	if want, got := closed.RGBAAt(x, y), tt.Image().RGBAAt(x, y); want.R != backdrop.R || got != want {
		t.Fatalf("pixel below OLED picker = %v, want unchanged backdrop %v at (%d, %d)", got, want, x, y)
	}
}

func TestColorPickerPanelAcrossAppearances(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, highContrast := range []bool{false, true} {
			name := string(mode)
			if highContrast {
				name += "/high-contrast"
			}
			t.Run(name, func(t *testing.T) {
				options := theme.AppearanceOptions{Mode: mode, HighContrast: highContrast}
				if mode == theme.AppearanceBlack {
					options.PanelMaterial = theme.PanelTranslucent
				}
				state := colorpicker.NewState(true, colorpicker.FormatHex)
				value := ui.NewSignal(s.Hex("#2f6bff"))
				tt := testkit.New(t, func() {
					ui.Column().Style(s.Size(s.Fill), s.Padding(16), s.Background(s.Hex("#c0c0c0"))).Children(func() {
						colorpicker.ColorPicker(state, value, colorpicker.Options{
							Label: prop.Str("Accent"),
						})
					})
				}, testkit.WithSize(420, 560), testkit.WithAppearanceOptions(options), testkit.WithReduceMotion(true))
				tt.Frame()
				tok := tt.Tokens().Peek()
				popup, ok := tt.AccessByRole(ui.RolePopup, "Accent")
				if !ok {
					t.Fatal("picker popup missing")
				}
				img := tt.Image()
				x, y := int(popup.Bounds.X), int(popup.Bounds.Y+popup.Bounds.H/2)
				want := tok.Surface.Overlay
				if mode == theme.AppearanceBlack {
					want = s.Hex("#000000")
				}
				if got := img.RGBAAt(x+4, y); got.R != want.R || got.G != want.G || got.B != want.B || got.A != 255 {
					t.Errorf("popup face = %v, want %v", got, want)
				}
				if highContrast {
					want := tok.Border.Floating
					if got := img.RGBAAt(x, y); got.R != want.R || got.G != want.G || got.B != want.B || got.A != 255 {
						t.Errorf("popup perimeter = %v, want %v", got, want)
					}
				}
			})
		}
	}
}

func TestContinuous2DSVSlidersGrayscaleHueRetentionAndFormatCycle(t *testing.T) {
	state := colorpicker.NewState(true, colorpicker.FormatHex)
	col := ui.NewSignal(s.Hex("#2f6bff")) // hue ~223°

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Children(func() {
			colorpicker.ColorPicker(state, col, colorpicker.Options{
				Label: prop.Str("Accent"),
			})
		})
	}, testkit.WithSize(420, 560), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	initialHue := state.Hue()
	if initialHue < 220 || initialHue > 225 {
		t.Fatalf("initial hue = %.2f, want ~223", initialHue)
	}

	sv, ok := tt.AccessByRole(ui.RoleSlider, "Saturation and brightness")
	if !ok {
		t.Fatal("2D SV slider not found")
	}

	// Drag continuously across SV canvas into pure zero-saturation gray (left edge) and pure black (bottom-left).
	tt.Press(ui.Point{X: sv.Bounds.X + sv.Bounds.W*0.8, Y: sv.Bounds.Y + sv.Bounds.H*0.2}, 0)
	tt.MoveTo(ui.Point{X: sv.Bounds.X, Y: sv.Bounds.Y + sv.Bounds.H*0.5})
	cNow := col.Peek()
	if cNow.R != cNow.G || cNow.G != cNow.B {
		t.Fatalf("expected achromatic gray at left edge, got %+v", cNow)
	}
	if math.Abs(state.Hue()-initialHue) > 0.5 {
		t.Fatalf("grayscale drag lost hue: got %.2f, want %.2f", state.Hue(), initialHue)
	}

	// Drag outside bottom-left bounds while still captured -> pure black, hue still retained.
	outPt := ui.Point{X: sv.Bounds.X - 20, Y: sv.Bounds.Y + sv.Bounds.H + 25}
	tt.MoveTo(outPt)
	tt.Release(outPt)
	cNow = col.Peek()
	if cNow.R != 0 || cNow.G != 0 || cNow.B != 0 {
		t.Fatalf("expected pure black at bottom-left capture, got %+v", cNow)
	}
	if math.Abs(state.Hue()-initialHue) > 0.5 {
		t.Fatalf("pure black drag lost hue: got %.2f, want %.2f", state.Hue(), initialHue)
	}

	// Restore chroma via keyboard Shift+Up and Shift+Right on focused SV square: must resume ~223° blue!
	tt.Key(ui.Shift, ui.KeyUp)
	tt.Key(ui.Shift, ui.KeyUp)
	tt.Key(ui.Shift, ui.KeyRight)
	tt.Key(ui.Shift, ui.KeyRight)
	cNow = col.Peek()
	if !(cNow.B > cNow.R && cNow.B > 0) {
		t.Fatalf("restoring S/V after black did not use retained blue hue: %+v (hue %.2f)", cNow, state.Hue())
	}

	// Single-frame ClickAt on Hue and Opacity sliders updates hue and alpha immediately.
	hueNode, ok := tt.AccessByRole(ui.RoleSlider, "Hue")
	if !ok {
		t.Fatal("Hue slider not found")
	}
	tt.ClickAt(ui.Point{X: hueNode.Bounds.X + hueNode.Bounds.W*0.5, Y: hueNode.Bounds.Y + hueNode.Bounds.H*0.5})
	if state.Hue() < 170 || state.Hue() > 190 {
		t.Fatalf("single-frame ClickAt on Hue slider got %.2f, want ~180", state.Hue())
	}
	alphaNode, ok := tt.AccessByRole(ui.RoleSlider, "Opacity")
	if !ok {
		t.Fatal("Opacity slider not found")
	}
	tt.ClickAt(ui.Point{X: alphaNode.Bounds.X + alphaNode.Bounds.W*0.5, Y: alphaNode.Bounds.Y + alphaNode.Bounds.H*0.5})
	if col.Peek().A < 115 || col.Peek().A > 140 {
		t.Fatalf("single-frame ClickAt on Opacity slider got A=%d, want ~128", col.Peek().A)
	}

	col.Set(s.Hex("#2f6bff"))
	tt.Frame()
	hueBeforeCycle := state.Hue()
	for _, wantFmt := range []colorpicker.Format{
		colorpicker.FormatRGB,
		colorpicker.FormatHSL,
		colorpicker.FormatOKLCH,
		colorpicker.FormatHex,
	} {
		if err := tt.Click("Color format"); err != nil {
			t.Fatal(err)
		}
		if state.Format() != wantFmt {
			t.Fatalf("format = %v, want %v", state.Format(), wantFmt)
		}
		if math.Abs(state.Hue()-hueBeforeCycle) > 1e-4 {
			t.Fatalf("format switch %v mutated working hue: %.4f vs %.4f", wantFmt, state.Hue(), hueBeforeCycle)
		}
	}
	if state.Draft() != "#2F6BFF" {
		t.Fatalf("round-trip format cycle draft = %q, want #2F6BFF", state.Draft())
	}
}

func TestTextInputParsingTwoStepEscapeAndPersistenceAcrossEnvironmentChanges(t *testing.T) {
	state := colorpicker.NewState(true, colorpicker.FormatHex)
	col := ui.NewSignal(s.Hex("#2f6bff"))

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Children(func() {
			colorpicker.ColorPicker(state, col, colorpicker.Options{
				Label: prop.Str("Brand token"),
			})
		})
	}, testkit.WithSize(440, 560), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	// Type wide-gamut OKLCH color -> live adopts gamut-mapped sRGB and exposes Clamped feedback.
	if err := tt.Click("Color value"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("oklch(75% 0.38 145 / 80%)")
	if state.Invalid() || !state.Clamped() {
		t.Fatalf("expected valid gamut-clamped OKLCH input, got invalid=%v clamped=%v", state.Invalid(), state.Clamped())
	}
	cNow := col.Peek()
	if cNow.A != 204 || cNow.G < 190 {
		t.Fatalf("unexpected parsed OKLCH color: %+v", cNow)
	}
	committedBeforeInvalid := cNow

	// Enter an invalid draft -> Invalid() becomes true, committed color stays intact.
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("not-a-valid-color")
	if !state.Invalid() || !tt.HasText("Invalid color value. Enter Hex, RGB, HSL, or OKLCH.") {
		t.Fatalf("expected invalid draft feedback; invalid=%v texts=%v", state.Invalid(), tt.Texts())
	}
	if col.Peek() != committedBeforeInvalid {
		t.Fatalf("invalid draft mutated caller color: got %+v, want %+v", col.Peek(), committedBeforeInvalid)
	}

	// Appearance, locale, and viewport width changes must preserve label, committed value, and active draft.
	tt.SetMode(theme.AppearanceDark)
	tt.SetLocale("zh-Hans")
	tt.Resize(268, 520)
	tt.Frame()

	if state.Draft() != "not-a-valid-color" || !state.Invalid() {
		t.Fatalf("draft reset across appearance/locale/width change: draft=%q invalid=%v", state.Draft(), state.Invalid())
	}
	if col.Peek() != committedBeforeInvalid || !tt.HasText("Brand token") || !tt.HasText("颜色值格式无效，请输入有效的 Hex、RGB、HSL 或 OKLCH。") {
		t.Fatalf("label, color, or localized error lost after environment change: color=%+v texts=%v", col.Peek(), tt.Texts())
	}

	// First Escape cancels the invalid draft edit without closing the popover.
	tt.Key(0, ui.KeyEscape)
	if !state.Open() || state.Invalid() || state.Draft() == "not-a-valid-color" {
		t.Fatalf("first Escape should reset draft and keep popover open: open=%v invalid=%v draft=%q", state.Open(), state.Invalid(), state.Draft())
	}

	// Second Escape closes the popover and returns focus to trigger.
	tt.Key(0, ui.KeyEscape)
	if state.Open() || !tt.Focused("Brand token") {
		t.Fatalf("second Escape should close popover and focus trigger: open=%v focused=%v", state.Open(), tt.Focused("Brand token"))
	}

	// Explicit caller color backfill overwrites an active draft directly; SetDraft("") clears directly.
	state.SetOpen(true)
	tt.Frame()
	if err := tt.Click("颜色值"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("#12345")
	if !state.Invalid() {
		t.Fatal("expected #12345 to be invalid")
	}
	col.Set(s.Hex("#d97757"))
	tt.Frame()
	if state.Invalid() || state.Draft() != "#D97757" {
		t.Fatalf("external caller color backfill did not directly overwrite draft: draft=%q invalid=%v", state.Draft(), state.Invalid())
	}
	state.SetDraft("")
	tt.Frame()
	if state.Draft() != "" || !state.Invalid() {
		t.Fatalf("SetDraft(\"\") did not directly clear draft: draft=%q invalid=%v", state.Draft(), state.Invalid())
	}
}

func TestContrastTruthfulnessAndSavedSwatchesLifecycle(t *testing.T) {
	state := colorpicker.NewState(true, colorpicker.FormatHex)
	col := ui.NewSignal(theme.WithAlpha8(s.RGB(47, 107, 255), 204)) // #2F6BFF at 80% alpha
	bg := ui.NewSignal(s.Color{})
	swatches := ui.NewSignalFunc([]s.Color{s.Hex("#2867a8"), s.Hex("#a64e35"), s.Hex("#367653")}, slices.Equal)

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Children(func() {
			colorpicker.ColorPicker(state, col, colorpicker.Options{
				Label:            prop.Str("Accent"),
				Background:       bg.Get,
				ShowContrast:     true,
				Swatches:         swatches.Get,
				MaxSwatches:      4,
				OnSwatchesChange: func(next []s.Color) { swatches.Set(next) },
			})
		})
	}, testkit.WithSize(420, 600), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	// Missing background must report Unknown background without fabricating any WCAG grade.
	if !tt.HasText("Unknown background") || tt.HasText("AAA") || tt.HasText("AA") {
		t.Fatalf("unset background fabricated contrast grade: %v", tt.Texts())
	}

	// Translucent background is also unknown because its backdrop is unspecified.
	bg.Set(s.RGBA(255, 255, 255, 0.5))
	tt.Frame()
	if !tt.HasText("Unknown background") {
		t.Fatalf("translucent background must report Unknown background: %v", tt.Texts())
	}

	// Opaque white background composites #2F6BFFCC -> 3.27:1 (AA large).
	bg.Set(s.Hex("#ffffff"))
	tt.Frame()
	if !tt.HasText("3.27:1") || !tt.HasText("AA large") {
		t.Fatalf("expected composited 3.27:1 AA large reading, got %v", tt.Texts())
	}

	// Add current color to swatches (up to MaxSwatches=4, then Add button hides).
	if err := tt.Click("Save current color"); err != nil {
		t.Fatal(err)
	}
	if len(swatches.Peek()) != 4 || swatches.Peek()[3] != col.Peek() {
		t.Fatalf("Save current color did not append: %+v", swatches.Peek())
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Save current color"); ok {
		t.Fatal("Save current color button remained visible at MaxSwatches")
	}

	// Select first swatch (#2867A8), reorder right with Alt+KeyRight, then delete with KeyDelete.
	if err := tt.Click("Select swatch #2867A8"); err != nil {
		t.Fatal(err)
	}
	if col.Peek() != s.Hex("#2867a8") {
		t.Fatalf("clicking swatch did not select #2867a8: %+v", col.Peek())
	}
	tt.Key(ui.Alt, ui.KeyRight)
	if swatches.Peek()[0] != s.Hex("#a64e35") || swatches.Peek()[1] != s.Hex("#2867a8") {
		t.Fatalf("Alt+Right did not reorder swatch: %+v", swatches.Peek())
	}
	tt.Key(0, ui.KeyDelete)
	if len(swatches.Peek()) != 3 || slices.Contains(swatches.Peek(), s.Hex("#2867a8")) {
		t.Fatalf("Delete key did not remove focused swatch: %+v", swatches.Peek())
	}

	// Right-click context menu on first swatch (#A64E35) -> Move later.
	if err := tt.RightClick("Select swatch #A64E35"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Move later"); err != nil {
		t.Fatal(err)
	}
	if swatches.Peek()[0] != s.Hex("#367653") || swatches.Peek()[1] != s.Hex("#a64e35") {
		t.Fatalf("context menu Move later did not reorder swatches: %+v", swatches.Peek())
	}
	if !state.Open() {
		t.Fatal("swatch context menu action unexpectedly closed parent color picker")
	}
}

func TestRTLMirroringAndDisabledReadOnlyProtection(t *testing.T) {
	state := colorpicker.NewState(true, colorpicker.FormatHex)
	col := ui.NewSignal(s.Hex("#ff0000"))
	readOnly := ui.NewSignal(false)
	disabled := ui.NewSignal(false)
	swatches := ui.NewSignalFunc([]s.Color{s.Hex("#112233"), s.Hex("#445566")}, slices.Equal)

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Children(func() {
			colorpicker.ColorPicker(state, col, colorpicker.Options{
				Label:            prop.Str("Tint"),
				Swatches:         swatches.Get,
				ReadOnly:         readOnly.Get,
				OnSwatchesChange: func(next []s.Color) { swatches.Set(next) },
			}).Disabled(disabled)
		})
	}, testkit.WithSize(420, 560), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.SetDirection(ui.RightToLeft)

	// In RTL, S=0 is on the right edge of the SV canvas and S=1 is on the left edge.
	sv, ok := tt.AccessByRole(ui.RoleSlider, "Saturation and brightness")
	if !ok {
		t.Fatal("2D SV slider missing in RTL")
	}
	tt.ClickAt(ui.Point{X: sv.Bounds.X + sv.Bounds.W - 2, Y: sv.Bounds.Y + 2}) // top-right in RTL -> S=0, V=1 (white)
	cNow := col.Peek()
	if cNow.R < 250 || cNow.G < 250 || cNow.B < 250 {
		t.Fatalf("RTL top-right click should be ~white (S=0, V=1), got %+v", cNow)
	}

	// ReadOnly sets non-text controls Disabled (without 50% dimming), keeps TextInput ReadOnly,
	// allows format cycling, and blocks all color/swatch mutations.
	locked := col.Peek()
	readOnly.Set(true)
	tt.Frame()

	for _, sliderName := range []string{"Saturation and brightness", "Hue", "Opacity"} {
		node, ok := tt.AccessByRole(ui.RoleSlider, sliderName)
		if !ok || !node.Disabled || node.Focusable {
			t.Fatalf("ReadOnly slider %q must be Disabled and non-focusable: ok=%v node=%+v", sliderName, ok, node)
		}
	}
	for _, btnName := range []string{"Select swatch #112233", "Save current color"} {
		node, ok := tt.AccessByRole(ui.RoleButton, btnName)
		if !ok || !node.Disabled || node.Focusable {
			t.Fatalf("ReadOnly button %q must be Disabled and non-focusable: ok=%v node=%+v", btnName, ok, node)
		}
	}
	editorNode, ok := tt.AccessByRole(ui.RoleTextField, "Color value")
	if !ok || !editorNode.ReadOnly || editorNode.Disabled {
		t.Fatalf("ReadOnly text field must be ReadOnly=true Disabled=false: ok=%v node=%+v", ok, editorNode)
	}
	fmtBtnNode, ok := tt.AccessByRole(ui.RoleButton, "Color format")
	if !ok || fmtBtnNode.Disabled {
		t.Fatalf("ReadOnly format button should stay enabled for inspection: ok=%v node=%+v", ok, fmtBtnNode)
	}
	if err := tt.Click("Color format"); err != nil {
		t.Fatal(err)
	}
	if state.Format() != colorpicker.FormatRGB {
		t.Fatalf("expected format cycle in ReadOnly mode, got %v", state.Format())
	}

	hueNode, _ := tt.AccessByRole(ui.RoleSlider, "Hue")
	alphaNode, _ := tt.AccessByRole(ui.RoleSlider, "Opacity")
	tt.ClickAt(ui.Point{X: sv.Bounds.X + 2, Y: sv.Bounds.Y + sv.Bounds.H - 2})
	tt.ClickAt(ui.Point{X: hueNode.Bounds.X + hueNode.Bounds.W*0.3, Y: hueNode.Bounds.Y + hueNode.Bounds.H*0.5})
	tt.ClickAt(ui.Point{X: alphaNode.Bounds.X + alphaNode.Bounds.W*0.3, Y: alphaNode.Bounds.Y + alphaNode.Bounds.H*0.5})
	_ = tt.Click("Color value")
	tt.Type("#00ff00")
	_ = tt.Click("Select swatch #112233")
	_ = tt.Click("Save current color")
	tt.Key(0, ui.KeyDelete)
	if col.Peek() != locked || len(swatches.Peek()) != 2 {
		t.Fatalf("ReadOnly allowed mutation: color=%+v swatches=%+v", col.Peek(), swatches.Peek())
	}

	// Disabled closes an open panel and prevents reopening.
	disabled.Set(true)
	tt.Frame()
	tt.Frame()
	if state.Open() {
		t.Fatal("Disabled picker remained open")
	}
	_ = tt.Click("Tint")
	if state.Open() {
		t.Fatal("Disabled picker opened on click")
	}
}

func TestNarrowUpwardShortViewportFlushGeometryAndSystemReduceMotion(t *testing.T) {
	for _, tc := range []struct {
		name       string
		w, h       float32
		topSpacerH float32
	}{
		{name: "narrow-390x844-upward", w: 390, h: 844, topSpacerH: 536},
		{name: "short-420x260-scrollable", w: 420, h: 260, topSpacerH: 16},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state colorpicker.State
			col := ui.NewSignal(s.Hex("#2f6bff"))

			tt := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Children(func() {
					ui.Box().Style(s.Width(10), s.Height(tc.topSpacerH))
					colorpicker.ColorPicker(&state, col, colorpicker.Options{
						Label: prop.Str("Accent"),
					})
				})
			}, testkit.WithSize(tc.w, tc.h), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			tt.SetLocale("en")

			well, ok := tt.AccessByRole(ui.RoleColorWell, "Accent")
			if !ok {
				t.Fatal("RoleColorWell trigger missing")
			}
			if err := tt.Click("Accent"); err != nil {
				t.Fatal(err)
			}
			// System-level ReduceMotion must open with zero pending animation frames.
			if tt.FrameRequested() || tt.Animating() {
				t.Fatal("system-level ReduceMotion still left animation frames pending on open")
			}

			popup, ok := tt.AccessByRole(ui.RolePopup, "Accent")
			if !ok {
				t.Fatal("expanded color picker popup missing")
			}
			dx := math.Abs(float64(popup.Bounds.X - well.Bounds.X))
			if dx > 2 {
				t.Fatalf("%s: popup X %+v not aligned with trigger %+v (dx=%.2f)", tc.name, popup.Bounds, well.Bounds, dx)
			}
			below := popup.Bounds.Y >= well.Bounds.Y+well.Bounds.H+4
			above := popup.Bounds.Y+popup.Bounds.H <= well.Bounds.Y-4
			if !below && !above {
				t.Fatalf("%s: popup %+v overlaps trigger %+v", tc.name, popup.Bounds, well.Bounds)
			}
		})
	}
}

func TestSVAccessRangeStepAndFullKeyboardContract(t *testing.T) {
	state := colorpicker.NewState(true, colorpicker.FormatHex)
	col := ui.NewSignal(s.Hex("#4d80cc"))

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Children(func() {
			colorpicker.ColorPicker(state, col, colorpicker.Options{
				Label: prop.Str("Accent"),
			})
		})
	}, testkit.WithSize(420, 560), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	sv, ok := tt.AccessByRole(ui.RoleSlider, "Saturation and brightness")
	if !ok {
		t.Fatal("SV slider missing")
	}
	if sv.Min != 0 || sv.Max != 100 || sv.Step != 1 || sv.Now < 60 || sv.Now > 65 {
		t.Fatalf("unexpected SV Access range/step: min=%.1f max=%.1f step=%.1f now=%.1f value=%q",
			sv.Min, sv.Max, sv.Step, sv.Now, sv.Value)
	}

	// Focus SV canvas (click center -> S=50%, V=50%) and verify 1%, 10%, Home, and End.
	tt.ClickAt(ui.Point{X: sv.Bounds.X + sv.Bounds.W*0.5, Y: sv.Bounds.Y + sv.Bounds.H*0.5})
	h0 := state.Hue()
	sv, _ = tt.AccessByRole(ui.RoleSlider, "Saturation and brightness")
	if sv.Now != 50 || sv.Value != "50%, 50%" {
		t.Fatalf("center click SV Access = (now=%.1f, val=%q), want (50, 50%%, 50%%)", sv.Now, sv.Value)
	}

	tt.Key(0, ui.KeyRight)
	if sv, _ = tt.AccessByRole(ui.RoleSlider, "Saturation and brightness"); sv.Now != 51 || sv.Value != "51%, 50%" {
		t.Fatalf("KeyRight SV Access = (now=%.1f, val=%q), want (51, 51%%, 50%%)", sv.Now, sv.Value)
	}
	tt.Key(0, ui.KeyLeft)
	if sv, _ = tt.AccessByRole(ui.RoleSlider, "Saturation and brightness"); sv.Now != 50 || sv.Value != "50%, 50%" {
		t.Fatalf("KeyLeft SV Access = (now=%.1f, val=%q), want (50, 50%%, 50%%)", sv.Now, sv.Value)
	}
	tt.Key(0, ui.KeyUp)
	if sv, _ = tt.AccessByRole(ui.RoleSlider, "Saturation and brightness"); sv.Now != 50 || sv.Value != "50%, 51%" {
		t.Fatalf("KeyUp SV Access = (now=%.1f, val=%q), want (50, 50%%, 51%%)", sv.Now, sv.Value)
	}
	tt.Key(0, ui.KeyDown)
	if sv, _ = tt.AccessByRole(ui.RoleSlider, "Saturation and brightness"); sv.Now != 50 || sv.Value != "50%, 50%" {
		t.Fatalf("KeyDown SV Access = (now=%.1f, val=%q), want (50, 50%%, 50%%)", sv.Now, sv.Value)
	}

	tt.Key(ui.Shift, ui.KeyRight)
	tt.Key(ui.Shift, ui.KeyUp)
	if sv, _ = tt.AccessByRole(ui.RoleSlider, "Saturation and brightness"); sv.Now != 60 || sv.Value != "60%, 60%" {
		t.Fatalf("Shift arrows SV Access = (now=%.1f, val=%q), want (60, 60%%, 60%%)", sv.Now, sv.Value)
	}
	tt.Key(ui.Shift, ui.KeyLeft)
	tt.Key(ui.Shift, ui.KeyDown)

	tt.Key(0, ui.KeyHome)
	if sv, _ = tt.AccessByRole(ui.RoleSlider, "Saturation and brightness"); sv.Now != 0 || sv.Value != "0%, 50%" || math.Abs(state.Hue()-h0) > 1e-4 {
		t.Fatalf("KeyHome SV Access = (now=%.1f, val=%q, hue=%.2f), want (0, 0%%, 50%%, %.2f)", sv.Now, sv.Value, state.Hue(), h0)
	}

	tt.Key(0, ui.KeyEnd)
	if sv, _ = tt.AccessByRole(ui.RoleSlider, "Saturation and brightness"); sv.Now != 100 || sv.Value != "100%, 100%" || math.Abs(state.Hue()-h0) > 1e-4 {
		t.Fatalf("KeyEnd SV Access = (now=%.1f, val=%q, hue=%.2f), want (100, 100%%, 100%%, %.2f)", sv.Now, sv.Value, state.Hue(), h0)
	}
}

func TestBlurNormalizationSameColorResetAchromaticHueAndPublicHelpers(t *testing.T) {
	// Direct public ParseColor / FormatColor / Contrast checks (including 256-alpha round-trip & wide-gamut projection).
	if c, clamped, err := colorpicker.ParseColor("Transparent"); err != nil || clamped || c != s.Transparent {
		t.Fatalf("ParseColor(Transparent) = (%+v, %v, %v)", c, clamped, err)
	}
	if c, clamped, err := colorpicker.ParseColor("oklch(75% 1e300 145)"); err != nil || !clamped || c != s.RGB(0, 214, 0) {
		t.Fatalf("ParseColor(oklch extreme chroma) = (%+v, %v, %v)", c, clamped, err)
	}
	for a := range 256 {
		orig := theme.WithAlpha8(s.RGB(47, 107, 255), uint8(a))
		for _, f := range []colorpicker.Format{
			colorpicker.FormatHex,
			colorpicker.FormatRGB,
			colorpicker.FormatHSL,
			colorpicker.FormatOKLCH,
		} {
			text := colorpicker.FormatColor(orig, f)
			got, _, err := colorpicker.ParseColor(text)
			if err != nil || got.A != orig.A {
				t.Fatalf("public FormatColor/ParseColor alpha=%d format=%v text=%q -> got=%+v err=%v", a, f, text, got, err)
			}
		}
	}
	wide := s.Oklch(0.75, 0.35, 145)
	srgb := wide.SRGB()
	white := s.Hex("#ffffff")
	if colorpicker.FormatColor(wide, colorpicker.FormatHex) != colorpicker.FormatColor(srgb, colorpicker.FormatHex) {
		t.Fatalf("wide color FormatColor did not project via SRGB(): %s vs %s",
			colorpicker.FormatColor(wide, colorpicker.FormatHex), colorpicker.FormatColor(srgb, colorpicker.FormatHex))
	}
	if colorpicker.Contrast(wide, white) != colorpicker.Contrast(srgb, white) {
		t.Fatal("wide color Contrast did not project via SRGB()")
	}

	state := colorpicker.NewState(true, colorpicker.FormatHex)
	col := ui.NewSignal(s.Hex("#2f6bff"))
	changeCount := 0

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Children(func() {
			colorpicker.ColorPicker(state, col, colorpicker.Options{
				Label:    prop.Str("Accent"),
				OnChange: func(s.Color) { changeCount++ },
			})
		})
	}, testkit.WithSize(440, 560), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	// Type shorthand #f80 -> keeps "#f80" while focused, normalizes to "#FF8800" on Tab blur without extra OnChange.
	if err := tt.Click("Color value"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("#f80")
	if state.Draft() != "#f80" || col.Peek() != s.Hex("#ff8800") || changeCount != 1 {
		t.Fatalf("typed #f80: draft=%q color=%+v changeCount=%d", state.Draft(), col.Peek(), changeCount)
	}
	tt.Key(0, ui.KeyTab) // blur editor
	tt.Frame()
	if state.Draft() != "#FF8800" || changeCount != 1 {
		t.Fatalf("blur normalization failed: draft=%q changeCount=%d", state.Draft(), changeCount)
	}

	// Same-color host restore via ResetDraft cancels an active invalid draft even when color is unchanged.
	if err := tt.Click("Color value"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("bad-draft")
	if !state.Invalid() {
		t.Fatal("expected bad-draft to mark state invalid")
	}
	state.ResetDraft(col.Peek())
	tt.Frame()
	if state.Invalid() || state.Draft() != "#FF8800" || changeCount != 1 {
		t.Fatalf("ResetDraft with same color failed: invalid=%v draft=%q changeCount=%d", state.Invalid(), state.Draft(), changeCount)
	}

	// Gray/black HSL and OKLCH lightness edits must preserve retained working hue (~223°).
	col.Set(s.Hex("#2f6bff"))
	tt.Frame()
	blueHue := state.Hue()
	sv, _ := tt.AccessByRole(ui.RoleSlider, "Saturation and brightness")
	tt.ClickAt(ui.Point{X: sv.Bounds.X, Y: sv.Bounds.Y + sv.Bounds.H*0.5}) // gray (S=0, V=0.5)
	state.SetFormat(colorpicker.FormatHSL)
	tt.Frame()
	if err := tt.Click("Color value"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("hsl(0 0% 70%)")
	if math.Abs(state.Hue()-blueHue) > 0.5 {
		t.Fatalf("editing achromatic HSL lightness lost retained hue: got %.2f, want %.2f", state.Hue(), blueHue)
	}

	tt.ClickAt(ui.Point{X: sv.Bounds.X + sv.Bounds.W*0.6, Y: sv.Bounds.Y + sv.Bounds.H}) // pure black with S=0.6
	state.SetFormat(colorpicker.FormatOKLCH)
	tt.Frame()
	if err := tt.Click("Color value"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("oklch(40% 0 0)")
	if math.Abs(state.Hue()-blueHue) > 0.5 {
		t.Fatalf("editing achromatic OKLCH lightness lost retained hue: got %.2f, want %.2f", state.Hue(), blueHue)
	}
}

func TestPointerDragReorderWithDuplicateSwatches(t *testing.T) {
	state := colorpicker.NewState(true, colorpicker.FormatHex)
	dup := s.Hex("#2f6bff")
	mid := s.Hex("#d97757")
	end := s.Hex("#367653")
	col := ui.NewSignal(dup)
	swatches := ui.NewSignalFunc([]s.Color{dup, mid, dup, end}, slices.Equal)

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Children(func() {
			colorpicker.ColorPicker(state, col, colorpicker.Options{
				Label:            prop.Str("Accent"),
				Swatches:         swatches.Get,
				OnSwatchesChange: func(next []s.Color) { swatches.Set(next) },
			})
		})
	}, testkit.WithSize(420, 560), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	first, ok := tt.AccessByRole(ui.RoleButton, "Select swatch #2F6BFF")
	if !ok {
		t.Fatal("first duplicate swatch not found")
	}
	startX := first.Bounds.X + first.Bounds.W*0.5
	startY := first.Bounds.Y + first.Bounds.H*0.5
	tt.Press(ui.Point{X: startX, Y: startY}, 0)
	tt.MoveTo(ui.Point{X: startX + 36, Y: startY})
	tt.MoveTo(ui.Point{X: startX + 72, Y: startY})
	tt.Release(ui.Point{X: startX + 72, Y: startY})

	want := []s.Color{mid, dup, dup, end}
	if !slices.Equal(swatches.Peek(), want) {
		t.Fatalf("pointer drag with duplicate swatches got %+v, want %+v", swatches.Peek(), want)
	}
}

func TestColorPickerUnmountImmediatelyRemovesPaintedPopup(t *testing.T) {
	var state colorpicker.State
	col := ui.NewSignal(s.Hex("#2f6bff"))
	mounted := ui.NewSignal(true)
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(16), s.Background(s.Hex("#ccddee"))).Children(func() {
			ui.Show(mounted, func() {
				colorpicker.ColorPicker(&state, col, colorpicker.Options{Label: prop.Str("Accent")})
			})
		})
	}, testkit.WithSize(440, 560))
	state.SetOpen(true)
	tt.Frame()
	tt.Advance(time.Second)
	panel, ok := tt.AccessByRole(ui.RolePopup, "Accent")
	if !ok {
		t.Fatal("color picker popup did not open")
	}
	x, y := int(panel.Bounds.X+panel.Bounds.W)-14, int(panel.Bounds.Y+panel.Bounds.H)-14
	canvas := tt.Image().RGBAAt(439, y)
	if tt.Image().RGBAAt(x, y) == canvas {
		t.Fatal("sample misses the painted popup")
	}
	state.SetOpen(false)
	tt.Frame()
	if tt.Image().RGBAAt(x, y) == canvas {
		t.Fatal("ordinary close lost its exit animation")
	}
	tt.Advance(time.Second)
	state.SetOpen(true)
	tt.Frame()
	tt.Advance(time.Second)
	mounted.Set(false)
	tt.Frame()
	if got := tt.Image().RGBAAt(x, y); got != canvas {
		t.Fatalf("unmounted picker left its exit popup painted: got %v, want %v", got, canvas)
	}
}

func TestColorPickerPopupRetiresOnUnavailableOwnerAndBlocksAdoption(t *testing.T) {
	for _, mode := range []string{"ancestor-disabled", "late-action-swatch", "route-hidden", "window-hidden"} {
		t.Run(mode, func(t *testing.T) {
			var state colorpicker.State
			initial := s.Hex("#2f6bff")
			picked := ui.NewSignal(initial)
			alt := s.Hex("#ff3300")
			unavailable := ui.NewSignal(false)
			changes := 0
			tt := testkit.New(t, func() {
				route := ui.Column().Style(s.Width(s.Fill), s.Padding(16))
				if mode == "route-hidden" {
					route.Hidden(unavailable)
				}
				if mode == "ancestor-disabled" || mode == "late-action-swatch" {
					route.Disabled(unavailable)
				}
				route.Children(func() {
					colorpicker.ColorPicker(&state, picked, colorpicker.Options{
						Label:    prop.Str("Accent"),
						Swatches: staticSwatches(initial, alt),
						OnChange: func(s.Color) { changes++ },
					})
				})
			}, testkit.WithSize(440, 560), testkit.WithMode(theme.AppearanceLight))
			tt.SetLocale("en")

			if err := tt.Click("Accent"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)
			if !state.Open() {
				t.Fatal("color picker did not open")
			}
			if _, ok := tt.AccessByRole(ui.RolePopup, "Accent"); !ok {
				t.Fatal("color picker popup missing")
			}
			swatchBtn, ok := tt.AccessByRole(ui.RoleButton, "Select swatch #FF3300")
			if !ok {
				t.Fatal("alt swatch missing")
			}

			unavailable.Set(true)
			switch mode {
			case "window-hidden":
				tt.SetWindowHidden(true)
				tt.Frame()
			case "late-action-swatch":
				tt.ClickAt(ui.Point{X: swatchBtn.Bounds.X + swatchBtn.Bounds.W/2, Y: swatchBtn.Bounds.Y + swatchBtn.Bounds.H/2})
				tt.Frame()
			default:
				tt.Frame()
				_ = tt.Image()
				tt.Frame()
			}

			if state.Open() || picked.Peek() != initial || changes != 0 {
				t.Fatalf("%s: open=%t color=%+v changes=%d, want closed/initial/0", mode, state.Open(), picked.Peek(), changes)
			}
			if _, ok := tt.AccessByRole(ui.RolePopup, "Accent"); ok {
				t.Fatalf("%s: popup stayed mounted after becoming unavailable", mode)
			}
			if tt.FrameRequested() || tt.Animating() {
				t.Fatalf("%s: retired picker left animation frame pending", mode)
			}
			tt.Advance(time.Second)
			if tt.FrameRequested() || tt.Timers() != 0 {
				t.Fatalf("%s: retired picker scheduled idle frames/timers", mode)
			}

			// Restoring availability keeps the popup closed until user clicks again.
			unavailable.Set(false)
			if mode == "window-hidden" {
				tt.SetWindowHidden(false)
			}
			tt.Frame()
			_ = tt.Image()
			tt.Frame()
			if state.Open() {
				t.Fatalf("%s: popup resurrected on restore", mode)
			}
			if err := tt.Click("Accent"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)
			if err := tt.Click("Select swatch #FF3300"); err != nil {
				t.Fatal(err)
			}
			if picked.Peek() != alt || changes != 1 {
				t.Fatalf("%s: fresh adoption after restore failed: color=%+v changes=%d", mode, picked.Peek(), changes)
			}
		})
	}
}

func TestColorPickerWellSwatchAndBadgeRadiiAcrossAppearances(t *testing.T) {
	appearances := []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight},
		{Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceBlack},
	}
	for _, ao := range appearances {
		t.Run(string(ao.Mode), func(t *testing.T) {
			var state colorpicker.State
			picked := ui.NewSignal(s.Hex("#2f6bff"))
			bg := s.Hex("#ffffff")
			swatches := ui.NewSignalFunc([]s.Color{picked.Peek(), s.Hex("#d97757")}, slices.Equal)
			tt := testkit.New(t, func() {
				tok := theme.TokensOf()
				ui.Column().Style(s.Size(s.Fill), s.Padding(16), s.Dynamic(func() s.Attr {
					return s.Background(tok.Get().Surface.Canvas)
				})).Children(func() {
					colorpicker.ColorPicker(&state, picked, colorpicker.Options{
						Label:            prop.Str("Accent"),
						Background:       staticBg(bg),
						ShowContrast:     true,
						Swatches:         swatches.Get,
						OnSwatchesChange: func(next []s.Color) { swatches.Set(next) },
					})
				})
			}, testkit.WithSize(440, 580), testkit.WithAppearanceOptions(ao), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tok := tt.Tokens().Peek()

			isBlueFill := func(p color.RGBA) bool {
				return int(p.B) > int(p.R)+90 && int(p.B) > int(p.G)+60
			}

			// 1. Trigger leading well (32x32 at trigger + (6,6), unified RadiusControl = 4).
			well, ok := tt.AccessByRole(ui.RoleColorWell, "Accent")
			if !ok {
				t.Fatal("trigger missing")
			}
			imgClosed := tt.Image()
			wx0, wy0 := int(well.Bounds.X)+6, int(well.Bounds.Y)+6
			wx1, wy1 := wx0+31, wy0+31
			for _, pt := range [][2]int{
				{wx0 + 4, wy0 + 1},
				{wx1 - 4, wy0 + 1},
				{wx0 + 4, wy1 - 1},
				{wx1 - 4, wy1 - 1},
			} {
				if p := imgClosed.RGBAAt(pt[0], pt[1]); !isBlueFill(p) {
					t.Errorf("trigger well corner (%d,%d) = %v, expected RadiusControl(4) blue fill", pt[0], pt[1], p)
				}
			}

			// 2. Open panel: verify trigger well remains uncovered, selected+focused swatch, and context menu.
			if err := tt.Click("Accent"); err != nil {
				t.Fatal(err)
			}
			popup, ok := tt.AccessByRole(ui.RolePopup, "Accent")
			if !ok {
				t.Fatal("popup missing")
			}
			if popup.Bounds.Y < well.Bounds.Y+well.Bounds.H+4 {
				t.Fatalf("popup %+v overlapped trigger %+v", popup.Bounds, well.Bounds)
			}
			swatchBtn, ok := tt.AccessByRole(ui.RoleButton, "Select swatch #2F6BFF")
			if !ok {
				t.Fatal("selected swatch missing")
			}
			// Move keyboard focus onto the selected swatch so FocusVisible renders its focus ring.
			if err := tt.Click("Color value"); err != nil {
				t.Fatal(err)
			}
			for range 6 {
				if tt.Focused("Select swatch #2F6BFF") {
					break
				}
				tt.Key(0, ui.KeyTab)
			}
			if !tt.Focused("Select swatch #2F6BFF") {
				t.Fatal("could not focus selected swatch via Tab")
			}
			imgOpen := tt.Image()

			// Trigger leading well stays uncovered while the panel is open below it.
			for _, pt := range [][2]int{
				{wx0 + 4, wy0 + 1},
				{wx1 - 4, wy0 + 1},
				{wx0 + 4, wy1 - 1},
				{wx1 - 4, wy1 - 1},
			} {
				if p := imgOpen.RGBAAt(pt[0], pt[1]); !isBlueFill(p) {
					t.Errorf("trigger well corner while open (%d,%d) = %v, expected blue fill", pt[0], pt[1], p)
				}
			}

			// Saved swatch (28x28, unified RadiusControl = 4).
			sb := swatchBtn.Bounds
			sx0, sy0 := int(sb.X), int(sb.Y)
			sx1, sy1 := int(sb.X+sb.W)-1, int(sb.Y+sb.H)-1
			for _, pt := range [][2]int{
				{sx0 + 3, sy0 + 1},
				{sx1 - 3, sy0 + 1},
				{sx0 + 3, sy1 - 1},
				{sx1 - 3, sy1 - 1},
			} {
				if p := imgOpen.RGBAAt(pt[0], pt[1]); !isBlueFill(p) {
					t.Errorf("saved swatch corner (%d,%d) = %v, expected RadiusControl(4) blue fill", pt[0], pt[1], p)
				}
			}
			midX, midY := (sx0+sx1)/2, (sy0+sy1)/2
			for _, pt := range [][2]int{
				{midX, sy0 + 3},
				{midX, sy1 - 3},
				{sx0 + 3, midY},
				{sx1 - 3, midY},
			} {
				p := imgOpen.RGBAAt(pt[0], pt[1])
				if p.R < 170 || p.G < 170 || p.B < 200 {
					t.Errorf("selected swatch inner ring missing at (%d,%d): got %v", pt[0], pt[1], p)
				}
			}
			wantFocus := color.RGBA{R: tok.Focus.Ring.R, G: tok.Focus.Ring.G, B: tok.Focus.Ring.B, A: tok.Focus.Ring.A}
			foundFocus := false
			for dy := 1; dy <= 5; dy++ {
				p := imgOpen.RGBAAt(midX, sy0-dy)
				dr, dg, db := int(p.R)-int(wantFocus.R), int(p.G)-int(wantFocus.G), int(p.B)-int(wantFocus.B)
				if dr*dr+dg*dg+db*db <= 200 {
					foundFocus = true
					break
				}
			}
			if !foundFocus {
				t.Errorf("focused swatch missing Focus.Ring %v above top edge", wantFocus)
			}

			if !tt.HasText("AA") && !tt.HasText("AAA") && !tt.HasText("AA Large") && !tt.HasText("Fail") {
				t.Fatal("contrast badge missing")
			}
			tt.RightClickAt(ui.Point{X: sb.X + sb.W/2, Y: sb.Y + sb.H/2})
			if !tt.HasText("Remove") {
				t.Fatal("swatch context menu did not open")
			}
		})
	}
}

func TestGamutClampedHintSurvivesSubmitBlurAndFormatCycleAndClearsOnNewEdit(t *testing.T) {
	state := colorpicker.NewState(true, colorpicker.FormatRGB)
	colA := ui.NewSignal(s.Hex("#2563eb"))
	colB := ui.NewSignal(s.Hex("#2563eb"))
	active := ui.NewSignal(colA)
	swatches := []s.Color{s.Hex("#2867a8")}

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Children(func() {
			ui.DynamicOn(active.Get, func(col *ui.Signal[s.Color]) {
				colorpicker.ColorPicker(state, col, colorpicker.Options{
					Label:    prop.Str("Accent"),
					Swatches: staticSwatches(swatches...),
				})
			})
		})
	}, testkit.WithSize(440, 560), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	typeOutOfGamut := func() {
		t.Helper()
		if err := tt.Click("Color value"); err != nil {
			t.Fatal(err)
		}
		tt.Key(ui.Ctrl, ui.KeyA)
		tt.Type("oklch(0.7 0.4 30)")
		if state.Invalid() || !state.Clamped() || !tt.HasText("Mapped into sRGB gamut.") {
			t.Fatalf("expected gamut-clamped hint while typing: invalid=%v clamped=%v texts=%q", state.Invalid(), state.Clamped(), tt.Texts())
		}
	}

	// 1. Fresh out-of-gamut draft -> Enter normalizes text to RGB while keeping the clamped hint.
	typeOutOfGamut()
	tt.Key(0, ui.KeyEnter)
	if state.Draft() != colorpicker.FormatColor(active.Peek().Peek(), colorpicker.FormatRGB) {
		t.Fatalf("Enter did not normalize draft to RGB: got %q", state.Draft())
	}
	if !state.Clamped() || !tt.HasText("Mapped into sRGB gamut.") {
		t.Fatalf("Enter cleared gamut-clamped hint prematurely: clamped=%v texts=%q", state.Clamped(), tt.Texts())
	}

	// 2. Fresh unsubmitted out-of-gamut draft -> Tab blur normalizes manualDraft while keeping the clamped hint.
	typeOutOfGamut()
	if state.Draft() != "oklch(0.7 0.4 30)" {
		t.Fatalf("expected raw unsubmitted draft before Tab blur, got %q", state.Draft())
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if state.Draft() != colorpicker.FormatColor(active.Peek().Peek(), colorpicker.FormatRGB) {
		t.Fatalf("Tab blur did not normalize unsubmitted draft to RGB: got %q", state.Draft())
	}
	if !state.Clamped() || !tt.HasText("Mapped into sRGB gamut.") {
		t.Fatalf("blur cleared gamut-clamped hint prematurely: clamped=%v texts=%q", state.Clamped(), tt.Texts())
	}

	// 3. Fresh unsubmitted out-of-gamut draft -> direct format button click cycles format,
	// normalizes draft without opening a menu, and keeps the clamped hint readable.
	typeOutOfGamut()
	if state.Draft() != "oklch(0.7 0.4 30)" {
		t.Fatalf("expected raw unsubmitted draft before format cycle, got %q", state.Draft())
	}
	if err := tt.Click("Color format"); err != nil {
		t.Fatal(err)
	}
	if state.Format() != colorpicker.FormatHSL || state.Draft() != colorpicker.FormatColor(active.Peek().Peek(), colorpicker.FormatHSL) {
		t.Fatalf("format cycle did not switch and normalize draft: format=%v draft=%q", state.Format(), state.Draft())
	}
	if !state.Clamped() || !tt.HasText("Mapped into sRGB gamut.") {
		t.Fatalf("format cycle cleared gamut-clamped hint prematurely: clamped=%v texts=%q", state.Clamped(), tt.Texts())
	}
	if _, hasMenu := tt.AccessByRole(ui.RoleMenu, ""); hasMenu {
		t.Fatal("format cycle button unexpectedly opened a menu")
	}

	// 4. Editing a new in-gamut value clears the clamped hint immediately.
	if err := tt.Click("Color value"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("#2563eb")
	if state.Clamped() || tt.HasText("Mapped into sRGB gamut.") {
		t.Fatalf("in-gamut edit did not clear clamped hint: clamped=%v texts=%q", state.Clamped(), tt.Texts())
	}

	// 5. Rebinding to a different *ui.Signal[s.Color] holding the same sRGB value clears the clamped hint.
	typeOutOfGamut()
	colB.Set(active.Peek().Peek())
	active.Set(colB)
	tt.Frame()
	if state.Clamped() || tt.HasText("Mapped into sRGB gamut.") {
		t.Fatalf("same-value signal rebind did not clear clamped hint: clamped=%v texts=%q", state.Clamped(), tt.Texts())
	}
	tt.Frame()

	// 6. ResetDraft clears the clamped hint while staying open.
	typeOutOfGamut()
	state.ResetDraft(active.Peek().Peek())
	tt.Frame()
	if state.Clamped() || tt.HasText("Mapped into sRGB gamut.") {
		t.Fatalf("ResetDraft did not clear clamped hint: clamped=%v texts=%q", state.Clamped(), tt.Texts())
	}

	// 7. Closing the panel after an accepted clamped input resets the clamped hint for the next open.
	typeOutOfGamut()
	tt.Key(0, ui.KeyEnter)
	if !state.Clamped() {
		t.Fatal("expected clamped hint to persist after Enter before close")
	}
	tt.Key(0, ui.KeyEscape)
	if state.Open() || state.Clamped() {
		t.Fatalf("closing picker did not reset clamped hint: open=%v clamped=%v", state.Open(), state.Clamped())
	}
}

func TestColorPickerNilInputsConstantClosuresAndPurePaintThumbBudget(t *testing.T) {
	// 1. Nil state and nil color normalize cleanly with zero panics and block popup open without root Disabled.
	ttNil := testkit.New(t, func() {
		colorpicker.ColorPicker(nil, nil, colorpicker.Options{
			Label:    prop.Str("Nil Safe"),
			ReadOnly: prop.False,
		})
	}, testkit.WithSize(360, 200))
	well, ok := ttNil.AccessByRole(ui.RoleColorWell, "Nil Safe")
	if !ok {
		t.Fatalf("nil color binding trigger missing: ok=%v well=%+v", ok, well)
	}
	ttNil.ClickAt(well.Bounds.Center())
	if _, opened := ttNil.AccessByRole(ui.RolePopup, "Nil Safe"); opened {
		t.Fatal("nil color binding opened a popup on click")
	}

	// 2. Pure-paint SV thumb scale animation incurs Made == 0, Measured == 0 on steady animation frames.
	st := colorpicker.NewState(true, colorpicker.FormatHex)
	col := ui.NewSignal(s.Hex("#3B82F6"))
	tt := testkit.New(t, func() {
		colorpicker.ColorPicker(st, col, colorpicker.Options{Label: prop.Str("Animated")})
	}, testkit.WithSize(420, 560))
	tt.SetLocale("en")
	tt.Advance(time.Second)

	sv := pickerPart(t, tt, ui.RoleSlider, "Saturation and brightness")
	pt := ui.Point{X: sv.Bounds.X + sv.Bounds.W*0.5, Y: sv.Bounds.Y + sv.Bounds.H*0.5}
	tt.Press(pt, 0)
	tt.AssertBudget("sv-thumb-scale", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
		tt.Frame()
		tt.Frame()
	})
	tt.Release(pt)
	tt.Advance(time.Second)
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("animated SV thumb did not settle to zero frames")
	}
}

func TestColorPickerSecondaryPressCancelAndDynamicTheme(t *testing.T) {
	// 1. Secondary press on a sibling slider inside the same open panel steals capture;
	// releasing primary while secondary is still held must zero SV/Hue drag state
	// without closing the panel or overwriting host values.
	st := colorpicker.NewState(true, colorpicker.FormatHex)
	col := ui.NewSignal(s.Hex("#3B82F6"))
	changes := 0
	tt := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Padding(12)).Children(func() {
			colorpicker.ColorPicker(st, col, colorpicker.Options{
				Label:    prop.Str("Accent"),
				OnChange: func(s.Color) { changes++ },
			})
		})
	}, testkit.WithSize(460, 560), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	sv := pickerPart(t, tt, ui.RoleSlider, "Saturation and brightness")
	hue := pickerPart(t, tt, ui.RoleSlider, "Hue")
	svStart := ui.Point{X: sv.Bounds.X + sv.Bounds.W*0.4, Y: sv.Bounds.Y + sv.Bounds.H*0.4}
	svFar := ui.Point{X: sv.Bounds.X + sv.Bounds.W*0.9, Y: sv.Bounds.Y + sv.Bounds.H*0.1}
	hueMid := ui.Point{X: hue.Bounds.X + hue.Bounds.W*0.3, Y: hue.Bounds.Y + hue.Bounds.H/2}
	hueFar := ui.Point{X: hue.Bounds.X + hue.Bounds.W*0.85, Y: hue.Bounds.Y + hue.Bounds.H/2}

	// Hold primary on SV, press secondary on Hue, and release primary at Hue BEFORE releasing secondary.
	tt.Press(svStart, 0)
	tt.PressButton(hueMid, 2, 1)
	if !st.Open() {
		t.Fatal("secondary press on Hue inside open panel closed the panel")
	}
	changesAfterSecondary := changes
	tt.Release(hueMid)
	tt.ReleaseButton(hueMid, 2)
	if !st.Open() {
		t.Fatal("releasing primary/secondary inside open panel closed the panel")
	}
	hostCol := s.Hex("#112233")
	col.Set(hostCol)
	tt.Frame()
	// Moving over SV without a new press must not mutate hostCol (proves SV drag state is zeroed).
	tt.MoveTo(svFar)
	if col.Peek() != hostCol || changes != changesAfterSecondary || !st.Open() {
		t.Fatalf("cancelled SV drag mutated state: col=%v want=%v changes=%d wantChanges=%d open=%v",
			col.Peek(), hostCol, changes, changesAfterSecondary, st.Open())
	}

	// Symmetric check: hold primary on Hue, press secondary on SV, release primary at SV while secondary held.
	tt.Press(hueMid, 0)
	tt.PressButton(svStart, 2, 1)
	if !st.Open() {
		t.Fatal("secondary press on SV inside open panel closed the panel")
	}
	changesAfterHueSecondary := changes
	tt.Release(svStart)
	tt.ReleaseButton(svStart, 2)
	hostCol2 := s.Hex("#445566")
	col.Set(hostCol2)
	tt.Frame()
	tt.MoveTo(hueFar)
	if col.Peek() != hostCol2 || changes != changesAfterHueSecondary || !st.Open() {
		t.Fatalf("cancelled Hue drag mutated state: col=%v want=%v changes=%d wantChanges=%d open=%v",
			col.Peek(), hostCol2, changes, changesAfterHueSecondary, st.Open())
	}

	// Positive control: normal primary drag on SV and Hue still updates col and fires OnChange.
	tt.Press(svStart, 0)
	tt.MoveTo(svFar)
	tt.Release(svFar)
	if col.Peek() == hostCol2 || changes <= changesAfterHueSecondary {
		t.Fatalf("positive SV drag did not update color: col=%v changes=%d", col.Peek(), changes)
	}
	afterSVPos := col.Peek()
	changesAfterSVPos := changes
	tt.Press(hueMid, 0)
	tt.MoveTo(hueFar)
	tt.Release(hueFar)
	if col.Peek() == afterSVPos || changes <= changesAfterSVPos {
		t.Fatalf("positive Hue drag did not update color: col=%v changes=%d", col.Peek(), changes)
	}

	// 2. Dynamic ui.Themed(signal) subtree switch updates rendered colors cleanly.
	lightTheme := theme.Resolve(theme.AppearanceLight, false).Native
	oledTheme := theme.Resolve(theme.AppearanceBlack, false).Native
	subTheme := ui.NewSignal(lightTheme)
	st2 := colorpicker.NewState(false, colorpicker.FormatHex)
	col2 := ui.NewSignal(s.Hex("#3B82F6"))
	ttTheme := testkit.New(t, func() {
		ui.Themed(subTheme).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(12)).Children(func() {
				colorpicker.ColorPicker(st2, col2, colorpicker.Options{
					Label: prop.Str("Scoped"),
				})
			})
		})
	}, testkit.WithSize(360, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	ttTheme.SetLocale("en")
	trig, ok := ttTheme.AccessByRole(ui.RoleColorWell, "Scoped")
	if !ok {
		t.Fatal("missing scoped trigger")
	}
	lightImg := ttTheme.Image()
	lightBg := lightImg.RGBAAt(int(trig.Bounds.X+trig.Bounds.W-6), int(trig.Bounds.Y+trig.Bounds.H/2))
	subTheme.Set(oledTheme)
	ttTheme.Frame()
	ttTheme.Frame()
	oledImg := ttTheme.Image()
	oledBg := oledImg.RGBAAt(int(trig.Bounds.X+trig.Bounds.W-6), int(trig.Bounds.Y+trig.Bounds.H/2))
	lightSum := int(lightBg.R) + int(lightBg.G) + int(lightBg.B)
	oledSum := int(oledBg.R) + int(oledBg.G) + int(oledBg.B)
	if oledSum >= lightSum {
		t.Fatalf("dynamic ui.Themed switch did not darken trigger surface: light=%+v oled=%+v", lightBg, oledBg)
	}
}

func TestSliderReleaseBlockedOnZeroFrameAnchorDisable(t *testing.T) {
	for _, sliderName := range []string{"Saturation and brightness", "Hue", "Opacity"} {
		t.Run(sliderName, func(t *testing.T) {
			st := colorpicker.NewState(true, colorpicker.FormatHex)
			col := ui.NewSignal(s.Hex("#3B82F6"))
			wrapDisabled := ui.NewSignal(false)
			hostReplacement := s.Hex("#12AB34")
			changes := 0

			tt := testkit.New(t, func() {
				ui.Box().Disabled(wrapDisabled).Children(func() {
					colorpicker.ColorPicker(st, col, colorpicker.Options{
						Label:    prop.Str("Accent"),
						OnChange: func(s.Color) { changes++ },
					})
				})
			}, testkit.WithSize(420, 560), testkit.WithReduceMotion(true))
			tt.SetLocale("en")

			part := pickerPart(t, tt, ui.RoleSlider, sliderName)
			startPt := ui.Point{X: part.Bounds.X + part.Bounds.W*0.25, Y: part.Bounds.Y + part.Bounds.H*0.5}
			endPt := ui.Point{X: part.Bounds.X + part.Bounds.W*0.85, Y: part.Bounds.Y + part.Bounds.H*0.2}

			tt.Press(startPt, 0)
			changesAfterPress := changes
			// Write a new host color and disable the anchor ancestor with ZERO
			// intervening frames so the popover remains open until PointerUp;
			// both the SDK synthetic pre-release move and release must abort.
			col.Set(hostReplacement)
			wrapDisabled.Set(true)
			tt.Release(endPt)
			if col.Peek() != hostReplacement {
				t.Fatalf("slider release overwrote host replacement after zero-frame anchor disable: got %+v, want %+v", col.Peek(), hostReplacement)
			}
			if changes != changesAfterPress {
				t.Fatalf("slider release fired OnChange after zero-frame anchor disable: got %d, want %d", changes, changesAfterPress)
			}
			if st.Open() {
				t.Fatal("popover remained open after zero-frame anchor disable")
			}

			// Positive control: re-enable anchor, reopen, and verify normal drag updates color.
			wrapDisabled.Set(false)
			st.SetOpen(true)
			tt.Frame()
			tt.Frame()
			part = pickerPart(t, tt, ui.RoleSlider, sliderName)
			startPt = ui.Point{X: part.Bounds.X + part.Bounds.W*0.25, Y: part.Bounds.Y + part.Bounds.H*0.5}
			endPt = ui.Point{X: part.Bounds.X + part.Bounds.W*0.80, Y: part.Bounds.Y + part.Bounds.H*0.2}
			beforePos := col.Peek()
			beforePosChanges := changes
			tt.Press(startPt, 0)
			tt.MoveTo(endPt)
			tt.Release(endPt)
			if col.Peek() == beforePos || changes <= beforePosChanges {
				t.Fatalf("positive %s drag failed after re-enable: col=%v changes=%d", sliderName, col.Peek(), changes)
			}
		})
	}
}

func TestTriggerPressSourceSwapRejectsStaleRelease(t *testing.T) {
	for _, tc := range []struct {
		name string
		swap func(tt *testkit.Harness, stA, stB *colorpicker.State, stSig *ui.Signal[*colorpicker.State], colA, colB *ui.Signal[s.Color], colSig *ui.Signal[*ui.Signal[s.Color]])
	}{
		{
			name: "State A-to-B",
			swap: func(_ *testkit.Harness, _, stB *colorpicker.State, stSig *ui.Signal[*colorpicker.State], _, _ *ui.Signal[s.Color], _ *ui.Signal[*ui.Signal[s.Color]]) {
				stSig.Set(stB)
			},
		},
		{
			name: "State A-to-nil-to-A",
			swap: func(tt *testkit.Harness, stA, _ *colorpicker.State, stSig *ui.Signal[*colorpicker.State], _, _ *ui.Signal[s.Color], _ *ui.Signal[*ui.Signal[s.Color]]) {
				stSig.Set(nil)
				tt.Frame()
				stSig.Set(stA)
			},
		},
		{
			name: "Color A-to-B",
			swap: func(_ *testkit.Harness, _, _ *colorpicker.State, _ *ui.Signal[*colorpicker.State], _, colB *ui.Signal[s.Color], colSig *ui.Signal[*ui.Signal[s.Color]]) {
				colSig.Set(colB)
			},
		},
		{
			name: "Color A-to-nil-to-A",
			swap: func(tt *testkit.Harness, _, _ *colorpicker.State, _ *ui.Signal[*colorpicker.State], colA, _ *ui.Signal[s.Color], colSig *ui.Signal[*ui.Signal[s.Color]]) {
				colSig.Set(nil)
				tt.Frame()
				colSig.Set(colA)
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stA := colorpicker.NewState(false, colorpicker.FormatHex)
			stB := colorpicker.NewState(false, colorpicker.FormatHex)
			colA := ui.NewSignal(s.Hex("#112233"))
			colB := ui.NewSignal(s.Hex("#445566"))
			stSig := ui.NewSignal(stA)
			colSig := ui.NewSignal(colA)
			openEvents := 0

			tt := testkit.New(t, func() {
				ui.DynamicOn(stSig.Get, func(st *colorpicker.State) {
					ui.DynamicOn(colSig.Get, func(col *ui.Signal[s.Color]) {
						colorpicker.ColorPicker(st, col, colorpicker.Options{
							Label:        prop.Str("Accent"),
							OnOpenChange: func(bool) { openEvents++ },
						})
					})
				})
			}, testkit.WithSize(420, 560), testkit.WithReduceMotion(true))
			tt.SetLocale("en")

			trig := pickerPart(t, tt, ui.RoleColorWell, "Accent")
			pt := ui.Point{X: trig.Bounds.X + trig.Bounds.W/2, Y: trig.Bounds.Y + trig.Bounds.H/2}

			// Press on A, swap source while pressed, release at same point -> must NOT open.
			tt.Press(pt, 0)
			tc.swap(tt, stA, stB, stSig, colA, colB, colSig)
			tt.Release(pt)
			if stA.Open() || stB.Open() || openEvents != 0 {
				t.Fatalf("stale release opened swapped binding: openA=%v openB=%v openEvents=%d", stA.Open(), stB.Open(), openEvents)
			}

			// Fresh click opens active binding cleanly.
			if err := tt.Click("Accent"); err != nil {
				t.Fatal(err)
			}
			cur := stSig.Peek()
			if !cur.Open() || openEvents != 1 {
				t.Fatalf("fresh click did not open active binding: open=%v openEvents=%d", cur.Open(), openEvents)
			}

			// Close and verify independent keyboard activation still works.
			cur.SetOpen(false)
			tt.Frame()
			if err := tt.Focus("Accent"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeySpace)
			if !cur.Open() {
				t.Fatal("independent keyboard activation did not open trigger")
			}
		})
	}
}

func TestSymbolicPaletteColorsAndWideGamutNoOp(t *testing.T) {
	lightNative := *theme.Resolve(theme.AppearanceLight, false).Native
	lightNative.Accent = s.Hex("#1E64F0")
	lightNative.Danger = s.Hex("#D92D20")

	darkNative := *theme.Resolve(theme.AppearanceDark, false).Native
	darkNative.Accent = s.Hex("#5EA0FF")
	darkNative.Danger = s.Hex("#FF6B5E")

	subTheme := ui.NewSignal(&lightNative)
	st := colorpicker.NewState(true, colorpicker.FormatHex)
	col := ui.NewSignal(s.Palette.Accent)
	swatches := []s.Color{s.Palette.Accent, s.Palette.Danger, s.RGB(0, 0, 0)}
	changes := 0

	tt := testkit.New(t, func() {
		ui.Themed(subTheme).Children(func() {
			colorpicker.ColorPicker(st, col, colorpicker.Options{
				Label:    prop.Str("ThemeColor"),
				Swatches: staticSwatches(swatches...),
				OnChange: func(s.Color) { changes++ },
			})
		})
	}, testkit.WithSize(420, 620), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	// 1. Light theme: Accent resolves to #1E64F0 (never black), all 3 swatches have distinct labels & pixels.
	if st.Draft() != "#1E64F0" {
		t.Fatalf("light symbolic draft = %q, want #1E64F0", st.Draft())
	}
	if col.Peek() != s.Palette.Accent || changes != 0 {
		t.Fatalf("initial mount wrote back symbolic color: col=%+v changes=%d", col.Peek(), changes)
	}
	accentBtn, ok := tt.AccessByRole(ui.RoleButton, "Select swatch #1E64F0")
	if !ok || !accentBtn.Checked {
		t.Fatalf("light Accent swatch missing or unselected: ok=%v checked=%v", ok, accentBtn.Checked)
	}
	dangerBtn, ok := tt.AccessByRole(ui.RoleButton, "Select swatch #D92D20")
	if !ok || dangerBtn.Checked {
		t.Fatalf("light Danger swatch missing or wrongly selected: ok=%v checked=%v", ok, dangerBtn.Checked)
	}
	blackBtn, ok := tt.AccessByRole(ui.RoleButton, "Select swatch #000000")
	if !ok || blackBtn.Checked {
		t.Fatalf("literal black swatch missing or wrongly selected: ok=%v checked=%v", ok, blackBtn.Checked)
	}
	imgLight := tt.Image()
	accentPx := imgLight.RGBAAt(int(accentBtn.Bounds.X+accentBtn.Bounds.W/2), int(accentBtn.Bounds.Y+accentBtn.Bounds.H/2))
	dangerPx := imgLight.RGBAAt(int(dangerBtn.Bounds.X+dangerBtn.Bounds.W/2), int(dangerBtn.Bounds.Y+dangerBtn.Bounds.H/2))
	blackPx := imgLight.RGBAAt(int(blackBtn.Bounds.X+blackBtn.Bounds.W/2), int(blackBtn.Bounds.Y+blackBtn.Bounds.H/2))
	if accentPx.B < 200 || dangerPx.R < 180 || (blackPx.R+blackPx.G+blackPx.B) > 20 {
		t.Fatalf("light swatch pixels mismatch: accent=%v danger=%v black=%v", accentPx, dangerPx, blackPx)
	}

	// 2. Pure theme switch to Dark: display & draft update, ZERO host writeback!
	subTheme.Set(&darkNative)
	tt.Frame()
	tt.Frame()
	if col.Peek() != s.Palette.Accent || changes != 0 {
		t.Fatalf("pure theme switch wrote back host color: col=%+v changes=%d", col.Peek(), changes)
	}
	if st.Draft() != "#5EA0FF" {
		t.Fatalf("dark symbolic draft = %q, want #5EA0FF", st.Draft())
	}
	darkAccentBtn, ok := tt.AccessByRole(ui.RoleButton, "Select swatch #5EA0FF")
	if !ok || !darkAccentBtn.Checked {
		t.Fatalf("dark Accent swatch missing or unselected: ok=%v checked=%v", ok, darkAccentBtn.Checked)
	}
	darkDangerBtn, ok := tt.AccessByRole(ui.RoleButton, "Select swatch #FF6B5E")
	if !ok || darkDangerBtn.Checked {
		t.Fatalf("dark Danger swatch missing or wrongly selected: ok=%v checked=%v", ok, darkDangerBtn.Checked)
	}

	// 3. Selecting the Danger symbolic swatch commits resolved dark Danger (not black).
	if err := tt.Click("Select swatch #FF6B5E"); err != nil {
		t.Fatal(err)
	}
	if col.Peek() != s.Hex("#FF6B5E") || changes != 1 {
		t.Fatalf("selecting Danger swatch committed %+v (changes=%d), want #FF6B5E (1)", col.Peek(), changes)
	}

	// 4. Opacity edit on symbolic s.Palette.Accent preserves resolved Dark Accent hue/RGB (not black!).
	col.Set(s.Palette.Accent)
	tt.Frame()
	op := pickerPart(t, tt, ui.RoleSlider, "Opacity")
	tt.ClickAt(ui.Point{X: op.Bounds.X + op.Bounds.W*0.5, Y: op.Bounds.Y + op.Bounds.H/2})
	edited := col.Peek().SRGB()
	if edited.A >= 240 || edited.B < 200 || edited.R < 60 {
		t.Fatalf("opacity edit on symbolic Accent corrupted RGB toward black: got %+v", edited)
	}

	// 5. Wide-gamut no-op negative control: selecting swatch or typing same 8-bit sRGB
	// projection must NOT overwrite the wide-gamut host signal or fire OnChange.
	wideCol := s.Oklch(0.7, 0.25, 145)
	if wideCol == wideCol.SRGB() {
		t.Fatal("test fixture expected an out-of-sRGB wide-gamut color")
	}
	wideProj := wideCol.SRGB()
	wideSt := colorpicker.NewState(true, colorpicker.FormatHex)
	wideSig := ui.NewSignal(wideCol)
	wideChanges := 0
	wideTheme := ui.NewSignal(&lightNative)
	ttWide := testkit.New(t, func() {
		ui.Themed(wideTheme).Children(func() {
			colorpicker.ColorPicker(wideSt, wideSig, colorpicker.Options{
				Label:    prop.Str("Wide"),
				Swatches: staticSwatches(wideProj, s.Hex("#112233")),
				OnChange: func(s.Color) { wideChanges++ },
			})
		})
	}, testkit.WithSize(420, 620), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	ttWide.SetLocale("en")

	projHex := colorpicker.FormatColor(wideProj, colorpicker.FormatHex)
	if err := ttWide.Click("Select swatch " + projHex); err != nil {
		t.Fatal(err)
	}
	wideTheme.Set(&darkNative)
	ttWide.Frame()
	ttWide.Frame()
	if wideSig.Peek() != wideCol || wideChanges != 0 {
		t.Fatalf("no-op wide-gamut selection/theme switch mutated host: got %+v want %+v changes=%d", wideSig.Peek(), wideCol, wideChanges)
	}
}

func TestColorPickerDisabledContract(t *testing.T) {
	var state colorpicker.State
	col := ui.NewSignal(s.Hex("#2f6bff"))
	fires := 0
	testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
		Build: func() ui.Element {
			state = colorpicker.State{}
			return colorpicker.ColorPicker(&state, col, colorpicker.Options{
				Label: prop.Str("Accent"),
				OnOpenChange: func(open bool) {
					if open {
						fires++
					}
				},
			})
		},
		Trigger: func(h *testkit.Harness) {
			state.SetOpen(false)
			h.Frame()
			h.Frame()
			if trig, ok := h.AccessByRole(ui.RoleColorWell, "Accent"); ok && trig.Bounds.W > 0 && trig.Bounds.H > 0 {
				h.ClickAt(testkit.AccessCenter(trig))
				h.Frame()
			}
		},
		Fires: func() int { return fires },
	})
}

func TestColorClipboardRoundTrip(t *testing.T) {
	for _, format := range []colorpicker.Format{colorpicker.FormatHSL, colorpicker.FormatOKLCH} {
		for _, hex := range []string{"#1772EB", "#2F6BFFCC", "#808080", "#0000FF"} {
			text := colorpicker.FormatColor(s.Hex(hex), format)
			got, _, err := colorpicker.ParseColor(text)
			if err != nil || colorpicker.FormatColor(got, colorpicker.FormatHex) != hex {
				t.Errorf("%s via %s became %s (%v)", hex, text, colorpicker.FormatColor(got, colorpicker.FormatHex), err)
			}
		}
	}
}

func TestHueGrabKeepsColor(t *testing.T) {
	st := colorpicker.NewState(true, colorpicker.FormatHex)
	col := ui.NewSignal(s.Hex("#2563EB"))
	h := testkit.New(t, func() { colorpicker.ColorPicker(st, col, colorpicker.Options{Label: prop.Str("Accent")}) }, testkit.WithSize(420, 600), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	r := h.MustAccessByRole(ui.RoleSlider, "Hue").Bounds
	p := r.Center()
	p.X = r.X + 9.5 + (r.W-19)*float32(st.Hue()/360) + 4
	h.ClickAt(p)
	if col.Peek() != s.Hex("#2563EB") {
		t.Fatalf("grabbing hue changed color to %v", col.Peek())
	}
}
