package gallery

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestToolbarCatalogIdentitiesAndRoutes(t *testing.T) {
	codes := []string{"Toolbar-01", "Toolbar-02", "Toolbar-03", "Toolbar-04"}
	names := []string{
		"Adaptive Action Toolbar",
		"Compact Session Toolbar",
		"Badged Overflow Toolbar",
		"Pinned Submenu Toolbar",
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
			tt := newGalleryTester(t, func() {
				c := ui.Current()
				builds++
				c.SetTheme(s.Appearance.Theme)
				ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(style.Palette.Background)).Children(func() {
					s.componentBody(840, 24, false)
				})
			}, 900, 680)
			tt.SetLocale(locale)
			tt.Advance(time.Second)
			if tt.FrameRequested() || tt.Timers() != 0 {
				t.Fatalf("locale=%s index=%d requested idle frames at rest", locale, index)
			}
			before, stats := builds, tt.Stats()
			tt.Advance(time.Second)
			if now := tt.Stats(); builds != before || stats.Made != now.Made || stats.Measured != now.Measured || stats.Arranged != now.Arranged || stats.Bindings != now.Bindings {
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
				if !s.Toolbars.Forms[1].KeepAwake.Peek() || !s.Toolbars.Forms[1].Bar.IsMoreOpen() {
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
			tt.Close()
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
	tt := newGalleryTester(t, func() {
		c := ui.Current()
		c.SetTheme(s.Appearance.Theme)
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() { s.componentBody(840, 24, false) })
	}, 900, 680)
	tt.SetLocale("en")
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatalf("click %q: %v", label, err)
		}
	}
	target := func() string {
		return toolbarCopy("en", "ActTarget", map[string]any{"env": toolbarEnvLabel("en", d.TargetEnv.Peek())})
	}
	click(toolbarCopy("en", "PresetWide"))
	click(toolbarCopy("en", "OptSmall"))
	click(toolbarCopy("en", "StepWider"))
	click(toolbarCopy("en", "StepWider"))
	if _, ok := tt.AccessByRole(ui.RoleMenuButton, target()); !ok {
		bar, _ := tt.AccessByRole(ui.RoleToolbar, toolbarCopy("en", "BarLabel04"))
		t.Fatalf("wide stage=%g missing inline %q; bar=%+v", d.StageWidth.Peek(), target(), bar.Bounds)
	}
	click(target())
	click(toolbarCopy("en", "EnvProd"))
	if d.TargetEnv.Peek() != "prod" || d.LastAction.Peek() != "env:prod" || d.ActionCount.Peek() != 1 {
		t.Fatalf("inline target receipt = %+v", *d)
	}
	click(toolbarCopy("en", "PresetTight"))
	click("More actions")
	click(target())
	click(toolbarCopy("en", "EnvSandbox"))
	if d.TargetEnv.Peek() != "sandbox" || d.LastAction.Peek() != "env:sandbox" || d.ActionCount.Peek() != 2 || d.Bar.IsMoreOpen() {
		t.Fatalf("overflow target receipt = %+v", *d)
	}
	tt.Advance(time.Second)
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatal("Toolbar-04 requested idle frames after target activation")
	}
}

func TestToolbarCodeCacheTracksTargetEnvNotStageWidth(t *testing.T) {
	s := New()
	defer s.Close()
	for i, codeName := range []string{"Toolbar-01", "Toolbar-02", "Toolbar-03", "Toolbar-04"} {
		want := compiledExample(codeName)
		d := &s.Toolbars.Forms[i]
		d.ensureSeeded(i)
		for _, env := range []string{"staging", "prod", "sandbox"} {
			d.TargetEnv.Set(env)
			d.StageWidth.Set(220)
			for _, lang := range []string{"zh-Hans", "en"} {
				s.locale = lang
				detail := s.toolbarSections(i)
				if detail.BuildCode != nil || detail.resolveCode() != want {
					t.Fatalf("%s code drifted (lang=%s env=%s dynamic=%v)", codeName, lang, env, detail.BuildCode != nil)
				}
			}
		}
	}
	if !strings.Contains(compiledExample("Toolbar-04"), "Target: Staging") {
		t.Fatalf("Toolbar-04 compiled snippet missing Target: Staging")
	}
}

func TestToolbar01NeutralOverviewAndReadableReceipt(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Toolbar-01")
	tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	mustClick(t, tt, toolbarCopy("en", "PresetWide"))
	tt.Frame()
	ov, okO := tt.AccessByRole(ui.RoleButton, toolbarCopy("en", "ActOverview"))
	rc, okR := tt.AccessByRole(ui.RoleButton, toolbarCopy("en", "ActRunChecks"))
	if !okO || !okR {
		t.Fatalf("missing wide Toolbar-01 buttons: overview=%v run-checks=%v", okO, okR)
	}
	// Move pointer away so neither button is hovered.
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Frame()
	img := tt.Image()
	ovBg := img.RGBAAt(int(ov.Bounds.X+2), int(ov.Bounds.Y+2))
	rcBg := img.RGBAAt(int(rc.Bounds.X+2), int(rc.Bounds.Y+2))
	if ovBg != rcBg {
		t.Fatalf("Toolbar-01 non-toggle Overview painted persistent fill %v unlike resting Run checks %v", ovBg, rcBg)
	}

	tt.ClickAt(ov.Bounds.Center())
	tt.Frame()
	status, ok := tt.AccessByRole(ui.RoleStatus, "")
	if !ok {
		t.Fatal("missing toolbar status receipt")
	}
	wantFirst := "Invoked 1 time · Last action: " + toolbarCopy("en", "ActOverview")
	if status.Name != wantFirst {
		t.Fatalf("first click receipt = %q, want %q", status.Name, wantFirst)
	}

	tt.ClickAt(rc.Bounds.Center())
	tt.Frame()
	status, ok = tt.AccessByRole(ui.RoleStatus, "")
	if !ok {
		t.Fatal("missing toolbar status receipt after second click")
	}
	wantSecond := "Invoked 2 times · Last action: " + toolbarCopy("en", "ActRunChecks")
	if status.Name != wantSecond {
		t.Fatalf("second click receipt = %q, want %q", status.Name, wantSecond)
	}
}
