package gallery

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestToolbarCatalogIdentitiesAndRoutes(t *testing.T) {
	codes := []string{"Toolbar-01", "Toolbar-02", "Toolbar-03", "Toolbar-04"}
	names := []string{
		"Adaptive Action Toolbar",
		"Compact Session and Switch Toolbar",
		"Badged Overflow Toolbar",
		"Pinned Primary and Submenu Toolbar",
	}
	for i, code := range codes {
		entry, ok := LookupCatalogCode(code)
		if !ok || entry.ID != toolbarIDs[i] || entry.Index != toolbarBasePage+i || entry.EnglishName != names[i] || entry.NavigationModule != "工具栏" {
			t.Fatalf("unexpected catalog registration for %s: ok=%v entry=%+v", code, ok, entry)
		}
		s := New()
		for _, route := range []string{"#components/" + code, "#components/" + toolbarIDs[i]} {
			s.RestoreBrowserLocation(route)
			if s.Page != toolbarBasePage+i || s.Mode != "" {
				t.Fatalf("route %s resolved to page=%d mode=%q", route, s.Page, s.Mode)
			}
		}
		s.Close()
	}

	s := New()
	defer s.Close()
	s.RestoreBrowserLocation("#components/module/toolbar")
	if s.Mode != "module" {
		t.Fatalf("expected module mode for #components/module/toolbar, got %q", s.Mode)
	}
}

func TestToolbarGalleryFormsBilingualAndIdleLifecycle(t *testing.T) {
	for _, locale := range []string{"zh-Hans", "en"} {
		for index := range 4 {
			s := New()
			s.locale = locale
			s.Page = toolbarBasePage + index
			s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))

			builds := 0
			tt := ui.NewTester(func(c *ui.Context) {
				builds++
				c.SetTheme(s.Appearance.Theme)
				ui.Column(c).Fill().Background(c.Theme().Background).Children(func() {
					s.componentBody(c, 840, 24, false)
				})
			}, 900, 680)
			tt.SetLocale(locale)
			tt.Advance(time.Second)

			if tt.FramePending() {
				t.Fatalf("locale=%s index=%d requested idle frames at rest", locale, index)
			}
			before := builds
			tt.Advance(time.Second)
			if builds != before {
				t.Fatalf("locale=%s index=%d rebuilt while idle (%d -> %d)", locale, index, before, builds)
			}

			moreLabel := "更多操作"
			if locale == "en" {
				moreLabel = "More actions"
			}

			switch index {
			case 0:
				// Default medium width overflows; clicking Wide preset restores full row without More.
				if _, ok := tt.AccessByRole(ui.RoleMenuButton, moreLabel); !ok {
					t.Fatalf("locale=%s Toolbar-01 expected More trigger at default medium width", locale)
				}
				if err := tt.Click(toolbarCopy(locale, "PresetWide")); err != nil {
					t.Fatalf("locale=%s click Wide preset: %v", locale, err)
				}
				if _, ok := tt.AccessByRole(ui.RoleMenuButton, moreLabel); ok {
					t.Fatalf("locale=%s Toolbar-01 More trigger remained at wide width", locale)
				}

			case 1:
				// Open More on Compact Session Strip and flip Keep computer awake switch.
				if err := tt.Click(moreLabel); err != nil {
					t.Fatalf("locale=%s Toolbar-02 open More: %v", locale, err)
				}
				if err := tt.Click(toolbarCopy(locale, "ActKeepAwake")); err != nil {
					t.Fatalf("locale=%s Toolbar-02 click KeepAwake: %v", locale, err)
				}
				if !s.Toolbars.Forms[1].KeepAwake || !s.Toolbars.Forms[1].Bar.MoreOpen {
					t.Fatalf("locale=%s expected KeepAwake=true and More still open: %+v", locale, s.Toolbars.Forms[1])
				}

			case 2:
				// Jump to 99+ cap and verify overflow menu preserves badges.
				if err := tt.Click("99+ (128)"); err != nil {
					t.Fatalf("locale=%s Toolbar-03 click 99+ (128): %v", locale, err)
				}
				if !tt.HasText("99+") {
					t.Fatalf("locale=%s Toolbar-03 missing 99+ badge", locale)
				}
				if err := tt.Click(moreLabel); err != nil {
					t.Fatalf("locale=%s Toolbar-03 open More: %v", locale, err)
				}
				if !tt.HasText("NEW") {
					t.Fatalf("locale=%s Toolbar-03 overflow menu missing NEW badge", locale)
				}

			case 3:
				// Pinned Run pipeline remains inline while unpinned items overflow.
				if _, ok := tt.AccessByRole(ui.RoleButton, toolbarCopy(locale, "ActRunPipeline")); !ok {
					t.Fatalf("locale=%s Toolbar-04 pinned Run pipeline missing inline", locale)
				}
			}

			s.Close()
		}
	}
}
