package gallery

import (
	"go/parser"
	"go/token"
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
				if !tt.HasText(paletteCopy(lang, "SearchEmpty")) {
					t.Fatal("empty state omitted workspace search")
				}
				tt.Key(0, ui.KeyTab)
				if d.isOpen() || d.Receipt.Peek() != paletteCopy(lang, "SearchRequested")+"meeting" {
					t.Fatal("demo Tab handoff lost query")
				}
				tt.Close()
			}
		}
	}
}

func TestCommandPaletteSearchHandoffToggle(t *testing.T) {
	var d commandPaletteDemo
	tt := newGalleryTester(t, func() { renderCommandPalette(&d, false) }, 880, 680)
	tt.SetLocale("en")
	d.ShowScopes.Set(true)
	d.Width.Set(400)
	tt.Frame()
	trigger := paletteCopy("en", "Open")
	if !tt.HasText(paletteCopy("en", "SearchHint")) {
		t.Fatal("missing handoff hint")
	}
	mustClick(t, tt, trigger)
	tt.Type("rel")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyTab)
	want := paletteCopy("en", "SearchRequested") + "rel"
	if d.isOpen() || d.Receipt.Peek() != want || !tt.Focused(trigger) {
		t.Fatalf("handoff receipt = %q, open = %v", d.Receipt.Peek(), d.isOpen())
	}
	d.NoSearch.Set(true)
	tt.Frame()
	if tt.HasText(paletteCopy("en", "SearchHint")) {
		t.Fatal("disabled handoff still advertised")
	}
	mustClick(t, tt, trigger)
	tt.Type("ren")
	tt.Key(0, ui.KeyTab)
	if !d.isOpen() || tt.HasText(paletteCopy("en", "SearchEmpty")) || d.Receipt.Peek() != want {
		t.Fatal("native Tab advertised or dispatched workspace search")
	}
	tt.Key(0, ui.KeyEscape)
}

func TestCommandPaletteUsageAndIndependentSurfaces(t *testing.T) {
	s := New()
	defer s.Close()
	want := compiledExample("CommandPalette-01")
	if _, err := parser.ParseFile(token.NewFileSet(), "example.go", "package example\nfunc view() {\n"+want+"\n}", parser.AllErrors); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(want, `ID: "outline"`) || !strings.Contains(want, "OnSearch:") {
		t.Fatalf("compiled CommandPalette-01 snippet missing expected fields:\n%s", want)
	}
	d := &s.CommandPalettes.Form
	d.init()
	for _, lang := range []string{"en", "zh-Hans"} {
		s.locale = lang
		for _, config := range []struct{ loading, failed, noSearch bool }{{}, {true, false, false}, {false, true, true}} {
			d.Loading.Set(config.loading)
			d.Failed.Set(config.failed)
			d.NoSearch.Set(config.noSearch)
			detail := s.commandPaletteSections()
			if detail.BuildCode != nil || detail.resolveCode() != want {
				t.Fatalf("CommandPalette-01 snippet drifted (lang=%s dynamic=%v)", lang, detail.BuildCode != nil)
			}
		}
	}
	d.Loading.Set(false)
	d.Failed.Set(false)
	d.NoSearch.Set(false)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/CommandPalette-01")
	tt := newGalleryTester(t, s.View, 1280, 900)
	mustClick(t, tt, paletteCopy("zh-Hans", "Open"))
	if !s.CommandPalettes.Form.isOpen() || s.CommandPalettes.Module.isOpen() || s.CommandPalettes.Preview.isOpen() {
		t.Fatal("palette instances shared across gallery surfaces")
	}
}

func TestCommandPaletteCopiedUsage(t *testing.T) {
	source := `package input_test
import (
	"testing"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/commandpalette"
)
func TestCopiedPalette(t *testing.T) {
	model := &struct {
		Palette commandpalette.State
		Receipt *ui.Signal[string]
	}{
		Palette: *commandpalette.NewState(),
		Receipt: ui.NewSignal(""),
	}
	tt := ui.NewTester(func() {
` + compiledExample("CommandPalette-01") + `
	}, 820, 680)
	defer tt.Close()
	tt.SetLocale("en")
	if err := tt.Click("Search or jump to…"); err != nil { t.Fatal(err) }
	if !model.Palette.Open.Peek() { t.Fatal("did not open") }
	tt.Key(0, ui.KeyEscape)
	if model.Palette.Open.Peek() || model.Receipt.Peek() != "" { t.Fatal("dismissal invoked") }
	if len(tt.Untracked())+len(tt.StaticEffects())+len(tt.OwnedWrites())+len(tt.StoreWrites()) != 0 { t.Fatal("invalid bindings") }
}
`
	testCopiedUsage(t, source, "TestCopiedPalette")
}

func TestCommandPaletteUsageCacheInvalidation(t *testing.T) {
	s := New()
	defer s.Close()
	d := &s.CommandPalettes.Form
	d.init()
	want := compiledExample("CommandPalette-01")
	for _, change := range []func(){
		func() { d.Receipt.Set("Selected a document") },
		func() { d.Palette.Query.Set("handbook") },
		func() { d.Loading.Set(true) },
		func() { d.Failed.Set(true) },
		func() { d.Width.Set(400) },
		func() { d.NoSearch.Set(true) },
		func() { d.ShowScopes.Set(true) },
	} {
		change()
		for _, lang := range []string{"en", "zh-Hans"} {
			s.locale = lang
			detail := s.commandPaletteSections()
			if detail.BuildCode != nil || detail.resolveCode() != want {
				t.Fatalf("CommandPalette-01 code drifted under live setting/locale change (lang=%s dynamic=%v)", lang, detail.BuildCode != nil)
			}
		}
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
