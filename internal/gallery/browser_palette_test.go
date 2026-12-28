package gallery

import (
	"runtime"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestBrowserCommandPaletteLazyAndActions(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components")
	tt := newGalleryTester(t, s.View, 1440, 900)
	tt.SetLocale("zh-Hans")
	tt.Frame()

	// Closed by default: zero palette items allocated.
	if s.Browser.Palette.Open.Peek() || s.Browser.paletteItems != nil {
		t.Fatalf("palette should stay lazy when closed: open=%v items=%d", s.Browser.Palette.Open.Peek(), len(s.Browser.paletteItems))
	}

	// Open with Cmd+K, jump to Button-01.
	tt.Key(ui.Cmd, ui.KeyK)
	if !s.Browser.Palette.Open.Peek() {
		t.Fatal("Cmd+K did not open Gallery command palette")
	}
	tt.Type("Button-01")
	tt.Key(0, ui.KeyEnter)
	if s.Browser.Palette.Open.Peek() {
		t.Fatal("Enter did not close command palette")
	}
	if s.BrowserLocation() != "#components/Button-01" {
		t.Fatalf("palette jumped to %q, want #components/Button-01", s.BrowserLocation())
	}

	// Open again with Ctrl+K and switch to Pure Black OLED.
	tt.Key(ui.Ctrl, ui.KeyK)
	if !s.Browser.Palette.Open.Peek() {
		t.Fatal("Ctrl+K did not open Gallery command palette")
	}
	tt.Type("OLED")
	tt.Key(0, ui.KeyEnter)
	if theme.ModeOf(s.Appearance.Theme) != theme.AppearanceBlack {
		t.Fatalf("palette did not switch appearance to black, got %s", theme.ModeOf(s.Appearance.Theme))
	}
}

func TestBrowserPaletteFallbackAndSpecimenPrecedence(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/CommandPalette-01")
	tt := newGalleryTester(t, s.View, 1440, 900)
	tt.SetLocale("en")
	tt.Frame()

	// On initial entry (focus outside specimen), Cmd+K opens the shell palette fallback.
	tt.Key(ui.Cmd, ui.KeyK)
	if !s.Browser.Palette.Open.Peek() {
		t.Fatal("window fallback did not open shell palette when specimen was unfocused")
	}
	tt.Key(0, ui.KeyEscape)
	if s.Browser.Palette.Open.Peek() {
		t.Fatal("Escape did not close shell palette")
	}

	// Clicking inside the specimen and dismissing gives focus to the specimen's opener; Cmd+K now opens the specimen.
	mustClick(t, tt, paletteCopy("en", "Open"))
	if !s.CommandPalettes.Form.isOpen() {
		t.Fatal("CommandPalette-01 specimen did not open on click")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Key(ui.Cmd, ui.KeyK)
	if !s.CommandPalettes.Form.isOpen() {
		t.Fatal("CommandPalette-01 specimen did not take Cmd+K precedence while focused")
	}
	if s.Browser.Palette.Open.Peek() {
		t.Fatal("shell palette opened while CommandPalette-01 specimen handled Cmd+K")
	}
}

func TestBrowserPaletteButtonRendersSingleShortcutLabel(t *testing.T) {
	for _, width := range []int{390, 900, 1080, 1280, 1440} {
		for _, locale := range []string{"zh-Hans", "en"} {
			for _, route := range []string{"#", "#components", "#components/Button-01", "#ai"} {
				s := New()
				s.ComponentsOnly, s.PreviewVersion = true, "build-123"
				s.RestoreBrowserLocation(route)
				tt := newGalleryTester(t, s.View, float32(width), 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
				tt.SetLocale(locale)
				tt.Frame()

				short := browserPaletteShortcutLabel(locale)
				if runtime.GOOS == "darwin" && short != "⌘K" {
					t.Fatalf("darwin shortcut = %q, want %q", short, "⌘K")
				}
				if runtime.GOOS != "darwin" && short != "Ctrl K" {
					t.Fatalf("non-darwin shortcut = %q, want %q", short, "Ctrl K")
				}
				triggerName := galleryText(locale, "shellSearchTrigger", map[string]any{"shortcut": short})
				btn, ok := tt.AccessByRole(ui.RoleButton, triggerName)
				if !ok {
					t.Fatalf("route=%s width=%d locale=%s: missing %q palette trigger button", route, width, locale, triggerName)
				}
				if btn.Bounds.X < 0 || btn.Bounds.X+btn.Bounds.W > float32(width)+0.5 || btn.Bounds.Y+btn.Bounds.H > browserToolbarHeight {
					t.Fatalf("route=%s width=%d locale=%s: palette trigger out of top bar: %+v", route, width, locale, btn.Bounds)
				}
				if width >= 440 {
					picker, found := tt.AccessByRole(ui.RolePopUpButton, galleryText(locale, "shellLanguage"))
					if !found || picker.Offscreen || picker.Bounds.X+picker.Bounds.W > float32(width)+0.5 {
						t.Fatalf("route=%s width=%d locale=%s: language picker clipped: %+v", route, width, locale, picker)
					}
				}
				appearance, found := tt.Find(galleryText(locale, "shellBlack"))
				if !found || appearance.W <= 0 || appearance.X+appearance.W > float32(width)+0.5 {
					t.Fatalf("route=%s width=%d locale=%s: final appearance option clipped: %+v", route, width, locale, appearance)
				}
				for _, txt := range tt.Texts() {
					if txt == "⌘ ⌘K" || txt == "⌘⌘K" {
						t.Fatalf("width=%d locale=%s: duplicated shortcut glyph %q", width, locale, txt)
					}
				}
				mustClick(t, tt, triggerName)
				if !s.Browser.Palette.Open.Peek() {
					t.Fatalf("route=%s width=%d locale=%s: clicking %q did not open palette", route, width, locale, triggerName)
				}
				s.Close()
			}
		}
	}
}

func TestBrowserPaletteUnifiedSearchAliasesLinksScopesAndTabHandoff(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#")
	tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()

	// 1. Discovery alias query resolves Button-10 via full catalog search.
	tt.Key(ui.Cmd, ui.KeyK)
	if !s.Browser.Palette.Open.Peek() {
		t.Fatal("Cmd+K did not open palette from home overview")
	}
	tt.Type("划勾")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if s.BrowserLocation() != "#components/Button-10" {
		t.Fatalf("alias search jumped to %q, want #components/Button-10", s.BrowserLocation())
	}

	// 2. Pasted gallery link opens its exact form directly on Enter.
	tt.Key(ui.Cmd, ui.KeyK)
	tt.SetClipboard("https://ui.withmila.dev/#components/ContextMeter-02?q=Button-01")
	tt.Key(ui.Ctrl, ui.KeyV)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if s.BrowserLocation() != "#components/ContextMeter-02" {
		t.Fatalf("pasted link jumped to %q, want #components/ContextMeter-02", s.BrowserLocation())
	}

	// 3. Bottom scope pills filter results by partition and quick actions.
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Frame()
	aiTab, ok := tt.AccessByRole(ui.RoleTab, navigationText("zh-Hans", "AI 工作台"))
	if !ok {
		t.Fatal("missing AI Workbench scope tab in command palette")
	}
	tt.ClickAt(aiTab.Bounds.Center())
	tt.Frame()
	if s.Browser.Palette.Scope.Peek() != "partition-ai" {
		t.Fatalf("scope = %q, want partition-ai", s.Browser.Palette.Scope.Peek())
	}
	for _, it := range s.Browser.paletteItems {
		if it.Scope != "partition-ai" {
			t.Fatalf("AI scope leaked non-AI item %+v", it)
		}
	}
	actionsTab, ok := tt.AccessByRole(ui.RoleTab, galleryText("zh-Hans", "shellPaletteActions"))
	if !ok {
		t.Fatal("missing Quick actions scope tab")
	}
	tt.ClickAt(actionsTab.Bounds.Center())
	tt.Frame()
	if len(s.Browser.paletteItems) == 0 {
		t.Fatal("actions scope returned zero items")
	}
	for _, it := range s.Browser.paletteItems {
		if it.Scope != paletteScopeActions {
			t.Fatalf("actions scope leaked non-action item %+v", it)
		}
	}
	tt.Key(0, ui.KeyEscape)

	// 4. Tab writes active palette query and partition scope into the catalog filter.
	s.RestoreBrowserLocation("#")
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Frame()
	aiTab, ok = tt.AccessByRole(ui.RoleTab, navigationText("zh-Hans", "AI 工作台"))
	if !ok {
		t.Fatal("missing AI Workbench scope tab for Tab handoff")
	}
	tt.ClickAt(aiTab.Bounds.Center())
	tt.Type("quota")
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if s.Mode != "catalog" || s.Category != "AI 工作台" || s.Query != "quota" {
		t.Fatalf("Tab handoff landed on mode=%q cat=%q query=%q", s.Mode, s.Category, s.Query)
	}
	s.BrowserBack()
	tt.Frame()
	if s.Mode != "home" || s.BrowserLocation() != "#" {
		t.Fatalf("BrowserBack after Tab handoff landed on %q, want #", s.BrowserLocation())
	}
}

func TestBrowserPaletteUpdatesCurrentRouteMarkerAcrossNavigation(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#")
	tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()

	activeMark := galleryText("zh-Hans", "shellPaletteActive")
	routeActionIDs := []string{"action:home", "action:catalog", "action:foundations", "action:ai"}
	checkActiveRoute := func(route, wantID string) {
		t.Helper()
		s.RestoreBrowserLocation(route)
		tt.Frame()
		tt.Key(ui.Cmd, ui.KeyK)
		tt.Frame()
		if !s.Browser.Palette.Open.Peek() {
			t.Fatalf("route=%s: Cmd+K did not open command palette", route)
		}
		found := make(map[string]string, len(routeActionIDs))
		for _, it := range s.Browser.paletteItems {
			found[it.ID] = it.Meta
		}
		for _, id := range routeActionIDs {
			got, ok := found[id]
			if !ok {
				t.Fatalf("route=%s: missing palette action %q", route, id)
			}
			want := ""
			if id == wantID {
				want = activeMark
			}
			if got != want {
				t.Fatalf("route=%s: action %q Meta = %q, want %q", route, id, got, want)
			}
		}
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
	}

	checkActiveRoute("#", "action:home")
	checkActiveRoute("#ai", "action:ai")
	checkActiveRoute("#components", "action:catalog")
	checkActiveRoute("#components/DesignFoundation-01", "action:foundations")
	checkActiveRoute("#components/Button-01", "")
}

func TestCatalogToolbarWithVersionAndZoom(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly, s.PreviewVersion = true, "build-123"
	s.RestoreBrowserLocation("#components")
	tt := newGalleryTester(t, s.View, 1800, 1000)
	tt.SetLocale("en")
	tt.SetZoom(1.25)
	for _, w := range []float32{1440, 1280, 1080, 900, 1080, 1280, 1400, 1440} {
		tt.Resize(w*1.25, 1000)
		tt.Frame()
		tt.Frame()
		end, ok := tt.Find(galleryText("en", "shellBlack"))
		if !ok || end.W <= 0 || end.X+end.W > w*1.25 {
			t.Errorf("last appearance option at %v DIP: %+v", w, end)
		}
	}
}
