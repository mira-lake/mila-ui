package gallery

import (
	"fmt"
	"go/parser"
	"go/token"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestFoundationGuidanceStatesAndComposedToolbar(t *testing.T) {
	for _, width := range []int{390, 1440} {
		for _, dark := range []bool{false, true} {
			for _, language := range []string{"zh-Hans", "en"} {
				t.Run(fmt.Sprintf("%d/%v/%s", width, dark, language), func(t *testing.T) {
					s := New()
					defer s.Close()
					s.ComponentsOnly, s.Dark = true, dark
					s.RestoreBrowserLocation("#components/DesignFoundation-01")
					tt := ui.NewTester(s.View, width, 900)
					tt.SetLocale(language)
					jump := func(key string) {
						t.Helper()
						if width < 1200 {
							mustClick(t, tt, galleryText(language, "shellContents"))
						}
						mustClick(t, tt, galleryText(language, "browserContents01", map[string]any{"section": foundationCopy(language, key)}))
						tt.Frame()
						tt.Frame()
					}
					jump("States")
					busy, ok := tt.AccessByRole(ui.RoleButton, foundationCopy(language, "Busy"))
					if !ok || !busy.Busy || !busy.Disabled {
						t.Fatal("busy specimen lost native availability semantics")
					}
					unavailable, ok := tt.AccessByRole(ui.RoleButton, foundationCopy(language, "Unavailable"))
					if !ok || !unavailable.Disabled || unavailable.Busy {
						t.Fatal("unavailable specimen was confused with ongoing work")
					}
					mustClick(t, tt, foundationCopy(language, "Selected"))
					selected, _ := tt.AccessByRole(ui.RoleToggleButton, foundationCopy(language, "Selected"))
					if selected.Checked {
						t.Fatal("selection specimen did not toggle independently")
					}
					tt.Advance(time.Second)
					if tt.FramePending() {
						t.Fatal("static busy specimen kept the reading page animating")
					}
					shot(t, tt, fmt.Sprintf("foundation-states-%d-%v-%s", width, dark, language))
					jump("Composition")
					fast, ok := tt.AccessByRole(ui.RoleToggleButton, foundationCopy(language, "Fast"))
					if !ok || !fast.Checked {
						t.Fatal("toolbar inherited the separate state specimen's selection")
					}
					mode := fmt.Sprintf("%s，切换到%s", foundationCopy(language, "Review"), foundationCopy(language, "Edit"))
					if language == "en" {
						mode = "Review, switch to Edit"
					}
					for _, label := range []string{mode, foundationCopy(language, "Fast"), foundationCopy(language, "Apply")} {
						item, ok := tt.Access(label)
						if !ok || item.Bounds.X < 0 || item.Bounds.X+item.Bounds.W > float32(width) || item.Bounds.Y < 0 || item.Bounds.Y+item.Bounds.H > 900 {
							t.Fatalf("toolbar control %q is outside the visible composition: %+v", label, item)
						}
						mustClick(t, tt, label)
					}
					fast, _ = tt.AccessByRole(ui.RoleToggleButton, foundationCopy(language, "Fast"))
					if fast.Checked || !tt.HasText(foundationCopy(language, "ApplyFeedback")) {
						t.Fatal("toolbar choices or click receipt did not update")
					}
					shot(t, tt, fmt.Sprintf("foundation-composition-%d-%v-%s", width, dark, language))
					jump("Typography")
					if r, ok := tt.Find(foundationCopy(language, "TitleSample")); !ok || r.X < 0 || r.X+r.W > float32(width) {
						t.Fatal("grouped interface title overflowed the reading column")
					}
					shot(t, tt, fmt.Sprintf("foundation-type-%d-%v-%s", width, dark, language))
					jump("ReadingTypography")
					heading := strings.TrimPrefix(strings.SplitN(foundationCopy(language, "ReadingSource"), "\n", 2)[0], "## ")
					item, ok := tt.AccessByRole(ui.RoleHeading, heading)
					if !ok || item.Bounds.X < 0 || item.Bounds.X+item.Bounds.W > float32(width) || item.Bounds.Y+item.Bounds.H > 900 {
						t.Fatalf("real Markdown specimen did not fit: %+v", item)
					}
					tt.ClickAt(item.Bounds.X+2, item.Bounds.Y+item.Bounds.H/2)
					tt.Key(ui.Cmd, ui.KeyA)
					tt.Key(ui.Cmd, ui.KeyC)
					if !strings.Contains(tt.Clipboard(), heading) || strings.Contains(tt.Clipboard(), "## ") {
						t.Fatal("foundation reading specimen lost native rendered selection/copy")
					}
					// Clear selection so the screenshot shows the ordinary reading face.
					tt.Advance(600 * time.Millisecond)
					tt.ClickAt(item.Bounds.X+2, item.Bounds.Y+item.Bounds.H/2)
					shot(t, tt, fmt.Sprintf("foundation-reading-%d-%v-%s", width, dark, language))
				})
			}
		}
	}
}

func TestFoundationGuidanceUsageSyntax(t *testing.T) {
	for _, source := range []string{
		foundationSurfaceCode,
		foundationColorsCode,
		foundationEmphasisCode,
		foundationStatesCode,
		foundationCompositionCode,
		foundationTypeCode,
		foundationReadingCode,
		foundationGeometryCode,
	} {
		if _, err := parser.ParseFile(token.NewFileSet(), "foundation.go", "package example\nfunc view(c *ui.Context) {\n"+source+"\n}", 0); err != nil {
			t.Fatal(err)
		}
	}
}

func TestFoundationSurfacesOLEDHighContrastAndCopy(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}))
	s.RestoreBrowserLocation("#components/DesignFoundation-01")
	tt := ui.NewTester(s.View, 1440, 900)
	tt.SetLocale("zh-Hans")
	tt.Frame()

	if !tt.HasText(foundationCopy("zh-Hans", "OLEDContractTitle")) {
		t.Fatal("missing OLED contract heading on DesignFoundation-01")
	}
	if !tt.HasText("#000000") {
		t.Fatal("missing live #000000 hex value in OLED mode")
	}

	// Copy a token swatch and verify clipboard + receipt.
	mustClick(t, tt, foundationCopy("zh-Hans", "TokenBackground")+" t.Background #000000")
	if got := tt.Clipboard(); got != "t.Background (#000000)" {
		t.Fatalf("copied swatch = %q, want %q", got, "t.Background (#000000)")
	}
	if !tt.HasText(foundationCopy("zh-Hans", "CopiedToken") + ": t.Background (#000000)") {
		t.Fatal("missing copy feedback receipt")
	}

	// Scroll settings into view, toggle High Contrast on, and verify it persists across mode switches.
	s.documentState().Scroll.Y = 500
	tt.Frame()
	mustClick(t, tt, foundationCopy("zh-Hans", "HighContrast"))
	if !s.HighContrast || s.Appearance.Theme.FocusRingWidth != 3 {
		t.Fatalf("high contrast did not apply: HighContrast=%v FocusRingWidth=%v", s.HighContrast, s.Appearance.Theme.FocusRingWidth)
	}
	s.selectAppearance(theme.AppearanceLight)
	tt.Frame()
	if !s.HighContrast || theme.ModeOf(s.Appearance.Theme) != theme.AppearanceLight || s.Appearance.Theme.FocusRingWidth != 3 {
		t.Fatalf("high contrast did not persist across appearance switch: HighContrast=%v mode=%v ring=%v",
			s.HighContrast, theme.ModeOf(s.Appearance.Theme), s.Appearance.Theme.FocusRingWidth)
	}

	// Jump to Geometry section and verify spacing/radius rulers render.
	mustClick(t, tt, galleryText("zh-Hans", "browserContents01", map[string]any{"section": foundationCopy("zh-Hans", "Geometry")}))
	tt.Frame()
	tt.Frame()
	if !tt.HasText("SpaceControl · 12") || !tt.HasText("RadiusPanel · 12") {
		t.Fatal("geometry rulers did not render")
	}
}
