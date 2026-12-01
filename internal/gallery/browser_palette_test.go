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

func TestBrowserPhonePreviewFramesCustomDocumentPages(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ToolCall-01")
	var tt *ui.Tester
	var paintCounts []int
	capture := false
	tt = ui.NewTester(func(c *ui.Context) {
		root := ui.Column(c).Fill()
		root.Children(func() { s.View(c) })
		root.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
			if !capture {
				return
			}
			n := 0
			for _, txt := range tt.Texts() {
				if txt == browserPhonePreviewDimension {
					n++
				}
			}
			paintCounts = append(paintCounts, n)
		})
	}, 1440, 900)
	tt.SetLocale("zh-Hans")
	tt.Frame()

	// Toggle 390px phone preview on a custom-section page (no documentExample).
	mustClick(t, tt, galleryText("zh-Hans", "shellPhonePreview"))
	tt.Frame()
	if !s.Browser.PhonePreview || !catalogEntry(s.Page).customPhoneFrame {
		t.Fatalf("expected custom-section phone preview active on ToolCall-01: phone=%v custom=%v",
			s.Browser.PhonePreview, catalogEntry(s.Page).customPhoneFrame)
	}
	header, ok := tt.Find(browserPhonePreviewDimension)
	if !ok {
		t.Fatal("custom-section page did not render 390 DIP phone preview frame")
	}
	if header.X < 400 || header.W <= 0 || header.W > browserPhonePreviewWidth {
		t.Fatalf("expected centered 390 DIP header inside phone frame, got %+v", header)
	}

	// Cold-navigating with phone preview already active to a documentExample page
	// must paint its specimen-owned frames immediately on the very first paint
	// with zero outer-frame flash.
	s.RestoreBrowserLocation("#components/Button-01")
	capture = true
	tt.Frame()
	capture = false
	if catalogEntry(s.Page).customPhoneFrame {
		t.Fatal("Button-01 unexpectedly flagged as customPhoneFrame")
	}
	if len(paintCounts) == 0 {
		t.Fatal("expected at least one paint after cold navigation to Button-01")
	}
	for i, n := range paintCounts {
		if n != 3 {
			t.Fatalf("paint %d of Button-01 had %d phone frame headers (flash or double frame), want 3", i, n)
		}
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

func TestBrowserPaletteButtonRendersSingleShortcutLabel(t *testing.T) {
	for _, width := range []int{390, 1440} {
		for _, locale := range []string{"zh-Hans", "en"} {
			s := New()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components")
			tt := ui.NewTesterWith(s.View, width, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale(locale)
			tt.Frame()

			want := galleryText(locale, "shellPaletteShort")
			if want != "⌘K" {
				t.Fatalf("shellPaletteShort = %q, want %q", want, "⌘K")
			}
			btn, ok := tt.AccessByRole(ui.RoleButton, want)
			if !ok {
				t.Fatalf("width=%d locale=%s: missing %q palette trigger button", width, locale, want)
			}
			if btn.Bounds.X < 0 || btn.Bounds.X+btn.Bounds.W > float32(width)+0.1 || btn.Bounds.W > 56 {
				t.Fatalf("width=%d locale=%s: shortcut trigger bounds unexpected (possible duplicate glyph): %+v", width, locale, btn.Bounds)
			}
			for _, txt := range tt.Texts() {
				if txt == "⌘ ⌘K" || txt == "⌘⌘K" {
					t.Fatalf("width=%d locale=%s: duplicated shortcut glyph %q", width, locale, txt)
				}
			}
			mustClick(t, tt, want)
			if !s.Browser.Palette.Open {
				t.Fatalf("width=%d locale=%s: clicking %q did not open palette", width, locale, want)
			}
			s.Close()
		}
	}
}

func TestBrowserPhonePreviewSettings03SingleFrame(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.Browser.PhonePreview = true
	s.RestoreBrowserLocation("#components/Settings-03")
	tt := ui.NewTesterWith(s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	if catalogEntry(s.Page).customPhoneFrame {
		t.Fatal("Settings-03 should use documentExample framing instead of customPhoneFrame")
	}
	count := 0
	for _, txt := range tt.Texts() {
		if txt == browserPhonePreviewDimension {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("Settings-03 phone preview rendered %d %q headers, want 1", count, browserPhonePreviewDimension)
	}
	header, ok := tt.Find(browserPhonePreviewDimension)
	if !ok || header.W <= 0 || header.W > browserPhonePreviewWidth {
		t.Fatalf("unexpected Settings-03 phone preview header bounds: ok=%v rect=%+v", ok, header)
	}

	// Defense-in-depth: documentExample must not add a second phone header when
	// the active catalog entry already declares customPhoneFrame.
	customEntry, ok := LookupCatalogCode("ToolCall-01")
	if !ok || !customEntry.customPhoneFrame {
		t.Fatal("expected ToolCall-01 to have customPhoneFrame=true")
	}
	s.RestoreBrowserLocation("#components/ToolCall-01")
	innerTT := ui.NewTesterWith(func(c *ui.Context) {
		theme.Adopt(c, s.Appearance)
		s.documentExample(c, documentExampleOptions{
			ID:      "custom-guard-probe",
			Label:   "Probe",
			Preview: func() { ui.Text(c, "probe-body") },
		})
	}, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	innerTT.SetLocale("en")
	innerTT.Frame()
	for _, txt := range innerTT.Texts() {
		if txt == browserPhonePreviewDimension {
			t.Fatal("documentExample emitted nested phone header on a customPhoneFrame page")
		}
	}
}
