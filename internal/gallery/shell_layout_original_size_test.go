package gallery

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/shell"
)

func TestShellLayoutOriginalSize(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	const route = "#components/ShellLayout-01"
	s.RestoreBrowserLocation(route)
	tt := newGalleryTester(t, s.View, 1000, 900)
	tt.SetLocale("en")
	tt.Frame()

	if _, ok := tt.AccessByRole(ui.RoleSplitter, ""); ok {
		t.Fatal("the bounded detail below 760 DIP content width should use the compact presentation")
	}
	tt.Resize(1280, 900)
	tt.Frame()
	doc := s.documentState()
	doc.Scroll.ScrollTo(0, 110)
	tt.Frame()
	detailY := doc.Scroll.Y()
	entry := originalSizeBounds(t, tt, "Original-size preview")
	if detailY < 100 || entry.Y < 56 {
		t.Fatalf("detail scroll precondition: scroll=%v, entry=%+v", detailY, entry)
	}
	clickOriginalSize(t, tt, "Original-size preview")
	if s.BrowserLocation() != route || !tt.Focused("Back to details") ||
		!tt.HasText("1280 × 900 DIP") || tt.HasText("View all 3") {
		t.Fatal("the stage should own the full window, focus and the same route")
	}
	rail, ok := tt.AccessByRole(ui.RoleSplitter, "")
	if !ok || rail.Offscreen || rail.Bounds.X != 328 || rail.Bounds.Y != 78 || rail.Bounds.W != 9 || rail.Bounds.H != 822 {
		t.Fatalf("the wide stage should expose the native A2 divider at its real bounds: %+v", rail)
	}
	navLabel := shellCopy("en", "navNavigation")
	convLabel := shellCopy("en", "pageTransitionConversation")
	overlayLabel := shellCopy("en", "foundationSurfaceOverlay")
	inspectorLabel := shellCopy("en", "panelRevealInspectorTitle")
	toolTabs := shellToolLabels("en")
	toolBodies := shellToolBodies("en")
	navVisible := func() bool {
		nav, ok := tt.AccessByRole(ui.RoleText, navLabel)
		return ok && !nav.Offscreen && !nav.Bounds.Empty()
	}
	if !navVisible() {
		t.Fatal("missing wide navigation pane")
	}
	for _, label := range []string{convLabel, overlayLabel, inspectorLabel, toolBodies[0]} {
		if !tt.HasText(label) {
			t.Fatalf("missing wide region %q", label)
		}
	}
	for _, leaked := range []string{"A1", "A2", "B1", "B2", "C1", "C2", "C1 · 01", "C1 · 02", "TitleBar"} {
		if tt.HasText(leaked) {
			t.Fatalf("wide shell stage leaked internal zone label %q", leaked)
		}
	}
	convCount := 0
	for _, txt := range tt.Texts() {
		if txt == convLabel {
			convCount++
		}
	}
	if convCount != 1 {
		t.Fatalf("wide shell stage rendered %q %d times, want 1", convLabel, convCount)
	}
	if group, ok := tt.AccessByRole(ui.RoleGroup, shellCopy("en", "iconPickerCat_tools")); !ok || group.Offscreen {
		t.Fatalf("tool button group missing public accessible label: %+v", group)
	}

	d := &s.Layouts.Code
	x, y := rail.Bounds.X+rail.Bounds.W/2, rail.Bounds.Y+rail.Bounds.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.MoveTo(ui.Point{X: x + 20, Y: y})
	tt.Release(ui.Point{X: x + 20, Y: y})
	if d.Navigation.Peek() != 300 {
		t.Fatalf("native drag set navigation width to %v, want 300", d.Navigation.Peek())
	}
	clickOriginalSize(t, tt, toolTabs[1])
	if d.ToolID.Peek() != 1 || !tt.HasText(toolBodies[1]) {
		t.Fatal("tool switcher did not select the second inspector panel in the full-window host")
	}

	clickOriginalSize(t, tt, "Back to details")
	if !tt.Focused("Original-size preview") || doc.Scroll.Y() != detailY || d.Navigation.Peek() != 300 {
		t.Fatalf("back lost detail focus, scroll or width: focus=%v, scroll=%v, width=%v", tt.Focused("Original-size preview"), doc.Scroll.Y(), d.Navigation.Peek())
	}
	clickOriginalSize(t, tt, "Original-size preview")
	if rail, ok := tt.AccessByRole(ui.RoleSplitter, ""); !ok || rail.Bounds.X != 348 {
		t.Fatalf("reopening lost the adjusted divider: %+v", rail)
	}

	// Test both edges of the same breakpoint, then use the compact controls.
	for _, width := range []int{760, 759, 390} {
		tt.Resize(float32(width), 844)
		tt.Frame()
		_, hasRail := tt.AccessByRole(ui.RoleSplitter, "")
		if hasRail != (width >= 760) || !tt.HasText(fmt.Sprintf("%d × 844 DIP", width)) {
			t.Fatalf("divider or viewport readout at %v DIP: divider=%v", width, hasRail)
		}
		for _, label := range []string{"Minimize", "Maximize", "Close"} {
			btn, ok := tt.AccessByRole(ui.RoleButton, label)
			if !ok || btn.Offscreen || btn.Disabled || btn.Bounds.X+btn.Bounds.W > float32(width) {
				t.Fatalf("caption button %q missing or clipped at %d DIP: ok=%v %+v", label, width, ok, btn)
			}
		}
	}
	clickOriginalSize(t, tt, layoutCopy("en", "ToggleA"))
	if shell.Pane(d.NarrowPane.Peek()) != shell.PaneNavigation || !navVisible() {
		t.Fatal("the compact navigation control did not open navigation")
	}
	clickOriginalSize(t, tt, toolTabs[1])
	if shell.Pane(d.NarrowPane.Peek()) != shell.PaneTool || !tt.HasText(toolBodies[1]) {
		t.Fatal("the compact tool control did not open the second inspector panel")
	}
	clickOriginalSize(t, tt, layoutCopy("en", "ToggleCards"))
	if shell.Pane(d.NarrowPane.Peek()) != shell.PaneConversation || !tt.HasText(overlayLabel) || !tt.HasText(convLabel) {
		t.Fatal("the compact floating panel control did not show floating panel over conversation")
	}
	conv, okConv := tt.AccessByRole(ui.RoleText, convLabel)
	overlay, okOverlay := tt.AccessByRole(ui.RoleText, overlayLabel)
	if !okConv || !okOverlay || conv.Offscreen || overlay.Offscreen || overlay.Bounds.Y < conv.Bounds.Y+conv.Bounds.H {
		t.Fatalf("floating panel should clear the top-aligned conversation label: conv=%v overlay=%v", conv, overlay)
	}
	tt.Key(0, ui.KeyEscape)
	if s.Browser.OriginalSizeOpen || !tt.Focused("Original-size preview") || !tt.HasText(overlayLabel) {
		t.Fatal("Escape should return to the focused details and retain compact floating panel")
	}

	s.RestoreBrowserLocation("#components/module/workbench-layout")
	tt.Frame()
	if s.Mode != "module" || tt.HasText("Original-size preview") {
		t.Fatal("the module should keep its embedded form")
	}

	// Verify Mac (ShellLayout-02) and Web (ShellLayout-03) original-size stages,
	// return-to-detail state/scroll/focus restoration, and module isolation.
	for _, tc := range []struct {
		code     string
		platform shellPlatform
		wantY    float32
		wantH    float32
		demo     func(*State) *codeLayoutDemo
	}{
		{"ShellLayout-02", shellPlatformMac, 78, 822, func(st *State) *codeLayoutDemo { return &st.Layouts.CodeMac }},
		{"ShellLayout-03", shellPlatformWeb, 44, 856, func(st *State) *codeLayoutDemo { return &st.Layouts.CodeWeb }},
	} {
		t.Run(tc.code, func(t *testing.T) {
			sm := New()
			defer sm.Close()
			sm.ComponentsOnly = true
			sm.RestoreBrowserLocation("#components/" + tc.code)
			mt := newGalleryTester(t, sm.View, 1280, 900)
			mt.SetLocale("en")
			mt.Frame()

			doc := sm.documentState()
			doc.Scroll.ScrollTo(0, 110)
			mt.Frame()
			detailY := doc.Scroll.Y()

			clickOriginalSize(t, mt, "Original-size preview")
			div, ok := mt.AccessByRole(ui.RoleSplitter, "Navigation divider")
			if !ok || div.Offscreen || div.Bounds.X != 328 || div.Bounds.Y != tc.wantY || div.Bounds.H != tc.wantH {
				t.Fatalf("%s divider bounds = %+v, want X=328 Y=%v H=%v", tc.code, div, tc.wantY, tc.wantH)
			}
			if _, hasClose := mt.AccessByRole(ui.RoleButton, "Close"); hasClose {
				t.Fatalf("%s should not render Windows caption buttons", tc.code)
			}

			// Drag A2 wider in original-size, then return to details and confirm focus/scroll/width survive.
			dx, dy := div.Bounds.X+div.Bounds.W/2, div.Bounds.Y+div.Bounds.H/2
			mt.Press(ui.Point{X: dx, Y: dy}, 0)
			mt.MoveTo(ui.Point{X: dx + 20, Y: dy})
			mt.Release(ui.Point{X: dx + 20, Y: dy})
			d := tc.demo(sm)
			if d.Navigation.Peek() != 300 {
				t.Fatalf("%s drag set Navigation = %v, want 300", tc.code, d.Navigation.Peek())
			}

			clickOriginalSize(t, mt, "Back to details")
			if !mt.Focused("Original-size preview") || doc.Scroll.Y() != detailY || d.Navigation.Peek() != 300 {
				t.Fatalf("%s back to details lost focus/scroll/width: focus=%v scroll=%v nav=%v", tc.code, mt.Focused("Original-size preview"), doc.Scroll.Y(), d.Navigation.Peek())
			}

			// Navigating to the module view and toggling a module control must not mutate detail state.
			sm.RestoreBrowserLocation("#components/module/workbench-layout")
			mt.Frame()
			if sm.Mode != "module" {
				t.Fatalf("%s did not enter module view", tc.code)
			}
			entry, ok := LookupCatalogCode(tc.code)
			if !ok {
				t.Fatalf("missing %s", tc.code)
			}
			mod := sm.Browser.Module
			sm.moduleDocumentState(mod).jump(entry.Code)
			mt.Frame()
			mt.Frame()
			if !sm.moduleSectionActive(mod, entry.Code) {
				t.Fatalf("module did not reveal %s", tc.code)
			}
			heading, found := mt.AccessByRole(ui.RoleButton, displayName("en", entry))
			if !found || heading.Offscreen {
				t.Fatalf("%s heading not visible: %+v", tc.code, heading.Bounds)
			}
			for _, n := range mt.AccessAll() {
				if n.Role == ui.RoleButton && n.Name == toolTabs[1] && !n.Offscreen && n.Bounds.Y >= heading.Bounds.Y+heading.Bounds.H {
					mt.ClickAt(ui.Point{X: n.Bounds.X + n.Bounds.W/2, Y: n.Bounds.Y + n.Bounds.H/2})
					break
				}
			}
			if m := sm.Layouts.ModuleCode[tc.platform]; m == nil || m.ToolID.Peek() != 1 {
				t.Fatalf("%s did not switch its own module tool", tc.code)
			}
			if d.ToolID.Peek() != 0 || d.Navigation.Peek() != 300 {
				t.Fatalf("%s module interaction mutated detail state: %+v", tc.code, *d)
			}
		})
	}
}

func TestShellLayoutOriginalSizeInput(t *testing.T) {
	for _, action := range []string{"resize", "zoom", "escape"} {
		t.Run(action, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/ShellLayout-01")
			tt := newGalleryTester(t, s.View, 1280, 900)
			tt.SetLocale("en")
			clickOriginalSize(t, tt, "Original-size preview")
			rail, ok := tt.AccessByRole(ui.RoleSplitter, "Navigation divider")
			if !ok || rail.Offscreen {
				t.Fatal("missing navigation divider")
			}
			p := ui.Point{X: rail.Bounds.X + rail.Bounds.W/2, Y: rail.Bounds.Y + rail.Bounds.H/2}
			tt.Press(p, 0)
			width := s.Layouts.Code.Navigation
			if action == "escape" {
				p.X += 20
				tt.MoveTo(p)
				if width.Peek() != 300 {
					t.Fatal("drag did not start")
				}
				tt.KeyPress(0, ui.KeyEscape)
				tt.KeyRepeat(0, ui.KeyEscape)
				tt.KeyRelease(0, ui.KeyEscape)
				tt.Release(p)
				if width.Peek() != 280 || !s.Browser.OriginalSizeOpen {
					t.Fatal("holding Escape must cancel just the drag")
				}
				tt.Key(0, ui.KeyEscape)
				if s.Browser.OriginalSizeOpen || !tt.Focused("Original-size preview") {
					t.Fatal("a fresh Escape did not return to details")
				}
				return
			}
			tt.Release(p)
			readout := "1279 × 900 DIP"
			if action == "resize" {
				tt.Resize(1279, 900)
			} else {
				tt.SetZoom(1.25)
				readout = "1024 × 720 DIP"
			}
			if !tt.HasText(readout) || !tt.Focused("Navigation divider") {
				t.Fatalf("size readout=%v, divider focus=%v", tt.HasText(readout), tt.Focused("Navigation divider"))
			}
			tt.Key(0, ui.KeyRight)
			if width.Peek() != 290 {
				t.Fatalf("navigation width after Right = %v", width.Peek())
			}
		})
	}
}
