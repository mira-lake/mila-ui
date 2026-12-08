package gallery

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestShellLayoutGalleryRoute(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ShellLayout-01")
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		s.View(c)
	}, 1440, 900)
	if got := s.BrowserLocation(); got != "#components/ShellLayout-01" {
		t.Fatalf("unexpected form route %q", got)
	}
	rail, ok := tt.AccessByRole(ui.RoleSplitter, "")
	if !ok || rail.Offscreen {
		t.Fatal("wide form has no visible native divider")
	}
	x, y := rail.Bounds.X+rail.Bounds.W/2, rail.Bounds.Y+rail.Bounds.H/2
	tt.Press(x, y)
	tt.Move(x+20, y)
	if got := s.Layouts.Code.Navigation; got != 280 {
		t.Fatalf("wide form drag set A2 width to %v, want 280", got)
	}
	tt.SetSize(390, 900)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleSplitter, ""); ok {
		t.Fatal("compact form exposed a native divider")
	}
	if got := s.Layouts.Code.Navigation; got != 260 {
		t.Fatalf("hiding wide divider mid-drag did not restore drag-start width: A2=%v, want 260", got)
	}
	tt.SetSize(1440, 900)
	tt.Frame()
	tt.Release(x+40, y)
	if got := s.Layouts.Code.Navigation; got != 260 {
		t.Fatalf("wide form resumed the old drag after restoring wide mode: A2=%v, want 260", got)
	}

	tt.SetSize(390, 900)
	tt.Frame()
	mustClick(t, tt, layoutCopy("zh-Hans", "ToggleA"))
	mustClick(t, tt, "02")
	if s.Layouts.Code.ToolID != 1 {
		t.Fatal("compact C2 did not select the second tool")
	}
	mustClick(t, tt, layoutCopy("zh-Hans", "ToggleCards"))
	if _, ok := tt.Find("B2"); !ok {
		t.Fatal("compact cards action did not reveal B2")
	}
	tt.Advance(time.Second)
	before := builds
	tt.Advance(2 * time.Second)
	if builds != before || tt.FramePending() {
		t.Fatalf("settled shell form rebuilt: %d -> %d, pending=%v", before, builds, tt.FramePending())
	}
}

func TestShellGalleryCapturedRailPresentation(t *testing.T) {
	for _, toolRail := range []bool{false, true} {
		for _, compact := range []bool{false, true} {
			t.Run(fmt.Sprintf("tool=%v/compact=%v", toolRail, compact), func(t *testing.T) {
				d := newLayoutFamily().Code
				width := float32(1400)
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(false))
					renderCodeLayout(c, &d, width)
				}, 1400, 600)
				x, delta := float32(52+260), float32(20)
				if toolRail {
					x, delta = 1400-340, -20
				}
				start := [2]float32{260, 340}
				tt.Press(x, 300)
				tt.Move(x+delta, 300)
				midDrag := [2]float32{280, 340}
				if toolRail {
					midDrag = [2]float32{260, 360}
				}
				if got := [2]float32{d.Navigation, d.Tool}; got != midDrag {
					t.Fatalf("actual caller native drag: %v, want %v", got, midDrag)
				}
				if compact {
					width = 390
					tt.SetSize(390, 600)
				} else {
					d.NavigationClosed, d.ToolClosed = !toolRail, toolRail
				}
				tt.Frame()
				tt.Move(x+2*delta, 300)
				tt.Release(x+2*delta, 300)
				if got := [2]float32{d.Navigation, d.Tool}; got != start {
					t.Fatalf("hiding rail mid-drag did not restore drag-start preferences: %v, want %v", got, start)
				}
				if err := tt.Click("02"); err != nil {
					t.Fatal(err)
				}
				width = 1400
				d.NavigationClosed, d.ToolClosed = false, false
				tt.SetSize(1400, 600)
				tt.Frame()
				if got := [2]float32{d.Navigation, d.Tool}; got != start {
					t.Fatalf("tool choice/restore overwrote preferences: %v, want %v", got, start)
				}
			})
		}
	}
}

func TestShellLayoutRightWingRecoveryAtExtremeDrag(t *testing.T) {
	for _, width := range []float32{760, 1280} {
		t.Run(fmt.Sprintf("width=%.0f", width), func(t *testing.T) {
			d := newLayoutFamily().Code
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				renderCodeLayout(c, &d, width)
			}, int(width), 600)

			// Close C1, then slam A2 as far right as possible.
			mustClick(t, tt, layoutCopy("zh-Hans", "ToggleC"))
			if !d.ToolClosed {
				t.Fatal("ToggleC did not close C1")
			}
			rail, ok := tt.AccessByRole(ui.RoleSplitter, "导航分隔条")
			if !ok || rail.Offscreen {
				t.Fatalf("missing A2 divider after closing C1: %+v", rail)
			}
			rx, ry := rail.Bounds.X+rail.Bounds.W/2, rail.Bounds.Y+rail.Bounds.H/2
			tt.Press(rx, ry)
			tt.Move(width-4, ry)
			tt.Release(width-4, ry)

			// C2 recovery controls must stay unclipped inside the right wing and click cleanly.
			toggleLabel := layoutCopy("zh-Hans", "ToggleC")
			btn, ok := tt.AccessByRole(ui.RoleButton, toggleLabel)
			if !ok || btn.Offscreen {
				t.Fatalf("ToggleC clipped or missing after extreme A2 drag: %+v", btn)
			}
			a2Right := 52 + d.Navigation
			if btn.Bounds.X < a2Right || btn.Bounds.X+btn.Bounds.W > width {
				t.Fatalf("ToggleC escaped right wing [%.0f, %.0f]: %+v", a2Right, width, btn.Bounds)
			}
			tt.ClickAt(btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2)
			if d.ToolClosed {
				t.Fatalf("clicking ToggleC at extreme A2 drag (nav=%.0f) did not reopen C1", d.Navigation)
			}
		})
	}
}

func TestShellLayoutCompactToolSelectedAndDragCollapseReset(t *testing.T) {
	// 1. Compact mode C2 tool selection tracks active narrow pane, not desktop ToolClosed.
	d := newLayoutFamily().Code
	width := float32(1200)
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		renderCodeLayout(c, &d, width)
	}, 1200, 600)

	// Desktop C1 open, shrink to compact (defaults to Conversation B1): "01" must NOT be selected.
	width = 390
	tt.SetSize(390, 600)
	tt.Frame()
	if btn, ok := tt.AccessByRole(ui.RoleButton, "01"); !ok || btn.Checked {
		t.Fatalf("compact B1 should not show 01 selected while desktop ToolClosed=false: %+v", btn)
	}
	// Close C1 on desktop, then shrink to compact and reveal C1 via ToggleC: "01" MUST be selected.
	width = 1200
	tt.SetSize(1200, 600)
	tt.Frame()
	mustClick(t, tt, layoutCopy("zh-Hans", "ToggleC"))
	if !d.ToolClosed {
		t.Fatal("desktop ToggleC did not close C1")
	}
	width = 390
	tt.SetSize(390, 600)
	tt.Frame()
	mustClick(t, tt, layoutCopy("zh-Hans", "ToggleC"))
	if btn, ok := tt.AccessByRole(ui.RoleButton, "01"); !ok || !btn.Checked {
		t.Fatalf("compact C1 revealed via ToggleC should show 01 selected despite desktop ToolClosed=true: %+v", btn)
	}
	if !d.ToolClosed {
		t.Fatal("compact ToggleC overwrote desktop ToolClosed preference")
	}

	// 2. Gallery ShellLayout-01 route: enable DragCollapse, collapse A2 via drag, then ResetLayout.
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ShellLayout-01")
	gt := ui.NewTester(s.View, 1440, 1100)
	gt.Frame()

	mustClick(t, gt, layoutCopy("zh-Hans", "DragCollapse"))
	if !s.Layouts.Code.DragCollapse {
		t.Fatal("DragCollapse checkbox did not enable drag-collapse")
	}
	rail, ok := gt.AccessByRole(ui.RoleSplitter, "导航分隔条")
	if !ok || rail.Offscreen {
		t.Fatalf("missing A2 divider before drag-collapse: %+v", rail)
	}
	rx, ry := rail.Bounds.X+rail.Bounds.W/2, rail.Bounds.Y+rail.Bounds.H/2
	gt.Press(rx, ry)
	gt.Move(rx-260, ry)
	gt.Release(rx-260, ry)
	if !s.Layouts.Code.NavigationClosed {
		t.Fatalf("dragging A2 past threshold with DragCollapse enabled did not collapse A2 (nav=%v)", s.Layouts.Code.Navigation)
	}
	if s.Layouts.Code.Navigation != 260 {
		t.Fatalf("drag-collapse did not preserve saved A2 width: got %v, want 260", s.Layouts.Code.Navigation)
	}

	mustClick(t, gt, layoutCopy("zh-Hans", "ResetLayout"))
	got := s.Layouts.Code
	if got.Navigation != 260 || got.Tool != 340 || got.NavigationClosed || got.ToolClosed || got.DragCollapse {
		t.Fatalf("ResetLayout did not restore defaults: %+v", got)
	}
}

func TestShellLayoutExtremeToolShrinkKeepsActionsClickable(t *testing.T) {
	platforms := []struct {
		name string
		plat shellPlatform
	}{
		{"windows", shellPlatformWindows},
		{"mac", shellPlatformMac},
		{"web", shellPlatformWeb},
	}
	for _, p := range platforms {
		for _, width := range []float32{760, 1280} {
			t.Run(fmt.Sprintf("%s/%.0f", p.name, width), func(t *testing.T) {
				d := newLayoutFamily().Code
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(false))
					renderShellPlatformLayout(c, p.plat, &d, width)
				}, int(width), 600)

				// Keep C1 open (DragCollapse=false) and slam Tool divider all the way right.
				rail, ok := tt.AccessByRole(ui.RoleSplitter, "工具分隔条")
				if !ok || rail.Offscreen {
					t.Fatalf("missing Tool divider: %+v", rail)
				}
				rx, ry := rail.Bounds.X+rail.Bounds.W/2, rail.Bounds.Y+rail.Bounds.H/2
				tt.Press(rx, ry)
				tt.Move(width-4, ry)
				tt.Release(width-4, ry)
				if d.ToolClosed {
					t.Fatal("DragCollapse=false unexpectedly closed C1")
				}

				// Both "02" and ToggleC in C1's header must stay unclipped and clickable by pointer.
				b02, ok02 := tt.AccessByRole(ui.RoleButton, "02")
				tog, okTog := tt.AccessByRole(ui.RoleButton, layoutCopy("zh-Hans", "ToggleC"))
				if !ok02 || b02.Offscreen || b02.Bounds.X+b02.Bounds.W > width {
					t.Fatalf("02 clipped after extreme C1 shrink (tool=%.0f): %+v", d.Tool, b02)
				}
				if !okTog || tog.Offscreen || tog.Bounds.X+tog.Bounds.W > width {
					t.Fatalf("ToggleC clipped after extreme C1 shrink (tool=%.0f): %+v", d.Tool, tog)
				}
				tt.ClickAt(b02.Bounds.X+b02.Bounds.W/2, b02.Bounds.Y+b02.Bounds.H/2)
				if d.ToolID != 1 {
					t.Fatalf("clicking 02 at extreme C1 shrink did not switch tool: ToolID=%d", d.ToolID)
				}
				tog, _ = tt.AccessByRole(ui.RoleButton, layoutCopy("zh-Hans", "ToggleC"))
				tt.ClickAt(tog.Bounds.X+tog.Bounds.W/2, tog.Bounds.Y+tog.Bounds.H/2)
				if !d.ToolClosed {
					t.Fatalf("clicking ToggleC at extreme C1 shrink did not collapse C1")
				}
			})
		}
	}
}

func TestGalleryWorkbenchShowcaseReturnRestoresDetailRoute(t *testing.T) {
	s := New()
	defer s.Close()
	s.RestoreBrowserLocation("#components/ShellLayout-02")
	tt := ui.NewTester(s.View, 1440, 900)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if got := s.BrowserLocation(); got != "#components/ShellLayout-02" {
		t.Fatalf("initial route = %q, want #components/ShellLayout-02", got)
	}

	s.openWorkbenchShowcase()
	tt.Frame()
	if s.Mode != "showcase" {
		t.Fatalf("mode = %q, want showcase", s.Mode)
	}

	// Exit via whichever return button the active host platform exposes (Close on Windows/Linux, 返回展厅 on Mac/Web).
	if _, ok := tt.AccessByRole(ui.RoleButton, "返回展厅"); ok {
		mustClick(t, tt, "返回展厅")
	} else {
		mustClick(t, tt, "关闭")
	}
	tt.Frame()
	if s.Mode != "" || s.BrowserLocation() != "#components/ShellLayout-02" {
		t.Fatalf("exiting workbench showcase lost origin detail route: mode=%q loc=%q", s.Mode, s.BrowserLocation())
	}
}
