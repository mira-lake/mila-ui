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
	if !ok || entry.Index != 799 || entry.Legacy || entry.NavigationGroup != "基础控件" || entry.NavigationModule != "菜单" {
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
