package machineview_test

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/statusbar"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/machineview"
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
		machineview.View(&st, machines, machineview.Options{
			DefaultCollapsed: true,
			HideHeader:       true,
			HideLegend:       true,
		})
	}, testkit.WithSize(640, 420), testkit.WithReduceMotion(true))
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

func TestMachineViewConstantClosuresZeroStaticEffects(t *testing.T) {
	machines := sampleMachines()
	var state machineview.State

	h := testkit.New(t, func() {
		machineview.View(&state, func() []machineview.Machine { return machines }, machineview.Options{
			Title:      func() string { return "Static Closure Fleet" },
			Subtitle:   func() string { return "Constant subtitle" },
			Statuses:   func() []statusbar.Status { return nil },
			StartLabel: func() string { return "Start" },
			EndLabel:   func() string { return "End" },
			BarStyle:   statusbar.StyleBlock,
		})
	}, testkit.WithSize(760, 560), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	if !h.HasText("Static Closure Fleet") || !h.HasText("Constant subtitle") || !h.HasText("Start") {
		t.Fatalf("missing constant-closure content; texts=%v", h.Texts())
	}
	// testkit.New AssertClean verifies StaticEffects == 0 automatically on cleanup.
}

func TestMachineViewZeroFrameAncestorDisableAndSecondaryPressCapture(t *testing.T) {
	machines := sampleMachines()
	var state machineview.State
	ancDisabled := ui.NewSignal(false)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(12)).Disabled(ancDisabled).Children(func() {
			machineview.View(&state, machines, machineview.Options{
				Title:      prop.Str("Guarded Fleet"),
				HideLegend: true,
			})
		})
	}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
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

func TestMachineViewDynamicThemedAndZeroIdleFrames(t *testing.T) {
	machines := sampleMachines()[:1]
	var state machineview.State
	customLight := *ui.LightTheme()
	customDark := *ui.DarkTheme()
	themeSig := ui.NewSignal(&customLight)

	h := testkit.New(t, func() {
		ui.Themed(themeSig).Style(s.Width(s.Fill), s.Padding(12)).Children(func() {
			machineview.View(&state, machines, machineview.Options{
				Title:      prop.Str("Themed Fleet"),
				HideLegend: true,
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

func TestMachineViewHeaderActionsInheritDisabled(t *testing.T) {
	machines := sampleMachines()[:1]
	var state machineview.State
	ancDisabled := ui.NewSignal(false)
	clicks := 0

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(12)).Disabled(ancDisabled).Children(func() {
			machineview.View(&state, machines, machineview.Options{
				Title:      prop.Str("Actions Fleet"),
				HideLegend: true,
				HeaderActions: func() {
					button.Button("Collapse Healthy", button.Options{
						Style: button.Style{
							Variant: button.Quiet,
							Size:    button.Small,
						},
					}).OnClick(func() {
						clicks++
					})
				},
			})
		})
	}, testkit.WithSize(640, 420), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	actR := h.MustFind("Collapse Healthy")
	pAct := ui.Point{X: actR.X + actR.W/2, Y: actR.Y + actR.H/2}

	ancDisabled.Set(true)
	h.Frame()
	h.ClickAt(pAct)
	ancDisabled.Set(false)
	h.SettleFrames(2)
	if clicks != 0 {
		t.Fatalf("ancestor Disabled(true) fired HeaderActions button: %d", clicks)
	}

	h.MustClick("Collapse Healthy")
	if clicks != 1 {
		t.Fatalf("expected enabled HeaderActions click, got %d", clicks)
	}
}

func TestMachineViewDisabledContract(t *testing.T) {
	var state *machineview.State
	machines := ui.NewSignalFunc(sampleMachines()[:1], nil)
	toggles := 0
	testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
		Build: func() ui.Element {
			state = &machineview.State{}
			return machineview.View(state, machines, machineview.Options{
				Title:            prop.Str("Contract Fleet"),
				DefaultCollapsed: true,
				HideLegend:       true,
			})
		},
		ChurnInternal: func(h *testkit.Harness) {
			next := sampleMachines()[:1]
			next[0].Detail = "region-b"
			machines.Set(next)
			h.Frame()
			machines.Set(sampleMachines()[:1])
			h.Frame()
		},
		Trigger: func(h *testkit.Harness) {
			before := state.Expanded("node-alpha", false)
			for _, node := range h.AccessAll() {
				if node.Role == ui.RoleDisclosure {
					h.ClickAt(node.Bounds.Center())
					break
				}
			}
			h.Frame()
			if state.Expanded("node-alpha", false) != before {
				toggles++
			}
		},
		Fires: func() int { return toggles },
	})
}
