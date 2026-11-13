package input_test

import (
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/input"
	"testing"
)

func TestComponentCatalogAndLocalePreserveEditing(t *testing.T) {
	// A library does not declare an application's languages by being imported.
	if got := i18n.Languages(); len(got) != 0 {
		t.Fatalf("library registered application languages: %v", got)
	}
	secret, reveal := "local-only", false
	code := input.NewCodeInput(6)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(300).Gap(12).Children(func() {
			c.Key("secret")
			input.PasswordInput(c, &secret, input.InputOptions{Label: "Secret", Reveal: &reveal})
			c.Key("code")
			input.CodeInput(c, code, input.CodeInputOptions{Label: "Code"})
		})
	}, 390, 200)
	if err := tt.Click("Code第1位"); err != nil {
		t.Fatal(err)
	}
	tt.Type("1")
	tt.SetLocale("en")
	if !tt.Focused("Code, digit 2") {
		t.Fatal("translation replaced code focus/identity")
	}
	tt.Type("2")
	if code.Value() != "12" {
		t.Fatal("language switch changed code cells")
	}
	if err := tt.Click("Show password"); err != nil {
		t.Fatal(err)
	}
	if field, _ := tt.Access("Secret"); field.Password || secret != "local-only" {
		t.Fatal("localized reveal lost secret")
	}
	tt.SetLocale("zh-Hans")
	if err := tt.Click("隐藏密码"); err != nil {
		t.Fatal(err)
	}
	if field, _ := tt.Access("Secret"); !field.Password {
		t.Fatal("localized conceal failed")
	}
}
