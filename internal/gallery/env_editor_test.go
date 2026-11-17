package gallery

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"testing"
)

func TestEnvEditorCatalogAndIndependentPreview(t *testing.T) {
	s := New()
	e := catalogEntry(742)
	if e.ID != "env-editor" || e.Code != "EnvEditor-01" || !e.LivePreview {
		t.Fatalf("registration: %+v", e)
	}
	for _, language := range []string{"en", "zh-Hans"} {
		if got := catalogText(language, e, "purpose"); got != envCopy(language, "Purpose") {
			t.Fatalf("%s purpose: %q", language, got)
		}
	}
	tt := ui.NewTester(func(c *ui.Context) { c.SetTheme(theme.Theme(false)); s.browserPreview(c, e) }, 720, 500)
	tt.SetLocale("en")
	if err := tt.Click("Add variable"); err != nil {
		t.Fatal(err)
	}
	tt.Type("NEW_VALUE")
	if len(s.EnvEditors.Preview.Values) != 4 || s.EnvEditors.Preview.Values[3].Key != "NEW_VALUE" || s.EnvEditors.Form.Seeded {
		t.Fatal("preview does not independently consume public editor")
	}
}
