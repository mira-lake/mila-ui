package input_test

import (
	"github.com/egoist/mygo/ui"
	buttonui "github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	themeui "github.com/mira-lake/mila-ui/ui/theme"
	"testing"
)

func TestInputDecorationsDoNotChangeDraftAndRetainNativeUndo(t *testing.T) {
	value := ""
	icon := true
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(themeui.Theme(false))
		ui.Column(c).Width(330).Children(func() {
			c.Key("amount")
			o := input.Options{Label: "Amount", Prefix: "¥", Suffix: "RMB", Placeholder: "Enter amount"}
			if icon {
				o.Icon = icons.Search()
			}
			input.Input(c, &value, o)
		})
	}, 390, 200)
	if value != "" {
		t.Fatal("placeholder or decorations became a value")
	}
	if err := tt.Click("Amount"); err != nil {
		t.Fatal(err)
	}
	tt.Type("12.50")
	if value != "12.50" {
		t.Fatalf("decorated value=%q", value)
	}
	icon = false
	tt.Frame()
	tt.Key(ui.Ctrl, ui.KeyZ)
	if value == "12.50" {
		t.Fatal("decoration change replaced native undo state")
	}
}

func TestActionInputCapturesCurrentValueAndBusyKeepsNewDraft(t *testing.T) {
	value := "first"
	busy := false
	var sent []string
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(330).Children(func() {
			c.Key("search")
			input.ActionInput(c, &value, input.ActionInputOptions{Input: input.Options{Label: "Query", Prefix: "https://"}, Action: "Search", Icon: icons.Search(), Progress: true, Busy: busy, OnSubmit: func(s string) { sent = append(sent, s); busy = true }})
		})
	}, 390, 200)
	if err := tt.Click("Query"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	if len(sent) != 1 || sent[0] != "first" || !busy {
		t.Fatal("Enter did not submit current draft once")
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("second")
	_ = tt.Click("Search")
	tt.Key(0, ui.KeyEnter)
	if value != "second" || len(sent) != 1 {
		t.Fatal("busy action erased editing or submitted again")
	}
	busy = false
	tt.Frame()
	if err := tt.Click("Search"); err != nil {
		t.Fatal(err)
	}
	if len(sent) != 2 || sent[1] != "second" {
		t.Fatal("button and Enter do not share value ownership")
	}
}

func TestPasswordRevealPreservesValueAndNativeEditor(t *testing.T) {
	value := "local-example"
	visible := false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(300).Children(func() {
			c.Key("password")
			input.PasswordInput(c, &value, input.Options{Label: "Password", Reveal: &visible})
		})
	}, 390, 200)
	before, _ := tt.Access("Password")
	if !before.Password {
		t.Fatal("not masked initially")
	}
	if err := tt.Click("显示密码"); err != nil {
		t.Fatal(err)
	}
	after, _ := tt.Access("Password")
	if !visible || after.Password || value != "local-example" || before.Bounds.W != after.Bounds.W {
		t.Fatal("reveal changed value or geometry")
	}
	if err := tt.Click("隐藏密码"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Password"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Key(ui.Ctrl, ui.KeyC)
	if tt.Clipboard() == value {
		t.Fatal("masked password was exposed through copy")
	}
}

func TestCodeInputTypingPasteBackspaceAndNoAutomaticSubmit(t *testing.T) {
	state := input.NewCodeInput(6)
	tt := ui.NewTester(func(c *ui.Context) { input.CodeInput(c, state, input.CodeInputOptions{Label: "Code", Uppercase: true}) }, 390, 150)
	if err := tt.Click("Code第1位"); err != nil {
		t.Fatal(err)
	}
	tt.Type("a")
	if state.Cells[0] != "A" || !tt.Focused("Code第2位") {
		t.Fatal("typing did not normalize and advance")
	}
	tt.Key(0, ui.KeyBackspace)
	if state.Cells[0] != "" || !tt.Focused("Code第1位") {
		t.Fatal("empty backspace did not clear and return")
	}
	if err := tt.Click("Code第3位"); err != nil {
		t.Fatal(err)
	}
	tt.SetClipboard("ab-12 cd")
	tt.Key(ui.Ctrl, ui.KeyV)
	if state.Value() != "AB12CD" || !state.Complete() {
		t.Fatalf("full paste=%q", state.Value())
	}
	if !tt.Focused("Code第6位") {
		t.Fatal("paste focus not on final slot")
	}
	tt.Key(0, ui.KeyEnter)
	if state.Value() != "AB12CD" {
		t.Fatal("Enter changed a completed code")
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("z")
	if state.Cells[5] != "Z" {
		t.Fatal("selected final slot could not be replaced")
	}
}

func TestCodeInputRejectsInvalidPasteAndDisabledEditing(t *testing.T) {
	state := input.NewCodeInput(6)
	disabled := false
	tt := ui.NewTester(func(c *ui.Context) {
		input.CodeInput(c, state, input.CodeInputOptions{Label: "Digits", Disabled: disabled})
	}, 390, 150)
	if err := tt.Click("Digits第1位"); err != nil {
		t.Fatal(err)
	}
	tt.SetClipboard("12x456")
	tt.Key(ui.Ctrl, ui.KeyV)
	if state.Value() != "" {
		t.Fatal("invalid paste was silently partially accepted")
	}
	tt.SetClipboard("123456")
	tt.Key(ui.Ctrl, ui.KeyV)
	disabled = true
	tt.Frame()
	tt.Type("9")
	tt.Key(0, ui.KeyBackspace)
	if state.Value() != "123456" {
		t.Fatal("disabled code was edited")
	}
}

func TestDecimalInputUsesExactNativeStepsAndBounds(t *testing.T) {
	value := "0.10"
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(240).Children(func() {
			input.DecimalInput(c, &value, input.DecimalInputOptions{Label: "Price", Min: "0.00", Max: "0.30", Step: "0.10"})
		})
	}, 390, 200)
	tt.SetLocale("en")
	if err := tt.Click("Increase"); err != nil {
		t.Fatal(err)
	}
	if value != "0.20" {
		t.Fatalf("first step=%q", value)
	}
	if err := tt.Click("Increase"); err != nil {
		t.Fatal(err)
	}
	_ = tt.Click("Increase")
	if value != "0.30" {
		t.Fatal("native maximum not respected")
	}
}

func TestInputGroupAndSelectKeepIndependentValues(t *testing.T) {
	area, phone, province, address := "0571", "12345678", "浙江", "西湖区"
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(340).Gap(20).Children(func() {
			c.Key("phone")
			input.InputGroup(c, "Phone", []input.InputSegment{
				{ID: "area", Value: &area, Width: 88, Options: input.Options{Label: "Area"}},
				{ID: "number", Value: &phone, Options: input.Options{Label: "Phone number"}},
			})
			c.Key("address")
			input.SelectInput(c, &province, []string{"浙江", "江苏"}, &address, input.SelectInputOptions{SelectLabel: "Province", Input: input.Options{Label: "Address"}})
		})
	}, 390, 300)
	if err := tt.Click("Area"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("021")
	if area != "021" || phone != "12345678" {
		t.Fatal("editing one segment changed its neighbor")
	}
	if err := tt.Click("Province"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("江苏"); err != nil {
		t.Fatal(err)
	}
	if province != "江苏" || address != "西湖区" {
		t.Fatal("choice change replaced typed address")
	}
}

func TestActionInputDoesNotSubmitWhileIMEComposes(t *testing.T) {
	value := ""
	calls := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(320).Children(func() {
			input.ActionInput(c, &value, input.ActionInputOptions{Input: input.Options{Label: "IME query"}, Action: "Go", OnSubmit: func(string) { calls++ }})
		})
	}, 390, 200)
	if err := tt.Click("IME query"); err != nil {
		t.Fatal(err)
	}
	tt.Compose("中文", 2)
	tt.Key(0, ui.KeyEnter)
	if calls != 0 {
		t.Fatal("composition Enter submitted a job")
	}
	tt.Compose("", 0)
	tt.Type("中文内容")
	tt.Key(0, ui.KeyEnter)
	if calls != 1 {
		t.Fatal("normal Enter did not submit after composition")
	}
}

func TestDecimalInputContainsNativeControlsInOneField(t *testing.T) {
	for _, dark := range []bool{false, true} {
		value := "5"
		disabled := false
		var handle ui.Handle
		var frame ui.Rect
		tt := ui.NewTester(func(c *ui.Context) {
			theme := themeui.Theme(dark)
			c.SetTheme(theme)
			ui.Column(c).Width(240).Children(func() {
				input.DecimalInput(c, &value, input.DecimalInputOptions{Label: "Quantity", Min: "0", Max: "10", Disabled: disabled}).Bind(&handle)
				frame = handle.Bounds(c)
				if c.Theme() != theme || theme.Border.A == 0 {
					t.Fatal("numeric field changed the surrounding theme")
				}
			})
		}, 390, 200)
		tt.SetLocale("en")
		tt.Frame()
		if frame.H != buttonui.Medium.Height() {
			t.Fatalf("missing enclosing input face: %+v", frame)
		}
		for _, label := range []string{"Decrease", "Increase"} {
			button, ok := tt.AccessByRole(ui.RoleButton, label)
			if !ok || button.Bounds.Y < frame.Y+3 || button.Bounds.Y+button.Bounds.H > frame.Y+frame.H-3 || button.Bounds.X < frame.X+3 || button.Bounds.X+button.Bounds.W > frame.X+frame.W-3 {
				t.Fatalf("%s is outside the field's inset: field=%+v button=%+v", label, frame, button.Bounds)
			}
		}
		if err := tt.Click("Quantity"); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, ui.KeyUp)
		if value != "6" {
			t.Fatal("inset layout lost native keyboard stepping")
		}
		disabled = true
		tt.Frame()
		button, ok := tt.AccessByRole(ui.RoleButton, "Increase")
		if !ok || !button.Disabled {
			t.Fatal("disabled field left the inset action enabled")
		}
	}
}

func TestActionInputAncestorDisablesBeforeSubmit(t *testing.T) {
	for _, readOnly := range []bool{false, true} {
		value, disabled, submitted := "draft", false, 0
		armDisable := false
		tt := ui.NewTester(func(c *ui.Context) {
			parent := ui.Column(c).Disabled(disabled)
			parent.Children(func() {
				gate := ui.Box(c.Key("gate"))
				if armDisable {
					gate.SetChanged().OnChange(func() {
						armDisable, disabled = false, true
						parent.Disabled(true)
					})
				}
				input.ActionInput(c, &value, input.ActionInputOptions{
					Input:    input.Options{Label: "Request", ReadOnly: readOnly},
					Action:   "Send",
					OnSubmit: func(string) { submitted++ },
				})
			})
		}, 350, 120)
		if err := tt.Click("Request"); err != nil {
			t.Fatal(err)
		}
		armDisable = true
		tt.Key(0, ui.KeyEnter)
		if !disabled || submitted != 0 || value != "draft" {
			t.Fatalf("disabled Enter: read-only=%t submitted=%d value=%q", readOnly, submitted, value)
		}
		disabled = false
		tt.Frame()
		if err := tt.Click("Request"); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, ui.KeyEnter)
		if submitted != 1 {
			t.Fatalf("enabled Enter: read-only=%t submitted=%d", readOnly, submitted)
		}
	}
}
