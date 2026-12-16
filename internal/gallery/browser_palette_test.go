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
			s := New()
			s.ComponentsOnly, s.PreviewVersion = true, "build-123"
			s.RestoreBrowserLocation("#components")
			tt := newGalleryTester(t, s.View, float32(width), 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale(locale)
			tt.Frame()

			want := browserPaletteShortcutLabel(locale)
			if runtime.GOOS == "darwin" && want != "⌘K" {
				t.Fatalf("darwin shortcut = %q, want %q", want, "⌘K")
			}
			if runtime.GOOS != "darwin" && want != "Ctrl K" {
				t.Fatalf("non-darwin shortcut = %q, want %q", want, "Ctrl K")
			}
			btn, ok := tt.AccessByRole(ui.RoleButton, want)
			if !ok {
				t.Fatalf("width=%d locale=%s: missing %q palette trigger button", width, locale, want)
			}
			if btn.Bounds.X < 0 || btn.Bounds.X+btn.Bounds.W > float32(width)+0.1 || btn.Bounds.W > 76 {
				t.Fatalf("width=%d locale=%s: shortcut trigger bounds unexpected (possible duplicate glyph): %+v", width, locale, btn.Bounds)
			}
			picker, found := tt.AccessByRole(ui.RolePopUpButton, galleryText(locale, "shellLanguage"))
			if !found || picker.Offscreen || picker.Bounds.X+picker.Bounds.W > float32(width) || (float32(width) >= browserNarrowWidth && picker.Bounds.W < 96) {
				t.Fatalf("width=%d locale=%s: language picker clipped: %+v", width, locale, picker)
			}
			appearance, found := tt.Find(galleryText(locale, "shellBlack"))
			if !found || appearance.W <= 0 || appearance.X+appearance.W > float32(width) {
				t.Fatalf("width=%d locale=%s: final appearance option clipped: %+v", width, locale, appearance)
			}
			if float32(width) >= browserNarrowWidth {
				editor, ok := tt.AccessByRole(ui.RoleTextField, galleryText(locale, "shellSearchLabel"))
				gap := btn.Bounds.X - editor.Bounds.X - editor.Bounds.W
				if !ok || gap < 0 || gap > 48 || (width >= 1440 && !tt.HasText(galleryText(locale, "shellGlobalCommands"))) {
					t.Fatalf("palette shortcut must sit by search: trigger=%v editor=%v", btn.Bounds, editor.Bounds)
				}
			}
			for _, txt := range tt.Texts() {
				if txt == "⌘ ⌘K" || txt == "⌘⌘K" {
					t.Fatalf("width=%d locale=%s: duplicated shortcut glyph %q", width, locale, txt)
				}
			}
			mustClick(t, tt, want)
			if !s.Browser.Palette.Open.Peek() {
				t.Fatalf("width=%d locale=%s: clicking %q did not open palette", width, locale, want)
			}
			s.Close()
		}
	}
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
