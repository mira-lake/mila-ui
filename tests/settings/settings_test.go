package settings_test

import (
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

func clickNode(t *testing.T, h *testkit.Harness, role ui.AccessRole, name string) {
	t.Helper()
	node, ok := h.AccessByRole(role, name)
	if !ok {
		t.Fatalf("missing %v %q in tree; texts=%v", role, name, h.Texts())
	}
	h.ClickAt(ui.Point{X: node.Bounds.X + node.Bounds.W/2, Y: node.Bounds.Y + node.Bounds.H/2})
	h.Frame()
}

func assertNear(t *testing.T, label string, got, want float32) {
	t.Helper()
	if math.Abs(float64(got-want)) > 0.5 {
		t.Fatalf("%s shifted: got %.2f, want %.2f (delta %.2f)", label, got, want, got-want)
	}
}

func TestSectionRowsInlineResetAndGroupReset(t *testing.T) {
	enabled := ui.NewSignal(true)
	intensity := ui.NewSignal(60.0)
	advancedOpen := ui.NewSignal(false)
	surface := ui.NewSignal(settings.SurfaceGrouped)
	resetRowCount := 0
	resetGroupCount := 0

	h := testkit.New(t, func() {
		modCount := ui.NewMemo(func() int {
			n := 0
			if !enabled.Get() {
				n++
			}
			if intensity.Get() != 60 {
				n++
			}
			return n
		})
		settings.Page(settings.PageOptions{}, func() {
			settings.PageHeader(settings.PageHeaderOptions{
				Title:       prop.Str("Preferences"),
				Context:     prop.Str("Workspace · Default"),
				Description: prop.Str("Adjust workspace behavior."),
				Divider:     true,
			})
			ui.DynamicOn(surface.Get, func(surf settings.SectionSurface) {
				settings.Section(settings.SectionOptions{
					Title:         prop.Str("General"),
					Description:   prop.Str("Core interaction options."),
					Surface:       surf,
					ModifiedCount: modCount.Get,
					OnReset: func() {
						resetGroupCount++
						enabled.Set(true)
						intensity.Set(60)
					},
				}, func(sc *settings.Scope) {
					sc.Row(settings.RowOptions{
						Title:       prop.Str("Auto save"),
						Description: prop.Str("Save modified settings automatically."),
						Modified:    func() bool { return !enabled.Get() },
						OnReset: func() {
							resetRowCount++
							enabled.Set(true)
						},
					}, func() {
						toggle.Switch(enabled, toggle.SwitchOptions{Label: prop.Str("Auto save")})
					})
					sc.StackedRow(settings.StackedRowOptions{
						Title:    prop.Str("Tint strength"),
						Value:    prop.Str("60%"),
						Modified: func() bool { return intensity.Get() != 60 },
						OnReset:  func() { intensity.Set(60) },
					}, func() {
						slider.ElasticSlider(intensity, 20, 100, slider.ElasticSliderOptions{
							Label: prop.Str("Tint strength"),
							Step:  5,
							Slim:  true,
						})
					})
					sc.DisclosureRow(advancedOpen, settings.DisclosureRowOptions{
						Title:       prop.Str("Advanced overrides"),
						Description: prop.Str("Per-rule toggles."),
						Summary:     prop.Str("2 active"),
						Modified:    func() bool { return !enabled.Get() },
						OnReset:     func() { enabled.Set(true) },
					}, func() {
						ui.Text("Hidden override details").Style(s.FontSize(12))
					})
					sc.Block(settings.BlockOptions{}, func() {
						ui.Text("Custom block content").Style(s.FontSize(12))
					})
				})
			})
		})
	}, testkit.WithSize(800, 760), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(2)

	// Untouched defaults: no inline reset button and no section reset button.
	if _, ok := h.AccessByRole(ui.RoleButton, "Auto save · Reset to default"); ok {
		t.Fatal("untouched row must not expose an inline reset button")
	}
	if h.HasText("Reset (1)") {
		t.Fatal("untouched section must not expose group reset button")
	}

	// Folded disclosure keeps body inaccessible.
	if h.HasText("Hidden override details") {
		t.Fatal("folded disclosure row must hide details")
	}

	// Toggle switch -> inline reset & section reset (1) appear immediately.
	clickNode(t, h, ui.RoleSwitch, "Auto save")
	if enabled.Peek() {
		t.Fatal("switch did not toggle off")
	}
	if !h.HasText("Reset (1)") {
		t.Fatalf("expected section reset counter Reset (1), texts=%v", h.Texts())
	}

	// Clicking inline reset on disclosure row restores value without expanding disclosure,
	// and sits consistently beside the title on the left (not pushed to the far right).
	rowResetNode, ok := h.AccessByRole(ui.RoleButton, "Auto save · Reset to default")
	if !ok {
		t.Fatal("missing Auto save inline reset button")
	}
	discResetNode, ok := h.AccessByRole(ui.RoleButton, "Advanced overrides · Reset to default")
	if !ok {
		t.Fatal("missing Advanced overrides inline reset button")
	}
	discTriggerNode, ok := h.AccessByRole(ui.RoleDisclosure, "Advanced overrides")
	if !ok {
		t.Fatal("missing Advanced overrides disclosure trigger")
	}
	if discResetNode.Bounds.X > discTriggerNode.Bounds.X+discTriggerNode.Bounds.W*0.5 {
		t.Fatalf("disclosure inline reset should sit beside the title on the left, got reset=%+v trigger=%+v", discResetNode.Bounds, discTriggerNode.Bounds)
	}
	if math.Abs(float64(discResetNode.Bounds.H-rowResetNode.Bounds.H)) > 0.5 {
		t.Fatalf("disclosure inline reset height mismatch: disc=%.1f row=%.1f", discResetNode.Bounds.H, rowResetNode.Bounds.H)
	}
	clickNode(t, h, ui.RoleButton, "Advanced overrides · Reset to default")
	if !enabled.Peek() {
		t.Fatal("disclosure inline reset did not fire")
	}
	if advancedOpen.Peek() {
		t.Fatal("clicking disclosure inline reset must not expand the disclosure row")
	}

	// Expand disclosure via trigger.
	clickNode(t, h, ui.RoleDisclosure, "Advanced overrides")
	if !advancedOpen.Peek() || !h.HasText("Hidden override details") {
		t.Fatalf("expected disclosure body after clicking header, open=%v texts=%v", advancedOpen.Peek(), h.Texts())
	}

	// Modify both switch and slider, then test row reset and section reset.
	clickNode(t, h, ui.RoleSwitch, "Auto save")
	intensity.Set(100)
	h.Frame()
	if !h.HasText("Reset (2)") {
		t.Fatalf("expected Reset (2), texts=%v", h.Texts())
	}
	clickNode(t, h, ui.RoleButton, "Auto save · Reset to default")
	if resetRowCount != 1 || !enabled.Peek() || !h.HasText("Reset (1)") {
		t.Fatalf("inline row reset failed: count=%d enabled=%v texts=%v", resetRowCount, enabled.Peek(), h.Texts())
	}
	clickNode(t, h, ui.RoleButton, "Reset (1)")
	if resetGroupCount != 1 || intensity.Peek() != 60 {
		t.Fatalf("section reset failed: count=%d intensity=%v", resetGroupCount, intensity.Peek())
	}

	// Switch to flat surface and verify it still renders cleanly.
	surface.Set(settings.SurfaceFlat)
	h.SettleFrames(2)
	if !h.HasText("General") || !h.HasText("Custom block content") {
		t.Fatalf("flat surface missing content: %v", h.Texts())
	}
}

func TestSubNavOrientationsAndKeyboardNavigation(t *testing.T) {
	active := ui.NewSignal("model")
	orientation := ui.NewSignal(settings.SubNavHorizontal)
	changed := ""

	items := []settings.SubNavItem{
		{ID: "model", Label: "Models", Icon: icons.Sparkles()},
		{ID: "disabled", Label: "Locked", Disabled: true},
		{ID: "account", Label: "Account", Modified: true, Badge: "2"},
		{ID: "cli", Label: "CLI"},
	}

	render := func() {
		ui.DynamicOn(orientation.Get, func(orient settings.SubNavOrientation) {
			settings.SubNavLayout(active, items, settings.SubNavOptions{
				Label:       prop.Str("Provider sections"),
				Orientation: orient,
				OnChange:    func(id string) { changed = id },
			}, func(id string) {
				ui.Text("Panel:" + id).Style(s.FontSize(14))
			})
		})
	}

	h := testkit.New(t, render, testkit.WithSize(860, 400), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.SettleFrames(2)
	if !h.HasText("Panel:model") {
		t.Fatalf("expected initial panel model, texts=%v", h.Texts())
	}

	// Clicking a disabled tab does not switch selection.
	clickNode(t, h, ui.RoleTab, "Locked")
	if active.Peek() != "model" {
		t.Fatalf("disabled tab changed active to %q", active.Peek())
	}

	// Clicking Account switches panel and invokes OnChange.
	clickNode(t, h, ui.RoleTab, "Account")
	if active.Peek() != "account" || changed != "account" || !h.HasText("Panel:account") {
		t.Fatalf("tab click failed: active=%q changed=%q texts=%v", active.Peek(), changed, h.Texts())
	}

	// Vertical B-rail places tablist beside the content panel (panel X > rail right edge).
	orientation.Set(settings.SubNavVertical)
	h.SettleFrames(2)
	rail, ok := h.AccessByRole(ui.RoleTabList, "Provider sections")
	if !ok {
		t.Fatal("missing vertical tablist")
	}
	panel, ok := h.AccessByRole(ui.RoleRegion, "Account")
	if !ok {
		t.Fatal("missing tab panel")
	}
	if panel.Bounds.X <= rail.Bounds.X+rail.Bounds.W-1 {
		t.Fatalf("vertical subnav should place panel beside rail: rail=%+v panel=%+v", rail.Bounds, panel.Bounds)
	}

	// Auto mode switches to horizontal in narrow width (< 720 DIP).
	orientation.Set(settings.SubNavAuto)
	narrow := testkit.New(t, render, testkit.WithSize(520, 400), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	narrow.SettleFrames(2)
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
	pinned := ui.NewSignal(true)
	scroll := ui.NewScrollState()
	var toggles []bool

	h := testkit.New(t, func() {
		settings.PinnedStage(pinned, settings.PinnedStageOptions{
			Title:          prop.Str("Live preview"),
			Status:         prop.Str("Active"),
			Scroll:         scroll,
			ViewportHeight: 360,
			OnPinChange:    func(p bool) { toggles = append(toggles, p) },
		}, func() {
			ui.Text("Pinned preview content").Style(s.FontSize(13))
		}, func() {
			for range 16 {
				ui.Box().Style(s.Width(s.Fill), s.Height(36)).Children(func() {
					ui.Text("Setting row").Style(s.FontSize(13))
				})
			}
		})
	}, testkit.WithSize(640, 400), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(2)

	// Start pinned: clicking unpin toggles pinned -> false.
	clickNode(t, h, ui.RoleButton, "Unpin preview")
	if pinned.Peek() || len(toggles) != 1 || toggles[0] {
		t.Fatalf("unpin click failed: pinned=%v toggles=%v", pinned.Peek(), toggles)
	}

	// Re-pinning restores pinned state.
	clickNode(t, h, ui.RoleButton, "Pin preview to top")
	if !pinned.Peek() || len(toggles) != 2 || !toggles[1] {
		t.Fatalf("re-pin click failed: pinned=%v toggles=%v", pinned.Peek(), toggles)
	}

	// Chinese locale exposes localized pin tooltip/label.
	h.SetLocale("zh-Hans")
	h.SettleFrames(2)
	pinBtn, ok := h.AccessByRole(ui.RoleButton, "取消 Pin，随页面滚动")
	if !ok {
		t.Fatalf("missing zh-Hans unpin button; texts=%v", h.Texts())
	}
	if pinBtn.Bounds.H > 23 {
		t.Fatalf("pin toggle height regressed: got %.1f, want <= 23", pinBtn.Bounds.H)
	}
}

func TestPinnedStageReportsAutomaticScrolling(t *testing.T) {
	pinned := ui.NewSignal(true)
	scroll := ui.NewScrollState()
	height := ui.NewSignal[float32](360)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(func() s.Length { return s.Px(height.Get()) })).Children(func() {
			settings.PinnedStage(pinned, settings.PinnedStageOptions{
				Title:      prop.Str("Preview"),
				Scroll:     scroll,
				FillHeight: true,
			}, func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(250))
			}, func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(720))
			})
		})
	}, testkit.WithSize(360, 720), testkit.WithReduceMotion(true))
	h.SetLocale("zh-Hans")
	h.SettleFrames(3)

	label := "当前随页面滚动，点击取消自动 Pin"
	before, ok := h.AccessByRole(ui.RoleButton, label)
	if !ok || !h.HasText("随页滚动") || h.HasText("已 Pin") || !pinned.Peek() {
		t.Fatalf("short viewport should report scrolling and retain the pin preference: ok=%v texts=%v", ok, h.Texts())
	}
	scroll.ScrollTo(0, 40)
	h.SettleFrames(2)
	after, ok := h.AccessByRole(ui.RoleButton, label)
	if !ok || after.Bounds.Y >= before.Bounds.Y {
		t.Fatal("preview should move with the body at the short height")
	}
	height.Set(620)
	h.SettleFrames(3)
	if _, ok := h.AccessByRole(ui.RoleButton, "取消 Pin，随页面滚动"); !ok || !h.HasText("已 Pin") || !pinned.Peek() {
		t.Fatal("the existing pin preference should take effect at the taller height")
	}
	height.Set(360)
	h.SettleFrames(3)
	scroll.ScrollTo(0, 0)
	h.SettleFrames(2)
	clickNode(t, h, ui.RoleButton, label)
	if pinned.Peek() {
		t.Fatal("the scrolling indicator should let the user cancel automatic pinning")
	}
}

func TestZeroLayoutShiftOnModifyAndReset(t *testing.T) {
	enabled := ui.NewSignal(true)
	intensity := ui.NewSignal(60.0)
	activeTab := ui.NewSignal("models")

	h := testkit.New(t, func() {
		modCount := ui.NewMemo(func() int {
			n := 0
			if !enabled.Get() {
				n++
			}
			if intensity.Get() != 60 {
				n++
			}
			return n
		})
		items := ui.NewMemoFunc(func() []settings.SubNavItem {
			return []settings.SubNavItem{
				{ID: "models", Label: "Models", Modified: modCount.Get() > 0},
				{ID: "cli", Label: "CLI"},
			}
		}, nil)
		settings.Page(settings.PageOptions{MaxWidth: 780, Gap: 16}, func() {
			settings.PageHeader(settings.PageHeaderOptions{
				Title:       prop.Str("Preferences"),
				Context:     prop.Str("Auto-saved"),
				Description: prop.Str("Changes take effect immediately."),
			})
			settings.SubNavLayout(activeTab, items, settings.SubNavOptions{
				Label:       prop.Str("Subnav"),
				Orientation: settings.SubNavHorizontal,
			}, func(string) {
				settings.Section(settings.SectionOptions{
					Title:         prop.Str("General"),
					ModifiedCount: modCount.Get,
					OnReset: func() {
						enabled.Set(true)
						intensity.Set(60)
					},
				}, func(sc *settings.Scope) {
					sc.Row(settings.RowOptions{
						Title:       prop.Str("Auto save"),
						Description: prop.Str("Save modified settings automatically."),
						Modified:    func() bool { return !enabled.Get() },
						OnReset:     func() { enabled.Set(true) },
					}, func() {
						toggle.Switch(enabled, toggle.SwitchOptions{Label: prop.Str("Auto save")})
					})
					sc.StackedRow(settings.StackedRowOptions{
						Title:    prop.Str("Tint strength"),
						Value:    prop.Str("60%"),
						Modified: func() bool { return intensity.Get() != 60 },
						OnReset:  func() { intensity.Set(60) },
					}, func() {
						slider.ElasticSlider(intensity, 20, 100, slider.ElasticSliderOptions{
							Label: prop.Str("Tint strength"),
							Step:  5,
							Slim:  true,
						})
					})
				})
			})
		})
	}, testkit.WithSize(780, 680), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(2)

	getBounds := func(role ui.AccessRole, name string) ui.Rect {
		t.Helper()
		n, ok := h.AccessByRole(role, name)
		if !ok {
			t.Fatalf("missing %v %q", role, name)
		}
		return n.Bounds
	}

	baseGroup := getBounds(ui.RoleGroup, "General")
	baseSwitch := getBounds(ui.RoleSwitch, "Auto save")
	baseSlider := getBounds(ui.RoleSlider, "Tint strength")
	baseCLITab := getBounds(ui.RoleTab, "CLI")

	enabled.Set(false)
	intensity.Set(85)
	h.SettleFrames(2)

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

	inlineReset := getBounds(ui.RoleButton, "Auto save · Reset to default")
	if inlineReset.H > 21 {
		t.Fatalf("inline reset height regressed: got %.1f, want <= 21", inlineReset.H)
	}
	sectionReset := getBounds(ui.RoleButton, "Reset (2)")
	if sectionReset.H > 23 {
		t.Fatalf("section reset height regressed: got %.1f, want <= 23", sectionReset.H)
	}

	clickNode(t, h, ui.RoleButton, "Reset (2)")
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
	discOpen := ui.NewSignal(true)

	h := testkit.New(t, func() {
		settings.Section(settings.SectionOptions{
			Title:         prop.Str("Locked policy"),
			ModifiedCount: func() int { return 1 },
			OnReset:       func() { actionHits++ },
			Actions: func() {
				ui.Button("Extra").OnClick(func() { actionHits++ })
			},
		}, func(sc *settings.Scope) {
			sc.Row(settings.RowOptions{
				Title:    prop.Str("Row item"),
				Modified: prop.True,
				OnReset:  func() { rowHits++ },
			}, func() {
				ui.Button("Row action").OnClick(func() { rowHits++ })
			})
			sc.StackedRow(settings.StackedRowOptions{
				Title: prop.Str("Stacked item"),
			}, func() {
				ui.Button("Stacked action").OnClick(func() { stackedHits++ })
			})
			sc.DisclosureRow(discOpen, settings.DisclosureRowOptions{
				Title: prop.Str("Expanded item"),
			}, func() {
				ui.Button("Inner action").OnClick(func() { discHits++ })
			})
		}).Disabled(true)
	}, testkit.WithSize(720, 620), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(2)

	for _, name := range []string{"Extra", "Row action", "Stacked action", "Inner action"} {
		node, ok := h.AccessByRole(ui.RoleButton, name)
		if !ok {
			t.Fatalf("missing disabled button %q", name)
		}
		if !node.Disabled {
			t.Fatalf("button %q inside disabled Section must report Disabled=true", name)
		}
		h.ClickAt(ui.Point{X: node.Bounds.X + node.Bounds.W/2, Y: node.Bounds.Y + node.Bounds.H/2})
		h.Frame()
	}
	if rowHits != 0 || stackedHits != 0 || discHits != 0 || actionHits != 0 {
		t.Fatalf("disabled Section controls fired callbacks: row=%d stacked=%d disc=%d action=%d",
			rowHits, stackedHits, discHits, actionHits)
	}
}

func TestSubNavKeyboardNavigationRovingFocusAndNarrowCap(t *testing.T) {
	active := ui.NewSignal("models")
	orientation := ui.NewSignal(settings.SubNavHorizontal)
	var changes []string
	items := []settings.SubNavItem{
		{ID: "models", Label: "Models with an intentionally very long navigation label that must ellipsize inside narrow strips"},
		{ID: "locked", Label: "Locked", Disabled: true},
		{ID: "account", Label: "Account"},
		{ID: "cli", Label: "CLI"},
	}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(12)).Children(func() {
			ui.DynamicOn(orientation.Get, func(orient settings.SubNavOrientation) {
				settings.SubNavLayout(active, items, settings.SubNavOptions{
					Label:       prop.Str("Topics"),
					Orientation: orient,
					OnChange:    func(id string) { changes = append(changes, id) },
				}, func(id string) {
					ui.Button("Inside " + id)
				})
			})
		})
	}, testkit.WithSize(360, 400), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.SettleFrames(2)

	firstTab, ok := h.AccessByRole(ui.RoleTab, items[0].Label)
	if !ok {
		t.Fatal("missing long horizontal tab")
	}
	if firstTab.Bounds.W > 361 {
		t.Fatalf("long horizontal tab overflowed 360 DIP strip: width=%.1f", firstTab.Bounds.W)
	}

	h.ClickAt(ui.Point{X: firstTab.Bounds.X + 16, Y: firstTab.Bounds.Y + firstTab.Bounds.H/2})
	h.Frame()
	h.Key(0, ui.KeyRight)
	h.Frame()
	if active.Peek() != "account" {
		t.Fatalf("Right arrow did not skip disabled tab to account: active=%q changes=%v", active.Peek(), changes)
	}
	h.Key(0, ui.KeyEnd)
	h.Frame()
	if active.Peek() != "cli" {
		t.Fatalf("End key did not jump to cli: active=%q", active.Peek())
	}
	h.Key(0, ui.KeyHome)
	h.Frame()
	if active.Peek() != "models" {
		t.Fatalf("Home key did not return to models: active=%q", active.Peek())
	}
	h.Key(0, ui.KeyTab)
	h.Frame()
	insideBtn, ok := h.AccessByRole(ui.RoleButton, "Inside models")
	if !ok || !insideBtn.Focused {
		t.Fatalf("Tab should leave roving tablist directly to panel button: ok=%v focused=%v", ok, insideBtn.Focused)
	}

	orientation.Set(settings.SubNavVertical)
	h.SettleFrames(2)
	modelsTab, ok := h.AccessByRole(ui.RoleTab, items[0].Label)
	if !ok {
		t.Fatal("missing models tab in vertical rail")
	}
	h.ClickAt(ui.Point{X: modelsTab.Bounds.X + 16, Y: modelsTab.Bounds.Y + modelsTab.Bounds.H/2})
	h.Frame()
	h.Key(0, ui.KeyDown)
	h.Frame()
	if active.Peek() != "account" {
		t.Fatalf("Down arrow in vertical rail did not switch to account: active=%q", active.Peek())
	}
	h.Key(0, ui.KeyUp)
	h.Frame()
	if active.Peek() != "models" {
		t.Fatalf("Up arrow in vertical rail did not return to models: active=%q", active.Peek())
	}
}

func TestNarrowDisclosureZeroShiftTabOrderAndNilState(t *testing.T) {
	modified := ui.NewSignal(false)
	open := ui.NewSignal(false)

	h := testkit.New(t, func() {
		summary := ui.NewMemo(func() string {
			if modified.Get() {
				return "Customized with an unusually long caller summary string"
			}
			return "Default"
		})
		modCount := ui.NewMemo(func() int {
			if modified.Get() {
				return 1
			}
			return 0
		})
		settings.Page(settings.PageOptions{MaxWidth: 360}, func() {
			settings.Section(settings.SectionOptions{
				ModifiedCount: modCount.Get,
				OnReset:       func() { modified.Set(false) },
			}, func(sc *settings.Scope) {
				sc.DisclosureRow(open, settings.DisclosureRowOptions{
					Title:       prop.Str("Advanced workspace overrides"),
					Description: prop.Str("Optional per-workspace toggles for diagnostics and save formatting."),
					Summary:     summary.Get,
					Modified:    modified.Get,
					OnReset:     func() { modified.Set(false) },
				}, func() {
					ui.Text("Expanded content").Style(s.FontSize(12))
				})
				sc.DisclosureRow(nil, settings.DisclosureRowOptions{
					Title: prop.Str("Local disclosure"),
				}, func() {
					ui.Text("Local disclosure body").Style(s.FontSize(12))
				})
			})
		})
	}, testkit.WithSize(360, 520), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(2)

	baseAdv, ok := h.AccessByRole(ui.RoleDisclosure, "Advanced workspace overrides")
	if !ok {
		t.Fatal("missing Advanced workspace overrides disclosure")
	}
	baseLocal, ok := h.AccessByRole(ui.RoleDisclosure, "Local disclosure")
	if !ok {
		t.Fatal("missing Local disclosure")
	}

	modified.Set(true)
	h.SettleFrames(2)
	modAdv, _ := h.AccessByRole(ui.RoleDisclosure, "Advanced workspace overrides")
	modLocal, _ := h.AccessByRole(ui.RoleDisclosure, "Local disclosure")
	assertNear(t, "360-DIP disclosure Y on modify", modAdv.Bounds.Y, baseAdv.Bounds.Y)
	assertNear(t, "360-DIP disclosure H on modify", modAdv.Bounds.H, baseAdv.Bounds.H)
	assertNear(t, "360-DIP sibling row Y on modify", modLocal.Bounds.Y, baseLocal.Bounds.Y)

	// Tab order: disclosure trigger MUST come before its sibling inline Reset button.
	h.Key(0, ui.KeyTab) // Section Reset (1)
	h.Key(0, ui.KeyTab) // Disclosure trigger (first stop in row)
	h.Frame()
	advFocused, _ := h.AccessByRole(ui.RoleDisclosure, "Advanced workspace overrides")
	if !advFocused.Focused {
		t.Fatalf("expected disclosure trigger to receive Tab before inline Reset; adv=%+v", advFocused)
	}
	h.Key(0, ui.KeyTab) // Inline Reset button (second stop in row)
	h.Frame()
	resetFocused, ok := h.AccessByRole(ui.RoleButton, "Advanced workspace overrides · Reset to default")
	if !ok || !resetFocused.Focused {
		t.Fatalf("expected inline Reset button to receive Tab right after disclosure trigger; ok=%v reset=%+v", ok, resetFocused)
	}

	// Nil-expanded DisclosureRow retains its open state locally across frames.
	clickNode(t, h, ui.RoleDisclosure, "Local disclosure")
	if !h.HasText("Local disclosure body") {
		t.Fatalf("nil-expanded DisclosureRow did not retain open state; texts=%v", h.Texts())
	}
}

func TestPinnedStageUnboundedHidesToggleAndFocusPreserved(t *testing.T) {
	pinned := ui.NewSignal(true)
	unbounded := testkit.New(t, func() {
		settings.PinnedStage(pinned, settings.PinnedStageOptions{
			Title: prop.Str("Preview"),
		}, func() {
			ui.Text("Stage preview").Style(s.FontSize(12))
		}, func() {
			ui.Text("Stage body").Style(s.FontSize(12))
		})
	}, testkit.WithSize(600, 400), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	unbounded.SetLocale("en")
	unbounded.SettleFrames(2)
	if _, ok := unbounded.AccessByRole(ui.RoleButton, "Unpin preview"); ok {
		t.Fatal("unbounded PinnedStage must hide non-functional pin toggle")
	}

	scroll := ui.NewScrollState()
	bounded := testkit.New(t, func() {
		settings.PinnedStage(pinned, settings.PinnedStageOptions{
			Title:          prop.Str("Preview"),
			Scroll:         scroll,
			ViewportHeight: 380,
		}, func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(64)).Children(func() {
				ui.Text("Compact preview").Style(s.FontSize(12))
			})
		}, func() {
			for range 14 {
				ui.Box().Style(s.Width(s.Fill), s.Height(40)).Children(func() {
					ui.Text("Row").Style(s.FontSize(12))
				})
			}
		})
	}, testkit.WithSize(600, 420), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	bounded.SetLocale("en")
	bounded.SettleFrames(2)
	scroll.ScrollTo(0, 240)
	bounded.SettleFrames(2)

	clickNode(t, bounded, ui.RoleButton, "Unpin preview")
	bounded.SettleFrames(2)
	if pinned.Peek() {
		t.Fatal("expected unpin to set pinned=false")
	}
	if scroll.Y() != 0 {
		t.Fatalf("unpinning should anchor scroll.Y to 0 so toggle stays visible, got %.1f", scroll.Y())
	}
	pinBtn, ok := bounded.AccessByRole(ui.RoleButton, "Pin preview to top")
	if !ok || !pinBtn.Focused || pinBtn.Bounds.Y < 0 {
		t.Fatalf("pin toggle should keep focus and stay visible after unpin: ok=%v focused=%v bounds=%+v", ok, pinBtn.Focused, pinBtn.Bounds)
	}
}

func TestDisclosureDescriptionStartAlignedAndPinnedStageHorizontalAlignment(t *testing.T) {
	open := ui.NewSignal(false)
	pinned := ui.NewSignal(true)
	scroll := ui.NewScrollState()

	h := testkit.New(t, func() {
		settings.Page(settings.PageOptions{MaxWidth: 780}, func() {
			settings.PinnedStage(pinned, settings.PinnedStageOptions{
				Title:          prop.Str("Live preview"),
				Status:         prop.Str("Ready"),
				Scroll:         scroll,
				ViewportHeight: 420,
			}, func() {
				ui.Text("Preview line").Style(s.FontSize(13))
			}, func() {
				settings.Section(settings.SectionOptions{
					Title: prop.Str("Overrides"),
				}, func(sc *settings.Scope) {
					sc.DisclosureRow(open, settings.DisclosureRowOptions{
						Title:       prop.Str("Workspace override rules"),
						Description: prop.Str("Short aligned description."),
						Summary:     prop.Str("Default"),
					}, func() {
						ui.Text("Inner option").Style(s.FontSize(13))
					})
				})
			})
		})
	}, testkit.WithSize(780, 560), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(2)

	discNode, ok := h.AccessByRole(ui.RoleDisclosure, "Workspace override rules")
	if !ok {
		t.Fatalf("missing disclosure trigger; texts=%v", h.Texts())
	}
	img := h.Image()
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

	pinnedPrev, ok := h.AccessByRole(ui.RoleText, "Preview line")
	if !ok {
		t.Fatal("missing preview text while pinned")
	}
	clickNode(t, h, ui.RoleButton, "Unpin preview")
	h.SettleFrames(2)
	releasedPrev, ok := h.AccessByRole(ui.RoleText, "Preview line")
	if !ok {
		t.Fatal("missing preview text after unpin")
	}
	assertNear(t, "PinnedStage preview X on unpin", releasedPrev.Bounds.X, pinnedPrev.Bounds.X)
}

func TestOLEDBlackSurfaceDisciplineAndNarrowSubNavWrap(t *testing.T) {
	active := ui.NewSignal("models")
	pinned := ui.NewSignal(true)
	modified := ui.NewSignal(true)
	scroll := ui.NewScrollState()
	items := []settings.SubNavItem{
		{ID: "models", Label: "Models & defaults", Badge: "3", Modified: true},
		{ID: "appearance", Label: "Appearance preview"},
		{ID: "account", Label: "Account & quota"},
		{ID: "cli", Label: "CLI integration"},
	}

	h := testkit.New(t, func() {
		tok := theme.TokensOf()
		ui.Column().Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.Padding(12),
			s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
		).Children(func() {
			settings.Page(settings.PageOptions{MaxWidth: 360, Gap: 16}, func() {
				settings.PageHeader(settings.PageHeaderOptions{
					Title:   prop.Str("Runtime"),
					Context: prop.Str("Default · Connected"),
				})
				settings.SubNavLayout(active, items, settings.SubNavOptions{
					Label:       prop.Str("Runtime topics"),
					Orientation: settings.SubNavHorizontal,
				}, func(id string) {
					settings.PinnedStage(pinned, settings.PinnedStageOptions{
						Title:          prop.Str("Live preview"),
						Status:         prop.Str(id),
						Scroll:         scroll,
						ViewportHeight: 360,
					}, func() {
						ui.Text("Stage " + id).Style(s.FontSize(13))
					}, func() {
						settings.Section(settings.SectionOptions{
							Title:         prop.Str("Sampling"),
							ModifiedCount: func() int { return 1 },
							OnReset:       func() { modified.Set(false) },
						}, func(sc *settings.Scope) {
							sc.StackedRow(settings.StackedRowOptions{
								Title:    prop.Str("Temperature"),
								Value:    prop.Str("0.30"),
								Modified: modified.Get,
								OnReset:  func() { modified.Set(false) },
							}, func() {
								ui.Box().Style(s.Width(s.Fill), s.Height(20))
							})
						})
					})
				})
			})
		})
	}, testkit.WithSize(384, 680), testkit.WithMode(theme.AppearanceBlack), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(2)

	for _, it := range items {
		tab, ok := h.AccessByRole(ui.RoleTab, it.Label)
		if !ok {
			t.Fatalf("missing wrapped tab %q", it.Label)
		}
		if tab.Bounds.X+tab.Bounds.W > 384.5 {
			t.Fatalf("tab %q overflowed narrow viewport: %+v", it.Label, tab.Bounds)
		}
	}
	cliTab, _ := h.AccessByRole(ui.RoleTab, "CLI integration")
	modelsTab, _ := h.AccessByRole(ui.RoleTab, "Models & defaults")
	if cliTab.Bounds.Y <= modelsTab.Bounds.Y {
		t.Fatalf("expected 4 tabs at 360 DIP to wrap onto multiple lines: models=%+v cli=%+v", modelsTab.Bounds, cliTab.Bounds)
	}
	clickNode(t, h, ui.RoleTab, "CLI integration")
	if active.Peek() != "cli" || !h.HasText("Stage cli") {
		t.Fatalf("clicking wrapped row-2 tab failed: active=%q texts=%v", active.Peek(), h.Texts())
	}

	sec, ok := h.AccessByRole(ui.RoleGroup, "Sampling")
	if !ok {
		t.Fatal("missing Sampling section in OLED black render")
	}
	img := h.Image()
	px := img.RGBAAt(int(sec.Bounds.X+sec.Bounds.W-10), int(sec.Bounds.Y+sec.Bounds.H-10))
	if px.R != 0 || px.G != 0 || px.B != 0 {
		t.Fatalf("expected pure #000000 interior inside OLED black Section card, got rgb(%d,%d,%d)", px.R, px.G, px.B)
	}

	scroll.ScrollTo(0, 36)
	h.SettleFrames(2)
	if !h.HasText("Stage cli") {
		t.Fatal("pinned stage preview missing while scrolled")
	}
}

func TestBoundedSubNavContextSlotNestedAndSemanticTones(t *testing.T) {
	active := ui.NewSignal("models")
	profile := ui.NewSignal("Default")
	open := ui.NewSignal(true)
	subFlag := ui.NewSignal(true)
	scroll := ui.NewScrollState()
	items := []settings.SubNavItem{
		{ID: "models", Label: "Models", Icon: icons.Sparkles()},
		{ID: "danger", Label: "Danger", Icon: icons.ShieldAlert()},
	}

	h := testkit.New(t, func() {
		tok := theme.TokensOf()
		ui.Column().Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.Padding(12),
			s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
		).Children(func() {
			settings.Page(settings.PageOptions{MaxWidth: 820, Gap: 16}, func() {
				settings.PageHeader(settings.PageHeaderOptions{
					Title: prop.Str("Runtime"),
					ContextSlot: func() {
						ui.Button(func() string { return "Profile: " + profile.Get() }).OnClick(func() {
							profile.Set("Isolated")
						})
					},
				})
				settings.SubNavLayout(active, items, settings.SubNavOptions{
					Label:          prop.Str("Bounded sections"),
					Orientation:    settings.SubNavVertical,
					ViewportHeight: 320,
					Scroll:         scroll,
				}, func(id string) {
					if id == "danger" {
						settings.Section(settings.SectionOptions{
							Title:       prop.Str("Danger zone"),
							Description: prop.Str("Irreversible operations."),
							Tone:        func() settings.Tone { return settings.ToneDanger },
						}, func(sc *settings.Scope) {
							sc.Row(settings.RowOptions{
								Title:      prop.Str("Clear index"),
								Badge:      prop.Str("Irreversible"),
								BadgeTone:  func() settings.Tone { return settings.ToneDanger },
								Notice:     prop.Str("Search pauses while rebuilding."),
								NoticeTone: func() settings.Tone { return settings.ToneWarning },
							}, func() {
								ui.Button("Purge")
							})
						})
						return
					}
					settings.Section(settings.SectionOptions{
						Title: prop.Str("Models"),
					}, func(sc *settings.Scope) {
						sc.DisclosureRow(open, settings.DisclosureRowOptions{
							Title:    prop.Str("Gateway rules"),
							Summary:  prop.Str("Custom"),
							Modified: subFlag.Get,
						}, func() {
							settings.Nested(func(sub *settings.Scope) {
								sub.Row(settings.RowOptions{
									Title:      prop.Str("Enable custom gateway"),
									Badge:      prop.Str("Workspace"),
									BadgeTone:  func() settings.Tone { return settings.ToneAccent },
									Notice:     prop.Str("Endpoint must start with https://"),
									NoticeTone: func() settings.Tone { return settings.ToneDanger },
									Modified:   subFlag.Get,
									OnReset:    func() { subFlag.Set(false) },
								}, func() {
									toggle.Switch(subFlag, toggle.SwitchOptions{Label: prop.Str("Enable custom gateway")})
								})
							})
						})
						for range 6 {
							sc.Row(settings.RowOptions{
								Title:       prop.Str("Model option"),
								Description: prop.Str("Scrollable body content to verify sticky rail."),
							}, func() {
								ui.Box().Style(s.Width(24), s.Height(16))
							})
						}
					})
				})
			})
		})
	}, testkit.WithSize(860, 620), testkit.WithMode(theme.AppearanceBlack), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(2)

	clickNode(t, h, ui.RoleButton, "Profile: Default")
	if profile.Peek() != "Isolated" || !h.HasText("Profile: Isolated") {
		t.Fatalf("PageHeader ContextSlot button did not trigger: profile=%q texts=%v", profile.Peek(), h.Texts())
	}

	if !h.HasText("Workspace") || !h.HasText("Endpoint must start with https://") {
		t.Fatalf("missing nested badge or notice: %v", h.Texts())
	}
	clickNode(t, h, ui.RoleButton, "Enable custom gateway · Reset to default")
	if subFlag.Peek() {
		t.Fatal("nested row inline reset did not reset subFlag")
	}

	modelsTabBefore, ok := h.AccessByRole(ui.RoleTab, "Models")
	if !ok {
		t.Fatal("missing Models tab")
	}
	scroll.ScrollTo(0, 140)
	h.SettleFrames(2)
	modelsTabAfter, ok := h.AccessByRole(ui.RoleTab, "Models")
	if !ok {
		t.Fatal("missing Models tab after scroll")
	}
	assertNear(t, "Bounded vertical SubNav tab Y while panel scrolled", modelsTabAfter.Bounds.Y, modelsTabBefore.Bounds.Y)

	clickNode(t, h, ui.RoleTab, "Danger")
	if active.Peek() != "danger" || !h.HasText("Danger zone") || !h.HasText("Search pauses while rebuilding.") {
		t.Fatalf("failed to switch to Danger tab: active=%q texts=%v", active.Peek(), h.Texts())
	}
	sec, ok := h.AccessByRole(ui.RoleGroup, "Danger zone")
	if !ok {
		t.Fatal("missing Danger zone section")
	}
	img := h.Image()
	px := img.RGBAAt(int(sec.Bounds.X+sec.Bounds.W-10), int(sec.Bounds.Y+sec.Bounds.H-10))
	if px.R != 0 || px.G != 0 || px.B != 0 {
		t.Fatalf("expected pure #000000 interior inside OLED black ToneDanger section, got rgb(%d,%d,%d)", px.R, px.G, px.B)
	}
}

func TestDisclosureLeadingIdentity(t *testing.T) {
	width := ui.NewSignal[float32](18)
	open := ui.NewSignal(false)
	resets := 0
	h := testkit.New(t, func() {
		settings.DisclosureRow(open, settings.DisclosureRowOptions{
			Title: prop.Str("Options"), Modified: prop.True, ResetLabel: prop.Str("Reset"),
			OnReset: func() { resets++ },
			Leading: func() {
				ui.Box().Style(s.Width(func() s.Length { return s.Px(width.Get()) }), s.Height(18))
			},
		}, nil)
	}, testkit.WithSize(320, 240), testkit.WithReduceMotion(true))
	h.SettleFrames(2)
	before, ok := h.AccessByRole(ui.RoleButton, "Options · Reset")
	if !ok {
		t.Fatal("missing inline reset")
	}
	width.Set(34)
	h.SettleFrames(2)
	after, _ := h.AccessByRole(ui.RoleButton, "Options · Reset")
	assertNear(t, "reset offset after leading slot resize", after.Bounds.X-before.Bounds.X, 16)
	clickNode(t, h, ui.RoleButton, "Options · Reset")
	if open.Peek() || resets != 1 {
		t.Fatalf("inline reset: open=%v resets=%d", open.Peek(), resets)
	}
}

func TestNestedDisclosureRetainsEditorUndo(t *testing.T) {
	draft := ui.NewSignal("")
	profile := ui.NewSignal("")
	open := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			settings.PageHeader(settings.PageHeaderOptions{
				Context: profile.Get,
				ContextSlot: func() {
					ui.Button("Switch profile").OnClick(func() { profile.Set("Private") })
				},
			})
			settings.DisclosureRow(open, settings.DisclosureRowOptions{Title: prop.Str("Options")}, func() {
				settings.Nested(func(sc *settings.Scope) {
					sc.Block(settings.BlockOptions{}, func() {
						ui.TextArea(draft).Label("Notes").Style(s.Height(64))
					})
				})
			})
		})
	}, testkit.WithSize(480, 400))
	h.SettleFrames(2)

	clickNode(t, h, ui.RoleTextField, "Notes")
	h.Type("Draft")
	h.Frame()
	if draft.Peek() != "Draft" {
		t.Fatalf("typing produced %q", draft.Peek())
	}
	clickNode(t, h, ui.RoleDisclosure, "Options")
	if _, ok := h.AccessByRole(ui.RoleTextField, "Notes"); ok {
		t.Fatal("closing editor is accessible")
	}
	h.Advance(time.Second)
	clickNode(t, h, ui.RoleButton, "Switch profile")
	if profile.Peek() != "Private" || h.FrameRequested() || h.Animating() {
		t.Fatal("profile switch or closed disclosure failed to settle")
	}
	clickNode(t, h, ui.RoleDisclosure, "Options")
	h.Advance(time.Second)
	if h.FrameRequested() || h.Animating() {
		t.Fatal("open disclosure failed to settle")
	}
	clickNode(t, h, ui.RoleTextField, "Notes")
	h.Key(ui.Ctrl, ui.KeyZ)
	h.Frame()
	if draft.Peek() != "" {
		t.Fatalf("reopened editor lost undo history: %q", draft.Peek())
	}
}

func TestPinnedStageShortensWithoutAnotherInput(t *testing.T) {
	pinned := ui.NewSignal(true)
	var changes []bool
	height := ui.NewSignal[float32](480)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(320), s.Height(func() s.Length { return s.Px(height.Get()) })).Children(func() {
			settings.PinnedStage(pinned, settings.PinnedStageOptions{
				FillHeight:  true,
				OnPinChange: func(next bool) { changes = append(changes, next) },
			}, func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(126))
			}, func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(600))
			})
		})
	}, testkit.WithSize(400, 600), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(2)
	h.Key(0, ui.KeyTab)
	h.Frame()
	height.Set(230)
	h.SettleFrames(3)
	short, ok := h.AccessByRole(ui.RoleButton, "Preview scrolls in this window. Turn off automatic pinning")
	if !ok || !short.Focused || short.Checked || !pinned.Peek() || len(changes) != 0 {
		t.Fatalf("auto-flow on resize: toggle=%+v preference=%v changes=%v", short, pinned.Peek(), changes)
	}
	h.Key(0, ui.KeyEnter)
	h.Frame()
	if pinned.Peek() || !slices.Equal(changes, []bool{false}) {
		t.Fatalf("cancel auto-pin: preference=%v changes=%v", pinned.Peek(), changes)
	}
}

func TestDisabledSettingsIncludeRawSectionContentAndLeadingSlots(t *testing.T) {
	hits := 0
	h := testkit.New(t, func() {
		leading := func(name string) func() {
			return func() { ui.Button(name).OnClick(func() { hits++ }) }
		}
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			settings.Row(settings.RowOptions{Title: prop.Str("Row"), Leading: leading("Row icon")}, nil).Disabled(true)
			settings.StackedRow(settings.StackedRowOptions{Title: prop.Str("Stacked"), Leading: leading("Stacked icon")}, nil).Disabled(true)
			settings.Section(settings.SectionOptions{Title: prop.Str("Section")}, func(*settings.Scope) {
				ui.Button("Direct section action").OnClick(func() { hits++ })
			}).Disabled(true)
			ui.Button("After settings")
		})
	}, testkit.WithSize(460, 340), testkit.WithReduceMotion(true))
	h.SettleFrames(2)
	for _, name := range []string{"Row icon", "Stacked icon", "Direct section action"} {
		bounds, ok := h.Find(name)
		if !ok {
			t.Fatalf("missing %q", name)
		}
		h.ClickAt(ui.Point{X: bounds.X + bounds.W/2, Y: bounds.Y + bounds.H/2})
		h.Frame()
	}
	if hits != 0 {
		t.Errorf("disabled slots ran %d click actions", hits)
	}
	action, ok := h.AccessByRole(ui.RoleButton, "Direct section action")
	if !ok || !action.Disabled {
		t.Fatalf("section action did not expose disabled state: %+v", action)
	}
}

func TestNarrowSettingRowsConstrainMetadataAndControls(t *testing.T) {
	width := ui.NewSignal[float32](420)
	const title = "A long workspace configuration title"
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(func() s.Length { return s.Px(width.Get()) })).Children(func() {
			settings.Row(settings.RowOptions{Title: prop.Str(title)}, func() {
				ui.Button("First").Style(s.Width(74), s.Height(26))
				ui.Button("Second").Style(s.Width(74), s.Height(26))
			})
			settings.StackedRow(settings.StackedRowOptions{
				Title:          prop.Str("Stacked workspace configuration"),
				HeaderTrailing: func() { ui.Button("Details").Style(s.Width(74), s.Height(26)) },
			}, nil)
		})
	}, testkit.WithSize(460, 440), testkit.WithReduceMotion(true))
	h.SettleFrames(2)

	name, _ := h.Find(title)
	first, _ := h.Find("First")
	if first.Y > name.Y+10 {
		t.Errorf("long metadata wrapped controls despite room for the preferred label width: title=%+v first=%+v", name, first)
	}

	width.Set(144)
	h.SettleFrames(2)
	for _, label := range []string{title, "First", "Second", "Stacked workspace configuration", "Details"} {
		r, ok := h.Find(label)
		if !ok || r.W <= 0 || r.X < 17.5 || r.X+r.W > 144-17.5 {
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
			pinned := ui.NewSignal(true)
			actions := 0
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(width), s.Gap(12)).Children(func() {
					settings.PageHeader(settings.PageHeaderOptions{
						Title: prop.Str("Settings"), Context: prop.Str(tc.text + " · Account"),
						Actions: func() { ui.Button("Reset").OnClick(func() { actions++ }) },
					})
					settings.PinnedStage(pinned, settings.PinnedStageOptions{
						Title: prop.Str(tc.text + " · Preview"), Status: prop.Str("Ready"), ViewportHeight: 360,
						PinLabel: prop.Str("Pin preview"), UnpinLabel: prop.Str("Unpin preview"),
						HeaderExtra: func() { ui.Button("Details").OnClick(func() { actions++ }) },
					}, func() { ui.Box().Style(s.Height(24)) }, nil)
				})
			}, testkit.WithSize(420, 510), testkit.WithReduceMotion(true))
			h.SettleFrames(2)

			for _, label := range []string{tc.text + " · Account", tc.text + " · Preview", "Ready", "Reset", "Details", "Unpin preview"} {
				r, ok := h.Find(label)
				if !ok || r.W <= 0 || r.X < 0 || r.X+r.W > width {
					t.Errorf("%q exceeded the header width: %+v", label, r)
				}
			}
			for _, label := range []string{"Reset", "Details", "Unpin preview"} {
				clickNode(t, h, ui.RoleButton, label)
			}
			if actions != 2 || pinned.Peek() {
				t.Fatalf("header actions are unreachable: actions = %d, pinned = %t", actions, pinned.Peek())
			}
		})
	}
}

func TestNestedDisclosureUsesNestedRowInsets(t *testing.T) {
	h := testkit.New(t, func() {
		settings.Nested(func(sc *settings.Scope) {
			sc.Row(settings.RowOptions{
				Title:   prop.Str("Nested row"),
				Leading: func() { ui.Box().Label("Row marker").Style(s.Width(12), s.Height(12)) },
			}, nil)
			sc.DisclosureRow(nil, settings.DisclosureRowOptions{
				Title: prop.Str("Nested disclosure"), Modified: prop.True,
				Leading: func() { ui.Box().Label("Disclosure marker").Style(s.Width(12), s.Height(12)) },
			}, nil)
		})
	}, testkit.WithSize(420, 220), testkit.WithReduceMotion(true))
	h.SettleFrames(2)
	row, rowOK := h.Find("Row marker")
	disclosure, disclosureOK := h.Find("Disclosure marker")
	if !rowOK || !disclosureOK || disclosure.X != row.X {
		t.Fatalf("nested disclosure did not align with its peers: row=%+v disclosure=%+v", row, disclosure)
	}
}

func TestPinnedStageNilPreviewIgnoresViewportHeight(t *testing.T) {
	pinned := ui.NewSignal(true)
	scroll := ui.NewScrollState()
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(12)).Children(func() {
			settings.PinnedStage(pinned, settings.PinnedStageOptions{
				Title:          prop.Str("Live preview"),
				Scroll:         scroll,
				ViewportHeight: 300,
			}, nil, func() {
				ui.Box().Label("Tall body").Style(s.Width(s.Fill), s.Height(520))
			})
		})
	}, testkit.WithSize(640, 800), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(2)

	if _, ok := h.AccessByRole(ui.RoleButton, "Unpin preview"); ok {
		t.Fatal("nil-preview PinnedStage must not show pin toggle")
	}
	body, ok := h.Find("Tall body")
	if !ok || body.H < 500 {
		t.Fatalf("nil-preview PinnedStage did not render body at natural height: %+v", body)
	}
	h.Scroll(ui.Point{X: body.X + 20, Y: body.Y + 20}, 0, 120)
	h.Frame()
	if scroll.Y() != 0 {
		t.Fatalf("nil-preview PinnedStage unexpectedly created an internal scroll region: scroll.Y=%g", scroll.Y())
	}
}

func TestStageModeKeepsBodyAndExternalFocus(t *testing.T) {
	pin := ui.NewSignal(false)
	mounts := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Height(s.Fill)).Children(func() {
			ui.Button("Outside")
			settings.PinnedStage(pin, settings.PinnedStageOptions{FillHeight: true}, func() { ui.Box().Style(s.Height(80)) }, func() { mounts++; ui.Box().Style(s.Height(700)) })
		})
	}, testkit.WithSize(600, 270), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(3)
	clickNode(t, h, ui.RoleButton, "Pin preview to top")
	h.SettleFrames(3)
	h.MustFocus("Outside")
	h.Resize(600, 520)
	h.SettleFrames(4)
	if !h.MustAccessByRole(ui.RoleButton, "Outside").Focused || mounts != 1 {
		t.Fatalf("focus=%v mounts=%d", h.MustAccessByRole(ui.RoleButton, "Outside").Focused, mounts)
	}
}

func TestSettingsAbsentControls(t *testing.T) {
	var sec, stage, leaf, body ui.Element

	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			settings.PageHeader(settings.PageHeaderOptions{BackLabel: prop.Str("Back")})
			sec = settings.Section(settings.SectionOptions{OnReset: func() {}}, func(*settings.Scope) { leaf = ui.Text("Leaf") })
			stage = settings.PinnedStage(nil, settings.PinnedStageOptions{}, nil, func() { body = ui.Text("Body") })
		})
	}, testkit.WithSize(480, 400))
	if _, ok := h.AccessByRole(ui.RoleButton, "Back"); ok {
		t.Error("back button without action")
	}
	if body.LayoutBounds().Y != stage.LayoutBounds().Y {
		t.Error("empty preview")
	}
	if leaf.LayoutBounds().Y-sec.LayoutBounds().Y > 3 {
		t.Error("empty section header")
	}
}

func TestSectionRowGeometry(t *testing.T) {
	height := func(surface settings.SectionSurface, width float32) float32 {
		var row, control ui.Element
		h := testkit.New(t, func() {
			settings.Section(settings.SectionOptions{Surface: surface}, func(sc *settings.Scope) {
				row = sc.Row(settings.RowOptions{Title: prop.Str("Name"), MinLabelWidth: width}, func() { control = ui.Box().Style(s.Width(160), s.Height(30)) })
			})
		}, testkit.WithSize(320, 200))
		h.Frame()
		if surface == 255 && control.LayoutBounds().X-row.LayoutBounds().X != 12 {
			t.Errorf("invalid surface start=%g", control.LayoutBounds().X-row.LayoutBounds().X)
		}
		return row.LayoutBounds().H
	}
	want := height(settings.SurfaceFlat, 0)
	for _, w := range []float32{float32(math.NaN()), float32(math.Inf(1))} {
		if got := height(settings.SurfaceFlat, w); got != want {
			t.Errorf("width=%g height=%g want %g", w, got, want)
		}
	}
	if got := height(255, 0); got != want {
		t.Errorf("invalid surface height=%g want %g", got, want)
	}
}

func TestSectionRecreatedFirstRow(t *testing.T) {
	open := ui.NewSignal(true)
	var row ui.Element
	h := testkit.New(t, func() {
		settings.Section(settings.SectionOptions{}, func(sc *settings.Scope) {
			ui.Show(open, func() { row = sc.Row(settings.RowOptions{Title: prop.Str("Name")}, nil) })
		})
	}, testkit.WithSize(420, 220))
	h.Frame()
	before := row.LayoutBounds().H
	open.Set(false)
	h.Frame()
	open.Set(true)
	h.Frame()
	if row.LayoutBounds().H != before {
		t.Errorf("first row grew from %g to %g", before, row.LayoutBounds().H)
	}
}

func BenchmarkPlainSettingsRows(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		h := ui.NewTester(func() {
			settings.Section(settings.SectionOptions{}, func(sc *settings.Scope) {
				for range 10 {
					sc.Row(settings.RowOptions{Title: prop.Str("Name")}, nil)
					sc.StackedRow(settings.StackedRowOptions{Title: prop.Str("Name")}, nil)
				}
			})
		}, 520, 1000)
		h.Frame()
		h.Close()
	}
}

func TestDangerRowHoverRetainsTone(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		h := testkit.New(t, func() {
			settings.Section(settings.SectionOptions{Title: prop.Str("Danger"), Tone: func() settings.Tone { return settings.ToneDanger }}, func(sc *settings.Scope) {
				sc.Row(settings.RowOptions{Title: prop.Str("Erase")}, nil)
			})
		}, testkit.WithMode(mode), testkit.WithSize(420, 200))
		sec := h.MustAccessByRole(ui.RoleGroup, "Danger").Bounds
		p := ui.Point{X: sec.X + sec.W - 14, Y: sec.Y + sec.H - 15}
		h.MoveTo(p)
		h.Advance(time.Second)
		px := h.Image().RGBAAt(int(p.X), int(p.Y))
		if px.R <= px.G+5 {
			t.Fatalf("danger hover lost red tone in %v: %v", mode, px)
		}
	}
}

func TestGroupedRowHoverColors(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		tok := theme.Resolve(mode, false)
		for tone, roles := range map[settings.Tone]theme.Tone{settings.ToneNeutral: {}, settings.ToneAccent: tok.Status.Info, settings.ToneWarning: tok.Status.Warning, settings.ToneDanger: tok.Status.Danger} {
			var sample ui.Element
			h := testkit.New(t, func() {
				settings.Section(settings.SectionOptions{Title: prop.Str("Group"), Tone: func() settings.Tone { return tone }}, func(sc *settings.Scope) { sc.Row(settings.RowOptions{Title: prop.Str("Action")}, nil) })
				bg, hover := tok.Surface.Base, tok.Surface.Hover
				if tone != settings.ToneNeutral {
					bg, hover = theme.Composite(roles.Surface, bg), roles.SurfaceHover
				}
				sample = ui.Box().Style(s.Size(12), s.Background(bg)).Children(func() { ui.Box().Style(s.Size(12), s.Background(hover)) })
			}, testkit.WithMode(mode), testkit.WithSize(420, 200))
			sec := h.MustAccessByRole(ui.RoleGroup, "Group").Bounds
			p := ui.Point{X: sec.X + sec.W - 14, Y: sec.Y + sec.H - 15}
			h.MoveTo(p)
			h.Advance(time.Second)
			img := h.Image()
			q := sample.LayoutBounds().Center()
			if got, want := img.RGBAAt(int(p.X), int(p.Y)), img.RGBAAt(int(q.X), int(q.Y)); got != want {
				t.Errorf("mode=%v tone=%v hover=%v want %v", mode, tone, got, want)
			}
		}
	}
}

func TestExternalUnpinRevealsPreview(t *testing.T) {
	pinned := ui.NewSignal(true)
	scroll := ui.NewScrollState()
	h := testkit.New(t, func() {
		settings.PinnedStage(pinned, settings.PinnedStageOptions{Scroll: scroll, ViewportHeight: 360, OnPinChange: func(bool) { t.Error("external change echoed") }}, func() { ui.Text("Preview") }, func() { ui.Box().Style(s.Height(900)) })
	}, testkit.WithSize(640, 400), testkit.WithReduceMotion(true))
	h.SettleFrames(2)
	scroll.ScrollTo(0, 430)
	h.Frame()
	if scroll.Y() == 0 {
		t.Fatal("body did not scroll")
	}
	pinned.Set(false)
	h.SettleFrames(2)
	if scroll.Y() != 0 {
		t.Errorf("unpin scroll=%v", scroll.Y())
	}
}

func TestUnpinScrollOverride(t *testing.T) {
	pin := ui.NewSignal(true)
	scroll := ui.NewScrollState()
	calls := 0
	var seen float32
	var other ui.Element
	h := testkit.New(t, func() {
		other = ui.Button("Continue")
		settings.PinnedStage(
			pin,
			settings.PinnedStageOptions{
				ViewportHeight: 360,
				Scroll:         scroll,
				OnPinChange: func(on bool) {
					calls++
					if on || pin.Peek() {
						t.Error("wrong pin")
					}
					_, y, ok := scroll.Target()
					if !ok {
						y = scroll.Y()
					}
					seen = y
					other.Focus()
					scroll.ScrollTo(0, 120)
				},
			},
			func() { ui.Text("Preview") },
			func() { ui.Box().Style(s.Height(900)) },
		)
	}, testkit.WithSize(640, 500),
		testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(3)
	scroll.ScrollTo(0, 250)
	h.SettleFrames(2)
	if scroll.Y() != 250 {
		t.Fatalf("setup y=%v", scroll.Y())
	}
	h.MustClickRole(ui.RoleButton, "Unpin preview")
	h.SettleFrames(3)
	if !h.Focused("Continue") || calls != 1 ||
		seen != 0 || scroll.Y() != 120 {
		t.Fatalf("calls=%d seen=%v final=%v", calls, seen, scroll.Y())
	}
}

func TestUnpinAfterVeto(t *testing.T) {
	pin := ui.NewSignal(true)
	scroll := ui.NewScrollState()
	h := testkit.New(t, func() {
		settings.PinnedStage(pin, settings.PinnedStageOptions{Scroll: scroll, ViewportHeight: 360, OnPinChange: func(bool) {
			pin.Set(true)
			scroll.ScrollTo(0, 250)
		}}, func() { ui.Text("Preview") }, func() { ui.Box().Style(s.Height(900)) })
	}, testkit.WithSize(640, 500), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(3)
	scroll.ScrollTo(0, 250)
	h.SettleFrames(2)
	h.MustClickRole(ui.RoleButton, "Unpin preview")
	h.SettleFrames(3)
	if !pin.Peek() || scroll.Y() != 250 {
		t.Fatalf("after veto pinned=%v y=%v", pin.Peek(), scroll.Y())
	}
	pin.Set(false)
	h.SettleFrames(3)
	if scroll.Y() != 0 {
		t.Fatalf("external unpin left preview above viewport at y=%v", scroll.Y())
	}
}

func TestFocusRevealsRowNotice(t *testing.T) {
	var noticeRow ui.Element
	h := testkit.New(t, func() {
		ui.ScrollView().Style(s.Size(s.Fill)).Children(func() {
			ui.Column().Children(func() {
				ui.Button("Before")
				ui.Box().Style(s.Height(140))
				noticeRow = settings.Row(settings.RowOptions{Title: prop.Str("Index"), Description: prop.Str("Rebuild now"), Notice: prop.Str("This will clear the index")}, func() { ui.Button("Rebuild") })
				ui.Box().Style(s.Height(160))
			})
		})
	}, testkit.WithSize(600, 180), testkit.WithReduceMotion(true))
	h.MustFocus("Before")
	h.Key(0, ui.KeyTab)
	h.SettleFrames(4)
	r := noticeRow.Bounds()
	if !h.Focused("Rebuild") || r.Y+r.H > 181 {
		t.Fatalf("Rebuild focused=%t row=%v", h.Focused("Rebuild"), r)
	}
}

func TestNoticeFocusAfterPointer(t *testing.T) {
	for _, layout := range []string{"row", "stacked"} {
		t.Run(layout, func(t *testing.T) {
			var row ui.Element
			h := testkit.New(t, func() {
				ui.ScrollView().Style(s.Size(s.Fill)).Children(func() {
					ui.Column().Children(func() {
						ui.Button("Before")
						ui.Box().Style(s.Height(75))
						control := func() { ui.Button("Apply") }
						title, warning := prop.Str("Index"), prop.Str("This will clear the index")
						if layout == "row" {
							row = settings.Row(settings.RowOptions{Title: title, Description: prop.Str("Rebuild now"), Notice: warning}, control)
						} else {
							row = settings.StackedRow(settings.StackedRowOptions{Title: title, Notice: warning}, control)
						}
						ui.Box().Style(s.Height(160))
					})
				})
			}, testkit.WithSize(600, 180), testkit.WithReduceMotion(true))
			h.SettleFrames(3)
			before := row.Bounds()
			h.MustClick("Apply")
			h.SettleFrames(3)
			if !h.Focused("Apply") || row.Bounds() != before {
				t.Fatalf("pointer activation moved or missed button: %v -> %v", before, row.Bounds())
			}
			h.MustFocus("Before")
			label, ok := h.Find("Index")
			if !ok {
				t.Fatal("missing row title")
			}
			h.Press(label.Center(), 0)
			h.Release(ui.Point{X: 5, Y: 5})
			h.MustFocus("Before")
			h.Key(0, ui.KeyTab)
			h.SettleFrames(4)
			if r := row.Bounds(); !h.Focused("Apply") || r.Y+r.H > 181 {
				t.Fatalf("Tab did not reveal warning: focused=%t row=%v", h.Focused("Apply"), r)
			}
		})
	}
}
