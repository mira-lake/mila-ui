package input_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestNilTypedNilZeroAndConstantClosuresNeverPanicOrEmitStaticEffects(t *testing.T) {
	var nilStrSig *ui.Signal[string]
	var nilSegSig *ui.Signal[[]input.InputSegment]

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(320), s.Gap(6)).Children(func() {
			input.Input(nil, input.Options{
				Label:       func() string { return "ConstInput" },
				Placeholder: func() string { return "placeholder" },
				ReadOnly:    func() bool { return false },
				Invalid:     func() bool { return false },
				MaxLength:   32,
				BorderColor: func() s.Color { return s.Palette.Border },
			})
			input.PasswordInput(nil, input.Options{Label: prop.Str("NilPass")})
			input.SearchInput(nil, input.SearchOptions{
				Label: func() string { return "ConstSearch" },
			})
			input.ActionInput(nil, input.ActionInputOptions{
				Input:    input.Options{Label: prop.Str("ConstAction")},
				Action:   func() string { return "Go" },
				Busy:     func() bool { return false },
				OnSubmit: func(string) {},
			})
			input.SelectInput(nilStrSig, nil, input.SelectInputOptions{
				SelectLabel: func() string { return "ConstSel" },
			})
			input.Group(nilStrSig, nilSegSig)
			input.Group("Constant", []input.InputSegment{{
				Value:    ui.NewSignal(""),
				Options:  input.Options{Label: prop.Str("Segment")},
				Disabled: prop.False,
			}})
			input.SettingRow(input.FieldOptions{
				Label: func() string { return "ConstRow" },
			}, nil)
			input.SettingsGroup(nilStrSig, nilStrSig, nil)
			_ = input.StyleInput(ui.Element{})
			_ = input.StyleFace((*ui.TextInputElement)(nil))
		})
	}, testkit.WithSize(400, 520))

	h.Frame()
}

func TestLiveThemeSwitchAndDynamicThemedSubtree(t *testing.T) {
	value := ui.NewSignal("hello")
	subTheme := ui.NewSignal(theme.Theme(false))
	var ed *ui.TextInputElement

	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(20), s.Gap(12)).Children(func() {
			ui.Themed(subTheme).Children(func() {
				ed = input.Input(value, input.Options{Label: prop.Str("ThemedInput")})
			})
		})
	}, testkit.WithSize(340, 140), testkit.WithMode(theme.AppearanceLight))

	h.Frame()
	lightImg := h.Image().RGBAAt(int(ed.Bounds().X+ed.Bounds().W-10), int(ed.Bounds().Y+ed.Bounds().H/2))

	// Switch subtree ui.Themed(signal) dynamically from Light to Dark.
	subTheme.Set(theme.Theme(true))
	h.Frame()
	h.Frame()
	darkImg := h.Image().RGBAAt(int(ed.Bounds().X+ed.Bounds().W-10), int(ed.Bounds().Y+ed.Bounds().H/2))
	if darkImg == lightImg {
		t.Fatalf("dynamic ui.Themed(signal) switch did not repaint input surface: %v", darkImg)
	}

	// Switch root theme to Pure-Black OLED and back to Light cleanly.
	h.SetMode(theme.AppearanceBlack)
	h.SetMode(theme.AppearanceLight)
}

func TestNonClobberingCallerHooksAndCallerOwnedDisabled(t *testing.T) {
	value := ui.NewSignal("abc")
	callerDraw := 0
	callerDrawOver := 0
	callerObserved := 0
	callerDisabled := ui.NewSignal(false)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(300), s.Padding(16)).Children(func() {
			ed := input.Input(value, input.Options{Label: prop.Str("Hooked")})
			ed.Element.
				Draw(func(*ui.Painter, ui.Rect) { callerDraw++ }).
				DrawOver(func(*ui.Painter, ui.Rect) { callerDrawOver++ }).
				ObserveInput(func(ui.InputEvent) { callerObserved++ }).
				Disabled(callerDisabled)
		})
	}, testkit.WithSize(360, 120))

	h.Frame()
	if callerDraw == 0 || callerDrawOver == 0 {
		t.Fatalf("caller Draw/DrawOver clobbered: draw=%d drawOver=%d", callerDraw, callerDrawOver)
	}
	if err := h.Click("Hooked"); err != nil {
		t.Fatal(err)
	}
	h.Type("d")
	if callerObserved == 0 || value.Peek() != "abcd" {
		t.Fatalf("caller ObserveInput or typing failed: observed=%d value=%q", callerObserved, value.Peek())
	}

	// Caller-owned Disabled on returned element must not be cleared by the control.
	callerDisabled.Set(true)
	h.Frame()
	info, _ := h.AccessByRole(ui.RoleTextField, "Hooked")
	if !info.Disabled {
		t.Fatal("caller-owned Disabled(true) on returned editor was lost")
	}
	h.Type("e")
	if value.Peek() != "abcd" {
		t.Fatalf("caller-disabled editor accepted input: %q", value.Peek())
	}
}
