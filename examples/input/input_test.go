package inputexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	inputexamples "github.com/mira-lake/mila-ui/examples/input"
	"github.com/mira-lake/mila-ui/ui/codeinput"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func newModel() *inputexamples.Model {
	return &inputexamples.Model{
		Value:     ui.NewSignal(""),
		Secondary: ui.NewSignal(""),
		Tertiary:  ui.NewSignal("demo-only"),
		Fourth:    ui.NewSignal(""),
		Fifth:     ui.NewSignal(""),
		Reveal:    ui.NewSignal(false),
		Visible:   ui.NewSignal(false),
	}
}

func TestBasicInputAndTextAreaSmoke(t *testing.T) {
	cases := []struct {
		name  string
		label string
		typed string
		mount func(*inputexamples.Model)
	}{
		{"Input01", "Project name", "mila", inputexamples.Input01},
		{"Input02", "Search by name", "grid", inputexamples.Input02},
		{"Input03", "Amount (USD)", "42", inputexamples.Input03},
		{"Input04", "Monthly budget (CNY)", "250", inputexamples.Input04},
		{"Input05", "Project name", "demo", inputexamples.Input05},
		{"Input06", "Project name", "docs", inputexamples.Input06},
		{"Input07", "Additional hint", "id-1", inputexamples.Input07},
		{"Input09", "Custom border", "accent", inputexamples.Input09},
		{"Input11", "Branch name", "feature", inputexamples.Input11},
		{"TextArea01", "Body text", "line one", inputexamples.TextArea01},
		{"TextArea02", "Body text", "line two", inputexamples.TextArea02},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ui.TakeTurn(t)
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
			model := newModel()
			tt := ui.NewTester(func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(style.Width(420), style.Padding(theme.SpaceGroup), style.Gap(theme.SpaceControl)).Children(func() {
					tc.mount(model)
				})
			}, 480, 560)
			defer tt.Close()
			tt.SetLocale("en")

			if err := tt.Click(tc.label); err != nil {
				t.Fatalf("click %s: %v", tc.label, err)
			}
			tt.Type(tc.typed)
			field, ok := tt.AccessByRole(ui.RoleTextField, tc.label)
			if !ok || field.Value == "" {
				t.Fatalf("%s: field value empty after typing %q (ok=%v acc=%+v)", tc.name, tc.typed, ok, field)
			}
		})
	}
}

func TestInput11ResetTarget(t *testing.T) {
	ui.TakeTurn(t)
	model := newModel()
	model.Value.Set("sa-custom")
	tt := ui.NewTester(func() {
		inputexamples.Input11(model)
	}, 420, 160)
	defer tt.Close()
	tt.SetLocale("en")
	if err := tt.Click("Reset to sa-amber-tide"); err != nil {
		t.Fatal(err)
	}
	if model.Value.Peek() != "" || !tt.HasExactText("sa-amber-tide") {
		t.Fatal("reset did not restore the advertised automatic name")
	}
}

func TestInput08PasswordToggleSmoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	model := newModel()
	tt := ui.NewTester(func() {
		theme.AdoptAppearance(app)
		ui.Column().Style(style.Width(420), style.Padding(theme.SpaceGroup), style.Gap(theme.SpaceControl)).Children(func() {
			inputexamples.Input08(model)
		})
	}, 480, 360)
	defer tt.Close()
	tt.SetLocale("en")

	if err := tt.Click("Password with separate toggle"); err != nil {
		t.Fatalf("click password input: %v", err)
	}
	tt.Type("local-example")
	for _, step := range []struct {
		btn    string
		masked bool
	}{{"Show", false}, {"Hide", true}} {
		if err := tt.Click(step.btn); err != nil {
			t.Fatalf("click %s: %v", step.btn, err)
		}
		field, ok := tt.AccessNamed("Password with separate toggle")
		if !ok || field.Password != step.masked || model.Secondary.Peek() != "local-example" {
			t.Fatalf("password toggle: ok=%v masked=%v want=%v val=%q", ok, field.Password, step.masked, model.Secondary.Peek())
		}
	}
}

func TestInput10FloatInputSmoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	model := &inputexamples.FloatModel{
		Email:      ui.NewSignal(""),
		Alias:      ui.NewSignal("api-gateway"),
		Host:       ui.NewSignal(""),
		Note:       ui.NewSignal("mobile-checkout"),
		Query:      ui.NewSignal(""),
		Recipient:  ui.NewSignal("team@example.com"),
		Passphrase: ui.NewSignal(""),
		Reveal:     ui.NewSignal(false),
		Webhook:    ui.NewSignal("http://local"),
		Region:     ui.NewSignal("us-west-1"),
		Archive:    ui.NewSignal("ARC-2048"),
		Identifier: ui.NewSignal(""),
	}
	tt := ui.NewTester(func() {
		theme.AdoptAppearance(app)
		ui.Column().Style(style.Width(480), style.Padding(theme.SpaceGroup), style.Gap(theme.SpaceControl)).Children(func() {
			inputexamples.Input10(model)
		})
	}, 540, 1200)
	defer tt.Close()
	tt.SetLocale("en")

	if err := tt.Click("Work email"); err != nil {
		t.Fatalf("click Work email: %v", err)
	}
	tt.Type("ops@example.com")
	if got := model.Email.Peek(); got != "ops@example.com" {
		t.Fatalf("email = %q, want ops@example.com", got)
	}
	if err := tt.Click("Toggle value"); err != nil {
		t.Fatalf("click Toggle value: %v", err)
	}
	if got := model.Alias.Peek(); got != "" {
		t.Fatalf("alias after toggle = %q, want empty", got)
	}
}

func TestInputGroupsCodeAndNumberSmoke(t *testing.T) {
	newGroup := func() *inputexamples.GroupModel {
		return &inputexamples.GroupModel{
			Area:           ui.NewSignal("0571"),
			Phone:          ui.NewSignal("26888888"),
			Province:       ui.NewSignal("Zhejiang"),
			Address:        ui.NewSignal("Xihu District, Hangzhou"),
			TextValue:      ui.NewSignal(""),
			TextSubmitted:  ui.NewSignal(""),
			TextBusy:       ui.NewSignal(false),
			HostValue:      ui.NewSignal(""),
			HostSubmitted:  ui.NewSignal(""),
			HostBusy:       ui.NewSignal(false),
			IconValue:      ui.NewSignal(""),
			IconSubmitted:  ui.NewSignal(""),
			IconBusy:       ui.NewSignal(false),
			LabelValue:     ui.NewSignal(""),
			LabelSubmitted: ui.NewSignal(""),
			LabelBusy:      ui.NewSignal(false),
		}
	}

	t.Run("InputGroup01", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		model := newGroup()
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(420), style.Padding(theme.SpaceGroup)).Children(func() {
				inputexamples.InputGroup01(model)
			})
		}, 480, 200)
		defer tt.Close()
		if _, ok := tt.AccessByRole(ui.RoleTextField, "Area code"); !ok {
			t.Fatal("missing Area code field")
		}
	})

	t.Run("InputGroup02", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		model := newGroup()
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(420), style.Padding(theme.SpaceGroup), style.Gap(theme.SpaceControl)).Children(func() {
				inputexamples.InputGroup02(model)
			})
		}, 480, 300)
		defer tt.Close()
		if err := tt.Click("Text to submit"); err != nil {
			t.Fatal(err)
		}
		tt.Type("hello")
		tt.Key(0, ui.KeyEnter)
		if got := model.TextSubmitted.Peek(); got != "hello" {
			t.Fatalf("submitted = %q, want hello", got)
		}
	})

	t.Run("InputGroup03", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		model := newGroup()
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(420), style.Padding(theme.SpaceGroup)).Children(func() {
				inputexamples.InputGroup03(model)
			})
		}, 480, 260)
		defer tt.Close()
		if err := tt.Click("Province"); err != nil {
			t.Fatal(err)
		}
		if err := tt.Click("Jiangsu"); err != nil {
			t.Fatal(err)
		}
		if got := model.Province.Peek(); got != "Jiangsu" {
			t.Fatalf("province = %q, want Jiangsu", got)
		}
	})

	t.Run("InputGroup04", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		model := newGroup()
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(420), style.Padding(theme.SpaceGroup), style.Gap(theme.SpaceControl)).Children(func() {
				inputexamples.InputGroup04(model)
			})
		}, 480, 360)
		defer tt.Close()
		if err := tt.Click("Search terms"); err != nil {
			t.Fatal(err)
		}
		tt.Type("query")
		tt.Key(0, ui.KeyEnter)
		if !model.IconBusy.Peek() || model.IconSubmitted.Peek() != "query" {
			t.Fatalf("busy=%v submitted=%q, want true/query", model.IconBusy.Peek(), model.IconSubmitted.Peek())
		}
	})

	t.Run("CodeInput01", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		digitCode := codeinput.NewState(6)
		upperCode := codeinput.NewState(6)
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(420), style.Padding(theme.SpaceGroup), style.Gap(theme.SpaceControl)).Children(func() {
				inputexamples.CodeInput01(digitCode, upperCode)
			})
		}, 480, 260)
		defer tt.Close()
		tt.SetLocale("en")
		if err := tt.Click("Numeric verification code, digit 1"); err != nil {
			t.Fatal(err)
		}
		tt.Type("123456")
		if digitCode.Value() != "123456" || !digitCode.Complete() {
			t.Fatalf("digitCode = %q complete=%v", digitCode.Value(), digitCode.Complete())
		}
	})

	t.Run("NumberInput01", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		model := &inputexamples.NumberModel{
			Quantity: ui.NewSignal("5"),
			Budget:   ui.NewSignal("24.00"),
			Amount:   ui.NewSignal("12.50"),
		}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(320), style.Padding(theme.SpaceGroup), style.Gap(theme.SpaceControl)).Children(func() {
				inputexamples.NumberInput01(model)
			})
		}, 400, 320)
		defer tt.Close()
		tt.SetLocale("en")
		if err := tt.Click("Increase"); err != nil {
			t.Fatal(err)
		}
		if got := model.Quantity.Peek(); got != "6" {
			t.Fatalf("quantity = %q, want 6", got)
		}
	})
}
