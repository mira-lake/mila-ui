package compare_test

import (
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/compare"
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

func TestCompareSlowDragClickDoubleClickAndFlick(t *testing.T) {
	pos := 0.5
	changes, commits := 0, 0
	disableFlick := false

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		compare.Compare(c.Key("cmp"), &pos, compare.Options{
			Label:        "Scene compare",
			DisableFlick: disableFlick,
			OnChange:     func() { changes++ },
			OnCommit:     func() { commits++ },
		}, func() {
			ui.Box(c).Fill().Background(ui.RGB(20, 120, 220))
		}, func() {
			ui.Box(c).Fill().Background(ui.RGB(220, 90, 40))
		}).Size(400, 200)
	}, 400, 200)

	// Initial split at 50%: left is blue (before), right is orange (after).
	img := tt.Image()
	if got := img.RGBAAt(60, 100); !colorNear(got, color.RGBA{20, 120, 220, 255}, 4) {
		t.Fatalf("left side before pixel = %v, want blue", got)
	}
	if got := img.RGBAAt(340, 100); !colorNear(got, color.RGBA{220, 90, 40, 255}, 4) {
		t.Fatalf("right side after pixel = %v, want orange", got)
	}

	// Slow drag from 200 -> 300 (pause before release so velocity decays to 0).
	tt.Press(200, 100)
	tt.Advance(40 * time.Millisecond)
	tt.Move(250, 100)
	tt.Advance(80 * time.Millisecond)
	tt.Move(300, 100)
	tt.Advance(250 * time.Millisecond)
	tt.Release(300, 100)
	tt.Advance(600 * time.Millisecond)

	if math.Abs(pos-0.75) > 0.02 {
		t.Fatalf("slow drag position = %.3f, want ~0.75", pos)
	}
	if changes == 0 || commits != 1 {
		t.Fatalf("slow drag callbacks: changes=%d commits=%d, want changes>0 commits=1", changes, commits)
	}

	// Double-click near the handle (x=300) glides back to 0.5.
	tt.ClickAt(300, 100)
	tt.Advance(60 * time.Millisecond)
	tt.ClickAt(300, 100)
	tt.Advance(600 * time.Millisecond)
	if math.Abs(pos-0.5) > 0.02 {
		t.Fatalf("double-click handle reset position = %.3f, want 0.5", pos)
	}

	// Surface click at x=100 glides to 0.25.
	tt.ClickAt(100, 100)
	tt.Advance(600 * time.Millisecond)
	if math.Abs(pos-0.25) > 0.02 {
		t.Fatalf("surface click position = %.3f, want ~0.25", pos)
	}

	// Fast rightward flick glides to 1.0.
	tt.Press(100, 100)
	tt.Advance(10 * time.Millisecond)
	tt.Move(150, 100)
	tt.Advance(10 * time.Millisecond)
	tt.Move(220, 100)
	tt.Release(220, 100)
	tt.Advance(700 * time.Millisecond)
	if pos != 1.0 {
		t.Fatalf("fast rightward flick position = %.3f, want 1.0", pos)
	}

	// Fast leftward flick glides to 0.0.
	tt.Press(380, 100)
	tt.Advance(10 * time.Millisecond)
	tt.Move(310, 100)
	tt.Advance(10 * time.Millisecond)
	tt.Move(230, 100)
	tt.Release(230, 100)
	tt.Advance(700 * time.Millisecond)
	if pos != 0.0 {
		t.Fatalf("fast leftward flick position = %.3f, want 0.0", pos)
	}

	// DisableFlick stops even a fast flick right where released.
	pos = 0.5
	disableFlick = true
	tt.Frame()
	tt.Advance(500 * time.Millisecond)

	tt.Press(200, 100)
	tt.Advance(10 * time.Millisecond)
	tt.Move(260, 100)
	tt.Advance(10 * time.Millisecond)
	tt.Move(300, 100)
	tt.Release(300, 100)
	tt.Advance(600 * time.Millisecond)
	if math.Abs(pos-0.75) > 0.03 {
		t.Fatalf("DisableFlick fast drag position = %.3f, want ~0.75 (not snapped to edge)", pos)
	}
}

func TestCompareHandleOnlyPassThroughAndClipping(t *testing.T) {
	pos := 0.5
	beforeLeftClicks, beforeRightClicks := 0, 0
	afterLeftClicks, afterRightClicks := 0, 0

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		compare.Compare(c.Key("live"), &pos, compare.Options{
			Label:        "Live compare",
			Interaction:  compare.HandleOnly,
			DisableFlick: true,
		}, func() {
			ui.Box(c).Fill().Children(func() {
				if ui.Button(c.Key("bl"), "Before Left").Absolute().Left(20).Top(20).Size(120, 40).Clicked() {
					beforeLeftClicks++
				}
				if ui.Button(c.Key("br"), "Before Right").Absolute().Left(260).Top(20).Size(120, 40).Clicked() {
					beforeRightClicks++
				}
			})
		}, func() {
			ui.Box(c).Fill().Children(func() {
				if ui.Button(c.Key("al"), "After Left").Absolute().Left(20).Top(120).Size(120, 40).Clicked() {
					afterLeftClicks++
				}
				if ui.Button(c.Key("ar"), "After Right").Absolute().Left(260).Top(120).Size(120, 40).Clicked() {
					afterRightClicks++
				}
			})
		}).Size(400, 200)
	}, 400, 200)

	// At 50% (x=200): left half exposes before, right half exposes after.
	tt.ClickAt(80, 40)
	tt.ClickAt(320, 140)
	// Clipped-out buttons must not receive clicks.
	tt.ClickAt(320, 40)
	tt.ClickAt(80, 140)
	if beforeLeftClicks != 1 || afterRightClicks != 1 {
		t.Fatalf("visible clicks: beforeLeft=%d afterRight=%d, want 1 and 1", beforeLeftClicks, afterRightClicks)
	}
	if beforeRightClicks != 0 || afterLeftClicks != 0 {
		t.Fatalf("clipped clicks leaked: beforeRight=%d afterLeft=%d, want 0 and 0", beforeRightClicks, afterLeftClicks)
	}

	// Dragging outside the divider hit band does not move the divider.
	tt.Press(80, 100)
	tt.Advance(20 * time.Millisecond)
	tt.Move(140, 100)
	tt.Release(140, 100)
	if math.Abs(pos-0.5) > 0.001 {
		t.Fatalf("dragging outside handle moved HandleOnly position to %.3f", pos)
	}

	// Dragging on the divider hit band (x=200 -> x=320) moves it cleanly.
	tt.Press(200, 100)
	tt.Advance(20 * time.Millisecond)
	tt.Move(320, 100)
	tt.Advance(200 * time.Millisecond)
	tt.Release(320, 100)
	if math.Abs(pos-0.8) > 0.02 {
		t.Fatalf("dragging divider handle moved position to %.3f, want ~0.8", pos)
	}

	// Now x=260..320 exposes Before Right; clicking x=280 hits Before Right.
	tt.ClickAt(280, 40)
	if beforeRightClicks != 1 {
		t.Fatalf("after moving divider to 0.8, beforeRightClicks=%d, want 1", beforeRightClicks)
	}
}

func TestCompareEdgePeekAndEdgeHide(t *testing.T) {
	pos := 1.0
	edge := compare.EdgePeek
	cornerClicks, midEdgeClicks := 0, 0
	reduced := true

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		compare.Compare(c.Key("edge"), &pos, compare.Options{
			Label:        "Edge compare",
			Interaction:  compare.HandleOnly,
			Edge:         edge,
			DisableFlick: true,
			ReduceMotion: reduced,
		}, func() {
			ui.Box(c).Fill().Children(func() {
				if ui.Button(c.Key("top-right"), "Corner").Absolute().Right(0).Top(0).Size(24, 30).Clicked() {
					cornerClicks++
				}
				if ui.Button(c.Key("mid-right"), "MidEdge").Absolute().Right(0).Top(85).Size(24, 30).Clicked() {
					midEdgeClicks++
				}
			})
		}, func() {
			ui.Box(c).Fill().Background(ui.RGB(40, 40, 48))
		}).Size(400, 200)
	}, 400, 200)

	// EdgePeek at 1.0: top-right corner stays unobstructed, while centered right edge grabs the divider.
	tt.ClickAt(392, 15)
	if cornerClicks != 1 {
		t.Fatalf("EdgePeek blocked top-right corner button: cornerClicks=%d", cornerClicks)
	}
	tt.Press(394, 100)
	tt.Advance(20 * time.Millisecond)
	tt.Move(240, 100)
	tt.Release(240, 100)
	if pos > 0.7 {
		t.Fatalf("EdgePeek centered tab failed to pull divider back: pos=%.3f", pos)
	}

	// EdgeHide at 1.0 in HandleOnly: centered right edge passes straight through to underlying UI.
	pos = 1.0
	edge = compare.EdgeHide
	tt.Frame()
	tt.ClickAt(392, 100)
	if midEdgeClicks != 1 {
		t.Fatalf("EdgeHide at 1.0 did not pass centered edge click through: midEdgeClicks=%d", midEdgeClicks)
	}

	// External host change back to 0.5 immediately restores handle interactivity even under ReduceMotion.
	pos = 0.5
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleSlider, "Edge compare"); !ok {
		t.Fatal("EdgeHide rail did not restore slider role immediately after host moved position to 0.5")
	}
	tt.Press(200, 100)
	tt.Advance(20 * time.Millisecond)
	tt.Move(120, 100)
	tt.Release(120, 100)
	if math.Abs(pos-0.3) > 0.03 {
		t.Fatalf("restored handle drag after EdgeHide failed: pos=%.3f, want ~0.3", pos)
	}
}

func TestCompareKeyboardRTLAndAccessibility(t *testing.T) {
	pos := 0.5
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		compare.Compare(c.Key("kbd"), &pos, compare.Options{
			Label:        "Diff compare",
			Step:         0.1,
			ReduceMotion: true,
		}, func() {
			ui.Box(c).Fill().Background(ui.RGB(30, 150, 90))
		}, func() {
			ui.Box(c).Fill().Background(ui.RGB(180, 60, 60))
		}).Size(400, 180)
	}, 400, 180)

	info, ok := tt.AccessByRole(ui.RoleSlider, "Diff compare")
	if !ok {
		t.Fatal("missing RoleSlider accessibility node")
	}
	if info.Value != "50%" {
		t.Fatalf("initial accessible value = %q, want 50%%", info.Value)
	}

	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if math.Abs(pos-0.6) > 0.001 {
		t.Fatalf("LTR KeyRight pos = %.3f, want 0.6", pos)
	}
	tt.Key(ui.Shift, ui.KeyLeft)
	if math.Abs(pos-0.3) > 0.001 {
		t.Fatalf("LTR Shift+KeyLeft pos = %.3f, want 0.3", pos)
	}
	tt.Key(0, ui.KeyHome)
	if pos != 0 {
		t.Fatalf("KeyHome pos = %.3f, want 0", pos)
	}
	tt.Key(0, ui.KeyEnd)
	if pos != 1 {
		t.Fatalf("KeyEnd pos = %.3f, want 1", pos)
	}

	// RTL mirrors horizontal arrows and painted sides.
	pos = 0.75
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	img := tt.Image()
	// In RTL with pos=0.75, leading (before, green) covers right 75% [100..400], after (red) covers left 25% [0..100].
	if got := img.RGBAAt(30, 90); !colorNear(got, color.RGBA{180, 60, 60, 255}, 4) {
		t.Fatalf("RTL left pixel = %v, want after (red)", got)
	}
	if got := img.RGBAAt(350, 90); !colorNear(got, color.RGBA{30, 150, 90, 255}, 4) {
		t.Fatalf("RTL right pixel = %v, want before (green)", got)
	}
	tt.Key(0, ui.KeyLeft)
	if math.Abs(pos-0.85) > 0.001 {
		t.Fatalf("RTL KeyLeft pos = %.3f, want 0.85", pos)
	}
}

func TestCompareGuardsRebindCancelHiddenDisabledAndReentrancy(t *testing.T) {
	p1, p2 := 0.5, 0.2
	active := &p1
	disabled, ancestorDisabled, hiddenRoute := false, false, false
	clampMax := false
	commits := 0

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		box := ui.Box(c).Size(400, 180).Hidden(hiddenRoute)
		box.Children(func() {
			compare.Compare(c.Key("guarded"), active, compare.Options{
				Label:        "Guarded",
				BeforeLabel:  "Before",
				AfterLabel:   "After",
				Disabled:     disabled,
				DisableFlick: true,
				OnChange: func() {
					if clampMax && *active > 0.6 {
						*active = 0.6
					}
				},
				OnCommit: func() { commits++ },
			}, func() {
				ui.Box(c).Fill().Background(ui.RGB(24, 28, 36))
			}, func() {
				ui.Box(c).Fill().Background(ui.RGB(50, 44, 38))
			}).Fill()
		})
		if ancestorDisabled {
			box.Disabled(true)
		}
	}, 400, 180)

	// PressCanceled restores drag origin without firing OnCommit.
	tt.Press(200, 90)
	tt.Advance(20 * time.Millisecond)
	tt.Move(320, 90)
	if p1 <= 0.6 {
		t.Fatalf("expected active drag to move p1, got %.3f", p1)
	}
	tt.CancelPress()
	if math.Abs(p1-0.5) > 0.001 {
		t.Fatalf("CancelPress did not restore drag origin: p1=%.3f", p1)
	}
	if commits != 0 {
		t.Fatalf("CancelPress must not commit: commits=%d", commits)
	}

	// Rebinding to a different pointer jumps immediately and discards in-flight drag.
	tt.Press(200, 90)
	tt.Advance(20 * time.Millisecond)
	tt.Move(300, 90)
	active = &p2
	tt.Frame()
	tt.Move(350, 90)
	tt.Release(350, 90)
	if math.Abs(p2-0.2) > 0.001 {
		t.Fatalf("rebound pointer was mutated by retired drag: p2=%.3f", p2)
	}

	// Late ancestor Disabled(true) cuts input cleanly.
	ancestorDisabled = true
	tt.Frame()
	tt.Frame()
	tt.ClickAt(320, 90)
	if math.Abs(p2-0.2) > 0.001 {
		t.Fatalf("late ancestor Disabled allowed click: p2=%.3f", p2)
	}
	ancestorDisabled = false
	tt.Frame()
	tt.Frame()

	// Hidden route and hidden window settle with zero idle animation frames.
	p2 = 0.8
	hiddenRoute = true
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("hidden route kept animation frames pending")
	}
	hiddenRoute = false
	tt.Frame()

	// Reentrant OnChange clamping settles cleanly.
	clampMax = true
	tt.ClickAt(360, 90)
	tt.Advance(500 * time.Millisecond)
	if math.Abs(p2-0.6) > 0.001 {
		t.Fatalf("reentrant OnChange clamp failed: p2=%.3f, want 0.6", p2)
	}
}

func TestCompareResizeClipAndHitSynchronization(t *testing.T) {
	pos := 0.5
	w := float32(400)
	beforeClicks, afterClicks := 0, 0

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		compare.Compare(c.Key("resize"), &pos, compare.Options{
			Interaction: compare.HandleOnly,
		}, func() {
			ui.Box(c).Fill().Background(ui.RGB(25, 115, 225)).Children(func() {
				if ui.Button(c.Key("b-mid"), "BeforeMid").Absolute().Left(300).Top(40).Size(60, 40).Clicked() {
					beforeClicks++
				}
			})
		}, func() {
			ui.Box(c).Fill().Background(ui.RGB(225, 95, 35)).Children(func() {
				if ui.Button(c.Key("a-mid"), "AfterMid").Absolute().Left(440).Top(40).Size(60, 40).Clicked() {
					afterClicks++
				}
			})
		}).Size(w, 180)
	}, 800, 180)

	// Widen from 400 -> 800 on a single frame: 50% split must immediately move to x=400.
	w = 800
	tt.Frame()
	img := tt.Image()
	if got := img.RGBAAt(260, 120); !colorNear(got, color.RGBA{25, 115, 225, 255}, 4) {
		t.Fatalf("widened frame left-of-center pixel = %v, want blue (before)", got)
	}
	if got := img.RGBAAt(540, 120); !colorNear(got, color.RGBA{225, 95, 35, 255}, 4) {
		t.Fatalf("widened frame right-of-center pixel = %v, want orange (after)", got)
	}
	tt.ClickAt(330, 60)
	tt.ClickAt(470, 60)
	if beforeClicks != 1 || afterClicks != 1 {
		t.Fatalf("widened clicks: before=%d after=%d, want 1 and 1", beforeClicks, afterClicks)
	}

	// Narrow from 800 -> 400 on a single frame: 50% split must immediately move to x=200 without gap.
	w = 400
	tt.Frame()
	img = tt.Image()
	if got := img.RGBAAt(120, 120); !colorNear(got, color.RGBA{25, 115, 225, 255}, 4) {
		t.Fatalf("narrowed frame left pixel = %v, want blue (before)", got)
	}
	if got := img.RGBAAt(280, 120); !colorNear(got, color.RGBA{225, 95, 35, 255}, 4) {
		t.Fatalf("narrowed frame right pixel = %v, want orange (after)", got)
	}
	// x=330 is now in the right half (after), so BeforeMid must not receive clicks.
	tt.ClickAt(330, 60)
	if beforeClicks != 1 {
		t.Fatalf("narrowed clipped before button leaked click: beforeClicks=%d", beforeClicks)
	}
}

func TestCompareKeyboardActivationDoesNotReadIdleCursor(t *testing.T) {
	pos := 0.5
	commits := 0
	hostEnter := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		c.OnWindowShortcut(0, ui.KeyEnter, func() { hostEnter++ })
		compare.Compare(c.Key("kbd-click"), &pos, compare.Options{
			Label:    "Surface compare",
			OnCommit: func() { commits++ },
		}, func() {
			ui.Box(c).Fill().Background(ui.RGB(40, 80, 160))
		}, func() {
			ui.Box(c).Fill().Background(ui.RGB(160, 80, 40))
		}).Size(400, 180)
	}, 400, 180)

	info, ok := tt.AccessByRole(ui.RoleSlider, "Surface compare")
	if !ok {
		t.Fatal("missing RoleSlider accessibility node")
	}
	if info.Min != 0 || info.Max != 100 || math.Abs(info.Now-50) > 0.01 || math.Abs(info.Step-5) > 0.01 {
		t.Fatalf("unexpected AT slider range/step: min=%.2f max=%.2f now=%.2f step=%.2f", info.Min, info.Max, info.Now, info.Step)
	}

	// Park the idle mouse cursor on the far left, focus via Tab, and press Space/Enter.
	tt.Move(40, 90)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	tt.Key(0, ui.KeyEnter)
	tt.Advance(400 * time.Millisecond)
	if math.Abs(pos-0.5) > 0.001 || commits != 0 {
		t.Fatalf("Space/Enter on focused SurfaceDrag jumped to idle pointer: pos=%.3f commits=%d", pos, commits)
	}
	if hostEnter != 1 {
		t.Fatalf("focused slider swallowed host Enter shortcut: hostEnter=%d, want 1", hostEnter)
	}
}

func TestCompareSameFrameLateAncestorDisableVetoesInput(t *testing.T) {
	pos := 0.5
	changes, commits := 0, 0
	lateDisable := false

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		box := ui.Box(c).Size(400, 180)
		box.Children(func() {
			compare.Compare(c.Key("late-dis"), &pos, compare.Options{
				Label:    "Late disabled",
				OnChange: func() { changes++ },
				OnCommit: func() { commits++ },
			}, func() {
				ui.Box(c).Fill().Background(ui.RGB(40, 80, 160))
			}, func() {
				ui.Box(c).Fill().Background(ui.RGB(160, 80, 40))
			}).Fill()
		})
		if lateDisable {
			box.Disabled(true)
		}
	}, 400, 180)

	// Focus slider while enabled, then flip lateDisable=true on the exact frame a key arrives.
	tt.Key(0, ui.KeyTab)
	lateDisable = true
	tt.Key(0, ui.KeyRight)
	if math.Abs(pos-0.5) > 0.001 || changes != 0 || commits != 0 {
		t.Fatalf("same-frame late ancestor Disabled allowed key edit: pos=%.3f changes=%d commits=%d", pos, changes, commits)
	}

	// Re-enable, drag preview to >0.70, then apply lateDisable=true on the exact release frame:
	// OnCommit must be vetoed AND uncommitted drag preview must roll back to origin (0.5).
	lateDisable = false
	tt.Frame()
	tt.Frame()
	tt.Press(200, 90)
	tt.Advance(20 * time.Millisecond)
	tt.Move(320, 90)
	if pos < 0.70 {
		t.Fatalf("drag preview did not update position before late disable: pos=%.3f", pos)
	}
	prevCommits := commits
	lateDisable = true
	tt.Release(320, 90)
	tt.Frame()
	if commits != prevCommits {
		t.Fatalf("same-frame late ancestor Disabled fired OnCommit on release: before=%d after=%d", prevCommits, commits)
	}
	if math.Abs(pos-0.5) > 0.001 {
		t.Fatalf("late ancestor Disabled on release left uncommitted drag preview: pos=%.3f, want 0.5", pos)
	}

	// If the host simultaneously writes its own position alongside late disable, preserve host value.
	lateDisable = false
	tt.Frame()
	tt.Frame()
	tt.Press(200, 90)
	tt.Advance(20 * time.Millisecond)
	tt.Move(320, 90)
	if pos < 0.70 {
		t.Fatalf("second drag preview did not move: pos=%.3f", pos)
	}
	pos = 0.25
	lateDisable = true
	tt.Release(320, 90)
	tt.Frame()
	if math.Abs(pos-0.25) > 0.001 {
		t.Fatalf("late disable rollback clobbered concurrent host write: pos=%.3f, want 0.25", pos)
	}
}

func TestCompareInitiallyHiddenRouteFineStepVerticalShiftWindowHideAndFocusRing(t *testing.T) {
	// 1. Initially Hidden(true) route must never schedule animation frames when target changes.
	hiddenPos := 0.2
	hidden := true
	th := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Box(c).Size(400, 160).Hidden(hidden).Children(func() {
			compare.Compare(c.Key("init-hidden"), &hiddenPos, compare.Options{}, func() {
				ui.Box(c).Fill().Background(ui.RGB(30, 100, 210))
			}, func() {
				ui.Box(c).Fill().Background(ui.RGB(210, 100, 30))
			}).Fill()
		})
	}, 400, 160)
	hiddenPos = 0.8
	th.Frame()
	if th.FramePending() {
		t.Fatal("initially hidden route scheduled animation frames when position changed")
	}
	hidden = false
	th.Frame()
	if got := th.Image().RGBAAt(260, 80); !colorNear(got, color.RGBA{30, 100, 210, 255}, 4) {
		t.Fatalf("newly revealed route did not land directly at 0.8 endpoint: pixel=%v", got)
	}

	// 2. Ultra-fine Step precision (1e-10), non-decimal caller precision, Shift+Up/Down,
	// OnCommit reentrancy, and SetWindowHidden mid-drag.
	ultraPos := 0.5
	tu := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		compare.Compare(c.Key("ultra-fine"), &ultraPos, compare.Options{
			Label:        "Ultra fine",
			Step:         1e-10,
			ReduceMotion: true,
		}, func() {
			ui.Box(c).Fill().Background(ui.RGB(20, 120, 220))
		}, func() {
			ui.Box(c).Fill().Background(ui.RGB(220, 90, 40))
		}).Size(400, 160)
	}, 400, 160)
	tu.Key(0, ui.KeyTab)
	tu.Key(0, ui.KeyRight)
	if math.Abs(ultraPos-(0.5+1e-10)) > 1e-13 {
		t.Fatalf("ultra-fine Step=1e-10 rounded away: pos=%.14f", ultraPos)
	}
	if info, ok := tu.AccessByRole(ui.RoleSlider, "Ultra fine"); !ok || math.Abs(info.Step-1e-8) > 1e-11 || math.Abs(info.Now-ultraPos*100) > 1e-9 {
		t.Fatalf("unexpected ultra-fine AT readout: ok=%v now=%.12f step=%.12f", ok, info.Now, info.Step)
	}

	pos := 0.123456789123
	snapCommit := false
	tf := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		compare.Compare(c.Key("fine"), &pos, compare.Options{
			Label:        "Fine step",
			Step:         0.05,
			ReduceMotion: true,
			OnCommit: func() {
				if snapCommit && pos > 0.7 {
					pos = 0.7
				}
			},
		}, func() {
			ui.Box(c).Fill().Background(ui.RGB(20, 120, 220))
		}, func() {
			ui.Box(c).Fill().Background(ui.RGB(220, 90, 40))
		}).Size(400, 160)
	}, 400, 160)
	tf.Key(0, ui.KeyTab)
	tf.Key(0, ui.KeyRight)
	if math.Abs(pos-0.173456789123) > 1e-12 {
		t.Fatalf("Step truncated existing caller precision: pos=%.14f, want 0.173456789123", pos)
	}
	tf.Key(ui.Shift, ui.KeyUp)
	if math.Abs(pos-0.323456789123) > 1e-12 {
		t.Fatalf("Shift+KeyUp coarse step failed: pos=%.14f, want 0.323456789123", pos)
	}
	tf.Key(ui.Shift, ui.KeyDown)
	if math.Abs(pos-0.173456789123) > 1e-12 {
		t.Fatalf("Shift+KeyDown coarse step failed: pos=%.14f, want 0.173456789123", pos)
	}
	// OnCommit reentrancy clamps committed value cleanly.
	snapCommit = true
	tf.ClickAt(360, 80)
	if math.Abs(pos-0.7) > 0.001 {
		t.Fatalf("reentrant OnCommit clamp failed: pos=%.3f, want 0.7", pos)
	}
	snapCommit = false
	// SetWindowHidden mid-drag restores drag origin and stops animation frames.
	tf.Press(280, 80)
	tf.Advance(20 * time.Millisecond)
	tf.Move(120, 80)
	tf.SetWindowHidden(true)
	if math.Abs(pos-0.7) > 0.001 {
		t.Fatalf("SetWindowHidden mid-drag did not restore origin: pos=%.3f, want 0.7", pos)
	}
	if tf.FramePending() {
		t.Fatal("SetWindowHidden kept animation frames pending")
	}

	// 3. SurfaceDrag + EdgeHide at 1.0 paints visible keyboard focus ring when Tab-focused.
	edgePos := 1.0
	te := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		compare.Compare(c.Key("edge-focus"), &edgePos, compare.Options{
			Label:        "Edge focus",
			Edge:         compare.EdgeHide,
			ReduceMotion: true,
		}, func() {
			ui.Box(c).Fill().Background(ui.RGB(250, 250, 250))
		}, func() {
			ui.Box(c).Fill().Background(ui.RGB(20, 20, 20))
		}).Size(300, 140)
	}, 300, 140)
	unfocusedTop := te.Image().RGBAAt(150, 1)
	te.Key(0, ui.KeyTab)
	focusedTop := te.Image().RGBAAt(150, 1)
	if unfocusedTop == focusedTop {
		t.Fatalf("SurfaceDrag+EdgeHide at 1.0 painted no focus indicator: unfocused=%v focused=%v", unfocusedTop, focusedTop)
	}

	// 4. RTL flick leftward reveals Before (pos -> 1.0) and high-contrast corner labels stay legible.
	hcApp := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark, HighContrast: true})
	rtlPos := 0.5
	tr := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(hcApp.Theme)
		compare.Compare(c.Key("rtl-flick"), &rtlPos, compare.Options{
			Label:       "RTL flick",
			BeforeLabel: "Before",
			AfterLabel:  "After",
		}, func() {
			ui.Box(c).Fill().Background(ui.RGB(20, 40, 70))
		}, func() {
			ui.Box(c).Fill().Background(ui.RGB(70, 40, 20))
		}).Size(400, 160)
	}, 400, 160)
	tr.SetDirection(ui.RightToLeft)
	tr.Frame()
	if !tr.HasText("Before") || !tr.HasText("After") {
		t.Fatal("high-contrast RTL corner labels missing")
	}
	tr.Press(200, 80)
	tr.Advance(10 * time.Millisecond)
	tr.Move(140, 80)
	tr.Advance(10 * time.Millisecond)
	tr.Move(70, 80)
	tr.Release(70, 80)
	tr.Advance(700 * time.Millisecond)
	if rtlPos != 1.0 {
		t.Fatalf("RTL fast leftward flick pos = %.3f, want 1.0 (Before)", rtlPos)
	}
}

func TestCompareNilAndNonFinitePositionAndThemes(t *testing.T) {
	nanPos := math.NaN()
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Row(c).Fill().Children(func() {
			compare.Compare(c.Key("nan"), &nanPos, compare.Options{
				BeforeLabel: "Before",
				AfterLabel:  "After",
				Radius:      12,
			}, func() {
				ui.Box(c).Fill().Background(ui.RGB(240, 240, 240))
			}, func() {
				ui.Box(c).Fill().Background(ui.RGB(20, 20, 24))
			}).Size(200, 140)
			compare.Compare(c.Key("nil"), nil, compare.Options{
				Radius: -4,
			}, func() {
				ui.Box(c).Fill().Background(ui.RGB(40, 90, 160))
			}, func() {
				ui.Box(c).Fill().Background(ui.RGB(160, 90, 40))
			}).Size(200, 140)
		})
	}, 400, 140)

	// Rendering never mutates caller's NaN silently.
	if !math.IsNaN(nanPos) {
		t.Fatalf("rendering mutated NaN position to %v", nanPos)
	}
	// Clicking nil-bound Compare works without panicking.
	tt.ClickAt(350, 70)
	tt.Advance(500 * time.Millisecond)

	// Verify all three base appearances render cleanly without panics.
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
		pos := 0.5
		tp := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(app.Theme)
			compare.Compare(c.Key("theme"), &pos, compare.Options{
				BeforeLabel: "Before",
				AfterLabel:  "After",
				Radius:      theme.TokensOf(c).Radius.Panel,
			}, func() {
				ui.Box(c).Fill().Background(ui.RGB(255, 255, 255))
			}, func() {
				ui.Box(c).Fill().Background(ui.RGB(0, 0, 0))
			}).Size(300, 160)
		}, 300, 160)
		if tp.FramePending() {
			t.Fatalf("mode %v left idle frames pending at rest", mode)
		}
	}
}
