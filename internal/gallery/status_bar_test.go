package gallery

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestStatusBarGalleryRegistrationAndInteraction(t *testing.T) {
	entry, ok := LookupCatalogCode("StatusBar-01")
	if !ok {
		t.Fatal("missing StatusBar-01 catalog registration")
	}
	if entry.Index != statusBarPage || entry.ID != statusBarID || entry.EnglishName != "Service Status Bar" {
		t.Fatalf("unexpected StatusBar-01 identity: %+v", entry)
	}
	if entry.NavigationGroup != "专业组件" || entry.NavigationModule != "服务状态条" {
		t.Fatalf("unexpected StatusBar-01 navigation: %s / %s", entry.NavigationGroup, entry.NavigationModule)
	}
	if browserModuleIcon(entry.NavigationModule) == nil {
		t.Fatal("missing module icon for StatusBar-01")
	}

	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/StatusBar-01")
	*s.documentState().collapsed(statusBarID) = false
	tt := ui.NewTester(s.View, 1100, 820)
	tt.SetLocale("en")
	tt.Frame()

	if !strings.Contains(statusBarUsageCode(&s.StatusBars.Form), "status.Bar(") {
		t.Fatal("missing status.Bar call in usage code")
	}

	// Simulate live incident button updates segments in place.
	mustClick(t, tt, statusBarCopy("en", "BtnIncident"))
	if s.StatusBars.Form.incidentStep != 1 {
		t.Fatalf("expected incidentStep=1, got %d", s.StatusBars.Form.incidentStep)
	}
}

func TestStatusBarCachingAndAppearanceInvalidation(t *testing.T) {
	var d statusBarDemo
	d.init("en")

	firstCode := statusBarUsageCode(&d)
	if allocs := testing.AllocsPerRun(50, func() { _ = statusBarUsageCode(&d) }); allocs != 0 {
		t.Fatalf("statusBarUsageCode allocated when unchanged: %g", allocs)
	}
	d.BlockStyle = true
	secondCode := statusBarUsageCode(&d)
	if secondCode == firstCode || !strings.Contains(secondCode, "status.BarStyleBlock") {
		t.Fatalf("statusBarUsageCode did not invalidate on BlockStyle toggle:\n%s", secondCode)
	}

	lightApp := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	darkApp := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	blackApp := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})

	lightColor := theme.TokensForAppearance(lightApp).Accent.Purple.Mark
	darkColor := theme.TokensForAppearance(darkApp).Accent.Purple.Mark

	segsLight, statusesLight := d.customFixture("en", lightColor)
	if len(segsLight) != 48 || len(statusesLight) != 3 || statusesLight[1].Color != lightColor {
		t.Fatalf("unexpected custom fixture: segs=%d statuses=%+v", len(segsLight), statusesLight)
	}
	if allocs := testing.AllocsPerRun(50, func() { _, _ = d.customFixture("en", lightColor) }); allocs != 0 {
		t.Fatalf("customFixture allocated when locale and color unchanged: %g", allocs)
	}

	// Switching theme color rebuilds statuses with the new Purple.Mark.
	_, statusesDark := d.customFixture("en", darkColor)
	if statusesDark[1].Color != darkColor {
		t.Fatalf("customFixture kept stale canary color %v, want %v", statusesDark[1].Color, darkColor)
	}

	// Switching locale rebuilds localized segment descriptions and status labels.
	segsZh, statusesZh := d.customFixture("zh-Hans", darkColor)
	if segsZh[22].Description != statusBarCopy("zh-Hans", "CustomCanaryDesc") ||
		statusesZh[1].Label != statusBarCopy("zh-Hans", "CustomCanary") {
		t.Fatalf("customFixture did not localize on locale change: desc=%q label=%q", segsZh[22].Description, statusesZh[1].Label)
	}

	// Render custom section with explicit appearance passthrough in OLED Black mode.
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(blackApp.Theme)
		renderStatusBarCustomAndModes(c, &d, blackApp)
	}, 900, 600)
	tt.SetLocale("en")
	tt.Frame()
	if !tt.HasText(statusBarCopy("en", "CustomHeading")) {
		t.Fatal("renderStatusBarCustomAndModes did not render custom section")
	}
}
