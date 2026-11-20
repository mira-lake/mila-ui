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

func TestBrowserPaletteYieldsShortcutOnCommandPaletteForm(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/CommandPalette-01")
	tt := ui.NewTester(s.View, 1440, 900)
	tt.SetLocale("en")
	tt.Frame()

	tt.Key(ui.Cmd, ui.KeyK)
	if s.Browser.Palette.Open {
		t.Fatal("shell palette stole Cmd+K from CommandPalette-01 specimen")
	}
	mustClick(t, tt, paletteCopy("en", "Open"))
	if !s.CommandPalettes.Form.Palette.Open {
		t.Fatal("CommandPalette-01 specimen did not open")
	}
}
