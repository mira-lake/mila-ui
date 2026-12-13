package input_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	buttonui "github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	themeui "github.com/mira-lake/mila-ui/ui/theme"
)

func TestInputDecorationsDoNotChangeDraftAndRetainNativeUndo(t *testing.T) {
	value := ui.NewSignal("")
	icon := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(330)).Children(func() {
			input.Input(value, input.Options{
				Label:       prop.Str("Amount"),
				Prefix:      prop.Str("¥"),
				Suffix:      prop.Str("RMB"),
				Placeholder: prop.Str("Enter amount"),
				Icon: func() *ui.SVG {
					if icon.Get() {
						return icons.Search()
					}
					return nil
				},
			})
		})
	}, testkit.WithSize(390, 200))

	if value.Peek() != "" {
		t.Fatal("placeholder or decorations became a value")
	}
	if err := h.Click("Amount"); err != nil {
		t.Fatal(err)
	}
	h.Type("12.50")
	if value.Peek() != "12.50" {
		t.Fatalf("decorated value=%q", value.Peek())
	}
	icon.Set(false)
	h.Frame()
	h.Key(ui.Ctrl, ui.KeyZ)
	if value.Peek() == "12.50" {
		t.Fatal("decoration change replaced native undo state")
	}
}

func TestActionInputCapturesCurrentValueAndBusyKeepsNewDraft(t *testing.T) {
	value := ui.NewSignal("first")
	busy := ui.NewSignal(false)
	var sent []string
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(330)).Children(func() {
			input.ActionInput(value, input.ActionInputOptions{
				Input:    input.Options{Label: prop.Str("Query"), Prefix: prop.Str("https://")},
				Action:   prop.Str("Search"),
				Icon:     icons.Search,
				Progress: true,
				Busy:     busy.Get,
				OnSubmit: func(v string) { sent = append(sent, v); busy.Set(true) },
			})
		})
	}, testkit.WithSize(390, 200))

	if err := h.Click("Query"); err != nil {
		t.Fatal(err)
	}
	h.Key(0, ui.KeyEnter)
	if len(sent) != 1 || sent[0] != "first" || !busy.Peek() {
		t.Fatal("Enter did not submit current draft once")
	}
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("second")
	_ = h.Click("Search")
	h.Key(0, ui.KeyEnter)
	if value.Peek() != "second" || len(sent) != 1 {
		t.Fatal("busy action erased editing or submitted again")
	}
	busy.Set(false)
	h.Frame()
	if err := h.Click("Search"); err != nil {
		t.Fatal(err)
	}
	if len(sent) != 2 || sent[1] != "second" {
		t.Fatal("button and Enter do not share value ownership")
	}
}

func TestPasswordRevealPreservesValueAndNativeEditor(t *testing.T) {
	value := ui.NewSignal("local-example")
	visible := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(300)).Children(func() {
			input.PasswordInput(value, input.Options{Label: prop.Str("Password"), Reveal: visible})
		})
	}, testkit.WithSize(390, 200))
	h.SetLocale("zh-Hans")

	before, _ := h.AccessNamed("Password")
	if !before.Password {
		t.Fatal("not masked initially")
	}
	if err := h.Click("显示密码"); err != nil {
		t.Fatal(err)
	}
	after, _ := h.AccessNamed("Password")
	if !visible.Peek() || after.Password || value.Peek() != "local-example" || before.Bounds.W != after.Bounds.W {
		t.Fatal("reveal changed value or geometry")
	}
	if err := h.Click("隐藏密码"); err != nil {
		t.Fatal(err)
	}
	if err := h.Click("Password"); err != nil {
		t.Fatal(err)
	}
	h.Key(ui.Ctrl, ui.KeyA)
	h.Key(ui.Ctrl, ui.KeyC)
	if h.Clipboard() == value.Peek() {
		t.Fatal("masked password was exposed through copy")
	}
}

func TestCodeInputTypingPasteBackspaceAndNoAutomaticSubmit(t *testing.T) {
	state := input.NewCodeInput(6)
	h := testkit.New(t, func() {
		input.CodeInput(state, input.CodeInputOptions{Label: prop.Str("Code"), Uppercase: true})
	}, testkit.WithSize(390, 150))
	h.SetLocale("zh-Hans")

	if err := h.Click("Code第1位"); err != nil {
		t.Fatal(err)
	}
	h.Type("a")
	if state.Cell(0) != "A" || !h.Focused("Code第2位") {
		t.Fatal("typing did not normalize and advance")
	}
	h.Key(0, ui.KeyBackspace)
	if state.Cell(0) != "" || !h.Focused("Code第1位") {
		t.Fatal("empty backspace did not clear and return")
	}
	if err := h.Click("Code第3位"); err != nil {
		t.Fatal(err)
	}
	h.SetClipboard("ab-12 cd")
	h.Key(ui.Ctrl, ui.KeyV)
	if state.Value() != "AB12CD" || !state.Complete() {
		t.Fatalf("full paste=%q", state.Value())
	}
	if !h.Focused("Code第6位") {
		t.Fatal("paste focus not on final slot")
	}
	h.Key(0, ui.KeyEnter)
	if state.Value() != "AB12CD" {
		t.Fatal("Enter changed a completed code")
	}
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("z")
	if state.Cell(5) != "Z" {
		t.Fatal("selected final slot could not be replaced")
	}
}

func TestCodeInputRejectsInvalidPasteAndDisabledEditing(t *testing.T) {
	state := input.NewCodeInput(6)
	disabled := ui.NewSignal(false)
	h := testkit.New(t, func() {
		input.CodeInput(state, input.CodeInputOptions{Label: prop.Str("Digits")}).Disabled(disabled)
	}, testkit.WithSize(390, 150))
	h.SetLocale("zh-Hans")

	if err := h.Click("Digits第1位"); err != nil {
		t.Fatal(err)
	}
	h.SetClipboard("12x456")
	h.Key(ui.Ctrl, ui.KeyV)
	if state.Value() != "" {
		t.Fatal("invalid paste was silently partially accepted")
	}
	h.SetClipboard("123456")
	h.Key(ui.Ctrl, ui.KeyV)
	disabled.Set(true)
	h.Frame()
	h.Type("9")
	h.Key(0, ui.KeyBackspace)
	if state.Value() != "123456" {
		t.Fatal("disabled code was edited")
	}
}

func TestDecimalInputUsesExactNativeStepsAndBounds(t *testing.T) {
	value := ui.NewSignal("0.10")
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(240)).Children(func() {
			input.DecimalInput(value, input.DecimalInputOptions{Label: prop.Str("Price"), Min: "0.00", Max: "0.30", Step: "0.10"})
		})
	}, testkit.WithSize(390, 200))
	h.SetLocale("en")
	if err := h.Click("Increase"); err != nil {
		t.Fatal(err)
	}
	if value.Peek() != "0.20" {
		t.Fatalf("first step=%q", value.Peek())
	}
	if err := h.Click("Increase"); err != nil {
		t.Fatal(err)
	}
	_ = h.Click("Increase")
	if value.Peek() != "0.30" {
		t.Fatal("native maximum not respected")
	}
}

func TestInputGroupAndSelectKeepIndependentValues(t *testing.T) {
	area := ui.NewSignal("0571")
	phone := ui.NewSignal("12345678")
	province := ui.NewSignal("浙江")
	address := ui.NewSignal("西湖区")

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(340), s.Gap(20)).Children(func() {
			input.InputGroup("Phone", []input.InputSegment{
				{ID: "area", Value: area, Width: 88, Options: input.Options{Label: prop.Str("Area")}},
				{ID: "number", Value: phone, Options: input.Options{Label: prop.Str("Phone number")}},
			})
			input.SelectInput(province, address, input.SelectInputOptions{
				SelectLabel: prop.Str("Province"),
				Choices:     func() []string { return []string{"浙江", "江苏"} },
				Input:       input.Options{Label: prop.Str("Address")},
			})
		})
	}, testkit.WithSize(390, 300))

	if err := h.Click("Area"); err != nil {
		t.Fatal(err)
	}
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("021")
	if area.Peek() != "021" || phone.Peek() != "12345678" {
		t.Fatal("editing one segment changed its neighbor")
	}
	if err := h.Click("Province"); err != nil {
		t.Fatal(err)
	}
	if err := h.Click("江苏"); err != nil {
		t.Fatal(err)
	}
	if province.Peek() != "江苏" || address.Peek() != "西湖区" {
		t.Fatal("choice change replaced typed address")
	}
}

func TestActionInputDoesNotSubmitWhileIMEComposes(t *testing.T) {
	value := ui.NewSignal("")
	calls := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(320)).Children(func() {
			input.ActionInput(value, input.ActionInputOptions{
				Input:    input.Options{Label: prop.Str("IME query")},
				Action:   prop.Str("Go"),
				OnSubmit: func(string) { calls++ },
			})
		})
	}, testkit.WithSize(390, 200))

	if err := h.Click("IME query"); err != nil {
		t.Fatal(err)
	}
	h.Compose("中文", 2)
	h.Key(0, ui.KeyEnter)
	if calls != 0 {
		t.Fatal("composition Enter submitted a job")
	}
	h.Compose("", 0)
	h.Type("中文内容")
	h.Key(0, ui.KeyEnter)
	if calls != 1 {
		t.Fatal("normal Enter did not submit after composition")
	}
}

func TestDecimalInputContainsNativeControlsInOneField(t *testing.T) {
	for _, mode := range []themeui.AppearanceMode{themeui.AppearanceLight, themeui.AppearanceDark} {
		t.Run(string(mode), func(t *testing.T) {
			value := ui.NewSignal("5")
			disabled := ui.NewSignal(false)
			var fieldEl ui.Element
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(240)).Children(func() {
					fieldEl = input.DecimalInput(value, input.DecimalInputOptions{
						Label: prop.Str("Quantity"),
						Min:   "0",
						Max:   "10",
					}).Disabled(disabled)
				})
			}, testkit.WithSize(390, 200), testkit.WithMode(mode))
			h.SetLocale("en")
			h.Frame()

			frame := fieldEl.Bounds()
			if frame.H != buttonui.Medium.Height() {
				t.Fatalf("missing enclosing input face: %+v", frame)
			}
			for _, label := range []string{"Decrease", "Increase"} {
				btn, ok := h.AccessByRole(ui.RoleButton, label)
				if !ok || btn.Bounds.Y < frame.Y+3 || btn.Bounds.Y+btn.Bounds.H > frame.Y+frame.H-3 || btn.Bounds.X < frame.X+3 || btn.Bounds.X+btn.Bounds.W > frame.X+frame.W-3 {
					t.Fatalf("%s is outside the field's inset: field=%+v button=%+v", label, frame, btn.Bounds)
				}
			}
			if err := h.Click("Quantity"); err != nil {
				t.Fatal(err)
			}
			h.Key(0, ui.KeyUp)
			if value.Peek() != "6" {
				t.Fatal("inset layout lost native keyboard stepping")
			}
			disabled.Set(true)
			h.Frame()
			btn, ok := h.AccessByRole(ui.RoleButton, "Increase")
			if !ok || !btn.Disabled {
				t.Fatal("disabled field left the inset action enabled")
			}
		})
	}
}

func TestActionInputAncestorDisablesBeforeSubmit(t *testing.T) {
	for _, readOnly := range []bool{false, true} {
		value := ui.NewSignal("draft")
		disabled := ui.NewSignal(false)
		submitted := 0
		armDisable := false

		h := testkit.New(t, func() {
			parent := ui.Column().Disabled(disabled)
			parent.ObserveInput(func(ev ui.InputEvent) {
				if armDisable && ev.Kind == ui.InputKeyDown && ev.Key == ui.KeyEnter {
					armDisable = false
					disabled.Set(true)
				}
			})
			parent.Children(func() {
				input.ActionInput(value, input.ActionInputOptions{
					Input:    input.Options{Label: prop.Str("Request"), ReadOnly: prop.Flag(readOnly)},
					Action:   prop.Str("Send"),
					OnSubmit: func(string) { submitted++ },
				})
			})
		}, testkit.WithSize(350, 120))

		if err := h.Click("Request"); err != nil {
			t.Fatal(err)
		}
		armDisable = true
		h.Key(0, ui.KeyEnter)
		if !disabled.Peek() || submitted != 0 || value.Peek() != "draft" {
			t.Fatalf("disabled Enter: read-only=%t submitted=%d value=%q", readOnly, submitted, value.Peek())
		}
		disabled.Set(false)
		h.Frame()
		if err := h.Click("Request"); err != nil {
			t.Fatal(err)
		}
		h.Key(0, ui.KeyEnter)
		if submitted != 1 {
			t.Fatalf("enabled Enter: read-only=%t submitted=%d", readOnly, submitted)
		}
	}
}
