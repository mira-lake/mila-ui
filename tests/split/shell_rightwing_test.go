package split_test

import (
	"fmt"
	"image/color"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/split"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func almostEq(a, b float32) bool {
	return math.Abs(float64(a-b)) <= 1.0
}

func TestShellRightWingGeometryBoundsAndReset(t *testing.T) {
	navW := ui.NewSignal(float32(260))
	toolW := ui.NewSignal(float32(340))
	navClosed := ui.NewSignal(false)
	toolClosed := ui.NewSignal(false)
	navCollapsed, toolCollapsed := 0, 0
	var a1, a2, b1, c1, c2 ui.Element

	h := testkit.New(t, func() {
		size := ui.Current().Size()
		split.ShellLayout(split.ShellLayoutOptions{
			WidthFunc:            func() float32 { return size.Get().Width },
			RailWidth:            52,
			HeaderHeight:         38,
			CardsMaxWidth:        280,
			NavigationWidth:      navW,
			ToolWidth:            toolW,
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
			OnNavigationCollapse: func() { navCollapsed++; navClosed.Set(true) },
			OnToolCollapse:       func() { toolCollapsed++; toolClosed.Set(true) },
			NavigationClosedFunc: navClosed.Get,
			ToolClosedFunc:       toolClosed.Get,
			CardsClosed:          true,
			ReduceMotion:         true,
		}, split.ShellLayoutSlots{
			NavigationRail: func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&a1) },
			Navigation:     func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&a2) },
			Conversation:   func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&b1) },
			Tool:           func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&c1) },
			ToolSwitch:     func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&c2) },
		}).Key("rw-shell").Style(s.Height(s.Fill))
	}, testkit.WithSize(1440, 900), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.Frame()

	bA1, bA2, bB1, bC1, bC2 := a1.Bounds(), a2.Bounds(), b1.Bounds(), c1.Bounds(), c2.Bounds()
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
	h.Press(ui.Point{X: a2SeamX, Y: 300}, 0)
	h.MoveTo(ui.Point{X: a2SeamX + 300, Y: 300})
	h.Frame()
	if !almostEq(navW.Peek(), 420) {
		t.Fatalf("A2 did not clamp to max 420: got %v", navW.Peek())
	}
	// Moving back 40 DIP inside overshoot (pointer still right of 420) keeps A2 at 420.
	h.MoveTo(ui.Point{X: a2SeamX + 260, Y: 300})
	h.Frame()
	if !almostEq(navW.Peek(), 420) {
		t.Fatalf("A2 drifted while still in overshoot past max: got %v", navW.Peek())
	}
	h.Release(ui.Point{X: a2SeamX + 260, Y: 300})
	h.Frame()

	// Drag A2 far left with DragCollapse=false -> clamps strictly at 220 and does NOT collapse.
	a2SeamX = float32(52 + navW.Peek())
	h.Press(ui.Point{X: a2SeamX, Y: 300}, 0)
	h.MoveTo(ui.Point{X: 10, Y: 300})
	h.Frame()
	h.Release(ui.Point{X: 10, Y: 300})
	h.Frame()
	if !almostEq(navW.Peek(), 220) || navCollapsed != 0 || navClosed.Peek() {
		t.Fatalf("A2 min-clamp failed with DragCollapse=false: navW=%v collapsed=%d closed=%v", navW.Peek(), navCollapsed, navClosed.Peek())
	}

	// Double-click A2 divider resets to 260.
	a2SeamX = float32(52 + navW.Peek())
	h.ClickCount(ui.Point{X: a2SeamX, Y: 300}, 2)
	h.Frame()
	if !almostEq(navW.Peek(), 260) {
		t.Fatalf("A2 double-click reset = %v, want 260", navW.Peek())
	}

	// Drag C1 far left -> protects B1 >= 420 (workspace 1388 - 2 dividers - 260 A2 - 420 B1 = 706).
	c1SeamX := c1.Bounds().X - 1
	h.Press(ui.Point{X: c1SeamX, Y: 300}, 0)
	h.MoveTo(ui.Point{X: 200, Y: 300})
	h.Frame()
	h.Release(ui.Point{X: 200, Y: 300})
	h.Frame()
	if !almostEq(toolW.Peek(), 706) || b1.Bounds().W < 419.5 {
		t.Fatalf("C1 drag did not protect B1 >= 420: toolW=%v B1.W=%v", toolW.Peek(), b1.Bounds().W)
	}

	// Drag C1 far right with DragCollapse=false -> clamps strictly at 280 and does NOT collapse.
	c1SeamX = c1.Bounds().X - 1
	h.Press(ui.Point{X: c1SeamX, Y: 300}, 0)
	h.MoveTo(ui.Point{X: 1430, Y: 300})
	h.Frame()
	h.Release(ui.Point{X: 1430, Y: 300})
	h.Frame()
	if !almostEq(toolW.Peek(), 280) || toolCollapsed != 0 || toolClosed.Peek() {
		t.Fatalf("C1 min-clamp failed with DragCollapse=false: toolW=%v collapsed=%d closed=%v", toolW.Peek(), toolCollapsed, toolClosed.Peek())
	}

	// Double-click C1 divider resets to 340.
	c1SeamX = c1.Bounds().X - 1
	h.ClickCount(ui.Point{X: c1SeamX, Y: 300}, 2)
	h.Frame()
	if !almostEq(toolW.Peek(), 340) {
		t.Fatalf("C1 double-click reset = %v, want 340", toolW.Peek())
	}

	// Narrow window protects B1 >= 420 without mutating saved widths, then restores on widen.
	navW.Set(380)
	toolW.Set(420)
	h.Frame()
	h.Resize(960, 900)
	h.Frame()
	if b1.Bounds().W < 419.5 {
		t.Fatalf("narrow window failed to protect B1 >= 420: B1=%+v A2=%+v C1=%+v", b1.Bounds(), a2.Bounds(), c1.Bounds())
	}
	if navW.Peek() != 380 || toolW.Peek() != 420 {
		t.Fatalf("narrow window mutated saved widths: navW=%v toolW=%v", navW.Peek(), toolW.Peek())
	}
	h.Resize(1440, 900)
	h.Frame()
	if !almostEq(a2.Bounds().W, 380) || !almostEq(c1.Bounds().W, 420) {
		t.Fatalf("widening did not restore saved widths: A2=%+v C1=%+v", a2.Bounds(), c1.Bounds())
	}

	// Closing A2 expands Right-Wing header flush to A1 without breaking C1.
	navClosed.Set(true)
	h.Frame()
	bC2 = c2.Bounds()
	if !almostEq(bC2.X, 52) || !almostEq(bC2.X+bC2.W, 1440) {
		t.Fatalf("closing A2 did not extend Right-Wing header flush to A1: C2=%+v", bC2)
	}
	// Closing C1 keeps Right-Wing header anchored across the full right wing.
	toolClosed.Set(true)
	h.Frame()
	bB1, bC2 = b1.Bounds(), c2.Bounds()
	if !almostEq(bB1.X, 52) || !almostEq(bB1.W, 1440-52) || !almostEq(bC2.X, 52) {
		t.Fatalf("closing both sidebars gave B1=%+v C2=%+v", bB1, bC2)
	}
}

func TestShellRightWingDragCollapseOptIn(t *testing.T) {
	navW := ui.NewSignal(float32(280))
	toolW := ui.NewSignal(float32(360))
	navClosed := ui.NewSignal(false)
	toolClosed := ui.NewSignal(false)
	navCollapsed, toolCollapsed := 0, 0
	var c1 ui.Element

	h := testkit.New(t, func() {
		size := ui.Current().Size()
		split.ShellLayout(split.ShellLayoutOptions{
			WidthFunc:            func() float32 { return size.Get().Width },
			RailWidth:            52,
			HeaderHeight:         38,
			NavigationWidth:      navW,
			ToolWidth:            toolW,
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
			OnNavigationCollapse: func() { navCollapsed++; navClosed.Set(true) },
			OnToolCollapse:       func() { toolCollapsed++; toolClosed.Set(true) },
			NavigationClosedFunc: navClosed.Get,
			ToolClosedFunc:       toolClosed.Get,
			CardsClosed:          true,
			ReduceMotion:         true,
		}, split.ShellLayoutSlots{
			Tool: func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&c1) },
		}).Key("rw-collapse").Style(s.Height(s.Fill))
	}, testkit.WithSize(1440, 900), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.Frame()

	// Drag A2 past threshold (132), then drag back right of threshold before releasing -> must NOT collapse.
	startX := float32(52 + 280)
	h.Press(ui.Point{X: startX, Y: 300}, 0)
	h.MoveTo(ui.Point{X: 52 + 100, Y: 300})
	h.Frame()
	h.MoveTo(ui.Point{X: 52 + 230, Y: 300})
	h.Frame()
	h.Release(ui.Point{X: 52 + 230, Y: 300})
	h.Frame()
	if navCollapsed != 0 || navClosed.Peek() || !almostEq(navW.Peek(), 230) {
		t.Fatalf("cancelled A2 collapse misbehaved: collapsed=%d closed=%v navW=%v", navCollapsed, navClosed.Peek(), navW.Peek())
	}

	// Reset A2 to 280, advance past double-click window, then drag far left past threshold and release -> collapses AND restores pre-drag 280!
	navW.Set(280)
	h.Advance(time.Second)
	h.Frame()
	startX = float32(52 + 280)
	h.Press(ui.Point{X: startX, Y: 300}, 0)
	h.MoveTo(ui.Point{X: 52 + 90, Y: 300})
	h.Frame()
	h.Release(ui.Point{X: 52 + 90, Y: 300})
	h.Frame()
	if navCollapsed != 1 || !navClosed.Peek() {
		t.Fatalf("A2 drag-collapse did not trigger: collapsed=%d closed=%v", navCollapsed, navClosed.Peek())
	}
	if !almostEq(navW.Peek(), 280) {
		t.Fatalf("A2 drag-collapse did not restore pre-drag width 280: got %v", navW.Peek())
	}

	// Drag C1 far right past threshold and release -> collapses AND restores pre-drag 360!
	c1StartX := c1.Bounds().X - 1
	h.Press(ui.Point{X: c1StartX, Y: 300}, 0)
	h.MoveTo(ui.Point{X: 1440 - 100, Y: 300})
	h.Frame()
	h.Release(ui.Point{X: 1440 - 100, Y: 300})
	h.Frame()
	if toolCollapsed != 1 || !toolClosed.Peek() {
		t.Fatalf("C1 drag-collapse did not trigger: collapsed=%d closed=%v", toolCollapsed, toolClosed.Peek())
	}
	if !almostEq(toolW.Peek(), 360) {
		t.Fatalf("C1 drag-collapse did not restore pre-drag width 360: got %v", toolW.Peek())
	}
}

func TestShellRightWingHairlineTJunctions(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{
		theme.AppearanceLight,
		theme.AppearanceDark,
		theme.AppearanceBlack,
	} {
		t.Run(fmt.Sprintf("%s", mode), func(t *testing.T) {
			tok := theme.Resolve(mode, false)
			navW := ui.NewSignal(float32(260))
			toolW := ui.NewSignal(float32(340))
			h := testkit.New(t, func() {
				split.ShellLayout(split.ShellLayoutOptions{
					Width:              1200,
					RailWidth:          52,
					HeaderHeight:       38,
					NavigationWidth:    navW,
					ToolWidth:          toolW,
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
					NavigationRail: func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas)) },
					Navigation:     func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas)) },
					Conversation:   func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas)) },
					Tool:           func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas)) },
					ToolSwitch:     func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas)) },
				}).Key("rw-pixels").Style(s.Height(s.Fill))
			}, testkit.WithSize(1200, 400), testkit.WithMode(mode), testkit.WithReduceMotion(true))
			h.Frame()
			img := h.Image()

			seamToken := tok.Border.Hairline
			if mode == theme.AppearanceLight {
				seamToken = tok.Border.Subtle
			}
			hairline := theme.Composite(seamToken, tok.Surface.Canvas)
			wantLine := color.RGBA{R: hairline.R, G: hairline.G, B: hairline.B, A: 255}
			canvas := theme.Composite(tok.Surface.Canvas, tok.Surface.Canvas)
			wantCanvas := color.RGBA{R: canvas.R, G: canvas.G, B: canvas.B, A: 255}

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
	navW := ui.NewSignal(float32(260))
	toolW := ui.NewSignal(float32(340))
	pane := ui.NewSignal(split.WorkbenchAll)
	var mounts [6]int
	c2Clicks := 0
	var c2El, a2El ui.Element

	h := testkit.New(t, func() {
		size := ui.Current().Size()
		slot := func(i int) func() {
			return func() { mounts[i]++; ui.Box() }
		}
		split.ShellLayout(split.ShellLayoutOptions{
			WidthFunc:          func() float32 { return size.Get().Width },
			RailWidth:          52,
			HeaderHeight:       38,
			NavigationWidth:    navW,
			ToolWidth:          toolW,
			NavigationMin:      220,
			NavigationMax:      420,
			NavigationMaxRatio: 0.35,
			ToolMin:            280,
			ToolMax:            800,
			ToolMaxRatio:       0.55,
			ConversationMin:    420,
			PaneFunc:           pane.Get,
			ReduceMotion:       true,
		}, split.ShellLayoutSlots{
			NavigationRail: slot(0),
			Navigation:     func() { slot(1)(); ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&a2El) },
			Conversation:   slot(2),
			Cards:          slot(3),
			Tool:           slot(4),
			ToolSwitch: func() {
				slot(5)()
				ui.Button("C2 Action").Ref(&c2El).OnClick(func() { c2Clicks++ })
			},
		}).Key("rw-single-pane").Style(s.Height(s.Fill))
	}, testkit.WithSize(1280, 720), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.Frame()

	for i, p := range []split.WorkbenchPane{
		split.WorkbenchNavigation,
		split.WorkbenchConversation,
		split.WorkbenchTool,
		split.WorkbenchAll,
	} {
		pane.Set(p)
		h.Frame()
		if mounts != [6]int{1, 1, 1, 1, 1, 1} {
			t.Fatalf("pane %v remounted slots: mounts=%v", p, mounts)
		}
		h.MustClick("C2 Action")
		h.Frame()
		if c2Clicks != i+1 {
			t.Fatalf("C2 click count in pane %v = %d, want %d", p, c2Clicks, i+1)
		}
		if p == split.WorkbenchNavigation && a2El.Bounds().Y < 37.5 {
			t.Fatalf("single-pane WorkbenchNavigation overlapped C2 header: A2=%+v C2=%+v", a2El.Bounds(), c2El.Bounds())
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
			navW := ui.NewSignal(float32(260))
			toolW := ui.NewSignal(float32(340))
			navClosed := ui.NewSignal(false)
			toolClosed := ui.NewSignal(false)
			var b1 ui.Element

			h := testkit.New(t, func() {
				size := ui.Current().Size()
				if tc.rightWing {
					split.ShellLayout(split.ShellLayoutOptions{
						WidthFunc:            func() float32 { return size.Get().Width },
						RailWidth:            52,
						HeaderHeight:         38,
						NavigationWidth:      navW,
						ToolWidth:            toolW,
						NavigationMin:        220,
						NavigationMax:        420,
						ToolMin:              280,
						ToolMax:              800,
						ConversationMin:      420,
						NavigationClosedFunc: navClosed.Get,
						ToolClosedFunc:       toolClosed.Get,
					}, split.ShellLayoutSlots{
						Conversation: func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&b1) },
					}).Key("anim-shell").Style(s.Height(s.Fill))
				} else {
					split.WorkbenchLayout(split.WorkbenchLayoutOptions{
						WidthFunc:            func() float32 { return size.Get().Width },
						NavigationWidth:      navW,
						ToolWidth:            toolW,
						NavigationMin:        220,
						NavigationMax:        420,
						ToolMin:              280,
						ToolMax:              800,
						ConversationMin:      420,
						NavigationClosedFunc: navClosed.Get,
						ToolClosedFunc:       toolClosed.Get,
					}, func() {}, func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&b1) }, func() {}).Key("anim-shell").Style(s.Height(s.Fill))
				}
			}, testkit.WithSize(1440, 900), testkit.WithMode(theme.AppearanceDark))
			h.Frame()
			initBW := b1.Bounds().W

			// Close A2 and advance ~48ms -> B1 must grow strictly between initial and fully-closed width.
			navClosed.Set(true)
			h.Frame()
			if !h.FrameRequested() {
				t.Fatal("closing A2 did not start reveal animation")
			}
			h.Advance(32 * time.Millisecond)
			closedTargetBW := initBW + navW.Peek() + 1
			midBW := b1.Bounds().W
			if !(midBW > initBW+1 && midBW < closedTargetBW-1) {
				t.Fatalf("A2 close skipped reveal animation at 64ms: B1.W=%v (init=%v target=%v)", midBW, initBW, closedTargetBW)
			}

			// Reverse mid-flight -> reopen A2 and settle cleanly back to initBW.
			navClosed.Set(false)
			h.Frame()
			h.Advance(32 * time.Millisecond)
			if bw := b1.Bounds().W; !(bw < midBW && bw > initBW) {
				t.Fatalf("A2 mid-flight reversal failed: mid=%v now=%v init=%v", midBW, bw, initBW)
			}
			h.Advance(400 * time.Millisecond)
			if !almostEq(b1.Bounds().W, initBW) {
				t.Fatalf("A2 did not settle back to initial B1.W=%v: got %v", initBW, b1.Bounds().W)
			}

			// Start closing C1 and focus navigation divider via Tab -> must snap cleanly.
			toolClosed.Set(true)
			h.Frame()
			h.Advance(24 * time.Millisecond)
			c1ClosedTargetBW := initBW + toolW.Peek() + 1
			if bw := b1.Bounds().W; !(bw > initBW+1 && bw < c1ClosedTargetBW-1) {
				t.Fatalf("C1 close skipped reveal animation at 56ms: B1.W=%v (init=%v target=%v)", bw, initBW, c1ClosedTargetBW)
			}
			h.Key(0, ui.KeyTab)
			h.Frame()
			if !almostEq(b1.Bounds().W, c1ClosedTargetBW) {
				t.Fatalf("focusing divider via Tab did not snap active C1 close: B1.W=%v want %v", b1.Bounds().W, c1ClosedTargetBW)
			}
		})
	}
}

func TestShellRightWingCompressedEdgeCasesAndDisabledGuard(t *testing.T) {
	t.Run("compressed outward drag never collapses or clobbers preference", func(t *testing.T) {
		navW := ui.NewSignal(float32(260))
		toolW := ui.NewSignal(float32(340))
		collapsed := 0
		var a2 ui.Element

		h := testkit.New(t, func() {
			size := ui.Current().Size()
			split.ShellLayout(split.ShellLayoutOptions{
				WidthFunc:            func() float32 { return size.Get().Width },
				RailWidth:            52,
				HeaderHeight:         38,
				NavigationWidth:      navW,
				ToolWidth:            toolW,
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
				Navigation: func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&a2) },
			}).Key("rw-tight").Style(s.Height(s.Fill))
		}, testkit.WithSize(572, 600), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
		h.Frame()
		if !almostEq(a2.Bounds().W, 58) {
			t.Fatalf("expected squeezed A2.W=58, got %v", a2.Bounds().W)
		}

		// Outward drag (+10) on compressed A2 must NOT arm collapse and must NOT clobber saved navW=260.
		seamX := 52 + a2.Bounds().W
		h.Press(ui.Point{X: seamX, Y: 300}, 0)
		h.MoveTo(ui.Point{X: seamX + 10, Y: 300})
		h.Frame()
		h.Release(ui.Point{X: seamX + 10, Y: 300})
		h.Frame()
		if collapsed != 0 || navW.Peek() != 260 {
			t.Fatalf("outward drag on squeezed A2 misbehaved: collapsed=%d navW=%v", collapsed, navW.Peek())
		}

		// Double-clicking reset in narrow window (where ratio cap < 260) still sets saved preference to 260.
		navW.Set(300)
		h.Advance(time.Second)
		h.Frame()
		h.ClickCount(ui.Point{X: seamX, Y: 300}, 2)
		h.Frame()
		if navW.Peek() != 260 {
			t.Fatalf("narrow-window double-click reset = %v, want 260", navW.Peek())
		}
	})

	t.Run("disabled shell ignores divider drag and collapse", func(t *testing.T) {
		navW := ui.NewSignal(float32(260))
		toolW := ui.NewSignal(float32(340))
		disabled := ui.NewSignal(false)
		collapsed := 0

		h := testkit.New(t, func() {
			split.ShellLayout(split.ShellLayoutOptions{
				Width:                1200,
				RailWidth:            52,
				HeaderHeight:         38,
				NavigationWidth:      navW,
				ToolWidth:            toolW,
				NavigationMin:        220,
				NavigationMax:        420,
				ToolMin:              280,
				ToolMax:              800,
				ConversationMin:      420,
				DragCollapse:         true,
				OnNavigationCollapse: func() { collapsed++ },
				ReduceMotion:         true,
			}, split.ShellLayoutSlots{}).Key("rw-disabled").Style(s.Height(s.Fill)).Disabled(disabled)
		}, testkit.WithSize(1200, 600), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
		h.Frame()

		disabled.Set(true)
		h.Frame()
		h.Frame()
		seamX := float32(52 + 260)
		h.Press(ui.Point{X: seamX, Y: 300}, 0)
		h.MoveTo(ui.Point{X: 60, Y: 300})
		h.Frame()
		h.Release(ui.Point{X: 60, Y: 300})
		h.Frame()
		if navW.Peek() != 260 || collapsed != 0 {
			t.Fatalf("disabled shell processed divider input: navW=%v collapsed=%d", navW.Peek(), collapsed)
		}
	})

	t.Run("extreme finite NavigationMin preserves native min width", func(t *testing.T) {
		navW := ui.NewSignal(float32(260))
		toolW := ui.NewSignal(float32(340))
		var a2, b1 ui.Element

		h := testkit.New(t, func() {
			split.ShellLayout(split.ShellLayoutOptions{
				Width:           1052,
				RailWidth:       52,
				HeaderHeight:    38,
				NavigationWidth: navW,
				ToolWidth:       toolW,
				NavigationMin:   1e30,
				ConversationMin: 420,
				ToolClosed:      true,
				ReduceMotion:    true,
			}, split.ShellLayoutSlots{
				Navigation:   func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&a2) },
				Conversation: func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&b1) },
			}).Key("rw-huge-min").Style(s.Height(s.Fill))
		}, testkit.WithSize(1052, 600), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
		h.Frame()
		if a2.Bounds().W < 40 || b1.Bounds().W < 420 {
			t.Fatalf("extreme finite NavigationMin broke bounds: A2=%+v B1=%+v", a2.Bounds(), b1.Bounds())
		}
	})
}

func TestShellLateDisabledReenableRestoresDividers(t *testing.T) {
	navW := ui.NewSignal(float32(260))
	toolW := ui.NewSignal(float32(340))
	lateDisabled := ui.NewSignal(false)

	h := testkit.New(t, func() {
		parent := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill))
		parent.Children(func() {
			split.ShellLayout(split.ShellLayoutOptions{
				Width:           1200,
				NavigationWidth: navW,
				ToolWidth:       toolW,
				ReduceMotion:    true,
			}, split.ShellLayoutSlots{}).Key("rw-late-disabled").Style(s.Height(s.Fill))
		})
		parent.Disabled(lateDisabled)
	}, testkit.WithSize(1200, 600), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	for _, name := range []string{"Navigation divider", "Tool divider"} {
		if _, ok := h.AccessByRole(ui.RoleSplitter, name); !ok {
			t.Fatalf("initial shell missing %q", name)
		}
	}

	// Disable parent after Children: splitters hide and settle cleanly.
	lateDisabled.Set(true)
	h.Frame()
	h.Frame()
	if h.FrameRequested() {
		t.Fatal("late disable left pending frames")
	}
	for _, name := range []string{"Navigation divider", "Tool divider"} {
		if _, ok := h.AccessByRole(ui.RoleSplitter, name); ok {
			t.Fatalf("disabled shell still exposed %q", name)
		}
	}

	// Re-enable parent: splitters return cleanly and settle.
	lateDisabled.Set(false)
	h.Frame()
	h.Frame()
	if h.FrameRequested() {
		t.Fatal("re-enable left pending frames")
	}
	for _, name := range []string{"Navigation divider", "Tool divider"} {
		node, ok := h.AccessByRole(ui.RoleSplitter, name)
		if !ok || node.Offscreen {
			t.Fatalf("re-enabled shell failed to restore %q: %+v", name, node)
		}
	}

	// Verify restored divider accepts pointer drag immediately.
	h.Press(ui.Point{X: 52 + 260, Y: 300}, 0)
	h.MoveTo(ui.Point{X: 52 + 280, Y: 300})
	h.Release(ui.Point{X: 52 + 280, Y: 300})
	if navW.Peek() != 280 {
		t.Fatalf("restored divider did not resize A2: got %v, want 280", navW.Peek())
	}
}

func TestShellFullWidthTitleBarAndWebMode(t *testing.T) {
	t.Run("desktop TitleBar without ToolSwitch aligns all four columns beneath 34 DIP", func(t *testing.T) {
		navW := ui.NewSignal(float32(260))
		toolW := ui.NewSignal(float32(340))
		var tb, a1, a2, b1, c1 ui.Element

		h := testkit.New(t, func() {
			size := ui.Current().Size()
			split.ShellLayout(split.ShellLayoutOptions{
				WidthFunc:       func() float32 { return size.Get().Width },
				NavigationWidth: navW,
				ToolWidth:       toolW,
				ReduceMotion:    true,
			}, split.ShellLayoutSlots{
				TitleBar:       func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&tb) },
				NavigationRail: func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&a1) },
				Navigation:     func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&a2) },
				Conversation:   func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&b1) },
				Tool:           func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&c1) },
			}).Key("desktop-shell").Style(s.Height(s.Fill))
		}, testkit.WithSize(1440, 900), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		bTB := tb.Bounds()
		if bTB.X != 0 || bTB.Y != 0 || !almostEq(bTB.W, 1440) || !almostEq(bTB.H+1, 34) {
			t.Fatalf("TitleBar geometry wrong: %+v", bTB)
		}
		for name, el := range map[string]ui.Element{"A1": a1, "A2": a2, "B1": b1, "C1": c1} {
			r := el.Bounds()
			if r.Y != 34 || r.H != 900-34 {
				t.Fatalf("%s did not align cleanly beneath TitleBar: %+v", name, r)
			}
		}
		for _, label := range []string{"Navigation divider", "Tool divider"} {
			div, ok := h.AccessByRole(ui.RoleSplitter, label)
			if !ok || div.Bounds.Y != 34 || div.Bounds.H != 900-34 {
				t.Fatalf("%s bounds wrong under TitleBar: ok=%v %+v", label, ok, div)
			}
		}
	})

	t.Run("web mode omits TitleBar and ToolSwitch so all four columns start at Y=0", func(t *testing.T) {
		navW := ui.NewSignal(float32(260))
		toolW := ui.NewSignal(float32(340))
		var a1, a2, b1, c1 ui.Element

		h := testkit.New(t, func() {
			size := ui.Current().Size()
			split.ShellLayout(split.ShellLayoutOptions{
				WidthFunc:       func() float32 { return size.Get().Width },
				NavigationWidth: navW,
				ToolWidth:       toolW,
				ReduceMotion:    true,
			}, split.ShellLayoutSlots{
				NavigationRail: func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&a1) },
				Navigation:     func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&a2) },
				Conversation:   func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&b1) },
				Tool:           func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&c1) },
			}).Key("web-shell").Style(s.Height(s.Fill))
		}, testkit.WithSize(1440, 900), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		for name, el := range map[string]ui.Element{"A1": a1, "A2": a2, "B1": b1, "C1": c1} {
			r := el.Bounds()
			if r.Y != 0 || r.H != 900 {
				t.Fatalf("web mode %s did not start at Y=0 full height: %+v", name, r)
			}
		}
	})
}

func TestShellTitleBarShortContainerClipsAndProtectsSiblings(t *testing.T) {
	markerColor := s.RGB(220, 40, 40)
	for _, shellH := range []float32{0, 20, 34} {
		t.Run(fmt.Sprintf("height=%.0f", shellH), func(t *testing.T) {
			navW := ui.NewSignal(float32(260))
			toolW := ui.NewSignal(float32(340))
			siblingClicks := 0

			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGB(18, 18, 22))).Children(func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(shellH), s.Shrink(0)).Children(func() {
						split.ShellLayout(split.ShellLayoutOptions{
							Width:           800,
							TitleBarHeight:  34,
							NavigationWidth: navW,
							ToolWidth:       toolW,
							ReduceMotion:    true,
						}, split.ShellLayoutSlots{
							TitleBar: func() {
								ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(markerColor))
							},
						}).Key("short-shell").Style(s.Height(s.Fill))
					})
					ui.Row().Style(s.Width(s.Fill), s.Height(48), s.Padding(8), s.Align(s.Center)).Children(func() {
						button.Button("Sibling action", button.Options{}).Key("sibling-btn").OnClick(func() { siblingClicks++ })
					})
				})
			}, testkit.WithSize(800, 200), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
			h.Frame()

			// TitleBar red marker must not bleed into the sibling row pixels below shellH.
			img := h.Image()
			sampleY := int(shellH) + 3
			px := img.RGBAAt(400, sampleY)
			if px.R > 180 && px.G < 80 && px.B < 80 {
				t.Fatalf("TitleBar bled past shellH=%.0f into y=%d: rgba=%v", shellH, sampleY, px)
			}

			// Adjacent sibling button must receive clicks cleanly right below the clipped shell.
			btn, ok := h.AccessByRole(ui.RoleButton, "Sibling action")
			if !ok || btn.Offscreen {
				t.Fatalf("sibling button missing or offscreen: %+v", btn)
			}
			h.ClickAt(ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2})
			h.Frame()
			if siblingClicks != 1 {
				t.Fatalf("siblingClicks = %d, want 1 (TitleBar stole hit target at shellH=%.0f)", siblingClicks, shellH)
			}
		})
	}
}

func TestShellDynamicTitleBarAndToolSwitchTogglePreservesIdentity(t *testing.T) {
	navW := ui.NewSignal(float32(260))
	toolW := ui.NewSignal(float32(340))
	showTitleBar := ui.NewSignal(true)
	showToolSwitch := ui.NewSignal(true)
	lateDisabled := ui.NewSignal(false)
	draft := ui.NewSignal("keep-me")

	h := testkit.New(t, func() {
		size := ui.Current().Size()
		parent := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill))
		parent.Children(func() {
			split.ShellLayout(split.ShellLayoutOptions{
				WidthFunc:          func() float32 { return size.Get().Width },
				NavigationWidth:    navW,
				ToolWidth:          toolW,
				ReduceMotion:       true,
				ShowTitleBarFunc:   showTitleBar.Get,
				ShowToolSwitchFunc: showToolSwitch.Get,
			}, split.ShellLayoutSlots{
				TitleBar: func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)) },
				Conversation: func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
						ui.TextInput(draft).Key("b1-draft").Label("Draft note").Style(s.Width(s.Fill))
					})
				},
				ToolSwitch: func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)) },
			}).Key("dyn-shell").Style(s.Height(s.Fill))
		})
		parent.Disabled(lateDisabled)
	}, testkit.WithSize(1280, 720), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.Frame()

	// Edit inside B1 so native editor state + undo history are live on the keyed Conversation slot.
	h.MustClick("Draft note")
	h.Type("-live")
	h.Frame()
	if draft.Peek() != "keep-me-live" {
		t.Fatalf("draft = %q, want keep-me-live", draft.Peek())
	}

	// Move keyboard focus onto Navigation divider, then toggle TitleBar and ToolSwitch in both directions.
	h.SetLocale("en")
	h.Frame()
	navDiv, ok := h.AccessByRole(ui.RoleSplitter, "Navigation divider")
	if !ok {
		t.Fatal("missing Navigation divider")
	}
	h.ClickAt(ui.Point{X: navDiv.Bounds.X + navDiv.Bounds.W/2, Y: navDiv.Bounds.Y + navDiv.Bounds.H/2})
	h.Frame()
	if !h.Focused("Navigation divider") {
		t.Fatal("Navigation divider did not gain focus before toggles")
	}

	steps := []struct {
		tb, ts bool
		wantY  float32
	}{
		{false, true, 0},
		{false, false, 0},
		{true, false, 34},
		{true, true, 34},
	}
	for _, step := range steps {
		showTitleBar.Set(step.tb)
		showToolSwitch.Set(step.ts)
		h.Frame()
		h.Frame()
		div, ok := h.AccessByRole(ui.RoleSplitter, "Navigation divider")
		if !ok || div.Bounds.Y != step.wantY {
			t.Fatalf("after toggle(tb=%v, ts=%v): divider ok=%v bounds=%+v wantY=%v", step.tb, step.ts, ok, div.Bounds, step.wantY)
		}
		if !h.Focused("Navigation divider") {
			t.Fatalf("after toggle(tb=%v, ts=%v): Navigation divider lost keyboard focus", step.tb, step.ts)
		}
		if draft.Peek() != "keep-me-live" {
			t.Fatalf("after toggle(tb=%v, ts=%v): B1 draft mutated to %q", step.tb, step.ts, draft.Peek())
		}
	}

	// Focus back into B1 input and verify native undo still remembers the pre-toggle edit.
	h.MustClick("Draft note")
	h.Key(ui.Cmd, ui.KeyZ)
	h.Frame()
	if draft.Peek() != "keep-me" {
		t.Fatalf("B1 input lost native undo history across TitleBar/ToolSwitch toggles: draft=%q", draft.Peek())
	}

	// Late-disable then re-enable after toggles must still restore draggable dividers.
	showTitleBar.Set(true)
	showToolSwitch.Set(false)
	h.Frame()
	lateDisabled.Set(true)
	h.Frame()
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleSplitter, "Navigation divider"); ok {
		t.Fatal("disabled shell still exposed Navigation divider")
	}
	lateDisabled.Set(false)
	h.Frame()
	h.Frame()
	div, ok := h.AccessByRole(ui.RoleSplitter, "Navigation divider")
	if !ok || div.Offscreen {
		t.Fatalf("re-enabled shell did not restore Navigation divider: %+v", div)
	}
	rx, ry := div.Bounds.X+div.Bounds.W/2, div.Bounds.Y+div.Bounds.H/2
	h.Press(ui.Point{X: rx, Y: ry}, 0)
	h.MoveTo(ui.Point{X: rx + 20, Y: ry})
	h.Release(ui.Point{X: rx + 20, Y: ry})
	if navW.Peek() != 280 {
		t.Fatalf("re-enabled divider drag failed: navW=%v, want 280", navW.Peek())
	}
}
