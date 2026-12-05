package split_test

import (
	"fmt"
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/split"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func almostEq(a, b float32) bool {
	return math.Abs(float64(a-b)) <= 1.0
}

func TestShellRightWingGeometryBoundsAndReset(t *testing.T) {
	navW, toolW := float32(260), float32(340)
	navClosed, toolClosed := false, false
	navCollapsed, toolCollapsed := 0, 0
	var a1, a2, b1, c1, c2 ui.Handle
	var bA1, bA2, bB1, bC1, bC2 ui.Rect

	tt := ui.NewTesterWith(func(c *ui.Context) {
		theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		w, _ := c.Size()
		c.Key("rw-shell")
		split.ShellLayout(c, split.ShellLayoutOptions{
			Width:                w,
			RailWidth:            52,
			HeaderHeight:         38,
			CardsMaxWidth:        280,
			NavigationWidth:      &navW,
			ToolWidth:            &toolW,
			NavigationReset:      260,
			ToolReset:            340,
			NavigationMin:        220,
			NavigationMax:        420,
			NavigationMaxRatio:   0.35,
			ToolMin:              280,
			ToolMax:              800,
			ToolMaxRatio:         0.55,
			ConversationMin:      420,
			DragCollapse:         false,
			OnNavigationCollapse: func() { navCollapsed++; navClosed = true },
			OnToolCollapse:       func() { toolCollapsed++; toolClosed = true },
			NavigationClosed:     navClosed,
			ToolClosed:           toolClosed,
			CardsClosed:          true,
			ReduceMotion:         true,
		}, split.ShellLayoutSlots{
			NavigationRail: func() { ui.Box(c).Fill().Bind(&a1) },
			Navigation:     func() { ui.Box(c).Fill().Bind(&a2) },
			Conversation:   func() { ui.Box(c).Fill().Bind(&b1) },
			Tool:           func() { ui.Box(c).Fill().Bind(&c1) },
			ToolSwitch:     func() { ui.Box(c).Fill().Bind(&c2) },
		}).FillHeight()

		bA1 = a1.Bounds(c)
		bA2 = a2.Bounds(c)
		bB1 = b1.Bounds(c)
		bC1 = c1.Bounds(c)
		bC2 = c2.Bounds(c)
	}, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()
	tt.Frame()

	// A1 and A2 both span full window height (Y == 0, H == 900).
	if bA1.Y != 0 || bA1.H != 900 || !almostEq(bA1.W+1, 52) {
		t.Fatalf("A1 geometry wrong: %+v", bA1)
	}
	if bA2.Y != 0 || bA2.H != 900 || !almostEq(bA2.X, 52) || !almostEq(bA2.W, 260) {
		t.Fatalf("A2 must span full height at X=52 W=260: %+v", bA2)
	}
	// Right-wing header spans B1 + C1 starting right after A2's 1-DIP seam.
	if bC2.Y != 0 || !almostEq(bC2.H+1, 38) || !almostEq(bC2.X, 52+260+1) || !almostEq(bC2.X+bC2.W, 1440) {
		t.Fatalf("Right-wing header geometry wrong: %+v", bC2)
	}
	// B1 and C1 start at Y == 38 beneath the right-wing header.
	if bB1.Y != 38 || bB1.H != 900-38 || !almostEq(bB1.X, 52+260+1) {
		t.Fatalf("B1 geometry wrong: %+v", bB1)
	}
	if bC1.Y != 38 || bC1.H != 900-38 || !almostEq(bC1.W, 340) || !almostEq(bC1.X+bC1.W, 1440) {
		t.Fatalf("C1 geometry wrong: %+v", bC1)
	}

	// Drag A2 far right -> clamps strictly at NavigationMax (420), overshoot holds steady.
	a2SeamX := float32(52 + 260)
	tt.Press(a2SeamX, 300)
	tt.Move(a2SeamX+300, 300)
	tt.Frame()
	if !almostEq(navW, 420) {
		t.Fatalf("A2 did not clamp to max 420: got %v", navW)
	}
	// Moving back 40 DIP inside overshoot (pointer still right of 420) keeps A2 at 420.
	tt.Move(a2SeamX+260, 300)
	tt.Frame()
	if !almostEq(navW, 420) {
		t.Fatalf("A2 drifted while still in overshoot past max: got %v", navW)
	}
	tt.Release(a2SeamX+260, 300)
	tt.Frame()

	// Drag A2 far left with DragCollapse=false -> clamps strictly at 220 and does NOT collapse.
	a2SeamX = float32(52 + navW)
	tt.Press(a2SeamX, 300)
	tt.Move(10, 300)
	tt.Frame()
	tt.Release(10, 300)
	tt.Frame()
	if !almostEq(navW, 220) || navCollapsed != 0 || navClosed {
		t.Fatalf("A2 min-clamp failed with DragCollapse=false: navW=%v collapsed=%d closed=%v", navW, navCollapsed, navClosed)
	}

	// Double-click A2 divider resets to 260.
	a2SeamX = float32(52 + navW)
	tt.ClickAt(a2SeamX, 300)
	tt.ClickAt(a2SeamX, 300)
	tt.Frame()
	if !almostEq(navW, 260) {
		t.Fatalf("A2 double-click reset = %v, want 260", navW)
	}

	// Drag C1 far left -> protects B1 >= 420 (workspace 1388 - 2 dividers - 260 A2 - 420 B1 = 706).
	c1SeamX := bC1.X - 1
	tt.Press(c1SeamX, 300)
	tt.Move(200, 300)
	tt.Frame()
	tt.Release(200, 300)
	tt.Frame()
	if !almostEq(toolW, 706) || bB1.W < 419.5 {
		t.Fatalf("C1 drag did not protect B1 >= 420: toolW=%v B1.W=%v", toolW, bB1.W)
	}

	// Drag C1 far right with DragCollapse=false -> clamps strictly at 280 and does NOT collapse.
	c1SeamX = bC1.X - 1
	tt.Press(c1SeamX, 300)
	tt.Move(1430, 300)
	tt.Frame()
	tt.Release(1430, 300)
	tt.Frame()
	if !almostEq(toolW, 280) || toolCollapsed != 0 || toolClosed {
		t.Fatalf("C1 min-clamp failed with DragCollapse=false: toolW=%v collapsed=%d closed=%v", toolW, toolCollapsed, toolClosed)
	}

	// Double-click C1 divider resets to 340.
	c1SeamX = bC1.X - 1
	tt.ClickAt(c1SeamX, 300)
	tt.ClickAt(c1SeamX, 300)
	tt.Frame()
	if !almostEq(toolW, 340) {
		t.Fatalf("C1 double-click reset = %v, want 340", toolW)
	}

	// Narrow window protects B1 >= 420 without mutating saved widths, then restores on widen.
	navW, toolW = 380, 420
	tt.Frame()
	tt.SetSize(960, 900)
	tt.Frame()
	tt.Frame()
	if bB1.W < 419.5 {
		t.Fatalf("narrow window failed to protect B1 >= 420: B1=%+v A2=%+v C1=%+v", bB1, bA2, bC1)
	}
	if navW != 380 || toolW != 420 {
		t.Fatalf("narrow window mutated saved widths: navW=%v toolW=%v", navW, toolW)
	}
	tt.SetSize(1440, 900)
	tt.Frame()
	tt.Frame()
	if !almostEq(bA2.W, 380) || !almostEq(bC1.W, 420) {
		t.Fatalf("widening did not restore saved widths: A2=%+v C1=%+v", bA2, bC1)
	}

	// Closing A2 expands Right-Wing header flush to A1 without breaking C1.
	navClosed = true
	tt.Frame()
	if !almostEq(bC2.X, 52) || !almostEq(bC2.X+bC2.W, 1440) {
		t.Fatalf("closing A2 did not extend Right-Wing header flush to A1: C2=%+v", bC2)
	}
	// Closing C1 keeps Right-Wing header anchored across the full right wing.
	toolClosed = true
	tt.Frame()
	if !almostEq(bB1.X, 52) || !almostEq(bB1.W, 1440-52) || !almostEq(bC2.X, 52) {
		t.Fatalf("closing both sidebars gave B1=%+v C2=%+v", bB1, bC2)
	}
}

func TestShellRightWingDragCollapseOptIn(t *testing.T) {
	navW, toolW := float32(280), float32(360)
	navClosed, toolClosed := false, false
	navCollapsed, toolCollapsed := 0, 0
	var c1 ui.Handle
	var bC1 ui.Rect

	tt := ui.NewTesterWith(func(c *ui.Context) {
		theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		w, _ := c.Size()
		c.Key("rw-collapse")
		split.ShellLayout(c, split.ShellLayoutOptions{
			Width:                w,
			RailWidth:            52,
			HeaderHeight:         38,
			NavigationWidth:      &navW,
			ToolWidth:            &toolW,
			NavigationReset:      260,
			ToolReset:            340,
			NavigationMin:        220,
			NavigationMax:        420,
			NavigationMaxRatio:   0.35,
			ToolMin:              280,
			ToolMax:              800,
			ToolMaxRatio:         0.55,
			ConversationMin:      420,
			DragCollapse:         true,
			OnNavigationCollapse: func() { navCollapsed++; navClosed = true },
			OnToolCollapse:       func() { toolCollapsed++; toolClosed = true },
			NavigationClosed:     navClosed,
			ToolClosed:           toolClosed,
			CardsClosed:          true,
			ReduceMotion:         true,
		}, split.ShellLayoutSlots{
			Tool: func() { ui.Box(c).Fill().Bind(&c1) },
		}).FillHeight()
		bC1 = c1.Bounds(c)
	}, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()
	tt.Frame()

	// Drag A2 past threshold (132), then drag back right of threshold before releasing -> must NOT collapse.
	startX := float32(52 + 280)
	tt.Press(startX, 300)
	tt.Move(52+100, 300)
	tt.Frame()
	tt.Move(52+230, 300)
	tt.Frame()
	tt.Release(52+230, 300)
	tt.Frame()
	if navCollapsed != 0 || navClosed || !almostEq(navW, 230) {
		t.Fatalf("cancelled A2 collapse misbehaved: collapsed=%d closed=%v navW=%v", navCollapsed, navClosed, navW)
	}

	// Reset A2 to 280, advance past double-click window, then drag far left past threshold and release -> collapses AND restores pre-drag 280!
	navW = 280
	tt.Advance(time.Second)
	tt.Frame()
	startX = float32(52 + 280)
	tt.Press(startX, 300)
	tt.Move(52+90, 300)
	tt.Frame()
	tt.Release(52+90, 300)
	tt.Frame()
	if navCollapsed != 1 || !navClosed {
		t.Fatalf("A2 drag-collapse did not trigger: collapsed=%d closed=%v", navCollapsed, navClosed)
	}
	if !almostEq(navW, 280) {
		t.Fatalf("A2 drag-collapse did not restore pre-drag width 280: got %v", navW)
	}

	// Drag C1 far right past threshold and release -> collapses AND restores pre-drag 360!
	c1StartX := bC1.X - 1
	tt.Press(c1StartX, 300)
	tt.Move(1440-100, 300)
	tt.Frame()
	tt.Release(1440-100, 300)
	tt.Frame()
	if toolCollapsed != 1 || !toolClosed {
		t.Fatalf("C1 drag-collapse did not trigger: collapsed=%d closed=%v", toolCollapsed, toolClosed)
	}
	if !almostEq(toolW, 360) {
		t.Fatalf("C1 drag-collapse did not restore pre-drag width 360: got %v", toolW)
	}
}

func TestShellRightWingHairlineTJunctions(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{
		theme.AppearanceLight,
		theme.AppearanceDark,
		theme.AppearanceBlack,
	} {
		t.Run(fmt.Sprintf("%s", mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tok := app.Tokens()
			navW, toolW := float32(260), float32(340)
			tt := ui.NewTesterWith(func(c *ui.Context) {
				theme.Adopt(c, app)
				c.Key("rw-pixels")
				split.ShellLayout(c, split.ShellLayoutOptions{
					Width:              1200,
					RailWidth:          52,
					HeaderHeight:       38,
					NavigationWidth:    &navW,
					ToolWidth:          &toolW,
					NavigationMin:      220,
					NavigationMax:      420,
					NavigationMaxRatio: 0.35,
					ToolMin:            280,
					ToolMax:            800,
					ToolMaxRatio:       0.55,
					ConversationMin:    420,
					CardsClosed:        true,
					ReduceMotion:       true,
				}, split.ShellLayoutSlots{
					NavigationRail: func() { ui.Box(c).Fill().Background(tok.Surface.Canvas) },
					Navigation:     func() { ui.Box(c).Fill().Background(tok.Surface.Canvas) },
					Conversation:   func() { ui.Box(c).Fill().Background(tok.Surface.Canvas) },
					Tool:           func() { ui.Box(c).Fill().Background(tok.Surface.Canvas) },
					ToolSwitch:     func() { ui.Box(c).Fill().Background(tok.Surface.Canvas) },
				}).FillHeight()
			}, 1200, 400, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.Frame()
			img := tt.Image()

			seamToken := tok.Border.Hairline
			if mode == theme.AppearanceLight {
				seamToken = tok.Border.Subtle
			}
			hairline := theme.Composite(seamToken, tok.Surface.Canvas)
			wantLine := color.RGBA{hairline.R, hairline.G, hairline.B, 255}
			canvas := theme.Composite(tok.Surface.Canvas, tok.Surface.Canvas)
			wantCanvas := color.RGBA{canvas.R, canvas.G, canvas.B, 255}

			a2Seam := 52 + 260
			c1Seam := 1200 - 340 - 1

			for _, pt := range [][2]int{
				{51, 10},         // A1 right hairline at top
				{51, 200},        // A1 right hairline mid
				{a2Seam, 10},     // A2 right hairline reaches top edge (Y=0..H)
				{a2Seam, 37},     // T-junction corner
				{a2Seam + 1, 37}, // Right-wing header bottom starts immediately with zero notch
				{c1Seam, 37},     // Right-wing header bottom above C1 seam
				{c1Seam, 38},     // C1 seam starts cleanly right below header
				{c1Seam, 200},    // C1 seam mid
			} {
				got := img.RGBAAt(pt[0], pt[1])
				if max(absChannel(got.R, wantLine.R), absChannel(got.G, wantLine.G), absChannel(got.B, wantLine.B)) > 1 || got.A != wantLine.A {
					t.Fatalf("expected hairline at %v: got=%v want=%v", pt, got, wantLine)
				}
			}

			// Inside the 38-DIP header above C1 seam, there must be NO vertical divider line.
			gotHeader := img.RGBAAt(c1Seam, 18)
			if max(absChannel(gotHeader.R, wantCanvas.R), absChannel(gotHeader.G, wantCanvas.G), absChannel(gotHeader.B, wantCanvas.B)) > 1 {
				t.Fatalf("unexpected vertical line inside right-wing header above C1 seam at (%d,18): got=%v want=%v", c1Seam, gotHeader, wantCanvas)
			}
		})
	}
}

func TestShellRightWingSinglePaneKeepsC2ReachableAndPreservesIdentities(t *testing.T) {
	navW, toolW := float32(260), float32(340)
	pane := split.WorkbenchAll
	var identities, original [6]*int
	first := true
	c2Clicks := 0
	var c2Handle, a2Handle ui.Handle
	var c2Bounds, a2Bounds ui.Rect

	tt := ui.NewTesterWith(func(c *ui.Context) {
		theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		w, _ := c.Size()
		slot := func(i int) func() {
			return func() { identities[i] = ui.Local(ui.Box(c), "rw-id", func() int { return i }) }
		}
		c.Key("rw-single-pane")
		split.ShellLayout(c, split.ShellLayoutOptions{
			Width:              w,
			RailWidth:          52,
			HeaderHeight:       38,
			NavigationWidth:    &navW,
			ToolWidth:          &toolW,
			NavigationMin:      220,
			NavigationMax:      420,
			NavigationMaxRatio: 0.35,
			ToolMin:            280,
			ToolMax:            800,
			ToolMaxRatio:       0.55,
			ConversationMin:    420,
			Pane:               pane,
			ReduceMotion:       true,
		}, split.ShellLayoutSlots{
			NavigationRail: slot(0),
			Navigation:     func() { slot(1)(); ui.Box(c).Fill().Bind(&a2Handle) },
			Conversation:   slot(2),
			Cards:          slot(3),
			Tool:           slot(4),
			ToolSwitch: func() {
				slot(5)()
				ui.Button(c, "C2 Action").Bind(&c2Handle).OnClick(func() { c2Clicks++ })
			},
		}).FillHeight()
		c2Bounds = c2Handle.Bounds(c)
		a2Bounds = a2Handle.Bounds(c)
		if first {
			original, first = identities, false
		}
	}, 1280, 720, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()

	for i, p := range []split.WorkbenchPane{
		split.WorkbenchNavigation,
		split.WorkbenchConversation,
		split.WorkbenchTool,
		split.WorkbenchAll,
	} {
		pane = p
		tt.Frame()
		if identities != original {
			t.Fatalf("pane %v reparented slot identities: got %v want %v", p, identities, original)
		}
		if err := tt.Click("C2 Action"); err != nil {
			t.Fatalf("C2 Action unreachable in pane %v (bounds=%+v): %v", p, c2Bounds, err)
		}
		tt.Frame()
		if c2Clicks != i+1 {
			t.Fatalf("C2 click count in pane %v = %d, want %d", p, c2Clicks, i+1)
		}
		if p == split.WorkbenchNavigation && a2Bounds.Y < 37.5 {
			t.Fatalf("single-pane WorkbenchNavigation overlapped C2 header: A2=%+v C2=%+v", a2Bounds, c2Bounds)
		}
	}
}

func TestShellRightWingAndBoundedWorkbenchAnimateReveal(t *testing.T) {
	for _, tc := range []struct {
		name      string
		rightWing bool
	}{
		{"right-wing", true},
		{"bounded-workbench", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			navW, toolW := float32(260), float32(340)
			navClosed, toolClosed := false, false
			var b1 ui.Handle
			var bB1 ui.Rect

			tt := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
				w, _ := c.Size()
				c.Key("anim-shell")
				if tc.rightWing {
					split.ShellLayout(c, split.ShellLayoutOptions{
						Width:            w,
						RailWidth:        52,
						HeaderHeight:     38,
						NavigationWidth:  &navW,
						ToolWidth:        &toolW,
						NavigationMin:    220,
						NavigationMax:    420,
						ToolMin:          280,
						ToolMax:          800,
						ConversationMin:  420,
						NavigationClosed: navClosed,
						ToolClosed:       toolClosed,
					}, split.ShellLayoutSlots{
						Conversation: func() { ui.Box(c).Fill().Bind(&b1) },
					}).FillHeight()
				} else {
					split.WorkbenchLayout(c, split.WorkbenchLayoutOptions{
						Width:            w,
						NavigationWidth:  &navW,
						ToolWidth:        &toolW,
						NavigationMin:    220,
						NavigationMax:    420,
						ToolMin:          280,
						ToolMax:          800,
						ConversationMin:  420,
						NavigationClosed: navClosed,
						ToolClosed:       toolClosed,
					}, func() {}, func() { ui.Box(c).Fill().Bind(&b1) }, func() {}).FillHeight()
				}
				bB1 = b1.Bounds(c)
			}, 1440, 900)
			tt.Frame()
			tt.Frame()
			initBW := bB1.W

			// Close A2 and advance 60ms -> B1 must grow strictly between initial and fully-closed width.
			navClosed = true
			tt.Frame()
			if !tt.FramePending() {
				t.Fatal("closing A2 did not start reveal animation")
			}
			tt.Advance(60 * time.Millisecond)
			tt.Frame()
			closedTargetBW := initBW + navW + 1
			if !(bB1.W > initBW+1 && bB1.W < closedTargetBW-1) {
				t.Fatalf("A2 close skipped reveal animation at 60ms: B1.W=%v (init=%v target=%v)", bB1.W, initBW, closedTargetBW)
			}

			// Reverse mid-flight -> reopen A2 and settle cleanly back to initBW.
			midBW := bB1.W
			navClosed = false
			tt.Frame()
			tt.Advance(50 * time.Millisecond)
			tt.Frame()
			if !(bB1.W < midBW && bB1.W > initBW) {
				t.Fatalf("A2 mid-flight reversal failed: mid=%v now=%v init=%v", midBW, bB1.W, initBW)
			}
			tt.Advance(400 * time.Millisecond)
			tt.Frame()
			if !almostEq(bB1.W, initBW) {
				t.Fatalf("A2 did not settle back to initial B1.W=%v: got %v", initBW, bB1.W)
			}

			// Start closing C1 and focus navigation divider via Tab -> must snap cleanly.
			toolClosed = true
			tt.Frame()
			tt.Advance(40 * time.Millisecond)
			tt.Frame()
			c1ClosedTargetBW := initBW + toolW + 1
			if !(bB1.W > initBW+1 && bB1.W < c1ClosedTargetBW-1) {
				t.Fatalf("C1 close skipped reveal animation at 40ms: B1.W=%v (init=%v target=%v)", bB1.W, initBW, c1ClosedTargetBW)
			}
			tt.Key(0, ui.KeyTab)
			tt.Frame()
			if !almostEq(bB1.W, c1ClosedTargetBW) {
				t.Fatalf("focusing divider via Tab did not snap active C1 close: B1.W=%v want %v", bB1.W, c1ClosedTargetBW)
			}
		})
	}
}

func TestShellRightWingCompressedEdgeCasesAndDisabledGuard(t *testing.T) {
	t.Run("compressed outward drag never collapses or clobbers preference", func(t *testing.T) {
		navW, toolW := float32(260), float32(340)
		collapsed := 0
		var a2 ui.Handle
		var bA2 ui.Rect

		// workspace = 520, usable = 518, B1=420, C1=40 -> A2 squeezed to 58 (< default collapse threshold 132).
		tt := ui.NewTesterWith(func(c *ui.Context) {
			theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			w, _ := c.Size()
			c.Key("rw-tight")
			split.ShellLayout(c, split.ShellLayoutOptions{
				Width:                w,
				RailWidth:            52,
				HeaderHeight:         38,
				NavigationWidth:      &navW,
				ToolWidth:            &toolW,
				NavigationReset:      260,
				ToolReset:            340,
				NavigationMin:        220,
				NavigationMax:        420,
				NavigationMaxRatio:   0.35,
				ToolMin:              280,
				ToolMax:              800,
				ToolMaxRatio:         0.55,
				ConversationMin:      420,
				DragCollapse:         true,
				OnNavigationCollapse: func() { collapsed++ },
				ReduceMotion:         true,
			}, split.ShellLayoutSlots{
				Navigation: func() { ui.Box(c).Fill().Bind(&a2) },
			}).FillHeight()
			bA2 = a2.Bounds(c)
		}, 572, 600, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.Frame()
		tt.Frame()
		if !almostEq(bA2.W, 58) {
			t.Fatalf("expected squeezed A2.W=58, got %v", bA2.W)
		}

		// Outward drag (+10) on compressed A2 must NOT arm collapse and must NOT clobber saved navW=260.
		seamX := 52 + bA2.W
		tt.Press(seamX, 300)
		tt.Move(seamX+10, 300)
		tt.Frame()
		tt.Release(seamX+10, 300)
		tt.Frame()
		if collapsed != 0 || navW != 260 {
			t.Fatalf("outward drag on squeezed A2 misbehaved: collapsed=%d navW=%v", collapsed, navW)
		}

		// Double-clicking reset in narrow window (where ratio cap < 260) still sets saved preference to 260.
		navW = 300
		tt.Advance(time.Second)
		tt.Frame()
		tt.ClickAt(seamX, 300)
		tt.ClickAt(seamX, 300)
		tt.Frame()
		if navW != 260 {
			t.Fatalf("narrow-window double-click reset = %v, want 260", navW)
		}
	})

	t.Run("disabled shell ignores divider drag and collapse", func(t *testing.T) {
		navW, toolW := float32(260), float32(340)
		disabled := false
		collapsed := 0
		tt := ui.NewTesterWith(func(c *ui.Context) {
			theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			c.Key("rw-disabled")
			split.ShellLayout(c, split.ShellLayoutOptions{
				Width:                1200,
				RailWidth:            52,
				HeaderHeight:         38,
				NavigationWidth:      &navW,
				ToolWidth:            &toolW,
				NavigationMin:        220,
				NavigationMax:        420,
				ToolMin:              280,
				ToolMax:              800,
				ConversationMin:      420,
				DragCollapse:         true,
				OnNavigationCollapse: func() { collapsed++ },
				ReduceMotion:         true,
			}, split.ShellLayoutSlots{}).FillHeight().Disabled(disabled)
		}, 1200, 600, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.Frame()

		disabled = true
		tt.Frame()
		tt.Frame()
		seamX := float32(52 + 260)
		tt.Press(seamX, 300)
		tt.Move(60, 300)
		tt.Frame()
		tt.Release(60, 300)
		tt.Frame()
		if navW != 260 || collapsed != 0 {
			t.Fatalf("disabled shell processed divider input: navW=%v collapsed=%d", navW, collapsed)
		}
	})

	t.Run("extreme finite NavigationMin preserves native min width", func(t *testing.T) {
		navW, toolW := float32(260), float32(340)
		var a2, b1 ui.Handle
		var bA2, bB1 ui.Rect
		tt := ui.NewTesterWith(func(c *ui.Context) {
			theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			c.Key("rw-huge-min")
			split.ShellLayout(c, split.ShellLayoutOptions{
				Width:           1052,
				RailWidth:       52,
				HeaderHeight:    38,
				NavigationWidth: &navW,
				ToolWidth:       &toolW,
				NavigationMin:   1e30,
				ConversationMin: 420,
				ToolClosed:      true,
				ReduceMotion:    true,
			}, split.ShellLayoutSlots{
				Navigation:   func() { ui.Box(c).Fill().Bind(&a2) },
				Conversation: func() { ui.Box(c).Fill().Bind(&b1) },
			}).FillHeight()
			bA2, bB1 = a2.Bounds(c), b1.Bounds(c)
		}, 1052, 600, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.Frame()
		if bA2.W < 40 || bB1.W < 420 {
			t.Fatalf("extreme finite NavigationMin broke bounds: A2=%+v B1=%+v", bA2, bB1)
		}
	})
}

func TestShellLateDisabledReenableRestoresDividers(t *testing.T) {
	navW, toolW := float32(260), float32(340)
	lateDisabled := false
	builds := 0
	tt := ui.NewTesterWith(func(c *ui.Context) {
		builds++
		theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		parent := ui.Box(c).Fill()
		parent.Children(func() {
			c.Key("rw-late-disabled")
			split.ShellLayout(c, split.ShellLayoutOptions{
				Width:           1200,
				NavigationWidth: &navW,
				ToolWidth:       &toolW,
				ReduceMotion:    true,
			}, split.ShellLayoutSlots{}).FillHeight()
		})
		if lateDisabled {
			parent.Disabled(true)
		}
	}, 1200, 600, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()

	for _, name := range []string{"Navigation divider", "Tool divider"} {
		if _, ok := tt.AccessByRole(ui.RoleSplitter, name); !ok {
			t.Fatalf("initial shell missing %q", name)
		}
	}

	// Disable parent after Children: watch schedules one rebuild to unmount splitters, then settles.
	lateDisabled = true
	before := builds
	tt.Frame()
	if builds-before != 2 || tt.FramePending() {
		t.Fatalf("late disable expected 2 builds then idle: builds=%d pending=%v", builds-before, tt.FramePending())
	}
	for _, name := range []string{"Navigation divider", "Tool divider"} {
		if _, ok := tt.AccessByRole(ui.RoleSplitter, name); ok {
			t.Fatalf("disabled shell still exposed %q", name)
		}
	}

	// Re-enable parent: a single host update must schedule the follow-up rebuild
	// and restore both focusable splitters without an extra manual frame.
	lateDisabled = false
	before = builds
	tt.Frame()
	if builds-before != 2 || tt.FramePending() {
		t.Fatalf("re-enable expected 2 builds then idle: builds=%d pending=%v", builds-before, tt.FramePending())
	}
	for _, name := range []string{"Navigation divider", "Tool divider"} {
		node, ok := tt.AccessByRole(ui.RoleSplitter, name)
		if !ok || node.Offscreen {
			t.Fatalf("re-enabled shell failed to restore %q: %+v", name, node)
		}
	}

	// Verify restored divider accepts pointer drag immediately.
	tt.Press(52+260, 300)
	tt.Move(52+280, 300)
	tt.Release(52+280, 300)
	if navW != 280 {
		t.Fatalf("restored divider did not resize A2: got %v, want 280", navW)
	}
}
