package input_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestNilTypedNilZeroAndConstantClosuresNeverPanicOrEmitStaticEffects(t *testing.T) {
	var nilStrSig *ui.Signal[string]
	var nilListSig *ui.Signal[[]string]
	var nilSegSig *ui.Signal[[]input.InputSegment]
	var nilCode *input.CodeInputState
	var zeroCode input.CodeInputState

	// CodeInputState nil and zero-value methods must never panic.
	if nilCode.Len() != 0 || nilCode.Cell(0) != "" || nilCode.Value() != "" || nilCode.Complete() {
		t.Fatal("nil CodeInputState returned unexpected values")
	}
	nilCode.SetCell(0, "1")
	nilCode.SetCells([]string{"1"})
	nilCode.Resize(4)
	nilCode.Clear()
	if zeroCode.Len() != 0 || zeroCode.Value() != "" || zeroCode.Complete() {
		t.Fatal("zero-value CodeInputState returned unexpected values")
	}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(320), s.Gap(6)).Children(func() {
			input.Input(nil, input.Options{
				LabelFunc:       func() string { return "ConstInput" },
				PlaceholderFunc: func() string { return "placeholder" },
				DisabledFunc:    func() bool { return false },
				ReadOnlyFunc:    func() bool { return false },
				InvalidFunc:     func() bool { return false },
				MaxLengthFunc:   func() int { return 32 },
				BorderColorFunc: func() s.Color { return s.Palette.Border },
			})
			input.PasswordInput(nil, input.Options{Label: "NilPass"})
			input.SearchInput(nil, input.SearchOptions{
				LabelFunc:              func() string { return "ConstSearch" },
				DisableEscapeClearFunc: func() bool { return false },
				ReduceMotionFunc:       func() bool { return true },
			})
			input.FloatInput(nil, input.FloatOptions{
				LabelFunc:        func() string { return "ConstFloat" },
				StyleFunc:        func() input.FloatStyle { return input.FloatNotch },
				ReduceMotionFunc: func() bool { return false },
			})
			input.NumberInput(nil, input.NumberOptions{
				LabelFunc:        func() string { return "ConstNum" },
				MinFunc:          func() string { return "0" },
				MaxFunc:          func() string { return "10" },
				StepFunc:         func() string { return "1" },
				ReduceMotionFunc: func() bool { return false },
			})
			input.DecimalInput(nil, input.DecimalInputOptions{
				LabelFunc: func() string { return "ConstDec" },
				StepFunc:  func() string { return "0.1" },
			})
			input.ActionInput(nil, input.ActionInputOptions{
				Input:      input.Options{Label: "ConstAction"},
				ActionFunc: func() string { return "Go" },
				BusyFunc:   func() bool { return false },
				OnSubmit:   func(string) {},
			})
			input.SelectInput(nilStrSig, nilListSig, nil, input.SelectInputOptions{
				SelectLabelFunc: func() string { return "ConstSel" },
			})
			input.InputGroup(nilStrSig, nilSegSig)
			input.CodeInput(nil, input.CodeInputOptions{
				LabelFunc:    func() string { return "NilCode" },
				DisabledFunc: func() bool { return false },
			})
			input.AutoValue(nil, input.AutoValueOptions{
				LabelFunc:     func() string { return "ConstAuto" },
				AutoValueFunc: func() string { return "default" },
				BadgeLabel:    "Auto",
			})
			input.SettingRow(input.FieldOptions{
				LabelFunc:   func() string { return "ConstRow" },
				StackedFunc: func() bool { return false },
			}, nil)
			input.SettingsGroup(nilStrSig, nilStrSig, nil)
			_ = input.StyleInput(ui.Element{})
			_ = input.StyleFace((*ui.TextInputElement)(nil))
		})
	}, testkit.WithSize(400, 720))

	h.Frame()
	if grp, ok := h.AccessByRole(ui.RoleGroup, "NilCode"); !ok || !grp.Disabled {
		t.Fatalf("nil CodeInput should render disabled empty group: ok=%v grp=%+v", ok, grp)
	}
}

func TestFloatInputPurePaintAnimationBudgetAndMidFlightCancel(t *testing.T) {
	for _, tc := range []struct {
		name  string
		style input.FloatStyle
		app   input.Appearance
	}{
		{"notch-outlined", input.FloatNotch, input.Outlined},
		{"inside-outlined", input.FloatInside, input.Outlined},
		{"notch-underlined", input.FloatNotch, input.Underlined},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value := ui.NewSignal("")
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
					input.FloatInput(value, input.FloatOptions{
						Label:      "Project",
						Appearance: tc.app,
						Style:      tc.style,
					})
				})
			}, testkit.WithSize(360, 140))

			h.Frame()
			if err := h.Click("Project"); err != nil {
				t.Fatal(err)
			}
			// Advance one frame to kick off steady animation, then verify steady frames
			// incur zero node creation and zero layout measurement.
			h.Frame()
			if !h.Animating() {
				t.Fatal("FloatInput did not enter steady animation after focus")
			}
			h.AssertBudget("steady float animation frame", testkit.Budget{
				Made:     testkit.Zero,
				Measured: testkit.Zero,
			}, func() {
				h.Frame()
				h.Frame()
			})

			// Mid-flight window deactivation snaps immediately with zero residual animation.
			h.SetWindowActive(false)
			h.Frame()
			if h.Animating() {
				t.Fatal("window deactivation did not stop FloatInput animation")
			}
		})
	}
}

func TestFloatInputInitiallyOffscreenEmitsZeroIdleFrames(t *testing.T) {
	value := ui.NewSignal("")
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Overflow(s.Clip)).Children(func() {
			ui.Box().Style(s.Height(600))
			input.FloatInput(value, input.FloatOptions{Label: "Offscreen"})
		})
	}, testkit.WithSize(320, 200))

	h.Frame()
	value.Set("populated-offscreen")
	h.Frame()
	h.Frame()
	if h.Animating() || h.FrameRequested() {
		t.Fatalf("offscreen FloatInput scheduled animation frames: animating=%v requested=%v", h.Animating(), h.FrameRequested())
	}
}

func TestNumberInputRollPurePaintBudgetAndScaledScrubWindowToLocal(t *testing.T) {
	t.Run("pure paint numeric roll", func(t *testing.T) {
		value := ui.NewSignal("10")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(260), s.Padding(16)).Children(func() {
				input.NumberInput(value, input.NumberOptions{
					Label: "Count",
					Step:  "1",
				})
			})
		}, testkit.WithSize(320, 120))
		h.SetLocale("en")

		if err := h.Click("Increase"); err != nil {
			t.Fatal(err)
		}
		h.Frame()
		h.AssertBudget("NumberInput steady roll frame", testkit.Budget{
			Made:     testkit.Zero,
			Measured: testkit.Zero,
		}, func() {
			h.Frame()
			h.Frame()
		})
		h.SettleMotion(2 * time.Second)
	})

	t.Run("scrub under scaled ancestor uses WindowToLocal", func(t *testing.T) {
		value := ui.NewSignal("10")
		h := testkit.New(t, func() {
			ui.Box().Style(
				s.Width(260),
				s.Padding(20),
				s.Pose(s.Transform{ScaleX: 2, ScaleY: 2, OriginX: s.Frac(0), OriginY: s.Frac(0)}),
			).Children(func() {
				input.NumberInput(value, input.NumberOptions{
					Label:        "Scaled",
					Step:         "1",
					Scrub:        true,
					ReduceMotion: true,
				})
			})
		}, testkit.WithSize(640, 240))
		h.SetLocale("en")

		field, ok := h.AccessByRole(ui.RoleTextField, "Scaled")
		if !ok {
			t.Fatal("missing Scaled field")
		}
		cx, cy := field.Bounds.X+field.Bounds.W/2, field.Bounds.Y+field.Bounds.H/2
		// At 2x ancestor scale, a 32px window drag is 16px local = +2 steps (10 -> 12).
		h.Press(ui.Point{X: cx, Y: cy}, 0)
		h.MoveTo(ui.Point{X: cx + 32, Y: cy})
		h.Release(ui.Point{X: cx + 32, Y: cy})
		if value.Peek() != "12" {
			t.Fatalf("scaled scrub produced %q, want 12 (local delta 16px = +2 steps)", value.Peek())
		}
	})
}

func TestLiveThemeSwitchAndDynamicThemedSubtree(t *testing.T) {
	value := ui.NewSignal("hello")
	subTheme := ui.NewSignal(theme.Theme(false))
	var ed *ui.TextInputElement

	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(20), s.Gap(12)).Children(func() {
			ui.Themed(subTheme).Children(func() {
				ed = input.Input(value, input.Options{Label: "ThemedInput"})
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
			ed := input.Input(value, input.Options{Label: "Hooked"})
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
