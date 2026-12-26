package taskcard_test

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/taskcard"
	"github.com/mira-lake/mila-ui/x/toolcall"
)

func TestTaskCardWindowFreeStateAndFirstReadReactive(t *testing.T) {
	// Zero-value and nil State must be safe outside a window context.
	var nilState *taskcard.State
	if nilState.IsExpanded() {
		t.Fatal("nil State reported expanded")
	}
	nilState.SetExpanded(true)
	if nilState.ScrollState() != nil {
		t.Fatal("nil State returned non-nil ScrollState")
	}

	var zero taskcard.State
	if zero.IsExpanded() {
		t.Fatal("zero State started expanded")
	}
	zero.SetExpanded(true)
	if !zero.IsExpanded() {
		t.Fatal("zero State SetExpanded(true) failed")
	}
	if zero.ScrollState() == nil {
		t.Fatal("zero State ScrollState did not lazily initialize")
	}

	// First read of IsExpanded inside a reactive scope must establish a dependency.
	var fresh taskcard.State
	reads := 0
	last := false
	h := testkit.New(t, func() {
		ui.Watch(fresh.IsExpanded, func(v, _ bool) {
			reads++
			last = v
		})
	}, testkit.WithSize(200, 100))
	if reads != 1 || last {
		t.Fatalf("initial watch state unexpected: reads=%d last=%v", reads, last)
	}
	fresh.SetExpanded(true)
	h.Frame()
	if reads != 2 || !last {
		t.Fatalf("first read did not subscribe reactively: reads=%d last=%v", reads, last)
	}
}

func TestTaskCardDisabledContract(t *testing.T) {
	t.Run("plain", func(t *testing.T) {
		obsSig := ui.NewSignal(taskcard.Observation{Phase: taskcard.Dispatched})
		var intents int
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				st := taskcard.NewState()
				return taskcard.Card(st, taskcard.Options{
					Attempt:     taskcard.Attempt{TaskID: "t1", ID: "a1", Title: "Alpha", Instruction: "Inst", Target: "Worker"},
					Observation: obsSig.Get,
					Actions: taskcard.Actions{
						Session:  prop.Str("Open session"),
						Details:  prop.Str("Details"),
						OnIntent: func(taskcard.Intent) { intents++ },
					},
				})
			},
			ChurnInternal: func(_ *testkit.Harness) {
				obsSig.Set(taskcard.Observation{Phase: taskcard.Running, Attention: true})
				obsSig.Set(taskcard.Observation{Phase: taskcard.Dispatched})
			},
			Trigger: func(h *testkit.Harness) {
				h.MustClickRole(ui.RoleButton, "Details")
			},
			Fires: func() int { return intents },
		})
	})

	t.Run("sent_tool_row", func(t *testing.T) {
		obsSig := ui.NewSignal(taskcard.Observation{Phase: taskcard.Returned})
		var intents int
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				st := taskcard.NewState()
				return taskcard.Card(st, taskcard.Options{
					ToolName:    prop.Str("Dispatch"),
					Style:       toolcall.Outlined,
					Attempt:     taskcard.Attempt{TaskID: "t1", ID: "a1", TargetID: "sess-1", Title: "Alpha", Instruction: "Inst", Target: "Worker"},
					Observation: obsSig.Get,
					Actions: taskcard.Actions{
						Session:  prop.Str("Open session"),
						Details:  prop.Str("Details"),
						OnIntent: func(taskcard.Intent) { intents++ },
					},
				})
			},
			ChurnInternal: func(_ *testkit.Harness) {
				obsSig.Set(taskcard.Observation{Phase: taskcard.Dispatched, Unread: true})
				obsSig.Set(taskcard.Observation{Phase: taskcard.Returned})
			},
			Trigger: func(h *testkit.Harness) {
				h.MustClickRole(ui.RoleButton, "Open session")
			},
			Fires: func() int { return intents },
		})
	})
}

func TestTaskCardZeroFrameAncestorDisableGuards(t *testing.T) {
	// Zero-frame ancestor disable under KeepFocus must block pending click release without stealing focus.
	state := taskcard.NewState()
	anc := ui.NewSignal(false)
	var intents []taskcard.Intent
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
			ui.Button("FocusHost")
			ui.Column().Disabled(anc).Children(func() {
				taskcard.Card(state, taskcard.Options{
					Attempt:     taskcard.Attempt{TaskID: "t2", ID: "a2", Title: "Beta", Instruction: "Inst", Target: "Worker"},
					Observation: fixedObs(taskcard.Observation{Phase: taskcard.Dispatched}),
					Actions: taskcard.Actions{
						Session:  prop.Str("Open session"),
						Details:  prop.Str("Details"),
						OnIntent: func(i taskcard.Intent) { intents = append(intents, i) },
					},
				}).KeepFocus()
			})
		})
	}, testkit.WithSize(460, 260), testkit.WithReduceMotion(true))
	tt := h.Tester
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("FocusHost") {
		t.Fatal("FocusHost did not take focus")
	}
	rb := h.MustAccessByRole(ui.RoleButton, "Beta").Bounds
	pb := ui.Point{X: rb.X + rb.W/2, Y: rb.Y + rb.H/2}
	tt.Press(pb, 0)
	anc.Set(true)
	tt.Release(pb)
	if state.IsExpanded() {
		t.Fatal("zero-frame ancestor disable allowed disclosure commit")
	}
	if !tt.Focused("FocusHost") {
		t.Fatal("KeepFocus card disturbed FocusHost")
	}
	anc.Set(false)
	tt.Frame()
	rd := h.MustAccessByRole(ui.RoleButton, "Details").Bounds
	pd := ui.Point{X: rd.X + rd.W/2, Y: rd.Y + rd.H/2}
	tt.Press(pd, 0)
	anc.Set(true)
	tt.Release(pd)
	if len(intents) != 0 {
		t.Fatalf("zero-frame ancestor disable allowed intent commit: %+v", intents)
	}
}

func TestTaskCardSecondaryAndMiddleButtonCaptureGuards(t *testing.T) {
	for _, btn := range []int{1, 2} {
		t.Run(fmt.Sprintf("button=%d", btn), func(t *testing.T) {
			stA := taskcard.NewState()
			stB := taskcard.NewState()
			var intents []taskcard.Intent
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
					taskcard.Card(stA, taskcard.Options{
						Attempt:     taskcard.Attempt{TaskID: "ta", ID: "aa", Title: "CardA", Instruction: "A", Target: "TargetA"},
						Observation: fixedObs(taskcard.Observation{Phase: taskcard.Dispatched}),
						Actions:     taskcard.Actions{Details: prop.Str("DetailsA"), OnIntent: func(i taskcard.Intent) { intents = append(intents, i) }},
					})
					taskcard.Card(stB, taskcard.Options{
						Attempt:     taskcard.Attempt{TaskID: "tb", ID: "ab", Title: "CardB", Instruction: "B", Target: "TargetB"},
						Observation: fixedObs(taskcard.Observation{Phase: taskcard.Dispatched}),
						Actions:     taskcard.Actions{Details: prop.Str("DetailsB"), OnIntent: func(i taskcard.Intent) { intents = append(intents, i) }},
					})
				})
			}, testkit.WithSize(460, 320), testkit.WithReduceMotion(true))
			tt := h.Tester

			ra := h.MustAccessByRole(ui.RoleButton, "CardA").Bounds
			rb := h.MustAccessByRole(ui.RoleButton, "CardB").Bounds
			pa := ui.Point{X: ra.X + ra.W/2, Y: ra.Y + ra.H/2}
			pb := ui.Point{X: rb.X + rb.W/2, Y: rb.Y + rb.H/2}

			// Primary press on A, secondary/middle press on B (A != B), primary release, non-primary released LAST.
			tt.Press(pa, 0)
			tt.PressButton(pb, btn, 0)
			tt.Release(pb)
			tt.ReleaseButton(pb, btn)
			if stA.IsExpanded() || stB.IsExpanded() {
				t.Fatalf("button=%d capture steal toggled disclosure: A=%v B=%v", btn, stA.IsExpanded(), stB.IsExpanded())
			}

			// Same sequence on sibling Details buttons.
			rda := h.MustAccessByRole(ui.RoleButton, "DetailsA").Bounds
			rdb := h.MustAccessByRole(ui.RoleButton, "DetailsB").Bounds
			pda := ui.Point{X: rda.X + rda.W/2, Y: rda.Y + rda.H/2}
			pdb := ui.Point{X: rdb.X + rdb.W/2, Y: rdb.Y + rdb.H/2}
			tt.Press(pda, 0)
			tt.PressButton(pdb, btn, 0)
			tt.Release(pdb)
			tt.ReleaseButton(pdb, btn)
			if len(intents) != 0 {
				t.Fatalf("button=%d capture steal fired intent: %+v", btn, intents)
			}

			// Follow-up keyboard activation on CardB must still work after non-primary released last.
			if err := tt.Focus("CardB"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeySpace)
			if !stB.IsExpanded() {
				t.Fatalf("button=%d non-primary-last release poisoned subsequent keyboard activation", btn)
			}
		})
	}
}

func TestTaskCardOuterDynamicStateSwapAndNilIsolation(t *testing.T) {
	stA := taskcard.NewState()
	stB := taskcard.NewState()
	activeSig := ui.NewSignal(stA)

	h := testkit.New(t, func() {
		ui.DynamicOn(activeSig.Get, func(st *taskcard.State) {
			taskcard.Card(st, taskcard.Options{
				Attempt:     taskcard.Attempt{Title: "SwapCard", Instruction: "Original"},
				Observation: fixedObs(taskcard.Observation{Phase: taskcard.Dispatched}),
			})
		})
	}, testkit.WithSize(420, 220), testkit.WithReduceMotion(true))
	tt := h.Tester

	// Swap A -> B via outer DynamicOn mid-press: neither A nor B should toggle on release.
	r := h.MustAccessByRole(ui.RoleButton, "SwapCard").Bounds
	p := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
	tt.Press(p, 0)
	activeSig.Set(stB)
	tt.Frame()
	tt.Release(p)
	if stA.IsExpanded() || stB.IsExpanded() {
		t.Fatalf("outer swap committed stale click: A=%v B=%v", stA.IsExpanded(), stB.IsExpanded())
	}

	// Swapping to nil state renders fixed-open without disclosure button and never mutates stA/stB.
	activeSig.Set(nil)
	tt.Frame()
	if !tt.HasText("Original") {
		t.Fatal("nil state did not show fixed-open instruction")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "SwapCard"); ok {
		t.Fatal("nil state advertised inert disclosure button")
	}
	if stA.IsExpanded() || stB.IsExpanded() {
		t.Fatal("retired states were mutated")
	}
}

func TestTaskCardSentAnimationsPurePaintAndImmediateTimerCancel(t *testing.T) {
	cases := []struct {
		name string
		stop func(tt *ui.Tester, disSig, redSig, offSig *ui.Signal[bool])
	}{
		{"ReduceMotion", func(_ *ui.Tester, _, redSig, _ *ui.Signal[bool]) { redSig.Set(true) }},
		{"Disabled", func(_ *ui.Tester, disSig, _, _ *ui.Signal[bool]) { disSig.Set(true) }},
		{"WindowHidden", func(tt *ui.Tester, _, _, _ *ui.Signal[bool]) { tt.SetWindowHidden(true) }},
		{"WindowInactive", func(tt *ui.Tester, _, _, _ *ui.Signal[bool]) { tt.SetWindowActive(false) }},
		{"OutOfView", func(_ *ui.Tester, _, _, offSig *ui.Signal[bool]) { offSig.Set(true) }},
	}

	for _, tc := range cases {
		t.Run("dispatch-trace/"+tc.name, func(t *testing.T) {
			st := taskcard.NewState()
			phaseSig := ui.NewSignal(taskcard.Unknown)
			disSig := ui.NewSignal(false)
			redSig := ui.NewSignal(false)
			offSig := ui.NewSignal(false)

			h := testkit.New(t, func() {
				ui.Column().Style(
					s.Width(s.Fill),
					s.Height(s.Fill),
					s.Dynamic(func() s.Attr {
						if offSig.Get() {
							return s.Padding(600, 0, 0, 0)
						}
						return s.Padding(12)
					}),
				).Disabled(disSig).Children(func() {
					theme.WithReducedMotion(redSig, func() {
						taskcard.Card(st, taskcard.Options{
							ToolName:    prop.Str("Dispatch"),
							Style:       toolcall.Outlined,
							Attempt:     taskcard.Attempt{Title: "Deliver"},
							Observation: func() taskcard.Observation { return taskcard.Observation{Phase: phaseSig.Get()} },
						})
					}).Style(s.Width(s.Fill), s.MinWidth(0))
				})
			}, testkit.WithSize(360, 160))
			tt := h.Tester

			phaseSig.Set(taskcard.Dispatched)
			tt.Frame()
			if tt.Timers() == 0 {
				t.Fatal("active dispatch trace did not schedule a paint timer")
			}

			before := tt.Stats()
			tt.Advance(100 * time.Millisecond)
			after := tt.Stats()
			if after.Made != before.Made || after.Measured != before.Measured {
				t.Fatalf("dispatch trace mutated layout/elements: Made=%d Measured=%d", after.Made-before.Made, after.Measured-before.Measured)
			}

			tc.stop(tt, disSig, redSig, offSig)
			tt.Frame()
			if disSig.Peek() {
				// The inherited disabled state is published after paint.
				if tt.Timers() != 0 || tt.Animating() {
					t.Fatalf("disabled trace kept running: timers=%d anim=%v", tt.Timers(), tt.Animating())
				}
				tt.Frame()
			}
			if tt.Timers() != 0 || tt.Animating() || tt.FrameRequested() {
				t.Fatalf("%s: trace did not settle: timers=%d anim=%v req=%v",
					tc.name, tt.Timers(), tt.Animating(), tt.FrameRequested())
			}
			tt.Advance(2 * time.Second)
			if tt.Timers() != 0 || tt.Animating() || tt.FrameRequested() {
				t.Fatalf("%s: activity renewed after stop: timers=%d anim=%v req=%v",
					tc.name, tt.Timers(), tt.Animating(), tt.FrameRequested())
			}
		})
	}
}

func TestTaskCardDynamicThemedConstantClosuresAndSymbolicColor(t *testing.T) {
	redAccent := s.RGB(220, 38, 38)
	greenAccent := s.RGB(22, 163, 74)
	blueAccent := s.RGB(37, 99, 235)

	lightTheme := *theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}).Theme
	lightTheme.Accent = redAccent
	darkTheme := *theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}).Theme
	darkTheme.Accent = greenAccent
	oledTheme := *theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}).Theme
	oledTheme.Accent = blueAccent

	scopedTheme := ui.NewSignal(&lightTheme)
	stSent := taskcard.NewState()
	stPlain := taskcard.NewState()

	h := testkit.New(t, func() {
		ui.Themed(scopedTheme).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
				// Constant-returning closures must produce zero StaticEffects (auto-checked by testkit).
				taskcard.Card(stSent, taskcard.Options{
					ToolName:    prop.Str("Dispatch"),
					Style:       toolcall.Outlined,
					IconColor:   func() s.Color { return s.Palette.Accent },
					Attempt:     taskcard.Attempt{Title: "Themed task", Instruction: "Body"},
					Observation: fixedObs(taskcard.Observation{Phase: taskcard.Returned, Unread: true}),
				})
				taskcard.Card(stPlain, taskcard.Options{
					Attempt:     taskcard.Attempt{Title: "Plain unread", Instruction: "Body"},
					Observation: fixedObs(taskcard.Observation{Phase: taskcard.Dispatched, Unread: true}),
				})
			})
		})
	}, testkit.WithSize(460, 220), testkit.WithReduceMotion(true))
	tt := h.Tester

	nameRect, ok := tt.Find("Dispatch")
	if !ok {
		t.Fatal("missing Dispatch label")
	}
	iconBox := ui.Rect{X: max(0, nameRect.X-24), Y: nameRect.Y - 4, W: 22, H: nameRect.H + 8}

	hasDominant := func(region ui.Rect, want s.Color) bool {
		img := tt.Image()
		b := img.Bounds()
		x0 := max(b.Min.X, int(region.X))
		y0 := max(b.Min.Y, int(region.Y))
		x1 := min(b.Max.X, int(region.X+region.W))
		y1 := min(b.Max.Y, int(region.Y+region.H))
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				px := img.RGBAAt(x, y)
				if want == redAccent && int(px.R)-max(int(px.G), int(px.B)) >= 70 {
					return true
				}
				if want == greenAccent && int(px.G)-max(int(px.R), int(px.B)) >= 55 {
					return true
				}
				if want == blueAccent && int(px.B)-max(int(px.R), int(px.G)) >= 70 {
					return true
				}
			}
		}
		return false
	}

	check := func(stage string, want s.Color) {
		t.Helper()
		if !hasDominant(iconBox, want) {
			t.Fatalf("%s: sent icon did not render expected symbolic Accent %v on first frame", stage, want)
		}
	}

	check("light-initial", redAccent)

	scopedTheme.Set(&darkTheme)
	tt.Frame()
	check("dark-frame-1", greenAccent)
	tt.Frame()
	check("dark-frame-2", greenAccent)

	scopedTheme.Set(&oledTheme)
	tt.Frame()
	check("oled-frame-1", blueAccent)
	tt.Frame()
	check("oled-frame-2", blueAccent)

	// Round-trip A -> B -> A back to light red Accent on Frame 1.
	scopedTheme.Set(&lightTheme)
	tt.Frame()
	check("light-return-frame-1", redAccent)
}

func TestTaskCardCopyButtonGuardsBothModes(t *testing.T) {
	for _, mode := range []string{"plain", "sent"} {
		t.Run(mode, func(t *testing.T) {
			for _, btn := range []int{1, 2} {
				t.Run(fmt.Sprintf("steal_button_%d", btn), func(t *testing.T) {
					st := taskcard.NewState()
					st.SetExpanded(true)
					attSig := ui.NewSignal(taskcard.Attempt{
						TaskID: "t1", ID: "a1", Title: "CopyTarget", Instruction: "SECRET_BODY_A",
					})
					ancDis := ui.NewSignal(false)

					h := testkit.New(t, func() {
						ui.Column().Style(s.Width(480), s.Padding(12), s.Gap(8)).Children(func() {
							ui.ButtonBase().Label("SiblingA").Style(s.Width(80), s.Height(24))
							ui.Column().Disabled(ancDis).Children(func() {
								ui.DynamicOn(attSig.Get, func(att taskcard.Attempt) {
									opts := taskcard.Options{
										Attempt: att,
										Labels:  taskcard.Labels{Copy: prop.Str("CopyBody")},
									}
									if mode == "sent" {
										opts.ToolName = prop.Str("Dispatch")
									}
									taskcard.Card(st, opts).KeepFocus()
								})
							})
						})
					}, testkit.WithSize(520, 320), testkit.WithReduceMotion(true))
					tt := h.Tester
					tt.SetClipboard("__SENTINEL__")

					sibNode := h.MustAccessByRole(ui.RoleButton, "SiblingA")
					copyNode := h.MustAccessByRole(ui.RoleButton, "CopyBody")
					ptA := ui.Point{X: sibNode.Bounds.X + sibNode.Bounds.W/2, Y: sibNode.Bounds.Y + sibNode.Bounds.H/2}
					ptB := ui.Point{X: copyNode.Bounds.X + copyNode.Bounds.W/2, Y: copyNode.Bounds.Y + copyNode.Bounds.H/2}

					// 1. Secondary/middle capture steal: primary on A, secondary on Copy (B), primary release on B first, secondary last.
					tt.Press(ptA, 0)
					tt.PressButton(ptB, btn, 0)
					tt.Release(ptB)
					tt.ReleaseButton(ptB, btn)
					if tt.Clipboard() != "__SENTINEL__" {
						t.Fatalf("%s button=%d steal wrote clipboard: %q", mode, btn, tt.Clipboard())
					}

					// 2. KeepFocus zero-frame ancestor disable: press Copy, disable ancestor without Frame, release Copy.
					tt.Press(ptB, 0)
					ancDis.Set(true)
					tt.Release(ptB)
					if tt.Clipboard() != "__SENTINEL__" {
						t.Fatalf("%s KeepFocus zero-frame disable wrote clipboard: %q", mode, tt.Clipboard())
					}
					ancDis.Set(false)
					tt.Frame()

					// 3. Swap Attempt via outer DynamicOn while holding Copy down: zero clipboard writes.
					copyNode = h.MustAccessByRole(ui.RoleButton, "CopyBody")
					ptB = ui.Point{X: copyNode.Bounds.X + copyNode.Bounds.W/2, Y: copyNode.Bounds.Y + copyNode.Bounds.H/2}
					tt.Press(ptB, 0)
					attSig.Set(taskcard.Attempt{
						TaskID: "t1", ID: "a1", Title: "CopyTarget", Instruction: "SECRET_BODY_B",
					})
					tt.Frame()
					tt.Release(ptB)
					if tt.Clipboard() != "__SENTINEL__" {
						t.Fatalf("%s mid-press instruction swap wrote clipboard: %q", mode, tt.Clipboard())
					}
					tt.Frame()

					// 4. Subsequent keyboard Enter and Space activations still work normally.
					for range 8 {
						tt.Key(0, ui.KeyTab)
						if tt.Focused("CopyBody") {
							break
						}
					}
					if !tt.Focused("CopyBody") {
						t.Fatalf("%s failed to focus CopyBody via Tab", mode)
					}
					tt.Key(0, ui.KeyEnter)
					if tt.Clipboard() != "SECRET_BODY_B" {
						t.Fatalf("%s Enter copy failed: got %q, want SECRET_BODY_B", mode, tt.Clipboard())
					}
					tt.Advance(4 * time.Second)
					tt.SetClipboard("__RESET__")
					tt.Key(0, ui.KeySpace)
					if tt.Clipboard() != "SECRET_BODY_B" {
						t.Fatalf("%s Space copy failed: got %q, want SECRET_BODY_B", mode, tt.Clipboard())
					}
				})
			}
		})
	}
}

func TestTaskCardActionLabelClearingAndDynamicToolMode(t *testing.T) {
	t.Run("sent_action_label_recheck_and_tool_name_toggle", func(t *testing.T) {
		st := taskcard.NewState()
		toolName := ui.NewSignal("Dispatch")
		sessLabel := ui.NewSignal("OpenSession")
		obsSig := ui.NewSignal(taskcard.Observation{Phase: taskcard.Dispatched})
		var intents []taskcard.Intent

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(480), s.Padding(12)).Children(func() {
				taskcard.Card(st, taskcard.Options{
					ToolName:    toolName.Get,
					Attempt:     taskcard.Attempt{TaskID: "t1", ID: "att-1", TargetID: "sess-1", Target: "Worker", Title: "Task A", Instruction: "Body"},
					Observation: obsSig.Get,
					Actions: taskcard.Actions{
						Session:  sessLabel.Get,
						Details:  prop.Str("Details"),
						OnIntent: func(i taskcard.Intent) { intents = append(intents, i) },
					},
				})
			})
		}, testkit.WithSize(520, 220), testkit.WithReduceMotion(true))
		tt := h.Tester

		// Live Observation and ToolName text updates keep the trailing action clickable.
		toolName.Set("Delegate")
		obsSig.Set(taskcard.Observation{Phase: taskcard.Returned})
		tt.Frame()
		if !tt.HasText("Delegate") {
			t.Fatalf("updated ToolName did not render: %v", tt.Texts())
		}
		sessNode := h.MustAccessByRole(ui.RoleButton, "OpenSession")
		tt.ClickAt(sessNode.Bounds.Center())
		tt.Frame()
		if len(intents) != 1 || intents[0] != (taskcard.Intent{TaskID: "t1", AttemptID: "att-1", Kind: taskcard.OpenSession}) {
			t.Fatalf("trailing session click failed: %+v", intents)
		}

		// Clearing Session label mid-press blocks intent and hides the button.
		pt := h.MustAccessByRole(ui.RoleButton, "OpenSession").Bounds.Center()
		tt.Press(pt, 0)
		sessLabel.Set("")
		tt.Release(pt)
		tt.Frame()
		if len(intents) != 1 {
			t.Fatalf("cleared action label still emitted intent: %+v", intents)
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "OpenSession"); ok {
			t.Fatal("empty Session prop.Text kept trailing action mounted")
		}

		// Flipping ToolName to empty switches sent card cleanly to plain card layout.
		sessLabel.Set("OpenSession")
		toolName.Set("")
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleButton, "Task A"); !ok {
			t.Fatal("clearing ToolName did not switch sent card to plain card layout")
		}
	})

	t.Run("plain_action_label_clearing", func(t *testing.T) {
		st := taskcard.NewState()
		detailsLabel := ui.NewSignal("DetailsBtn")
		var got []taskcard.Intent

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(480), s.Padding(12)).Children(func() {
				taskcard.Card(st, taskcard.Options{
					Attempt: taskcard.Attempt{TaskID: "t1", ID: "a1", Source: "S", Target: "T", Title: "Plain", Instruction: "Body"},
					Actions: taskcard.Actions{
						Session:  prop.Str("SessionBtn"),
						Details:  detailsLabel.Get,
						OnIntent: func(i taskcard.Intent) { got = append(got, i) },
					},
				})
			})
		}, testkit.WithSize(520, 220), testkit.WithReduceMotion(true))
		tt := h.Tester

		dn := h.MustAccessByRole(ui.RoleButton, "DetailsBtn")
		dpt := dn.Bounds.Center()
		tt.Press(dpt, 0)
		detailsLabel.Set("")
		tt.Release(dpt)
		tt.Frame()
		if len(got) != 0 {
			t.Fatalf("cleared plain action label emitted intent: %+v", got)
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "DetailsBtn"); ok {
			t.Fatal("empty Details prop.Text kept details icon button mounted")
		}
	})
}

func TestTaskCardCaptureStealResetsPressedVisualState(t *testing.T) {
	for _, btn := range []int{1, 2} {
		t.Run(fmt.Sprintf("button_%d", btn), func(t *testing.T) {
			st := taskcard.NewState()
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(460), s.Padding(12), s.Gap(12)).Children(func() {
					taskcard.Card(st, taskcard.Options{
						Attempt: taskcard.Attempt{Title: "StealTarget", Instruction: "Body"},
					})
					ui.ButtonBase().Label("StealB").Style(s.Width(80), s.Height(24))
				})
			}, testkit.WithSize(500, 200), testkit.WithReduceMotion(true))
			tt := h.Tester

			blankPt := ui.Point{X: 490, Y: 190}
			tt.MoveTo(blankPt)
			tt.Frame()
			restingPix := bytes.Clone(tt.Image().Pix)

			trigNode := h.MustAccessByRole(ui.RoleButton, "StealTarget")
			stealNode := h.MustAccessByRole(ui.RoleButton, "StealB")
			ptA := ui.Point{X: trigNode.Bounds.X + trigNode.Bounds.W/2, Y: trigNode.Bounds.Y + trigNode.Bounds.H/2}
			ptB := ui.Point{X: stealNode.Bounds.X + stealNode.Bounds.W/2, Y: stealNode.Bounds.Y + stealNode.Bounds.H/2}

			tt.Press(ptA, 0)
			tt.PressButton(ptB, btn, 0)
			tt.Release(ptB)
			tt.ReleaseButton(ptB, btn)
			tt.MoveTo(blankPt)
			tt.ClickAt(ptB)
			tt.MoveTo(blankPt)
			tt.Advance(250 * time.Millisecond)

			if st.IsExpanded() {
				t.Fatalf("button=%d steal expanded StealTarget", btn)
			}

			// Verify card header region returned cleanly to resting pixels (chevron ink not stuck primary).
			b := tt.Image().Bounds()
			headerBytes := b.Dx() * 4 * int(trigNode.Bounds.Y+trigNode.Bounds.H)
			if !bytes.Equal(restingPix[:headerBytes], tt.Image().Pix[:headerBytes]) {
				t.Fatalf("button=%d: card header visual remained stuck after capture steal", btn)
			}

			// Subsequent keyboard toggle still works.
			for range 6 {
				tt.Key(0, ui.KeyTab)
				if tt.Focused("StealTarget") {
					tt.Key(0, ui.KeySpace)
					break
				}
			}
			if !st.IsExpanded() {
				t.Fatalf("button=%d: keyboard toggle failed after capture steal", btn)
			}
		})
	}
}

func TestSentReduceMotionForwardsToToolCallDetailExpand(t *testing.T) {
	assertInstantDetail := func(t *testing.T, h *testkit.Harness, body string) {
		t.Helper()
		if !h.HasText(body) {
			t.Fatal("detail body missing on the first frame")
		}
		// Newly mounted copy feedback publishes availability after its first paint.
		if h.FrameRequested() && !h.Animating() && h.Timers() == 0 {
			h.Frame()
		}
		if h.Animating() || h.Timers() != 0 || h.FrameRequested() {
			t.Fatalf("detail expansion did not settle: anim=%v timers=%d req=%v",
				h.Animating(), h.Timers(), h.FrameRequested())
		}
	}

	t.Run("static", func(t *testing.T) {
		mountCard := func(reduce, disabled bool) (*testkit.Harness, *taskcard.State, ui.Element) {
			st := taskcard.NewState()
			var el ui.Element
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(420), s.Padding(12)).Disabled(disabled).Children(func() {
					theme.WithReducedMotion(ui.NewSignal(reduce), func() {
						el = taskcard.Card(st, taskcard.Options{
							ToolName: prop.Str("Dispatch"),
							Style:    toolcall.Outlined,
							Attempt: taskcard.Attempt{
								TaskID:      "t1",
								ID:          "a1",
								Title:       "Expand task",
								Instruction: "Full dispatch body",
								Target:      "Worker",
							},
							Observation: fixedObs(taskcard.Observation{Phase: taskcard.Returned}),
						})
					}).Style(s.Width(s.Fill), s.MinWidth(0))
				})
			}, testkit.WithSize(460, 260))
			h.Frame()
			return h, st, el
		}

		normalH, normalSt, normalEl := mountCard(false, false)
		reducedH, reducedSt, reducedEl := mountCard(true, false)
		if reducedEl.Bounds() != normalEl.Bounds() {
			t.Fatalf("scoped ReduceMotion changed sent card root sizing: reduced=%+v normal=%+v", reducedEl.Bounds(), normalEl.Bounds())
		}

		normalSt.SetExpanded(true)
		normalH.Frame()
		if !normalH.Animating() {
			t.Fatal("expected normal sent card detail expand to animate")
		}

		reducedSt.SetExpanded(true)
		reducedH.Frame()
		assertInstantDetail(t, reducedH, "Full dispatch body")

		disabledH, disabledSt, _ := mountCard(false, true)
		disabledSt.SetExpanded(true)
		disabledH.Frame()
		assertInstantDetail(t, disabledH, "Full dispatch body")
		disabledH.AssertZeroIdleRepaints(100)
	})

	t.Run("dynamic", func(t *testing.T) {
		st := taskcard.NewState()
		redSig := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(420), s.Padding(12)).Children(func() {
				theme.WithReducedMotion(redSig, func() {
					taskcard.Card(st, taskcard.Options{
						ToolName: prop.Str("Dispatch"),
						Style:    toolcall.Outlined,
						Attempt: taskcard.Attempt{
							TaskID:      "t1",
							ID:          "a1",
							Title:       "Dynamic expand",
							Instruction: "Dynamic dispatch body",
							Target:      "Worker",
						},
						Observation: fixedObs(taskcard.Observation{Phase: taskcard.Returned}),
					})
				}).Style(s.Width(s.Fill), s.MinWidth(0))
			})
		}, testkit.WithSize(460, 260))
		h.Frame()

		st.SetExpanded(true)
		h.Frame()
		if !h.Animating() {
			t.Fatal("expected dynamic sent card expand to animate while scoped ReduceMotion is false")
		}

		redSig.Set(true)
		h.Frame()
		if h.Animating() || h.Timers() != 0 || h.FrameRequested() {
			t.Fatalf("toggling scoped ReduceMotion true mid-expand left motion active: anim=%v timers=%d req=%v",
				h.Animating(), h.Timers(), h.FrameRequested())
		}

		st.SetExpanded(false)
		h.Frame()
		st.SetExpanded(true)
		h.Frame()
		assertInstantDetail(t, h, "Dynamic dispatch body")
	})
}
