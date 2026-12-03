package colorpicker_test

import (
	"image/color"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/colorpicker"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestOpenCloseFocusReturnAndFlushHeaderGeometry(t *testing.T) {
	var state colorpicker.State
	color := ui.Hex("#2f6bff")
	var openEvents []bool

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).FillWidth().Padding(16).Children(func() {
			c.Key("accent")
			colorpicker.ColorPicker(c, &state, &color, colorpicker.Options{
				Label:        "Accent",
				OnOpenChange: func(open bool) { openEvents = append(openEvents, open) },
			})
		})
	}, 420, 520)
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

	if !state.Open || !slices.Equal(openEvents, []bool{true}) {
		t.Fatalf("open state=%v events=%v", state.Open, openEvents)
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
	if state.Open || !slices.Equal(openEvents, []bool{true, false}) {
		t.Fatalf("Escape did not close cleanly: open=%v events=%v", state.Open, openEvents)
	}
	if !tt.Focused("Accent") {
		t.Fatal("closing popover did not return focus to RoleColorWell trigger")
	}
	if tt.FramePending() {
		t.Fatal("settled closed picker still requests animation frames")
	}
}

func TestOLEDColorPickerUsesShadowFreeFloatingSurface(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	backdrop := ui.RGB(192, 192, 192)
	var state colorpicker.State
	color := ui.Hex("#2f6bff")
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, app)
		ui.Column(c).Fill().Padding(16).Background(backdrop).Children(func() {
			colorpicker.ColorPicker(c, &state, &color, colorpicker.Options{
				Label: "Accent", ReduceMotion: true,
			})
		})
	}, 420, 560)
	closed := tt.Image()
	state.Open = true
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
				app := theme.NewAppearance(options)
				tok := app.Tokens()
				state := colorpicker.State{Open: true}
				value := ui.Hex("#2f6bff")
				tt := ui.NewTester(func(c *ui.Context) {
					theme.Adopt(c, app)
					ui.Column(c).Fill().Padding(16).Background(ui.Hex("#c0c0c0")).Children(func() {
						colorpicker.ColorPicker(c, &state, &value, colorpicker.Options{
							Label: "Accent", ReduceMotion: true,
						})
					})
				}, 420, 560)
				popup, ok := tt.AccessByRole(ui.RolePopup, "Accent")
				if !ok {
					t.Fatal("picker popup missing")
				}
				img := tt.Image()
				x, y := int(popup.Bounds.X), int(popup.Bounds.Y+popup.Bounds.H/2)
				want := tok.Surface.Overlay
				if mode == theme.AppearanceBlack {
					want = ui.Hex("#000000")
				}
				if got := img.RGBAAt(x+4, y); got.R != want.R || got.G != want.G || got.B != want.B || got.A != 255 {
					t.Errorf("popup face = %v, want %v", got, want)
				}
				if highContrast {
					want := tok.Border.Control
					if got := img.RGBAAt(x, y); got.R != want.R || got.G != want.G || got.B != want.B || got.A != 255 {
						t.Errorf("popup perimeter = %v, want %v", got, want)
					}
				}
			})
		}
	}
}

func TestContinuous2DSVSlidersGrayscaleHueRetentionAndFormatCycle(t *testing.T) {
	var state colorpicker.State
	state.Open = true
	color := ui.Hex("#2f6bff") // hue ~223°

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).FillWidth().Padding(16).Children(func() {
			c.Key("accent")
			colorpicker.ColorPicker(c, &state, &color, colorpicker.Options{
				Label:        "Accent",
				ReduceMotion: true,
			})
		})
	}, 420, 560)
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
	tt.Press(sv.Bounds.X+sv.Bounds.W*0.8, sv.Bounds.Y+sv.Bounds.H*0.2)
	tt.Move(sv.Bounds.X, sv.Bounds.Y+sv.Bounds.H*0.5)
	if color.R != color.G || color.G != color.B {
		t.Fatalf("expected achromatic gray at left edge, got %+v", color)
	}
	if math.Abs(state.Hue()-initialHue) > 0.5 {
		t.Fatalf("grayscale drag lost hue: got %.2f, want %.2f", state.Hue(), initialHue)
	}

	// Drag outside bottom-left bounds while still captured -> pure black, hue still retained.
	tt.Move(sv.Bounds.X-20, sv.Bounds.Y+sv.Bounds.H+25)
	tt.Release(sv.Bounds.X-20, sv.Bounds.Y+sv.Bounds.H+25)
	if color.R != 0 || color.G != 0 || color.B != 0 {
		t.Fatalf("expected pure black at bottom-left capture, got %+v", color)
	}
	if math.Abs(state.Hue()-initialHue) > 0.5 {
		t.Fatalf("pure black drag lost hue: got %.2f, want %.2f", state.Hue(), initialHue)
	}

	// Restore chroma via keyboard Shift+Up and Shift+Right on focused SV square: must resume ~223° blue!
	tt.Key(ui.Shift, ui.KeyUp)
	tt.Key(ui.Shift, ui.KeyUp)
	tt.Key(ui.Shift, ui.KeyRight)
	tt.Key(ui.Shift, ui.KeyRight)
	if !(color.B > color.R && color.B > 0) {
		t.Fatalf("restoring S/V after black did not use retained blue hue: %+v (hue %.2f)", color, state.Hue())
	}

	// Single-frame ClickAt on Hue and Opacity sliders updates hue and alpha immediately.
	hueNode, ok := tt.AccessByRole(ui.RoleSlider, "Hue")
	if !ok {
		t.Fatal("Hue slider not found")
	}
	tt.ClickAt(hueNode.Bounds.X+hueNode.Bounds.W*0.5, hueNode.Bounds.Y+hueNode.Bounds.H*0.5)
	if state.Hue() < 170 || state.Hue() > 190 {
		t.Fatalf("single-frame ClickAt on Hue slider got %.2f, want ~180", state.Hue())
	}
	alphaNode, ok := tt.AccessByRole(ui.RoleSlider, "Opacity")
	if !ok {
		t.Fatal("Opacity slider not found")
	}
	tt.ClickAt(alphaNode.Bounds.X+alphaNode.Bounds.W*0.5, alphaNode.Bounds.Y+alphaNode.Bounds.H*0.5)
	if color.A < 115 || color.A > 140 {
		t.Fatalf("single-frame ClickAt on Opacity slider got A=%d, want ~128", color.A)
	}

	color = ui.Hex("#2f6bff")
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
		if state.Format != wantFmt {
			t.Fatalf("format = %v, want %v", state.Format, wantFmt)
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
	var state colorpicker.State
	state.Open = true
	color := ui.Hex("#2f6bff")
	dark := false

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(dark))
		ui.Column(c).FillWidth().Padding(16).Children(func() {
			c.Key("brand")
			colorpicker.ColorPicker(c, &state, &color, colorpicker.Options{
				Label:        "Brand token",
				ReduceMotion: true,
			})
		})
	}, 440, 560)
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
	if color.A != 204 || color.G < 190 {
		t.Fatalf("unexpected parsed OKLCH color: %+v", color)
	}
	committedBeforeInvalid := color

	// Enter an invalid draft -> Invalid() becomes true, committed color stays intact.
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("not-a-valid-color")
	if !state.Invalid() || !tt.HasText("Invalid color value. Enter Hex, RGB, HSL, or OKLCH.") {
		t.Fatalf("expected invalid draft feedback; invalid=%v texts=%v", state.Invalid(), tt.Texts())
	}
	if color != committedBeforeInvalid {
		t.Fatalf("invalid draft mutated caller color: got %+v, want %+v", color, committedBeforeInvalid)
	}

	// Appearance, locale, and viewport width changes must preserve label, committed value, and active draft.
	dark = true
	tt.SetDark(true)
	tt.SetLocale("zh-Hans")
	tt.SetSize(268, 520)
	tt.Frame()

	if state.Draft() != "not-a-valid-color" || !state.Invalid() {
		t.Fatalf("draft reset across appearance/locale/width change: draft=%q invalid=%v", state.Draft(), state.Invalid())
	}
	if color != committedBeforeInvalid || !tt.HasText("Brand token") || !tt.HasText("颜色值格式无效，请输入有效的 Hex、RGB、HSL 或 OKLCH。") {
		t.Fatalf("label, color, or localized error lost after environment change: color=%+v texts=%v", color, tt.Texts())
	}

	// First Escape cancels the invalid draft edit without closing the popover.
	tt.Key(0, ui.KeyEscape)
	if !state.Open || state.Invalid() || state.Draft() == "not-a-valid-color" {
		t.Fatalf("first Escape should reset draft and keep popover open: open=%v invalid=%v draft=%q", state.Open, state.Invalid(), state.Draft())
	}

	// Second Escape closes the popover and returns focus to trigger.
	tt.Key(0, ui.KeyEscape)
	if state.Open || !tt.Focused("Brand token") {
		t.Fatalf("second Escape should close popover and focus trigger: open=%v focused=%v", state.Open, tt.Focused("Brand token"))
	}

	// input-interactions: explicit caller color backfill overwrites an active draft directly; SetDraft("") clears directly.
	state.Open = true
	tt.Frame()
	if err := tt.Click("颜色值"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("#12345") // invalid in-progress draft
	if !state.Invalid() {
		t.Fatal("expected #12345 to be invalid")
	}
	color = ui.Hex("#d97757") // explicit host backfill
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
	var state colorpicker.State
	state.Open = true
	color := ui.Color{R: 47, G: 107, B: 255, A: 204} // #2F6BFF at 80% alpha
	var bg *ui.Color
	swatches := []ui.Color{ui.Hex("#2867a8"), ui.Hex("#a64e35"), ui.Hex("#367653")}

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).FillWidth().Padding(16).Children(func() {
			c.Key("picker")
			colorpicker.ColorPicker(c, &state, &color, colorpicker.Options{
				Label:            "Accent",
				Background:       bg,
				ShowContrast:     true,
				Swatches:         swatches,
				MaxSwatches:      4,
				ReduceMotion:     true,
				OnSwatchesChange: func(next []ui.Color) { swatches = next },
			})
		})
	}, 420, 600)
	tt.SetLocale("en")

	// Missing background must report Unknown background without fabricating any WCAG grade.
	if !tt.HasText("Unknown background") || tt.HasText("AAA") || tt.HasText("AA") {
		t.Fatalf("nil background fabricated contrast grade: %v", tt.Texts())
	}

	// Translucent background is also unknown because its backdrop is unspecified.
	translucentBg := ui.RGBA(255, 255, 255, 0.5)
	bg = &translucentBg
	tt.Frame()
	if !tt.HasText("Unknown background") {
		t.Fatalf("translucent background must report Unknown background: %v", tt.Texts())
	}

	// Opaque white background composites #2F6BFFCC -> 3.27:1 (AA large).
	white := ui.Hex("#ffffff")
	bg = &white
	tt.Frame()
	if !tt.HasText("3.27:1") || !tt.HasText("AA large") {
		t.Fatalf("expected composited 3.27:1 AA large reading, got %v", tt.Texts())
	}

	// Add current color to swatches (up to MaxSwatches=4, then Add button hides).
	if err := tt.Click("Save current color"); err != nil {
		t.Fatal(err)
	}
	if len(swatches) != 4 || swatches[3] != color {
		t.Fatalf("Save current color did not append: %+v", swatches)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Save current color"); ok {
		t.Fatal("Save current color button remained visible at MaxSwatches")
	}

	// Select first swatch (#2867A8), reorder right with Alt+KeyRight, then delete with KeyDelete.
	if err := tt.Click("Select swatch #2867A8"); err != nil {
		t.Fatal(err)
	}
	if color != ui.Hex("#2867a8") {
		t.Fatalf("clicking swatch did not select #2867a8: %+v", color)
	}
	tt.Key(ui.Alt, ui.KeyRight)
	if swatches[0] != ui.Hex("#a64e35") || swatches[1] != ui.Hex("#2867a8") {
		t.Fatalf("Alt+Right did not reorder swatch: %+v", swatches)
	}
	tt.Key(0, ui.KeyDelete)
	if len(swatches) != 3 || slices.Contains(swatches, ui.Hex("#2867a8")) {
		t.Fatalf("Delete key did not remove focused swatch: %+v", swatches)
	}

	// Right-click context menu on first swatch (#A64E35) -> Move later.
	if err := tt.RightClick("Select swatch #A64E35"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Move later"); err != nil {
		t.Fatal(err)
	}
	if swatches[0] != ui.Hex("#367653") || swatches[1] != ui.Hex("#a64e35") {
		t.Fatalf("context menu Move later did not reorder swatches: %+v", swatches)
	}
	if !state.Open {
		t.Fatal("swatch context menu action unexpectedly closed parent color picker")
	}
}

func TestRTLMirroringAndDisabledReadOnlyProtection(t *testing.T) {
	var state colorpicker.State
	state.Open = true
	color := ui.Hex("#ff0000")
	readOnly := false
	disabled := false
	swatches := []ui.Color{ui.Hex("#112233"), ui.Hex("#445566")}

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).FillWidth().Padding(16).Children(func() {
			c.Key("rtl-picker")
			colorpicker.ColorPicker(c, &state, &color, colorpicker.Options{
				Label:            "Tint",
				Swatches:         swatches,
				ReadOnly:         readOnly,
				Disabled:         disabled,
				ReduceMotion:     true,
				OnSwatchesChange: func(next []ui.Color) { swatches = next },
			})
		})
	}, 420, 560)
	tt.SetLocale("en")
	tt.SetDirection(ui.RightToLeft)

	// In RTL, S=0 is on the right edge of the SV canvas and S=1 is on the left edge.
	sv, ok := tt.AccessByRole(ui.RoleSlider, "Saturation and brightness")
	if !ok {
		t.Fatal("2D SV slider missing in RTL")
	}
	tt.ClickAt(sv.Bounds.X+sv.Bounds.W-2, sv.Bounds.Y+2) // top-right in RTL -> S=0, V=1 (white)
	if color.R < 250 || color.G < 250 || color.B < 250 {
		t.Fatalf("RTL top-right click should be ~white (S=0, V=1), got %+v", color)
	}

	// ReadOnly sets non-text controls Disabled (without 50% dimming), keeps TextInput ReadOnly,
	// allows format cycling, and blocks all color/swatch mutations.
	locked := color
	readOnly = true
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
	if state.Format != colorpicker.FormatRGB {
		t.Fatalf("expected format cycle in ReadOnly mode, got %v", state.Format)
	}

	hueNode, _ := tt.AccessByRole(ui.RoleSlider, "Hue")
	alphaNode, _ := tt.AccessByRole(ui.RoleSlider, "Opacity")
	tt.ClickAt(sv.Bounds.X+2, sv.Bounds.Y+sv.Bounds.H-2)
	tt.ClickAt(hueNode.Bounds.X+hueNode.Bounds.W*0.3, hueNode.Bounds.Y+hueNode.Bounds.H*0.5)
	tt.ClickAt(alphaNode.Bounds.X+alphaNode.Bounds.W*0.3, alphaNode.Bounds.Y+alphaNode.Bounds.H*0.5)
	_ = tt.Click("Color value")
	tt.Type("#00ff00")
	_ = tt.Click("Select swatch #112233")
	_ = tt.Click("Save current color")
	tt.Key(0, ui.KeyDelete)
	if color != locked || len(swatches) != 2 {
		t.Fatalf("ReadOnly allowed mutation: color=%+v swatches=%+v", color, swatches)
	}

	// Disabled closes an open panel and prevents reopening.
	disabled = true
	tt.Frame()
	if state.Open {
		t.Fatal("Disabled picker remained open")
	}
	_ = tt.Click("Tint")
	if state.Open {
		t.Fatal("Disabled picker opened on click")
	}
}

func TestNarrowUpwardShortViewportFlushGeometryAndSystemReduceMotion(t *testing.T) {
	for _, tc := range []struct {
		name       string
		w, h       int
		topSpacerH float32
	}{
		{name: "narrow-390x844-upward", w: 390, h: 844, topSpacerH: 536},
		{name: "short-420x260-scrollable", w: 420, h: 260, topSpacerH: 16},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state colorpicker.State
			color := ui.Hex("#2f6bff")

			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				ui.Column(c).FillWidth().Padding(16).Children(func() {
					ui.Box(c).Size(10, tc.topSpacerH)
					c.Key("accent")
					colorpicker.ColorPicker(c, &state, &color, colorpicker.Options{
						Label: "Accent",
					})
				})
			}, tc.w, tc.h)
			tt.SetLocale("en")
			// System-level ReduceMotion preference without Options.ReduceMotion.
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})

			well, ok := tt.AccessByRole(ui.RoleColorWell, "Accent")
			if !ok {
				t.Fatal("RoleColorWell trigger missing")
			}
			if err := tt.Click("Accent"); err != nil {
				t.Fatal(err)
			}
			// System-level ReduceMotion must open with zero pending animation frames.
			if tt.FramePending() {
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
	var state colorpicker.State
	state.Open = true
	color := ui.Hex("#4d80cc")

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).FillWidth().Padding(16).Children(func() {
			c.Key("accent")
			colorpicker.ColorPicker(c, &state, &color, colorpicker.Options{
				Label:        "Accent",
				ReduceMotion: true,
			})
		})
	}, 420, 560)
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
	tt.ClickAt(sv.Bounds.X+sv.Bounds.W*0.5, sv.Bounds.Y+sv.Bounds.H*0.5)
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
	if c, clamped, err := colorpicker.ParseColor("Transparent"); err != nil || clamped || c != (ui.Color{}) {
		t.Fatalf("ParseColor(Transparent) = (%+v, %v, %v)", c, clamped, err)
	}
	if c, clamped, err := colorpicker.ParseColor("oklch(75% 1e300 145)"); err != nil || !clamped || c != (ui.Color{R: 0, G: 214, B: 0, A: 255}) {
		t.Fatalf("ParseColor(oklch extreme chroma) = (%+v, %v, %v)", c, clamped, err)
	}
	for a := range 256 {
		orig := ui.Color{R: 47, G: 107, B: 255, A: uint8(a)}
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
	wide := ui.Oklch(0.75, 0.35, 145)
	srgb := wide.SRGB()
	white := ui.Hex("#ffffff")
	if colorpicker.FormatColor(wide, colorpicker.FormatHex) != colorpicker.FormatColor(srgb, colorpicker.FormatHex) {
		t.Fatalf("wide color FormatColor did not project via SRGB(): %s vs %s",
			colorpicker.FormatColor(wide, colorpicker.FormatHex), colorpicker.FormatColor(srgb, colorpicker.FormatHex))
	}
	if colorpicker.Contrast(wide, white) != colorpicker.Contrast(srgb, white) {
		t.Fatal("wide color Contrast did not project via SRGB()")
	}

	var state colorpicker.State
	state.Open = true
	color := ui.Hex("#2f6bff")
	changeCount := 0

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).FillWidth().Padding(16).Children(func() {
			c.Key("accent")
			colorpicker.ColorPicker(c, &state, &color, colorpicker.Options{
				Label:        "Accent",
				ReduceMotion: true,
				OnChange:     func(ui.Color) { changeCount++ },
			})
		})
	}, 440, 560)
	tt.SetLocale("en")

	// Type shorthand #f80 -> keeps "#f80" while focused, normalizes to "#FF8800" on Tab blur without extra OnChange.
	if err := tt.Click("Color value"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("#f80")
	if state.Draft() != "#f80" || color != ui.Hex("#ff8800") || changeCount != 1 {
		t.Fatalf("typed #f80: draft=%q color=%+v changeCount=%d", state.Draft(), color, changeCount)
	}
	tt.Key(0, ui.KeyTab) // blur editor
	tt.Frame()
	if state.Draft() != "#FF8800" || changeCount != 1 {
		t.Fatalf("blur normalization failed: draft=%q changeCount=%d", state.Draft(), changeCount)
	}

	// Same-color host restore via ResetDraft cancels an active invalid draft even when *color is unchanged.
	if err := tt.Click("Color value"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("bad-draft")
	if !state.Invalid() {
		t.Fatal("expected bad-draft to mark state invalid")
	}
	state.ResetDraft(color)
	tt.Frame()
	if state.Invalid() || state.Draft() != "#FF8800" || changeCount != 1 {
		t.Fatalf("ResetDraft with same color failed: invalid=%v draft=%q changeCount=%d", state.Invalid(), state.Draft(), changeCount)
	}

	// Gray/black HSL and OKLCH lightness edits must preserve retained working hue (~223°).
	color = ui.Hex("#2f6bff")
	tt.Frame()
	blueHue := state.Hue()
	sv, _ := tt.AccessByRole(ui.RoleSlider, "Saturation and brightness")
	tt.ClickAt(sv.Bounds.X, sv.Bounds.Y+sv.Bounds.H*0.5) // gray (S=0, V=0.5)
	state.Format = colorpicker.FormatHSL
	tt.Frame()
	if err := tt.Click("Color value"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("hsl(0 0% 70%)")
	if math.Abs(state.Hue()-blueHue) > 0.5 {
		t.Fatalf("editing achromatic HSL lightness lost retained hue: got %.2f, want %.2f", state.Hue(), blueHue)
	}

	tt.ClickAt(sv.Bounds.X+sv.Bounds.W*0.6, sv.Bounds.Y+sv.Bounds.H) // pure black with S=0.6
	state.Format = colorpicker.FormatOKLCH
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
	var state colorpicker.State
	state.Open = true
	dup := ui.Hex("#2f6bff")
	mid := ui.Hex("#d97757")
	end := ui.Hex("#367653")
	color := dup
	swatches := []ui.Color{dup, mid, dup, end}

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).FillWidth().Padding(16).Children(func() {
			c.Key("picker")
			colorpicker.ColorPicker(c, &state, &color, colorpicker.Options{
				Label:            "Accent",
				Swatches:         swatches,
				ReduceMotion:     true,
				OnSwatchesChange: func(next []ui.Color) { swatches = next },
			})
		})
	}, 420, 560)
	tt.SetLocale("en")

	first, ok := tt.AccessByRole(ui.RoleButton, "Select swatch #2F6BFF")
	if !ok {
		t.Fatal("first duplicate swatch not found")
	}
	// Drag first swatch (#2F6BFF at idx 0)向右 across two slots (34px stride -> +68px -> idx 2).
	startX := first.Bounds.X + first.Bounds.W*0.5
	startY := first.Bounds.Y + first.Bounds.H*0.5
	tt.Press(startX, startY)
	tt.Move(startX+36, startY)
	tt.Move(startX+72, startY)
	tt.Release(startX+72, startY)

	want := []ui.Color{mid, dup, dup, end}
	if !slices.Equal(swatches, want) {
		t.Fatalf("pointer drag with duplicate swatches got %+v, want %+v", swatches, want)
	}
}

func TestColorPickerUnmountImmediatelyRemovesPaintedPopup(t *testing.T) {
	var state colorpicker.State
	color := ui.Hex("#2f6bff")
	mounted := true
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(16).Background(ui.Hex("#ccddee")).Children(func() {
			if mounted {
				colorpicker.ColorPicker(c.Key("picker"), &state, &color, colorpicker.Options{Label: "Accent"})
			}
		})
	}, 440, 560)
	state.Open = true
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
	state.Open = false
	tt.Frame()
	if tt.Image().RGBAAt(x, y) == canvas {
		t.Fatal("ordinary close lost its exit animation")
	}
	tt.Advance(time.Second)
	state.Open = true
	tt.Frame()
	tt.Advance(time.Second)
	mounted = false
	tt.Frame()
	if got := tt.Image().RGBAAt(x, y); got != canvas {
		t.Fatalf("unmounted picker left its exit popup painted: got %v, want %v", got, canvas)
	}
}

func TestColorPickerPopupRetiresOnUnavailableOwnerAndBlocksAdoption(t *testing.T) {
	for _, mode := range []string{"ancestor-disabled", "late-ancestor-disabled", "late-action-swatch", "route-hidden", "window-hidden"} {
		t.Run(mode, func(t *testing.T) {
			var state colorpicker.State
			initial := ui.Hex("#2f6bff")
			picked := initial
			alt := ui.Hex("#ff3300")
			unavailable := false
			changes, builds := 0, 0
			tt := ui.NewTester(func(c *ui.Context) {
				builds++
				c.SetTheme(theme.Theme(false))
				route := ui.Column(c).FillWidth().Padding(16).
					Hidden(unavailable && mode == "route-hidden").
					Disabled(unavailable && mode == "ancestor-disabled")
				route.Children(func() {
					c.Key("picker")
					colorpicker.ColorPicker(c, &state, &picked, colorpicker.Options{
						Label:    "Accent",
						Swatches: []ui.Color{initial, alt},
						OnChange: func(ui.Color) { changes++ },
					})
				})
				if mode == "late-ancestor-disabled" || mode == "late-action-swatch" {
					route.Disabled(unavailable)
				}
			}, 440, 560)
			tt.SetLocale("en")

			if err := tt.Click("Accent"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)
			if !state.Open {
				t.Fatal("color picker did not open")
			}
			if _, ok := tt.AccessByRole(ui.RolePopup, "Accent"); !ok {
				t.Fatal("color picker popup missing")
			}
			swatchBtn, ok := tt.AccessByRole(ui.RoleButton, "Select swatch #FF3300")
			if !ok {
				t.Fatal("alt swatch missing")
			}

			unavailable = true
			switch mode {
			case "window-hidden":
				tt.SetWindowHidden(true)
				tt.Frame()
			case "late-action-swatch":
				tt.ClickAt(swatchBtn.Bounds.X+swatchBtn.Bounds.W/2, swatchBtn.Bounds.Y+swatchBtn.Bounds.H/2)
				tt.Frame()
			default:
				tt.Frame()
			}

			if state.Open || picked != initial || changes != 0 {
				t.Fatalf("%s: open=%t color=%+v changes=%d, want closed/initial/0", mode, state.Open, picked, changes)
			}
			if _, ok := tt.AccessByRole(ui.RolePopup, "Accent"); ok {
				t.Fatalf("%s: popup stayed mounted after becoming unavailable", mode)
			}
			if tt.FramePending() {
				t.Fatalf("%s: retired picker left animation frame pending", mode)
			}
			idle := builds
			tt.Advance(time.Second)
			if builds != idle {
				t.Fatalf("%s: retired picker caused %d idle builds", mode, builds-idle)
			}

			// Restoring availability keeps the popup closed until user clicks again.
			unavailable = false
			if mode == "window-hidden" {
				tt.SetWindowHidden(false)
			}
			tt.Frame()
			if state.Open {
				t.Fatalf("%s: popup resurrected on restore", mode)
			}
			if err := tt.Click("Accent"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)
			if err := tt.Click("Select swatch #FF3300"); err != nil {
				t.Fatal(err)
			}
			if picked != alt || changes != 1 {
				t.Fatalf("%s: fresh adoption after restore failed: color=%+v changes=%d", mode, picked, changes)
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
			app := theme.NewAppearance(ao)
			tok := app.Tokens()
			var state colorpicker.State
			picked := ui.Hex("#2f6bff")
			bg := ui.Hex("#ffffff")
			swatches := []ui.Color{picked, ui.Hex("#d97757")}
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, app)
				ui.Column(c).Fill().Padding(16).Background(tok.Surface.Canvas).Children(func() {
					c.Key("picker")
					colorpicker.ColorPicker(c, &state, &picked, colorpicker.Options{
						Label:            "Accent",
						Background:       &bg,
						ShowContrast:     true,
						Swatches:         swatches,
						ReduceMotion:     true,
						OnSwatchesChange: func(next []ui.Color) { swatches = next },
					})
				})
			}, 440, 580)
			tt.SetLocale("en")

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

			// Saved swatch (28x28, unified RadiusControl = 4): (dx=3, dy=1) lies inside
			// radius-4 well (dist 3.16 < 4), whereas legacy radius-7 left it outside (dist 7.21 > 7).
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
			// Selected inner ring (selectInset = 3) renders bright white inset stroke on all 4 sides.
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
			// Focus ring around focused swatch renders Focus.Ring outside its perimeter.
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

			// Contrast grade badge and swatch context menu render cleanly.
			if !tt.HasText("AA") && !tt.HasText("AAA") && !tt.HasText("AA Large") && !tt.HasText("Fail") {
				t.Fatal("contrast badge missing")
			}
			tt.RightClickAt(sb.X+sb.W/2, sb.Y+sb.H/2)
			if !tt.HasText("Remove") {
				t.Fatal("swatch context menu did not open")
			}
		})
	}
}

func TestGamutClampedHintSurvivesSubmitBlurAndFormatCycleAndClearsOnNewEdit(t *testing.T) {
	var state colorpicker.State
	state.Open = true
	state.Format = colorpicker.FormatRGB
	color := ui.Hex("#2563eb")
	sameColor := color
	active := &color
	swatches := []ui.Color{ui.Hex("#2867a8")}

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).FillWidth().Padding(16).Children(func() {
			c.Key("accent")
			colorpicker.ColorPicker(c, &state, active, colorpicker.Options{
				Label:        "Accent",
				Swatches:     swatches,
				ReduceMotion: true,
			})
		})
	}, 440, 560)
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
	if state.Draft() != colorpicker.FormatColor(*active, colorpicker.FormatRGB) {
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
	if state.Draft() != colorpicker.FormatColor(*active, colorpicker.FormatRGB) {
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
	if state.Format != colorpicker.FormatHSL || state.Draft() != colorpicker.FormatColor(*active, colorpicker.FormatHSL) {
		t.Fatalf("format cycle did not switch and normalize draft: format=%v draft=%q", state.Format, state.Draft())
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

	// 5. Rebinding to a different *ui.Color pointer holding the same sRGB value clears the clamped hint.
	typeOutOfGamut()
	sameColor = *active
	active = &sameColor
	tt.Frame()
	if state.Clamped() || tt.HasText("Mapped into sRGB gamut.") {
		t.Fatalf("same-value pointer rebind did not clear clamped hint: clamped=%v texts=%q", state.Clamped(), tt.Texts())
	}

	// 6. ResetDraft clears the clamped hint while staying open.
	typeOutOfGamut()
	state.ResetDraft(*active)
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
	if state.Open || state.Clamped() {
		t.Fatalf("closing picker did not reset clamped hint: open=%v clamped=%v", state.Open, state.Clamped())
	}
}
