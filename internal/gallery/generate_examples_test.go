package gallery

import (
	"encoding/json"
	"os"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestGenerateGalleryExamples(t *testing.T) {
	out := os.Getenv("MILA_GALLERY_EXAMPLES_OUT")
	if out == "" {
		t.Skip("Gallery example generator")
	}
	examples := map[string][]string{}
	for _, entry := range Catalog() {
		examples[entry.Code] = captureGalleryUsage(entry)
	}
	file, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	enc := json.NewEncoder(file)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	err = enc.Encode(examples)
	closeErr := file.Close()
	if err != nil {
		t.Fatal(err)
	}
	if closeErr != nil {
		t.Fatal(closeErr)
	}
}

func captureGalleryUsage(entry CatalogEntry) []string {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/" + entry.Code)
	examples := []string{}
	s.Browser.captureExampleCode = func(code string) {
		if !slices.Contains(examples, code) {
			examples = append(examples, code)
		}
	}
	tt := ui.NewTester(func(c *ui.Context) {
		// Prepare the English locale before the form's first build.
		if c.Locale() == "en" {
			s.View(c)
		}
	}, 1440, 900)
	tt.SetLocale("en")
	return examples
}
