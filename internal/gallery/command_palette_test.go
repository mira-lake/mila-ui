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
	"time"

	"github.com/egoist/mygo/style"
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
				tt := newGalleryTester(t, func() {
					c := ui.Current()
					c.SetTheme(theme.Theme(dark))
					ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(20)).Children(func() { renderCommandPalette(d, false) })
				}, float32(width), 680)
				tt.SetLocale(lang)
				mustClick(t, tt, paletteCopy(lang, "Open"))
				if !tt.Focused(paletteCopy(lang, "Title")) {
					t.Fatal("palette search not focused")
				}
				shot(t, tt, "CommandPalette-01-"+lang+"-"+map[bool]string{true: "dark", false: "light"}[dark]+"-"+map[bool]string{true: "narrow", false: "wide"}[width == 390])
				tt.Type("DOC-109")
				tt.Key(0, ui.KeyEnter)
				if d.isOpen() || d.Receipt.Peek() != paletteCopy(lang, "Chosen")+paletteCopy(lang, "Item5") {
					t.Fatal("demo result not tied to stable object ID")
				}
				mustClick(t, tt, paletteCopy(lang, "Open"))
				tt.Type("meeting")
				tt.Key(0, ui.KeyTab)
				if d.isOpen() || d.Receipt.Peek() != paletteCopy(lang, "SearchRequested")+"meeting" {
					t.Fatal("demo Tab handoff lost query")
				}
				tt.Close()
			}
		}
	}
}

func TestCommandPaletteUsageAndIndependentSurfaces(t *testing.T) {
	d := &commandPaletteDemo{}
	for _, lang := range []string{"en", "zh-Hans"} {
		for _, config := range []struct{ loading, failed, noSearch bool }{{}, {true, false, false}, {false, true, true}} {
			d.init()
			d.Loading.Set(config.loading)
			d.Failed.Set(config.failed)
			d.NoSearch.Set(config.noSearch)
			source := d.source(lang)
			if _, err := parser.ParseFile(token.NewFileSet(), "example.go", "package example\n"+source, parser.AllErrors); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(source, "ID: \"outline\"") || !strings.Contains(source, "Loading: "+map[bool]string{true: "prop.True", false: "prop.False"}[d.Loading.Peek()]) || strings.Contains(source, "options.OnSearch") == d.NoSearch.Peek() {
				t.Fatal("usage mismatches preview configuration")
			}
		}
	}
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/CommandPalette-01")
	tt := newGalleryTester(t, s.View, 1280, 900)
	mustClick(t, tt, paletteCopy("zh-Hans", "Open"))
	if !s.CommandPalettes.Form.isOpen() || s.CommandPalettes.Module.isOpen() || s.CommandPalettes.Preview.isOpen() {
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
		for _, config := range []commandPaletteCodeKey{{}, {Loading: true}, {Failed: true, NoSearch: true, ShowScopes: true, Width: 400}} {
			var d commandPaletteDemo
			d.init()
			d.Loading.Set(config.Loading)
			d.Failed.Set(config.Failed)
			d.NoSearch.Set(config.NoSearch)
			d.ShowScopes.Set(config.ShowScopes)
			d.Width.Set(config.Width)
			number := len(replacements)
			name := fmt.Sprintf("PaletteConsumer%d", number)
			source := "package commandpalette_test\n" + strings.Replace(d.source(language), "import (", "import (\n\"testing\"", 1)
			source = strings.ReplaceAll(source, "CommandPaletteExample", name)
			source += fmt.Sprintf(`
func TestCopiedPalette%d(t *testing.T) {
 m := %s{}
 tt := ui.NewTester(m.View, 820, 680)
 defer tt.Close()
 tt.SetLocale(%q)
 if err := tt.Click(%q); err != nil { t.Fatal(err) }
 if !m.Palette.Open.Peek() { t.Fatal("did not open") }
 tt.Key(0, ui.KeyEscape)
 if m.Palette.Open.Peek() || m.Receipt.Peek() != "" { t.Fatal("dismissal invoked") }
 if len(tt.Untracked())+len(tt.StaticEffects())+len(tt.OwnedWrites())+len(tt.StoreWrites()) != 0 {t.Fatal("invalid bindings")}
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
	d.Receipt.Set("Selected a document")
	d.Palette.Query.Set("handbook")
	d.Palette.Open.Set(true)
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
		{func() { d.Loading.Set(true) }, "Loading: prop.True"},
		{func() { d.Failed.Set(true) }, paletteCopy("en", "Error")},
		{func() { d.Width.Set(400) }, "Width: 400"},
		{func() { d.NoSearch.Set(true) }, "options.OnSearch"},
		{func() { d.ShowScopes.Set(true) }, "options.Scopes"},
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
	tt := newGalleryTester(t, s.View, 1280, 900)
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
	if !ok || !b400.Checked || s.CommandPalettes.Form.Width.Peek() != 400 {
		t.Fatalf("width selection did not update: width=%v button=%+v", s.CommandPalettes.Form.Width.Peek(), b400)
	}
	tt.SetLocale("zh-Hans")
	if !tt.HasText("宽度") {
		t.Fatal("missing width setting label in Chinese")
	}
}

func TestPaletteReopenClearsQueryAndKeepsScope(t *testing.T) {
	var d commandPaletteDemo
	tt := newGalleryTester(t, func() {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() { renderCommandPalette(&d, false) })
	}, 880, 680)
	tt.SetLocale("en")
	d.ShowScopes.Set(true)
	tt.Frame()
	mustClick(t, tt, paletteCopy("en", "Open"))
	mustClick(t, tt, paletteCopy("en", "Recent"))
	tt.Type("DOC-109")
	tt.Key(0, ui.KeyEscape)
	if d.isOpen() || d.Receipt.Peek() != "" {
		t.Fatal("dismissal dispatched a result")
	}
	tt.Key(ui.Ctrl, ui.KeyK)
	if !d.isOpen() || d.Palette.Query.Peek() != "" || d.Palette.Scope.Peek() != "recent" || !tt.Focused(paletteCopy("en", "Title")) {
		t.Fatalf("shortcut reopen failed: open=%v query=%q scope=%q", d.isOpen(), d.Palette.Query.Peek(), d.Palette.Scope.Peek())
	}
	tt.Type("DOC-118")
	tt.SetLocale("zh-Hans")
	if !d.isOpen() || d.Palette.Query.Peek() != "DOC-118" || !tt.Focused(paletteCopy("zh-Hans", "Title")) {
		t.Fatal("relabeling discarded the active search")
	}
	tt.Key(0, ui.KeyEnter)
	if d.isOpen() || d.Receipt.Peek() != paletteCopy("zh-Hans", "Chosen")+paletteCopy("zh-Hans", "Item6") {
		t.Fatalf("reopened palette dispatched %q", d.Receipt.Peek())
	}
}

func TestPaletteReopenAfterUnmountDropsPendingSearch(t *testing.T) {
	var d commandPaletteDemo
	shown := ui.NewSignal(true)
	fallback := 0
	tt := newGalleryTester(t, func() {
		ui.Shortcut(ui.Ctrl, ui.KeyK, func() { fallback++ })
		ui.Show(shown.Get, func() { renderCommandPalette(&d, false) })
	}, 800, 680)
	tt.SetLocale("en")
	trigger := paletteCopy("en", "Open")
	mustClick(t, tt, trigger)
	tt.Type("DOC-109")
	d.Loading.Set(true)
	tt.Key(0, ui.KeyEnter)
	if !d.isOpen() || d.Receipt.Peek() != "" || d.Palette.Query.Peek() != "DOC-109" {
		t.Fatal("loading dispatched a stale result or reset the query")
	}
	d.Loading.Set(false)
	d.Failed.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if !d.isOpen() || !tt.HasText(paletteCopy("en", "Error")) || d.Receipt.Peek() != "" {
		t.Fatal("error did not block stale results")
	}
	shown.Set(false)
	tt.Advance(time.Second)
	if d.isOpen() || tt.Timers() != 0 || tt.FrameRequested() {
		t.Fatal("hidden palette did not stop")
	}
	tt.Key(ui.Ctrl, ui.KeyK)
	if d.isOpen() || fallback != 1 {
		t.Fatal("retired palette kept the shortcut")
	}
	d.Failed.Set(false)
	shown.Set(true)
	tt.Frame()
	mustClick(t, tt, trigger)
	if !d.isOpen() || d.Palette.Query.Peek() != "" || !tt.Focused(paletteCopy("en", "Title")) {
		t.Fatal("remounted palette retained a stale search")
	}
	tt.Type("REL-103")
	tt.Key(0, ui.KeyEnter)
	if d.isOpen() || d.Receipt.Peek() != paletteCopy("en", "Chosen")+paletteCopy("en", "Item7") {
		t.Fatal("reopened palette lost its current result")
	}
}
