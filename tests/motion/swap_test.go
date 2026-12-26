package motion_test

import (
	"bytes"
	"math"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func easeOutCubicTest(t float32) float32 {
	if t <= 0 {
		return 0
	}
	if t >= 1 {
		return 1
	}
	u := 1 - t
	return 1 - u*u*u
}

func TestTextSwapInterruptionPoses(t *testing.T) {
	for _, direction := range []motion.TextSwapDirection{motion.TextSwapUp, motion.TextSwapDown} {
		dir, sign := "up", float32(1)
		if direction == motion.TextSwapDown {
			dir, sign = "down", -1
		}
		for _, tc := range []struct {
			name, next string
			advance    time.Duration
			reverse    bool // incoming label still has a visible exit pose
		}{
			{"early-reverse", "A", 32 * time.Millisecond, true},
			{"late-reverse", "A", 160 * time.Millisecond, false},
			{"replace", "C", 32 * time.Millisecond, false},
		} {
			t.Run(dir+"/"+tc.name, func(t *testing.T) {
				const shift = float32(9)
				label := ui.NewSignal("A")
				h := testkit.New(t, func() {
					ui.Row().Style(
						s.Width(s.Fill), s.Height(s.Fill),
						s.Align(s.Start), s.Background(s.RGB(0, 0, 0)),
					).Children(func() {
						motion.TextSwap(label, motion.TextSwapOptions{
							Direction: direction,
							Shift:     shift,
							Build: func(txt string, _ s.Color, _ bool) ui.Element {
								return ui.Box().Style(s.Width(90), s.Height(40)).Children(func() {
									left := float32(4 + (txt[0]-'A')*10)
									ui.Box().Style(
										s.Position(s.Absolute), s.Left(left), s.Top(12),
										s.Width(6), s.Height(16), s.Background(s.RGB(255, 255, 255)),
									)
									ui.Text(txt).Style(s.Position(s.Absolute), s.Left(50), s.Top(12))
								})
							},
						})
					})
				}, testkit.WithSize(100, 50), testkit.WithMode(theme.AppearanceDark))

				type pose struct {
					y   float32
					ink uint8
				}
				sample := func(txt string) pose {
					t.Helper()
					r := h.MustFind(txt)
					img := h.Image()
					x := 6 + int(txt[0]-'A')*10
					var ink uint8
					for y := 0; y < img.Bounds().Dy(); y++ {
						ink = max(ink, img.RGBAAt(x, y).R)
					}
					return pose{r.Y, ink}
				}

				baseline := sample("A")
				label.Set("B")
				h.Advance(tc.advance)
				old, current := sample("A"), sample("B")
				if tc.reverse && (old.ink == 0 || current.ink == 0) {
					t.Fatalf("expected two visible marks before reversal: old=%+v cur=%+v", old, current)
				}

				// Interrupt and step one 16ms frame; verify smooth continuation from exact pre-interrupt poses.
				label.Set(tc.next)
				h.Frame()

				p := float32(16) / float32(220)
				exitT := easeOutCubicTest(p / 0.68)
				enterYScale := 1 - easeOutCubicTest(p)

				// Outgoing B continues smoothly from current.y toward baseline.y - sign*shift.
				curRelY := current.y - baseline.y
				wantOutY := baseline.y + curRelY + (-sign*shift-curRelY)*exitT
				gotOut := sample("B")
				if math.Abs(float64(gotOut.y-wantOutY)) > 0.35 {
					t.Errorf("outgoing B jumped: got y=%.3f, want %.3f (pre-interrupt %.3f)", gotOut.y, wantOutY, current.y)
				}

				// Incoming continues from old.y on early reverse, or enters from baseline.y + sign*shift.
				startInRelY := sign * shift
				if tc.reverse {
					startInRelY = old.y - baseline.y
				}
				wantInY := baseline.y + startInRelY*enterYScale
				gotIn := sample(tc.next)
				if math.Abs(float64(gotIn.y-wantInY)) > 0.35 {
					t.Errorf("incoming %s jumped: got y=%.3f, want %.3f", tc.next, gotIn.y, wantInY)
				}

				h.SettleMotion(time.Second)
				if got := sample(tc.next); got != baseline || h.Animating() || h.FrameRequested() {
					t.Fatalf("settled pose=%+v, want %+v, animating=%v requested=%v",
						got, baseline, h.Animating(), h.FrameRequested())
				}
			})
		}
	}
}

func TestTextSwapStableWidthPaintBudgetAccessibilityAndRapidInterrupt(t *testing.T) {
	for _, dir := range []motion.TextSwapDirection{motion.TextSwapUp, motion.TextSwapDown} {
		name := "up"
		if dir == motion.TextSwapDown {
			name = "down"
		}
		t.Run(name, func(t *testing.T) {
			label := ui.NewSignal("Indexing 42 workspace files…")
			h := testkit.New(t, func() {
				tok := theme.TokensOf()
				ui.Row().Style(
					s.Width(s.Fill), s.Height(s.Fill),
					s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
					s.Padding(16), s.Gap(8), s.Align(s.Center),
				).Children(func() {
					motion.TextSwap(label, motion.TextSwapOptions{
						Direction: dir,
						Color:     func() s.Color { return tok.Get().Text.Primary },
					})
					ui.Text("0.8 s").Style(
						s.FontSize(12),
						s.TextColor(func() s.Color { return tok.Get().Text.Muted }),
						s.NoShrink(true),
					)
				})
			}, testkit.WithSize(420, 64), testkit.WithMode(theme.AppearanceDark))

			if h.Animating() || h.FrameRequested() {
				t.Fatal("initial TextSwap mount should not schedule frames")
			}
			tailBefore := h.MustFind("0.8 s")

			// Swap from long label to short label: holds max(old, new) width and animates paint-only.
			label.Set("Ready")
			h.Frame()
			if !h.Animating() && !h.FrameRequested() {
				t.Fatal("changing TextSwap label did not start transition")
			}

			var midPix []byte
			h.AssertBudget("textswap-mid-frames-paint-only", testkit.Budget{
				Made:     testkit.Zero,
				Measured: testkit.Zero,
			}, func() {
				h.Advance(64 * time.Millisecond)
				midPix = slices.Clone(h.Image().Pix)
				saveInspectPNG(t, h.Tester, "swap-"+name+"-mid")

				if !h.HasText("Ready") {
					t.Fatal("missing incoming label mid-swap")
				}
				if _, ghost := h.AccessNamed("Indexing 42 workspace files…"); ghost {
					t.Fatal("outgoing ghost leaked into accessibility tree")
				}
				h.MustAccessNamed("Ready")

				tailMid := h.MustFind("0.8 s")
				if tailMid.X != tailBefore.X {
					t.Fatalf("trailing sibling shifted at mid-swap: before=%.1f mid=%.1f", tailBefore.X, tailMid.X)
				}

				// Second half (after outgoing opacity hits 0): width STILL held until settle!
				h.Advance(64 * time.Millisecond)
				tailLate := h.MustFind("0.8 s")
				if tailLate.X != tailBefore.X {
					t.Fatalf("trailing sibling shifted in second half: before=%.1f late=%.1f", tailBefore.X, tailLate.X)
				}
			})

			// Settle completely.
			h.SettleMotion(time.Second)
			if h.Animating() || h.FrameRequested() {
				t.Fatal("TextSwap did not settle to zero pending frames")
			}
			if bytes.Equal(midPix, h.Image().Pix) {
				t.Fatal("TextSwap mid-frame matched settled frame")
			}

			// Rapid A -> B -> A interruption settles cleanly without stuck ghosts.
			label.Set("正在编译项目…")
			h.Frame()
			h.Advance(50 * time.Millisecond)
			label.Set("Ready")
			h.Frame()
			h.Advance(48 * time.Millisecond)
			if _, ghost := h.AccessNamed("正在编译项目…"); ghost {
				t.Fatal("interrupted outgoing CJK ghost leaked into accessibility tree")
			}
			h.SettleMotion(time.Second)
			if h.Animating() || h.FrameRequested() {
				t.Fatal("rapid A->B->A TextSwap interruption did not settle")
			}
		})
	}
}

func TestTextSwapGuardsAndAccessHidden(t *testing.T) {
	t.Run("guards", func(t *testing.T) {
		for _, tc := range []struct {
			name                                       string
			optReduce, sysReduce, disable, hide, inact bool
		}{
			{"instance-reduce", true, false, false, false, false},
			{"system-reduce", false, true, false, false, false},
			{"disabled-ancestor", false, false, true, false, false},
			{"window-hidden", false, false, false, true, false},
			{"window-inactive", false, false, false, false, true},
		} {
			t.Run(tc.name, func(t *testing.T) {
				label := ui.NewSignal("Running")
				optReduce := ui.NewSignal(tc.optReduce)
				disabled := ui.NewSignal(tc.disable)
				h := testkit.New(t, func() {
					tok := theme.TokensOf()
					ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Disabled(disabled).Children(func() {
						theme.WithReducedMotion(optReduce, func() {
							motion.TextSwap(label, motion.TextSwapOptions{
								Color: func() s.Color { return tok.Get().Text.Primary },
							})
						})
					})
				}, testkit.WithSize(320, 64), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(tc.sysReduce))

				if tc.hide {
					h.SetWindowHidden(true)
				}
				if tc.inact {
					h.SetWindowActive(false)
				}
				label.Set("Completed")
				h.Frame()
				if h.Animating() || h.FrameRequested() {
					t.Fatalf("%s: TextSwap scheduled frames under guard", tc.name)
				}
				if !h.HasText("Completed") {
					t.Fatalf("%s: updated text missing", tc.name)
				}
			})
		}
	})

	t.Run("access-hidden-and-late-disabled-and-offscreen", func(t *testing.T) {
		label := ui.NewSignal("Connecting")
		lateDisabled := ui.NewSignal(false)
		var sc ui.Element
		h := testkit.New(t, func() {
			tok := theme.TokensOf()
			sc = ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Overflow(s.Scroll))
			sc.Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Children(func() {
					btn := ui.ButtonBase().Label(func() string { return "Status " + label.Get() })
					btn.Children(func() {
						motion.TextSwap(label, motion.TextSwapOptions{
							AccessHidden: true,
							Color:        func() s.Color { return tok.Get().Text.Primary },
							Shift:        float32(math.NaN()),
							Duration:     -time.Millisecond,
						})
					})
					ui.Box().Style(s.Width(s.Fill), s.Height(400))
				})
			})
			sc.Disabled(lateDisabled)
		}, testkit.WithSize(320, 80), testkit.WithMode(theme.AppearanceDark))

		label.Set("Connected")
		h.Frame()
		h.Advance(48 * time.Millisecond)
		if _, dup := h.AccessByRole(ui.RoleText, "Connected"); dup {
			t.Fatal("AccessHidden TextSwap exposed duplicate RoleText node")
		}
		h.MustAccessByRole(ui.RoleButton, "Status Connected")

		// Late parent Disabled settles in-flight swap.
		lateDisabled.Set(true)
		h.Frame()
		h.Frame()
		if h.Animating() || h.FrameRequested() {
			t.Fatal("late parent Disabled did not settle TextSwap")
		}
		lateDisabled.Set(false)
		h.Frame()
		h.Frame()

		// Offscreen TextSwap does not schedule frames on change.
		sc.ScrollTo(0, 260)
		h.Frame()
		label.Set("Offscreen update")
		h.Frame()
		if h.Animating() || h.FrameRequested() {
			t.Fatal("offscreen TextSwap scheduled animation frames")
		}
	})
}

func TestTextSwapControllerOwnerScopedGatingAndDisabledTrees(t *testing.T) {
	t.Run("enter-from-hidden", func(t *testing.T) {
		type state struct {
			label      string
			visible    bool
			suppress   bool
			allowEnter bool
		}
		st := ui.NewSignal(state{label: "Running", visible: false, suppress: true, allowEnter: false})
		var ctrl *motion.TextSwapController

		h := testkit.New(t, func() {
			tok := theme.TokensOf()
			owner := ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16))
			ctrl = motion.NewTextSwap(owner, func() string { return st.Get().label }, motion.TextSwapStepOptions{
				Color:                func() s.Color { return tok.Get().Text.Primary },
				Visible:              func() bool { return st.Get().visible },
				Suppress:             func() bool { return st.Get().suppress },
				AllowEnterFromHidden: func() bool { return st.Get().allowEnter },
			})
			owner.Children(func() {
				ui.Show(func() bool { return st.Get().visible }, func() {
					motion.RenderTextSwap(ctrl, motion.TextSwapOptions{
						Color: func() s.Color { return tok.Get().Text.Primary },
					})
				})
			})
		}, testkit.WithSize(260, 64), testkit.WithMode(theme.AppearanceDark))

		if h.Animating() || h.FrameRequested() {
			t.Fatal("initial hidden owner-scoped swap should not animate")
		}
		st.Set(state{label: "Failed", visible: true, suppress: false, allowEnter: true})
		h.Frame()
		if !ctrl.Active().Peek() || (!h.Animating() && !h.FrameRequested()) {
			t.Fatal("AllowEnterFromHidden did not animate first reveal")
		}
		h.SettleMotion(time.Second)
		if ctrl.Active().Peek() {
			t.Fatal("owner-scoped enter did not settle")
		}
	})

	t.Run("hidden-route", func(t *testing.T) {
		routeHidden := ui.NewSignal(false)
		label := ui.NewSignal("Connecting")
		var ctrl *motion.TextSwapController

		h := testkit.New(t, func() {
			tok := theme.TokensOf()
			owner := ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Hidden(routeHidden)
			ctrl = motion.NewTextSwap(owner, label, motion.TextSwapStepOptions{
				Color: func() s.Color { return tok.Get().Text.Primary },
			})
			owner.Children(func() {
				motion.RenderTextSwap(ctrl, motion.TextSwapOptions{
					Color: func() s.Color { return tok.Get().Text.Primary },
				})
			})
		}, testkit.WithSize(260, 64), testkit.WithMode(theme.AppearanceDark))

		routeHidden.Set(true)
		h.Frame()
		label.Set("Indexed")
		h.Frame()
		if ctrl.Active().Peek() || h.Animating() || h.FrameRequested() {
			t.Fatalf("owner-scoped TextSwap ticked under Hidden(true): active=%v animating=%v requested=%v",
				ctrl.Active().Peek(), h.Animating(), h.FrameRequested())
		}
	})

	t.Run("separate-owner-and-render-disabled-trees", func(t *testing.T) {
		label := ui.NewSignal("First")
		ownerDisabled := ui.NewSignal(false)
		renderDisabled := ui.NewSignal(false)
		var ctrl *motion.TextSwapController

		h := testkit.New(t, func() {
			ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				owner := ui.Box().Style(s.Width(24), s.Height(24))
				ctrl = motion.NewTextSwap(owner, label, motion.TextSwapStepOptions{})
				ctrl.WatchDisabled(owner)
				motion.RenderTextSwap(ctrl, motion.TextSwapOptions{}).Disabled(renderDisabled)
				owner.Disabled(ownerDisabled)
			})
		}, testkit.WithSize(160, 40), testkit.WithMode(theme.AppearanceDark))

		label.Set("Second")
		h.Frame()
		if !ctrl.Active().Peek() {
			t.Fatal("expected active swap before disable")
		}

		ownerDisabled.Set(true)
		h.Frame()
		h.Frame()
		if ctrl.Active().Peek() || h.Animating() || h.FrameRequested() {
			t.Fatal("owner Disabled did not settle swap")
		}

		renderDisabled.Set(true)
		ownerDisabled.Set(false)
		h.Frame()
		h.Frame()
		if ctrl.Active().Peek() {
			t.Fatal("swap unexpectedly active while render disabled")
		}

		renderDisabled.Set(false)
		h.Frame()
		h.Frame()
		label.Set("Third")
		h.Frame()
		if !ctrl.Active().Peek() {
			t.Fatal("swap did not recover after re-enabling")
		}
		renderDisabled.Set(true)
		h.Frame()
		h.Frame()
		if ctrl.Active().Peek() || h.Animating() || h.FrameRequested() {
			t.Fatal("render Disabled did not settle swap")
		}
	})

	t.Run("exiting-renderer-does-not-affect-disabled-replacement", func(t *testing.T) {
		key := ui.NewSignal("old")
		label := ui.NewSignal("One")
		disabled := ui.NewSignal(false)
		var ctrl *motion.TextSwapController

		h := testkit.New(t, func() {
			ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				owner := ui.Box().Style(s.Width(24), s.Height(24))
				ctrl = motion.NewTextSwap(owner, label, motion.TextSwapStepOptions{})
				ui.DynamicOn(key.Get, func(k string) {
					z := 0
					if k == "old" {
						z = 1
					}
					motion.RenderTextSwap(ctrl, motion.TextSwapOptions{}).Disabled(disabled).Style(
						s.ZIndex(z),
						ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: time.Second}}),
						s.Exit(s.Opacity(0)),
					)
				})
			})
		}, testkit.WithSize(160, 40), testkit.WithMode(theme.AppearanceDark))

		label.Set("Two")
		h.Frame()
		h.Advance(32 * time.Millisecond)
		if !ctrl.Active().Peek() {
			t.Fatal("expected active swap before replacing renderer")
		}
		disabled.Set(true)
		key.Set("new")
		h.Frame()
		h.Frame()
		label.Set("Three")
		h.Frame()
		if ctrl.Active().Peek() {
			t.Fatal("exiting renderer let a changed label roll inside its disabled replacement")
		}
	})
}

func TestTextSwapExitGhostExcludedFromSelectionAndFocus(t *testing.T) {
	t.Run("select-all-copy", func(t *testing.T) {
		label := ui.NewSignal("OLD")
		h := testkit.New(t, func() {
			tok := theme.TokensOf()
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(8)).Selectable().Children(func() {
				ui.Text("First").Style(s.TextColor(func() s.Color { return tok.Get().Text.Primary }))
				motion.TextSwap(label, motion.TextSwapOptions{
					Color: func() s.Color { return tok.Get().Text.Primary },
				})
				ui.Text("Last").Style(s.TextColor(func() s.Color { return tok.Get().Text.Primary }))
			})
		}, testkit.WithSize(320, 140), testkit.WithMode(theme.AppearanceDark))

		label.Set("NEW")
		h.Frame()
		h.Advance(64 * time.Millisecond)
		h.MustClick("First")
		h.Key(ui.Cmd, ui.KeyA)
		h.Key(ui.Cmd, ui.KeyC)
		if got := h.Clipboard(); got != "First\nNEW\nLast" {
			t.Fatalf("Select All + Copy mid-swap = %q, want %q", got, "First\nNEW\nLast")
		}
	})

	t.Run("custom-ghost-not-focusable", func(t *testing.T) {
		label := ui.NewSignal("OLD")
		h := testkit.New(t, func() {
			tok := theme.TokensOf()
			ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(8)).Children(func() {
				ui.Button("Before")
				motion.TextSwap(label, motion.TextSwapOptions{
					Color: func() s.Color { return tok.Get().Text.Primary },
					Build: func(txt string, _ s.Color, _ bool) ui.Element {
						return ui.Button(txt)
					},
				})
				ui.Button("After")
			})
		}, testkit.WithSize(360, 80), testkit.WithMode(theme.AppearanceDark))

		label.Set("NEW")
		h.Frame()
		h.Advance(48 * time.Millisecond)
		for range 6 {
			h.Key(0, ui.KeyTab)
			if h.Focused("OLD") {
				t.Fatal("outgoing TextSwap ghost received keyboard focus")
			}
		}
	})
}

func TestTextSwapRapidInterruptionPreservesMaxWidthAndReleasesReservations(t *testing.T) {
	label := ui.NewSignal("Long label with many characters")
	h := testkit.New(t, func() {
		tok := theme.TokensOf()
		ui.Row().Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
			s.Padding(16), s.Gap(8), s.Align(s.Center),
		).Children(func() {
			motion.TextSwap(label, motion.TextSwapOptions{
				Color: func() s.Color { return tok.Get().Text.Primary },
			})
			ui.Text("0.8 s").Style(
				s.FontSize(12),
				s.TextColor(func() s.Color { return tok.Get().Text.Muted }),
				s.NoShrink(true),
			)
		})
	}, testkit.WithSize(460, 64), testkit.WithMode(theme.AppearanceDark))

	tailBefore := h.MustFind("0.8 s")

	// Long -> Short, then interrupt with New: sibling X must hold steady at the
	// wider reserved width until the entire chain settles.
	label.Set("Short")
	h.Frame()
	h.Advance(32 * time.Millisecond)
	tailFirst := h.MustFind("0.8 s")
	if tailFirst.X != tailBefore.X {
		t.Fatalf("sibling shifted during first handoff: before=%.1f first=%.1f", tailBefore.X, tailFirst.X)
	}

	label.Set("New")
	h.Frame()
	for _, step := range []time.Duration{32 * time.Millisecond, 48 * time.Millisecond, 48 * time.Millisecond} {
		h.Advance(step)
		tailMid := h.MustFind("0.8 s")
		if tailMid.X != tailBefore.X {
			t.Fatalf("sibling X collapsed during interrupted handoff: before=%.1f mid=%.1f", tailBefore.X, tailMid.X)
		}
		if _, dup := h.AccessNamed("Long label with many characters"); dup {
			t.Fatal("reserved long width label leaked into accessibility tree")
		}
		if _, dup := h.AccessNamed("Short"); dup {
			t.Fatal("outgoing ghost label leaked into accessibility tree")
		}
	}

	// Once settled, reservations release cleanly and no frames remain pending.
	h.SettleMotion(time.Second)
	if h.Animating() || h.FrameRequested() {
		t.Fatal("interrupted TextSwap chain did not settle")
	}
	tailSettled := h.MustFind("0.8 s")
	if tailSettled.X >= tailBefore.X {
		t.Fatalf("width reservation did not release after settle: before=%.1f settled=%.1f", tailBefore.X, tailSettled.X)
	}
}

func TestTextSwapStaticConstantMeasuredWidthStabilityAndCallerDraw(t *testing.T) {
	t.Run("static-constant-and-named-string", func(t *testing.T) {
		type statusLabel string
		for _, tc := range []struct {
			name   string
			reduce bool
			hidden bool
		}{
			{"normal", false, false},
			{"reduced", true, false},
			{"hidden", false, true},
		} {
			t.Run(tc.name, func(t *testing.T) {
				h := testkit.New(t, func() {
					ui.Column().Style(s.Padding(12)).Hidden(tc.hidden).Children(func() {
						theme.WithReducedMotion(ui.NewSignal(tc.reduce), func() {
							motion.TextSwap("Ready", motion.TextSwapOptions{})
							motion.TextSwap(statusLabel("Named"), motion.TextSwapOptions{})
							host := ui.Box()
							ctrl := motion.NewTextSwap(host, "OwnerStatic", motion.TextSwapStepOptions{})
							host.Children(func() { ctrl.Render(motion.TextSwapOptions{}) })
						})
					})
				}, testkit.WithSize(240, 120), testkit.WithMode(theme.AppearanceDark))
				if h.Animating() || h.FrameRequested() {
					t.Fatal("static TextSwap scheduled animation frames")
				}
				if !tc.hidden && (!h.HasText("Ready") || !h.HasText("Named") || !h.HasText("OwnerStatic")) {
					t.Fatal("static TextSwap did not render constant labels")
				}
			})
		}
	})

	t.Run("incoming-stable-selection-and-build-counts", func(t *testing.T) {
		label := ui.NewSignal("Alpha")
		colorSig := ui.NewSignal(s.RGB(240, 240, 240))
		inMounts := map[string]int{}
		inCleanups := map[string]int{}

		h := testkit.New(t, func() {
			ui.Column().Selectable().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(8)).Children(func() {
				motion.TextSwap(label, motion.TextSwapOptions{
					Color: colorSig.Get,
				})
				motion.TextSwap(label, motion.TextSwapOptions{
					Color: colorSig.Get,
					Build: func(txt string, _ s.Color, ghost bool) ui.Element {
						if !ghost {
							inMounts[txt]++
							ui.OnCleanup(func() { inCleanups[txt]++ })
						}
						return ui.Text("custom:" + txt)
					},
				})
			})
		}, testkit.WithSize(320, 120), testkit.WithMode(theme.AppearanceDark))

		if inMounts["Alpha"] != 1 || inCleanups["Alpha"] != 0 {
			t.Fatalf("initial custom Build counts = mounts %d cleanups %d, want 1/0",
				inMounts["Alpha"], inCleanups["Alpha"])
		}

		// Select all text, then change only color: selection and custom incoming stay intact.
		h.Click("Alpha")
		h.Command("selectAll")
		h.Command("copy")
		if got := h.Clipboard(); got != "Alpha\ncustom:Alpha" {
			t.Fatalf("initial selection = %q", got)
		}
		colorSig.Set(s.RGB(120, 200, 255))
		h.Frame()
		h.Command("copy")
		if got := h.Clipboard(); got != "Alpha\ncustom:Alpha" {
			t.Fatalf("color-only update broke text selection: %q", got)
		}
		if inMounts["Alpha"] != 1 || inCleanups["Alpha"] != 0 {
			t.Fatalf("color-only update remounted custom incoming: mounts=%d cleanups=%d",
				inMounts["Alpha"], inCleanups["Alpha"])
		}

		// Swap Alpha -> Beta, select Beta mid-swap, settle: incoming Beta is NOT remounted on settle.
		label.Set("Beta")
		h.Frame()
		h.Advance(40 * time.Millisecond)
		if inMounts["Beta"] != 1 || inCleanups["Beta"] != 0 {
			t.Fatalf("mid-swap Beta counts = mounts %d cleanups %d, want 1/0",
				inMounts["Beta"], inCleanups["Beta"])
		}
		h.Click("Beta")
		h.Command("selectAll")
		h.SettleMotion(time.Second)
		h.Command("copy")
		if got := h.Clipboard(); got != "Beta\ncustom:Beta" {
			t.Fatalf("swap settlement lost text selection: %q", got)
		}
		if inMounts["Beta"] != 1 || inCleanups["Beta"] != 0 {
			t.Fatalf("swap settlement remounted custom incoming Beta: mounts=%d cleanups=%d",
				inMounts["Beta"], inCleanups["Beta"])
		}
	})

	t.Run("measured-max-width-beyond-four-labels", func(t *testing.T) {
		// Start on a short-byte but wide-glyph label ("WWWW"), then interrupt
		// rapidly across 6 narrower labels that have strictly more bytes.
		label := ui.NewSignal("WWWW")
		h := testkit.New(t, func() {
			ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(8)).Children(func() {
				motion.TextSwap(label, motion.TextSwapOptions{}).Style(s.FontSize(16))
				ui.Text("After").Style(s.FontSize(16), s.NoShrink(true))
			})
		}, testkit.WithSize(400, 64), testkit.WithMode(theme.AppearanceDark))

		afterWide := h.MustFind("After").X
		narrowLongByteLabels := []string{
			"iiiiii",
			"jjjjjjj",
			"llllllll",
			"ttttttttt",
			"..........",
			"iiiiiiiiiii",
		}
		for _, next := range narrowLongByteLabels {
			label.Set(next)
			h.Frame()
			h.Advance(24 * time.Millisecond)
			if got := h.MustFind("After").X; got < afterWide-0.5 {
				t.Fatalf("sibling shifted left during %q: got %.1f, want >= %.1f", next, got, afterWide)
			}
		}

		// After settling, width reservation releases to the final narrower label.
		h.SettleMotion(time.Second)
		if settledX := h.MustFind("After").X; settledX >= afterWide {
			t.Fatalf("width reservation did not release after settle: wide=%.1f settled=%.1f", afterWide, settledX)
		}
	})

	t.Run("caller-draw-coexists-with-disabled-probe-both-orders", func(t *testing.T) {
		marker := s.RGB(20, 220, 80)
		// Order 1: TextSwap returned element chained with caller Draw.
		{
			label := ui.NewSignal("First")
			disabled := ui.NewSignal(false)
			var swapEl ui.Element
			h := testkit.New(t, func() {
				ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGB(0, 0, 0)), s.Padding(12)).Disabled(disabled).Children(func() {
					swapEl = motion.TextSwap(label, motion.TextSwapOptions{}).Style(s.FontSize(16), s.TextColor(s.RGB(255, 255, 255))).Draw(func(p *ui.Painter, r ui.Rect) {
						p.Fill(ui.Rect{X: r.X, Y: r.Y, W: 8, H: 8}, marker, 0)
					})
				})
			}, testkit.WithSize(200, 64), testkit.WithoutTheme())
			b := swapEl.Bounds()
			if px := h.Image().RGBAAt(int(b.X+2), int(b.Y+2)); px.G < 180 {
				t.Fatalf("caller Draw on TextSwap was clobbered: pixel=%v", px)
			}
			label.Set("Second")
			h.Frame()
			h.Advance(32 * time.Millisecond)
			disabled.Set(true)
			h.Frame()
			h.Frame()
			if h.Animating() || h.FrameRequested() {
				t.Fatal("caller Draw clobbered TextSwap disabled probe")
			}
			h.Close()
		}

		// Order 2 & 3: WatchDisabled installed before and after caller Draw on host.
		for _, drawFirst := range []bool{true, false} {
			name := "watch-then-draw"
			if drawFirst {
				name = "draw-then-watch"
			}
			t.Run(name, func(t *testing.T) {
				label := ui.NewSignal("First")
				disabled := ui.NewSignal(false)
				var host ui.Element
				var ctrl *motion.TextSwapController
				h := testkit.New(t, func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGB(0, 0, 0)), s.Padding(12)).Disabled(disabled).Children(func() {
						host = ui.Box().Style(s.Width(120), s.Height(36))
						drawFn := func(p *ui.Painter, r ui.Rect) {
							p.Fill(ui.Rect{X: r.X, Y: r.Y, W: 8, H: 8}, marker, 0)
						}
						if drawFirst {
							host.Draw(drawFn)
						}
						ctrl = motion.NewTextSwap(host, label, motion.TextSwapStepOptions{})
						ctrl.WatchDisabled(host)
						if !drawFirst {
							host.Draw(drawFn)
						}
						host.Children(func() { ctrl.Render(motion.TextSwapOptions{}) })
					})
				}, testkit.WithSize(200, 80), testkit.WithoutTheme())

				b := host.Bounds()
				if px := h.Image().RGBAAt(int(b.X+2), int(b.Y+2)); px.G < 180 {
					t.Fatalf("%s: host Draw was clobbered: pixel=%v", name, px)
				}
				label.Set("Second")
				h.Frame()
				h.Advance(32 * time.Millisecond)
				if !ctrl.Active().Peek() {
					t.Fatalf("%s: expected active swap before disabling", name)
				}
				disabled.Set(true)
				h.Frame()
				h.Frame()
				if ctrl.Active().Peek() || h.Animating() || h.FrameRequested() {
					t.Fatalf("%s: WatchDisabled failed to stop swap on disable", name)
				}
				h.Close()
			})
		}
	})
}

func TestTextSwapRenderClearsDisabledStateOnUnmount(t *testing.T) {
	label := ui.NewSignal("First")
	mounted := ui.NewSignal(true)
	branchDisabled := ui.NewSignal(true)
	var ctrl *motion.TextSwapController

	h := testkit.New(t, func() {
		owner := ui.Column().Style(s.Size(200, 80))
		ctrl = motion.NewTextSwap(owner, label, motion.TextSwapStepOptions{
			Duration: 200 * time.Millisecond,
		})
		owner.Children(func() {
			ui.Show(mounted, func() {
				ui.Box().Disabled(branchDisabled.Get).Children(func() {
					ctrl.Render(motion.TextSwapOptions{})
				})
			})
		})
	}, testkit.WithSize(200, 80))

	// Paint once while mounted in a disabled branch, then unmount it.
	h.Frame()
	mounted.Set(false)
	h.Frame()

	// Remount in an enabled branch and immediately update text before the next paint.
	branchDisabled.Set(false)
	mounted.Set(true)
	label.Set("Second")
	h.Frame()
	if !ctrl.Active().Peek() {
		t.Fatal("stale renderDisabled suppressed swap after disabled render branch unmounted")
	}
	h.Settle(time.Second)
}

func TestSwapProbeRetirement(t *testing.T) {
	mounted := ui.NewSignal(true)
	txt := ui.NewSignal("A")
	var ctrl *motion.TextSwapController
	h := testkit.New(t, func() {
		owner := ui.Column().Style(s.Size(160, 100))
		ctrl = motion.NewTextSwap(owner, txt, motion.TextSwapStepOptions{})
		owner.Children(func() {
			ui.Show(mounted, func() { ctrl.WatchDisabled(ui.Box().Style(s.Size(20)).Disabled(true)) })
			ctrl.Render(motion.TextSwapOptions{})
		})
	})
	mounted.Set(false)
	h.Frame()
	txt.Set("B")
	h.Frame()
	if !ctrl.Active().Peek() {
		t.Error("retired probe blocked transition")
	}
}

func TestSwapParentShrink(t *testing.T) {
	width := ui.NewSignal(float32(320))
	txt := ui.NewSignal("Long label in a shrinking container")
	var wrap ui.Element
	h := testkit.New(t, func() {
		ui.Row().Style(s.Width(width)).Children(func() { wrap = motion.TextSwap(txt, motion.TextSwapOptions{}) })
	})
	txt.Set("B")
	h.Frame()
	width.Set(50)
	h.Frame()
	if got := wrap.LayoutBounds().W; got > 50 {
		t.Errorf("width after shrink %v", got)
	}
}

func TestSwapCustomColor(t *testing.T) {
	txt := ui.NewSignal("A")
	ink := ui.NewSignal(s.RGB(240, 30, 50))
	var ghost s.Color
	h := testkit.New(t, func() {
		owner := ui.Column().Style(s.Size(160, 100))
		ctrl := motion.NewTextSwap(owner, txt, motion.TextSwapStepOptions{})
		owner.Children(func() {
			ctrl.Render(motion.TextSwapOptions{Color: ink.Get, Build: func(text string, c s.Color, old bool) ui.Element {
				if old {
					ghost = c
				}
				return ui.Text(text).Style(s.TextColor(c))
			}})
		})
	})
	before := h.SnapshotRGBA()
	ink.Set(s.RGB(10, 250, 40))
	made := h.Stats().Made
	h.Frame()
	if testkit.ImagesEqual(before, h.SnapshotRGBA()) || made != h.Stats().Made {
		t.Error("incoming did not recolor in place")
	}
	prev := ink.Peek()
	txt.Set("B")
	ink.Set(s.RGB(30, 30, 230))
	h.Frame()
	if ghost != prev {
		t.Errorf("ghost color %v want %v", ghost, prev)
	}
}

func TestMotionOwnerRetirement(t *testing.T) {
	mounted := ui.NewSignal(true)
	txt := ui.NewSignal("A")
	var ctrl *motion.TextSwapController
	var x *ui.Animated
	h := testkit.New(t, func() {
		ui.Show(mounted, func() {
			owner := ui.Column().Style(s.Size(160, 100))
			ctrl = motion.NewTextSwap(owner, txt, motion.TextSwapStepOptions{})
			owner.Children(func() { ctrl.Render(motion.TextSwapOptions{}) })
			x = motion.TrackedAnimated(0, motion.SpringRow, nil)
		})
	})
	x.Set(1)
	txt.Set("B")
	h.Frame()
	if !ctrl.Active().Peek() || x.Settled() {
		t.Fatal("animations did not start")
	}
	mounted.Set(false)
	h.Frame()
	if ctrl.Active().Peek() || !x.Settled() {
		t.Fatalf("retired swap active=%v tracked settled=%v", ctrl.Active().Peek(), x.Settled())
	}
}
