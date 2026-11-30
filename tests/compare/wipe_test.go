package compare_test

import (
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/compare"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestWipeInitialMountSweepReversalAndStateRetention(t *testing.T) {
	active := compare.Before
	beforeClicks, afterClicks := 0, 0
	beforeState := 0

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		compare.Wipe(c.Key("wipe"), active, compare.WipeOptions{
			Radius: theme.TokensOf(c).Radius.Panel,
		}, func() {
			box := ui.Box(c).Fill().Background(ui.RGB(24, 110, 210))
			localCount := ui.Local(box, "counter", func() int { return 0 })
			beforeState = *localCount
			box.Children(func() {
				if ui.Button(c.Key("b-btn"), "Before Action").Absolute().Left(20).Top(20).Size(120, 40).Clicked() {
					beforeClicks++
					*localCount++
				}
			})
		}, func() {
			ui.Box(c).Fill().Background(ui.RGB(32, 165, 110)).Children(func() {
				if ui.Button(c.Key("a-btn"), "After Action").Absolute().Left(20).Top(20).Size(120, 40).Clicked() {
					afterClicks++
				}
			})
		}).Size(400, 200)
	}, 400, 200)

	// Initial mount settles immediately with zero motion frames.
	if tt.FramePending() {
		t.Fatal("Wipe scheduled idle frame on initial mount")
	}
	img := tt.Image()
	if got := img.RGBAAt(200, 100); !colorNear(got, color.RGBA{24, 110, 210, 255}, 4) {
		t.Fatalf("initial Before pixel = %v, want blue", got)
	}

	// Clicking Before button updates its retained local state; After is invisible.
	tt.ClickAt(80, 40)
	if beforeClicks != 1 || afterClicks != 0 || beforeState != 1 {
		t.Fatalf("Before rest click: before=%d after=%d state=%d", beforeClicks, afterClicks, beforeState)
	}

	// Trigger Before -> After curtain wipe.
	active = compare.After
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("Wipe did not animate when switching Before -> After")
	}
	// Mid-flight frame reveals After on the right and keeps Before on the left.
	tt.Advance(140 * time.Millisecond)
	mid := tt.Image()
	if got := mid.RGBAAt(20, 100); !colorNear(got, color.RGBA{24, 110, 210, 255}, 4) {
		t.Fatalf("mid-sweep left pixel = %v, want blue (Before)", got)
	}
	if got := mid.RGBAAt(380, 100); !colorNear(got, color.RGBA{32, 165, 110, 255}, 4) {
		t.Fatalf("mid-sweep right pixel = %v, want green (After)", got)
	}

	// Reversing mid-flight back to Before stays animated from mid-flight position
	// (next frame still shows After on the far right, proving it did not jump straight to 1).
	active = compare.Before
	tt.Frame()
	tt.Advance(16 * time.Millisecond)
	revNext := tt.Image()
	if got := revNext.RGBAAt(385, 100); !colorNear(got, color.RGBA{32, 165, 110, 255}, 4) {
		t.Fatalf("mid-flight reversal jumped instead of reversing smoothly: right pixel=%v", got)
	}
	tt.Advance(900 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("Wipe did not settle after mid-flight reversal")
	}
	if got := tt.Image().RGBAAt(380, 100); !colorNear(got, color.RGBA{24, 110, 210, 255}, 4) {
		t.Fatalf("after reversal right pixel = %v, want blue (Before)", got)
	}

	// Complete Before -> After transition; After becomes active and Before retains its local state.
	active = compare.After
	tt.Frame()
	tt.Advance(900 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("Wipe left frames pending after settling on After")
	}
	if got := tt.Image().RGBAAt(40, 100); !colorNear(got, color.RGBA{32, 165, 110, 255}, 4) {
		t.Fatalf("settled After left pixel = %v, want green", got)
	}
	tt.ClickAt(80, 40)
	if afterClicks != 1 || beforeClicks != 1 {
		t.Fatalf("After rest click: before=%d after=%d, want 1 and 1", beforeClicks, afterClicks)
	}

	// Return to Before: retained local state must still be 1.
	active = compare.Before
	tt.Frame()
	tt.Advance(900 * time.Millisecond)
	if beforeState != 1 {
		t.Fatalf("Before subtree lost retained ui.Local state across wipe: got %d, want 1", beforeState)
	}
}

func TestWipeReduceMotionHiddenAndRTL(t *testing.T) {
	active := compare.Before
	reduced := true
	hiddenRoute := false

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Box(c).Size(400, 160).Hidden(hiddenRoute).Children(func() {
			compare.Wipe(c.Key("wipe-rm"), active, compare.WipeOptions{
				ReduceMotion: reduced,
			}, func() {
				ui.Box(c).Fill().Background(ui.RGB(20, 100, 200))
			}, func() {
				ui.Box(c).Fill().Background(ui.RGB(200, 120, 30))
			}).Fill()
		})
	}, 400, 160)

	// ReduceMotion switches immediately without scheduling animation frames.
	active = compare.After
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("ReduceMotion Wipe scheduled animation frames")
	}
	if got := tt.Image().RGBAAt(200, 80); !colorNear(got, color.RGBA{200, 120, 30, 255}, 4) {
		t.Fatalf("ReduceMotion Wipe did not settle immediately: %v", got)
	}

	// Hidden route settles immediately without burning frames.
	reduced = false
	hiddenRoute = true
	active = compare.Before
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("hidden-route Wipe scheduled animation frames")
	}

	// RTL sweeps in mirrored horizontal direction (Before is right, After is left).
	hiddenRoute = false
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	active = compare.After
	tt.Frame()
	tt.Advance(140 * time.Millisecond)
	mid := tt.Image()
	if got := mid.RGBAAt(20, 80); !colorNear(got, color.RGBA{200, 120, 30, 255}, 4) {
		t.Fatalf("RTL mid-sweep left pixel = %v, want orange (After)", got)
	}
	if got := mid.RGBAAt(380, 80); !colorNear(got, color.RGBA{20, 100, 200, 255}, 4) {
		t.Fatalf("RTL mid-sweep right pixel = %v, want blue (Before)", got)
	}
}

func TestWipeInitiallyHiddenAndLateAncestorDisableRecovery(t *testing.T) {
	// Initially Hidden(true) route never schedules invisible animation frames.
	active := compare.Before
	hidden := true
	th := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Box(c).Size(400, 160).Hidden(hidden).Children(func() {
			compare.Wipe(c.Key("wipe-init-hidden"), active, compare.WipeOptions{}, func() {
				ui.Box(c).Fill().Background(ui.RGB(20, 100, 200))
			}, func() {
				ui.Box(c).Fill().Background(ui.RGB(200, 120, 30))
			}).Fill()
		})
	}, 400, 160)
	active = compare.After
	th.Frame()
	if th.FramePending() {
		t.Fatal("initially hidden Wipe scheduled invisible animation frames")
	}
	hidden = false
	th.Frame()
	if got := th.Image().RGBAAt(200, 80); !colorNear(got, color.RGBA{200, 120, 30, 255}, 4) {
		t.Fatalf("revealed Wipe did not settle directly on After: pixel=%v", got)
	}

	// Late ancestor Disabled(true) applied while resting settles transitions immediately
	// and resumes animated sweeps once re-enabled.
	pane := compare.Before
	lateDisabled := true
	td := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		box := ui.Box(c).Size(400, 160)
		box.Children(func() {
			compare.Wipe(c.Key("wipe-late-dis"), pane, compare.WipeOptions{}, func() {
				ui.Box(c).Fill().Background(ui.RGB(20, 100, 200))
			}, func() {
				ui.Box(c).Fill().Background(ui.RGB(200, 120, 30))
			}).Fill()
		})
		if lateDisabled {
			box.Disabled(true).DimDisabled(false)
		}
	}, 400, 160)

	// Switching while already late-disabled settles immediately without animating.
	pane = compare.After
	td.Frame()
	if td.FramePending() {
		t.Fatal("late-disabled Wipe scheduled sweep animation frames")
	}
	if got := td.Image().RGBAAt(200, 80); !colorNear(got, color.RGBA{200, 120, 30, 255}, 4) {
		t.Fatalf("late-disabled Wipe did not jump to After: pixel=%v", got)
	}

	// Re-enabling and toggling Pane in the exact same frame must sweep smoothly
	// from After (0) to Before (1) rather than jumping immediately.
	lateDisabled = false
	pane = compare.Before
	td.Frame()
	if !td.FramePending() {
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
	td.Advance(900 * time.Millisecond)
	if td.FramePending() {
		t.Fatal("re-enabled Wipe did not settle")
	}
	if got := td.Image().RGBAAt(200, 80); !colorNear(got, color.RGBA{20, 100, 200, 255}, 4) {
		t.Fatalf("re-enabled Wipe did not land on Before blue: pixel=%v", got)
	}
}
