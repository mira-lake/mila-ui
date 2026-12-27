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
	tt := newGalleryTester(t, func() {
		builds++
		s.View()
	}, 1440, 900)
	if got := s.BrowserLocation(); got != "#components/ShellLayout-01" {
		t.Fatalf("unexpected form route %q", got)
	}
	rail, ok := tt.AccessByRole(ui.RoleSplitter, "")
	if !ok || rail.Offscreen {
		t.Fatal("wide form has no visible native divider")
	}
	x, y := rail.Bounds.X+rail.Bounds.W/2, rail.Bounds.Y+rail.Bounds.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.MoveTo(ui.Point{X: x + 20, Y: y})
	if got := s.Layouts.Code.Navigation.Peek(); got != 300 {
		t.Fatalf("wide form drag set A2 width to %v, want 300", got)
	}
	tt.Resize(390, 900)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleSplitter, ""); ok {
		t.Fatal("compact form exposed a native divider")
	}
	if got := s.Layouts.Code.Navigation.Peek(); got != 280 {
		t.Fatalf("hiding wide divider mid-drag did not restore drag-start width: A2=%v, want 280", got)
	}
	tt.Resize(1440, 900)
	tt.Frame()
	tt.Release(ui.Point{X: x + 40, Y: y})
	if got := s.Layouts.Code.Navigation.Peek(); got != 280 {
		t.Fatalf("wide form resumed the old drag after restoring wide mode: A2=%v, want 280", got)
	}

	toolTabs := shellToolLabels("zh-Hans")
	tt.Resize(390, 900)
	tt.Frame()
	mustClick(t, tt, layoutCopy("zh-Hans", "ToggleA"))
	mustClick(t, tt, toolTabs[1])
	if s.Layouts.Code.ToolID.Peek() != 1 {
		t.Fatal("compact tool switch did not select the second tool")
	}
	mustClick(t, tt, layoutCopy("zh-Hans", "ToggleCards"))
	if _, ok := tt.Find(shellCopy("zh-Hans", "foundationSurfaceOverlay")); !ok {
		t.Fatal("compact cards action did not reveal floating panel")
	}
	tt.Advance(time.Second)
	before, frames := builds, tt.Stats().Frames
	tt.Advance(2 * time.Second)
	if builds != before || tt.FrameRequested() || tt.Timers() != 0 || tt.Stats().Frames != frames {
		t.Fatalf("settled shell form rebuilt: %d -> %d, pending=%v", before, builds, tt.FrameRequested())
	}
}

func TestShellGalleryCapturedRailPresentation(t *testing.T) {
	for _, toolRail := range []bool{false, true} {
		for _, compact := range []bool{false, true} {
			t.Run(fmt.Sprintf("tool=%v/compact=%v", toolRail, compact), func(t *testing.T) {
				d := new(layoutFamily).ensure().Code

				tt := newGalleryTester(t, func() {
					c := ui.Current()
					c.SetTheme(theme.Theme(false))
					renderWindowShell(shellPlatformWindows, &d)
				}, 1400, 600)
				x, delta := float32(52+280), float32(20)
				if toolRail {
					x, delta = 1400-340, -20
				}
				start := [2]float32{280, 340}
				tt.Press(ui.Point{X: x, Y: 300}, 0)
				tt.MoveTo(ui.Point{X: x + delta, Y: 300})
				midDrag := [2]float32{300, 340}
				if toolRail {
					midDrag = [2]float32{280, 360}
				}
				if got := [2]float32{d.Navigation.Peek(), d.Tool.Peek()}; got != midDrag {
					t.Fatalf("actual caller native drag: %v, want %v", got, midDrag)
				}
				if compact {
					tt.Resize(390, 600)
				} else {
					d.NavigationClosed.Set(!toolRail)
					d.ToolClosed.Set(toolRail)
				}
				tt.Frame()
				tt.MoveTo(ui.Point{X: x + 2*delta, Y: 300})
				tt.Release(ui.Point{X: x + 2*delta, Y: 300})
				if got := [2]float32{d.Navigation.Peek(), d.Tool.Peek()}; got != start {
					t.Fatalf("hiding rail mid-drag did not restore drag-start preferences: %v, want %v", got, start)
				}
				if err := tt.Click(shellToolLabels("zh-Hans")[1]); err != nil {
					t.Fatal(err)
				}

				d.NavigationClosed.Set(false)
				d.ToolClosed.Set(false)
				tt.Resize(1400, 600)
				tt.Frame()
				if got := [2]float32{d.Navigation.Peek(), d.Tool.Peek()}; got != start {
					t.Fatalf("tool choice/restore overwrote preferences: %v, want %v", got, start)
				}
			})
		}
	}
}

func TestShellLayoutRightWingRecoveryAtExtremeDrag(t *testing.T) {
	for _, width := range []float32{760, 1280} {
		t.Run(fmt.Sprintf("width=%.0f", width), func(t *testing.T) {
			d := new(layoutFamily).ensure().Code
			tt := newGalleryTester(t, func() {
				c := ui.Current()
				c.SetTheme(theme.Theme(false))
				renderWindowShell(shellPlatformWindows, &d)
			}, width, 600)

			// Close inspector, then slam navigation divider as far right as possible.
			toggleLabel := shellCopy("zh-Hans", "panelRevealTogglePanel")
			mustClick(t, tt, toggleLabel)
			if !d.ToolClosed.Peek() {
				t.Fatal("Toggle inspector did not close inspector pane")
			}
			rail, ok := tt.AccessByRole(ui.RoleSplitter, "导航分隔条")
			if !ok || rail.Offscreen {
				t.Fatalf("missing navigation divider after closing inspector: %+v", rail)
			}
			rx, ry := rail.Bounds.X+rail.Bounds.W/2, rail.Bounds.Y+rail.Bounds.H/2
			tt.Press(ui.Point{X: rx, Y: ry}, 0)
			tt.MoveTo(ui.Point{X: width - 4, Y: ry})
			tt.Release(ui.Point{X: width - 4, Y: ry})

			moved, ok := tt.AccessByRole(ui.RoleSplitter, "导航分隔条")
			if !ok || moved.Offscreen || d.Navigation.Peek() != 420 || moved.Bounds.X != rail.Bounds.X+140 {
				t.Fatalf("navigation limit: width=%v divider=%+v -> %+v", d.Navigation.Peek(), rail.Bounds, moved.Bounds)
			}

			// Right-wing recovery controls must stay unclipped and click cleanly.
			btn, ok := tt.AccessByRole(ui.RoleButton, toggleLabel)
			if !ok || btn.Offscreen {
				t.Fatalf("Toggle inspector clipped or missing after extreme navigation drag: %+v", btn)
			}
			navRight := 52 + d.Navigation.Peek()
			if btn.Bounds.X < navRight || btn.Bounds.X+btn.Bounds.W > width {
				t.Fatalf("Toggle inspector escaped right wing [%.0f, %.0f]: %+v", navRight, width, btn.Bounds)
			}
			tt.ClickAt(ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2})
			if d.ToolClosed.Peek() {
				t.Fatalf("clicking Toggle inspector at extreme navigation drag (nav=%.0f) did not reopen inspector", d.Navigation.Peek())
			}
		})
	}
}

func TestShellLayoutCompactToolSelectedAndDragCollapseReset(t *testing.T) {
	// 1. Compact mode C2 tool selection tracks active narrow pane, not desktop ToolClosed.
	d := new(layoutFamily).ensure().Code

	tt := newGalleryTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(false))
		renderWindowShell(shellPlatformWindows, &d)
	}, 1200, 600)

	// Desktop inspector open, shrink to compact (defaults to Conversation): first tool tab must NOT be selected.
	toolTabs := shellToolLabels("zh-Hans")
	toggleLabel := shellCopy("zh-Hans", "panelRevealTogglePanel")
	tt.Resize(390, 600)
	tt.Frame()
	if btn, ok := tt.AccessByRole(ui.RoleButton, toolTabs[0]); !ok || btn.Checked {
		t.Fatalf("compact conversation should not show %q selected while desktop ToolClosed=false: %+v", toolTabs[0], btn)
	}
	// Close inspector on desktop, then shrink to compact and reveal inspector: first tool tab MUST be selected.
	tt.Resize(1200, 600)
	tt.Frame()
	mustClick(t, tt, toggleLabel)
	if !d.ToolClosed.Peek() {
		t.Fatal("desktop Toggle inspector did not close inspector pane")
	}

	tt.Resize(390, 600)
	tt.Frame()
	mustClick(t, tt, toggleLabel)
	if btn, ok := tt.AccessByRole(ui.RoleButton, toolTabs[0]); !ok || !btn.Checked {
		t.Fatalf("compact inspector revealed via toggle should show %q selected despite desktop ToolClosed=true: %+v", toolTabs[0], btn)
	}
	if !d.ToolClosed.Peek() {
		t.Fatal("compact toggle overwrote desktop ToolClosed preference")
	}

	// 2. Gallery ShellLayout-01 route: enable DragCollapse, collapse A2 via drag, then ResetLayout.
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ShellLayout-01")
	gt := newGalleryTester(t, s.View, 1440, 1100)
	gt.Frame()

	mustClick(t, gt, layoutCopy("zh-Hans", "DragCollapse"))
	if !s.Layouts.Code.DragCollapse.Peek() {
		t.Fatal("DragCollapse checkbox did not enable drag-collapse")
	}
	rail, ok := gt.AccessByRole(ui.RoleSplitter, "导航分隔条")
	if !ok || rail.Offscreen {
		t.Fatalf("missing A2 divider before drag-collapse: %+v", rail)
	}
	rx, ry := rail.Bounds.X+rail.Bounds.W/2, rail.Bounds.Y+rail.Bounds.H/2
	gt.Press(ui.Point{X: rx, Y: ry}, 0)
	gt.MoveTo(ui.Point{X: rx - 280, Y: ry})
	gt.Release(ui.Point{X: rx - 280, Y: ry})
	if !s.Layouts.Code.NavigationClosed.Peek() {
		t.Fatalf("dragging A2 past threshold with DragCollapse enabled did not collapse A2 (nav=%v)", s.Layouts.Code.Navigation.Peek())
	}
	if s.Layouts.Code.Navigation.Peek() != 280 {
		t.Fatalf("drag-collapse did not preserve saved A2 width: got %v, want 280", s.Layouts.Code.Navigation.Peek())
	}

	mustClick(t, gt, layoutCopy("zh-Hans", "ResetLayout"))
	got := s.Layouts.Code
	if got.Navigation.Peek() != 280 || got.Tool.Peek() != 340 || got.NavigationClosed.Peek() || got.ToolClosed.Peek() || got.DragCollapse.Peek() {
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
		for _, locale := range []string{"zh-Hans", "en"} {
			for _, width := range []float32{760, 1280} {
				t.Run(fmt.Sprintf("%s/%s/%.0f", p.name, locale, width), func(t *testing.T) {
					d := new(layoutFamily).ensure().Code
					tt := newGalleryTester(t, func() {
						c := ui.Current()
						c.SetTheme(theme.Theme(false))
						renderWindowShell(p.plat, &d)
					}, width, 600)
					tt.SetLocale(locale)
					tt.Frame()

					dividerName := "工具分隔条"
					if locale == "en" {
						dividerName = "Tool divider"
					}
					// Keep inspector open (DragCollapse=false) and slam Tool divider all the way right.
					rail, ok := tt.AccessByRole(ui.RoleSplitter, dividerName)
					if !ok || rail.Offscreen {
						t.Fatalf("missing Tool divider %q: %+v", dividerName, rail)
					}
					titleLabel := shellCopy(locale, "panelRevealInspectorTitle")
					wideTitle, ok := tt.Find(titleLabel)
					if !ok || wideTitle.Empty() {
						t.Fatal("missing inspector title before drag")
					}
					rx, ry := rail.Bounds.X+rail.Bounds.W/2, rail.Bounds.Y+rail.Bounds.H/2
					tt.Press(ui.Point{X: rx, Y: ry}, 0)
					tt.MoveTo(ui.Point{X: width - 4, Y: ry})
					tt.Release(ui.Point{X: width - 4, Y: ry})
					if d.ToolClosed.Peek() {
						t.Fatal("DragCollapse=false unexpectedly closed inspector pane")
					}

					moved, ok := tt.AccessByRole(ui.RoleSplitter, dividerName)
					if !ok || moved.Offscreen || d.Tool.Peek() != 170 || moved.Bounds.X+moved.Bounds.W/2 != width-170-0.5 {
						t.Fatalf("tool limit: width=%v divider=%+v -> %+v", d.Tool.Peek(), rail.Bounds, moved.Bounds)
					}

					// Both tool tabs and Toggle inspector in the header must stay unclipped and clickable by pointer.
					toolTabs := shellToolLabels(locale)
					toggleLabel := shellCopy(locale, "panelRevealTogglePanel")
					b2, ok2 := tt.AccessByRole(ui.RoleButton, toolTabs[1])
					tog, okTog := tt.AccessByRole(ui.RoleButton, toggleLabel)
					toolLeft := width - d.Tool.Peek()
					title, ok := tt.Find(titleLabel)
					first, found := tt.AccessByRole(ui.RoleButton, toolTabs[0])
					if !ok || !found || title.X < toolLeft || title.W < wideTitle.W || !title.Intersect(first.Bounds).Empty() {
						t.Fatalf("narrow inspector title=%+v first tool=%+v", title, first.Bounds)
					}
					if !ok2 || b2.Offscreen || b2.Bounds.X < toolLeft || b2.Bounds.X+b2.Bounds.W > width {
						t.Fatalf("%q clipped after extreme inspector shrink (tool=%.0f): %+v", toolTabs[1], d.Tool.Peek(), b2)
					}
					if !okTog || tog.Offscreen || tog.Bounds.X < toolLeft || tog.Bounds.X+tog.Bounds.W > width {
						t.Fatalf("%q clipped after extreme inspector shrink (tool=%.0f): %+v", toggleLabel, d.Tool.Peek(), tog)
					}
					tt.ClickAt(ui.Point{X: b2.Bounds.X + b2.Bounds.W/2, Y: b2.Bounds.Y + b2.Bounds.H/2})
					if d.ToolID.Peek() != 1 {
						t.Fatalf("clicking %q at extreme inspector shrink did not switch tool: ToolID=%d", toolTabs[1], d.ToolID.Peek())
					}
					tog, _ = tt.AccessByRole(ui.RoleButton, toggleLabel)
					tt.ClickAt(ui.Point{X: tog.Bounds.X + tog.Bounds.W/2, Y: tog.Bounds.Y + tog.Bounds.H/2})
					if !d.ToolClosed.Peek() {
						t.Fatalf("clicking %q at extreme inspector shrink did not collapse inspector pane", toggleLabel)
					}
					tt.Key(0, ui.KeyEnter)
					if d.ToolClosed.Peek() || !tt.Focused(toggleLabel) {
						t.Fatal("inspector toggle lost focus moving between headers")
					}
					tt.Key(0, ui.KeySpace)
					tt.Key(ui.Shift, ui.KeyTab)
					tt.Key(0, ui.KeyEnter)
					if d.ToolClosed.Peek() || !tt.Focused(toolTabs[1]) {
						t.Fatal("opening the inspector from a tool lost its focus")
					}
				})
			}
		}
	}
}

func TestShellLayoutUnmountDuringDrag(t *testing.T) {
	d := newCodeLayoutDemo()
	mounted := ui.NewSignal(true)
	tt := newGalleryTester(t, func() {
		ui.Show(mounted, func() { renderWindowShell(shellPlatformWindows, &d) })
	}, 1280, 720)
	rail, ok := tt.AccessByRole(ui.RoleSplitter, "")
	if !ok {
		t.Fatal("missing navigation divider")
	}
	p := ui.Point{X: rail.Bounds.X + rail.Bounds.W/2, Y: rail.Bounds.Y + rail.Bounds.H/2}
	tt.Press(p, 0)
	p.X += 20
	tt.MoveTo(p)
	if d.Navigation.Peek() != 300 {
		t.Fatalf("dragged width = %v", d.Navigation.Peek())
	}
	mounted.Set(false)
	tt.Frame()
	if d.Navigation.Peek() != 280 || tt.Timers() != 0 {
		t.Fatalf("hidden shell retained width=%v timers=%d", d.Navigation.Peek(), tt.Timers())
	}
	mounted.Set(true)
	tt.Frame()
	p.X += 30
	tt.MoveTo(p)
	tt.Release(p)
	if next, ok := tt.AccessByRole(ui.RoleSplitter, ""); !ok || next.Bounds != rail.Bounds || d.Navigation.Peek() != 280 {
		t.Fatalf("reopening resumed a canceled drag: divider=%v width=%v", next.Bounds, d.Navigation.Peek())
	}
}

func TestShellLayoutCompactWindowControlsAndConversationAlignment(t *testing.T) {
	for _, tc := range []struct {
		code          string
		locale        string
		hasWinButtons bool
	}{
		{"ShellLayout-01", "en", true},
		{"ShellLayout-01", "zh-Hans", true},
		{"ShellLayout-02", "en", false},
		{"ShellLayout-03", "en", false},
	} {
		t.Run(tc.code+"/"+tc.locale, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + tc.code)
			tt := newGalleryTester(t, s.View, 1100, 900)
			tt.SetLocale(tc.locale)
			tt.Frame()

			if _, hasSplitter := tt.AccessByRole(ui.RoleSplitter, ""); hasSplitter {
				t.Fatalf("%s at 1100x900 expected compact presentation without splitters", tc.code)
			}

			minLabel, maxLabel, restoreLabel, closeLabel := "Minimize", "Maximize", "Restore", "Close"
			if tc.locale == "zh-Hans" {
				minLabel, maxLabel, restoreLabel, closeLabel = "最小化", "最大化", "还原", "关闭"
			}

			if tc.hasWinButtons {
				titleText, okTitle := tt.AccessByRole(ui.RoleText, shellCopy(tc.locale, "shellWorkbench"))
				if !okTitle || titleText.Offscreen {
					t.Fatalf("missing compact titlebar text: %+v", titleText)
				}
				var captionBounds [3]ui.Rect
				for i, label := range []string{minLabel, maxLabel, closeLabel} {
					btn, ok := tt.AccessByRole(ui.RoleButton, label)
					if !ok || btn.Offscreen || btn.Disabled || btn.Bounds.W < 40 || btn.Bounds.H < 28 {
						t.Fatalf("compact %s caption button %q not visible/enabled: ok=%v %+v", tc.code, label, ok, btn)
					}
					if btn.Bounds.X < titleText.Bounds.X+titleText.Bounds.W {
						t.Fatalf("compact caption button %q overlapped title text: btn=%+v title=%+v", label, btn.Bounds, titleText.Bounds)
					}
					if btn.Bounds.X+btn.Bounds.W > 1100 {
						t.Fatalf("compact caption button %q escaped viewport: %+v", label, btn.Bounds)
					}
					captionBounds[i] = btn.Bounds
				}
				if !(captionBounds[0].X+captionBounds[0].W <= captionBounds[1].X+0.5 &&
					captionBounds[1].X+captionBounds[1].W <= captionBounds[2].X+0.5) {
					t.Fatalf("caption buttons out of left-to-right order: %+v", captionBounds)
				}

				// Click Maximize off-center inside its hit area -> switches to Restore, then back via keyboard.
				maxHit := ui.Point{X: captionBounds[1].X + 8, Y: captionBounds[1].Y + captionBounds[1].H - 6}
				tt.ClickAt(maxHit)
				tt.Frame()
				restoreBtn, okRestore := tt.AccessByRole(ui.RoleButton, restoreLabel)
				if !okRestore || restoreBtn.Offscreen || restoreBtn.Disabled {
					t.Fatalf("clicking compact %q did not toggle to %q: ok=%v %+v", maxLabel, restoreLabel, okRestore, restoreBtn)
				}
				if !tt.Focused(restoreLabel) {
					t.Fatalf("compact %q did not retain focus after click", restoreLabel)
				}
				tt.Key(0, ui.KeyEnter)
				tt.Frame()
				if btn, ok := tt.AccessByRole(ui.RoleButton, maxLabel); !ok || btn.Disabled {
					t.Fatalf("pressing Enter on compact %q did not restore %q: ok=%v %+v", restoreLabel, maxLabel, ok, btn)
				}

				// Minimize and Close also respond to pointer clicks cleanly without hiding the shell.
				minHit := ui.Point{X: captionBounds[0].X + captionBounds[0].W - 8, Y: captionBounds[0].Y + 6}
				tt.ClickAt(minHit)
				tt.Frame()
				if !tt.Focused(minLabel) {
					t.Fatalf("clicking compact %q did not focus button", minLabel)
				}
				closeHit := ui.Point{X: captionBounds[2].X + 10, Y: captionBounds[2].Y + 8}
				tt.ClickAt(closeHit)
				tt.Frame()
				if !tt.Focused(closeLabel) {
					t.Fatalf("clicking compact %q did not focus button", closeLabel)
				}

				// Toggling Maximize in compact mode survives resize to wide 1440x900 and resets via ResetLayout.
				tt.ClickAt(maxHit)
				tt.Frame()
				if !s.Layouts.Code.Maximized.Peek() {
					t.Fatal("compact Maximize click did not set Maximized state")
				}
				tt.Resize(1440, 900)
				tt.Frame()
				if btn, ok := tt.AccessByRole(ui.RoleButton, restoreLabel); !ok || btn.Offscreen || btn.Disabled {
					t.Fatalf("wide mode did not preserve %q caption button: ok=%v %+v", restoreLabel, ok, btn)
				}
				tt.Resize(1100, 900)
				tt.Frame()
			} else {
				for _, label := range []string{minLabel, maxLabel, closeLabel} {
					if _, ok := tt.AccessByRole(ui.RoleButton, label); ok {
						t.Fatalf("%s unexpectedly rendered Windows caption button %q", tc.code, label)
					}
				}
			}

			// Conversation label must sit top-aligned right below the Tools strip, not sunk to the bottom.
			toolsHeader, okTools := tt.AccessByRole(ui.RoleText, shellCopy(tc.locale, "iconPickerCat_tools"))
			convLabel := shellCopy(tc.locale, "pageTransitionConversation")
			convText, okConv := tt.AccessByRole(ui.RoleText, convLabel)
			if !okTools || !okConv || toolsHeader.Offscreen || convText.Offscreen {
				t.Fatalf("missing compact tools/conversation text: tools=%+v conv=%+v", toolsHeader, convText)
			}
			gapBelowTools := convText.Bounds.Y - (toolsHeader.Bounds.Y + toolsHeader.Bounds.H)
			if gapBelowTools < 0 || gapBelowTools > 48 {
				t.Fatalf("%s compact %q is not top-aligned below Tools header: tools=%+v conv=%+v (gap=%.1f)",
					tc.code, convLabel, toolsHeader.Bounds, convText.Bounds, gapBelowTools)
			}

			// Revealing the floating panel in compact mode must keep Conversation top-aligned and unoccluded.
			mustClick(t, tt, layoutCopy(tc.locale, "ToggleCards"))
			tt.Frame()
			overlayLabel := shellCopy(tc.locale, "foundationSurfaceOverlay")
			overlayText, okOverlay := tt.AccessByRole(ui.RoleText, overlayLabel)
			convAfter, okConvAfter := tt.AccessByRole(ui.RoleText, convLabel)
			if !okOverlay || !okConvAfter || overlayText.Offscreen || convAfter.Offscreen {
				t.Fatalf("missing compact overlay/conversation after ToggleCards: overlay=%+v conv=%+v", overlayText, convAfter)
			}
			if overlayText.Bounds.Y < convAfter.Bounds.Y+convAfter.Bounds.H {
				t.Fatalf("%s compact floating panel overlapped top-aligned %q: conv=%+v overlay=%+v",
					tc.code, convLabel, convAfter.Bounds, overlayText.Bounds)
			}
		})
	}
}
