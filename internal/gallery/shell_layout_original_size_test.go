package gallery

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/split"
)

func TestShellLayoutOriginalSize(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	const route = "#components/ShellLayout-01"
	s.RestoreBrowserLocation(route)
	tt := ui.NewTester(s.View, 1000, 900)
	tt.SetLocale("en")
	tt.Frame()

	if _, ok := tt.AccessByRole(ui.RoleSplitter, ""); ok {
		t.Fatal("the bounded detail below 760 DIP content width should use the compact presentation")
	}
	tt.SetSize(1280, 900)
	tt.Frame()
	doc := s.documentState()
	doc.Scroll.Y = 110
	tt.Frame()
	detailY := doc.Scroll.Y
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
	for _, label := range []string{"A2", "B1", "B2", "C1 · 01"} {
		if !tt.HasText(label) {
			t.Fatalf("missing wide region %q", label)
		}
	}

	d := &s.Layouts.Code
	x, y := rail.Bounds.X+rail.Bounds.W/2, rail.Bounds.Y+rail.Bounds.H/2
	tt.Press(x, y)
	tt.Move(x+20, y)
	tt.Release(x+20, y)
	if d.Navigation != 300 {
		t.Fatalf("native drag set A2 width to %v, want 300", d.Navigation)
	}
	clickOriginalSize(t, tt, "02")
	if d.ToolID != 1 || !tt.HasText("C1 · 02") {
		t.Fatal("C2 did not select the second tool in the full-window host")
	}

	clickOriginalSize(t, tt, "Back to details")
	if !tt.Focused("Original-size preview") || doc.Scroll.Y != detailY || d.Navigation != 300 {
		t.Fatalf("back lost detail focus, scroll or width: focus=%v, scroll=%v, width=%v", tt.Focused("Original-size preview"), doc.Scroll.Y, d.Navigation)
	}
	clickOriginalSize(t, tt, "Original-size preview")
	if rail, ok := tt.AccessByRole(ui.RoleSplitter, ""); !ok || rail.Bounds.X != 348 {
		t.Fatalf("reopening lost the adjusted divider: %+v", rail)
	}

	// Test both edges of the same breakpoint, then use the compact controls.
	for _, width := range []int{760, 759, 390} {
		tt.SetSize(width, 844)
		tt.Frame()
		_, hasRail := tt.AccessByRole(ui.RoleSplitter, "")
		if hasRail != (width >= 760) || !tt.HasText(fmt.Sprintf("%d × 844 DIP", width)) {
			t.Fatalf("divider or viewport readout at %v DIP: divider=%v", width, hasRail)
		}
	}
	clickOriginalSize(t, tt, layoutCopy("en", "ToggleA"))
	if d.NarrowPane != split.WorkbenchNavigation || !tt.HasText("A2") {
		t.Fatal("the compact navigation control did not open A2")
	}
	clickOriginalSize(t, tt, "02")
	if d.NarrowPane != split.WorkbenchTool || !tt.HasText("C1 · 02") {
		t.Fatal("the compact tool control did not open C1")
	}
	clickOriginalSize(t, tt, layoutCopy("en", "ToggleCards"))
	if d.NarrowPane != split.WorkbenchConversation || !tt.HasText("B2") {
		t.Fatal("the compact cards control did not show B2 over B1")
	}
	tt.Key(0, ui.KeyEscape)
	if s.Browser.OriginalSizeOpen || !tt.Focused("Original-size preview") || !tt.HasText("B2") {
		t.Fatal("Escape should return to the focused details and retain compact cards")
	}

	s.RestoreBrowserLocation("#components/module/workbench-layout")
	tt.Frame()
	if s.Mode != "module" || tt.HasText("Original-size preview") {
		t.Fatal("the module should keep its embedded form")
	}

	// Verify Mac (ShellLayout-02) and Web (ShellLayout-03) original-size stages,
	// return-to-detail state/scroll/focus restoration, and module isolation.
	for _, tc := range []struct {
		code  string
		wantY float32
		wantH float32
		demo  func(*State) *codeLayoutDemo
	}{
		{"ShellLayout-02", 78, 822, func(st *State) *codeLayoutDemo { return &st.Layouts.CodeMac }},
		{"ShellLayout-03", 44, 856, func(st *State) *codeLayoutDemo { return &st.Layouts.CodeWeb }},
	} {
		t.Run(tc.code, func(t *testing.T) {
			sm := New()
			defer sm.Close()
			sm.ComponentsOnly = true
			sm.RestoreBrowserLocation("#components/" + tc.code)
			mt := ui.NewTester(sm.View, 1280, 900)
			mt.SetLocale("en")
			mt.Frame()

			doc := sm.documentState()
			doc.Scroll.Y = 110
			mt.Frame()
			detailY := doc.Scroll.Y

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
			mt.Press(dx, dy)
			mt.Move(dx+20, dy)
			mt.Release(dx+20, dy)
			d := tc.demo(sm)
			if d.Navigation != 300 {
				t.Fatalf("%s drag set Navigation = %v, want 300", tc.code, d.Navigation)
			}

			clickOriginalSize(t, mt, "Back to details")
			if !mt.Focused("Original-size preview") || doc.Scroll.Y != detailY || d.Navigation != 300 {
				t.Fatalf("%s back to details lost focus/scroll/width: focus=%v scroll=%v nav=%v", tc.code, mt.Focused("Original-size preview"), doc.Scroll.Y, d.Navigation)
			}

			// Navigating to the module view and toggling a module control must not mutate detail state.
			sm.RestoreBrowserLocation("#components/module/workbench-layout")
			mt.Frame()
			if sm.Mode != "module" {
				t.Fatalf("%s did not enter module view", tc.code)
			}
			if err := mt.Click("02"); err != nil {
				t.Fatalf("%s module click 02: %v", tc.code, err)
			}
			mt.Frame()
			if d.ToolID != 0 || d.Navigation != 300 {
				t.Fatalf("%s module interaction mutated detail state: %+v", tc.code, *d)
			}
		})
	}
}
