package colorpicker_test

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/colorpicker"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestOpenCloseFocusReturnAndFlushHeaderGeometry(t *testing.T) {
	var state colorpicker.ColorPickerState
	color := ui.Hex("#2f6bff")
	var openEvents []bool

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).FillWidth().Padding(16).Children(func() {
			c.Key("accent")
			colorpicker.ColorPicker(c, &state, &color, colorpicker.ColorPickerOptions{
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
	hdr, ok := tt.AccessByRole(ui.RoleButton, "Collapse color picker")
	if !ok {
		t.Fatal("expanded collapse header not found")
	}
	// Panel attaches flush at top-start of trigger so swatch/header aligns with trigger.
	if math.Abs(float64(hdr.Bounds.X-well.Bounds.X)) > 2 || math.Abs(float64(hdr.Bounds.Y-well.Bounds.Y)) > 2 {
		t.Fatalf("header bounds %+v not aligned with trigger %+v", hdr.Bounds, well.Bounds)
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

func TestContinuous2DSVSlidersGrayscaleHueRetentionAndFormatCycle(t *testing.T) {
	var state colorpicker.ColorPickerState
	state.Open = true
	color := ui.Hex("#2f6bff") // hue ~223°

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).FillWidth().Padding(16).Children(func() {
			c.Key("accent")
			colorpicker.ColorPicker(c, &state, &color, colorpicker.ColorPickerOptions{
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
	var state colorpicker.ColorPickerState
	state.Open = true
	color := ui.Hex("#2f6bff")
	dark := false

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(dark))
		ui.Column(c).FillWidth().Padding(16).Children(func() {
			c.Key("brand")
			colorpicker.ColorPicker(c, &state, &color, colorpicker.ColorPickerOptions{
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
	var state colorpicker.ColorPickerState
	state.Open = true
	color := ui.Color{R: 47, G: 107, B: 255, A: 204} // #2F6BFF at 80% alpha
	var bg *ui.Color
	swatches := []ui.Color{ui.Hex("#2867a8"), ui.Hex("#a64e35"), ui.Hex("#367653")}

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).FillWidth().Padding(16).Children(func() {
			c.Key("picker")
			colorpicker.ColorPicker(c, &state, &color, colorpicker.ColorPickerOptions{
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
	var state colorpicker.ColorPickerState
	state.Open = true
	color := ui.Hex("#ff0000")
	readOnly := false
	disabled := false
	swatches := []ui.Color{ui.Hex("#112233"), ui.Hex("#445566")}

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).FillWidth().Padding(16).Children(func() {
			c.Key("rtl-picker")
			colorpicker.ColorPicker(c, &state, &color, colorpicker.ColorPickerOptions{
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

	// ReadOnly blocks SV, slider, text edit, and swatch add/remove/select mutations while keeping panel readable.
	locked := color
	readOnly = true
	tt.Frame()
	tt.ClickAt(sv.Bounds.X+2, sv.Bounds.Y+sv.Bounds.H-2)
	_ = tt.Click("Select swatch #112233")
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
