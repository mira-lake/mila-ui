package machineview_test

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/machineview"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestMachineViewStateNilZeroAndWindowFreeSafety(t *testing.T) {
	var nilState *machineview.State
	if !nilState.Expanded("a", true) || nilState.Expanded("a", false) {
		t.Fatal("nil State.Expanded did not return defaultExpanded")
	}
	nilState.SetExpanded("a", false)
	nilState.ExpandAll(sampleMachines())
	nilState.CollapseAll(sampleMachines())
	nilState.CollapseHealthy(sampleMachines(), nil)
	if nilState.Inspection() != nil {
		t.Fatal("nil State.Inspection must return nil")
	}

	// Zero-value State and RollupMachine/Summarize work safely outside any window.
	var st machineview.State
	if !st.Expanded("node-alpha", true) {
		t.Fatal("zero-value State.Expanded did not return defaultExpanded")
	}
	st.SetExpanded("node-alpha", false)
	if st.Expanded("node-alpha", true) {
		t.Fatal("zero-value State.SetExpanded did not record override")
	}
	if st.Inspection() == nil {
		t.Fatal("zero-value State.Inspection returned nil")
	}
	if res := machineview.RollupMachine(sampleMachines()[0], nil); !res.Aligned {
		t.Fatalf("window-free RollupMachine failed: %+v", res)
	}
	if sum := machineview.Summarize(sampleMachines(), nil); sum.TotalMachines != 2 {
		t.Fatalf("window-free Summarize failed: %+v", sum)
	}
}

func TestMachineViewZeroValueFirstReadTracksBeforeFirstWrite(t *testing.T) {
	var st machineview.State
	machines := sampleMachines()[:1]

	h := testkit.New(t, func() {
		machineview.View(&st, machineview.Options{
			Machines:         machines,
			DefaultCollapsed: true,
			HideHeader:       true,
			HideLegend:       true,
			ReduceMotion:     true,
		})
	}, testkit.WithSize(640, 420))
	h.SetLocale("en")
	h.Frame()

	if h.HasText("Terminal Pool") {
		t.Fatal("machine started expanded despite DefaultCollapsed")
	}
	// First write on a previously untouched zero-value State must wake the view.
	st.SetExpanded("node-alpha", true)
	h.Frame()
	if !h.HasText("Terminal Pool") {
		t.Fatalf("zero-value State first write did not expand view; texts=%v", h.Texts())
	}
}

func TestMachineViewConstantClosuresAndDynamicOverridesZeroStaticEffects(t *testing.T) {
	machines := sampleMachines()
	var state machineview.State

	h := testkit.New(t, func() {
		machineview.View(&state, machineview.Options{
			TitleFunc:            func() string { return "Static Closure Fleet" },
			SubtitleFunc:         func() string { return "Constant subtitle" },
			MachinesFunc:         func() []machineview.Machine { return machines },
			StatusesFunc:         func() []status.BarStatus { return nil },
			StartLabelFunc:       func() string { return "Start" },
			EndLabelFunc:         func() string { return "End" },
			BarStyleFunc:         func() status.BarStyle { return status.BarStyleBlock },
			DefaultCollapsedFunc: func() bool { return false },
			HideHeaderFunc:       func() bool { return false },
			HideLegendFunc:       func() bool { return false },
			FlatFunc:             func() bool { return false },
			StateFunc:            func() *machineview.State { return &state },
			DisabledFunc:         func() bool { return false },
			ReduceMotionFunc:     func() bool { return true },
		})
	}, testkit.WithSize(760, 560))
	h.SetLocale("en")
	h.Frame()

	if !h.HasText("Static Closure Fleet") || !h.HasText("Constant subtitle") || !h.HasText("Start") {
		t.Fatalf("missing constant-closure content; texts=%v", h.Texts())
	}
	// testkit.New AssertClean verifies StaticEffects == 0 automatically on cleanup.
}

func TestMachineViewCallerChainedDisabledSurvivesDynamicDisabledFunc(t *testing.T) {
	machines := sampleMachines()[:1]
	var state machineview.State
	dynDis := ui.NewSignal(true)

	h := testkit.New(t, func() {
		machineview.View(&state, machineview.Options{
			Title:        "Locked Fleet",
			Machines:     machines,
			DisabledFunc: dynDis.Get,
			ReduceMotion: true,
		}).Disabled(true)
	}, testkit.WithSize(640, 420))
	h.SetLocale("en")
	h.Frame()

	// Clearing DisabledFunc must never clear the caller's chained root.Disabled(true).
	dynDis.Set(false)
	h.Frame()

	r := h.MustFind("Collapse Node Alpha")
	h.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	h.Frame()
	if !state.Expanded("node-alpha", true) {
		t.Fatal("clearing DisabledFunc bypassed caller's chained Disabled(true)")
	}
}

func TestMachineViewZeroFrameAncestorDisableAndSecondaryPressCapture(t *testing.T) {
	machines := sampleMachines()
	var state machineview.State
	ancDisabled := ui.NewSignal(false)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(12)).Disabled(ancDisabled).Children(func() {
			machineview.View(&state, machineview.Options{
				Title:        "Guarded Fleet",
				Machines:     machines,
				HideLegend:   true,
				ReduceMotion: true,
			})
		})
	}, testkit.WithSize(640, 480))
	h.SetLocale("en")
	h.Frame()

	alphaBtn := h.MustFind("Collapse Node Alpha")
	betaBtn := h.MustFind("Collapse Node Beta")
	ax, ay := alphaBtn.X+alphaBtn.W/2, alphaBtn.Y+alphaBtn.H/2
	bx, by := betaBtn.X+betaBtn.W/2, betaBtn.Y+betaBtn.H/2

	// 1. Primary press on Alpha -> zero-frame ancestor disable -> release on Alpha must NOT toggle.
	h.PressButton(ui.Point{X: ax, Y: ay}, 0, 1)
	ancDisabled.Set(true)
	h.ReleaseButton(ui.Point{X: ax, Y: ay}, 0)
	h.Frame()
	if !state.Expanded("node-alpha", true) {
		t.Fatal("zero-frame ancestor disable allowed disclosure toggle on release")
	}
	ancDisabled.Set(false)
	h.Frame()

	// 2. Primary press on Alpha -> secondary (1) and middle (2) press on sibling Beta
	// steals SDK capture -> release primary on Beta while non-primary still held,
	// releasing non-primary last, must NOT toggle Alpha or Beta.
	for _, stealBtn := range []int{1, 2} {
		h.PressButton(ui.Point{X: ax, Y: ay}, 0, 1)
		h.PressButton(ui.Point{X: bx, Y: by}, stealBtn, 1)
		h.ReleaseButton(ui.Point{X: bx, Y: by}, 0)
		h.ReleaseButton(ui.Point{X: bx, Y: by}, stealBtn)
		h.Frame()
		if !state.Expanded("node-alpha", true) || !state.Expanded("node-beta", true) {
			t.Fatalf("capture steal (btn=%d) erroneously toggled a sibling disclosure", stealBtn)
		}
	}

	// Normal click after still works.
	h.MustClick("Collapse Node Alpha")
	if state.Expanded("node-alpha", true) {
		t.Fatal("normal click after guard recovery did not toggle Alpha")
	}
}

func TestMachineViewStateFuncSwapIsolation(t *testing.T) {
	machines := sampleMachines()[:1]
	var stateA, stateB machineview.State
	stateSig := ui.NewSignal[*machineview.State](&stateA)

	h := testkit.New(t, func() {
		machineview.View(nil, machineview.Options{
			Title:        "Swappable Fleet",
			Machines:     machines,
			StateFunc:    stateSig.Get,
			HideLegend:   true,
			ReduceMotion: true,
		})
	}, testkit.WithSize(640, 420))
	h.SetLocale("en")
	h.Frame()

	btn := h.MustFind("Collapse Node Alpha")
	p := ui.Point{X: btn.X + btn.W/2, Y: btn.Y + btn.H/2}
	// Press under stateA, swap to stateB mid-press, release -> neither stateA nor stateB mutated.
	h.PressButton(p, 0, 1)
	stateSig.Set(&stateB)
	h.Frame()
	h.ReleaseButton(p, 0)
	h.Frame()
	if !stateA.Expanded("node-alpha", true) || !stateB.Expanded("node-alpha", true) {
		t.Fatal("mid-press StateFunc swap mutated wrong state")
	}

	// Swapping to nil falls back safely to local state, then back to stateA works.
	stateSig.Set(nil)
	h.Frame()
	h.MustClick("Collapse Node Alpha")
	if !stateA.Expanded("node-alpha", true) || !stateB.Expanded("node-alpha", true) {
		t.Fatal("nil StateFunc fallback mutated external state")
	}
	stateSig.Set(&stateA)
	h.Frame()
	if !h.HasText("Terminal Pool") {
		t.Fatal("returning to stateA did not restore expanded view")
	}
}

func TestMachineViewDynamicThemedAndZeroIdleFrames(t *testing.T) {
	machines := sampleMachines()[:1]
	var state machineview.State
	customLight := *ui.LightTheme()
	customDark := *ui.DarkTheme()
	themeSig := ui.NewSignal(&customLight)

	h := testkit.New(t, func() {
		ui.Themed(themeSig).Style(s.Width(s.Fill), s.Padding(12)).Children(func() {
			machineview.View(&state, machineview.Options{
				Title:        "Themed Fleet",
				Machines:     machines,
				HideLegend:   true,
				ReduceMotion: false,
			})
		})
	}, testkit.WithSize(640, 420), testkit.WithMode(theme.AppearanceLight))
	h.SetLocale("en")
	h.SettleFrames(2)

	if h.Animating() || h.FrameRequested() || h.Timers() != 0 {
		t.Fatalf("resting fleet is not idle: animating=%t frameRequested=%t timers=%d",
			h.Animating(), h.FrameRequested(), h.Timers())
	}

	before := bytes.Clone(h.Image().Pix)
	themeSig.Set(&customDark)
	h.SettleFrames(3)
	if bytes.Equal(before, h.Image().Pix) {
		t.Fatal("dynamic ui.Themed(signal) switch did not repaint machineview")
	}

	// Animated collapse settles cleanly to zero idle frames and zero timers.
	h.MustClick("Collapse Node Alpha")
	h.SettleMotion(2 * time.Second)
	if h.Animating() || h.FrameRequested() || h.Timers() != 0 {
		t.Fatalf("collapsed fleet left pending work: animating=%t frameRequested=%t timers=%d",
			h.Animating(), h.FrameRequested(), h.Timers())
	}

	// Window hidden stops disclosure motion with zero timers and no animation loop.
	h.SetWindowHidden(true)
	state.SetExpanded("node-alpha", true)
	h.Frame()
	if h.Animating() || h.Timers() != 0 {
		t.Fatalf("hidden window scheduled motion: animating=%t timers=%d",
			h.Animating(), h.Timers())
	}
	h.Frame()
	if h.Animating() || h.FrameRequested() || h.Timers() != 0 {
		t.Fatalf("hidden window did not stay idle: animating=%t frameRequested=%t timers=%d",
			h.Animating(), h.FrameRequested(), h.Timers())
	}
	h.SetWindowHidden(false)
	h.SettleFrames(2)
	if !h.HasText("Terminal Pool") {
		t.Fatal("unhidden window did not show expanded services")
	}
}

func TestMachineViewSameBatchStateFuncSwapIsolation(t *testing.T) {
	machines := sampleMachines()[:1]
	var stateA, stateB machineview.State
	stateSig := ui.NewSignal[*machineview.State](&stateA)

	h := testkit.New(t, func() {
		machineview.View(nil, machineview.Options{
			Title:        "Batch Swap Fleet",
			Machines:     machines,
			StateFunc:    stateSig.Get,
			HideLegend:   true,
			ReduceMotion: true,
		})
	}, testkit.WithSize(640, 420))
	h.SetLocale("en")
	h.Frame()

	btn := h.MustFind("Collapse Node Alpha")
	p := ui.Point{X: btn.X + btn.W/2, Y: btn.Y + btn.H/2}

	runInBatch := func(fn func()) {
		ui.NewStore(struct{}{}).Update(func(*struct{}) { fn() })
	}

	// Press under stateA, swap to stateB AND release inside the SAME reactive
	// batch (before Watch increments stateGen): neither stateA nor stateB may toggle.
	h.PressButton(p, 0, 1)
	runInBatch(func() {
		stateSig.Set(&stateB)
		h.ReleaseButton(p, 0)
	})
	h.Frame()
	if !stateA.Expanded("node-alpha", true) || !stateB.Expanded("node-alpha", true) {
		t.Fatalf("same-batch A->B release toggled state: A=%t B=%t",
			stateA.Expanded("node-alpha", true), stateB.Expanded("node-alpha", true))
	}

	// Press under stateB, swap to nil AND release inside the SAME reactive batch.
	h.PressButton(p, 0, 1)
	runInBatch(func() {
		stateSig.Set(nil)
		h.ReleaseButton(p, 0)
	})
	h.Frame()
	if !stateB.Expanded("node-alpha", true) {
		t.Fatal("same-Batch B->nil release toggled stateB")
	}
	if !h.HasText("Terminal Pool") {
		t.Fatal("same-Batch B->nil release collapsed nil fallback local state")
	}
}

func TestMachineViewHeaderActionsStateSwapAndCallerButtonGuards(t *testing.T) {
	machines := sampleMachines()[:1]
	var stateA, stateB machineview.State
	stateSig := ui.NewSignal[*machineview.State](&stateA)
	ancDisabled := ui.NewSignal(false)
	disabledSig := ui.NewSignal(false)
	mounts := 0
	var clicks []int

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(12)).Disabled(ancDisabled).Children(func() {
			machineview.View(nil, machineview.Options{
				Title:        "Actions Fleet",
				Machines:     machines,
				StateFunc:    stateSig.Get,
				DisabledFunc: disabledSig.Get,
				HideLegend:   true,
				ReduceMotion: true,
				HeaderActions: func() {
					mounts++
					gen := mounts
					button.Button("Collapse Healthy", button.Options{
						Style: button.Style{
							Variant: button.Quiet,
							Size:    button.Small,
						},
					}).OnClick(func() {
						clicks = append(clicks, gen)
					})
				},
			})
		})
	}, testkit.WithSize(640, 420))
	h.SetLocale("en")
	h.Frame()

	actR := h.MustFind("Collapse Healthy")
	hdrR := h.MustFind("Collapse Node Alpha")
	pAct := ui.Point{X: actR.X + actR.W/2, Y: actR.Y + actR.H/2}
	pHdr := ui.Point{X: hdrR.X + hdrR.W/2, Y: hdrR.Y + hdrR.H/2}

	// 1. Secondary/middle capture steal onto HeaderActions caller button is blocked
	// (buttons 1 & 2, non-primary released last).
	for _, stealBtn := range []int{1, 2} {
		t.Run(fmt.Sprintf("steal/btn=%d", stealBtn), func(t *testing.T) {
			before := len(clicks)
			h.PressButton(pHdr, 0, 1)
			h.PressButton(pAct, stealBtn, 1)
			h.ReleaseButton(pAct, 0)
			h.ReleaseButton(pAct, stealBtn)
			if len(clicks) != before {
				t.Fatalf("capture steal (btn=%d) fired HeaderActions button: %v", stealBtn, clicks)
			}
		})
	}

	// 2. Zero-frame Options.DisabledFunc flip blocks HeaderActions caller button release.
	before := len(clicks)
	h.PressButton(pAct, 0, 1)
	disabledSig.Set(true)
	h.ReleaseButton(pAct, 0)
	disabledSig.Set(false)
	h.SettleFrames(2)
	if len(clicks) != before {
		t.Fatalf("zero-frame DisabledFunc fired HeaderActions button: %v", clicks)
	}

	// 3. External ancestor Disabled(true) blocks clicks once applied.
	ancDisabled.Set(true)
	h.Frame()
	h.ClickAt(pAct)
	ancDisabled.Set(false)
	h.SettleFrames(2)
	if len(clicks) != before {
		t.Fatalf("ancestor Disabled(true) fired HeaderActions button: %v", clicks)
	}

	// 4. Normal click works on stateA, and StateFunc swap remounts HeaderActions cleanly.
	genBeforeClick := mounts
	h.MustClick("Collapse Healthy")
	if len(clicks) != 1 || clicks[0] != genBeforeClick {
		t.Fatalf("expected click from mount %d, got %v", genBeforeClick, clicks)
	}
	prevMounts := mounts
	stateSig.Set(&stateB)
	h.Frame()
	if mounts <= prevMounts {
		t.Fatalf("HeaderActions did not remount on StateFunc swap: mounts=%d prev=%d", mounts, prevMounts)
	}
	h.MustClick("Collapse Healthy")
	if len(clicks) != 2 || clicks[1] != mounts {
		t.Fatalf("HeaderActions click after StateFunc swap used stale mount: clicks=%v mounts=%d", clicks, mounts)
	}
}
