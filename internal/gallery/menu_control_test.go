package gallery

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestControlMenu12RegistrationInteractionsAndIsolation(t *testing.T) {
	entry, ok := LookupCatalogCode("Menu-12")
	if !ok || entry.Index != 799 || entry.Legacy || entry.NavigationGroup != "操作与导航" || entry.NavigationModule != "菜单" {
		t.Fatalf("Menu-12 not discoverable: ok=%v entry=%+v", ok, entry)
	}
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Menu-12")
	tt := ui.NewTesterWith(s.View, 1280, 960, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

	// Open control menu via trigger button.
	trig, ok := tt.AccessByRole(ui.RoleMenuButton, controlMenuCopy("zh-Hans", "TriggerLabel"))
	if !ok {
		t.Fatal("missing Menu-12 trigger button")
	}
	tt.ClickAt(trig.Bounds.X+trig.Bounds.W/2, trig.Bounds.Y+trig.Bounds.H/2)
	tt.Frame()
	if !s.ControlMenus.Form.Open {
		t.Fatal("clicking Menu-12 trigger did not open menu")
	}

	// Regression: toggling an eye visibility item from clean defaults introduces
	// the group-header Reset button (and ShowAll can disappear when all are visible);
	// neither root rows nor the open submenu may jump vertically.
	visRowBefore, ok := tt.AccessByRole(ui.RoleMenuItem, controlMenuCopy("zh-Hans", "Visibility"))
	if !ok {
		t.Fatal("missing Visibility submenu trigger")
	}
	tt.Move(visRowBefore.Bounds.X+visRowBefore.Bounds.W/2, visRowBefore.Bounds.Y+visRowBefore.Bounds.H/2)
	tt.Advance(250 * time.Millisecond)
	updBefore, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, controlMenuCopy("zh-Hans", "PropUpdated"))
	if !ok {
		t.Fatal("missing Updated visibility item inside submenu")
	}
	tt.ClickAt(updBefore.Bounds.X+updBefore.Bounds.W/2, updBefore.Bounds.Y+updBefore.Bounds.H/2)
	tt.Frame()
	visRowAfter, okV := tt.AccessByRole(ui.RoleMenuItem, controlMenuCopy("zh-Hans", "Visibility"))
	updAfter, okU := tt.AccessByRole(ui.RoleMenuItemCheckBox, controlMenuCopy("zh-Hans", "PropUpdated"))
	if !okV || !okU {
		t.Fatalf("visibility menu closed or lost item after toggle: vis=%v upd=%v", okV, okU)
	}
	if dy := visRowAfter.Bounds.Y - visRowBefore.Bounds.Y; dy < -0.5 || dy > 0.5 {
		t.Fatalf("parent Visibility row jumped vertically when Reset appeared: before=%.1f after=%.1f", visRowBefore.Bounds.Y, visRowAfter.Bounds.Y)
	}
	if dy := updAfter.Bounds.Y - updBefore.Bounds.Y; dy < -0.5 || dy > 0.5 {
		t.Fatalf("visibility submenu jumped vertically when Reset appeared: before=%.1f after=%.1f", updBefore.Bounds.Y, updAfter.Bounds.Y)
	}
	showAll, okS := tt.AccessByRole(ui.RoleMenuItem, controlMenuCopy("zh-Hans", "ShowAll"))
	if !okS {
		t.Fatal("missing ShowAll header action inside visibility submenu")
	}
	tt.ClickAt(showAll.Bounds.X+showAll.Bounds.W/2, showAll.Bounds.Y+showAll.Bounds.H/2)
	tt.Frame()
	if !s.ControlMenus.Form.Open || !s.ControlMenus.Form.ShowUpdated || !s.ControlMenus.Form.ShowAgentKind || s.ControlMenus.Form.hiddenPropCount() != 0 {
		t.Fatalf("ShowAll did not keep menu open and restore all visibility flags: open=%v updated=%v kind=%v hidden=%d",
			s.ControlMenus.Form.Open, s.ControlMenus.Form.ShowUpdated, s.ControlMenus.Form.ShowAgentKind, s.ControlMenus.Form.hiddenPropCount())
	}
	if _, stillShown := tt.AccessByRole(ui.RoleMenuItem, controlMenuCopy("zh-Hans", "ShowAll")); stillShown {
		t.Fatal("ShowAll header action remained visible after all properties became visible")
	}
	updAll, okUA := tt.AccessByRole(ui.RoleMenuItemCheckBox, controlMenuCopy("zh-Hans", "PropUpdated"))
	if !okUA {
		t.Fatal("visibility submenu closed or lost Updated row after clicking ShowAll")
	}
	if dy := updAll.Bounds.Y - updBefore.Bounds.Y; dy < -0.5 || dy > 0.5 {
		t.Fatalf("visibility submenu jumped vertically when ShowAll disappeared: before=%.1f after=%.1f", updBefore.Bounds.Y, updAll.Bounds.Y)
	}
	// Restore clean defaults before remaining checks.
	s.ControlMenus.Form.reset()
	tt.Frame()

	// Inline switch toggles live list without closing the menu or affecting Module state.
	hideItem, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, controlMenuCopy("zh-Hans", "HideHibernated"))
	if !ok {
		t.Fatal("missing HideHibernated switch row")
	}
	tt.ClickAt(hideItem.Bounds.X+hideItem.Bounds.W/2, hideItem.Bounds.Y+hideItem.Bounds.H/2)
	tt.Frame()
	if !s.ControlMenus.Form.Open || !s.ControlMenus.Form.HideHibernated || s.ControlMenus.Module.initialized {
		t.Fatalf("HideHibernated switch failed or leaked: open=%v hide=%v mod=%v", s.ControlMenus.Form.Open, s.ControlMenus.Form.HideHibernated, s.ControlMenus.Module.initialized)
	}
	if got := len(s.ControlMenus.Form.filteredItems("zh-Hans")); got != 4 {
		t.Fatalf("filtered count after hiding hibernated = %d, want 4", got)
	}

	// Opening the Filter submenu auto-focuses its search field so typing drills
	// directly down to descendant workspace options with their owning category tag.
	filterRow, ok := tt.AccessByRole(ui.RoleMenuItem, controlMenuCopy("zh-Hans", "Filter"))
	if !ok {
		t.Fatal("missing Filter cascading entry")
	}
	tt.Move(filterRow.Bounds.X+filterRow.Bounds.W/2, filterRow.Bounds.Y+filterRow.Bounds.H/2)
	tt.Advance(250 * time.Millisecond)
	tt.Type("core")
	tt.Frame()
	coreItem, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "core-sdk")
	if !ok {
		t.Fatal("typing 'core' in auto-focused Filter search did not surface descendant 'core-sdk'")
	}
	if !tt.HasText(controlMenuCopy("zh-Hans", "GroupWorkspace")) {
		t.Fatal("promoted drill-down option missing owning category tag")
	}
	tt.ClickAt(coreItem.Bounds.X+coreItem.Bounds.W/2, coreItem.Bounds.Y+coreItem.Bounds.H/2)
	tt.Frame()
	if !s.ControlMenus.Form.Open || s.ControlMenus.Form.WsCoreSDK {
		t.Fatalf("clicking promoted core-sdk did not toggle WsCoreSDK while keeping menu open: open=%v wsCore=%v",
			s.ControlMenus.Form.Open, s.ControlMenus.Form.WsCoreSDK)
	}
	if got := len(s.ControlMenus.Form.filteredItems("zh-Hans")); got != 3 {
		t.Fatalf("filtered count after unchecking core-sdk = %d, want 3", got)
	}

	// Zero steady-frame allocations for generated usage source.
	_ = s.ControlMenus.Form.source()
	if allocs := testing.AllocsPerRun(20, func() { _ = s.ControlMenus.Form.source() }); allocs != 0 {
		t.Fatalf("Menu-12 source allocated on steady frame: %.1f", allocs)
	}
}

func TestControlMenu12Evidence(t *testing.T) {
	dir := os.Getenv("MILA_MENU12_EVIDENCE")
	if dir == "" {
		return
	}
	for _, m := range []struct {
		name string
		mode theme.AppearanceMode
	}{
		{"light", theme.AppearanceLight},
		{"dark", theme.AppearanceDark},
		{"black", theme.AppearanceBlack},
	} {
		s := New()
		s.ComponentsOnly = true
		s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: m.mode}))
		s.RestoreBrowserLocation("#components/Menu-12")
		tt := ui.NewTesterWith(s.View, 1280, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.Advance(200 * time.Millisecond)

		save := func(suffix string) {
			f, err := os.Create(filepath.Join(dir, fmt.Sprintf("menu12-%s-%s.png", m.name, suffix)))
			if err != nil {
				t.Fatal(err)
			}
			err, cerr := png.Encode(f, tt.Image()), f.Close()
			if err != nil || cerr != nil {
				t.Fatalf("capture %s-%s: %v %v", m.name, suffix, err, cerr)
			}
		}

		trig, ok := tt.AccessByRole(ui.RoleMenuButton, controlMenuCopy("zh-Hans", "TriggerLabel"))
		if !ok {
			t.Fatal("missing Menu-12 trigger")
		}
		tt.ClickAt(trig.Bounds.X+trig.Bounds.W/2, trig.Bounds.Y+trig.Bounds.H/2)
		tt.Advance(200 * time.Millisecond)
		save("root")

		if m.mode == theme.AppearanceDark {
			// Capture Visibility eye-toggle submenu.
			if row, ok := tt.AccessByRole(ui.RoleMenuItem, controlMenuCopy("zh-Hans", "Visibility")); ok {
				tt.Move(row.Bounds.X+row.Bounds.W/2, row.Bounds.Y+row.Bounds.H/2)
				tt.Advance(250 * time.Millisecond)
				save("visibility")
			}
			// Capture 3-level Filter searchable -> checkbox submenu.
			if row, ok := tt.AccessByRole(ui.RoleMenuItem, controlMenuCopy("zh-Hans", "Filter")); ok {
				tt.Move(row.Bounds.X+row.Bounds.W/2, row.Bounds.Y+row.Bounds.H/2)
				tt.Advance(250 * time.Millisecond)
				if sub, ok := tt.AccessByRole(ui.RoleMenuItem, controlMenuCopy("zh-Hans", "FacetType")); ok {
					tt.Move(sub.Bounds.X+sub.Bounds.W/2, sub.Bounds.Y+sub.Bounds.H/2)
					tt.Advance(250 * time.Millisecond)
					save("filter-3level")
				}
			}
		}
		s.Close()
	}
}
