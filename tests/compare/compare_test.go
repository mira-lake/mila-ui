package compare_test

import (
	"image"
	"image/color"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/compare"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func colorNear(a, b color.RGBA, tol int) bool {
	diff := func(x, y uint8) int {
		d := int(x) - int(y)
		if d < 0 {
			return -d
		}
		return d
	}
	return diff(a.R, b.R) <= tol && diff(a.G, b.G) <= tol && diff(a.B, b.B) <= tol
}

func pt(x, y float32) ui.Point { return ui.Point{X: x, Y: y} }

func TestCompareSlowDragClickDoubleClickAndFlick(t *testing.T) {
	pos := ui.NewSignal(0.5)
	disableFlick := ui.NewSignal(false)
	changes, commits := 0, 0

	h := testkit.New(t, func() {
		ui.DynamicOn(disableFlick.Get, func(noFlick bool) {
			compare.Compare(pos, compare.Options{
				Label:        prop.Str("Scene compare"),
				DisableFlick: noFlick,
				OnChange:     func() { changes++ },
				OnCommit:     func() { commits++ },
			}, func() {
				ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(20, 120, 220)))
			}, func() {
				ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(220, 90, 40)))
			}).Style(s.Size(400, 200))
		})
	}, testkit.WithSize(400, 200))

	// Initial split at 50%: left is blue (before), right is orange (after).
	img := h.Image()
	if got := img.RGBAAt(60, 100); !colorNear(got, color.RGBA{20, 120, 220, 255}, 4) {
		t.Fatalf("left side before pixel = %v, want blue", got)
	}
	if got := img.RGBAAt(340, 100); !colorNear(got, color.RGBA{220, 90, 40, 255}, 4) {
		t.Fatalf("right side after pixel = %v, want orange", got)
	}

	// Slow drag from 200 -> 300 (pause before release so velocity decays to 0).
	h.Press(pt(200, 100), 0)
	h.Advance(40 * time.Millisecond)
	h.MoveTo(pt(250, 100))
	h.Advance(80 * time.Millisecond)
	h.MoveTo(pt(300, 100))
	h.Advance(250 * time.Millisecond)
	h.Release(pt(300, 100))
	h.SettleMotion(2 * time.Second)

	if math.Abs(pos.Peek()-0.75) > 0.02 {
		t.Fatalf("slow drag position = %.3f, want ~0.75", pos.Peek())
	}
	if changes == 0 || commits != 1 {
		t.Fatalf("slow drag callbacks: changes=%d commits=%d, want changes>0 commits=1", changes, commits)
	}

	// Double-click near the handle (x=300) glides back to 0.5.
	h.PressButton(pt(300, 100), 0, 1)
	h.Release(pt(300, 100))
	h.Advance(60 * time.Millisecond)
	h.PressButton(pt(300, 100), 0, 2)
	h.Release(pt(300, 100))
	h.SettleMotion(2 * time.Second)
	if math.Abs(pos.Peek()-0.5) > 0.02 {
		t.Fatalf("double-click handle reset position = %.3f, want 0.5", pos.Peek())
	}

	// Surface click at x=100 glides to 0.25.
	h.ClickAt(pt(100, 100))
	h.SettleMotion(2 * time.Second)
	if math.Abs(pos.Peek()-0.25) > 0.02 {
		t.Fatalf("surface click position = %.3f, want ~0.25", pos.Peek())
	}

	// Fast rightward flick glides to 1.0.
	h.Press(pt(100, 100), 0)
	h.Advance(10 * time.Millisecond)
	h.MoveTo(pt(150, 100))
	h.Advance(10 * time.Millisecond)
	h.MoveTo(pt(220, 100))
	h.Release(pt(220, 100))
	h.SettleMotion(2 * time.Second)
	if pos.Peek() != 1.0 {
		t.Fatalf("fast rightward flick position = %.3f, want 1.0", pos.Peek())
	}

	// Fast leftward flick glides to 0.0.
	h.Press(pt(380, 100), 0)
	h.Advance(10 * time.Millisecond)
	h.MoveTo(pt(310, 100))
	h.Advance(10 * time.Millisecond)
	h.MoveTo(pt(230, 100))
	h.Release(pt(230, 100))
	h.SettleMotion(2 * time.Second)
	if pos.Peek() != 0.0 {
		t.Fatalf("fast leftward flick position = %.3f, want 0.0", pos.Peek())
	}

	// DisableFlick stops even a fast flick right where released.
	pos.Set(0.5)
	disableFlick.Set(true)
	h.Frame()
	h.SettleMotion(2 * time.Second)

	h.Press(pt(200, 100), 0)
	h.Advance(10 * time.Millisecond)
	h.MoveTo(pt(260, 100))
	h.Advance(10 * time.Millisecond)
	h.MoveTo(pt(300, 100))
	h.Release(pt(300, 100))
	h.SettleMotion(2 * time.Second)
	if math.Abs(pos.Peek()-0.75) > 0.03 {
		t.Fatalf("DisableFlick fast drag position = %.3f, want ~0.75 (not snapped to edge)", pos.Peek())
	}
}

func TestCompareHandleOnlyPassThroughAndClipping(t *testing.T) {
	pos := ui.NewSignal(0.5)
	beforeLeftClicks, beforeRightClicks := 0, 0
	afterLeftClicks, afterRightClicks := 0, 0

	h := testkit.New(t, func() {
		compare.Compare(pos, compare.Options{
			Label:        prop.Str("Live compare"),
			Interaction:  compare.HandleOnly,
			DisableFlick: true,
		}, func() {
			ui.Box().Style(s.Size(s.Fill, s.Fill)).Children(func() {
				ui.Button("Before Left").OnClick(func() { beforeLeftClicks++ }).
					Style(s.Position(s.Absolute), s.Left(20), s.Top(20), s.Size(120, 40))
				ui.Button("Before Right").OnClick(func() { beforeRightClicks++ }).
					Style(s.Position(s.Absolute), s.Left(260), s.Top(20), s.Size(120, 40))
			})
		}, func() {
			ui.Box().Style(s.Size(s.Fill, s.Fill)).Children(func() {
				ui.Button("After Left").OnClick(func() { afterLeftClicks++ }).
					Style(s.Position(s.Absolute), s.Left(20), s.Top(120), s.Size(120, 40))
				ui.Button("After Right").OnClick(func() { afterRightClicks++ }).
					Style(s.Position(s.Absolute), s.Left(260), s.Top(120), s.Size(120, 40))
			})
		}).Style(s.Size(400, 200))
	}, testkit.WithSize(400, 200))

	// At 50% (x=200): left half exposes before, right half exposes after.
	h.ClickAt(pt(80, 40))
	h.ClickAt(pt(320, 140))
	// Clipped-out buttons must not receive clicks.
	h.ClickAt(pt(320, 40))
	h.ClickAt(pt(80, 140))
	if beforeLeftClicks != 1 || afterRightClicks != 1 {
		t.Fatalf("visible clicks: beforeLeft=%d afterRight=%d, want 1 and 1", beforeLeftClicks, afterRightClicks)
	}
	if beforeRightClicks != 0 || afterLeftClicks != 0 {
		t.Fatalf("clipped clicks leaked: beforeRight=%d afterLeft=%d, want 0 and 0", beforeRightClicks, afterLeftClicks)
	}

	// Dragging outside the divider hit band does not move the divider.
	h.Press(pt(80, 100), 0)
	h.Advance(20 * time.Millisecond)
	h.MoveTo(pt(140, 100))
	h.Release(pt(140, 100))
	if math.Abs(pos.Peek()-0.5) > 0.001 {
		t.Fatalf("dragging outside handle moved HandleOnly position to %.3f", pos.Peek())
	}

	// Dragging on the divider hit band (x=200 -> x=320) moves it cleanly.
	h.Press(pt(200, 100), 0)
	h.Advance(20 * time.Millisecond)
	h.MoveTo(pt(320, 100))
	h.Advance(200 * time.Millisecond)
	h.Release(pt(320, 100))
	if math.Abs(pos.Peek()-0.8) > 0.02 {
		t.Fatalf("dragging divider handle moved position to %.3f, want ~0.8", pos.Peek())
	}

	// Now x=260..320 exposes Before Right; clicking x=280 hits Before Right.
	h.ClickAt(pt(280, 40))
	if beforeRightClicks != 1 {
		t.Fatalf("after moving divider to 0.8, beforeRightClicks=%d, want 1", beforeRightClicks)
	}
}

func TestCompareEdgePeekAndEdgeHide(t *testing.T) {
	pos := ui.NewSignal(1.0)
	edge := ui.NewSignal(compare.EdgePeek)
	cornerClicks, midEdgeClicks := 0, 0

	h := testkit.New(t, func() {
		ui.DynamicOn(edge.Get, func(edgeMode compare.EdgeBehavior) {
			compare.Compare(pos, compare.Options{
				Label:        prop.Str("Edge compare"),
				Interaction:  compare.HandleOnly,
				Edge:         edgeMode,
				DisableFlick: true,
			}, func() {
				ui.Box().Style(s.Size(s.Fill, s.Fill)).Children(func() {
					ui.Button("Corner").OnClick(func() { cornerClicks++ }).
						Style(s.Position(s.Absolute), s.Right(0), s.Top(0), s.Size(24, 30))
					ui.Button("MidEdge").OnClick(func() { midEdgeClicks++ }).
						Style(s.Position(s.Absolute), s.Right(0), s.Top(85), s.Size(24, 30))
				})
			}, func() {
				ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(40, 40, 48)))
			}).Style(s.Size(400, 200))
		})
	}, testkit.WithSize(400, 200), testkit.WithReduceMotion(true))

	// EdgePeek at 1.0: top-right corner stays unobstructed, while centered right edge grabs the divider.
	h.ClickAt(pt(392, 15))
	if cornerClicks != 1 {
		t.Fatalf("EdgePeek blocked top-right corner button: cornerClicks=%d", cornerClicks)
	}
	h.Press(pt(394, 100), 0)
	h.Advance(20 * time.Millisecond)
	h.MoveTo(pt(240, 100))
	h.Release(pt(240, 100))
	if pos.Peek() > 0.7 {
		t.Fatalf("EdgePeek centered tab failed to pull divider back: pos=%.3f", pos.Peek())
	}

	// EdgeHide at 1.0 in HandleOnly: centered right edge passes straight through to underlying UI.
	pos.Set(1.0)
	edge.Set(compare.EdgeHide)
	h.Frame()
	h.ClickAt(pt(392, 100))
	if midEdgeClicks != 1 {
		t.Fatalf("EdgeHide at 1.0 did not pass centered edge click through: midEdgeClicks=%d", midEdgeClicks)
	}

	// External host change back to 0.5 immediately restores handle interactivity even under ReduceMotion.
	pos.Set(0.5)
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleSlider, "Edge compare"); !ok {
		t.Fatal("EdgeHide rail did not restore slider role immediately after host moved position to 0.5")
	}
	h.Press(pt(200, 100), 0)
	h.Advance(20 * time.Millisecond)
	h.MoveTo(pt(120, 100))
	h.Release(pt(120, 100))
	if math.Abs(pos.Peek()-0.3) > 0.03 {
		t.Fatalf("restored handle drag after EdgeHide failed: pos=%.3f, want ~0.3", pos.Peek())
	}
}

func TestCompareKeyboardRTLAndAccessibility(t *testing.T) {
	pos := ui.NewSignal(0.5)
	h := testkit.New(t, func() {
		compare.Compare(pos, compare.Options{
			Label: prop.Str("Diff compare"),
			Step:  0.1,
		}, func() {
			ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(30, 150, 90)))
		}, func() {
			ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(180, 60, 60)))
		}).Style(s.Size(400, 180))
	}, testkit.WithSize(400, 180), testkit.WithReduceMotion(true))

	info := h.MustAccessByRole(ui.RoleSlider, "Diff compare")
	if info.Value != "50%" {
		t.Fatalf("initial accessible value = %q, want 50%%", info.Value)
	}

	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyRight)
	if math.Abs(pos.Peek()-0.6) > 0.001 {
		t.Fatalf("LTR KeyRight pos = %.3f, want 0.6", pos.Peek())
	}
	h.Key(ui.Shift, ui.KeyLeft)
	if math.Abs(pos.Peek()-0.3) > 0.001 {
		t.Fatalf("LTR Shift+KeyLeft pos = %.3f, want 0.3", pos.Peek())
	}
	h.Key(0, ui.KeyHome)
	if pos.Peek() != 0 {
		t.Fatalf("KeyHome pos = %.3f, want 0", pos.Peek())
	}
	h.Key(0, ui.KeyEnd)
	if pos.Peek() != 1 {
		t.Fatalf("KeyEnd pos = %.3f, want 1", pos.Peek())
	}

	// RTL mirrors horizontal arrows and painted sides.
	pos.Set(0.75)
	h.SetDirection(ui.RightToLeft)
	h.Frame()
	img := h.Image()
	// In RTL with pos=0.75, leading (before, green) covers right 75% [100..400], after (red) covers left 25% [0..100].
	if got := img.RGBAAt(30, 90); !colorNear(got, color.RGBA{180, 60, 60, 255}, 4) {
		t.Fatalf("RTL left pixel = %v, want after (red)", got)
	}
	if got := img.RGBAAt(350, 90); !colorNear(got, color.RGBA{30, 150, 90, 255}, 4) {
		t.Fatalf("RTL right pixel = %v, want before (green)", got)
	}
	h.Key(0, ui.KeyLeft)
	if math.Abs(pos.Peek()-0.85) > 0.001 {
		t.Fatalf("RTL KeyLeft pos = %.3f, want 0.85", pos.Peek())
	}
}

func TestCompareGuardsRebindCancelHiddenDisabledAndReentrancy(t *testing.T) {
	p1 := ui.NewSignal(0.5)
	p2 := ui.NewSignal(0.2)
	active := ui.NewSignal(p1)
	disabled := ui.NewSignal(false)
	ancestorDisabled := ui.NewSignal(false)
	hiddenRoute := ui.NewSignal(false)
	clampMax := false
	commits := 0

	h := testkit.New(t, func() {
		ui.Box().Style(s.Size(400, 180)).Hidden(hiddenRoute).Disabled(ancestorDisabled).Children(func() {
			ui.DynamicOn(active.Get, func(sig *ui.Signal[float64]) {
				compare.Compare(sig, compare.Options{
					Label:        prop.Str("Guarded"),
					BeforeLabel:  prop.Str("Before"),
					AfterLabel:   prop.Str("After"),
					DisableFlick: true,
					OnChange: func() {
						cur := active.Peek()
						if clampMax && cur.Peek() > 0.6 {
							cur.Set(0.6)
						}
					},
					OnCommit: func() { commits++ },
				}, func() {
					ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(24, 28, 36)))
				}, func() {
					ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(50, 44, 38)))
				}).Style(s.Size(s.Fill, s.Fill)).Disabled(disabled)
			})
		})
	}, testkit.WithSize(400, 180), testkit.WithMode(theme.AppearanceDark))

	// Pointer cancellation via secondary-button capture break restores drag origin without firing OnCommit.
	h.Press(pt(200, 90), 0)
	h.Advance(20 * time.Millisecond)
	h.MoveTo(pt(320, 90))
	if p1.Peek() <= 0.6 {
		t.Fatalf("expected active drag to move p1, got %.3f", p1.Peek())
	}
	h.ReleaseButton(pt(320, 90), 1)
	if math.Abs(p1.Peek()-0.5) > 0.001 {
		t.Fatalf("secondary-button capture break did not restore drag origin: p1=%.3f", p1.Peek())
	}
	if commits != 0 {
		t.Fatalf("canceled drag must not commit: commits=%d", commits)
	}

	// Rebinding to a different signal jumps immediately and discards in-flight drag.
	h.Press(pt(200, 90), 0)
	h.Advance(20 * time.Millisecond)
	h.MoveTo(pt(300, 90))
	active.Set(p2)
	h.Frame()
	h.MoveTo(pt(350, 90))
	h.Release(pt(350, 90))
	if math.Abs(p2.Peek()-0.2) > 0.001 {
		t.Fatalf("rebound signal was mutated by retired drag: p2=%.3f", p2.Peek())
	}

	// Late ancestor Disabled(true) cuts input cleanly.
	ancestorDisabled.Set(true)
	h.SettleFrames(2)
	h.ClickAt(pt(320, 90))
	if math.Abs(p2.Peek()-0.2) > 0.001 {
		t.Fatalf("late ancestor Disabled allowed click: p2=%.3f", p2.Peek())
	}
	ancestorDisabled.Set(false)
	h.SettleFrames(2)

	// Hidden route settles with zero idle animation frames.
	p2.Set(0.8)
	hiddenRoute.Set(true)
	h.Frame()
	if h.Animating() || h.FrameRequested() {
		t.Fatal("hidden route kept animation frames pending")
	}
	hiddenRoute.Set(false)
	h.Frame()

	// Reentrant OnChange clamping settles cleanly.
	clampMax = true
	h.ClickAt(pt(360, 90))
	h.SettleMotion(2 * time.Second)
	if math.Abs(p2.Peek()-0.6) > 0.001 {
		t.Fatalf("reentrant OnChange clamp failed: p2=%.3f, want 0.6", p2.Peek())
	}
}

func TestCompareResizeClipAndHitSynchronization(t *testing.T) {
	pos := ui.NewSignal(0.5)
	w := ui.NewSignal[float32](400)
	beforeClicks, afterClicks := 0, 0

	h := testkit.New(t, func() {
		compare.Compare(pos, compare.Options{
			Interaction: compare.HandleOnly,
		}, func() {
			ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(25, 115, 225))).Children(func() {
				ui.Button("BeforeMid").OnClick(func() { beforeClicks++ }).
					Style(s.Position(s.Absolute), s.Left(300), s.Top(40), s.Size(60, 40))
			})
		}, func() {
			ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(225, 95, 35))).Children(func() {
				ui.Button("AfterMid").OnClick(func() { afterClicks++ }).
					Style(s.Position(s.Absolute), s.Left(440), s.Top(40), s.Size(60, 40))
			})
		}).Style(s.Width(w), s.Height(180))
	}, testkit.WithSize(800, 180))

	// Widen from 400 -> 800 on a single frame: 50% split must immediately move to x=400.
	w.Set(800)
	h.Frame()
	img := h.Image()
	if got := img.RGBAAt(260, 120); !colorNear(got, color.RGBA{25, 115, 225, 255}, 4) {
		t.Fatalf("widened frame left-of-center pixel = %v, want blue (before)", got)
	}
	if got := img.RGBAAt(540, 120); !colorNear(got, color.RGBA{225, 95, 35, 255}, 4) {
		t.Fatalf("widened frame right-of-center pixel = %v, want orange (after)", got)
	}
	h.ClickAt(pt(330, 60))
	h.ClickAt(pt(470, 60))
	if beforeClicks != 1 || afterClicks != 1 {
		t.Fatalf("widened clicks: before=%d after=%d, want 1 and 1", beforeClicks, afterClicks)
	}

	// Narrow from 800 -> 400 on a single frame: 50% split must immediately move to x=200 without gap.
	w.Set(400)
	h.Frame()
	img = h.Image()
	if got := img.RGBAAt(120, 120); !colorNear(got, color.RGBA{25, 115, 225, 255}, 4) {
		t.Fatalf("narrowed frame left pixel = %v, want blue (before)", got)
	}
	if got := img.RGBAAt(280, 120); !colorNear(got, color.RGBA{225, 95, 35, 255}, 4) {
		t.Fatalf("narrowed frame right pixel = %v, want orange (after)", got)
	}
	// x=330 is now in the right half (after), so BeforeMid must not receive clicks.
	h.ClickAt(pt(330, 60))
	if beforeClicks != 1 {
		t.Fatalf("narrowed clipped before button leaked click: beforeClicks=%d", beforeClicks)
	}
}

func TestCompareKeyboardActivationDoesNotReadIdleCursor(t *testing.T) {
	pos := ui.NewSignal(0.5)
	commits := 0
	hostEnter := 0

	h := testkit.New(t, func() {
		ui.Shortcut(0, ui.KeyEnter, func() { hostEnter++ })
		compare.Compare(pos, compare.Options{
			Label:    prop.Str("Surface compare"),
			OnCommit: func() { commits++ },
		}, func() {
			ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(40, 80, 160)))
		}, func() {
			ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(160, 80, 40)))
		}).Style(s.Size(400, 180))
	}, testkit.WithSize(400, 180))

	info := h.MustAccessByRole(ui.RoleSlider, "Surface compare")
	if info.Min != 0 || info.Max != 100 || math.Abs(info.Now-50) > 0.01 || math.Abs(info.Step-5) > 0.01 {
		t.Fatalf("unexpected AT slider range/step: min=%.2f max=%.2f now=%.2f step=%.2f", info.Min, info.Max, info.Now, info.Step)
	}

	// Park the idle mouse cursor on the far left, focus via Tab, and press Space/Enter.
	h.MoveTo(pt(40, 90))
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeySpace)
	h.Key(0, ui.KeyEnter)
	h.SettleMotion(2 * time.Second)
	if math.Abs(pos.Peek()-0.5) > 0.001 || commits != 0 {
		t.Fatalf("Space/Enter on focused SurfaceDrag jumped to idle pointer: pos=%.3f commits=%d", pos.Peek(), commits)
	}
	if hostEnter != 1 {
		t.Fatalf("focused slider swallowed host Enter shortcut: hostEnter=%d, want 1", hostEnter)
	}
}

func TestCompareSameFrameLateAncestorDisableVetoesInput(t *testing.T) {
	pos := ui.NewSignal(0.5)
	lateDisable := ui.NewSignal(false)
	changes, commits := 0, 0

	h := testkit.New(t, func() {
		ui.Box().Style(s.Size(400, 180)).Disabled(lateDisable).Children(func() {
			compare.Compare(pos, compare.Options{
				Label:    prop.Str("Late disabled"),
				OnChange: func() { changes++ },
				OnCommit: func() { commits++ },
			}, func() {
				ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(40, 80, 160)))
			}, func() {
				ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(160, 80, 40)))
			}).Style(s.Size(s.Fill, s.Fill))
		})
	}, testkit.WithSize(400, 180))

	// Focus slider while enabled, then flip lateDisable=true before the key arrives.
	h.Key(0, ui.KeyTab)
	lateDisable.Set(true)
	h.Key(0, ui.KeyRight)
	if math.Abs(pos.Peek()-0.5) > 0.001 || changes != 0 || commits != 0 {
		t.Fatalf("same-frame late ancestor Disabled allowed key edit: pos=%.3f changes=%d commits=%d", pos.Peek(), changes, commits)
	}

	// Re-enable, drag preview to >0.70, then apply lateDisable=true on the exact release frame:
	// OnCommit must be vetoed AND uncommitted drag preview must roll back to origin (0.5).
	lateDisable.Set(false)
	h.SettleFrames(2)
	h.Press(pt(200, 90), 0)
	h.Advance(20 * time.Millisecond)
	h.MoveTo(pt(320, 90))
	if pos.Peek() < 0.70 {
		t.Fatalf("drag preview did not update position before late disable: pos=%.3f", pos.Peek())
	}
	prevCommits := commits
	lateDisable.Set(true)
	h.Release(pt(320, 90))
	h.Frame()
	if commits != prevCommits {
		t.Fatalf("same-frame late ancestor Disabled fired OnCommit on release: before=%d after=%d", prevCommits, commits)
	}
	if math.Abs(pos.Peek()-0.5) > 0.001 {
		t.Fatalf("late ancestor Disabled on release left uncommitted drag preview: pos=%.3f, want 0.5", pos.Peek())
	}

	// If the host simultaneously writes its own position alongside late disable, preserve host value.
	lateDisable.Set(false)
	h.SettleFrames(2)
	h.Press(pt(200, 90), 0)
	h.Advance(20 * time.Millisecond)
	h.MoveTo(pt(320, 90))
	if pos.Peek() < 0.70 {
		t.Fatalf("second drag preview did not move: pos=%.3f", pos.Peek())
	}
	pos.Set(0.25)
	lateDisable.Set(true)
	h.Release(pt(320, 90))
	h.Frame()
	if math.Abs(pos.Peek()-0.25) > 0.001 {
		t.Fatalf("late disable rollback clobbered concurrent host write: pos=%.3f, want 0.25", pos.Peek())
	}
}

func TestCompareInitiallyHiddenRouteFineStepVerticalShiftWindowHideAndFocusRing(t *testing.T) {
	// 1. Initially Hidden(true) route must never schedule animation frames when target changes.
	hiddenPos := ui.NewSignal(0.2)
	hidden := ui.NewSignal(true)
	th := testkit.New(t, func() {
		ui.Box().Style(s.Size(400, 160)).Hidden(hidden).Children(func() {
			compare.Compare(hiddenPos, compare.Options{}, func() {
				ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(30, 100, 210)))
			}, func() {
				ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(210, 100, 30)))
			}).Style(s.Size(s.Fill, s.Fill))
		})
	}, testkit.WithSize(400, 160))
	hiddenPos.Set(0.8)
	th.Frame()
	if th.Animating() || th.FrameRequested() {
		t.Fatal("initially hidden route scheduled animation frames when position changed")
	}
	hidden.Set(false)
	th.Frame()
	if got := th.Image().RGBAAt(260, 80); !colorNear(got, color.RGBA{30, 100, 210, 255}, 4) {
		t.Fatalf("newly revealed route did not land directly at 0.8 endpoint: pixel=%v", got)
	}

	// 2. Ultra-fine Step precision (1e-10).
	ultraPos := ui.NewSignal(0.5)
	tu := testkit.New(t, func() {
		compare.Compare(ultraPos, compare.Options{
			Label: prop.Str("Ultra fine"),
			Step:  1e-10,
		}, func() {
			ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(20, 120, 220)))
		}, func() {
			ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(220, 90, 40)))
		}).Style(s.Size(400, 160))
	}, testkit.WithSize(400, 160), testkit.WithReduceMotion(true))
	tu.Key(0, ui.KeyTab)
	tu.Key(0, ui.KeyRight)
	if math.Abs(ultraPos.Peek()-(0.5+1e-10)) > 1e-13 {
		t.Fatalf("ultra-fine Step=1e-10 rounded away: pos=%.14f", ultraPos.Peek())
	}
	if info, ok := tu.AccessByRole(ui.RoleSlider, "Ultra fine"); !ok || math.Abs(info.Step-1e-8) > 1e-11 || math.Abs(info.Now-ultraPos.Peek()*100) > 1e-9 {
		t.Fatalf("unexpected ultra-fine AT readout: ok=%v now=%.12f step=%.12f", ok, info.Now, info.Step)
	}

	// 3. Non-decimal caller precision, Shift+Up/Down, OnCommit reentrancy, and SetWindowHidden mid-drag.
	pos := ui.NewSignal(0.123456789123)
	snapCommit := false
	tf := testkit.New(t, func() {
		compare.Compare(pos, compare.Options{
			Label: prop.Str("Fine step"),
			Step:  0.05,
			OnCommit: func() {
				if snapCommit && pos.Peek() > 0.7 {
					pos.Set(0.7)
				}
			},
		}, func() {
			ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(20, 120, 220)))
		}, func() {
			ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(220, 90, 40)))
		}).Style(s.Size(400, 160))
	}, testkit.WithSize(400, 160), testkit.WithReduceMotion(true))
	tf.Key(0, ui.KeyTab)
	tf.Key(0, ui.KeyRight)
	if math.Abs(pos.Peek()-0.173456789123) > 1e-12 {
		t.Fatalf("Step truncated existing caller precision: pos=%.14f, want 0.173456789123", pos.Peek())
	}
	tf.Key(ui.Shift, ui.KeyUp)
	if math.Abs(pos.Peek()-0.323456789123) > 1e-12 {
		t.Fatalf("Shift+KeyUp coarse step failed: pos=%.14f, want 0.323456789123", pos.Peek())
	}
	tf.Key(ui.Shift, ui.KeyDown)
	if math.Abs(pos.Peek()-0.173456789123) > 1e-12 {
		t.Fatalf("Shift+KeyDown coarse step failed: pos=%.14f, want 0.173456789123", pos.Peek())
	}
	snapCommit = true
	tf.ClickAt(pt(360, 80))
	if math.Abs(pos.Peek()-0.7) > 0.001 {
		t.Fatalf("reentrant OnCommit clamp failed: pos=%.3f, want 0.7", pos.Peek())
	}
	snapCommit = false
	tf.Press(pt(280, 80), 0)
	tf.Advance(20 * time.Millisecond)
	tf.MoveTo(pt(120, 80))
	tf.SetWindowHidden(true)
	if math.Abs(pos.Peek()-0.7) > 0.001 {
		t.Fatalf("SetWindowHidden mid-drag did not restore origin: pos=%.3f, want 0.7", pos.Peek())
	}
	if tf.Animating() || tf.FrameRequested() {
		t.Fatal("SetWindowHidden kept animation frames pending")
	}

	// 4. SurfaceDrag + EdgeHide at 1.0 paints visible keyboard focus ring when Tab-focused.
	edgePos := ui.NewSignal(1.0)
	te := testkit.New(t, func() {
		compare.Compare(edgePos, compare.Options{
			Label: prop.Str("Edge focus"),
			Edge:  compare.EdgeHide,
		}, func() {
			ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(250, 250, 250)))
		}, func() {
			ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(20, 20, 20)))
		}).Style(s.Size(300, 140))
	}, testkit.WithSize(300, 140), testkit.WithReduceMotion(true))
	unfocusedTop := te.Image().RGBAAt(150, 1)
	te.Key(0, ui.KeyTab)
	focusedTop := te.Image().RGBAAt(150, 1)
	if unfocusedTop == focusedTop {
		t.Fatalf("SurfaceDrag+EdgeHide at 1.0 painted no focus indicator: unfocused=%v focused=%v", unfocusedTop, focusedTop)
	}

	// 5. RTL flick leftward reveals Before (pos -> 1.0) and high-contrast corner labels stay legible.
	rtlPos := ui.NewSignal(0.5)
	tr := testkit.New(t, func() {
		compare.Compare(rtlPos, compare.Options{
			Label:       prop.Str("RTL flick"),
			BeforeLabel: prop.Str("Before"),
			AfterLabel:  prop.Str("After"),
		}, func() {
			ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(20, 40, 70)))
		}, func() {
			ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(70, 40, 20)))
		}).Style(s.Size(400, 160))
	}, testkit.WithSize(400, 160), testkit.WithMode(theme.AppearanceDark), testkit.WithHighContrast(true))
	tr.SetDirection(ui.RightToLeft)
	tr.Frame()
	if !tr.HasText("Before") || !tr.HasText("After") {
		t.Fatal("high-contrast RTL corner labels missing")
	}
	tr.Press(pt(200, 80), 0)
	tr.Advance(10 * time.Millisecond)
	tr.MoveTo(pt(140, 80))
	tr.Advance(10 * time.Millisecond)
	tr.MoveTo(pt(70, 80))
	tr.Release(pt(70, 80))
	tr.SettleMotion(2 * time.Second)
	if rtlPos.Peek() != 1.0 {
		t.Fatalf("RTL fast leftward flick pos = %.3f, want 1.0 (Before)", rtlPos.Peek())
	}
}

func TestCompareNilAndNonFinitePositionThemesAndSubtreeThemed(t *testing.T) {
	nanPos := ui.NewSignal(math.NaN())
	h := testkit.New(t, func() {
		ui.Row().Style(s.Size(s.Fill, s.Fill)).Children(func() {
			compare.Compare(nanPos, compare.Options{
				BeforeLabel: prop.Str("Before"),
				AfterLabel:  prop.Str("After"),
				Radius:      12,
			}, func() {
				ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(240, 240, 240)))
			}, func() {
				ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(20, 20, 24)))
			}).Style(s.Size(200, 140))
			compare.Compare(nil, compare.Options{
				Radius: -4,
			}, func() {
				ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(40, 90, 160)))
			}, func() {
				ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(160, 90, 40)))
			}).Style(s.Size(200, 140))
		})
	}, testkit.WithSize(400, 140))

	// Rendering never mutates caller's NaN silently.
	if !math.IsNaN(nanPos.Peek()) {
		t.Fatalf("rendering mutated NaN position to %v", nanPos.Peek())
	}
	// Clicking nil-bound Compare works without panicking.
	h.ClickAt(pt(350, 70))
	h.SettleMotion(2 * time.Second)

	// Live theme switch across Light, Dark, Pure-Black OLED, HighContrast, and dynamic ui.Themed(signal).
	subtreeTheme := ui.NewSignal(theme.Theme(false))
	pos := ui.NewSignal(0.5)
	tp := testkit.New(t, func() {
		tok := theme.TokensOf()
		ui.Themed(subtreeTheme).Children(func() {
			compare.Compare(pos, compare.Options{
				BeforeLabel: prop.Str("Before"),
				AfterLabel:  prop.Str("After"),
				Radius:      tok.Peek().Radius.Panel,
			}, func() {
				ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(255, 255, 255)))
			}, func() {
				ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(0, 0, 0)))
			}).Style(s.Size(300, 160))
		})
	}, testkit.WithSize(300, 160))

	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		tp.SetMode(mode)
		if tp.Animating() || tp.FrameRequested() {
			t.Fatalf("mode %v left idle frames pending at rest", mode)
		}
	}
	// Dynamic ui.Themed(signal) subtree override switches cleanly without panics or leaks.
	subtreeTheme.Set(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack, HighContrast: true}).Theme)
	tp.SettleFrames(2)
	if tp.Animating() || tp.FrameRequested() {
		t.Fatal("dynamic ui.Themed(signal) left idle frames pending at rest")
	}
}

func TestComparePurePaintBudgetWindowToLocalAndMidFlightReduceMotion(t *testing.T) {
	// 1. Pure paint animation budget: steady glide frames must have Made == 0 and Measured == 0.
	pos := ui.NewSignal(0.2)
	reduce := ui.NewSignal(false)
	h := testkit.New(t, func() {
		theme.WithReducedMotion(reduce, func() {
			compare.Compare(pos, compare.Options{
				Label:       prop.Str("Budget compare"),
				BeforeLabel: prop.Str("Before"),
				AfterLabel:  prop.Str("After"),
			}, func() {
				ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(30, 100, 210)))
			}, func() {
				ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(210, 100, 30)))
			}).Style(s.Size(400, 180))
		})
	}, testkit.WithSize(400, 180))

	pos.Set(0.85)
	h.Frame() // trigger glide
	h.AssertBudget("compare glide steady frame", testkit.Budget{
		Made:     testkit.Zero,
		Measured: testkit.Zero,
	}, func() {
		h.Frame()
		h.Frame()
	})

	// Toggling ReduceMotion mid-flight settles immediately with zero pending frames.
	reduce.Set(true)
	h.Frame()
	if h.Animating() || h.FrameRequested() {
		t.Fatal("mid-flight ReduceMotion toggle did not settle Compare immediately")
	}

	// 2. WindowToLocal tracks 1:1 under a horizontally scaled ancestor (scaleX = 0.75).
	scaledPos := ui.NewSignal(0.5)
	ts := testkit.New(t, func() {
		ui.Box().Style(s.Size(400, 180), s.ScaleX(0.75), s.Origin(0, 0)).Children(func() {
			compare.Compare(scaledPos, compare.Options{
				Label:        prop.Str("Scaled compare"),
				DisableFlick: true,
			}, func() {
				ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(20, 120, 220)))
			}, func() {
				ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(220, 90, 40)))
			}).Style(s.Size(400, 180))
		})
	}, testkit.WithSize(400, 180), testkit.WithReduceMotion(true))

	// Local x=200 maps to window x=150; local x=300 (pos=0.75) maps to window x=225.
	ts.Press(pt(150, 90), 0)
	ts.Advance(20 * time.Millisecond)
	ts.MoveTo(pt(225, 90))
	ts.Release(pt(225, 90))
	if math.Abs(scaledPos.Peek()-0.75) > 0.03 {
		t.Fatalf("scaled ancestor drag pos = %.3f, want ~0.75", scaledPos.Peek())
	}

	// 3. Caller-owned root Draw/DrawOver/OnHover/Disabled and constant closures never clobber or emit StaticEffects.
	callerDraw, callerDrawOver, callerHover := 0, 0, 0
	constPos := ui.NewSignal(0.5)
	tc := testkit.New(t, func() {
		compare.Compare(constPos, compare.Options{
			Label:        prop.Str("Const label"),
			BeforeLabel:  prop.Str("B"),
			AfterLabel:   prop.Str("A"),
			Interaction:  compare.SurfaceDrag,
			Edge:         compare.EdgePeek,
			Radius:       8,
			Step:         0.05,
			DisableFlick: true,
		}, func() {
			ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(30, 90, 180)))
		}, func() {
			ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(180, 90, 30)))
		}).Style(s.Size(300, 140)).
			Disabled(false).
			Draw(func(_ *ui.Painter, _ ui.Rect) { callerDraw++ }).
			DrawOver(func(_ *ui.Painter, _ ui.Rect) { callerDrawOver++ }).
			OnHover(func(_ bool) { callerHover++ })
	}, testkit.WithSize(300, 140))

	tc.MoveTo(pt(150, 70))
	if callerDraw == 0 || callerDrawOver == 0 || callerHover == 0 {
		t.Fatalf("caller root slots clobbered: draw=%d drawOver=%d hover=%d", callerDraw, callerDrawOver, callerHover)
	}
}

func TestCompareDynamicSignalSwapAndDisabledContract(t *testing.T) {
	sigA := ui.NewSignal(0.5)
	sigB := ui.NewSignal(0.2)
	useB := ui.NewSignal(false)
	commits := 0

	h := testkit.New(t, func() {
		ui.DynamicOn(useB.Get, func(b bool) {
			sig := sigA
			if b {
				sig = sigB
			}
			compare.Compare(sig, compare.Options{
				DisableFlick: true,
				OnCommit:     func() { commits++ },
			}, func() {
				ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(20, 100, 200)))
			}, func() {
				ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(200, 120, 30)))
			}).Style(s.Size(400, 160))
		})
	}, testkit.WithSize(400, 160), testkit.WithReduceMotion(true))

	// Drag A to ~0.75, then swap to B via ui.DynamicOn: retired drag must not mutate B or commit.
	h.Press(pt(200, 80), 0)
	h.MoveTo(pt(300, 80))
	if math.Abs(sigA.Peek()-0.75) > 0.03 {
		t.Fatalf("preview on A = %.3f, want ~0.75", sigA.Peek())
	}
	useB.Set(true)
	h.Frame()
	h.Release(pt(300, 80))
	h.Frame()
	if math.Abs(sigB.Peek()-0.2) > 0.001 {
		t.Fatalf("target signal B mutated to %.3f, want 0.2", sigB.Peek())
	}
	if commits != 0 {
		t.Fatalf("signal swap during drag fired %d commits, want 0", commits)
	}

	// Verify native .Disabled() contract across root direct, root signal, and ancestor signal.
	var contractCommits int
	testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
		Build: func() ui.Element {
			pos := ui.NewSignal(0.5)
			return compare.Compare(pos, compare.Options{
				Label:    prop.Str("Contract compare"),
				OnCommit: func() { contractCommits++ },
			}, func() {
				ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(20, 100, 200)))
			}, func() {
				ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(200, 120, 30)))
			}).Style(s.Size(320, 140))
		},
		Trigger: func(th *testkit.Harness) {
			info, ok := th.AccessByRole(ui.RoleSlider, "Contract compare")
			if !ok {
				return
			}
			th.ClickAt(ui.Point{X: info.Bounds.X + info.Bounds.W*0.8, Y: info.Bounds.Y + info.Bounds.H*0.5})
		},
		Fires: func() int { return contractCommits },
	})
}

func TestCompareHandleOnlyHitTestTracksAnimatedHandleMidFlight(t *testing.T) {
	findSplitX := func(img *image.RGBA, y int) int {
		beforeCol := color.RGBA{20, 100, 200, 255}
		afterCol := color.RGBA{200, 120, 30, 255}
		lastBefore := -1
		firstAfter := -1
		for x := 0; x < img.Bounds().Dx(); x++ {
			c := img.RGBAAt(x, y)
			if colorNear(c, beforeCol, 6) {
				lastBefore = x
			} else if firstAfter < 0 && lastBefore >= 0 && colorNear(c, afterCol, 6) {
				firstAfter = x
			}
		}
		if lastBefore < 0 || firstAfter < 0 {
			return -1
		}
		return (lastBefore + firstAfter) / 2
	}

	// 1. Clicking the vacated old handle position mid-flight passes through to
	// the underlying slot button instead of being swallowed by a stale hit rect.
	t.Run("vacated old position hits underlying button", func(t *testing.T) {
		pos := ui.NewSignal(0.2)
		beforeClicks := 0
		h := testkit.New(t, func() {
			compare.Compare(pos, compare.Options{
				Interaction: compare.HandleOnly,
			}, func() {
				ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(20, 100, 200))).Children(func() {
					ui.ButtonBase().
						Style(s.Position(s.Absolute), s.Left(60), s.Top(60), s.Size(40, 40)).
						Label("Before Action").
						OnClick(func() { beforeClicks++ })
				})
			}, func() {
				ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(200, 120, 30)))
			}).Style(s.Size(400, 160))
		}, testkit.WithSize(400, 160))

		pos.Set(0.8)
		h.Frame()
		var splitX int
		for range 12 {
			h.Frame()
			splitX = findSplitX(h.Image(), 20)
			if splitX >= 170 && splitX <= 260 {
				break
			}
		}
		if splitX < 170 {
			t.Fatalf("handle did not animate away from old x=80, splitX=%d", splitX)
		}
		// Click vacated old position (x=80, y=80) where Before Action sits.
		h.ClickAt(pt(80, 80))
		if beforeClicks != 1 {
			t.Fatalf("vacated handle position swallowed underlying button click: clicks=%d", beforeClicks)
		}
	})

	// 2. Pressing and dragging on the live mid-flight visible handle captures
	// the rail drag without clicking an underlying button at that coordinate.
	t.Run("live visible handle starts drag mid-flight", func(t *testing.T) {
		pos := ui.NewSignal(0.2)
		underClicks := 0
		commits := 0
		h := testkit.New(t, func() {
			compare.Compare(pos, compare.Options{
				Interaction:  compare.HandleOnly,
				DisableFlick: true,
				OnCommit:     func() { commits++ },
			}, func() {
				ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(20, 100, 200))).Children(func() {
					ui.ButtonBase().
						Style(s.Position(s.Absolute), s.Left(140), s.Top(60), s.Size(160, 40)).
						Label("Mid Before").
						OnClick(func() { underClicks++ })
				})
			}, func() {
				ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(200, 120, 30))).Children(func() {
					ui.ButtonBase().
						Style(s.Position(s.Absolute), s.Left(140), s.Top(60), s.Size(160, 40)).
						Label("Mid After").
						OnClick(func() { underClicks++ })
				})
			}).Style(s.Size(400, 160))
		}, testkit.WithSize(400, 160))

		pos.Set(0.8)
		h.Frame()
		var splitX int
		for range 12 {
			h.Frame()
			splitX = findSplitX(h.Image(), 20)
			if splitX >= 170 && splitX <= 260 {
				break
			}
		}
		if splitX < 170 {
			t.Fatalf("handle did not reach mid-flight position, splitX=%d", splitX)
		}
		h.Press(pt(float32(splitX), 80), 0)
		h.MoveTo(pt(float32(splitX)-50, 80))
		h.Release(pt(float32(splitX)-50, 80))
		h.SettleMotion(2 * time.Second)
		if underClicks != 0 {
			t.Fatalf("live handle hit leaked to underlying button: underClicks=%d", underClicks)
		}
		if commits != 1 || pos.Peek() >= 0.7 {
			t.Fatalf("mid-flight handle drag did not commit expected drag: commits=%d pos=%.3f", commits, pos.Peek())
		}
	})
}

func TestCompareSecondaryPressOnSiblingCancelsDragAndKeepsKeyboardActive(t *testing.T) {
	pos := ui.NewSignal(0.5)
	commits := 0
	siblingClicks := 0

	h := testkit.New(t, func() {
		ui.Row().Style(s.Size(520, 160)).Children(func() {
			compare.Compare(pos, compare.Options{
				Label:        prop.Str("Sibling test compare"),
				DisableFlick: true,
				OnCommit:     func() { commits++ },
			}, func() {
				ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(20, 100, 200)))
			}, func() {
				ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(200, 120, 30)))
			}).Style(s.Size(400, 160))

			ui.ButtonBase().
				Style(s.Size(120, 160)).
				Label("Sibling").
				OnClick(func() { siblingClicks++ })
		})
	}, testkit.WithSize(520, 160), testkit.WithReduceMotion(true))

	// Primary press on handle, drag to ~0.75, move onto sibling button,
	// press & release secondary button (button=2) on sibling, then release primary.
	h.Press(pt(200, 80), 0)
	h.MoveTo(pt(300, 80))
	if math.Abs(pos.Peek()-0.75) > 0.03 {
		t.Fatalf("drag preview = %.3f, want ~0.75", pos.Peek())
	}
	h.MoveTo(pt(460, 80))
	h.PressButton(pt(460, 80), 2, 1)
	h.ReleaseButton(pt(460, 80), 2)
	h.Release(pt(460, 80))
	h.Frame()

	if math.Abs(pos.Peek()-0.5) > 0.001 {
		t.Fatalf("secondary press on sibling did not roll back Compare: pos=%.3f, want 0.5", pos.Peek())
	}
	if commits != 0 || siblingClicks != 0 {
		t.Fatalf("unexpected commits=%d siblingClicks=%d", commits, siblingClicks)
	}

	// Arrow keys must work immediately (PressActive must not remain stuck).
	h.Key(0, ui.KeyRight)
	if math.Abs(pos.Peek()-0.55) > 0.001 || commits != 1 {
		t.Fatalf("arrow key after sibling secondary cancel failed: pos=%.3f commits=%d", pos.Peek(), commits)
	}
}

func TestCompareLateAncestorDisableMidAnimationSettlesCleanly(t *testing.T) {
	pos := ui.NewSignal(0.2)
	disabled := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Box().Style(s.Size(400, 160)).Disabled(disabled).DimDisabled(false).Children(func() {
			compare.Compare(pos, compare.Options{}, func() {
				ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(20, 100, 200)))
			}, func() {
				ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(200, 120, 30)))
			}).Style(s.Size(s.Fill, s.Fill))
		})
	}, testkit.WithSize(400, 160))

	pos.Set(0.8)
	h.Frame()
	h.Frame()
	disabled.Set(true)
	h.SettleFrames(2)
	if h.Animating() || h.FrameRequested() {
		t.Fatalf("disabled Compare mid-animation stayed active: anim=%t req=%t", h.Animating(), h.FrameRequested())
	}
	h.AssertBudget("settled disabled compare", testkit.Budget{
		Made:     testkit.Zero,
		Measured: testkit.Zero,
	}, func() {
		h.Frame()
	})
}

func TestCompareReducedMotionKeepsFlickTarget(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		pos := ui.NewSignal(0.5)
		var commits []float64
		changes := 0
		h := testkit.New(t, func() {
			compare.Compare(pos, compare.Options{
				Label:    prop.Str("Flick compare"),
				OnChange: func() { changes++ },
				OnCommit: func() { commits = append(commits, pos.Peek()) },
			}, func() {
				ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(20, 120, 220)))
			}, nil).Style(s.Size(400, 200))
		}, testkit.WithSize(400, 200), testkit.WithReduceMotion(reduced))
		h.Press(pt(200, 100), 0)
		h.Advance(10 * time.Millisecond)
		h.MoveTo(pt(240, 100))
		h.Advance(10 * time.Millisecond)
		h.MoveTo(pt(280, 100))
		h.Release(pt(280, 100))
		if len(commits) != 1 || commits[0] != 1 || pos.Peek() != 1 {
			t.Fatalf("reduced=%t: commits=%v position=%v, want one commit at 1", reduced, commits, pos.Peek())
		}
		if changes != 3 {
			t.Fatalf("reduced=%t: got %d changes, want two moves and one flick", reduced, changes)
		}
		if rail := h.MustAccessByRole(ui.RoleSlider, "Flick compare"); rail.Now != 100 || rail.Value != "100%" {
			t.Fatalf("reduced=%t: slider on release reads %v (%q), want 100%%", reduced, rail.Now, rail.Value)
		}
		if !reduced {
			if !h.Animating() {
				t.Fatal("flick did not animate on release")
			}
			h.SettleMotion(2 * time.Second)
		}
		if got := h.Image().RGBAAt(390, 40); !colorNear(got, color.RGBA{20, 120, 220, 255}, 4) || h.Animating() || h.FrameRequested() {
			t.Fatalf("reduced=%t: flick did not settle at the edge: pixel=%v animating=%v pending=%v", reduced, got, h.Animating(), h.FrameRequested())
		}
	}
}
