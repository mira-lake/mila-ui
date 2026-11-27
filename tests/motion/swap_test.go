package motion_test

import (
	"bytes"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTextSwapStableWidthAccessibilityAndRapidInterrupt(t *testing.T) {
	for _, dir := range []motion.TextSwapDirection{motion.TextSwapUp, motion.TextSwapDown} {
		name := "up"
		if dir == motion.TextSwapDown {
			name = "down"
		}
		t.Run(name, func(t *testing.T) {
			label := "Indexing 42 workspace files…"
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				ui.Row(c).Fill().Background(c.Theme().Background).Padding(16).Gap(8).AlignItems(ui.Center).Children(func() {
					c.Key("swap")
					motion.TextSwap(c, label, motion.TextSwapOptions{
						Direction: dir,
						Color:     c.Theme().Text,
					})
					ui.Text(c, "0.8 s").FontSize(12).TextColor(c.Theme().TextMuted).Shrink(0)
				})
			}, 420, 64)

			if tt.FramePending() {
				t.Fatal("initial TextSwap mount should not schedule frames")
			}
			tailBefore, ok := tt.Find("0.8 s")
			if !ok {
				t.Fatal("missing trailing sibling")
			}

			// Swap from long label to short label: slot holds max(old, new) width through the entire swap.
			label = "Ready"
			tt.Frame()
			if !tt.FramePending() {
				t.Fatal("changing TextSwap label did not start transition")
			}
			tt.Advance(80 * time.Millisecond)
			midPix := slices.Clone(tt.Image().Pix)
			saveInspectPNG(t, tt, "swap-"+name+"-mid")

			if !tt.HasText("Ready") {
				t.Fatal("missing incoming label mid-swap")
			}
			if _, ghost := tt.Access("Indexing 42 workspace files…"); ghost {
				t.Fatal("outgoing ghost leaked into accessibility tree")
			}
			if _, cur := tt.Access("Ready"); !cur {
				t.Fatal("incoming label missing from accessibility tree")
			}
			tailMid, _ := tt.Find("0.8 s")
			if tailMid.X != tailBefore.X {
				t.Fatalf("trailing sibling shifted at 80ms: before=%.1f mid=%.1f", tailBefore.X, tailMid.X)
			}

			// Second half (160ms, after outgoing opacity reaches 0): width STILL held until settle!
			tt.Advance(80 * time.Millisecond)
			tailLate, _ := tt.Find("0.8 s")
			if tailLate.X != tailBefore.X {
				t.Fatalf("trailing sibling shifted at 160ms: before=%.1f late=%.1f", tailBefore.X, tailLate.X)
			}

			// Settle completely.
			tt.Advance(200 * time.Millisecond)
			if tt.FramePending() {
				t.Fatal("TextSwap did not settle to zero pending frames")
			}
			if bytes.Equal(midPix, tt.Image().Pix) {
				t.Fatal("TextSwap mid-frame matched settled frame")
			}

			// Rapid A -> B -> A interruption settles cleanly without stuck ghosts.
			label = "正在编译项目…"
			tt.Frame()
			tt.Advance(70 * time.Millisecond)
			label = "Ready"
			tt.Frame()
			tt.Advance(60 * time.Millisecond)
			if _, ghost := tt.Access("正在编译项目…"); ghost {
				t.Fatal("interrupted outgoing CJK ghost leaked into accessibility tree")
			}
			tt.Advance(300 * time.Millisecond)
			if tt.FramePending() {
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
				label := "Running"
				optReduce := tc.optReduce
				disabled := tc.disable
				tt := ui.NewTesterWith(func(c *ui.Context) {
					c.SetTheme(theme.Theme(true))
					ui.Row(c).Fill().Padding(16).Disabled(disabled).Children(func() {
						c.Key("s")
						motion.TextSwap(c, label, motion.TextSwapOptions{
							ReduceMotion: optReduce,
							Color:        c.Theme().Text,
						})
					})
				}, 320, 64, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: tc.sysReduce}})

				if tc.hide {
					tt.SetWindowHidden(true)
				}
				if tc.inact {
					tt.SetWindowActive(false)
				}
				label = "Completed"
				tt.Frame()
				if tt.FramePending() {
					t.Fatalf("%s: TextSwap scheduled frames under guard", tc.name)
				}
				if !tt.HasText("Completed") {
					t.Fatalf("%s: updated text missing", tc.name)
				}
			})
		}
	})

	t.Run("access-hidden-and-late-disabled-and-offscreen", func(t *testing.T) {
		label := "Connecting"
		lateDisabled := false
		var sv ui.ScrollState
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			sc := ui.Scroll(c.Key("sc")).Fill().TrackScroll(&sv)
			sc.Children(func() {
				ui.Column(c).FillWidth().Padding(16).Children(func() {
					btn := ui.ButtonBase(c.Key("btn")).Label("Status " + label)
					btn.Children(func() {
						c.Key("swap")
						motion.TextSwap(c, label, motion.TextSwapOptions{
							AccessHidden: true,
							Color:        c.Theme().Text,
							Shift:        float32(math.NaN()),
							Duration:     -time.Millisecond,
						})
					})
					ui.Box(c).FillWidth().Height(400)
				})
			})
			sc.Disabled(lateDisabled)
		}, 320, 80)

		label = "Connected"
		tt.Frame()
		tt.Advance(60 * time.Millisecond)
		if _, dup := tt.AccessByRole(ui.RoleText, "Connected"); dup {
			t.Fatal("AccessHidden TextSwap exposed duplicate RoleText node")
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "Status Connected"); !ok {
			t.Fatal("enclosing button label missing")
		}

		// Late parent Disabled settles in-flight swap.
		lateDisabled = true
		tt.Frame()
		tt.Frame()
		if tt.FramePending() {
			t.Fatal("late parent Disabled did not settle TextSwap")
		}
		lateDisabled = false
		tt.Frame()
		tt.Frame()

		// Offscreen TextSwap does not schedule frames on change.
		sv.Y = 260
		tt.Frame()
		label = "Offscreen update"
		tt.Frame()
		if tt.FramePending() {
			t.Fatal("offscreen TextSwap scheduled animation frames")
		}
	})
}

func TestTextSwapStateOwnerScopedGating(t *testing.T) {
	label := "Running"
	visible := false
	suppress := true
	allowEnter := false
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		owner := ui.Row(c.Key("owner")).Fill().Padding(16)
		st := ui.Local(owner, "swap", func() motion.TextSwapState { return motion.TextSwapState{} })
		frame := st.Step(c, owner, "label", label, motion.TextSwapStepOptions{
			Color:                c.Theme().Text,
			Visible:              visible,
			Suppress:             suppress,
			AllowEnterFromHidden: allowEnter,
		})
		owner.Children(func() {
			if visible {
				motion.RenderTextSwap(c.Key("render"), frame, label, motion.TextSwapOptions{Color: c.Theme().Text})
			}
		})
	}, 260, 64)

	if tt.FramePending() {
		t.Fatal("initial hidden owner-scoped swap should not animate")
	}
	// Transition from hidden -> visible with AllowEnterFromHidden starts a calm enter.
	visible = true
	suppress = false
	allowEnter = true
	label = "Failed"
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("AllowEnterFromHidden did not animate first reveal")
	}
	tt.Advance(300 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("owner-scoped enter did not settle")
	}
}

func TestTextSwapOwnerScopedHiddenRouteAndLateDisable(t *testing.T) {
	t.Run("hidden-route", func(t *testing.T) {
		routeHidden := false
		label := "Connecting"
		var lastFrame motion.TextSwapFrame
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			owner := ui.Row(c.Key("owner")).Fill().Padding(16).Hidden(routeHidden)
			st := ui.Local(owner, "swap", func() motion.TextSwapState { return motion.TextSwapState{} })
			lastFrame = st.Step(c, owner, "label", label, motion.TextSwapStepOptions{
				Color:   c.Theme().Text,
				Visible: true,
			})
			owner.Children(func() {
				motion.RenderTextSwap(c.Key("render"), lastFrame, label, motion.TextSwapOptions{Color: c.Theme().Text})
			})
		}, 260, 64)

		routeHidden = true
		tt.Frame()
		label = "Indexed"
		tt.Frame()
		if lastFrame.Active() || tt.FramePending() {
			t.Fatalf("owner-scoped TextSwap ticked under Hidden(true): active=%v pending=%v", lastFrame.Active(), tt.FramePending())
		}
	})

	for _, lateAfterChildren := range []bool{false, true} {
		name := "disabled-before-children"
		if lateAfterChildren {
			name = "disabled-after-children"
		}
		t.Run(name, func(t *testing.T) {
			label := "Connecting"
			disabled := false
			var lastFrame motion.TextSwapFrame
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				owner := ui.Row(c.Key("owner")).Fill().Padding(16)
				if !lateAfterChildren {
					owner.Disabled(disabled)
				}
				st := ui.Local(owner, "swap", func() motion.TextSwapState { return motion.TextSwapState{} })
				lastFrame = st.Step(c, owner, "label", label, motion.TextSwapStepOptions{
					Color:   c.Theme().Text,
					Visible: true,
				})
				owner.Children(func() {
					motion.RenderTextSwap(c.Key("render"), lastFrame, label, motion.TextSwapOptions{Color: c.Theme().Text})
				})
				if lateAfterChildren {
					owner.Disabled(disabled)
				}
			}, 260, 64)

			label = "Indexing"
			tt.Frame()
			tt.Advance(40 * time.Millisecond)
			if !lastFrame.Active() || !tt.FramePending() {
				t.Fatal("expected active owner-scoped swap before disable")
			}

			disabled = true
			tt.Frame()
			tt.Advance(60 * time.Millisecond)
			if lastFrame.Active() || tt.FramePending() {
				t.Fatalf("%s: owner-scoped TextSwap kept ticking after disable (active=%v pending=%v)", name, lastFrame.Active(), tt.FramePending())
			}

			// Re-enabling recovers cleanly for subsequent swaps.
			disabled = false
			tt.Frame()
			tt.Frame()
			label = "Ready"
			tt.Frame()
			if !lastFrame.Active() || !tt.FramePending() {
				t.Fatalf("%s: owner-scoped TextSwap did not recover after re-enabling", name)
			}
			tt.Advance(300 * time.Millisecond)
			if tt.FramePending() {
				t.Fatalf("%s: recovered swap did not settle", name)
			}
		})
	}
}

func TestTextSwapDisabledAcrossSeparateOwnerAndRenderTrees(t *testing.T) {
	label := "First"
	var ownerDisabled, renderDisabled bool
	var frame motion.TextSwapFrame
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Fill().Children(func() {
			owner := ui.Box(c.Key("owner")).Size(24, 24)
			st := ui.Local(owner, "swap", func() motion.TextSwapState { return motion.TextSwapState{} })
			frame = st.Step(c, owner, "label", label, motion.TextSwapStepOptions{Visible: true})
			motion.RenderTextSwap(c.Key("label"), frame, label, motion.TextSwapOptions{}).Disabled(renderDisabled)
			owner.Disabled(ownerDisabled)
		})
	}, 160, 40)
	check := func(wantActive bool) {
		t.Helper()
		tt.Frame()
		if frame.Active() != wantActive || tt.FramePending() != wantActive {
			t.Fatalf("label %q, owner disabled=%t, render disabled=%t: active=%t pending=%t, want %t",
				label, ownerDisabled, renderDisabled, frame.Active(), tt.FramePending(), wantActive)
		}
	}
	label = "Second"
	check(true)
	ownerDisabled = true
	check(false)
	renderDisabled, ownerDisabled = true, false
	check(false)
	renderDisabled = false
	check(false)
	label = "Third"
	check(true)
	renderDisabled = true
	check(false)
}

func TestTextSwapExitingOwnerDoesNotCancelReplacement(t *testing.T) {
	key, label := "old", "One"
	var frame motion.TextSwapFrame
	tt := ui.NewTester(func(c *ui.Context) {
		root := ui.Row(c).Fill()
		st := ui.Local(root, "swap", func() motion.TextSwapState { return motion.TextSwapState{} })
		root.Children(func() {
			owner := ui.Box(c.Key(key)).Fill().Transition(ui.ElementTransition{
				Exit: &ui.Motion{Opacity: 0}, ExitDuration: time.Second,
			})
			owner.Children(func() {
				frame = st.Step(c, owner, "label", label, motion.TextSwapStepOptions{Visible: true})
				motion.RenderTextSwap(c, frame, label, motion.TextSwapOptions{})
			})
		})
	}, 160, 40)
	label = "Two"
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	if !frame.Active() {
		t.Fatal("expected the old label to be rolling when its owner leaves")
	}
	key = "new"
	tt.Frame()
	label = "Three"
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	tt.Frame()
	if !frame.Active() {
		t.Fatal("exiting paint cancelled the replacement label's swap")
	}
}

func TestTextSwapExitingRendererLeavesDisabledReplacementIdle(t *testing.T) {
	key, label := "old", "One"
	disabled := false
	activeBuilds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Fill().Children(func() {
			owner := ui.Box(c.Key("owner")).Size(24, 24)
			st := ui.Local(owner, "swap", func() motion.TextSwapState { return motion.TextSwapState{} })
			frame := st.Step(c, owner, "label", label, motion.TextSwapStepOptions{Visible: true})
			if frame.Active() {
				activeBuilds++
			}
			wrap := motion.RenderTextSwap(c.Key(key), frame, label, motion.TextSwapOptions{}).
				Disabled(disabled).Transition(ui.ElementTransition{Exit: &ui.Motion{Opacity: 0}, ExitDuration: time.Second})
			if key == "old" {
				// The exiting copy paints after its replacement.
				wrap.ZIndex(1)
			}
		})
	}, 160, 40)
	label = "Two"
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	if activeBuilds == 0 {
		t.Fatal("expected an active label before replacing its renderer")
	}
	key, disabled = "new", true
	tt.Frame()
	activeBuilds = 0
	label = "Three"
	tt.Frame()
	if activeBuilds != 0 {
		t.Fatal("exiting renderer let a changed label roll inside its disabled replacement")
	}
}

func TestTextSwapExitGhostExcludedFromSelectionAndFocus(t *testing.T) {
	t.Run("select-all-copy", func(t *testing.T) {
		label := "OLD"
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			ui.Column(c).Fill().Selectable().Padding(16).Gap(8).Children(func() {
				ui.Text(c, "First").TextColor(c.Theme().Text)
				c.Key("swap")
				motion.TextSwap(c, label, motion.TextSwapOptions{Color: c.Theme().Text})
				ui.Text(c, "Last").TextColor(c.Theme().Text)
			})
		}, 320, 140)

		label = "NEW"
		tt.Frame()
		tt.Advance(80 * time.Millisecond)
		if err := tt.Click("First"); err != nil {
			t.Fatal(err)
		}
		tt.Key(ui.Cmd, ui.KeyA)
		tt.Key(ui.Cmd, ui.KeyC)
		if got := tt.Clipboard(); got != "First\nNEW\nLast" {
			t.Fatalf("Select All + Copy mid-swap = %q, want %q", got, "First\nNEW\nLast")
		}
	})

	t.Run("custom-ghost-not-focusable", func(t *testing.T) {
		label := "OLD"
		ghostFocused := false
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			ui.Row(c).Fill().Padding(16).Gap(8).Children(func() {
				ui.Button(c.Key("before"), "Before")
				c.Key("swap")
				motion.TextSwap(c, label, motion.TextSwapOptions{
					Color: c.Theme().Text,
					Build: func(text string, _ ui.Color, ghost bool) ui.Element {
						btn := ui.Button(c, text)
						if ghost && btn.Focused() {
							ghostFocused = true
						}
						return btn
					},
				})
				ui.Button(c.Key("after"), "After")
			})
		}, 360, 80)

		label = "NEW"
		tt.Frame()
		tt.Advance(60 * time.Millisecond)
		for range 6 {
			tt.Key(0, ui.KeyTab)
			if ghostFocused {
				t.Fatal("outgoing TextSwap ghost received keyboard focus")
			}
		}
	})
}

func TestTextSwapRapidInterruptionPreservesMaxWidth(t *testing.T) {
	label := "Long label with many characters"
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Row(c).Fill().Background(c.Theme().Background).Padding(16).Gap(8).AlignItems(ui.Center).Children(func() {
			c.Key("swap")
			motion.TextSwap(c, label, motion.TextSwapOptions{Color: c.Theme().Text})
			ui.Text(c, "0.8 s").FontSize(12).TextColor(c.Theme().TextMuted).Shrink(0)
		})
	}, 460, 64)

	tailBefore, ok := tt.Find("0.8 s")
	if !ok {
		t.Fatal("missing trailing sibling")
	}

	// Long -> Short, then interrupt 40ms later with New: sibling X must hold
	// steady at the wider reserved width until the entire chain settles.
	label = "Short"
	tt.Frame()
	tt.Advance(40 * time.Millisecond)
	tailFirst, _ := tt.Find("0.8 s")
	if tailFirst.X != tailBefore.X {
		t.Fatalf("sibling shifted during first handoff: before=%.1f first=%.1f", tailBefore.X, tailFirst.X)
	}

	label = "New"
	tt.Frame()
	for _, step := range []time.Duration{40 * time.Millisecond, 60 * time.Millisecond, 60 * time.Millisecond} {
		tt.Advance(step)
		tailMid, _ := tt.Find("0.8 s")
		if tailMid.X != tailBefore.X {
			t.Fatalf("sibling X collapsed during interrupted handoff: before=%.1f mid=%.1f", tailBefore.X, tailMid.X)
		}
		if _, dup := tt.Access("Long label with many characters"); dup {
			t.Fatal("reserved long width label leaked into accessibility tree")
		}
		if _, dup := tt.Access("Short"); dup {
			t.Fatal("outgoing ghost label leaked into accessibility tree")
		}
	}

	// Once settled, reservations release cleanly and no frames remain pending.
	tt.Advance(250 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("interrupted TextSwap chain did not settle")
	}
	tailSettled, _ := tt.Find("0.8 s")
	if tailSettled.X >= tailBefore.X {
		t.Fatalf("width reservation did not release after settle: before=%.1f settled=%.1f", tailBefore.X, tailSettled.X)
	}
}
