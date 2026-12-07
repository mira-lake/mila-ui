package settings_test

import (
	"math"
	"slices"
	"strings"
	"testing"
	"time"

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
	pinBtn, ok := tt.AccessByRole(ui.RoleButton, "取消 Pin，随页面滚动")
	if !ok {
		t.Fatalf("missing zh-Hans unpin button; texts=%v", tt.Texts())
	}
	if pinBtn.Bounds.H > 23 {
		t.Fatalf("pin toggle height regressed: got %.1f, want <= 23", pinBtn.Bounds.H)
	}
}

func TestPinnedStageReportsAutomaticScrolling(t *testing.T) {
	pinned := true
	var scroll ui.ScrollState
	height := float32(360)
	tt := ui.NewTesterWith(func(c *ui.Context) {
		settings.PinnedStage(c.Key("stage"), &pinned, settings.PinnedStageOptions{
			Title: "Preview", Scroll: &scroll, ViewportHeight: height,
		}, func() {
			ui.Box(c).FillWidth().Height(250)
		}, func() {
			ui.Box(c).FillWidth().Height(720)
		})
	}, 360, 720, ui.TesterOptions{})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	label := "当前随页面滚动，点击取消自动 Pin"
	before, ok := tt.AccessByRole(ui.RoleButton, label)
	if !ok || !tt.HasText("随页滚动") || tt.HasText("已 Pin") || !pinned {
		t.Fatal("short viewport should report scrolling and retain the pin preference")
	}
	scroll.Y = 40
	tt.Frame()
	after, ok := tt.AccessByRole(ui.RoleButton, label)
	if !ok || after.Bounds.Y >= before.Bounds.Y {
		t.Fatal("preview should move with the body at the short height")
	}
	height = 620
	tt.Frame()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "取消 Pin，随页面滚动"); !ok || !tt.HasText("已 Pin") || !pinned {
		t.Fatal("the existing pin preference should take effect at the taller height")
	}
	height = 360
	tt.Frame()
	tt.Frame()
	scroll.Y = 0
	tt.Frame()
	clickNode(t, tt, ui.RoleButton, label)
	if pinned {
		t.Fatal("the scrolling indicator should let the user cancel automatic pinning")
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

func TestDisabledSectionBlocksEditsAcrossAllRows(t *testing.T) {
	rowHits, stackedHits, discHits, actionHits := 0, 0, 0, 0
	discOpen := true

	tt := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		settings.Section(c.Key("sec"), settings.SectionOptions{
			Title:         "Locked policy",
			Disabled:      true,
			ModifiedCount: 1,
			OnReset:       func() { actionHits++ },
			Actions: func() {
				ui.Button(c.Key("extra"), "Extra").OnClick(func() { actionHits++ })
			},
		}, func(s *settings.Scope) {
			s.Row(c.Key("r"), settings.RowOptions{
				Title:    "Row item",
				Modified: true,
				OnReset:  func() { rowHits++ },
			}, func() {
				ui.Button(c.Key("row-btn"), "Row action").OnClick(func() { rowHits++ })
			})
			s.StackedRow(c.Key("sr"), settings.StackedRowOptions{
				Title: "Stacked item",
			}, func() {
				ui.Button(c.Key("stacked-btn"), "Stacked action").OnClick(func() { stackedHits++ })
			})
			s.DisclosureRow(c.Key("dr"), &discOpen, settings.DisclosureRowOptions{
				Title:        "Expanded item",
				ReduceMotion: true,
			}, func() {
				ui.Button(c.Key("disc-btn"), "Inner action").OnClick(func() { discHits++ })
			})
		})
	}, 720, 620, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")

	for _, name := range []string{"Extra", "Row action", "Stacked action", "Inner action"} {
		node, ok := tt.AccessByRole(ui.RoleButton, name)
		if !ok {
			t.Fatalf("missing disabled button %q", name)
		}
		if !node.Disabled {
			t.Fatalf("button %q inside disabled Section must report Disabled=true", name)
		}
		tt.ClickAt(node.Bounds.X+node.Bounds.W/2, node.Bounds.Y+node.Bounds.H/2)
	}
	if rowHits != 0 || stackedHits != 0 || discHits != 0 || actionHits != 0 {
		t.Fatalf("disabled Section controls fired callbacks: row=%d stacked=%d disc=%d action=%d",
			rowHits, stackedHits, discHits, actionHits)
	}
}

func TestSubNavKeyboardNavigationRovingFocusAndNarrowCap(t *testing.T) {
	active := "models"
	orientation := settings.SubNavHorizontal
	var changes []string
	items := []settings.SubNavItem{
		{ID: "models", Label: "Models with an intentionally very long navigation label that must ellipsize inside narrow strips"},
		{ID: "locked", Label: "Locked", Disabled: true},
		{ID: "account", Label: "Account"},
		{ID: "cli", Label: "CLI"},
	}

	render := func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).FillWidth().MinWidth(0).Gap(12).Children(func() {
			settings.SubNavLayout(c.Key("subnav"), &active, items, settings.SubNavOptions{
				Label:       "Topics",
				Orientation: orientation,
				OnChange:    func(id string) { changes = append(changes, id) },
			}, func(id string) {
				ui.Button(c.Key("inside"), "Inside "+id)
			})
		})
	}

	// Narrow 360-DIP strip caps long horizontal tab within container width.
	tt := ui.NewTesterWith(render, 360, 400, ui.TesterOptions{})
	firstTab, ok := tt.AccessByRole(ui.RoleTab, items[0].Label)
	if !ok {
		t.Fatal("missing long horizontal tab")
	}
	if firstTab.Bounds.W > 361 {
		t.Fatalf("long horizontal tab overflowed 360 DIP strip: width=%.1f", firstTab.Bounds.W)
	}

	// Horizontal keyboard navigation: focus active tab, Right skips Locked -> Account, End -> CLI, Home -> Models.
	tt.ClickAt(firstTab.Bounds.X+16, firstTab.Bounds.Y+firstTab.Bounds.H/2)
	tt.Key(0, ui.KeyRight)
	if active != "account" {
		t.Fatalf("Right arrow did not skip disabled tab to account: active=%q changes=%v", active, changes)
	}
	tt.Key(0, ui.KeyEnd)
	if active != "cli" {
		t.Fatalf("End key did not jump to cli: active=%q", active)
	}
	tt.Key(0, ui.KeyHome)
	if active != "models" {
		t.Fatalf("Home key did not return to models: active=%q", active)
	}
	// Roving single Tab stop: pressing Tab leaves the tablist directly to the panel control.
	tt.Key(0, ui.KeyTab)
	insideBtn, ok := tt.AccessByRole(ui.RoleButton, "Inside models")
	if !ok || !insideBtn.Focused {
		t.Fatalf("Tab should leave roving tablist directly to panel button: ok=%v focused=%v", ok, insideBtn.Focused)
	}

	// Switch orientation to vertical while keeping active tab key intact; Down/Up switch tabs.
	orientation = settings.SubNavVertical
	tt.Frame()
	modelsTab, ok := tt.AccessByRole(ui.RoleTab, items[0].Label)
	if !ok {
		t.Fatal("missing models tab in vertical rail")
	}
	tt.ClickAt(modelsTab.Bounds.X+16, modelsTab.Bounds.Y+modelsTab.Bounds.H/2)
	tt.Key(0, ui.KeyDown)
	if active != "account" {
		t.Fatalf("Down arrow in vertical rail did not switch to account: active=%q", active)
	}
	tt.Key(0, ui.KeyUp)
	if active != "models" {
		t.Fatalf("Up arrow in vertical rail did not return to models: active=%q", active)
	}
}

func TestNarrowDisclosureZeroShiftTabOrderAndNilState(t *testing.T) {
	modified := false
	open := false

	tt := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		summary := "Default"
		if modified {
			summary = "Customized with an unusually long caller summary string"
		}
		settings.Page(c, settings.PageOptions{MaxWidth: 360}, func() {
			// Titleless resettable section reserves header geometry so toggling
			// ModifiedCount from 0 to 1 causes zero shift.
			modCount := 0
			if modified {
				modCount = 1
			}
			settings.Section(c.Key("sec"), settings.SectionOptions{
				ModifiedCount: modCount,
				OnReset:       func() { modified = false },
			}, func(s *settings.Scope) {
				s.DisclosureRow(c.Key("adv"), &open, settings.DisclosureRowOptions{
					Title:        "Advanced workspace overrides",
					Description:  "Optional per-workspace toggles for diagnostics and save formatting.",
					Summary:      summary,
					Modified:     modified,
					OnReset:      func() { modified = false },
					ReduceMotion: true,
				}, func() {
					ui.Text(c, "Expanded content").FontSize(12)
				})
				// Nil expanded retains toggle state locally across builds.
				s.DisclosureRow(c.Key("local-disc"), nil, settings.DisclosureRowOptions{
					Title:        "Local disclosure",
					ReduceMotion: true,
				}, func() {
					ui.Text(c, "Local disclosure body").FontSize(12)
				})
			})
		})
	}, 360, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")

	baseAdv, ok := tt.AccessByRole(ui.RoleDisclosure, "Advanced workspace overrides")
	if !ok {
		t.Fatal("missing Advanced workspace overrides disclosure")
	}
	baseLocal, ok := tt.AccessByRole(ui.RoleDisclosure, "Local disclosure")
	if !ok {
		t.Fatal("missing Local disclosure")
	}

	// Modify at 360 DIP: folded disclosure height and sibling Y must stay identical (0 shift).
	modified = true
	tt.Frame()
	modAdv, _ := tt.AccessByRole(ui.RoleDisclosure, "Advanced workspace overrides")
	modLocal, _ := tt.AccessByRole(ui.RoleDisclosure, "Local disclosure")
	assertNear(t, "360-DIP disclosure Y on modify", modAdv.Bounds.Y, baseAdv.Bounds.Y)
	assertNear(t, "360-DIP disclosure H on modify", modAdv.Bounds.H, baseAdv.Bounds.H)
	assertNear(t, "360-DIP sibling row Y on modify", modLocal.Bounds.Y, baseLocal.Bounds.Y)

	// Tab order: disclosure trigger MUST come before its sibling inline Reset button.
	tt.Key(0, ui.KeyTab) // Section Reset (1)
	tt.Key(0, ui.KeyTab) // Disclosure trigger (first stop in row)
	advFocused, _ := tt.AccessByRole(ui.RoleDisclosure, "Advanced workspace overrides")
	if !advFocused.Focused {
		t.Fatalf("expected disclosure trigger to receive Tab before inline Reset; adv=%+v", advFocused)
	}
	tt.Key(0, ui.KeyTab) // Inline Reset button (second stop in row)
	resetFocused, ok := tt.AccessByRole(ui.RoleButton, "Advanced workspace overrides · Reset to default")
	if !ok || !resetFocused.Focused {
		t.Fatalf("expected inline Reset button to receive Tab right after disclosure trigger; ok=%v reset=%+v", ok, resetFocused)
	}

	// Nil-expanded DisclosureRow retains its open state locally across frames.
	clickNode(t, tt, ui.RoleDisclosure, "Local disclosure")
	if !tt.HasText("Local disclosure body") {
		t.Fatalf("nil-expanded DisclosureRow did not retain open state; texts=%v", tt.Texts())
	}
}

func TestPinnedStageUnboundedHidesToggleAndFocusPreserved(t *testing.T) {
	pinned := true
	unbounded := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		settings.PinnedStage(c.Key("stage"), &pinned, settings.PinnedStageOptions{
			Title: "Preview",
		}, func() {
			ui.Text(c, "Stage preview").FontSize(12)
		}, func() {
			ui.Text(c, "Stage body").FontSize(12)
		})
	}, 600, 400, ui.TesterOptions{})
	unbounded.SetLocale("en")
	if _, ok := unbounded.AccessByRole(ui.RoleButton, "Unpin preview"); ok {
		t.Fatal("unbounded PinnedStage must hide non-functional pin toggle")
	}

	// Bounded PinnedStage preserves focus on the toggle button and resets scroll to 0 on unpin.
	var scroll ui.ScrollState
	scroll.Y = 240
	bounded := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		settings.PinnedStage(c.Key("stage"), &pinned, settings.PinnedStageOptions{
			Title:          "Preview",
			Scroll:         &scroll,
			ViewportHeight: 380,
		}, func() {
			ui.Box(c).FillWidth().Height(64).Children(func() {
				ui.Text(c, "Compact preview").FontSize(12)
			})
		}, func() {
			for i := 0; i < 14; i++ {
				ui.Box(c.Key(i)).FillWidth().Height(40).Children(func() {
					ui.Text(c, "Row").FontSize(12)
				})
			}
		})
	}, 600, 420, ui.TesterOptions{})
	bounded.SetLocale("en")

	clickNode(t, bounded, ui.RoleButton, "Unpin preview")
	if pinned {
		t.Fatal("expected unpin to set pinned=false")
	}
	if scroll.Y != 0 {
		t.Fatalf("unpinning should anchor scroll.Y to 0 so toggle stays visible, got %.1f", scroll.Y)
	}
	pinBtn, ok := bounded.AccessByRole(ui.RoleButton, "Pin preview to top")
	if !ok || !pinBtn.Focused || pinBtn.Bounds.Y < 0 {
		t.Fatalf("pin toggle should keep focus and stay visible after unpin: ok=%v focused=%v bounds=%+v", ok, pinBtn.Focused, pinBtn.Bounds)
	}
}

func TestDisclosureDescriptionStartAlignedAndPinnedStageHorizontalAlignment(t *testing.T) {
	open := false
	pinned := true
	var scroll ui.ScrollState

	tt := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		settings.Page(c, settings.PageOptions{MaxWidth: 780}, func() {
			settings.PinnedStage(c.Key("stage"), &pinned, settings.PinnedStageOptions{
				Title:          "Live preview",
				Status:         "Ready",
				Scroll:         &scroll,
				ViewportHeight: 420,
			}, func() {
				ui.Text(c, "Preview line").FontSize(13)
			}, func() {
				settings.Section(c.Key("sec"), settings.SectionOptions{
					Title: "Overrides",
				}, func(s *settings.Scope) {
					s.DisclosureRow(c.Key("disc"), &open, settings.DisclosureRowOptions{
						Title:        "Workspace override rules",
						Description:  "Short aligned description.",
						Summary:      "Default",
						ReduceMotion: true,
					}, func() {
						ui.Text(c, "Inner option").FontSize(13)
					})
				})
			})
		})
	}, 780, 560, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")

	discNode, ok := tt.AccessByRole(ui.RoleDisclosure, "Workspace override rules")
	if !ok {
		t.Fatalf("missing disclosure trigger; texts=%v", tt.Texts())
	}
	// Verify the rendered description glyphs paint near the leading 18-DIP edge
	// rather than horizontally centered inside the disclosure trigger.
	img := tt.Image()
	bg := img.RGBAAt(int(discNode.Bounds.X+4), int(discNode.Bounds.Y+discNode.Bounds.H-6))
	descY0 := int(discNode.Bounds.Y + 34)
	descY1 := int(discNode.Bounds.Y + discNode.Bounds.H - 6)
	firstInkX := -1
	for x := int(discNode.Bounds.X + 8); x < int(discNode.Bounds.X+discNode.Bounds.W-8); x++ {
		for y := descY0; y < descY1; y++ {
			px := img.RGBAAt(x, y)
			dr := int(px.R) - int(bg.R)
			dg := int(px.G) - int(bg.G)
			db := int(px.B) - int(bg.B)
			if dr*dr+dg*dg+db*db > 400 {
				firstInkX = x
				break
			}
		}
		if firstInkX >= 0 {
			break
		}
	}
	if firstInkX < 0 {
		t.Fatal("expected painted description glyphs inside disclosure row")
	}
	if float32(firstInkX) > discNode.Bounds.X+40 {
		t.Fatalf("disclosure description painted too far right (firstInkX=%d, triggerX=%.1f); expected leading alignment", firstInkX, discNode.Bounds.X)
	}

	// Stage preview text X must not step horizontally when switching between pinned and released flow.
	pinnedPrev, ok := tt.AccessByRole(ui.RoleText, "Preview line")
	if !ok {
		t.Fatal("missing preview text while pinned")
	}
	clickNode(t, tt, ui.RoleButton, "Unpin preview")
	releasedPrev, ok := tt.AccessByRole(ui.RoleText, "Preview line")
	if !ok {
		t.Fatal("missing preview text after unpin")
	}
	assertNear(t, "PinnedStage preview X on unpin", releasedPrev.Bounds.X, pinnedPrev.Bounds.X)
}

func TestOLEDBlackSurfaceDisciplineAndNarrowSubNavWrap(t *testing.T) {
	blackTheme := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}).Theme
	active := "models"
	pinned := true
	modified := true
	var scroll ui.ScrollState
	items := []settings.SubNavItem{
		{ID: "models", Label: "Models & defaults", Badge: "3", Modified: true},
		{ID: "appearance", Label: "Appearance preview"},
		{ID: "account", Label: "Account & quota"},
		{ID: "cli", Label: "CLI integration"},
	}

	tt := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(blackTheme)
		ui.Column(c).Fill().Background(blackTheme.Background).Padding(12).Children(func() {
			settings.Page(c, settings.PageOptions{MaxWidth: 360, Gap: 16}, func() {
				settings.PageHeader(c.Key("head"), settings.PageHeaderOptions{
					Title:   "Runtime",
					Context: "Default · Connected",
				})
				settings.SubNavLayout(c.Key("subnav"), &active, items, settings.SubNavOptions{
					Label:       "Runtime topics",
					Orientation: settings.SubNavHorizontal,
				}, func(id string) {
					settings.PinnedStage(c.Key("stage"), &pinned, settings.PinnedStageOptions{
						Title:          "Live preview",
						Status:         id,
						Scroll:         &scroll,
						ViewportHeight: 360,
					}, func() {
						ui.Text(c, "Stage "+id).FontSize(13)
					}, func() {
						settings.Section(c.Key("sec"), settings.SectionOptions{
							Title:         "Sampling",
							ModifiedCount: 1,
							OnReset:       func() { modified = false },
						}, func(s *settings.Scope) {
							s.StackedRow(c.Key("temp"), settings.StackedRowOptions{
								Title:    "Temperature",
								Value:    "0.30",
								Modified: modified,
								OnReset:  func() { modified = false },
							}, func() {
								ui.Box(c).FillWidth().Height(20)
							})
						})
					})
				})
			})
		})
	}, 384, 680, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")

	// Wrapped narrow tabs must stay within container bounds and allow clicking a row-2 tab.
	for _, it := range items {
		tab, ok := tt.AccessByRole(ui.RoleTab, it.Label)
		if !ok {
			t.Fatalf("missing wrapped tab %q", it.Label)
		}
		if tab.Bounds.X+tab.Bounds.W > 384.5 {
			t.Fatalf("tab %q overflowed narrow viewport: %+v", it.Label, tab.Bounds)
		}
	}
	cliTab, _ := tt.AccessByRole(ui.RoleTab, "CLI integration")
	modelsTab, _ := tt.AccessByRole(ui.RoleTab, "Models & defaults")
	if cliTab.Bounds.Y <= modelsTab.Bounds.Y {
		t.Fatalf("expected 4 tabs at 360 DIP to wrap onto multiple lines: models=%+v cli=%+v", modelsTab.Bounds, cliTab.Bounds)
	}
	clickNode(t, tt, ui.RoleTab, "CLI integration")
	if active != "cli" || !tt.HasText("Stage cli") {
		t.Fatalf("clicking wrapped row-2 tab failed: active=%q texts=%v", active, tt.Texts())
	}

	// OLED black section canvas stays pure #000000 (no gray card fill).
	sec, ok := tt.AccessByRole(ui.RoleGroup, "Sampling")
	if !ok {
		t.Fatal("missing Sampling section in OLED black render")
	}
	img := tt.Image()
	px := img.RGBAAt(int(sec.Bounds.X+sec.Bounds.W-10), int(sec.Bounds.Y+sec.Bounds.H-10))
	if px.R != 0 || px.G != 0 || px.B != 0 {
		t.Fatalf("expected pure #000000 interior inside OLED black Section card, got rgb(%d,%d,%d)", px.R, px.G, px.B)
	}

	// Scrolled PinnedStage keeps preview fixed and stays crisp under scroll.
	scroll.Y = 36
	tt.Frame()
	if !tt.HasText("Stage cli") {
		t.Fatal("pinned stage preview missing while scrolled")
	}
}

func TestBoundedSubNavContextSlotNestedAndSemanticTones(t *testing.T) {
	blackTheme := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}).Theme
	active := "models"
	profile := "Default"
	open := true
	subFlag := true
	var scroll ui.ScrollState
	items := []settings.SubNavItem{
		{ID: "models", Label: "Models", Icon: icons.Sparkles()},
		{ID: "danger", Label: "Danger", Icon: icons.ShieldAlert()},
	}

	tt := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(blackTheme)
		ui.Column(c).Fill().Background(blackTheme.Background).Padding(12).Children(func() {
			settings.Page(c, settings.PageOptions{MaxWidth: 820, Gap: 16}, func() {
				settings.PageHeader(c.Key("head"), settings.PageHeaderOptions{
					Title: "Runtime",
					ContextSlot: func() {
						ui.Button(c.Key("ctx-btn"), "Profile: "+profile).OnClick(func() {
							profile = "Isolated"
						})
					},
				})
				settings.SubNavLayout(c.Key("subnav"), &active, items, settings.SubNavOptions{
					Label:          "Bounded sections",
					Orientation:    settings.SubNavVertical,
					ViewportHeight: 320,
					Scroll:         &scroll,
				}, func(id string) {
					if id == "danger" {
						settings.Section(c.Key("danger-sec"), settings.SectionOptions{
							Title:       "Danger zone",
							Description: "Irreversible operations.",
							Tone:        settings.ToneDanger,
						}, func(s *settings.Scope) {
							s.Row(c.Key("purge"), settings.RowOptions{
								Title:      "Clear index",
								Badge:      "Irreversible",
								BadgeTone:  settings.ToneDanger,
								Notice:     "Search pauses while rebuilding.",
								NoticeTone: settings.ToneWarning,
							}, func() {
								ui.Button(c.Key("purge-btn"), "Purge")
							})
						})
						return
					}
					settings.Section(c.Key("models-sec"), settings.SectionOptions{
						Title: "Models",
					}, func(s *settings.Scope) {
						s.DisclosureRow(c.Key("adv"), &open, settings.DisclosureRowOptions{
							Title:        "Gateway rules",
							Summary:      "Custom",
							Modified:     subFlag,
							ReduceMotion: true,
						}, func() {
							settings.Nested(c.Key("nested-rules"), func(sub *settings.Scope) {
								sub.Row(c.Key("sub-row"), settings.RowOptions{
									Title:      "Enable custom gateway",
									Badge:      "Workspace",
									BadgeTone:  settings.ToneAccent,
									Notice:     "Endpoint must start with https://",
									NoticeTone: settings.ToneDanger,
									Modified:   subFlag,
									OnReset:    func() { subFlag = false },
								}, func() {
									toggle.Switch(c.Key("sub-sw"), &subFlag, toggle.SwitchOptions{Label: "Enable custom gateway"})
								})
							})
						})
						for i := 0; i < 6; i++ {
							s.Row(c.Key(i), settings.RowOptions{
								Title:       "Model option",
								Description: "Scrollable body content to verify sticky rail.",
							}, func() {
								ui.Box(c).Size(24, 16)
							})
						}
					})
				})
			})
		})
	}, 860, 620, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")

	// ContextSlot renders an interactive button right beside Title.
	clickNode(t, tt, ui.RoleButton, "Profile: Default")
	if profile != "Isolated" || !tt.HasText("Profile: Isolated") {
		t.Fatalf("PageHeader ContextSlot button did not trigger: profile=%q texts=%v", profile, tt.Texts())
	}

	// Nested row inside DisclosureRow renders badge, danger notice, and independent inline reset.
	if !tt.HasText("Workspace") || !tt.HasText("Endpoint must start with https://") {
		t.Fatalf("missing nested badge or notice: %v", tt.Texts())
	}
	clickNode(t, tt, ui.RoleButton, "Enable custom gateway · Reset to default")
	if subFlag {
		t.Fatal("nested row inline reset did not reset subFlag")
	}

	// Bounded vertical SubNav keeps rail pinned at identical Y while panel scrolls.
	modelsTabBefore, ok := tt.AccessByRole(ui.RoleTab, "Models")
	if !ok {
		t.Fatal("missing Models tab")
	}
	scroll.Y = 140
	tt.Frame()
	modelsTabAfter, ok := tt.AccessByRole(ui.RoleTab, "Models")
	if !ok {
		t.Fatal("missing Models tab after scroll")
	}
	assertNear(t, "Bounded vertical SubNav tab Y while panel scrolled", modelsTabAfter.Bounds.Y, modelsTabBefore.Bounds.Y)

	// Switching to Danger tab renders ToneDanger section with pure #000000 interior in OLED black.
	clickNode(t, tt, ui.RoleTab, "Danger")
	if active != "danger" || !tt.HasText("Danger zone") || !tt.HasText("Search pauses while rebuilding.") {
		t.Fatalf("failed to switch to Danger tab: active=%q texts=%v", active, tt.Texts())
	}
	sec, ok := tt.AccessByRole(ui.RoleGroup, "Danger zone")
	if !ok {
		t.Fatal("missing Danger zone section")
	}
	img := tt.Image()
	px := img.RGBAAt(int(sec.Bounds.X+sec.Bounds.W-10), int(sec.Bounds.Y+sec.Bounds.H-10))
	if px.R != 0 || px.G != 0 || px.B != 0 {
		t.Fatalf("expected pure #000000 interior inside OLED black ToneDanger section, got rgb(%d,%d,%d)", px.R, px.G, px.B)
	}
}

func TestDisclosureLeadingIdentity(t *testing.T) {
	var icon ui.Handle
	width := float32(18)
	open := false
	resets := 0
	tt := ui.NewTester(func(c *ui.Context) {
		settings.DisclosureRow(c, &open, settings.DisclosureRowOptions{
			Title: "Options", Modified: true, ResetLabel: "Reset",
			OnReset: func() { resets++ },
			Leading: func() { ui.Box(c).Size(width, 18).Bind(&icon) },
		}, nil)
	}, 320, 240)
	before, ok := tt.AccessByRole(ui.RoleButton, "Options · Reset")
	if !ok {
		t.Fatal("missing inline reset")
	}
	width += 16
	tt.Frame()
	after, _ := tt.AccessByRole(ui.RoleButton, "Options · Reset")
	assertNear(t, "reset offset after leading slot resize", after.Bounds.X-before.Bounds.X, 16)
	clickNode(t, tt, ui.RoleButton, "Options · Reset")
	if open || resets != 1 {
		t.Fatalf("inline reset: open=%v resets=%d", open, resets)
	}
}

func TestNestedDisclosureRetainsEditorUndo(t *testing.T) {
	var draft, profile string
	open := true
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			settings.PageHeader(c.Key("header"), settings.PageHeaderOptions{
				Context: profile,
				ContextSlot: func() {
					ui.Button(c.Key("control"), "Switch profile").OnClick(func() { profile = "Private" })
				},
			})
			settings.DisclosureRow(c.Key("options"), &open, settings.DisclosureRowOptions{Title: "Options"}, func() {
				settings.Nested(c.Key("options"), func(s *settings.Scope) {
					s.Block(c.Key("editor"), settings.BlockOptions{}, func() {
						ui.TextArea(c.Key("control"), &draft).Label("Notes").Height(64)
					})
				})
			})
		})
	}, 480, 400)
	clickNode(t, tt, ui.RoleTextField, "Notes")
	tt.Type("Draft")
	if draft != "Draft" {
		t.Fatalf("typing produced %q", draft)
	}
	clickNode(t, tt, ui.RoleDisclosure, "Options")
	if _, ok := tt.AccessByRole(ui.RoleTextField, "Notes"); ok {
		t.Fatal("closing editor is accessible")
	}
	tt.Advance(time.Second)
	clickNode(t, tt, ui.RoleButton, "Switch profile")
	if profile != "Private" || tt.FramePending() {
		t.Fatal("profile switch or closed disclosure failed to settle")
	}
	clickNode(t, tt, ui.RoleDisclosure, "Options")
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("open disclosure failed to settle")
	}
	clickNode(t, tt, ui.RoleTextField, "Notes")
	tt.Key(ui.Ctrl, ui.KeyZ)
	if draft != "" {
		t.Fatalf("reopened editor lost undo history: %q", draft)
	}
}

func TestPinnedStageShortensWithoutAnotherInput(t *testing.T) {
	pinned := true
	var changes []bool
	height := float32(480)
	tt := ui.NewTesterWith(func(c *ui.Context) {
		ui.Column(c).Width(320).Height(height).Children(func() {
			settings.PinnedStage(c, &pinned, settings.PinnedStageOptions{
				FillHeight:  true,
				OnPinChange: func(next bool) { changes = append(changes, next) },
			}, func() {
				ui.Box(c).Height(126)
			}, func() {
				ui.Box(c).Height(600)
			})
		})
	}, 400, 600, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Key(0, ui.KeyTab)
	height = 230
	tt.Frame()
	short, ok := tt.AccessByRole(ui.RoleButton, "Preview scrolls in this window. Turn off automatic pinning")
	if !ok || !short.Focused || short.Checked || !pinned || len(changes) != 0 {
		t.Fatalf("auto-flow on resize: toggle=%+v preference=%v changes=%v", short, pinned, changes)
	}
	tt.Key(0, ui.KeyEnter)
	if pinned || !slices.Equal(changes, []bool{false}) {
		t.Fatalf("cancel auto-pin: preference=%v changes=%v", pinned, changes)
	}
}

func TestDisabledSettingsIncludeRawSectionContentAndLeadingSlots(t *testing.T) {
	hits := 0
	tt := ui.NewTester(func(c *ui.Context) {
		leading := func(name string) func() {
			// A decorative slot can still contain a native control. It must stay inert.
			return func() { ui.Button(c, name).OnClick(func() { hits++ }) }
		}
		settings.Row(c.Key("row"), settings.RowOptions{Title: "Row", Disabled: true, Leading: leading("Row icon")}, nil)
		settings.StackedRow(c.Key("stacked"), settings.StackedRowOptions{Title: "Stacked", Disabled: true, Leading: leading("Stacked icon")}, nil)
		settings.Section(c.Key("section"), settings.SectionOptions{Title: "Section", Disabled: true}, func(*settings.Scope) {
			ui.Button(c, "Direct section action").OnClick(func() { hits++ })
		})
		ui.Button(c, "After settings")
	}, 460, 340)
	for _, name := range []string{"Row icon", "Stacked icon", "Direct section action"} {
		bounds, ok := tt.Find(name)
		if !ok {
			t.Fatalf("missing %q", name)
		}
		tt.ClickAt(bounds.X+bounds.W/2, bounds.Y+bounds.H/2)
	}
	if hits != 0 {
		t.Errorf("disabled slots ran %d click actions", hits)
	}
	action, ok := tt.AccessByRole(ui.RoleButton, "Direct section action")
	if !ok || !action.Disabled {
		t.Fatalf("section action did not expose disabled state: %+v", action)
	}
}

func TestNarrowSettingRowsConstrainMetadataAndControls(t *testing.T) {
	width := float32(420)
	const title = "A long workspace configuration title"
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(width).Children(func() {
			settings.Row(c.Key("row"), settings.RowOptions{Title: title}, func() {
				ui.Button(c.Key("first"), "First").Size(74, 26)
				ui.Button(c.Key("second"), "Second").Size(74, 26)
			})
			settings.StackedRow(c.Key("stacked"), settings.StackedRowOptions{
				Title:          "Stacked workspace configuration",
				HeaderTrailing: func() { ui.Button(c, "Details").Size(74, 26) },
			}, nil)
		})
	}, 460, 440)

	name, _ := tt.Find(title)
	first, _ := tt.Find("First")
	if first.Y > name.Y+10 {
		t.Errorf("long metadata wrapped controls despite room for the preferred label width: title=%+v first=%+v", name, first)
	}

	width = 144
	tt.Frame()
	for _, label := range []string{title, "First", "Second", "Stacked workspace configuration", "Details"} {
		r, ok := tt.Find(label)
		if !ok || r.W <= 0 || r.X < 17.5 || r.X+r.W > width-17.5 {
			t.Errorf("%q overflowed the narrow row padding: %+v", label, r)
		}
	}
}

func TestNarrowHeadersConstrainContextAndStageTitle(t *testing.T) {
	for _, tc := range []struct{ name, text string }{
		{"English", strings.Repeat("Long workspace configuration ", 5)},
		{"CJK", strings.Repeat("工作区账户和偏好设置", 9)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const width = 210
			pinned := true
			actions := 0
			tt := ui.NewTesterWith(func(c *ui.Context) {
				ui.Column(c).Width(width).Gap(12).Children(func() {
					settings.PageHeader(c.Key("page"), settings.PageHeaderOptions{
						Title: "Settings", Context: tc.text + " · Account",
						Actions: func() { ui.Button(c, "Reset").OnClick(func() { actions++ }) },
					})
					settings.PinnedStage(c.Key("stage"), &pinned, settings.PinnedStageOptions{
						Title: tc.text + " · Preview", Status: "Ready", ViewportHeight: 360,
						PinLabel: "Pin preview", UnpinLabel: "Unpin preview",
						HeaderExtra: func() { ui.Button(c, "Details").OnClick(func() { actions++ }) },
					}, func() { ui.Box(c).Height(24) }, nil)
				})
			}, 420, 510, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

			for _, label := range []string{tc.text + " · Account", tc.text + " · Preview", "Ready", "Reset", "Details", "Unpin preview"} {
				r, ok := tt.Find(label)
				if !ok || r.W <= 0 || r.X < 0 || r.X+r.W > width {
					t.Errorf("%q exceeded the header width: %+v", label, r)
				}
			}
			for _, label := range []string{"Reset", "Details", "Unpin preview"} {
				clickNode(t, tt, ui.RoleButton, label)
			}
			if actions != 2 || pinned {
				t.Fatalf("header actions are unreachable: actions = %d, pinned = %t", actions, pinned)
			}
		})
	}
}

func TestNestedDisclosureUsesNestedRowInsets(t *testing.T) {
	tt := ui.NewTesterWith(func(c *ui.Context) {
		settings.Nested(c, func(s *settings.Scope) {
			s.Row(c.Key("row"), settings.RowOptions{
				Title: "Nested row", Leading: func() { ui.Box(c).Size(12, 12).Label("Row marker") },
			}, nil)
			s.DisclosureRow(c.Key("disclosure"), nil, settings.DisclosureRowOptions{
				Title: "Nested disclosure", Modified: true, ReduceMotion: true,
				Leading: func() { ui.Box(c).Size(12, 12).Label("Disclosure marker") },
			}, nil)
		})
	}, 420, 220, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	row, rowOK := tt.Find("Row marker")
	disclosure, disclosureOK := tt.Find("Disclosure marker")
	if !rowOK || !disclosureOK || disclosure.X != row.X {
		t.Fatalf("nested disclosure did not align with its peers: row=%+v disclosure=%+v", row, disclosure)
	}
}

func TestPinnedStageNilPreviewIgnoresViewportHeight(t *testing.T) {
	pinned := true
	var scroll ui.ScrollState
	var stageHandle ui.Handle
	tt := ui.NewTesterWith(func(c *ui.Context) {
		ui.Column(c).FillWidth().Padding(12).Children(func() {
			settings.PinnedStage(c.Key("stage"), &pinned, settings.PinnedStageOptions{
				Title:          "Live preview",
				Scroll:         &scroll,
				ViewportHeight: 300,
			}, nil, func() {
				ui.Box(c).FillWidth().Height(520).Label("Tall body")
			}).Bind(&stageHandle)
		})
	}, 640, 800, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	if _, ok := tt.AccessByRole(ui.RoleButton, "Unpin preview"); ok {
		t.Fatal("nil-preview PinnedStage must not show pin toggle")
	}
	body, ok := tt.Find("Tall body")
	if !ok || body.H < 500 {
		t.Fatalf("nil-preview PinnedStage did not render body at natural height: %+v", body)
	}
	tt.Wheel(body.X+20, body.Y+20, 0, 120)
	if scroll.Y != 0 {
		t.Fatalf("nil-preview PinnedStage unexpectedly created an internal scroll region: scroll.Y=%g", scroll.Y)
	}
}
