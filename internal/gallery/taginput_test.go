package gallery

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestTagInputRoutesAndHostActions(t *testing.T) {
	for _, route := range []string{"#components/TagInput-01", "#components/tag-input", "#components/459", "#components/TagInput-02", "#components/tag-input-suggestions", "#components/461"} {
		s := New()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation(route)
		tt := ui.NewTester(s.View, 1100, 900)
		tt.SetLocale("en")
		_, textField := tt.AccessByRole(ui.RoleTextField, "Project tags")
		_, combo := tt.AccessByRole(ui.RoleComboBox, "Project tags")
		if !textField && !combo {
			t.Fatalf("missing editor at %s", route)
		}
		if err := tt.Click("Apply release tags"); err != nil {
			t.Fatal(err)
		}
		if !tt.HasText("本周发布") {
			t.Fatal("host replacement not displayed")
		}
		if err := tt.Click("Clear tags and text"); err != nil {
			t.Fatal(err)
		}
		if tt.HasText("本周发布") {
			t.Fatal("host clear failed")
		}
		s.Close()
	}
}

func TestTagInputSuggestionsCatalogTranslation(t *testing.T) {
	entry := tagSuggestionsCatalogEntry()
	if got := rawCatalogText("en", entry, "purpose"); got != "Choose existing tags or create a new one while typing." {
		t.Fatalf("purpose = %q", got)
	}
}
