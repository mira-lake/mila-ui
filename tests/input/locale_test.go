package input_test

import (
	"testing"

	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestComponentCatalogAndLocalePreserveEditing(t *testing.T) {
	// A library does not declare an application's languages by being imported.
	if got := i18n.Languages(); len(got) != 0 {
		t.Fatalf("library registered application languages: %v", got)
	}
	secret := ui.NewSignal("local-only")
	reveal := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(300), s.Gap(12)).Children(func() {
			input.PasswordInput(secret, input.Options{Label: prop.Str("Secret"), Reveal: reveal})
		})
	}, testkit.WithSize(390, 140))
	h.SetLocale("en")
	if err := h.Click("Show password"); err != nil {
		t.Fatal(err)
	}
	if field, _ := h.AccessNamed("Secret"); field.Password || secret.Peek() != "local-only" {
		t.Fatal("localized reveal lost secret")
	}
	h.SetLocale("zh-Hans")
	if err := h.Click("隐藏密码"); err != nil {
		t.Fatal(err)
	}
	if field, _ := h.AccessNamed("Secret"); !field.Password {
		t.Fatal("localized conceal failed")
	}
}
