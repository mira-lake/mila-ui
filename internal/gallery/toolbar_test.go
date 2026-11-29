package gallery

import (
	"strings"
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

func TestToolbarGalleryTargetActionAcrossPartitions(t *testing.T) {
	s := New()
	defer s.Close()
	s.locale = "en"
	s.RestoreBrowserLocation("#components/Toolbar-04")
	d := &s.Toolbars.Forms[3]
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(s.Appearance.Theme)
		ui.Column(c).Fill().Children(func() { s.componentBody(c, 840, 24, false) })
	}, 900, 680)
	tt.SetLocale("en")
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatalf("click %q: %v", label, err)
		}
	}
	target := func() string {
		return toolbarCopy("en", "ActTarget", map[string]any{"env": toolbarEnvLabel("en", d.TargetEnv)})
	}

	click(toolbarCopy("en", "PresetWide"))
	click(toolbarCopy("en", "OptSmall"))
	click(toolbarCopy("en", "StepWider"))
	click(toolbarCopy("en", "StepWider"))
	if _, ok := tt.AccessByRole(ui.RoleMenuButton, target()); !ok {
		bar, _ := tt.AccessByRole(ui.RoleToolbar, toolbarCopy("en", "BarLabel04"))
		t.Fatalf("wide stage=%g missing inline %q; bar=%+v", d.StageWidth, target(), bar.Bounds)
	}
	click(target())
	click(toolbarCopy("en", "EnvProd"))
	if d.TargetEnv != "prod" || d.LastAction != "env:prod" || d.ActionCount != 1 {
		t.Fatalf("inline target receipt = %+v", *d)
	}

	click(toolbarCopy("en", "PresetTight"))
	click("More actions")
	click(target())
	click(toolbarCopy("en", "EnvSandbox"))
	if d.TargetEnv != "sandbox" || d.LastAction != "env:sandbox" || d.ActionCount != 2 || d.Bar.MoreOpen {
		t.Fatalf("overflow target receipt = %+v", *d)
	}

	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("Toolbar-04 requested idle frames after target activation")
	}
}

func TestToolbarCodeCacheTracksTargetEnvNotStageWidth(t *testing.T) {
	var d toolbarDemo
	d.ensureSeeded(3)

	staging := toolbarCode(3, &d, "en")
	if !strings.Contains(staging, toolbarEnvLabel("en", "staging")) {
		t.Fatalf("initial Toolbar-04 code missing staging target: %s", staging)
	}

	d.TargetEnv = "prod"
	prod := toolbarCode(3, &d, "en")
	if prod == staging || !strings.Contains(prod, toolbarEnvLabel("en", "prod")) {
		t.Fatalf("Toolbar-04 code did not update for prod target: %s", prod)
	}

	d.TargetEnv = "sandbox"
	sandbox := toolbarCode(3, &d, "en")
	if sandbox == prod || !strings.Contains(sandbox, toolbarEnvLabel("en", "sandbox")) {
		t.Fatalf("Toolbar-04 code did not update for sandbox target: %s", sandbox)
	}

	// Dragging stage width must not invalidate the cached snippet.
	allocs := testing.AllocsPerRun(50, func() {
		d.StageWidth = 220
		if got := toolbarCode(3, &d, "en"); got != sandbox {
			t.Fatalf("stage width change altered cached snippet")
		}
		d.StageWidth = 520
		if got := toolbarCode(3, &d, "en"); got != sandbox {
			t.Fatalf("stage width change altered cached snippet")
		}
	})
	if allocs != 0 {
		t.Fatalf("toolbarCode allocated %.1f times across StageWidth drags, want 0", allocs)
	}
}
