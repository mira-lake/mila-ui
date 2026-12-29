package gallery

import (
	"strconv"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/catalogref"
)

func TestBrowserForAIPageStructureGuidesMCPAndTOC(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#ai")

	tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{
		Preferences: ui.Preferences{ReduceMotion: true},
	})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	// 1. Left component sidebar stays hidden; right On-this-page TOC is persistent at 1440.
	if _, ok := tt.AccessByRole(ui.RoleTree, galleryText("en", "shellBrowse")); ok {
		t.Fatal("For AI page unexpectedly mounted the left component tree")
	}
	if !tt.HasText(galleryText("en", "shellContents")) {
		t.Fatal("For AI page missing right-side On-this-page TOC at 1440")
	}

	// 2. Dynamic counts, CLI command, and all 5 MCP tool names appear verbatim; nonexistent /llms.txt is absent.
	for _, want := range []string{
		strconv.Itoa(galleryPackageCount()),
		strconv.Itoa(len(catalogref.CanonicalGuidePackages)),
		strconv.Itoa(PageCount()),
		forAIMCPCLICommand,
		"search_components",
		"get_component_guide",
		"args: target (form code | guide slug | package)",
		"get_component_api",
		"get_component_example",
		"list_theme_tokens",
	} {
		if !tt.HasText(want) {
			t.Fatalf("For AI page missing %q", want)
		}
	}
	for _, absent := range []string{"/llms.txt", "/llms-full.txt", "Web endpoints", "form ID", "stable ID"} {
		if tt.HasText(absent) {
			t.Fatalf("For AI page must not display obsolete copy %q", absent)
		}
	}
	if zhGuide := galleryText("zh-Hans", "forAIToolGuide"); zhGuide == "" || strings.Contains(zhGuide, "稳定 ID") {
		t.Fatalf("zh-Hans forAIToolGuide unexpectedly retained retired form ID wording: %q", zhGuide)
	}

	// Copy MCP command button copies the exact command displayed on the page.
	tocMCP := galleryText("en", "browserContents01", map[string]any{"section": galleryText("en", "forAISecMCP")})
	mustClick(t, tt, tocMCP)
	tt.Frame()
	tt.Frame()
	mustClick(t, tt, galleryText("en", "homeCopyMCP"))
	if got := tt.Clipboard(); got != forAIMCPCLICommand {
		t.Fatalf("MCP copy button wrote %q, want displayed command %q", got, forAIMCPCLICommand)
	}

	// 3. Jump to Skill section via TOC, filter L2 guides by x/composer, and open Composer-01.
	tocSkill := galleryText("en", "browserContents01", map[string]any{"section": galleryText("en", "forAISecSkill")})
	mustClick(t, tt, tocSkill)
	tt.Frame()
	tt.Frame()
	filterField, ok := tt.AccessByRole(ui.RoleTextField, galleryText("en", "forAIGuidesFilterLabel"))
	if !ok {
		t.Fatal("missing L2 guide filter field")
	}
	tt.ClickAt(filterField.Bounds.Center())
	tt.Type("x/composer")
	tt.Frame()
	if !tt.HasText("composer.md") {
		t.Fatal("filtering by x/composer did not surface composer.md")
	}
	mustClick(t, tt, "Composer-01")
	if s.Mode != "" || catalogEntry(s.Code).Code != "Composer-01" {
		t.Fatalf("clicking L2 guide form code landed on %s, want #components/Composer-01", s.BrowserLocation())
	}

	// 4. Return to For AI and test responsive TOC drawer below 1200 DIP.
	s.RestoreBrowserLocation("#ai")
	tt.Resize(1040, 900)
	tt.Frame()
	mustClick(t, tt, galleryText("en", "shellContents"))
	if !s.Browser.InfoOpen {
		t.Fatal("For AI TOC drawer did not open below 1200 DIP")
	}
	tt.Key(0, ui.KeyEscape)
	if s.Browser.InfoOpen {
		t.Fatal("Escape did not close For AI TOC drawer")
	}
}
