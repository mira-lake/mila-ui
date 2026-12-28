package compare_test

import (
	"image"
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/compare"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestWipeInitialMountSweepReversalAndStateRetention(t *testing.T) {
	active := ui.NewSignal(compare.Before)
	beforeClicks, afterClicks := 0, 0
	var localCount *ui.Signal[int]

	h := testkit.New(t, func() {
		tok := theme.TokensOf()
		compare.Wipe(active.Get, compare.WipeOptions{
			Radius: tok.Peek().Radius.Panel,
		}, func() {
			localCount = ui.NewSignal(0)
			ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(24, 110, 210))).Children(func() {
				ui.Button("Before Action").OnClick(func() {
					beforeClicks++
					localCount.Set(localCount.Peek() + 1)
				}).Style(s.Position(s.Absolute), s.Left(20), s.Top(20), s.Size(120, 40))
			})
		}, func() {
			ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(32, 165, 110))).Children(func() {
				ui.Button("After Action").OnClick(func() {
					afterClicks++
				}).Style(s.Position(s.Absolute), s.Left(20), s.Top(20), s.Size(120, 40))
			})
		}).Style(s.Size(400, 200))
	}, testkit.WithSize(400, 200), testkit.WithMode(theme.AppearanceDark))

	// Initial mount settles immediately with zero motion frames.
	if h.Animating() || h.FrameRequested() {
		t.Fatal("Wipe scheduled idle frame on initial mount")
	}
	img := h.Image()
	if got := img.RGBAAt(200, 100); !colorNear(got, color.RGBA{24, 110, 210, 255}, 4) {
		t.Fatalf("initial Before pixel = %v, want blue", got)
	}

	// Clicking Before button updates its retained local state; After is invisible.
	h.ClickAt(pt(80, 40))
	if beforeClicks != 1 || afterClicks != 0 || localCount.Peek() != 1 {
		t.Fatalf("Before rest click: before=%d after=%d state=%d", beforeClicks, afterClicks, localCount.Peek())
	}

	// Trigger Before -> After curtain wipe.
	active.Set(compare.After)
	h.Frame()
	if !h.Animating() && !h.FrameRequested() {
		t.Fatal("Wipe did not animate when switching Before -> After")
	}
	// Pure paint animation budget on steady sweep frames.
	h.AssertBudget("wipe steady sweep frame", testkit.Budget{
		Made:     testkit.Zero,
		Measured: testkit.Zero,
	}, func() {
		h.Frame()
		h.Frame()
	})
	// Mid-flight frame reveals After on the right and keeps Before on the left.
	h.Advance(100 * time.Millisecond)
	mid := h.Image()
	if got := mid.RGBAAt(20, 100); !colorNear(got, color.RGBA{24, 110, 210, 255}, 4) {
		t.Fatalf("mid-sweep left pixel = %v, want blue (Before)", got)
	}
	if got := mid.RGBAAt(380, 100); !colorNear(got, color.RGBA{32, 165, 110, 255}, 4) {
		t.Fatalf("mid-sweep right pixel = %v, want green (After)", got)
	}

	// Reversing mid-flight back to Before stays animated from mid-flight position.
	active.Set(compare.Before)
	h.Frame()
	h.Advance(16 * time.Millisecond)
	revNext := h.Image()
	if got := revNext.RGBAAt(385, 100); !colorNear(got, color.RGBA{32, 165, 110, 255}, 4) {
		t.Fatalf("mid-flight reversal jumped instead of reversing smoothly: right pixel=%v", got)
	}
	h.SettleMotion(2 * time.Second)
	if got := h.Image().RGBAAt(380, 100); !colorNear(got, color.RGBA{24, 110, 210, 255}, 4) {
		t.Fatalf("after reversal right pixel = %v, want blue (Before)", got)
	}

	// Complete Before -> After transition; After becomes active and Before retains its local state.
	active.Set(compare.After)
	h.Frame()
	h.SettleMotion(2 * time.Second)
	if got := h.Image().RGBAAt(40, 100); !colorNear(got, color.RGBA{32, 165, 110, 255}, 4) {
		t.Fatalf("settled After left pixel = %v, want green", got)
	}
	h.ClickAt(pt(80, 40))
	if afterClicks != 1 || beforeClicks != 1 {
		t.Fatalf("After rest click: before=%d after=%d, want 1 and 1", beforeClicks, afterClicks)
	}

	// Return to Before: retained local state must still be 1.
	active.Set(compare.Before)
	h.Frame()
	h.SettleMotion(2 * time.Second)
	if localCount.Peek() != 1 {
		t.Fatalf("Before subtree lost retained local state across wipe: got %d, want 1", localCount.Peek())
	}
}

func TestWipeReduceMotionHiddenAndRTL(t *testing.T) {
	active := ui.NewSignal(compare.Before)
	reduced := ui.NewSignal(true)
	hiddenRoute := ui.NewSignal(false)

	h := testkit.New(t, func() {
		ui.Box().Style(s.Size(400, 160)).Hidden(hiddenRoute).Children(func() {
			theme.WithReducedMotion(reduced, func() {
				compare.Wipe(active.Get, compare.WipeOptions{}, func() {
					ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(20, 100, 200)))
				}, func() {
					ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(200, 120, 30)))
				}).Style(s.Size(s.Fill, s.Fill))
			}).Style(s.Size(s.Fill, s.Fill))
		})
	}, testkit.WithSize(400, 160))

	// ReduceMotion switches immediately without scheduling animation frames.
	active.Set(compare.After)
	h.Frame()
	if h.Animating() || h.FrameRequested() {
		t.Fatal("ReduceMotion Wipe scheduled animation frames")
	}
	if got := h.Image().RGBAAt(200, 80); !colorNear(got, color.RGBA{200, 120, 30, 255}, 4) {
		t.Fatalf("ReduceMotion Wipe did not settle immediately: %v", got)
	}

	// Hidden route settles immediately without burning frames.
	reduced.Set(false)
	hiddenRoute.Set(true)
	active.Set(compare.Before)
	h.Frame()
	if h.Animating() || h.FrameRequested() {
		t.Fatal("hidden-route Wipe scheduled animation frames")
	}

	// RTL sweeps in mirrored horizontal direction (Before is right, After is left).
	hiddenRoute.Set(false)
	h.SetDirection(ui.RightToLeft)
	h.Frame()
	active.Set(compare.After)
	h.Frame()
	h.Advance(140 * time.Millisecond)
	mid := h.Image()
	if got := mid.RGBAAt(20, 80); !colorNear(got, color.RGBA{200, 120, 30, 255}, 4) {
		t.Fatalf("RTL mid-sweep left pixel = %v, want orange (After)", got)
	}
	if got := mid.RGBAAt(380, 80); !colorNear(got, color.RGBA{20, 100, 200, 255}, 4) {
		t.Fatalf("RTL mid-sweep right pixel = %v, want blue (Before)", got)
	}

	// Toggling ReduceMotion mid-flight settles immediately with zero idle frames.
	reduced.Set(true)
	h.Frame()
	if h.Animating() || h.FrameRequested() {
		t.Fatal("mid-flight ReduceMotion toggle left Wipe animation pending")
	}
}

func TestWipeInitiallyHiddenAndLateAncestorDisableRecovery(t *testing.T) {
	// Initially Hidden(true) route never schedules invisible animation frames.
	active := ui.NewSignal(compare.Before)
	hidden := ui.NewSignal(true)
	th := testkit.New(t, func() {
		ui.Box().Style(s.Size(400, 160)).Hidden(hidden).Children(func() {
			compare.Wipe(active.Get, compare.WipeOptions{}, func() {
				ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(20, 100, 200)))
			}, func() {
				ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(200, 120, 30)))
			}).Style(s.Size(s.Fill, s.Fill))
		})
	}, testkit.WithSize(400, 160))
	active.Set(compare.After)
	th.Frame()
	if th.Animating() || th.FrameRequested() {
		t.Fatal("initially hidden Wipe scheduled invisible animation frames")
	}
	hidden.Set(false)
	th.Frame()
	if got := th.Image().RGBAAt(200, 80); !colorNear(got, color.RGBA{200, 120, 30, 255}, 4) {
		t.Fatalf("revealed Wipe did not settle directly on After: pixel=%v", got)
	}

	// Late ancestor Disabled(true) applied while resting settles transitions immediately
	// and resumes animated sweeps once re-enabled.
	pane := ui.NewSignal(compare.Before)
	lateDisabled := ui.NewSignal(true)
	td := testkit.New(t, func() {
		ui.Box().Style(s.Size(400, 160)).Disabled(lateDisabled).DimDisabled(false).Children(func() {
			compare.Wipe(pane.Get, compare.WipeOptions{}, func() {
				ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(20, 100, 200)))
			}, func() {
				ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(200, 120, 30)))
			}).Style(s.Size(s.Fill, s.Fill))
		})
	}, testkit.WithSize(400, 160))

	// Switching while already late-disabled settles immediately without animating.
	pane.Set(compare.After)
	td.Frame()
	if td.Animating() || td.FrameRequested() {
		t.Fatal("late-disabled Wipe scheduled sweep animation frames")
	}
	if got := td.Image().RGBAAt(200, 80); !colorNear(got, color.RGBA{200, 120, 30, 255}, 4) {
		t.Fatalf("late-disabled Wipe did not jump to After: pixel=%v", got)
	}

	// Re-enabling and toggling Pane in the exact same frame must sweep smoothly
	// from After (0) to Before (1) rather than jumping immediately.
	lateDisabled.Set(false)
	pane.Set(compare.Before)
	td.Frame()
	if !td.Animating() && !td.FrameRequested() {
		t.Fatal("same-frame re-enable + Pane switch failed to start animated sweep")
	}
	td.Advance(100 * time.Millisecond)
	midImg := td.Image()
	if got := midImg.RGBAAt(20, 80); !colorNear(got, color.RGBA{20, 100, 200, 255}, 4) {
		t.Fatalf("same-frame re-enabled sweep left edge should show Before blue, got %v", got)
	}
	if got := midImg.RGBAAt(380, 80); !colorNear(got, color.RGBA{200, 120, 30, 255}, 4) {
		t.Fatalf("same-frame re-enabled sweep right edge should still show After orange mid-flight, got %v", got)
	}
	td.SettleMotion(2 * time.Second)
	if got := td.Image().RGBAAt(200, 80); !colorNear(got, color.RGBA{20, 100, 200, 255}, 4) {
		t.Fatalf("re-enabled Wipe did not land on Before blue: pixel=%v", got)
	}
}

func TestWipeNilPaneSourcesAndCallerSlots(t *testing.T) {
	var nilFn func() compare.Pane
	callerDrawOver := 0

	h := testkit.New(t, func() {
		ui.Row().Style(s.Size(s.Fill, s.Fill)).Children(func() {
			compare.Wipe(compare.Before, compare.WipeOptions{
				Duration: 200 * time.Millisecond,
				Radius:   6,
			}, nil, nil).Style(s.Size(80, 80)).DrawOver(func(_ *ui.Painter, _ ui.Rect) {
				callerDrawOver++
			})
			compare.Wipe(nilFn, compare.WipeOptions{}, nil, nil).Style(s.Size(80, 80))
		})
	}, testkit.WithSize(400, 80))

	if callerDrawOver == 0 {
		t.Fatal("Wipe clobbered caller root DrawOver slot")
	}
	if h.Animating() || h.FrameRequested() {
		t.Fatal("static/nil Wipe sources left idle frames pending")
	}
}

func TestWipeEndpointSweepPaintsDistinctHairlineAndZeroLayoutBudget(t *testing.T) {
	beforeCol := color.RGBA{20, 100, 200, 255}
	afterCol := color.RGBA{200, 120, 30, 255}
	active := ui.NewSignal(compare.Before)

	h := testkit.New(t, func() {
		compare.Wipe(active.Get, compare.WipeOptions{
			Duration: 240 * time.Millisecond,
		}, func() {
			ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(beforeCol.R, beforeCol.G, beforeCol.B)))
		}, func() {
			ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(afterCol.R, afterCol.G, afterCol.B)))
		}).Style(s.Size(400, 160))
	}, testkit.WithSize(400, 160))

	countDistinctBoundaryPixels := func(img *image.RGBA, y int) (beforePx, afterPx, linePx int) {
		for x := 0; x < img.Bounds().Dx(); x++ {
			c := img.RGBAAt(x, y)
			switch {
			case colorNear(c, beforeCol, 4):
				beforePx++
			case colorNear(c, afterCol, 4):
				afterPx++
			default:
				linePx++
			}
		}
		return beforePx, afterPx, linePx
	}

	// 1. Wipe starting from endpoint 1 (Before -> After).
	active.Set(compare.After)
	h.Frame() // launches sweep from endpoint 1
	h.AssertBudget("wipe steady sweep from endpoint 1", testkit.Budget{
		Made:     testkit.Zero,
		Measured: testkit.Zero,
	}, func() {
		h.Frame()
		h.Frame()
		h.Frame()
	})
	h.Advance(60 * time.Millisecond)
	bPx, aPx, linePx := countDistinctBoundaryPixels(h.Image(), 80)
	if bPx == 0 || aPx == 0 || linePx == 0 {
		t.Fatalf("mid-flight wipe from endpoint 1 missing sweep hairline: before=%d after=%d line=%d", bPx, aPx, linePx)
	}
	h.SettleMotion(2 * time.Second)
	bPx, aPx, linePx = countDistinctBoundaryPixels(h.Image(), 80)
	if bPx != 0 || linePx != 0 || aPx != 400 {
		t.Fatalf("settled After wipe retained hairline or before pixels: before=%d after=%d line=%d", bPx, aPx, linePx)
	}

	// 2. Wipe starting from endpoint 0 (After -> Before).
	active.Set(compare.Before)
	h.Frame()
	h.AssertBudget("wipe steady sweep from endpoint 0", testkit.Budget{
		Made:     testkit.Zero,
		Measured: testkit.Zero,
	}, func() {
		h.Frame()
		h.Frame()
	})
	h.Advance(60 * time.Millisecond)
	bPx, aPx, linePx = countDistinctBoundaryPixels(h.Image(), 80)
	if bPx == 0 || aPx == 0 || linePx == 0 {
		t.Fatalf("mid-flight wipe from endpoint 0 missing sweep hairline: before=%d after=%d line=%d", bPx, aPx, linePx)
	}
	h.SettleMotion(2 * time.Second)
	bPx, aPx, linePx = countDistinctBoundaryPixels(h.Image(), 80)
	if aPx != 0 || linePx != 0 || bPx != 400 {
		t.Fatalf("settled Before wipe retained hairline or after pixels: before=%d after=%d line=%d", bPx, aPx, linePx)
	}
}

func TestWipeMidAnimationAncestorDisableSettlesCleanly(t *testing.T) {
	active := ui.NewSignal(compare.Before)
	disabled := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Box().Style(s.Size(400, 160)).Disabled(disabled).DimDisabled(false).Children(func() {
			compare.Wipe(active.Get, compare.WipeOptions{
				Duration: 240 * time.Millisecond,
			}, func() {
				ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(20, 100, 200)))
			}, func() {
				ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(200, 120, 30)))
			}).Style(s.Size(s.Fill, s.Fill))
		})
	}, testkit.WithSize(400, 160))

	active.Set(compare.After)
	h.Frame()
	h.Frame()
	disabled.Set(true)
	h.SettleFrames(2)
	if h.Animating() || h.FrameRequested() {
		t.Fatalf("mid-sweep disabled Wipe remained active: anim=%t req=%t", h.Animating(), h.FrameRequested())
	}
	h.AssertBudget("settled disabled wipe", testkit.Budget{
		Made:     testkit.Zero,
		Measured: testkit.Zero,
	}, func() {
		h.Frame()
	})
}

func TestAsyncWipe(t *testing.T) {
	var src *ui.AsyncSource[compare.Pane]
	var clicked bool
	h := testkit.New(t, func() {
		pane, supply := ui.NewAsyncSource[compare.Pane]()
		src = supply
		compare.Wipe(pane.Get, compare.WipeOptions{}, nil, func() {
			ui.Button("After").Style(s.Size(100)).OnClick(func() { clicked = true })
		}).Style(s.Size(160))
	})
	src.Resolve(compare.After)
	h.Frame()
	h.SettleMotion(time.Second)
	h.ClickAt(pt(40, 40))
	if !clicked {
		t.Fatal("first resolved pane is not interactive")
	}
}
