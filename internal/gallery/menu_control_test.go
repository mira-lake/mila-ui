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
	tt := newGalleryTester(t, s.View, 1280, 960, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

	// Open control menu via trigger button.
	trig, ok := tt.AccessByRole(ui.RoleMenuButton, controlMenuCopy("zh-Hans", "TriggerLabel"))
	if !ok {
		t.Fatal("missing Menu-12 trigger button")
	}
	tt.ClickAt(ui.Point{X: trig.Bounds.X + trig.Bounds.W/2, Y: trig.Bounds.Y + trig.Bounds.H/2})
	tt.Frame()
	if !s.ControlMenus.Form.Open.Peek() {
		t.Fatal("clicking Menu-12 trigger did not open menu")
	}

	// Regression: toggling an eye visibility item from clean defaults introduces
	// the group-header Reset button (and ShowAll can disappear when all are visible);
	// neither root rows nor the open submenu may jump vertically.
	visRowBefore, ok := tt.AccessByRole(ui.RoleMenuItem, controlMenuCopy("zh-Hans", "Visibility"))
	if !ok {
		t.Fatal("missing Visibility submenu trigger")
	}
	tt.MoveTo(ui.Point{X: visRowBefore.Bounds.X + visRowBefore.Bounds.W/2, Y: visRowBefore.Bounds.Y + visRowBefore.Bounds.H/2})
	tt.Advance(250 * time.Millisecond)
	updBefore, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, controlMenuCopy("zh-Hans", "PropUpdated"))
	if !ok {
		t.Fatal("missing Updated visibility item inside submenu")
	}
	tt.ClickAt(ui.Point{X: updBefore.Bounds.X + updBefore.Bounds.W/2, Y: updBefore.Bounds.Y + updBefore.Bounds.H/2})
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
	tt.ClickAt(ui.Point{X: showAll.Bounds.X + showAll.Bounds.W/2, Y: showAll.Bounds.Y + showAll.Bounds.H/2})
	tt.Frame()
	if !s.ControlMenus.Form.Open.Peek() || !s.ControlMenus.Form.ShowUpdated.Peek() || !s.ControlMenus.Form.ShowAgentKind.Peek() || s.ControlMenus.Form.hiddenPropCount() != 0 {
		t.Fatalf("ShowAll did not keep menu open and restore all visibility flags: open=%v updated=%v kind=%v hidden=%d",
			s.ControlMenus.Form.Open.Peek(), s.ControlMenus.Form.ShowUpdated.Peek(), s.ControlMenus.Form.ShowAgentKind.Peek(), s.ControlMenus.Form.hiddenPropCount())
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
	tt.ClickAt(ui.Point{X: hideItem.Bounds.X + hideItem.Bounds.W/2, Y: hideItem.Bounds.Y + hideItem.Bounds.H/2})
	tt.Frame()
	if !s.ControlMenus.Form.Open.Peek() || !s.ControlMenus.Form.HideHibernated.Peek() || s.ControlMenus.Module.initialized {
		t.Fatalf("HideHibernated switch failed or leaked: open=%v hide=%v mod=%v", s.ControlMenus.Form.Open.Peek(), s.ControlMenus.Form.HideHibernated.Peek(), s.ControlMenus.Module.initialized)
	}
	if got := len(s.ControlMenus.Form.filteredItems("zh-Hans")); got != 4 {
		t.Fatalf("filtered count after hiding hibernated = %d, want 4", got)
	}

	// Remove the matching group label from the root menu before checking the search result.
	s.ControlMenus.Form.GroupBy.Set("none")
	tt.Frame()
	category := controlMenuCopy("zh-Hans", "GroupWorkspace")
	if tt.HasExactText(category) {
		t.Fatal("workspace category was already visible before filtering")
	}

	// Opening the Filter submenu auto-focuses its search field so typing drills
	// directly down to descendant workspace options with their owning category tag.
	filterRow, ok := tt.AccessByRole(ui.RoleMenuItem, controlMenuCopy("zh-Hans", "Filter"))
	if !ok {
		t.Fatal("missing Filter cascading entry")
	}
	tt.MoveTo(ui.Point{X: filterRow.Bounds.X + filterRow.Bounds.W/2, Y: filterRow.Bounds.Y + filterRow.Bounds.H/2})
	tt.Advance(250 * time.Millisecond)
	tt.Type("core")
	tt.Frame()
	coreItem, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "core-sdk")
	if !ok {
		t.Fatal("typing 'core' in auto-focused Filter search did not surface descendant 'core-sdk'")
	}
	if coreItem.Description != category {
		t.Fatalf("core-sdk category = %q, want %q", coreItem.Description, category)
	}
	if !tt.HasText(controlMenuCopy("zh-Hans", "GroupWorkspace")) {
		t.Fatal("promoted drill-down option missing owning category tag")
	}
	if tag, visible := tt.Find(category); !visible || !coreItem.Bounds.Contains(tag.Center()) {
		t.Fatalf("workspace tag outside promoted result: tag=%+v item=%+v", tag, coreItem.Bounds)
	}
	tt.ClickAt(ui.Point{X: coreItem.Bounds.X + coreItem.Bounds.W/2, Y: coreItem.Bounds.Y + coreItem.Bounds.H/2})
	tt.Frame()
	if !s.ControlMenus.Form.Open.Peek() || s.ControlMenus.Form.WsCoreSDK.Peek() {
		t.Fatalf("clicking promoted core-sdk did not toggle WsCoreSDK while keeping menu open: open=%v wsCore=%v",
			s.ControlMenus.Form.Open.Peek(), s.ControlMenus.Form.WsCoreSDK.Peek())
	}
	if got := len(s.ControlMenus.Form.filteredItems("zh-Hans")); got != 3 {
		t.Fatalf("filtered count after unchecking core-sdk = %d, want 3", got)
	}

	// Static compiled example stays allocation-free and matches canonical source.
	detail := s.controlMenuSections()
	want := compiledExample("Menu-12")
	if detail.BuildCode != nil || detail.resolveCode() != want {
		t.Fatalf("Menu-12 expected static compiled example, dynamic=%v", detail.BuildCode != nil)
	}
	if allocs := testing.AllocsPerRun(20, func() { _ = detail.resolveCode() }); allocs != 0 {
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
		tt := newGalleryTester(t, s.View, 1280, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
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
		tt.ClickAt(ui.Point{X: trig.Bounds.X + trig.Bounds.W/2, Y: trig.Bounds.Y + trig.Bounds.H/2})
		tt.Advance(200 * time.Millisecond)
		save("root")
		if m.mode == theme.AppearanceDark {
			// Capture Visibility eye-toggle submenu.
			if row, ok := tt.AccessByRole(ui.RoleMenuItem, controlMenuCopy("zh-Hans", "Visibility")); ok {
				tt.MoveTo(ui.Point{X: row.Bounds.X + row.Bounds.W/2, Y: row.Bounds.Y + row.Bounds.H/2})
				tt.Advance(250 * time.Millisecond)
				save("visibility")
			}
			// Capture 3-level Filter searchable -> checkbox submenu.
			if row, ok := tt.AccessByRole(ui.RoleMenuItem, controlMenuCopy("zh-Hans", "Filter")); ok {
				tt.MoveTo(ui.Point{X: row.Bounds.X + row.Bounds.W/2, Y: row.Bounds.Y + row.Bounds.H/2})
				tt.Advance(250 * time.Millisecond)
				if sub, ok := tt.AccessByRole(ui.RoleMenuItem, controlMenuCopy("zh-Hans", "FacetType")); ok {
					tt.MoveTo(ui.Point{X: sub.Bounds.X + sub.Bounds.W/2, Y: sub.Bounds.Y + sub.Bounds.H/2})
					tt.Advance(250 * time.Millisecond)
					save("filter-3level")
				}
			}
		}
		s.Close()
	}
}

func TestControlMenu12HibernatedScopeHintAndSteadyFeedback(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Menu-12")
	tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	trig, ok := tt.AccessByRole(ui.RoleMenuButton, controlMenuCopy("en", "TriggerLabel"))
	if !ok {
		t.Fatal("missing Menu-12 trigger")
	}
	tt.ClickAt(trig.Bounds.Center())
	tt.Frame()

	hideRow, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, controlMenuCopy("en", "HideHibernated"))
	if !ok {
		t.Fatal("missing Hide hibernated switch")
	}
	if hideRow.Description == "" {
		t.Fatal("Hide hibernated row is missing a scope hint clarifying how it interacts with Filter")
	}
	tt.ClickAt(hideRow.Bounds.Center())
	tt.Frame()

	// Open Filter -> Status and verify Hibernated remains checkable with an explicit exclusion hint.
	filterRow, ok := tt.AccessByRole(ui.RoleMenuItem, controlMenuCopy("en", "Filter"))
	if !ok {
		t.Fatal("missing Filter submenu")
	}
	tt.MoveTo(filterRow.Bounds.Center())
	tt.Advance(250 * time.Millisecond)
	statusRow, ok := tt.AccessByRole(ui.RoleMenuItem, controlMenuCopy("en", "FacetStatus"))
	if !ok {
		t.Fatal("missing Status submenu")
	}
	tt.MoveTo(statusRow.Bounds.Center())
	tt.Advance(250 * time.Millisecond)
	hibItem, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, navWorkbenchCopy("en", "FilterStatusHibernated"))
	if !ok {
		t.Fatal("missing Hibernated status checkbox")
	}
	if hibItem.Disabled || hibItem.Description == "" {
		t.Fatalf("Hibernated checkbox should stay enabled and explain Hide hibernated override: %+v", hibItem)
	}

	// Trigger a one-shot action and verify Agent Guide stays vertically steady when feedback appears.
	guideBeforeFeedback, ok := tt.AccessByRole(ui.RoleButton, "Copy: Menu-12 · Agent Guide")
	if !ok {
		t.Fatal("missing Menu-12 Agent Guide copy button before feedback")
	}
	newFolder, ok := tt.AccessByRole(ui.RoleMenuItem, controlMenuCopy("en", "ActNewFolder"))
	if !ok {
		t.Fatal("missing New folder action")
	}
	tt.ClickAt(newFolder.Bounds.Center())
	tt.Frame()
	wantEvent := controlMenuCopy("en", "EventNewFolder")
	if !tt.HasText(wantEvent) {
		t.Fatalf("clicking New folder did not render %q feedback; texts=%v", wantEvent, tt.Texts())
	}
	guideAfter, ok := tt.AccessByRole(ui.RoleButton, "Copy: Menu-12 · Agent Guide")
	if !ok {
		t.Fatal("lost Menu-12 Agent Guide copy button")
	}
	if dy := guideAfter.Bounds.Y - guideBeforeFeedback.Bounds.Y; dy < -0.5 || dy > 0.5 {
		t.Fatalf("Menu-12 Agent Guide shifted vertically when feedback appeared: before=%.1f after=%.1f", guideBeforeFeedback.Bounds.Y, guideAfter.Bounds.Y)
	}
}
