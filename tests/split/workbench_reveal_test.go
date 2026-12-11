package split_test

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/split"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestWorkbenchAndShellSmoothPushRevealAndRetainedUndo(t *testing.T) {
	for _, useShell := range []bool{false, true} {
		name := "workbench"
		if useShell {
			name = "shell"
		}
		t.Run(name, func(t *testing.T) {
			navW := ui.NewSignal(float32(220))
			toolW := ui.NewSignal(float32(300))
			navClosed := ui.NewSignal(true)
			toolClosed := ui.NewSignal(true)
			navDraft := ui.NewSignal("")
			toolDraft := ui.NewSignal("")
			var aEl, bEl, cEl ui.Element

			h := testkit.New(t, func() {
				size := ui.Current().Size()
				navSlot := func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&aEl).Children(func() {
						ui.TextInput(navDraft).Style(s.Height(26), s.Width(s.Fill)).Label("nav-draft")
					})
				}
				convSlot := func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&bEl)
				}
				toolSlot := func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&cEl).Children(func() {
						ui.TextInput(toolDraft).Style(s.Height(26), s.Width(s.Fill)).Label("tool-draft")
					})
				}
				if useShell {
					split.ShellLayout(split.ShellLayoutOptions{
						WidthFunc:            func() float32 { return size.Get().Width },
						NavigationWidth:      navW,
						ToolWidth:            toolW,
						NavigationClosedFunc: navClosed.Get,
						ToolClosedFunc:       toolClosed.Get,
					}, split.ShellLayoutSlots{
						Navigation:   navSlot,
						Conversation: convSlot,
						Tool:         toolSlot,
					}).Key("layout").Style(s.Height(s.Fill))
				} else {
					split.WorkbenchLayout(split.WorkbenchLayoutOptions{
						WidthFunc:            func() float32 { return size.Get().Width },
						NavigationWidth:      navW,
						ToolWidth:            toolW,
						NavigationReset:      220,
						ToolReset:            300,
						NavigationClosedFunc: navClosed.Get,
						ToolClosedFunc:       toolClosed.Get,
					}, navSlot, convSlot, toolSlot).Key("layout").Style(s.Height(s.Fill))
				}
			}, testkit.WithSize(1200, 640), testkit.WithMode(theme.AppearanceDark))

			if h.FrameRequested() {
				t.Fatal("initial closed layout should not schedule frames")
			}
			h.Frame()
			fullB := bEl.Bounds().W
			wantFullB := float32(1200)
			if useShell {
				wantFullB = 1200 - 52
			}
			if math.Abs(float64(fullB-wantFullB)) > 0.5 {
				t.Fatalf("closed B width=%v, want %v", fullB, wantFullB)
			}

			// Open C1: B smoothly shrinks while C1 body keeps its full settled width.
			toolClosed.Set(false)
			h.Frame()
			if !h.FrameRequested() {
				t.Fatal("opening C1 did not start push reveal animation")
			}
			h.Advance(32 * time.Millisecond)
			if bw := bEl.Bounds().W; !(bw < fullB && bw > fullB-toolW.Peek()) {
				t.Fatalf("mid-open C1: B width=%v, expected strictly between %v and %v", bw, fullB-toolW.Peek(), fullB)
			}
			h.Advance(260 * time.Millisecond)
			if h.FrameRequested() {
				t.Fatal("opening C1 did not settle")
			}
			h.Frame()
			settledCW := cEl.Bounds().W
			if settledCW <= 250 {
				t.Fatalf("settled C1 width unexpectedly small: %v", settledCW)
			}

			// Type into C1, close it, verify frame-1 drop of focus/accessibility, and verify undo survives reopen.
			h.MustClick("tool-draft")
			h.Type("inspector")
			toolClosed.Set(true)
			h.Frame()
			if !h.FrameRequested() {
				t.Fatal("closing C1 did not animate")
			}
			if _, ok := h.AccessNamed("tool-draft"); ok || h.Focused("tool-draft") {
				t.Fatal("closing C1 remained accessible or focused on frame 1")
			}
			h.Advance(50 * time.Millisecond)
			h.Frame()
			if bw := bEl.Bounds().W; !(bw > fullB-toolW.Peek() && bw < fullB) {
				t.Fatalf("mid-close C1: B width=%v, expected between %v and %v", bw, fullB-toolW.Peek(), fullB)
			}
			h.Advance(150 * time.Millisecond)
			if h.FrameRequested() {
				t.Fatal("closing C1 did not settle")
			}
			h.Frame()
			if bw := bEl.Bounds().W; math.Abs(float64(bw-fullB)) > 0.5 {
				t.Fatalf("reclaimed B width=%v, want %v", bw, fullB)
			}

			// Reopen C1 and open A2 simultaneously; undo still works in C1.
			toolClosed.Set(false)
			navClosed.Set(false)
			h.Frame()
			if !h.FrameRequested() {
				t.Fatal("simultaneous A2+C1 open did not animate")
			}
			h.Advance(300 * time.Millisecond)
			if h.FrameRequested() {
				t.Fatal("simultaneous A2+C1 open did not settle")
			}
			h.Frame()
			if aEl.Bounds().W <= 180 || cEl.Bounds().W <= 250 || bEl.Bounds().W <= 0 {
				t.Fatalf("unexpected settled A/B/C widths: A=%v B=%v C=%v", aEl.Bounds().W, bEl.Bounds().W, cEl.Bounds().W)
			}
			h.MustClick("tool-draft")
			h.Key(ui.Ctrl, ui.KeyZ)
			if toolDraft.Peek() != "" {
				t.Fatalf("C1 native undo lost across animated close/reopen: %q", toolDraft.Peek())
			}
		})
	}
}

func TestWorkbenchRevealCompressedTopologyAndReversal(t *testing.T) {
	t.Run("non-draggable-to-draggable-flip", func(t *testing.T) {
		navW := ui.NewSignal(float32(100))
		toolW := ui.NewSignal(float32(100))
		navClosed := ui.NewSignal(false)
		toolClosed := ui.NewSignal(false)
		var aEl, bEl, cEl ui.Element

		h := testkit.New(t, func() {
			split.WorkbenchLayout(split.WorkbenchLayoutOptions{
				Width:                220,
				NavigationWidth:      navW,
				ToolWidth:            toolW,
				NavigationReset:      100,
				ToolReset:            100,
				NavigationClosedFunc: navClosed.Get,
				ToolClosedFunc:       toolClosed.Get,
			},
				func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&aEl) },
				func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&bEl) },
				func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&cEl) },
			).Key("wb").Style(s.Height(s.Fill))
		}, testkit.WithSize(220, 300), testkit.WithMode(theme.AppearanceLight))

		h.Frame()
		toolClosed.Set(true)
		h.Frame()
		for step := 0; step < 12; step++ {
			h.Advance(20 * time.Millisecond)
			h.Frame()
			aB, bB, cB := aEl.Bounds(), bEl.Bounds(), cEl.Bounds()
			if bB.W < 0 || aB.W < 0 {
				t.Fatalf("step %d: negative pane width A=%+v B=%+v C=%+v", step, aB, bB, cB)
			}
			if bB.X+bB.W > 220.5 {
				t.Fatalf("step %d: B overflowed container width 220: B=%+v", step, bB)
			}
		}
		if h.FrameRequested() {
			t.Fatal("compressed topology flip did not settle")
		}
		if bEl.Bounds().W <= 0 || aEl.Bounds().W <= 0 {
			t.Fatalf("settled A or B collapsed: A=%+v B=%+v", aEl.Bounds(), bEl.Bounds())
		}
	})

	t.Run("closing-A-widens-constrained-C-and-midflight-reversal", func(t *testing.T) {
		navW := ui.NewSignal(float32(400))
		toolW := ui.NewSignal(float32(400))
		navClosed := ui.NewSignal(false)
		toolClosed := ui.NewSignal(false)
		var aEl, bEl, cEl ui.Element

		h := testkit.New(t, func() {
			split.WorkbenchLayout(split.WorkbenchLayoutOptions{
				Width:                600,
				NavigationWidth:      navW,
				ToolWidth:            toolW,
				NavigationReset:      220,
				ToolReset:            320,
				NavigationClosedFunc: navClosed.Get,
				ToolClosedFunc:       toolClosed.Get,
			},
				func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&aEl) },
				func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&bEl) },
				func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&cEl) },
			).Key("wb").Style(s.Height(s.Fill))
		}, testkit.WithSize(600, 300), testkit.WithMode(theme.AppearanceDark))

		h.Frame()
		initialCW := cEl.Bounds().W
		if initialCW >= 350 {
			t.Fatalf("expected C to start constrained by A, got C.W=%v", initialCW)
		}

		// Close A: C smoothly widens while B stays non-negative.
		navClosed.Set(true)
		h.Frame()
		h.Advance(50 * time.Millisecond)
		h.Frame()
		bB, cB := bEl.Bounds(), cEl.Bounds()
		midCW := cB.W
		if !(midCW > initialCW && bB.W > 0 && cB.X+cB.W <= 600.5) {
			t.Fatalf("mid close A: initialC=%v midC=%v B=%+v C=%+v", initialCW, midCW, bB, cB)
		}

		// Reverse mid-flight: reopen A before closing finishes.
		navClosed.Set(false)
		h.Frame()
		h.Advance(300 * time.Millisecond)
		if h.FrameRequested() {
			t.Fatal("mid-flight reversal did not settle")
		}
		h.Frame()
		aB := aEl.Bounds()
		bB, cB = bEl.Bounds(), cEl.Bounds()
		if math.Abs(float64(cB.W-initialCW)) > 0.5 || bB.W <= 0 {
			t.Fatalf("reversed A did not return to initial compressed layout: A=%+v B=%+v C=%+v (want C.W=%v)", aB, bB, cB, initialCW)
		}
	})
}

func TestWorkbenchRevealSnapsOnReduceMotionDividerAndSinglePane(t *testing.T) {
	navW := ui.NewSignal(float32(220))
	toolW := ui.NewSignal(float32(320))
	navClosed := ui.NewSignal(false)
	toolClosed := ui.NewSignal(false)
	pane := ui.NewSignal(split.WorkbenchAll)
	reduce := ui.NewSignal(false)
	lateDisabled := ui.NewSignal(false)

	h := testkit.New(t, func() {
		size := ui.Current().Size()
		wrap := ui.Box().Key("wrap").Style(s.Width(s.Fill), s.Height(s.Fill))
		wrap.Children(func() {
			split.ShellLayout(split.ShellLayoutOptions{
				WidthFunc:            func() float32 { return size.Get().Width },
				NavigationWidth:      navW,
				ToolWidth:            toolW,
				NavigationClosedFunc: navClosed.Get,
				ToolClosedFunc:       toolClosed.Get,
				PaneFunc:             pane.Get,
				ReduceMotionFunc:     reduce.Get,
			}, split.ShellLayoutSlots{
				Navigation:   func() { ui.Text("Nav Slot") },
				Conversation: func() { ui.Text("Conv Slot") },
				Tool:         func() { ui.Text("Tool Slot") },
			}).Key("shell").Style(s.Height(s.Fill))
		})
		wrap.Disabled(lateDisabled)
	}, testkit.WithSize(1200, 600), testkit.WithMode(theme.AppearanceDark))

	// Instance ReduceMotion snaps immediately.
	reduce.Set(true)
	toolClosed.Set(true)
	h.Frame()
	if h.FrameRequested() {
		t.Fatal("ReduceMotion=true scheduled frames on ToolClosed")
	}

	// Re-enable motion, start opening C1, then verify Tab focuses divider and snaps immediately.
	reduce.Set(false)
	h.Frame()
	toolClosed.Set(false)
	h.Frame()
	if !h.FrameRequested() {
		t.Fatal("expected C1 reopen to animate")
	}
	h.Key(0, ui.KeyTab)
	h.Frame()
	if h.FrameRequested() {
		t.Fatal("focusing native divider via Tab did not snap opening animation")
	}

	// Single-pane A/C remains visible and enabled even when both closed flags are true.
	navClosed.Set(true)
	toolClosed.Set(true)
	pane.Set(split.WorkbenchTool)
	h.Frame()
	if h.FrameRequested() {
		t.Fatal("switching to single-pane mode scheduled frames")
	}
	if !h.HasText("Tool Slot") {
		t.Fatal("single-pane WorkbenchTool was hidden when both closed flags were true")
	}

	// Return to WorkbenchAll, start animating, and verify late Disabled(true) settles it.
	pane.Set(split.WorkbenchAll)
	navClosed.Set(false)
	toolClosed.Set(true)
	h.Frame()
	toolClosed.Set(false)
	h.Frame()
	h.Advance(25 * time.Millisecond)
	lateDisabled.Set(true)
	h.Frame()
	h.Frame()
	if h.FrameRequested() {
		t.Fatal("late Disabled(true) did not settle ShellLayout reveal")
	}
}

func TestWorkbenchSimultaneousCloseAAndOpenCStaysAlignedPast150ms(t *testing.T) {
	navW := ui.NewSignal(float32(220))
	toolW := ui.NewSignal(float32(300))
	navClosed := ui.NewSignal(false)
	toolClosed := ui.NewSignal(true)
	var aEl, bEl, cEl ui.Element

	const width = float32(1000)
	h := testkit.New(t, func() {
		split.WorkbenchLayout(split.WorkbenchLayoutOptions{
			Width:                width,
			NavigationWidth:      navW,
			ToolWidth:            toolW,
			NavigationReset:      220,
			ToolReset:            300,
			NavigationClosedFunc: navClosed.Get,
			ToolClosedFunc:       toolClosed.Get,
		}, func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&aEl).Children(func() { ui.Text("Nav A") })
		}, func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&bEl)
		}, func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&cEl).Children(func() { ui.Text("Tool C") })
		}).Key("wb").Style(s.Height(s.Fill))
	}, testkit.WithSize(width, 480), testkit.WithMode(theme.AppearanceDark))

	h.Frame()
	if bEl.Bounds().X <= 150 {
		t.Fatalf("expected A initially open pushing B right, got A=%+v B=%+v", aEl.Bounds(), bEl.Bounds())
	}

	// Same frame: close A (150ms) while opening C (220ms).
	navClosed.Set(true)
	toolClosed.Set(false)
	h.Frame()
	if !h.FrameRequested() {
		t.Fatal("simultaneous close-A / open-C did not animate")
	}

	// Sample 1: before 150ms (~80ms total) both A and C are in flight and fit inside width.
	h.Advance(48 * time.Millisecond)
	bB := bEl.Bounds()
	if !(bB.X > 0 && bB.W > 0 && bB.X+bB.W < width) {
		t.Fatalf("at 80ms expected A shrinking and C growing inside %v, got A=%+v B=%+v C=%+v", width, aEl.Bounds(), bB, cEl.Bounds())
	}

	// Sample 2: past 150ms (~180ms total) A has already settled closed while C is
	// still finishing its 220ms open. A's width and gutter must remain zero so B
	// stays flush with X=0 and C stays aligned to the right edge.
	h.Advance(84 * time.Millisecond)
	if !h.FrameRequested() {
		t.Fatal("expected C to still be opening at 180ms")
	}
	bB, cB := bEl.Bounds(), cEl.Bounds()
	if math.Abs(float64(bB.X)) > 0.5 {
		t.Fatalf("at 180ms after A settled closed, B.X=%v (A width/gap resurrected!)", bB.X)
	}
	if bB.W <= 0 || cB.X < bB.W || cB.X >= width {
		t.Fatalf("at 180ms B/C misaligned: B=%+v C=%+v", bB, cB)
	}

	// Settle C cleanly at 220ms+.
	h.Advance(100 * time.Millisecond)
	if h.FrameRequested() {
		t.Fatal("simultaneous close-A / open-C did not settle")
	}
	h.Frame()
	bB, cB = bEl.Bounds(), cEl.Bounds()
	if math.Abs(float64(bB.X)) > 0.5 {
		t.Fatalf("settled B.X=%v, want 0", bB.X)
	}
	if math.Abs(float64((cB.X+cB.W)-width)) > 0.5 {
		t.Fatalf("settled C right edge=%v, want %v (B=%+v C=%+v)", cB.X+cB.W, width, bB, cB)
	}
}

func TestWorkbenchResizeSnapDoesNotSuppressNextToggleAndSettlesCleanly(t *testing.T) {
	navW := ui.NewSignal(float32(220))
	toolW := ui.NewSignal(float32(280))
	width := ui.NewSignal(float32(1000))
	toolClosed := ui.NewSignal(true)
	reduce := ui.NewSignal(false)

	h := testkit.New(t, func() {
		tok := theme.TokensOf()
		split.WorkbenchLayout(split.WorkbenchLayoutOptions{
			WidthFunc:        width.Get,
			NavigationWidth:  navW,
			ToolWidth:        toolW,
			NavigationReset:  220,
			ToolReset:        280,
			NavigationClosed: true,
			ToolClosedFunc:   toolClosed.Get,
			ReduceMotionFunc: reduce.Get,
		}, func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill))
		}, func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Dynamic(func() s.Attr {
				return s.Background(tok.Get().Surface.Canvas)
			}))
		}, func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGB(34, 40, 52)), s.Padding(12)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGB(50, 58, 74)), s.Radius(8), s.Padding(10), s.Gap(6)).Children(func() {
					ui.Box().Style(s.Width(120), s.Height(28), s.Background(s.RGB(90, 130, 220)), s.Radius(4))
					ui.Text("Tool Composite").Style(s.FontWeight(s.Semibold))
				})
			})
		}).Key("wb").Style(s.Height(s.Fill))
	}, testkit.WithSize(1000, 480), testkit.WithMode(theme.AppearanceDark))

	if h.FrameRequested() {
		t.Fatal("initial closed workbench should not request frames")
	}

	// Container resize snaps on frame N without poisoning a toggle on frame N+1.
	width.Set(920)
	h.Frame()
	if h.FrameRequested() {
		t.Fatal("workbench width resize should settle immediately")
	}
	toolClosed.Set(false)
	h.Frame()
	if !h.FrameRequested() {
		t.Fatal("toggle immediately after container resize failed to animate")
	}

	// Mid-open animates cleanly; settled open drops frame requests.
	h.Advance(25 * time.Millisecond)
	h.Advance(260 * time.Millisecond)
	if h.FrameRequested() {
		t.Fatal("workbench tool open did not settle")
	}

	// Normal close animates and settles cleanly.
	toolClosed.Set(true)
	h.Frame()
	h.Advance(25 * time.Millisecond)
	h.Advance(180 * time.Millisecond)
	if h.FrameRequested() {
		t.Fatal("normal workbench close did not settle")
	}

	// Mid-blur snap to closed under ReduceMotion settles immediately with zero pending frames.
	toolClosed.Set(false)
	h.Frame()
	h.Advance(25 * time.Millisecond)
	toolClosed.Set(true)
	reduce.Set(true)
	h.Frame()
	if h.FrameRequested() {
		t.Fatal("mid-blur workbench snap to closed left pending frames")
	}
}

func TestWorkbenchSlidingDividerTranslucentBorderAlpha(t *testing.T) {
	base := *theme.Resolve(theme.AppearanceDark, false).Native
	base.Background = s.RGB(0, 0, 0)
	base.Border = s.RGBA(255, 255, 255, 0.5)
	customTheme := &base

	navW := ui.NewSignal(float32(200))
	toolW := ui.NewSignal(float32(200))
	toolClosed := ui.NewSignal(true)
	var refCtrl *motion.PanelRevealController

	h := testkit.New(t, func() {
		ui.Themed(customTheme).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGB(0, 0, 0))).Children(func() {
			probe := ui.Box().Key("opacity-probe").Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Width(1), s.Height(1)).PassThrough(true).IgnoreInput(true)
			refCtrl = motion.NewPanelReveal(probe, func() bool { return !toolClosed.Get() }, motion.PanelRevealStepOptions{
				Edge: motion.PanelEdgeRight,
			})

			split.WorkbenchLayout(split.WorkbenchLayoutOptions{
				Width:            600,
				NavigationWidth:  navW,
				ToolWidth:        toolW,
				NavigationClosed: true,
				ToolClosedFunc:   toolClosed.Get,
			},
				func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)) },
				func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)) },
				func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)) },
			).Key("wb").Style(s.Height(s.Fill))
		})
	}, testkit.WithSize(600, 120), testkit.WithoutTheme())

	h.Frame()
	toolClosed.Set(false)
	h.Frame()

	// Sample opacity near 0.5 (the first frame at +16ms sits around 0.47 on the 220ms ease-out curve).
	var refOpacity float32
	foundMid := false
	for step := range 10 {
		if step > 0 {
			h.Advance(4 * time.Millisecond)
		}
		refOpacity = refCtrl.Frame().Peek().Opacity
		if refOpacity >= 0.4 && refOpacity <= 0.65 {
			foundMid = true
			break
		}
	}
	if !foundMid {
		t.Fatalf("never observed mid-reveal opacity near 0.5 (last=%v)", refOpacity)
	}

	// Compare exact composited brightness against reference swatch.
	hSwatch := testkit.New(t, func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGB(0, 0, 0))).Draw(func(p *ui.Painter, _ ui.Rect) {
			p.Fill(ui.Rect{X: 0, Y: 0, W: 10, H: 10}, customTheme.Border.Alpha(refOpacity), 0)
			p.Fill(ui.Rect{X: 20, Y: 0, W: 10, H: 10}, customTheme.Border.Alpha(float32(customTheme.Border.A)/255*refOpacity), 0)
		})
	}, testkit.WithSize(40, 20), testkit.WithoutTheme())
	wantSwatchR := hSwatch.Image().RGBAAt(5, 5).R
	doubleAlphaR := hSwatch.Image().RGBAAt(25, 5).R

	img := h.Image()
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
