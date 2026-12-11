package card_test

import (
	"bytes"
	"fmt"
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCardWindowFreeHelpersAndFirstReadReactiveStates(t *testing.T) {
	// Window-free calls must never panic.
	if got := card.ToolIconTint(card.ToolIconExecute, theme.TintPercent(50)); got.A == 0 {
		t.Fatal("window-free ToolIconTint returned transparent color")
	}
	var nilRecap *card.RecapState
	nilRecap.SetExpanded(true)
	if nilRecap.IsExpanded() {
		t.Fatal("nil RecapState reported expanded")
	}
	var nilGroup *card.ToolGroupState
	nilGroup.Close()
	if nilGroup.Filter() != "" || !nilGroup.Includes("id", "cat") {
		t.Fatal("nil ToolGroupState returned unexpected filter state")
	}

	// Zero-value states work outside a window and subscribe on first read.
	var recap card.RecapState
	var group card.ToolGroupState
	recapReads, groupReads := 0, 0
	lastRecap := false
	lastFilter := ""
	h := testkit.New(t, func() {
		ui.Watch(recap.IsExpanded, func(v, _ bool) {
			recapReads++
			lastRecap = v
		})
		ui.Watch(group.Filter, func(v, _ string) {
			groupReads++
			lastFilter = v
		})
	}, testkit.WithSize(200, 100))
	if recapReads != 1 || lastRecap || groupReads != 1 || lastFilter != "" {
		t.Fatalf("unexpected initial watch: recap=(%d,%v) group=(%d,%q)", recapReads, lastRecap, groupReads, lastFilter)
	}
	recap.SetExpanded(true)
	h.Frame()
	if recapReads != 2 || !lastRecap {
		t.Fatalf("first read of RecapState.IsExpanded did not subscribe reactively: reads=%d last=%v", recapReads, lastRecap)
	}
}

func TestCardIndependentDisabledAndZeroFrameKeepFocusGuards(t *testing.T) {
	openExp := ui.NewSignal(false)
	openCall := ui.NewSignal(false)
	ownDis := ui.NewSignal(true)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
			card.ExpandableCard(openExp, card.ExpandableCardOptions{
				Title:        "IndExp",
				DisabledFunc: ownDis.Get,
				ReduceMotion: true,
			}, func() { ui.Text("Body") }).Disabled(true)
			card.ToolCall(openCall, card.ToolCallOptions{
				Name:         "IndCall",
				Summary:      "main.go",
				Status:       "Done",
				DisabledFunc: ownDis.Get,
				ReduceMotion: true,
				Detail:       func() { ui.Text("Detail") },
			}).Disabled(true)
		})
	}, testkit.WithSize(420, 200))
	tt := h.Tester

	// Flipping internal DisabledFunc true->false must NEVER clear caller .Disabled(true).
	ownDis.Set(false)
	tt.Frame()
	rExp := h.MustAccessByRole(ui.RoleDisclosure, "IndExp").Bounds
	tt.ClickAt(ui.Point{X: rExp.X + rExp.W/2, Y: rExp.Y + rExp.H/2})
	rCall := h.MustAccessByRole(ui.RoleDisclosure, "IndCall main.go Done").Bounds
	tt.ClickAt(ui.Point{X: rCall.X + rCall.W/2, Y: rCall.Y + rCall.H/2})
	if openExp.Peek() || openCall.Peek() {
		t.Fatalf("internal DisabledFunc true->false cleared caller root.Disabled(true): exp=%v call=%v", openExp.Peek(), openCall.Peek())
	}

	// Zero-frame ancestor disable under KeepFocus blocks click release without stealing focus.
	ancDis := ui.NewSignal(false)
	openKF := ui.NewSignal(false)
	h2 := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
			ui.Button("FocusHost")
			ui.Column().Disabled(ancDis).Children(func() {
				card.ExpandableCard(openKF, card.ExpandableCardOptions{
					Title:        "KeepCard",
					ReduceMotion: true,
				}, func() { ui.Text("Details") }).KeepFocus()
			})
		})
	}, testkit.WithSize(420, 200))
	tt2 := h2.Tester
	tt2.Key(0, ui.KeyTab)
	if !tt2.Focused("FocusHost") {
		t.Fatal("FocusHost did not take focus")
	}
	rk := h2.MustAccessByRole(ui.RoleDisclosure, "KeepCard").Bounds
	pk := ui.Point{X: rk.X + rk.W/2, Y: rk.Y + rk.H/2}
	tt2.Press(pk, 0)
	ancDis.Set(true)
	tt2.Release(pk)
	if openKF.Peek() {
		t.Fatal("zero-frame KeepFocus ancestor disable allowed disclosure commit")
	}
	if !tt2.Focused("FocusHost") {
		t.Fatal("KeepFocus card disturbed FocusHost")
	}
}

func TestCardSecondaryAndMiddleButtonCaptureGuards(t *testing.T) {
	for _, btn := range []int{1, 2} {
		t.Run(fmt.Sprintf("button=%d", btn), func(t *testing.T) {
			openExpA, openExpB := ui.NewSignal(false), ui.NewSignal(false)
			openCallA, openCallB := ui.NewSignal(false), ui.NewSignal(false)
			summaryClicks := 0
			trailingClicks := 0
			groupA, groupB := card.NewToolGroupState(), card.NewToolGroupState()

			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
					card.ExpandableCard(openExpA, card.ExpandableCardOptions{Title: "ExpA", ReduceMotion: true}, func() { ui.Text("A") })
					card.ExpandableCard(openExpB, card.ExpandableCardOptions{Title: "ExpB", ReduceMotion: true}, func() { ui.Text("B") })
					card.ToolCall(openCallA, card.ToolCallOptions{
						Name: "CallA", Summary: "a.go", Status: "Done", ReduceMotion: true,
						OpenSummaryLabel: "OpenA", OnOpenSummary: func() { summaryClicks++ },
						TrailingAction: &card.ToolCallAction{Icon: icons.FileDiff(), Label: "DiffA", OnClick: func() { trailingClicks++ }},
						Detail:         func() { ui.Text("DA") },
					})
					card.ToolCall(openCallB, card.ToolCallOptions{
						Name: "CallB", Summary: "b.go", Status: "Done", ReduceMotion: true,
						OpenSummaryLabel: "OpenB", OnOpenSummary: func() { summaryClicks++ },
						TrailingAction: &card.ToolCallAction{Icon: icons.FileDiff(), Label: "DiffB", OnClick: func() { trailingClicks++ }},
						Detail:         func() { ui.Text("DB") },
					})
					card.ToolGroup(groupA, card.ToolGroupOptions{
						Header:  card.ToolCallOptions{Name: "GrpA", Status: "Done", ReduceMotion: true},
						Filters: []card.ToolGroupFilter{{ID: "fa", Label: "FiltA", Count: 1}},
						Rows:    func() { ui.Text("GA") },
					})
					card.ToolGroup(groupB, card.ToolGroupOptions{
						Header:  card.ToolCallOptions{Name: "GrpB", Status: "Done", ReduceMotion: true},
						Filters: []card.ToolGroupFilter{{ID: "fb", Label: "FiltB", Count: 1}},
						Rows:    func() { ui.Text("GB") },
					})
				})
			}, testkit.WithSize(560, 520))
			tt := h.Tester

			steal := func(role ui.AccessRole, nameA, nameB string) {
				t.Helper()
				ra := h.MustAccessByRole(role, nameA).Bounds
				rb := h.MustAccessByRole(role, nameB).Bounds
				pa := ui.Point{X: ra.X + ra.W/2, Y: ra.Y + ra.H/2}
				pb := ui.Point{X: rb.X + rb.W/2, Y: rb.Y + rb.H/2}
				tt.Press(pa, 0)
				tt.PressButton(pb, btn, 0)
				tt.Release(pb)
				tt.ReleaseButton(pb, btn) // non-primary released LAST
			}

			steal(ui.RoleDisclosure, "ExpA", "ExpB")
			if openExpA.Peek() || openExpB.Peek() {
				t.Fatalf("button=%d capture steal toggled ExpandableCard: A=%v B=%v", btn, openExpA.Peek(), openExpB.Peek())
			}

			// Click passive name area of CallA/CallB disclosures.
			ra := h.MustAccessByRole(ui.RoleDisclosure, "CallA a.go Done").Bounds
			rb := h.MustAccessByRole(ui.RoleDisclosure, "CallB b.go Done").Bounds
			pa := ui.Point{X: ra.X + 20, Y: ra.Y + ra.H/2}
			pb := ui.Point{X: rb.X + 20, Y: rb.Y + rb.H/2}
			tt.Press(pa, 0)
			tt.PressButton(pb, btn, 0)
			tt.Release(pb)
			tt.ReleaseButton(pb, btn)
			if openCallA.Peek() || openCallB.Peek() {
				t.Fatalf("button=%d capture steal toggled ToolCall: A=%v B=%v", btn, openCallA.Peek(), openCallB.Peek())
			}

			steal(ui.RoleButton, "OpenA", "OpenB")
			steal(ui.RoleButton, "DiffA", "DiffB")
			if summaryClicks != 0 || trailingClicks != 0 {
				t.Fatalf("button=%d capture steal fired ToolCall actions: summary=%d trailing=%d", btn, summaryClicks, trailingClicks)
			}

			steal(ui.RoleToggleButton, "FiltA 1", "FiltB 1")
			if groupA.Filter() != "" || groupB.Filter() != "" {
				t.Fatalf("button=%d capture steal toggled ToolGroup filter: A=%q B=%q", btn, groupA.Filter(), groupB.Filter())
			}

			// Non-primary-last release must NOT poison subsequent keyboard Space activation on ExpB.
			if err := tt.Focus("ExpB"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeySpace)
			if !openExpB.Peek() {
				t.Fatalf("button=%d non-primary-last release poisoned subsequent keyboard activation on ExpB", btn)
			}
		})
	}
}

func TestCardDynamicNilIsolationAndExternalSliceMutationSafety(t *testing.T) {
	staticOpen := ui.NewSignal(false)
	dynOpen := ui.NewSignal[*ui.Signal[bool]](nil)
	group := card.NewToolGroupState()

	filters := []card.ToolGroupFilter{{ID: "read", Label: "Read", Count: 2}}
	reveals := []string{"r1"}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
			// Dynamic ExpandedFunc returning nil must NEVER fall back to staticOpen.
			card.ExpandableCard(staticOpen, card.ExpandableCardOptions{
				ExpandedFunc: dynOpen.Get,
				Title:        "DynNilCard",
				ReduceMotion: true,
			}, func() { ui.Text("AlwaysOpenBody") })

			// Constant closures must trigger zero StaticEffects (checked by testkit).
			card.ToolCall(nil, card.ToolCallOptions{
				NameFunc:     func() string { return "ConstTool" },
				SummaryFunc:  func() string { return "const.go" },
				StatusFunc:   func() string { return "Done" },
				ReduceMotion: true,
			})

			card.ToolGroup(group, card.ToolGroupOptions{
				Header:    card.ToolCallOptions{Name: "MutSafe", Status: "Done", ReduceMotion: true},
				Filters:   filters,
				RevealIDs: reveals,
				Rows:      func() { ui.Text("Row") },
			})
		})
	}, testkit.WithSize(460, 260))
	tt := h.Tester

	if !tt.HasText("AlwaysOpenBody") {
		t.Fatal("dynamic nil ExpandedFunc did not render always-open body")
	}
	if _, ok := tt.AccessByRole(ui.RoleDisclosure, "DynNilCard"); ok {
		t.Fatal("dynamic nil ExpandedFunc fell back to staticOpen and exposed disclosure role")
	}
	if staticOpen.Peek() {
		t.Fatal("staticOpen was mutated")
	}

	// Mutating caller-owned slices after mount must not corrupt cloned snapshot state.
	filters[0].Label = "MUTATED"
	reveals[0] = "MUTATED"
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleToggleButton, "Read 2"); !ok {
		t.Fatal("external slice mutation corrupted cloned ToolGroup filters")
	}
}

func TestCardDynamicThemedAndSymbolicColorImmediateUpdate(t *testing.T) {
	redAccent := s.RGB(220, 38, 38)
	greenAccent := s.RGB(22, 163, 74)
	blueAccent := s.RGB(37, 99, 235)

	lightTheme := *theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}).Theme
	lightTheme.Accent = redAccent
	darkTheme := *theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}).Theme
	darkTheme.Accent = greenAccent
	oledTheme := *theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}).Theme
	oledTheme.Accent = blueAccent

	scoped := ui.NewSignal(&lightTheme)

	h := testkit.New(t, func() {
		ui.Themed(scoped).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
				card.ToolCall(nil, card.ToolCallOptions{
					Style:        card.ToolCallOutlined,
					Name:         "ThemedCall",
					Summary:      "sym.go",
					Icon:         icons.Terminal(),
					IconColor:    s.Palette.Accent,
					StatusColor:  s.Palette.Accent,
					Status:       "Approved",
					ReduceMotion: true,
				})
			})
		})
	}, testkit.WithSize(420, 120))
	tt := h.Tester

	nameRect, ok := tt.Find("ThemedCall")
	if !ok {
		t.Fatal("missing ThemedCall label")
	}
	statusRect, ok := tt.Find("Approved")
	if !ok {
		t.Fatal("missing Approved status")
	}
	// Leading 14x14 icon sits immediately before the tool name; status dot sits after the pill.
	iconBox := ui.Rect{X: max(0, nameRect.X-24), Y: nameRect.Y - 4, W: 22, H: nameRect.H + 8}
	dotBox := ui.Rect{X: statusRect.X + statusRect.W + 2, Y: statusRect.Y - 4, W: 44, H: statusRect.H + 8}

	hasDominantChannel := func(region ui.Rect, want s.Color) bool {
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

	checkAccent := func(stage string, want s.Color) {
		t.Helper()
		if !hasDominantChannel(iconBox, want) {
			t.Fatalf("%s: icon region did not paint expected symbolic Accent %v on first frame", stage, want)
		}
		if !hasDominantChannel(dotBox, want) {
			t.Fatalf("%s: status dot region did not paint expected symbolic Accent %v on first frame", stage, want)
		}
	}

	checkAccent("light-initial", redAccent)

	// Switch to dark green Accent: assert on Frame 1, then stability on Frame 2.
	scoped.Set(&darkTheme)
	tt.Frame()
	checkAccent("dark-frame-1", greenAccent)
	frame1Dark := bytes.Clone(tt.Image().Pix)
	tt.Frame()
	checkAccent("dark-frame-2", greenAccent)
	_ = frame1Dark

	// Switch to OLED blue Accent on Frame 1.
	scoped.Set(&oledTheme)
	tt.Frame()
	checkAccent("oled-frame-1", blueAccent)
	tt.Frame()
	checkAccent("oled-frame-2", blueAccent)

	// Round-trip A -> B -> A back to light red Accent on Frame 1.
	scoped.Set(&lightTheme)
	tt.Frame()
	checkAccent("light-return-frame-1", redAccent)
}

func TestCardPurePaintAnimationBudgetAndImmediateZeroTimersOnStop(t *testing.T) {
	for _, tc := range []struct {
		name string
		stop func(tt *ui.Tester, dis, red, off *ui.Signal[bool])
	}{
		{"ReduceMotion", func(_ *ui.Tester, _, red, _ *ui.Signal[bool]) { red.Set(true) }},
		{"Disabled", func(_ *ui.Tester, dis, _, _ *ui.Signal[bool]) { dis.Set(true) }},
		{"WindowHidden", func(tt *ui.Tester, _, _, _ *ui.Signal[bool]) { tt.SetWindowHidden(true) }},
		{"WindowInactive", func(tt *ui.Tester, _, _, _ *ui.Signal[bool]) { tt.SetWindowActive(false) }},
		{"OutOfView", func(_ *ui.Tester, _, _, off *ui.Signal[bool]) { off.Set(true) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dis := ui.NewSignal(false)
			red := ui.NewSignal(false)
			off := ui.NewSignal(false)
			recap := card.NewRecapState()
			h := testkit.New(t, func() {
				ui.Column().Style(
					s.Width(s.Fill),
					s.Height(s.Fill),
					s.Gap(8),
					s.Dynamic(func() s.Attr {
						if off.Get() {
							return s.Padding(600, 0, 0, 0)
						}
						return s.Padding(12)
					}),
				).Disabled(dis).Children(func() {
					card.ToolCall(nil, card.ToolCallOptions{
						Name:             "Run",
						Summary:          "go test",
						Icon:             icons.Terminal(),
						Busy:             true,
						ReduceMotionFunc: red.Get,
					})
					card.Recap(recap, card.ToolCallOptions{
						Name:             "/recap",
						Summary:          "Summary",
						Busy:             true,
						ReduceMotionFunc: red.Get,
					})
				})
			}, testkit.WithSize(420, 160))
			tt := h.Tester

			before := tt.Stats()
			tt.Advance(120 * time.Millisecond)
			after := tt.Stats()
			if after.Made != before.Made || after.Measured != before.Measured {
				t.Fatalf("busy card animation mutated elements/layout: Made=%d Measured=%d", after.Made-before.Made, after.Measured-before.Measured)
			}

			tc.stop(tt, dis, red, off)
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

func rectCenter(r ui.Rect) ui.Point {
	return ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
}

func TestCardToolCallActionIdentityLockedAcrossExpandedSwap(t *testing.T) {
	expA := ui.NewSignal(false)
	expB := ui.NewSignal(false)
	activeExp := ui.NewSignal(expA)
	summaryCallsA, summaryCallsB := 0, 0
	trailingCallsA, trailingCallsB := 0, 0

	var summaryFn *ui.Signal[func()]
	var trailingAct *ui.Signal[*card.ToolCallAction]
	summaryFn = ui.NewSignalFunc(func() { summaryCallsA++ }, nil)
	trailingAct = ui.NewSignalFunc(&card.ToolCallAction{
		Icon:    icons.ExternalLink(),
		Label:   "Open Diff",
		OnClick: func() { trailingCallsA++ },
	}, nil)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(420), s.Padding(12)).Children(func() {
			card.ToolCall(expA, card.ToolCallOptions{
				ExpandedFunc:       activeExp.Get,
				Name:               "Edit",
				Summary:            "main.go",
				Status:             "Done",
				Succeeded:          true,
				ReduceMotion:       true,
				OnOpenSummaryFunc:  summaryFn.Get,
				TrailingActionFunc: trailingAct.Get,
				Detail:             func() { ui.Text("diff body") },
			})
		})
	}, testkit.WithSize(460, 140))
	tt := h.Tester

	// 1. Hold summary button, swap ExpandedFunc A -> B and callback A -> B: zero calls to either.
	sumNode, ok := tt.AccessByRole(ui.RoleButton, "main.go")
	if !ok {
		t.Fatal("missing summary link button")
	}
	sumPt := rectCenter(sumNode.Bounds)
	tt.Press(sumPt, 0)
	activeExp.Set(expB)
	summaryFn.Set(func() { summaryCallsB++ })
	tt.Release(sumPt)
	if summaryCallsA != 0 || summaryCallsB != 0 {
		t.Fatalf("summary action fired across ExpandedFunc A->B swap: A=%d B=%d", summaryCallsA, summaryCallsB)
	}

	// 2. Same host (activeExp stays expB), swap ONLY callback while held: invokes latest callback.
	latestSummaryCalls := 0
	tt.Press(sumPt, 0)
	summaryFn.Set(func() { latestSummaryCalls++ })
	tt.Release(sumPt)
	if latestSummaryCalls != 1 {
		t.Fatalf("same-host summary callback swap failed: latest=%d, want 1", latestSummaryCalls)
	}

	// 3. Hold trailing action, swap ExpandedFunc B -> A and action callback: zero calls.
	actNode, ok := tt.AccessByRole(ui.RoleButton, "Open Diff")
	if !ok {
		t.Fatal("missing trailing action button")
	}
	actPt := rectCenter(actNode.Bounds)
	tt.Press(actPt, 0)
	activeExp.Set(expA)
	trailingAct.Set(&card.ToolCallAction{
		Icon:    icons.ExternalLink(),
		Label:   "Open Diff",
		OnClick: func() { trailingCallsB++ },
	})
	tt.Release(actPt)
	if trailingCallsA != 0 || trailingCallsB != 0 {
		t.Fatalf("trailing action fired across ExpandedFunc swap: A=%d B=%d", trailingCallsA, trailingCallsB)
	}

	// 4. Same host, swap ONLY trailing callback while held: invokes latest callback.
	latestTrailingCalls := 0
	tt.Press(actPt, 0)
	trailingAct.Set(&card.ToolCallAction{
		Icon:    icons.ExternalLink(),
		Label:   "Open Diff",
		OnClick: func() { latestTrailingCalls++ },
	})
	tt.Release(actPt)
	if latestTrailingCalls != 1 {
		t.Fatalf("same-host trailing callback swap failed: latest=%d, want 1", latestTrailingCalls)
	}

	// 5. Dynamic nil ExpandedFunc must not fall back to static expA.
	tt.Press(sumPt, 0)
	activeExp.Set(nil)
	tt.Release(sumPt)
	if latestSummaryCalls != 1 {
		t.Fatalf("summary action fired after ExpandedFunc became nil: %d", latestSummaryCalls)
	}
}

func TestCardSameEventRoundTripOwnerInvalidation(t *testing.T) {
	// Test both post-handler zero-Frame flush and zero-Flush inside release ObserveInput before OnClick.
	for _, mode := range []string{"same_event_zero_frame", "zero_flush_in_release", "swap_to_B", "stable_source"} {
		t.Run(mode, func(t *testing.T) {
			expA := ui.NewSignal(false)
			expB := ui.NewSignal(false)
			activeExp := ui.NewSignal(expA)
			groupA := card.NewToolGroupState()
			groupA.SetOpen(false)
			groupB := card.NewToolGroupState()
			groupB.SetOpen(false)
			activeGroup := ui.NewSignal(groupA)

			armedZeroFlush := false
			h := testkit.New(t, func() {
				root := ui.Column().Style(s.Width(420), s.Padding(12), s.Gap(8))
				root.ObserveInput(func(in ui.InputEvent) {
					if mode == "zero_flush_in_release" && armedZeroFlush && in.Kind == ui.InputPointerUp && in.Button == 0 {
						armedZeroFlush = false
						activeExp.Set(nil)
						activeExp.Set(expA)
						activeGroup.Set(nil)
						activeGroup.Set(groupA)
					}
					if in.Kind == ui.InputKeyDown && in.Key == ui.KeyF2 {
						switch mode {
						case "same_event_zero_frame":
							activeExp.Set(nil)
							activeExp.Set(expA)
							activeGroup.Set(nil)
							activeGroup.Set(groupA)
						case "swap_to_B":
							activeExp.Set(expB)
							activeGroup.Set(groupB)
						}
					}
				})
				root.Children(func() {
					card.ExpandableCard(expA, card.ExpandableCardOptions{
						ExpandedFunc: activeExp.Get,
						Title:        "BatchCard",
						ReduceMotion: true,
					}, func() { ui.Text("Body") })
					card.ToolGroup(groupA, card.ToolGroupOptions{
						StateFunc:     activeGroup.Get,
						FollowingText: true,
						Header:        card.ToolCallOptions{Name: "BatchGroup", Summary: "2 calls", Status: "Done", ReduceMotion: true},
						Rows:          func() { ui.Text("Row") },
					})
				})
			}, testkit.WithSize(460, 240))
			tt := h.Tester

			cardNode, ok := tt.AccessByRole(ui.RoleDisclosure, "BatchCard")
			if !ok {
				t.Fatal("missing BatchCard")
			}
			cardPt := rectCenter(cardNode.Bounds)
			tt.Press(cardPt, 0)
			if mode == "zero_flush_in_release" {
				armedZeroFlush = true
			} else if mode != "stable_source" {
				// Fires real SDK InputKeyDown inside one reactive.Handle batch; zero tt.Frame()!
				tt.KeyPress(0, ui.KeyF2)
			}
			tt.Release(cardPt)

			wantCard := mode == "stable_source"
			if expA.Peek() != wantCard || expB.Peek() {
				t.Fatalf("%s: ExpandableCard expA=%v expB=%v, want expA=%v expB=false", mode, expA.Peek(), expB.Peek(), wantCard)
			}

			// Reset for ToolGroup test.
			activeGroup.Set(groupA)
			tt.Frame()
			groupNode, ok := tt.AccessByRole(ui.RoleDisclosure, "BatchGroup 2 calls Done")
			if !ok {
				t.Fatal("missing BatchGroup")
			}
			groupPt := rectCenter(groupNode.Bounds)
			tt.Press(groupPt, 0)
			if mode == "zero_flush_in_release" {
				armedZeroFlush = true
			} else if mode != "stable_source" {
				tt.KeyPress(0, ui.KeyF2)
			}
			tt.Release(groupPt)

			wantGroup := mode == "stable_source"
			if groupA.IsOpen() != wantGroup || groupB.IsOpen() {
				t.Fatalf("%s: ToolGroup groupA=%v groupB=%v, want groupA=%v groupB=false", mode, groupA.IsOpen(), groupB.IsOpen(), wantGroup)
			}
		})
	}
}

func TestCardStandaloneHeaderSelfDisabledStopsDelegatedPixelFields(t *testing.T) {
	for _, field := range []string{"RetryField", "CompactionField"} {
		t.Run(field+"_static_disabled", func(t *testing.T) {
			opts := card.ToolCallOptions{
				Name:     "Run",
				Summary:  "waiting",
				Status:   "Busy",
				Busy:     true,
				Disabled: true,
			}
			if field == "RetryField" {
				opts.RetryField = true
			} else {
				opts.CompactionField = true
			}
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(360), s.Padding(8)).Children(func() {
					card.ToolCallHeader(nil, opts)
				})
			}, testkit.WithSize(400, 90))
			tt := h.Tester
			// Settle initial mount layout-width probe (Size() fires after Frame 1 paint).
			tt.Frame()
			if tt.Timers() != 0 || tt.Animating() || tt.FrameRequested() {
				t.Fatalf("%s static disabled still active: timers=%d anim=%v req=%v",
					field, tt.Timers(), tt.Animating(), tt.FrameRequested())
			}
			snap := bytes.Clone(tt.Image().Pix)
			tt.Advance(2 * time.Second)
			if tt.Timers() != 0 || tt.Animating() || tt.FrameRequested() {
				t.Fatalf("%s static disabled renewed after 2s: timers=%d anim=%v req=%v",
					field, tt.Timers(), tt.Animating(), tt.FrameRequested())
			}
			if !bytes.Equal(snap, tt.Image().Pix) {
				t.Fatalf("%s static disabled pixels mutated over 2s", field)
			}
		})

		t.Run(field+"_dynamic_toggle_and_resume", func(t *testing.T) {
			dis := ui.NewSignal(false)
			opts := card.ToolCallOptions{
				Name:         "Run",
				Summary:      "waiting",
				Status:       "Busy",
				Busy:         true,
				DisabledFunc: dis.Get,
			}
			if field == "RetryField" {
				opts.RetryField = true
			} else {
				opts.CompactionField = true
			}
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(360), s.Padding(8)).Children(func() {
					card.ToolCallHeader(nil, opts)
				})
			}, testkit.WithSize(400, 90))
			tt := h.Tester

			// Confirm active before disable.
			before := bytes.Clone(tt.Image().Pix)
			tt.Advance(180 * time.Millisecond)
			if bytes.Equal(before, tt.Image().Pix) {
				t.Fatalf("%s was not animating before disable", field)
			}

			// Self-disable: must stop renewing (drain any single pending SDK cadence tick if needed, then zero over 2s).
			dis.Set(true)
			tt.Frame()
			tt.Advance(60 * time.Millisecond)
			if tt.Timers() != 0 || tt.Animating() || tt.FrameRequested() {
				t.Fatalf("%s self-disabled did not stop: timers=%d anim=%v req=%v",
					field, tt.Timers(), tt.Animating(), tt.FrameRequested())
			}
			frozen := bytes.Clone(tt.Image().Pix)
			tt.Advance(2 * time.Second)
			if tt.Timers() != 0 || tt.Animating() || tt.FrameRequested() {
				t.Fatalf("%s self-disabled renewed over 2s: timers=%d anim=%v req=%v",
					field, tt.Timers(), tt.Animating(), tt.FrameRequested())
			}
			if !bytes.Equal(frozen, tt.Image().Pix) {
				t.Fatalf("%s pixels changed while self-disabled", field)
			}

			// Re-enable: motion resumes cleanly.
			dis.Set(false)
			tt.Frame()
			resumedBefore := bytes.Clone(tt.Image().Pix)
			tt.Advance(220 * time.Millisecond)
			if bytes.Equal(resumedBefore, tt.Image().Pix) {
				t.Fatalf("%s did not resume animation after re-enable", field)
			}
		})
	}
}

func TestCardStandaloneHeaderDynamicNilClearsDisclosureAndFocus(t *testing.T) {
	staticExp := ui.NewSignal(false)
	expA := ui.NewSignal(false)
	dynExp := ui.NewSignal[*ui.Signal[bool]](nil)
	var headerEl ui.Element

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(380), s.Padding(12), s.Gap(8)).Children(func() {
			ui.ButtonBase().Label("Before").Style(s.Width(80), s.Height(24))
			headerEl = card.ToolCallHeader(staticExp, card.ToolCallOptions{
				ExpandedFunc: dynExp.Get,
				Name:         "DynHead",
				Summary:      "info.go",
				Status:       "Done",
				Succeeded:    true,
				ReduceMotion: true,
			})
			ui.ButtonBase().Label("After").Style(s.Width(80), s.Height(24))
		})
	}, testkit.WithSize(420, 140))
	tt := h.Tester

	// Initially nil: no RoleDisclosure, child text remains readable, Tab skips header, direct Focus fails, Space does not mutate staticExp.
	if _, ok := tt.AccessByRole(ui.RoleDisclosure, "DynHead info.go Done"); ok {
		t.Fatal("standalone header with nil ExpandedFunc exposed RoleDisclosure")
	}
	if !tt.HasText("DynHead") || !tt.HasText("info.go") {
		t.Fatal("standalone header with nil ExpandedFunc hid readable child text")
	}
	headerEl.Focus()
	tt.Frame()
	if headerEl.Focused() {
		t.Fatal("direct Focus succeeded on standalone header when ExpandedFunc returned nil")
	}
	tt.Key(0, ui.KeyTab) // Before
	tt.Key(0, ui.KeyTab) // Must skip DynHead and land on After
	if headerEl.Focused() {
		t.Fatal("Tab focused standalone header when ExpandedFunc returned nil")
	}
	tt.Key(0, ui.KeySpace)
	if staticExp.Peek() {
		t.Fatal("static fallback expanded signal was mutated when ExpandedFunc returned nil")
	}

	// nil -> A: exposes RoleDisclosure, accepts Focus and Space.
	dynExp.Set(expA)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDisclosure, "DynHead info.go Done"); !ok {
		t.Fatal("standalone header did not restore RoleDisclosure when ExpandedFunc became non-nil")
	}
	headerEl.Focus()
	tt.Frame()
	if !headerEl.Focused() {
		t.Fatal("direct Focus failed after ExpandedFunc became non-nil")
	}
	tt.Key(0, ui.KeySpace)
	if !expA.Peek() || staticExp.Peek() {
		t.Fatalf("Space toggle failed on expA: expA=%v staticExp=%v", expA.Peek(), staticExp.Peek())
	}

	// A -> nil: clears RoleDisclosure, blurs focus, ignores direct Focus and Space.
	dynExp.Set(nil)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDisclosure, "DynHead info.go Done"); ok {
		t.Fatal("standalone header retained RoleDisclosure after A -> nil")
	}
	if headerEl.Focused() {
		t.Fatal("standalone header retained focus after A -> nil")
	}
	headerEl.Focus()
	tt.Frame()
	if headerEl.Focused() {
		t.Fatal("direct Focus succeeded after A -> nil")
	}
	tt.Key(0, ui.KeySpace)
	if !expA.Peek() || staticExp.Peek() {
		t.Fatalf("Space mutated signal after A -> nil: expA=%v staticExp=%v", expA.Peek(), staticExp.Peek())
	}
}

func TestCardCaptureStealResetsPressedVisualState(t *testing.T) {
	for _, button := range []int{1, 2} {
		t.Run(fmt.Sprintf("button_%d", button), func(t *testing.T) {
			sumClicks, trailClicks := 0, 0
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(420), s.Padding(12), s.Gap(12)).Children(func() {
					card.ToolCall(nil, card.ToolCallOptions{
						Style:        card.ToolCallOutlined,
						Name:         "Edit",
						Summary:      "target.go",
						Status:       "Done",
						Succeeded:    true,
						ReduceMotion: true,
						OnOpenSummary: func() {
							sumClicks++
						},
						TrailingAction: &card.ToolCallAction{
							Icon:    icons.ExternalLink(),
							Label:   "Jump",
							OnClick: func() { trailClicks++ },
						},
					})
					ui.ButtonBase().Label("StealB").Style(s.Width(80), s.Height(24))
				})
			}, testkit.WithSize(460, 160))
			tt := h.Tester

			sumNode, ok := tt.AccessByRole(ui.RoleButton, "target.go")
			if !ok {
				t.Fatal("missing summary button")
			}
			trailNode, ok := tt.AccessByRole(ui.RoleButton, "Jump")
			if !ok {
				t.Fatal("missing trailing action button")
			}
			stealNode, ok := tt.AccessByRole(ui.RoleButton, "StealB")
			if !ok {
				t.Fatal("missing StealB button")
			}

			blankPt := ui.Point{X: 450, Y: 150}
			tt.MoveTo(blankPt)
			tt.Frame()
			restingPix := bytes.Clone(tt.Image().Pix)

			// Steal from summary button A using button 1 or 2 on StealB, then move to blank and blur focus.
			sumPt := rectCenter(sumNode.Bounds)
			stealPt := rectCenter(stealNode.Bounds)
			tt.Press(sumPt, 0)
			tt.PressButton(stealPt, button, 0)
			tt.Release(stealPt)
			tt.ReleaseButton(stealPt, button)
			tt.MoveTo(blankPt)
			tt.ClickAt(stealPt)
			tt.MoveTo(blankPt)
			tt.Advance(250 * time.Millisecond)

			// Steal from trailing action A using button 1 or 2 on StealB, then move to blank and blur focus.
			trailPt := rectCenter(trailNode.Bounds)
			tt.MoveTo(trailPt)
			tt.Frame()
			tt.Press(trailPt, 0)
			tt.PressButton(stealPt, button, 0)
			tt.Release(stealPt)
			tt.ReleaseButton(stealPt, button)
			tt.MoveTo(blankPt)
			tt.ClickAt(stealPt)
			tt.MoveTo(blankPt)
			tt.Advance(300 * time.Millisecond)

			if sumClicks != 0 || trailClicks != 0 {
				t.Fatalf("steal triggered callbacks: sum=%d trail=%d", sumClicks, trailClicks)
			}

			// Verify ToolCall row pixels (y < 60) returned to resting visuals (no stuck hover/pressed summary or stuck trailing action).
			curImg := tt.Image()
			b := curImg.Bounds()
			rowBytes := b.Dx() * 4 * 56
			if !bytes.Equal(restingPix[:rowBytes], curImg.Pix[:rowBytes]) {
				var diffCount int
				var sampleA, sampleB color.RGBA
				for y := 0; y < 56; y++ {
					for x := 0; x < b.Dx(); x++ {
						off := (y*b.Dx() + x) * 4
						if !bytes.Equal(restingPix[off:off+4], curImg.Pix[off:off+4]) {
							if diffCount == 0 {
								sampleA = color.RGBA{restingPix[off], restingPix[off+1], restingPix[off+2], restingPix[off+3]}
								sampleB = color.RGBA{curImg.Pix[off], curImg.Pix[off+1], curImg.Pix[off+2], curImg.Pix[off+3]}
							}
							diffCount++
						}
					}
				}
				t.Fatalf("button=%d: ToolCall row visual state remained stuck after capture steal (%d differing px, first rest=%v cur=%v)",
					button, diffCount, sampleA, sampleB)
			}

			// Subsequent keyboard activation on summary button still works.
			for range 6 {
				tt.Key(0, ui.KeyTab)
				if tt.Focused("target.go") {
					tt.Key(0, ui.KeyEnter)
					break
				}
			}
			if sumClicks != 1 {
				t.Fatalf("button=%d: summary keyboard activation after capture steal failed: sumClicks=%d", button, sumClicks)
			}
		})
	}
}
