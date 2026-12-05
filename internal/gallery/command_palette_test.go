package gallery

import (
	"encoding/json"
	"fmt"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCommandPaletteCatalogAndDemo(t *testing.T) {
	e, ok := LookupCatalogCode("CommandPalette-01")
	if !ok || e.Index != 450 || e.ID != "command-palette" || e.NavigationModule != "命令面板" {
		t.Fatal("missing standard palette registration")
	}
	for _, lang := range []string{"en", "zh-Hans"} {
		for _, dark := range []bool{true, false} {
			for _, width := range []int{390, 1280} {
				d := &commandPaletteDemo{}
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(dark))
					ui.Column(c).Fill().Padding(20).Children(func() { renderCommandPalette(c, d, false) })
				}, width, 680)
				tt.SetLocale(lang)
				mustClick(t, tt, paletteCopy(lang, "Open"))
				if !tt.Focused(paletteCopy(lang, "Title")) {
					t.Fatal("palette search not focused")
				}
				shot(t, tt, "CommandPalette-01-"+lang+"-"+map[bool]string{true: "dark", false: "light"}[dark]+"-"+map[bool]string{true: "narrow", false: "wide"}[width == 390])
				tt.Type("DOC-109")
				tt.Key(0, ui.KeyEnter)
				if d.Palette.Open || d.Receipt != paletteCopy(lang, "Chosen")+paletteCopy(lang, "Item5") {
					t.Fatal("demo result not tied to stable object ID")
				}
				mustClick(t, tt, paletteCopy(lang, "Open"))
				tt.Type("meeting")
				tt.Key(0, ui.KeyTab)
				if d.Palette.Open || d.Receipt != paletteCopy(lang, "SearchRequested")+"meeting" {
					t.Fatal("demo Tab handoff lost query")
				}
			}
		}
	}
}

func TestCommandPaletteUsageAndIndependentSurfaces(t *testing.T) {
	d := &commandPaletteDemo{}
	for _, lang := range []string{"en", "zh-Hans"} {
		for _, config := range []struct{ loading, failed, noSearch bool }{{}, {true, false, false}, {false, true, true}} {
			d.Loading, d.Failed, d.NoSearch = config.loading, config.failed, config.noSearch
			source := d.source(lang)
			if _, err := parser.ParseFile(token.NewFileSet(), "example.go", "package example\n"+source, parser.AllErrors); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(source, "ID: \"outline\"") || !strings.Contains(source, "Loading: "+map[bool]string{true: "true", false: "false"}[d.Loading]) || strings.Contains(source, "options.OnSearch") == d.NoSearch {
				t.Fatal("usage mismatches preview configuration")
			}
		}
	}
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/CommandPalette-01")
	tt := ui.NewTester(s.View, 1280, 900)
	mustClick(t, tt, paletteCopy("zh-Hans", "Open"))
	if !s.CommandPalettes.Form.Palette.Open || s.CommandPalettes.Module.Palette.Open || s.CommandPalettes.Preview.Palette.Open {
		t.Fatal("palette instances shared across gallery surfaces")
	}
}

func TestCommandPaletteCopiedUsage(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	replacements := map[string]string{}
	for _, language := range []string{"en", "zh-Hans"} {
		for _, d := range []commandPaletteDemo{{}, {Loading: true}, {Failed: true, NoSearch: true, ShowScopes: true, Width: 400}} {
			number := len(replacements)
			name := fmt.Sprintf("PaletteConsumer%d", number)
			source := "package commandpalette_test\n" + strings.Replace(d.source(language), "import (", "import (\n\"testing\"", 1)
			source = strings.ReplaceAll(source, "CommandPaletteExample", name)
			source += fmt.Sprintf(`
func TestCopiedPalette%d(t *testing.T) {
 m := %s{}
 tt := ui.NewTester(m.View, 820, 680)
 tt.SetLocale(%q)
 if err := tt.Click(%q); err != nil { t.Fatal(err) }
 if !m.Palette.Open { t.Fatal("did not open") }
 tt.Key(0, ui.KeyEscape)
 if m.Palette.Open || m.Receipt != "" { t.Fatal("dismissal invoked") }
}
`, number, name, language, paletteCopy(language, "Open"))
			file := filepath.Join(dir, fmt.Sprintf("copy_%d_test.go", number))
			if err := os.WriteFile(file, []byte(source), 0600); err != nil {
				t.Fatal(err)
			}
			replacements[filepath.Join(root, "tests", "commandpalette", filepath.Base(file))] = file
		}
	}
	overlay, err := json.Marshal(map[string]any{"Replace": replacements})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "overlay.json")
	if err := os.WriteFile(path, overlay, 0600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "test", "-overlay="+path, "./tests/commandpalette", "-run", "^TestCopiedPalette", "-count=1")
	cmd.Dir = root
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("copied usage: %v\n%s", err, output)
	}
}

func TestCommandPaletteUsageCacheInvalidation(t *testing.T) {
	d := &commandPaletteDemo{}
	original := d.source("en")
	d.Receipt = "Selected a document"
	d.Palette.Query = "handbook"
	d.Palette.Open = true
	if allocs := testing.AllocsPerRun(20, func() {
		if d.source("en") != original {
			t.Fatal("interaction changed source")
		}
	}); allocs != 0 {
		t.Fatalf("unchanged source rebuilt: %g allocations", allocs)
	}
	checks := []struct {
		change func()
		needle string
	}{
		{func() { d.Loading = true }, "Loading: true"},
		{func() { d.Failed = true }, paletteCopy("en", "Error")},
		{func() { d.Width = 400 }, "Width: 400"},
		{func() { d.NoSearch = true }, "options.OnSearch"},
		{func() { d.ShowScopes = true }, "options.Scopes"},
	}
	for _, check := range checks {
		previous := d.source("en")
		check.change()
		next := d.source("en")
		if next == previous {
			t.Fatal("configuration failed to invalidate source")
		}
		if strings.Contains(next, check.needle) != (check.needle != "options.OnSearch") {
			t.Fatalf("configuration missing from source: %s", check.needle)
		}
	}
	if english := d.source("en"); d.source("zh-Hans") == english {
		t.Fatal("locale failed to invalidate source")
	}
}

func TestCommandPaletteWidthSettingLabeled(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/CommandPalette-01")
	tt := ui.NewTester(s.View, 1280, 900)
	tt.SetLocale("en")
	if !tt.HasText("Width") {
		t.Fatal("missing width setting label in English")
	}
	b640, ok := tt.AccessByRole(ui.RoleButton, "640 px")
	if !ok || !b640.Checked {
		t.Fatalf("expected 640 px width button to be checked initially: %+v", b640)
	}
	if err := tt.Click("400 px"); err != nil {
		t.Fatal(err)
	}
	b400, ok := tt.AccessByRole(ui.RoleButton, "400 px")
	if !ok || !b400.Checked || s.CommandPalettes.Form.Width != 400 {
		t.Fatalf("width selection did not update: width=%v button=%+v", s.CommandPalettes.Form.Width, b400)
	}
	tt.SetLocale("zh-Hans")
	if !tt.HasText("宽度") {
		t.Fatal("missing width setting label in Chinese")
	}
}
