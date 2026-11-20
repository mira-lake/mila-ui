package gallery

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestBrowserCommandPaletteLazyAndActions(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components")
	tt := ui.NewTester(s.View, 1440, 900)
	tt.SetLocale("zh-Hans")
	tt.Frame()

	// Closed by default: zero palette items allocated.
	if s.Browser.Palette.Open || s.Browser.paletteItems != nil {
		t.Fatalf("palette should stay lazy when closed: open=%v items=%d", s.Browser.Palette.Open, len(s.Browser.paletteItems))
	}

	// Open with Cmd+K, jump to Button-01.
	tt.Key(ui.Cmd, ui.KeyK)
	if !s.Browser.Palette.Open {
		t.Fatal("Cmd+K did not open Gallery command palette")
	}
	tt.Type("Button-01")
	tt.Key(0, ui.KeyEnter)
	if s.Browser.Palette.Open {
		t.Fatal("Enter did not close command palette")
	}
	if s.BrowserLocation() != "#components/Button-01" {
		t.Fatalf("palette jumped to %q, want #components/Button-01", s.BrowserLocation())
	}

	// Open again with Ctrl+K and switch to Pure Black OLED.
	tt.Key(ui.Ctrl, ui.KeyK)
	if !s.Browser.Palette.Open {
		t.Fatal("Ctrl+K did not open Gallery command palette")
	}
	tt.Type("OLED")
	tt.Key(0, ui.KeyEnter)
	if theme.ModeOf(s.Appearance.Theme) != theme.AppearanceBlack {
		t.Fatalf("palette did not switch appearance to black, got %s", theme.ModeOf(s.Appearance.Theme))
	}

	// Toggle 390 DIP phone preview via detail toolbar button.
	mustClick(t, tt, galleryText("zh-Hans", "shellPhonePreview"))
	if !s.Browser.PhonePreview {
		t.Fatal("phone preview toggle did not activate")
	}
	if !tt.HasText("390 DIP") {
		t.Fatal("phone preview frame did not render 390 DIP header")
	}
}

func TestBrowserPhonePreviewPreservesLocalSpecimenState(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/DesignFoundation-01")
	tt := ui.NewTester(s.View, 1440, 900)
	tt.SetLocale("zh-Hans")
	tt.Frame()

	// Jump to States section and flip the ui.Local-backed "Selected" toggle from true -> false.
	mustClick(t, tt, galleryText("zh-Hans", "browserContents01", map[string]any{"section": foundationCopy("zh-Hans", "States")}))
	tt.Frame()
	tt.Frame()
	mustClick(t, tt, foundationCopy("zh-Hans", "Selected"))
	sel, ok := tt.AccessByRole(ui.RoleToggleButton, foundationCopy("zh-Hans", "Selected"))
	if !ok || sel.Checked {
		t.Fatalf("expected Selected toggle to be unchecked before phone toggle, got %+v", sel)
	}

	// Enable 390px phone preview and confirm the ui.Local state survives intact.
	mustClick(t, tt, galleryText("zh-Hans", "shellPhonePreview"))
	tt.Frame()
	sel, ok = tt.AccessByRole(ui.RoleToggleButton, foundationCopy("zh-Hans", "Selected"))
	if !ok || sel.Checked {
		t.Fatalf("phone preview reset ui.Local specimen state: %+v", sel)
	}
}

func TestBrowserPaletteFallbackAndSpecimenPrecedence(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/CommandPalette-01")
	tt := ui.NewTester(s.View, 1440, 900)
	tt.SetLocale("en")
	tt.Frame()

	// On initial entry (focus outside specimen), Cmd+K opens the shell palette fallback.
	tt.Key(ui.Cmd, ui.KeyK)
	if !s.Browser.Palette.Open {
		t.Fatal("window fallback did not open shell palette when specimen was unfocused")
	}
	tt.Key(0, ui.KeyEscape)
	if s.Browser.Palette.Open {
		t.Fatal("Escape did not close shell palette")
	}

	// Clicking inside the specimen and dismissing gives focus to the specimen's opener; Cmd+K now opens the specimen.
	mustClick(t, tt, paletteCopy("en", "Open"))
	if !s.CommandPalettes.Form.Palette.Open {
		t.Fatal("CommandPalette-01 specimen did not open on click")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Key(ui.Cmd, ui.KeyK)
	if !s.CommandPalettes.Form.Palette.Open {
		t.Fatal("CommandPalette-01 specimen did not take Cmd+K precedence while focused")
	}
	if s.Browser.Palette.Open {
		t.Fatal("shell palette opened while CommandPalette-01 specimen handled Cmd+K")
	}
}
