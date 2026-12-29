package sessioncanvas_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/sessioncanvas"
)

func TestLaunchCanvasKeepsSessionMountedAndQuiesces(t *testing.T) {
	var state sessioncanvas.LaunchState
	active := ui.NewSignal(false)
	ready := ui.NewSignal(true)
	var session ui.Element
	builds, ends := 0, 0
	var fill s.Color
	tt := panelTester(t, func() {
		ui.Show(ready.Get, func() {
			sessioncanvas.LaunchCanvas(&state, sessioncanvas.LaunchCanvasOptions{Active: active.Get, Composer: func() { ui.Text("Compose") }, SessionView: func() {
				builds++
				fill = theme.TokensOf().Peek().Status.Success.Mark
				session = ui.Box().Style(s.Size(s.Fill), s.Background(fill))
			}, OnTransitionEnd: func() { ends++ }})
		})
	}, 740, 460)
	active.Set(true)
	tt.Frame()
	tt.Advance(80 * time.Millisecond)
	first := session
	tt.Advance(time.Second)
	if got, want := tt.Image().RGBAAt(370, 230), testkit.ColorFromStyle(fill); got != want {
		t.Fatalf("settled session color=%v, want %v", got, want)
	}
	if first != session || !first.Valid() || builds != 1 || ends != 1 {
		t.Fatalf("session remounted or completion repeated %d/%d", builds, ends)
	}
	active.Set(false)
	tt.Frame()
	active.Set(true)
	tt.Frame()
	tt.SetWindowHidden(true)
	tt.Frame()
	if tt.Timers() != 0 {
		t.Fatalf("hidden launch has timers %d", tt.Timers())
	}
	ready.Set(false)
	tt.SetWindowHidden(false)
	tt.Advance(time.Second)
	if ends != 1 || tt.Timers() != 0 || tt.FrameRequested() {
		t.Fatalf("late launch completion or live animation after unmount %d", ends)
	}
}

func TestSessionCanvasLiveCompanionWidth(t *testing.T) {
	var state sessioncanvas.State
	var body ui.Element
	width := ui.NewSignal(float32(1060))
	tt := panelTester(t, func() {
		sessioncanvas.Canvas(&state, sessioncanvas.Options{
			FullBleed: true,
			Body:      func() { body = ui.Box().Style(s.Size(s.Fill)) },
			Companion: sessioncanvas.CompanionOptions{
				Cards:          []sessioncanvas.CompanionCard{{ID: "notes", Title: "Notes", Render: func() { ui.Text("Details") }}},
				AvailableWidth: width.Get,
			},
		})
	}, 1060, 620, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()
	first := body
	w := first.Bounds().W
	if !tt.HasText("Details") || w >= 1060 {
		t.Fatalf("did not reserve the dock %v", w)
	}
	width.Set(620)
	tt.Frame()
	if tt.HasText("Details") || first != body || !first.Valid() || body.Bounds().W != 1060 {
		t.Fatalf("live viewport left a stale reservation or replaced body %v", body.Bounds())
	}
	width.Set(1060)
	tt.Frame()
	if !tt.HasText("Details") || body != first || body.Bounds().W != w {
		t.Fatal("dock did not return to its original placement")
	}
}

func TestCachePolicyDisableLayersAndPointerTakeover(t *testing.T) {
	var state sessioncanvas.CachePolicyState
	mode := ui.NewSignal(sessioncanvas.CachePolicyOff)
	parent, chain := ui.NewSignal(false), ui.NewSignal(false)
	calls := 0
	tt := panelTester(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Disabled(parent).Children(func() {
			sessioncanvas.CachePolicyControl(&state, sessioncanvas.CachePolicyOptions{Mode: mode.Get, OnChange: func(next sessioncanvas.CachePolicyMode) { calls++; mode.Set(next) }}).Disabled(chain)
		})
	}, 400, 250, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()
	trigger, ok := tt.AccessByRole(ui.RoleButton, "Enable auto compact")
	if !ok {
		t.Fatal("missing toggle")
	}
	caret, ok := tt.AccessByRole(ui.RoleMenuButton, "Choose cache policy")
	if !ok {
		t.Fatal("missing caret")
	}
	a, b := trigger.Bounds.Center(), caret.Bounds.Center()
	for i, layer := range []*ui.Signal[bool]{parent, chain} {
		tt.Press(a, 0)
		layer.Set(true)
		tt.Release(a)
		if calls > 0 || state.MenuOpen {
			t.Fatalf("release while disabled, layer=%d calls=%d open=%v", i, calls, state.MenuOpen)
		}
		tt.ClickAt(a)
		tt.ClickAt(b)
		if calls != 0 || state.MenuOpen {
			t.Fatalf("internal state overrode disabled owner, layer=%d calls=%d open=%v", i, calls, state.MenuOpen)
		}
		layer.Set(false)
		tt.Frame()
	}
	for _, button := range []int{1, 2} {
		tt.Press(a, 0)
		tt.PressButton(b, button, 1)
		tt.ReleaseButton(b, 0)
		tt.ReleaseButton(b, button)
		if calls != 0 || state.MenuOpen {
			t.Fatalf("button %d stole a primary action", button)
		}
	}
	tt.ClickAt(a)
	if calls != 1 || mode.Peek() != sessioncanvas.CachePolicyAutoCompact {
		t.Fatal("fresh press was not delivered exactly once")
	}
}
