package settings_test

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

func clickNode(t *testing.T, tt *ui.Tester, role ui.Role, name string) {
	t.Helper()
	node, ok := tt.AccessByRole(role, name)
	if !ok {
		t.Fatalf("missing %v %q in tree; texts=%v", role, name, tt.Texts())
	}
	tt.ClickAt(node.Bounds.X+node.Bounds.W/2, node.Bounds.Y+node.Bounds.H/2)
}

func TestSectionRowsInlineResetAndGroupReset(t *testing.T) {
	enabled := true
	intensity := 60.0
	advancedOpen := false
	surface := settings.SurfaceGrouped
	resetRowCount := 0
	resetGroupCount := 0

	tt := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		settings.Page(c, settings.PageOptions{}, func() {
			settings.PageHeader(c.Key("head"), settings.PageHeaderOptions{
				Title:       "Preferences",
				Context:     "Workspace · Default",
				Description: "Adjust workspace behavior.",
				Divider:     true,
			})
			modCount := 0
			if !enabled {
				modCount++
			}
			if intensity != 60 {
				modCount++
			}
			settings.Section(c.Key("general"), settings.SectionOptions{
				Title:         "General",
				Description:   "Core interaction options.",
				Surface:       surface,
				ModifiedCount: modCount,
				OnReset: func() {
					resetGroupCount++
					enabled = true
					intensity = 60
				},
			}, func(s *settings.Scope) {
				s.Row(c.Key("enabled"), settings.RowOptions{
					Title:       "Auto save",
					Description: "Save modified settings automatically.",
					Modified:    !enabled,
					OnReset: func() {
						resetRowCount++
						enabled = true
					},
				}, func() {
					toggle.Switch(c.Key("sw"), &enabled, toggle.SwitchOptions{Label: "Auto save"})
				})
				s.StackedRow(c.Key("intensity"), settings.StackedRowOptions{
					Title:    "Tint strength",
					Value:    "60%",
					Modified: intensity != 60,
					OnReset:  func() { intensity = 60 },
				}, func() {
					slider.ElasticSlider(c.Key("sl"), &intensity, 20, 100, slider.ElasticSliderOptions{
						Label: "Tint strength",
						Step:  5,
						Slim:  true,
					})
				})
				s.DisclosureRow(c.Key("advanced"), &advancedOpen, settings.DisclosureRowOptions{
					Title:        "Advanced overrides",
					Description:  "Per-rule toggles.",
					Summary:      "2 active",
					Modified:     !enabled,
					OnReset:      func() { enabled = true },
					ReduceMotion: true,
				}, func() {
					ui.Text(c, "Hidden override details").FontSize(12)
				})
				s.Block(c.Key("note"), settings.BlockOptions{}, func() {
					ui.Text(c, "Custom block content").FontSize(12)
				})
			})
		})
	}, 800, 760, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")

	// Untouched defaults: no inline reset button and no section reset button.
	if _, ok := tt.AccessByRole(ui.RoleButton, "Auto save · Reset to default"); ok {
		t.Fatal("untouched row must not expose an inline reset button")
	}
	if tt.HasText("Reset (1)") {
		t.Fatal("untouched section must not expose group reset button")
	}

	// Folded disclosure keeps body inaccessible.
	if tt.HasText("Hidden override details") {
		t.Fatal("folded disclosure row must hide details")
	}

	// Toggle switch -> inline reset & section reset (1) appear immediately.
	clickNode(t, tt, ui.RoleSwitch, "Auto save")
	if enabled {
		t.Fatal("switch did not toggle off")
	}
	if !tt.HasText("Reset (1)") {
		t.Fatalf("expected section reset counter Reset (1), texts=%v", tt.Texts())
	}

	// Clicking inline reset on disclosure row restores value without expanding disclosure,
	// and sits consistently beside the title on the left (not pushed to the far right).
	rowResetNode, ok := tt.AccessByRole(ui.RoleButton, "Auto save · Reset to default")
	if !ok {
		t.Fatal("missing Auto save inline reset button")
	}
	discResetNode, ok := tt.AccessByRole(ui.RoleButton, "Advanced overrides · Reset to default")
	if !ok {
		t.Fatal("missing Advanced overrides inline reset button")
	}
	discTriggerNode, ok := tt.AccessByRole(ui.RoleDisclosure, "Advanced overrides")
	if !ok {
		t.Fatal("missing Advanced overrides disclosure trigger")
	}
	if discResetNode.Bounds.X > discTriggerNode.Bounds.X+discTriggerNode.Bounds.W*0.5 {
		t.Fatalf("disclosure inline reset should sit beside the title on the left, got reset=%+v trigger=%+v", discResetNode.Bounds, discTriggerNode.Bounds)
	}
	if math.Abs(float64(discResetNode.Bounds.H-rowResetNode.Bounds.H)) > 0.5 {
		t.Fatalf("disclosure inline reset height mismatch: disc=%.1f row=%.1f", discResetNode.Bounds.H, rowResetNode.Bounds.H)
	}
	clickNode(t, tt, ui.RoleButton, "Advanced overrides · Reset to default")
	if !enabled {
		t.Fatal("disclosure inline reset did not fire")
	}
	if advancedOpen {
		t.Fatal("clicking disclosure inline reset must not expand the disclosure row")
	}

	// Expand disclosure via trigger (clicking header area outside inline reset).
	clickNode(t, tt, ui.RoleDisclosure, "Advanced overrides")
	if !advancedOpen || !tt.HasText("Hidden override details") {
		t.Fatalf("expected disclosure body after clicking header, open=%v texts=%v", advancedOpen, tt.Texts())
	}

	// Modify both switch and slider, then test row reset and section reset.
	clickNode(t, tt, ui.RoleSwitch, "Auto save")
	intensity = 100
	tt.Frame()
	if !tt.HasText("Reset (2)") {
		t.Fatalf("expected Reset (2), texts=%v", tt.Texts())
	}
	clickNode(t, tt, ui.RoleButton, "Auto save · Reset to default")
	if resetRowCount != 1 || !enabled || !tt.HasText("Reset (1)") {
		t.Fatalf("inline row reset failed: count=%d enabled=%v texts=%v", resetRowCount, enabled, tt.Texts())
	}
	clickNode(t, tt, ui.RoleButton, "Reset (1)")
	if resetGroupCount != 1 || intensity != 60 {
		t.Fatalf("section reset failed: count=%d intensity=%v", resetGroupCount, intensity)
	}

	// Switch to flat surface and verify it still renders cleanly.
	surface = settings.SurfaceFlat
	tt.Frame()
	if !tt.HasText("General") || !tt.HasText("Custom block content") {
		t.Fatalf("flat surface missing content: %v", tt.Texts())
	}
}

func TestSubNavOrientationsAndKeyboardNavigation(t *testing.T) {
	active := "model"
	orientation := settings.SubNavHorizontal
	changed := ""

	items := []settings.SubNavItem{
		{ID: "model", Label: "Models", Icon: icons.Sparkles()},
		{ID: "disabled", Label: "Locked", Disabled: true},
		{ID: "account", Label: "Account", Modified: true, Badge: "2"},
		{ID: "cli", Label: "CLI"},
	}

	render := func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		settings.SubNavLayout(c.Key("subnav"), &active, items, settings.SubNavOptions{
			Label:       "Provider sections",
			Orientation: orientation,
			OnChange:    func(id string) { changed = id },
		}, func(id string) {
			ui.Text(c, "Panel:"+id).FontSize(14)
		})
	}

	tt := ui.NewTesterWith(render, 860, 400, ui.TesterOptions{})
	if !tt.HasText("Panel:model") {
		t.Fatalf("expected initial panel model, texts=%v", tt.Texts())
	}

	// Clicking a disabled tab does not switch selection.
	clickNode(t, tt, ui.RoleTab, "Locked")
	if active != "model" {
		t.Fatalf("disabled tab changed active to %q", active)
	}

	// Clicking Account switches panel and invokes OnChange.
	clickNode(t, tt, ui.RoleTab, "Account")
	if active != "account" || changed != "account" || !tt.HasText("Panel:account") {
		t.Fatalf("tab click failed: active=%q changed=%q texts=%v", active, changed, tt.Texts())
	}

	// Vertical B-rail places tablist beside the content panel (panel X > rail right edge).
	orientation = settings.SubNavVertical
	tt.Frame()
	rail, ok := tt.AccessByRole(ui.RoleTabList, "Provider sections")
	if !ok {
		t.Fatal("missing vertical tablist")
	}
	panel, ok := tt.AccessByRole(ui.RoleRegion, "Account")
	if !ok {
		t.Fatal("missing tab panel")
	}
	if panel.Bounds.X <= rail.Bounds.X+rail.Bounds.W-1 {
		t.Fatalf("vertical subnav should place panel beside rail: rail=%+v panel=%+v", rail.Bounds, panel.Bounds)
	}

	// Auto mode switches to horizontal in narrow width (< 720 DIP) and vertical in wide width (>= 720 DIP).
	orientation = settings.SubNavAuto
	narrow := ui.NewTesterWith(render, 520, 400, ui.TesterOptions{})
	narrow.Frame()
	nRail, ok := narrow.AccessByRole(ui.RoleTabList, "Provider sections")
	if !ok {
		t.Fatal("missing auto narrow tablist")
	}
	nPanel, ok := narrow.AccessByRole(ui.RoleRegion, "Account")
	if !ok {
		t.Fatal("missing auto narrow panel")
	}
	if nPanel.Bounds.Y < nRail.Bounds.Y+nRail.Bounds.H-1 {
		t.Fatalf("narrow auto subnav should stack panel below strip: strip=%+v panel=%+v", nRail.Bounds, nPanel.Bounds)
	}
}

func TestPinnedStageToggleBetweenPinnedAndFlow(t *testing.T) {
	pinned := true
	var scroll ui.ScrollState
	var toggles []bool

	tt := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		settings.PinnedStage(c.Key("stage"), &pinned, settings.PinnedStageOptions{
			Title:          "Live preview",
			Status:         "Active",
			Scroll:         &scroll,
			ViewportHeight: 360,
			OnPinChange:    func(p bool) { toggles = append(toggles, p) },
		}, func() {
			ui.Text(c, "Pinned preview content").FontSize(13)
		}, func() {
			for i := 0; i < 16; i++ {
				ui.Box(c.Key(i)).FillWidth().Height(36).Children(func() {
					ui.Text(c, "Setting row").FontSize(13)
				})
			}
		})
	}, 640, 400, ui.TesterOptions{})
	tt.SetLocale("en")

	// Start pinned: clicking unpin toggles pinned -> false.
	clickNode(t, tt, ui.RoleButton, "Unpin preview")
	if pinned || len(toggles) != 1 || toggles[0] {
		t.Fatalf("unpin click failed: pinned=%v toggles=%v", pinned, toggles)
	}

	// After unpinning, scrolling moves the preview card with the body; re-pinning restores pinned state.
	clickNode(t, tt, ui.RoleButton, "Pin preview to top")
	if !pinned || len(toggles) != 2 || !toggles[1] {
		t.Fatalf("re-pin click failed: pinned=%v toggles=%v", pinned, toggles)
	}

	// Chinese locale exposes localized pin tooltip/label.
	tt.SetLocale("zh-Hans")
	tt.Frame()
	pinBtn, ok := tt.AccessByRole(ui.RoleButton, "取消固定，随页面滚动")
	if !ok {
		t.Fatalf("missing zh-Hans unpin button; texts=%v", tt.Texts())
	}
	if pinBtn.Bounds.H > 23 {
		t.Fatalf("pin toggle height regressed: got %.1f, want <= 23", pinBtn.Bounds.H)
	}
}

func assertNear(t *testing.T, label string, got, want float32) {
	t.Helper()
	if math.Abs(float64(got-want)) > 0.5 {
		t.Fatalf("%s shifted: got %.2f, want %.2f (delta %.2f)", label, got, want, got-want)
	}
}

func TestZeroLayoutShiftOnModifyAndReset(t *testing.T) {
	enabled := true
	intensity := 60.0
	activeTab := "models"

	tt := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		modCount := 0
		if !enabled {
			modCount++
		}
		if intensity != 60 {
			modCount++
		}
		settings.Page(c, settings.PageOptions{MaxWidth: 780, Gap: 16}, func() {
			settings.PageHeader(c.Key("head"), settings.PageHeaderOptions{
				Title:       "Preferences",
				Context:     "Auto-saved",
				Description: "Changes take effect immediately.",
			})
			settings.SubNavLayout(c.Key("subnav"), &activeTab, []settings.SubNavItem{
				{ID: "models", Label: "Models", Modified: modCount > 0},
				{ID: "cli", Label: "CLI"},
			}, settings.SubNavOptions{
				Label:       "Subnav",
				Orientation: settings.SubNavHorizontal,
			}, func(string) {
				settings.Section(c.Key("general"), settings.SectionOptions{
					Title:         "General",
					ModifiedCount: modCount,
					OnReset: func() {
						enabled = true
						intensity = 60
					},
				}, func(s *settings.Scope) {
					s.Row(c.Key("enabled"), settings.RowOptions{
						Title:       "Auto save",
						Description: "Save modified settings automatically.",
						Modified:    !enabled,
						OnReset:     func() { enabled = true },
					}, func() {
						toggle.Switch(c.Key("sw"), &enabled, toggle.SwitchOptions{Label: "Auto save"})
					})
					s.StackedRow(c.Key("intensity"), settings.StackedRowOptions{
						Title:    "Tint strength",
						Value:    "60%",
						Modified: intensity != 60,
						OnReset:  func() { intensity = 60 },
					}, func() {
						slider.ElasticSlider(c.Key("sl"), &intensity, 20, 100, slider.ElasticSliderOptions{
							Label: "Tint strength",
							Step:  5,
							Slim:  true,
						})
					})
				})
			})
		})
	}, 780, 680, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")

	getBounds := func(role ui.Role, name string) ui.Rect {
		t.Helper()
		n, ok := tt.AccessByRole(role, name)
		if !ok {
			t.Fatalf("missing %v %q", role, name)
		}
		return n.Bounds
	}

	// Capture baseline geometry when all settings are at defaults.
	baseGroup := getBounds(ui.RoleGroup, "General")
	baseSwitch := getBounds(ui.RoleSwitch, "Auto save")
	baseSlider := getBounds(ui.RoleSlider, "Tint strength")
	baseCLITab := getBounds(ui.RoleTab, "CLI")

	// Modify both settings: section reset, inline reset, and horizontal modified dot appear.
	enabled = false
	intensity = 85
	tt.Frame()

	modGroup := getBounds(ui.RoleGroup, "General")
	modSwitch := getBounds(ui.RoleSwitch, "Auto save")
	modSlider := getBounds(ui.RoleSlider, "Tint strength")
	modCLITab := getBounds(ui.RoleTab, "CLI")

	assertNear(t, "Section group Y on modify", modGroup.Y, baseGroup.Y)
	assertNear(t, "Section group H on modify", modGroup.H, baseGroup.H)
	assertNear(t, "Switch X on modify", modSwitch.X, baseSwitch.X)
	assertNear(t, "Switch Y on modify", modSwitch.Y, baseSwitch.Y)
	assertNear(t, "Slider Y on modify", modSlider.Y, baseSlider.Y)
	assertNear(t, "Neighbor horizontal tab X on modify", modCLITab.X, baseCLITab.X)

	// Inline reset and section reset must remain compact (no default ui.Button bloat).
	inlineReset := getBounds(ui.RoleButton, "Auto save · Reset to default")
	if inlineReset.H > 21 {
		t.Fatalf("inline reset height regressed: got %.1f, want <= 21", inlineReset.H)
	}
	sectionReset := getBounds(ui.RoleButton, "Reset (2)")
	if sectionReset.H > 23 {
		t.Fatalf("section reset height regressed: got %.1f, want <= 23", sectionReset.H)
	}

	// Clicking section reset returns to exact baseline geometry.
	clickNode(t, tt, ui.RoleButton, "Reset (2)")
	resetGroup := getBounds(ui.RoleGroup, "General")
	resetSwitch := getBounds(ui.RoleSwitch, "Auto save")
	resetSlider := getBounds(ui.RoleSlider, "Tint strength")
	assertNear(t, "Section group Y after reset", resetGroup.Y, baseGroup.Y)
	assertNear(t, "Section group H after reset", resetGroup.H, baseGroup.H)
	assertNear(t, "Switch Y after reset", resetSwitch.Y, baseSwitch.Y)
	assertNear(t, "Slider Y after reset", resetSlider.Y, baseSlider.Y)
}
