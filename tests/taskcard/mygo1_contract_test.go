package taskcard_test

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/taskcard"
	"github.com/mira-lake/mila-ui/ui/theme"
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

func TestTaskCardIndependentDisabledAndZeroFrameGuards(t *testing.T) {
	state := taskcard.NewState()
	ownDis := ui.NewSignal(true)
	ancDis := ui.NewSignal(false)
	var intents []taskcard.Intent

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
			ui.Button("FocusHost")
			ui.Column().Disabled(ancDis).Children(func() {
				taskcard.Card(state, taskcard.Options{
					Attempt:      taskcard.Attempt{TaskID: "t1", ID: "a1", Title: "Alpha", Instruction: "Inst", Target: "Worker"},
					Observation:  taskcard.Observation{Phase: taskcard.Dispatched},
					DisabledFunc: ownDis.Get,
					ReduceMotion: true,
					Actions: taskcard.Actions{
						Session:  "Open session",
						Details:  "Details",
						OnIntent: func(i taskcard.Intent) { intents = append(intents, i) },
					},
				}).Disabled(true)
			})
		})
	}, testkit.WithSize(460, 260))
	tt := h.Tester

	// Flipping internal DisabledFunc true -> false must NOT clear caller root.Disabled(true).
	ownDis.Set(false)
	tt.Frame()
	trig := h.MustAccessByRole(ui.RoleButton, "Alpha")
	tt.ClickAt(ui.Point{X: trig.Bounds.X + trig.Bounds.W/2, Y: trig.Bounds.Y + trig.Bounds.H/2})
	if state.IsExpanded() {
		t.Fatal("internal DisabledFunc true->false cleared caller root.Disabled(true)")
	}
	det := h.MustAccessByRole(ui.RoleButton, "Details")
	tt.ClickAt(ui.Point{X: det.Bounds.X + det.Bounds.W/2, Y: det.Bounds.Y + det.Bounds.H/2})
	if len(intents) != 0 {
		t.Fatalf("caller root.Disabled(true) allowed action commit: %+v", intents)
	}

	// Zero-frame ancestor disable under KeepFocus must block pending click release without stealing focus.
	state2 := taskcard.NewState()
	anc2 := ui.NewSignal(false)
	var intents2 []taskcard.Intent
	h2 := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
			ui.Button("FocusHost")
			ui.Column().Disabled(anc2).Children(func() {
				taskcard.Card(state2, taskcard.Options{
					Attempt:      taskcard.Attempt{TaskID: "t2", ID: "a2", Title: "Beta", Instruction: "Inst", Target: "Worker"},
					Observation:  taskcard.Observation{Phase: taskcard.Dispatched},
					ReduceMotion: true,
					Actions: taskcard.Actions{
						Session:  "Open session",
						Details:  "Details",
						OnIntent: func(i taskcard.Intent) { intents2 = append(intents2, i) },
					},
				}).KeepFocus()
			})
		})
	}, testkit.WithSize(460, 260))
	tt2 := h2.Tester
	tt2.Key(0, ui.KeyTab)
	if !tt2.Focused("FocusHost") {
		t.Fatal("FocusHost did not take focus")
	}
	rb := h2.MustAccessByRole(ui.RoleButton, "Beta").Bounds
	pb := ui.Point{X: rb.X + rb.W/2, Y: rb.Y + rb.H/2}
	tt2.Press(pb, 0)
	anc2.Set(true)
	tt2.Release(pb)
	if state2.IsExpanded() {
		t.Fatal("zero-frame ancestor disable allowed disclosure commit")
	}
	if !tt2.Focused("FocusHost") {
		t.Fatal("KeepFocus card disturbed FocusHost")
	}
	anc2.Set(false)
	tt2.Frame()
	rd := h2.MustAccessByRole(ui.RoleButton, "Details").Bounds
	pd := ui.Point{X: rd.X + rd.W/2, Y: rd.Y + rd.H/2}
	tt2.Press(pd, 0)
	anc2.Set(true)
	tt2.Release(pd)
	if len(intents2) != 0 {
		t.Fatalf("zero-frame ancestor disable allowed intent commit: %+v", intents2)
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
						Attempt:      taskcard.Attempt{TaskID: "ta", ID: "aa", Title: "CardA", Instruction: "A", Target: "TargetA"},
						Observation:  taskcard.Observation{Phase: taskcard.Dispatched},
						ReduceMotion: true,
						Actions:      taskcard.Actions{Details: "DetailsA", OnIntent: func(i taskcard.Intent) { intents = append(intents, i) }},
					})
					taskcard.Card(stB, taskcard.Options{
						Attempt:      taskcard.Attempt{TaskID: "tb", ID: "ab", Title: "CardB", Instruction: "B", Target: "TargetB"},
						Observation:  taskcard.Observation{Phase: taskcard.Dispatched},
						ReduceMotion: true,
						Actions:      taskcard.Actions{Details: "DetailsB", OnIntent: func(i taskcard.Intent) { intents = append(intents, i) }},
					})
				})
			}, testkit.WithSize(460, 320))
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

func TestTaskCardSameDispatchOwnerSwapAndDynamicNilIsolation(t *testing.T) {
	staticSt := taskcard.NewState()
	stA := taskcard.NewState()
	stB := taskcard.NewState()
	activeSig := ui.NewSignal(stA)

	h := testkit.New(t, func() {
		taskcard.Card(staticSt, taskcard.Options{
			StateFunc:    activeSig.Get,
			Attempt:      taskcard.Attempt{Title: "SwapCard", Instruction: "Original"},
			Observation:  taskcard.Observation{Phase: taskcard.Dispatched},
			ReduceMotion: true,
		})
	}, testkit.WithSize(420, 220))
	tt := h.Tester

	// Swap A -> B mid-press: neither A nor B should toggle on release.
	r := h.MustAccessByRole(ui.RoleButton, "SwapCard").Bounds
	p := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
	tt.Press(p, 0)
	activeSig.Set(stB)
	tt.Release(p)
	if stA.IsExpanded() || stB.IsExpanded() {
		t.Fatalf("same-dispatch A->B swap committed stale click: A=%v B=%v", stA.IsExpanded(), stB.IsExpanded())
	}

	// Round-trip A -> nil -> A mid-press must also block via ownerGen bump.
	activeSig.Set(stA)
	tt.Frame()
	r = h.MustAccessByRole(ui.RoleButton, "SwapCard").Bounds
	p = ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
	tt.Press(p, 0)
	activeSig.Set(nil)
	tt.Frame()
	activeSig.Set(stA)
	tt.Frame()
	tt.Release(p)
	if stA.IsExpanded() {
		t.Fatal("same-dispatch A->nil->A round trip committed stale click")
	}

	// Dynamic StateFunc returning nil must NEVER fall back to staticSt (must show fixed-open without disclosure button).
	activeSig.Set(nil)
	tt.Frame()
	if !tt.HasText("Original") {
		t.Fatal("dynamic nil StateFunc did not show fixed-open instruction")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "SwapCard"); ok {
		t.Fatal("dynamic nil StateFunc fell back to static state and advertised disclosure button")
	}
	if staticSt.IsExpanded() {
		t.Fatal("static fallback state was mutated")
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
					taskcard.Card(st, taskcard.Options{
						ToolName:         "Dispatch",
						Style:            card.ToolCallOutlined,
						Attempt:          taskcard.Attempt{Title: "Deliver"},
						ObservationFunc:  func() taskcard.Observation { return taskcard.Observation{Phase: phaseSig.Get()} },
						ReduceMotionFunc: redSig.Get,
					})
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
			if tt.Timers() != 0 || tt.Animating() || tt.FrameRequested() {
				t.Fatalf("%s: expected idle at first observation point, got timers=%d anim=%v req=%v",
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
				// Constant-returning *Func closures must produce zero StaticEffects (auto-checked by testkit).
				taskcard.Card(stSent, taskcard.Options{
					ToolNameFunc:     func() string { return "Dispatch" },
					StyleFunc:        func() card.ToolCallStyle { return card.ToolCallOutlined },
					IconColorFunc:    func() s.Color { return s.Palette.Accent },
					AttemptFunc:      func() taskcard.Attempt { return taskcard.Attempt{Title: "Themed task", Instruction: "Body"} },
					ObservationFunc:  func() taskcard.Observation { return taskcard.Observation{Phase: taskcard.Returned, Unread: true} },
					ReduceMotionFunc: func() bool { return true },
				})
				taskcard.Card(stPlain, taskcard.Options{
					Attempt:      taskcard.Attempt{Title: "Plain unread", Instruction: "Body"},
					Observation:  taskcard.Observation{Phase: taskcard.Dispatched, Unread: true},
					ReduceMotion: true,
				})
			})
		})
	}, testkit.WithSize(460, 220))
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
							opts := taskcard.Options{
								AttemptFunc:  attSig.Get,
								Labels:       taskcard.Labels{Copy: "CopyBody"},
								ReduceMotion: true,
							}
							if mode == "sent" {
								opts.ToolName = "Dispatch"
							}
							ui.Column().Disabled(ancDis).Children(func() {
								taskcard.Card(st, opts).KeepFocus()
							})
						})
					}, testkit.WithSize(520, 320))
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

					// 3. Swap instruction while holding Copy down: zero clipboard writes.
					copyNode = h.MustAccessByRole(ui.RoleButton, "CopyBody")
					ptB = ui.Point{X: copyNode.Bounds.X + copyNode.Bounds.W/2, Y: copyNode.Bounds.Y + copyNode.Bounds.H/2}
					tt.Press(ptB, 0)
					attSig.Set(taskcard.Attempt{
						TaskID: "t1", ID: "a1", Title: "CopyTarget", Instruction: "SECRET_BODY_B",
					})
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

func TestTaskCardActionIdentityIsolationAndSameHostHotSwap(t *testing.T) {
	t.Run("sent_attempt_swap_vs_same_host_callback", func(t *testing.T) {
		stA := taskcard.NewState()
		stB := taskcard.NewState()
		activeSt := ui.NewSignal(stA)
		attA := taskcard.Attempt{TaskID: "tA", ID: "attA", TargetID: "sessA", Target: "WorkerA", Title: "Task A", Instruction: "A"}
		attB := taskcard.Attempt{TaskID: "tB", ID: "attB", TargetID: "sessB", Target: "WorkerB", Title: "Task B", Instruction: "B"}
		attSig := ui.NewSignal(attA)
		var intentsA, intentsB, intentsHot []taskcard.Intent
		actSig := ui.NewSignalFunc(taskcard.Actions{
			Session: "OpenSession",
			Details: "Details",
			OnIntent: func(i taskcard.Intent) {
				intentsA = append(intentsA, i)
			},
		}, nil)

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(480), s.Padding(12)).Children(func() {
				taskcard.Card(stA, taskcard.Options{
					StateFunc:    activeSt.Get,
					ToolName:     "Dispatch",
					AttemptFunc:  attSig.Get,
					ActionsFunc:  actSig.Get,
					Actions:      taskcard.Actions{Session: "StaticFallback", OnIntent: func(taskcard.Intent) { t.Error("static Actions fallback invoked") }},
					ReduceMotion: true,
				})
			})
		}, testkit.WithSize(520, 180))
		tt := h.Tester

		// Press Session trailing action on A, swap Attempt A -> B + callback A -> B: zero calls to either.
		sessNode := h.MustAccessByRole(ui.RoleButton, "OpenSession")
		pt := ui.Point{X: sessNode.Bounds.X + sessNode.Bounds.W/2, Y: sessNode.Bounds.Y + sessNode.Bounds.H/2}
		tt.Press(pt, 0)
		attSig.Set(attB)
		actSig.Set(taskcard.Actions{
			Session: "OpenSession",
			Details: "Details",
			OnIntent: func(i taskcard.Intent) {
				intentsB = append(intentsB, i)
			},
		})
		tt.Release(pt)
		if len(intentsA) != 0 || len(intentsB) != 0 {
			t.Fatalf("Sent Session fired across Attempt swap: A=%v B=%v", intentsA, intentsB)
		}
		tt.Frame()

		// Same Attempt B, swap StateFunc stA -> stB while held: zero calls.
		sessNode = h.MustAccessByRole(ui.RoleButton, "OpenSession")
		pt = ui.Point{X: sessNode.Bounds.X + sessNode.Bounds.W/2, Y: sessNode.Bounds.Y + sessNode.Bounds.H/2}
		tt.Press(pt, 0)
		activeSt.Set(stB)
		tt.Release(pt)
		if len(intentsB) != 0 {
			t.Fatalf("Sent Session fired across State swap with same Attempt: %v", intentsB)
		}
		tt.Frame()

		// Same host (stB + attB unchanged), swap ONLY callback while held: invokes latest callback.
		sessNode = h.MustAccessByRole(ui.RoleButton, "OpenSession")
		pt = ui.Point{X: sessNode.Bounds.X + sessNode.Bounds.W/2, Y: sessNode.Bounds.Y + sessNode.Bounds.H/2}
		tt.Press(pt, 0)
		actSig.Set(taskcard.Actions{
			Session: "OpenSession",
			Details: "Details",
			OnIntent: func(i taskcard.Intent) {
				intentsHot = append(intentsHot, i)
			},
		})
		tt.Release(pt)
		if len(intentsHot) != 1 || intentsHot[0].AttemptID != "attB" {
			t.Fatalf("Sent same-host callback hot-swap failed: %v", intentsHot)
		}

		// Dynamic nil OnIntent must not fall back to static Actions.
		actSig.Set(taskcard.Actions{})
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleButton, "StaticFallback"); ok {
			t.Fatal("dynamic empty ActionsFunc fell back to static Actions")
		}
	})

	t.Run("plain_state_and_side_swap_vs_same_host_callback", func(t *testing.T) {
		stA := taskcard.NewState()
		stB := taskcard.NewState()
		activeSt := ui.NewSignal(stA)
		sideSig := ui.NewSignal(taskcard.Sent)
		attSig := ui.NewSignal(taskcard.Attempt{TaskID: "t1", ID: "a1", Source: "S", Target: "T", Title: "Plain", Instruction: "Body"})
		var gotA, gotHot []taskcard.Intent
		actSig := ui.NewSignalFunc(taskcard.Actions{
			Session:  "SessionBtn",
			Details:  "DetailsBtn",
			OnIntent: func(i taskcard.Intent) { gotA = append(gotA, i) },
		}, nil)

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(480), s.Padding(12)).Children(func() {
				taskcard.Card(stA, taskcard.Options{
					StateFunc:    activeSt.Get,
					SideFunc:     sideSig.Get,
					AttemptFunc:  attSig.Get,
					ActionsFunc:  actSig.Get,
					ReduceMotion: true,
				})
			})
		}, testkit.WithSize(520, 220))
		tt := h.Tester

		// Hold SessionBtn, swap StateFunc with same Attempt ID: zero calls.
		n := h.MustAccessByRole(ui.RoleButton, "SessionBtn")
		pt := ui.Point{X: n.Bounds.X + n.Bounds.W/2, Y: n.Bounds.Y + n.Bounds.H/2}
		tt.Press(pt, 0)
		activeSt.Set(stB)
		tt.Release(pt)
		if len(gotA) != 0 {
			t.Fatalf("plain SessionBtn fired across State swap: %v", gotA)
		}
		tt.Frame()

		// Hold DetailsBtn, swap Side Sent -> Received with same Attempt ID and State: zero calls.
		dn := h.MustAccessByRole(ui.RoleButton, "DetailsBtn")
		dpt := ui.Point{X: dn.Bounds.X + dn.Bounds.W/2, Y: dn.Bounds.Y + dn.Bounds.H/2}
		tt.Press(dpt, 0)
		sideSig.Set(taskcard.Received)
		tt.Release(dpt)
		if len(gotA) != 0 {
			t.Fatalf("plain DetailsBtn fired across Side swap: %v", gotA)
		}
		tt.Frame()

		// Same State, Side, Attempt: swap ONLY Actions callback while held -> invokes latest callback.
		dn = h.MustAccessByRole(ui.RoleButton, "DetailsBtn")
		dpt = ui.Point{X: dn.Bounds.X + dn.Bounds.W/2, Y: dn.Bounds.Y + dn.Bounds.H/2}
		tt.Press(dpt, 0)
		actSig.Set(taskcard.Actions{
			Session:  "SessionBtn",
			Details:  "DetailsBtn",
			OnIntent: func(i taskcard.Intent) { gotHot = append(gotHot, i) },
		})
		tt.Release(dpt)
		if len(gotHot) != 1 || gotHot[0].Kind != taskcard.OpenDetails {
			t.Fatalf("plain same-host callback hot-swap failed: %v", gotHot)
		}
	})
}

func TestTaskCardSameEventRoundTripOwnerInvalidation(t *testing.T) {
	for _, mode := range []string{"same_event_zero_frame", "zero_flush_in_release", "swap_to_B", "stable_source"} {
		t.Run(mode, func(t *testing.T) {
			stA := taskcard.NewState()
			stB := taskcard.NewState()
			activeSt := ui.NewSignal(stA)
			armedZeroFlush := false

			h := testkit.New(t, func() {
				root := ui.Column().Style(s.Width(460), s.Padding(12))
				root.ObserveInput(func(in ui.InputEvent) {
					if mode == "zero_flush_in_release" && armedZeroFlush && in.Kind == ui.InputPointerUp && in.Button == 0 {
						armedZeroFlush = false
						activeSt.Set(nil)
						activeSt.Set(stA)
					}
					if in.Kind == ui.InputKeyDown && in.Key == ui.KeyF2 {
						switch mode {
						case "same_event_zero_frame":
							activeSt.Set(nil)
							activeSt.Set(stA)
						case "swap_to_B":
							activeSt.Set(stB)
						}
					}
				})
				root.Children(func() {
					taskcard.Card(stA, taskcard.Options{
						StateFunc:    activeSt.Get,
						Attempt:      taskcard.Attempt{Title: "BatchTask", Instruction: "Body"},
						ReduceMotion: true,
					})
				})
			}, testkit.WithSize(500, 200))
			tt := h.Tester

			btn := h.MustAccessByRole(ui.RoleButton, "BatchTask")
			pt := ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2}
			tt.Press(pt, 0)
			if mode == "zero_flush_in_release" {
				armedZeroFlush = true
			} else if mode != "stable_source" {
				tt.KeyPress(0, ui.KeyF2)
			}
			tt.Release(pt)

			wantA := mode == "stable_source"
			if stA.IsExpanded() != wantA || stB.IsExpanded() {
				t.Fatalf("%s: stA=%v stB=%v, want stA=%v stB=false", mode, stA.IsExpanded(), stB.IsExpanded(), wantA)
			}
		})
	}
}

func TestTaskCardCaptureStealResetsPressedVisualState(t *testing.T) {
	for _, btn := range []int{1, 2} {
		t.Run(fmt.Sprintf("button_%d", btn), func(t *testing.T) {
			st := taskcard.NewState()
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(460), s.Padding(12), s.Gap(12)).Children(func() {
					taskcard.Card(st, taskcard.Options{
						Attempt:      taskcard.Attempt{Title: "StealTarget", Instruction: "Body"},
						ReduceMotion: true,
					})
					ui.ButtonBase().Label("StealB").Style(s.Width(80), s.Height(24))
				})
			}, testkit.WithSize(500, 200))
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

func TestSentTitleOrInstructionUpdateKeepsTrailingSessionClickable(t *testing.T) {
	st := taskcard.NewState()
	attSig := ui.NewSignal(taskcard.Attempt{
		TaskID:      "t1",
		ID:          "att-1",
		TargetID:    "sess-1",
		Target:      "Worker",
		Title:       "Initial title",
		Instruction: "Initial instruction",
	})
	var intents []taskcard.Intent

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(480), s.Padding(12)).Children(func() {
			taskcard.Card(st, taskcard.Options{
				ToolName:    "Dispatch",
				AttemptFunc: attSig.Get,
				Actions: taskcard.Actions{
					Session:  "OpenSession",
					OnIntent: func(i taskcard.Intent) { intents = append(intents, i) },
				},
				ReduceMotion: true,
			})
		})
	}, testkit.WithSize(520, 180))
	tt := h.Tester

	// Update Title and Instruction on the same ID without changing identity.
	attSig.Set(taskcard.Attempt{
		TaskID:      "t1",
		ID:          "att-1",
		TargetID:    "sess-1",
		Target:      "Worker",
		Title:       "Updated title",
		Instruction: "Updated instruction",
	})
	tt.Frame()
	if !tt.HasText("Updated title") {
		t.Fatalf("updated title did not render: %v", tt.Texts())
	}

	sessNode := h.MustAccessByRole(ui.RoleButton, "OpenSession")
	tt.ClickAt(sessNode.Bounds.Center())
	tt.Frame()
	if len(intents) != 1 || intents[0].TaskID != "t1" || intents[0].AttemptID != "att-1" || intents[0].Kind != taskcard.OpenSession {
		t.Fatalf("fresh click after title/instruction update failed: intents=%+v", intents)
	}

	// Genuine owner swap during held press still rejects the stale release.
	pt := h.MustAccessByRole(ui.RoleButton, "OpenSession").Bounds.Center()
	tt.Press(pt, 0)
	attSig.Set(taskcard.Attempt{
		TaskID:      "t2",
		ID:          "att-2",
		TargetID:    "sess-2",
		Target:      "Worker 2",
		Title:       "Other task",
		Instruction: "Other instruction",
	})
	tt.Release(pt)
	tt.Frame()
	if len(intents) != 1 {
		t.Fatalf("stale release across owner swap fired: intents=%+v", intents)
	}

	// Fresh click on the new owner opens the new session cleanly.
	tt.ClickAt(h.MustAccessByRole(ui.RoleButton, "OpenSession").Bounds.Center())
	tt.Frame()
	if len(intents) != 2 || intents[1].TaskID != "t2" || intents[1].AttemptID != "att-2" || intents[1].Kind != taskcard.OpenSession {
		t.Fatalf("fresh click on new owner failed: intents=%+v", intents)
	}
}

func TestSentReduceMotionForwardsToToolCallDetailExpand(t *testing.T) {
	t.Run("static", func(t *testing.T) {
		mountCard := func(reduce bool) (*testkit.Harness, *taskcard.State, ui.Element) {
			st := taskcard.NewState()
			var el ui.Element
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(420), s.Padding(12)).Children(func() {
					el = taskcard.Card(st, taskcard.Options{
						ToolName:     "Dispatch",
						Style:        card.ToolCallOutlined,
						ReduceMotion: reduce,
						Attempt: taskcard.Attempt{
							TaskID:      "t1",
							ID:          "a1",
							Title:       "Expand task",
							Instruction: "Full dispatch body",
							Target:      "Worker",
						},
						Observation: taskcard.Observation{Phase: taskcard.Returned},
					})
				})
			}, testkit.WithSize(460, 260))
			h.Frame()
			return h, st, el
		}

		normalH, normalSt, normalEl := mountCard(false)
		reducedH, reducedSt, reducedEl := mountCard(true)
		if reducedEl.Bounds() != normalEl.Bounds() {
			t.Fatalf("ReduceMotion wrapper changed sent card root sizing: reduced=%+v normal=%+v", reducedEl.Bounds(), normalEl.Bounds())
		}

		normalSt.SetExpanded(true)
		normalH.Frame()
		if !normalH.Animating() {
			t.Fatal("expected normal sent card detail expand to animate")
		}

		reducedSt.SetExpanded(true)
		reducedH.Frame()
		if reducedH.Animating() || reducedH.Timers() != 0 || reducedH.FrameRequested() {
			t.Fatalf("static ReduceMotion sent card animated detail expand: anim=%v timers=%d req=%v",
				reducedH.Animating(), reducedH.Timers(), reducedH.FrameRequested())
		}
		if !reducedH.HasText("Full dispatch body") {
			t.Fatal("static ReduceMotion sent card did not reveal detail body")
		}
	})

	t.Run("dynamic", func(t *testing.T) {
		st := taskcard.NewState()
		redSig := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(420), s.Padding(12)).Children(func() {
				taskcard.Card(st, taskcard.Options{
					ToolName:         "Dispatch",
					Style:            card.ToolCallOutlined,
					ReduceMotionFunc: redSig.Get,
					Attempt: taskcard.Attempt{
						TaskID:      "t1",
						ID:          "a1",
						Title:       "Dynamic expand",
						Instruction: "Dynamic dispatch body",
						Target:      "Worker",
					},
					Observation: taskcard.Observation{Phase: taskcard.Returned},
				})
			})
		}, testkit.WithSize(460, 260))
		h.Frame()

		st.SetExpanded(true)
		h.Frame()
		if !h.Animating() {
			t.Fatal("expected dynamic sent card expand to animate while ReduceMotionFunc is false")
		}

		redSig.Set(true)
		h.Frame()
		if h.Animating() || h.Timers() != 0 || h.FrameRequested() {
			t.Fatalf("toggling ReduceMotionFunc true mid-expand left motion active: anim=%v timers=%d req=%v",
				h.Animating(), h.Timers(), h.FrameRequested())
		}

		st.SetExpanded(false)
		h.Frame()
		st.SetExpanded(true)
		h.Frame()
		if h.Animating() || h.Timers() != 0 || h.FrameRequested() {
			t.Fatalf("re-expanding while ReduceMotionFunc is true animated: anim=%v timers=%d req=%v",
				h.Animating(), h.Timers(), h.FrameRequested())
		}
		if !h.HasText("Dynamic dispatch body") {
			t.Fatal("dynamic ReduceMotion sent card did not reveal detail body")
		}
	})
}
