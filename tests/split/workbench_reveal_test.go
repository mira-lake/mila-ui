package split_test

import (
	"math"
	"reflect"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/split"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func countWorkbenchEffectLayers(t *testing.T, rt reflect.Value) int {
	t.Helper()
	if !rt.IsValid() || rt.Kind() != reflect.Pointer || rt.IsNil() {
		t.Fatal("missing MyGo runtime pointer for effectLayer inspection")
	}
	states := rt.Elem().FieldByName("states")
	if !states.IsValid() || states.Kind() != reflect.Map {
		t.Fatalf("unexpected MyGo runtime states field: %v", states.Kind())
	}
	count := 0
	iter := states.MapRange()
	for iter.Next() {
		st := iter.Value()
		if st.Kind() == reflect.Pointer && !st.IsNil() {
			layer := st.Elem().FieldByName("effectLayer")
			if layer.IsValid() && layer.Kind() == reflect.Pointer && !layer.IsNil() {
				count++
			}
		}
	}
	return count
}

func TestWorkbenchAndShellSmoothPushRevealAndRetainedUndo(t *testing.T) {
	for _, useShell := range []bool{false, true} {
		name := "workbench"
		if useShell {
			name = "shell"
		}
		t.Run(name, func(t *testing.T) {
			navW, toolW := float32(220), float32(300)
			navClosed, toolClosed := true, true
			navDraft, toolDraft := "", ""
			var aH, bH, cH ui.Handle
			var aBounds, bBounds, cBounds ui.Rect

			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				w, _ := c.Size()
				navSlot := func() {
					ui.Column(c).Fill().Bind(&aH).Children(func() {
						ui.TextInput(c, &navDraft).Height(26).FillWidth().Label("nav-draft")
					})
				}
				convSlot := func() {
					ui.Box(c).Fill().Bind(&bH)
				}
				toolSlot := func() {
					ui.Column(c).Fill().Bind(&cH).Children(func() {
						ui.TextInput(c, &toolDraft).Height(26).FillWidth().Label("tool-draft")
					})
				}
				c.Key("layout")
				if useShell {
					split.ShellLayout(c, split.ShellLayoutOptions{
						Width:            w,
						NavigationWidth:  &navW,
						ToolWidth:        &toolW,
						NavigationClosed: navClosed,
						ToolClosed:       toolClosed,
					}, split.ShellLayoutSlots{
						Navigation:   navSlot,
						Conversation: convSlot,
						Tool:         toolSlot,
					}).FillHeight()
				} else {
					split.WorkbenchLayout(c, split.WorkbenchLayoutOptions{
						Width:            w,
						NavigationWidth:  &navW,
						ToolWidth:        &toolW,
						NavigationReset:  220,
						ToolReset:        300,
						NavigationClosed: navClosed,
						ToolClosed:       toolClosed,
					}, navSlot, convSlot, toolSlot).FillHeight()
				}
				aBounds, bBounds, cBounds = aH.Bounds(c), bH.Bounds(c), cH.Bounds(c)
			}, 1200, 640)

			if tt.FramePending() {
				t.Fatal("initial closed layout should not schedule frames")
			}
			tt.Frame()
			fullB := bBounds.W
			wantFullB := float32(1200)
			if useShell {
				wantFullB = 1200 - 52
			}
			if math.Abs(float64(fullB-wantFullB)) > 0.5 {
				t.Fatalf("closed B width=%v, want %v", fullB, wantFullB)
			}

			// Open C1: B smoothly shrinks while C1 body keeps its full settled width.
			toolClosed = false
			tt.Frame()
			if !tt.FramePending() {
				t.Fatal("opening C1 did not start push reveal animation")
			}
			tt.Advance(60 * time.Millisecond)
			tt.Frame()
			if !(bBounds.W < fullB && bBounds.W > fullB-toolW) {
				t.Fatalf("mid-open C1: B width=%v, expected strictly between %v and %v", bBounds.W, fullB-toolW, fullB)
			}
			tt.Advance(260 * time.Millisecond)
			if tt.FramePending() {
				t.Fatal("opening C1 did not settle")
			}
			tt.Frame()
			settledCW := cBounds.W
			if settledCW <= 250 {
				t.Fatalf("settled C1 width unexpectedly small: %v", settledCW)
			}

			// Type into C1, close it, verify frame-1 drop of focus/accessibility, and verify undo survives reopen.
			if err := tt.Click("tool-draft"); err != nil {
				t.Fatalf("click tool-draft: %v", err)
			}
			tt.Type("inspector")
			toolClosed = true
			tt.Frame()
			if !tt.FramePending() {
				t.Fatal("closing C1 did not animate")
			}
			if _, ok := tt.Access("tool-draft"); ok || tt.Focused("tool-draft") {
				t.Fatal("closing C1 remained accessible or focused on frame 1")
			}
			tt.Advance(50 * time.Millisecond)
			tt.Frame()
			if !(bBounds.W > fullB-toolW && bBounds.W < fullB) {
				t.Fatalf("mid-close C1: B width=%v, expected between %v and %v", bBounds.W, fullB-toolW, fullB)
			}
			tt.Advance(150 * time.Millisecond)
			if tt.FramePending() {
				t.Fatal("closing C1 did not settle")
			}
			tt.Frame()
			if math.Abs(float64(bBounds.W-fullB)) > 0.5 {
				t.Fatalf("reclaimed B width=%v, want %v", bBounds.W, fullB)
			}

			// Reopen C1 and open A2 simultaneously; undo still works in C1.
			toolClosed = false
			navClosed = false
			tt.Frame()
			if !tt.FramePending() {
				t.Fatal("simultaneous A2+C1 open did not animate")
			}
			tt.Advance(300 * time.Millisecond)
			if tt.FramePending() {
				t.Fatal("simultaneous A2+C1 open did not settle")
			}
			tt.Frame()
			if aBounds.W <= 180 || cBounds.W <= 250 || bBounds.W <= 0 {
				t.Fatalf("unexpected settled A/B/C widths: A=%v B=%v C=%v", aBounds.W, bBounds.W, cBounds.W)
			}
			if err := tt.Click("tool-draft"); err != nil {
				t.Fatalf("re-click tool-draft: %v", err)
			}
			tt.Key(ui.Ctrl, ui.KeyZ)
			if toolDraft != "" {
				t.Fatalf("C1 native undo lost across animated close/reopen: %q", toolDraft)
			}
		})
	}
}

func TestWorkbenchRevealCompressedTopologyAndReversal(t *testing.T) {
	t.Run("non-draggable-to-draggable-flip", func(t *testing.T) {
		// With default minPane (80) and width 220:
		// 3 panes require 3*80 + 2 = 242 -> !draggable (equal thirds: 73.3 each).
		// Closing C drops to 2 panes (2*80 + 1 = 161 <= 220) -> draggable!
		navW, toolW := float32(100), float32(100)
		navClosed, toolClosed := false, false
		var aH, bH, cH ui.Handle
		var aB, bB, cB ui.Rect

		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			c.Key("wb")
			split.WorkbenchLayout(c, split.WorkbenchLayoutOptions{
				Width:            220,
				NavigationWidth:  &navW,
				ToolWidth:        &toolW,
				NavigationReset:  100,
				ToolReset:        100,
				NavigationClosed: navClosed,
				ToolClosed:       toolClosed,
			}, func() { ui.Box(c).Fill().Bind(&aH) }, func() { ui.Box(c).Fill().Bind(&bH) }, func() { ui.Box(c).Fill().Bind(&cH) }).FillHeight()
			aB, bB, cB = aH.Bounds(c), bH.Bounds(c), cH.Bounds(c)
		}, 220, 300)

		tt.Frame()
		toolClosed = true
		tt.Frame()
		for step := 0; step < 12; step++ {
			tt.Advance(20 * time.Millisecond)
			tt.Frame()
			if bB.W < 0 || aB.W < 0 {
				t.Fatalf("step %d: negative pane width A=%+v B=%+v C=%+v", step, aB, bB, cB)
			}
			if bB.X+bB.W > 220.5 {
				t.Fatalf("step %d: B overflowed container width 220: B=%+v", step, bB)
			}
		}
		if tt.FramePending() {
			t.Fatal("compressed topology flip did not settle")
		}
		if bB.W <= 0 || aB.W <= 0 {
			t.Fatalf("settled A or B collapsed: A=%+v B=%+v", aB, bB)
		}
	})

	t.Run("closing-A-widens-constrained-C-and-midflight-reversal", func(t *testing.T) {
		navW, toolW := float32(400), float32(400)
		navClosed, toolClosed := false, false
		var aH, bH, cH ui.Handle
		var aB, bB, cB ui.Rect

		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			c.Key("wb")
			split.WorkbenchLayout(c, split.WorkbenchLayoutOptions{
				Width:            600,
				NavigationWidth:  &navW,
				ToolWidth:        &toolW,
				NavigationReset:  220,
				ToolReset:        320,
				NavigationClosed: navClosed,
				ToolClosed:       toolClosed,
			}, func() { ui.Box(c).Fill().Bind(&aH) }, func() { ui.Box(c).Fill().Bind(&bH) }, func() { ui.Box(c).Fill().Bind(&cH) }).FillHeight()
			aB, bB, cB = aH.Bounds(c), bH.Bounds(c), cH.Bounds(c)
		}, 600, 300)

		tt.Frame()
		initialCW := cB.W
		if initialCW >= 350 {
			t.Fatalf("expected C to start constrained by A, got C.W=%v", initialCW)
		}

		// Close A: C smoothly widens while B stays non-negative.
		navClosed = true
		tt.Frame()
		tt.Advance(50 * time.Millisecond)
		tt.Frame()
		midCW := cB.W
		if !(midCW > initialCW && bB.W > 0 && cB.X+cB.W <= 600.5) {
			t.Fatalf("mid close A: initialC=%v midC=%v B=%+v C=%+v", initialCW, midCW, bB, cB)
		}

		// Reverse mid-flight: reopen A before closing finishes.
		navClosed = false
		tt.Frame()
		tt.Advance(300 * time.Millisecond)
		if tt.FramePending() {
			t.Fatal("mid-flight reversal did not settle")
		}
		tt.Frame()
		if math.Abs(float64(cB.W-initialCW)) > 0.5 || bB.W <= 0 {
			t.Fatalf("reversed A did not return to initial compressed layout: A=%+v B=%+v C=%+v (want C.W=%v)", aB, bB, cB, initialCW)
		}
	})
}

func TestWorkbenchRevealSnapsOnReduceMotionDividerAndSinglePane(t *testing.T) {
	navW, toolW := float32(220), float32(320)
	navClosed, toolClosed := false, false
	pane := split.WorkbenchAll
	reduce := false
	lateDisabled := false

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		w, _ := c.Size()
		wrap := ui.Box(c.Key("wrap")).Fill()
		wrap.Children(func() {
			c.Key("shell")
			split.ShellLayout(c, split.ShellLayoutOptions{
				Width:            w,
				NavigationWidth:  &navW,
				ToolWidth:        &toolW,
				NavigationClosed: navClosed,
				ToolClosed:       toolClosed,
				Pane:             pane,
				ReduceMotion:     reduce,
			}, split.ShellLayoutSlots{
				Navigation:   func() { ui.Text(c, "Nav Slot") },
				Conversation: func() { ui.Text(c, "Conv Slot") },
				Tool:         func() { ui.Text(c, "Tool Slot") },
			}).FillHeight()
		})
		wrap.Disabled(lateDisabled)
	}, 1200, 600)

	// Instance ReduceMotion snaps immediately.
	reduce = true
	toolClosed = true
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("ReduceMotion=true scheduled frames on ToolClosed")
	}

	// Re-enable motion, start opening C1, then verify Tab focuses divider and snaps immediately.
	reduce = false
	tt.Frame()
	toolClosed = false
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("expected C1 reopen to animate")
	}
	// Tab to the navigation divider first, then second divider; focusing either rail snaps immediately.
	tt.Key(0, ui.KeyTab)
	if tt.FramePending() {
		t.Fatal("focusing native divider via Tab did not snap opening animation")
	}

	// Single-pane A/C remains visible and enabled even when both closed flags are true.
	navClosed, toolClosed = true, true
	pane = split.WorkbenchTool
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("switching to single-pane mode scheduled frames")
	}
	if !tt.HasText("Tool Slot") {
		t.Fatal("single-pane WorkbenchTool was hidden when both closed flags were true")
	}

	// Return to WorkbenchAll, start animating, and verify late Disabled(true) settles it.
	pane = split.WorkbenchAll
	navClosed, toolClosed = false, true
	tt.Frame()
	toolClosed = false
	tt.Frame()
	tt.Advance(25 * time.Millisecond)
	lateDisabled = true
	tt.Frame()
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("late Disabled(true) did not settle ShellLayout reveal")
	}
}

func TestWorkbenchSimultaneousCloseAAndOpenCStaysAlignedPast150ms(t *testing.T) {
	navW, toolW := float32(220), float32(300)
	navClosed, toolClosed := false, true
	var aH, bH, cH ui.Handle
	var aB, bB, cB ui.Rect

	const width = float32(1000)
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		c.Key("wb")
		split.WorkbenchLayout(c, split.WorkbenchLayoutOptions{
			Width:            width,
			NavigationWidth:  &navW,
			ToolWidth:        &toolW,
			NavigationReset:  220,
			ToolReset:        300,
			NavigationClosed: navClosed,
			ToolClosed:       toolClosed,
		}, func() {
			ui.Box(c).Fill().Bind(&aH).Children(func() { ui.Text(c, "Nav A") })
		}, func() {
			ui.Box(c).Fill().Bind(&bH)
		}, func() {
			ui.Box(c).Fill().Bind(&cH).Children(func() { ui.Text(c, "Tool C") })
		}).FillHeight()
		aB, bB, cB = aH.Bounds(c), bH.Bounds(c), cH.Bounds(c)
	}, int(width), 480)

	tt.Frame()
	if bB.X <= 150 {
		t.Fatalf("expected A initially open pushing B right, got A=%+v B=%+v", aB, bB)
	}

	// Same frame: close A (150ms) while opening C (220ms).
	navClosed = true
	toolClosed = false
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("simultaneous close-A / open-C did not animate")
	}

	// Sample 1: before 150ms (80ms) both A and C are in flight and fit inside width.
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	if !(bB.X > 0 && bB.W > 0 && bB.X+bB.W < width) {
		t.Fatalf("at 80ms expected A shrinking and C growing inside %v, got A=%+v B=%+v C=%+v", width, aB, bB, cB)
	}

	// Sample 2: past 150ms (180ms total) A has already settled closed while C is
	// still finishing its 220ms open. A's width and gutter must remain zero so B
	// stays flush with X=0 and C stays aligned to the right edge.
	tt.Advance(100 * time.Millisecond)
	if !tt.FramePending() {
		t.Fatal("expected C to still be opening at 180ms")
	}
	tt.Frame()
	if math.Abs(float64(bB.X)) > 0.5 {
		t.Fatalf("at 180ms after A settled closed, B.X=%v (A width/gap resurrected!)", bB.X)
	}
	if bB.W <= 0 || cB.X < bB.W || cB.X >= width {
		t.Fatalf("at 180ms B/C misaligned: B=%+v C=%+v", bB, cB)
	}

	// Settle C cleanly at 220ms+.
	tt.Advance(100 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("simultaneous close-A / open-C did not settle")
	}
	tt.Frame()
	if math.Abs(float64(bB.X)) > 0.5 {
		t.Fatalf("settled B.X=%v, want 0", bB.X)
	}
	if math.Abs(float64((cB.X+cB.W)-width)) > 0.5 {
		t.Fatalf("settled C right edge=%v, want %v (B=%+v C=%+v)", cB.X+cB.W, width, bB, cB)
	}
}

func TestWorkbenchResizeSnapDoesNotSuppressNextToggleAndDropsEffectLayer(t *testing.T) {
	navW, toolW := float32(220), float32(280)
	width := float32(1000)
	toolClosed := true
	reduce := false
	var rtVal reflect.Value

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		rtVal = reflect.ValueOf(c).Elem().FieldByName("rt")
		c.Key("wb")
		split.WorkbenchLayout(c, split.WorkbenchLayoutOptions{
			Width:            width,
			NavigationWidth:  &navW,
			ToolWidth:        &toolW,
			NavigationReset:  220,
			ToolReset:        280,
			NavigationClosed: true,
			ToolClosed:       toolClosed,
			ReduceMotion:     reduce,
		}, func() {
			ui.Box(c).Fill()
		}, func() {
			ui.Box(c).Fill().Background(c.Theme().Background)
		}, func() {
			// Overlapping composite children force real offscreen effectLayer allocation during reveal.
			ui.Box(c).Fill().Background(ui.RGB(34, 40, 52)).Padding(12).Children(func() {
				ui.Column(c).Fill().Background(ui.RGB(50, 58, 74)).Radius(8).Padding(10).Gap(6).Children(func() {
					ui.Box(c).Size(120, 28).Background(ui.RGB(90, 130, 220)).Radius(4)
					ui.Text(c, "Tool Composite").FontWeight(600)
				})
			})
		}).FillHeight()
	}, 1000, 480)

	if got := countWorkbenchEffectLayers(t, rtVal); got != 0 {
		t.Fatalf("initial closed workbench effect layers=%d, want 0", got)
	}

	// Container resize snaps on frame N without poisoning a toggle on frame N+1.
	width = 920
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("workbench width resize should settle immediately")
	}
	toolClosed = false
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("toggle immediately after container resize failed to animate")
	}

	// Mid-open allocates a real MyGo effectLayer; settled open releases it.
	tt.Advance(25 * time.Millisecond)
	if got := countWorkbenchEffectLayers(t, rtVal); got == 0 {
		t.Fatal("mid-open workbench tool pane did not allocate a MyGo effectLayer")
	}
	tt.Advance(260 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("workbench tool open did not settle")
	}
	if got := countWorkbenchEffectLayers(t, rtVal); got != 0 {
		t.Fatalf("settled open workbench retained %d effect layers, want 0", got)
	}

	// Normal close allocates and releases effectLayer cleanly.
	toolClosed = true
	tt.Frame()
	tt.Advance(25 * time.Millisecond)
	if got := countWorkbenchEffectLayers(t, rtVal); got == 0 {
		t.Fatal("mid-close workbench tool pane did not allocate a MyGo effectLayer")
	}
	tt.Advance(180 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("normal workbench close did not settle")
	}
	if got := countWorkbenchEffectLayers(t, rtVal); got != 0 {
		t.Fatalf("normal settled workbench close retained %d effect layers, want 0", got)
	}

	// Mid-blur snap to closed flushes and releases MyGo's effectLayer immediately.
	toolClosed = false
	tt.Frame()
	tt.Advance(25 * time.Millisecond)
	if got := countWorkbenchEffectLayers(t, rtVal); got == 0 {
		t.Fatal("second mid-open workbench tool pane did not allocate a MyGo effectLayer")
	}
	toolClosed = true
	reduce = true
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("mid-blur workbench snap to closed left pending frames")
	}
	if got := countWorkbenchEffectLayers(t, rtVal); got != 0 {
		t.Fatalf("mid-blur workbench snap to closed leaked %d MyGo effect layers, want 0", got)
	}
}

func TestWorkbenchSlidingDividerTranslucentBorderAlpha(t *testing.T) {
	base := *theme.Theme(true)
	base.Background = ui.RGB(0, 0, 0)
	base.Border = ui.Color{R: 255, G: 255, B: 255, A: 128}
	customTheme := &base

	navW, toolW := float32(200), float32(200)
	toolClosed := true
	var refState motion.PanelRevealState
	var refOpacity float32

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(customTheme)
		ui.Box(c).Fill().Background(ui.RGB(0, 0, 0)).Children(func() {
			probe := ui.Box(c.Key("opacity-probe")).Absolute().Top(0).Left(0).Size(1, 1).PassThrough().IgnoreInput(true)
			refFrame := refState.Step(c, probe, "ref-tool", !toolClosed, motion.PanelRevealStepOptions{
				Edge: motion.PanelEdgeRight,
			})
			refOpacity = refFrame.Opacity

			c.Key("wb")
			split.WorkbenchLayout(c, split.WorkbenchLayoutOptions{
				Width:            600,
				NavigationWidth:  &navW,
				ToolWidth:        &toolW,
				NavigationClosed: true,
				ToolClosed:       toolClosed,
			}, func() { ui.Box(c).Fill() }, func() { ui.Box(c).Fill() }, func() { ui.Box(c).Fill() }).FillHeight()
		})
	}, 600, 120)

	tt.Frame()
	toolClosed = false
	tt.Frame()

	// Advance until the reveal opacity is near 0.5 so a double-alpha bug would
	// halve the divider brightness (~32 instead of ~64 on a pure black canvas).
	foundMid := false
	for range 30 {
		tt.Advance(5 * time.Millisecond)
		if refOpacity >= 0.4 && refOpacity <= 0.65 {
			foundMid = true
			break
		}
	}
	if !foundMid {
		t.Fatalf("never observed mid-reveal opacity near 0.5 (last=%v)", refOpacity)
	}

	// Also paint a reference swatch using dividerColor.Alpha(refOpacity) on the
	// same black canvas to compare exact composited brightness directly.
	var wantSwatchR, doubleAlphaR uint8
	ttSwatch := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Background(ui.RGB(0, 0, 0)).Draw(func(p *ui.Painter, _ ui.Rect) {
			p.Fill(ui.Rect{X: 0, Y: 0, W: 10, H: 10}, customTheme.Border.Alpha(refOpacity), 0)
			p.Fill(ui.Rect{X: 20, Y: 0, W: 10, H: 10}, customTheme.Border.Alpha(float32(customTheme.Border.A)/255*refOpacity), 0)
		})
	}, 40, 20)
	wantSwatchR = ttSwatch.Image().RGBAAt(5, 5).R
	doubleAlphaR = ttSwatch.Image().RGBAAt(25, 5).R

	// Find the peak divider pixel along the horizontal midline.
	img := tt.Image()
	var peakR uint8
	peakX := -1
	for x := 0; x < 600; x++ {
		if r := img.RGBAAt(x, 60).R; r > peakR {
			peakR = r
			peakX = x
		}
	}
	if math.Abs(float64(peakR)-float64(wantSwatchR)) > 6 {
		t.Fatalf("sliding translucent divider peak R=%d at x=%d opacity=%.3f, want ~%d (double-alpha=%d)",
			peakR, peakX, refOpacity, wantSwatchR, doubleAlphaR)
	}
}
