package gallery

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"unicode"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/appearance"
	uitheme "github.com/mira-lake/mila-ui/ui/theme"
)

func TestEnglishOverviewDefaultCard(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components")
	tt := newGalleryTester(t, s.View, 1280, 900)
	tt.SetLocale("en")
	for _, want := range []string{"Design Foundations", "Aa  Text hierarchy", "Heading / Body / Caption", "Shared colors, typography, spacing, and control sizes."} {
		if !tt.HasText(want) {
			t.Errorf("overview did not render %q", want)
		}
	}
	if field, ok := tt.AccessByRole(ui.RoleTextField, "Search names or purposes"); !ok || field.Placeholder != galleryText("en", "shellSidebarFilterPlaceholder") {
		t.Fatalf("overview search placeholder = %q", field.Placeholder)
	}
}

func TestEnglishInputPagePreservesDraftFocusUndoAndRoute(t *testing.T) {
	for _, width := range []int{1440, 390} {
		for _, dark := range []bool{false, true} {
			t.Run(fmt.Sprintf("%d/%v", width, dark), func(t *testing.T) {
				s := New()
				defer s.Close()
				s.ComponentsOnly, s.Dark = true, dark
				s.RestoreBrowserLocation("#components/Input-01")
				tt := newGalleryTester(t, s.View, float32(width), 844)
				mustClick(t, tt, "项目名称")
				tt.Type("中文 draft")
				d := inputExampleState(&s.InputFamily.Examples, "plain")
				doc := s.documentState()
				open := s.browserModuleOpen("输入与编辑", "输入框")
				*open = false
				route := s.BrowserLocation()
				tt.SetLocale("en")
				if !tt.Focused("Project name") || d.Value.Peek() != "中文 draft" || *open || s.documentState() != doc || s.BrowserLocation() != route {
					t.Fatal("translation replaced current editor, draft, disclosure or route")
				}
				if !tt.HasText("Plain input") || !tt.HasText("Settings") || !strings.Contains(s.inputDetail("input-text").resolveCode(), `Label:       prop.Str("Project name")`) {
					t.Fatal("English page or matching usage not translated")
				}
				tt.Key(ui.Ctrl, ui.KeyZ)
				if d.Value.Peek() == "中文 draft" {
					t.Fatal("translation reset native undo")
				}
				wantAppearance := map[bool]string{true: "Moon dark", false: "Moon bright"}[dark]
				appearance, ok := tt.AccessByRole(ui.RoleRadio, wantAppearance)
				if !ok || !appearance.Checked {
					t.Fatalf("localized toolbar appearance = %+v, want %q", appearance, wantAppearance)
				}
				for _, label := range []string{"Language", "Appearance"} {
					control, ok := tt.AccessNamed(label)
					if !ok || control.Bounds.X < 0 || control.Bounds.X+control.Bounds.W > float32(width) || control.Bounds.Y+control.Bounds.H > 56 {
						t.Fatalf("toolbar clipped %s: %+v", label, control.Bounds)
					}
				}
				tt.SetLocale("zh-Hans")
				if !tt.Focused("项目名称") {
					t.Fatal("returning to Chinese lost focus")
				}
			})
		}
	}
}

func TestGalleryLanguageActionFallbackAndTranslatedSearch(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Input-01")
	requested := ""
	s.ConfigureLanguage(func(tag string) { requested = tag })
	tt := newGalleryTester(t, s.View, 390, 844)
	mustClick(t, tt, "语言")
	mustClick(t, tt, "English")
	if requested != "en" {
		t.Fatalf("language action dispatched %q", requested)
	}
	tt.SetLocale(requested)
	if !tt.HasText("Plain input") {
		t.Fatal("host locale did not reach the page")
	}
	if got := galleryText("en", "inputSpecPrefixTitle"); got != "Text prefix" {
		t.Fatalf("translated prefix title missing: %q", got)
	}
	// Use an unsupported locale so adding English translations cannot remove
	// the fallback case from this test.
	if got := galleryText("und", "inputSpecPrefixTitle"); got != "文字前缀" {
		t.Fatalf("missing translation did not fall back: %q", got)
	}
	if got := galleryText("en", "exampleCount", map[string]any{"count": 1}); got != "1 example" {
		t.Fatal(got)
	}
	if got := galleryText("en", "exampleCount", map[string]any{"count": 2}); got != "2 examples" {
		t.Fatal(got)
	}
	entries := SearchCatalog("plain input", "")
	if !slices.ContainsFunc(entries, func(e CatalogEntry) bool { return e.Code == "Input-01" }) {
		t.Fatal("translated search changed identity or cannot find English name")
	}
}

func containsCJK(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Han, r) || strings.ContainsRune("，。、：；（）【】《》「」『』", r) {
			return true
		}
	}
	return false
}

func TestEnglishCatalogEntriesHaveNoChineseFallback(t *testing.T) {
	entries := Catalog()
	if len(entries) == 0 {
		t.Fatal("empty catalog")
	}
	for _, entry := range entries {
		if entry.Legacy {
			continue
		}
		name := displayName("en", entry)
		purpose := catalogText("en", entry, "purpose")
		summary := catalogSummary("en", entry)
		if strings.TrimSpace(name) == "" || containsCJK(name) {
			t.Errorf("%s (%s): invalid English displayName %q", entry.Code, entry.key, name)
		}
		if strings.TrimSpace(purpose) == "" || containsCJK(purpose) {
			t.Errorf("%s (%s): invalid English purpose %q", entry.Code, entry.key, purpose)
		}
		if strings.TrimSpace(summary) == "" || containsCJK(summary) {
			t.Errorf("%s (%s): invalid English summary %q", entry.Code, entry.key, summary)
		}
		if zhPurpose := catalogText("zh-Hans", entry, "purpose"); strings.TrimSpace(zhPurpose) == "" {
			t.Errorf("%s (%s): empty zh-Hans purpose", entry.Code, entry.key)
		} else if _, mapped := catalogPurposeKeys[entry.key]; mapped && entry.Purpose != "" && zhPurpose != entry.Purpose {
			t.Errorf("%s (%s): mapped zh-Hans purpose %q drifted from entry.Purpose %q", entry.Code, entry.key, zhPurpose, entry.Purpose)
		}
	}

	// Explicit PurposeKey overrides entry.Purpose for custom entries.
	custom := CatalogEntry{key: "custom-probe", EnglishName: "Custom Probe", Purpose: "中文回退", PurposeKey: "quotaPoolRailPurpose"}
	if got := catalogText("en", custom, "purpose"); got == "" || containsCJK(got) {
		t.Fatalf("PurposeKey did not resolve English translation: %q", got)
	}
}

func TestMoonAppearanceEnglishNamesLocked(t *testing.T) {
	// Keep exact wording and casing for the two moon-themed English appearance names.
	wantEnglish := map[string]string{
		"shellLight":              "Moon bright",
		"shellDark":               "Moon dark",
		"radioCardLight":          "Moon bright",
		"radioCardDark":           "Moon dark",
		"foundationModeMoonLight": "Moon bright",
		"foundationModeMoonDark":  "Moon dark",
		"foundationModeOLEDBlack": "Pure Black OLED",
	}
	for key, want := range wantEnglish {
		if got := galleryText("en", key); got != want {
			t.Errorf("en %s = %q, want locked name %q", key, got, want)
		}
	}
	meaning := galleryText("en", "foundationThreeModesMeaning")
	for _, want := range []string{"Moon bright", "Moon dark", "Pure Black OLED"} {
		if !strings.Contains(meaning, want) {
			t.Errorf("en foundationThreeModesMeaning = %q, missing %q", meaning, want)
		}
	}
	if got := galleryText("zh-Hans", "foundationModeMoonLight"); got != "月之亮面 · Moon bright" {
		t.Errorf("zh-Hans foundationModeMoonLight = %q", got)
	}
	if got := galleryText("zh-Hans", "foundationModeMoonDark"); got != "月之暗面 · Moon dark" {
		t.Errorf("zh-Hans foundationModeMoonDark = %q", got)
	}
	for _, locale := range []string{"en", "zh-Hans"} {
		for _, mode := range []uitheme.AppearanceMode{uitheme.AppearanceLight, uitheme.AppearanceDark} {
			for _, info := range uitheme.PresetsFor(mode) {
				var gotAppearance string
				tt := ui.NewTester(func() {
					gotAppearance = appearance.PresetLabel(info)
				}, 200, 100)
				tt.SetLocale(locale)
				closeGalleryTester(t, tt)
				gotFoundation := foundationPresetLabel(locale, info)
				if gotFoundation != gotAppearance {
					t.Errorf("locale=%s mode=%v preset=%q: foundation=%q != appearance=%q",
						locale, mode, info.ID, gotFoundation, gotAppearance)
				}
			}
		}
	}
}
