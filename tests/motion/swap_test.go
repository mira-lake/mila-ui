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
