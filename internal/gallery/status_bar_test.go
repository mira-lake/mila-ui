package gallery

import (
	"image"
	"slices"
	"strings"
	"testing"
	"time"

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
	if entry.NavigationGroup != "反馈与状态" || entry.NavigationModule != "服务状态条" {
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

	enCode := statusBarUsageCode(&s.StatusBars.Form)
	for _, want := range []string{
		"status.CountBarSegments(segments, nil)",
		"uptimePct :=",
		`fmt.Sprintf("%.1f%% uptime", uptimePct)`,
		"status.Bar(",
	} {
		if !strings.Contains(enCode, want) {
			t.Fatalf("English StatusBar-01 usage code missing %q:\n%s", want, enCode)
		}
	}
	if !slices.Contains(tt.Texts(), "91.1% uptime") || slices.Contains(tt.Texts(), "91.1%") {
		t.Fatalf("English StatusBar-01 badge must label uptime explicitly, got texts=%v", tt.Texts())
	}
	tt.SetLocale("zh-Hans")
	tt.Frame()
	zhCode := statusBarUsageCode(&s.StatusBars.Form)
	if !strings.Contains(zhCode, `fmt.Sprintf("可用率 %.1f%%", uptimePct)`) {
		t.Fatalf("Chinese StatusBar-01 usage code missing localized uptime format:\n%s", zhCode)
	}
	if !slices.Contains(tt.Texts(), "可用率 91.1%") || slices.Contains(tt.Texts(), "91.1%") {
		t.Fatalf("Chinese StatusBar-01 badge must label uptime explicitly, got texts=%v", tt.Texts())
	}
	tt.SetLocale("en")
	tt.Frame()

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

	lightColor := lightApp.Tokens().Accent.Purple.Mark
	darkColor := darkApp.Tokens().Accent.Purple.Mark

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

	// Render custom section with opaque vs translucent matched Appearance and verify
	// all 3 bars inherit the window material in their tooltip.
	opaqueApp := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark, PanelMaterial: theme.PanelSolid})
	translucentApp := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark, PanelMaterial: theme.PanelTranslucent})
	captureTooltip := func(app *theme.Appearance, barLabel string) (*image.RGBA, ui.Rect) {
		var local statusBarDemo
		local.init("en")
		local.ReduceMotion = true
		tt := ui.NewTester(func(c *ui.Context) {
			theme.Adopt(c, app)
			ui.Column(c).Fill().Background(ui.RGB(230, 80, 40)).Padding(64, 24).Children(func() {
				renderStatusBarCustomAndModes(c, &local)
			})
		}, 900, 720)
		tt.SetLocale("en")
		tt.Frame()
		plot, ok := tt.AccessByRole(ui.RoleGroup, barLabel)
		if !ok {
			t.Fatalf("missing bar plot %q", barLabel)
		}
		tt.Move(plot.Bounds.X+plot.Bounds.W*0.5, plot.Bounds.Y+plot.Bounds.H*0.5)
		tt.Advance(250 * time.Millisecond)
		tip, ok := tt.AccessByRole(ui.RoleTooltip, "")
		if !ok || tip.Bounds.W <= 8 || tip.Bounds.H <= 8 {
			t.Fatalf("bar %q did not show RoleTooltip on hover: ok=%v bounds=%+v", barLabel, ok, tip.Bounds)
		}
		return tt.Image(), tip.Bounds
	}

	for _, barLabel := range []string{
		statusBarCopy("en", "StyleStripLabel"),
		statusBarCopy("en", "StyleBlockLabel"),
		statusBarCopy("en", "CustomHeading"),
	} {
		opaqueImg, opaqueBounds := captureTooltip(opaqueApp, barLabel)
		translucentImg, translucentBounds := captureTooltip(translucentApp, barLabel)
		if opaqueBounds != translucentBounds {
			t.Fatalf("bar %q tooltip bounds shifted between materials: opaque=%+v translucent=%+v",
				barLabel, opaqueBounds, translucentBounds)
		}
		differ := false
		minX, maxX := int(opaqueBounds.X+2), int(opaqueBounds.X+opaqueBounds.W-2)
		minY, maxY := int(opaqueBounds.Y+2), int(opaqueBounds.Y+opaqueBounds.H-2)
		for y := minY; y < maxY && !differ; y++ {
			for x := minX; x < maxX; x++ {
				if opaqueImg.RGBAAt(x, y) != translucentImg.RGBAAt(x, y) {
					differ = true
					break
				}
			}
		}
		if !differ {
			t.Fatalf("bar %q tooltip interior did not reflect Appearance PanelMaterial (bounds=%+v corner=%+v)",
				barLabel, opaqueBounds, opaqueImg.RGBAAt(int(opaqueBounds.X+4), int(opaqueBounds.Y+4)))
		}
	}
}
