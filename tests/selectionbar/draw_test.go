package selectionbar_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/selectionbar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSelectionToolbarDestructiveHover(t *testing.T) {
	for _, tc := range []struct {
		name     string
		mode     theme.AppearanceMode
		contrast bool
	}{
		{"light", theme.AppearanceLight, false},
		{"dark", theme.AppearanceDark, false},
		{"black", theme.AppearanceBlack, false},
		{"black-high-contrast", theme.AppearanceBlack, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := ui.NewSignal("ready")
			calls := 0
			h := testkit.New(t, func() {
				selectionbar.Bar(ui.NewSignal(1), func() []selectionbar.Action {
					st := state.Get()
					a := selectionbar.Action{
						ID: "delete", Label: "Delete", Destructive: true,
						Disabled: st == "disabled", Busy: st == "busy",
					}
					if st != "no handler" {
						a.OnClick = func() { calls++ }
					}
					return []selectionbar.Action{a}
				}, selectionbar.Options{})
			}, testkit.WithSize(320, 96), testkit.WithMode(tc.mode), testkit.WithHighContrast(tc.contrast), testkit.WithReduceMotion(true))
			h.SettleMotion(0)
			edge := h.MustFind("Delete")
			center := edge.Center()
			edge.H = theme.BorderWidthBase
			ink := h.Tokens().Peek().Action.DangerText
			check := func(phase string, want bool) {
				t.Helper()
				if h.AreaHasColor(edge, ink, 1) != want {
					t.Fatalf("%q %s: expected edge emphasis %v", state.Peek(), phase, want)
				}
			}
			exercise := func(next string, wantCalls int) {
				t.Helper()
				state.Set(next)
				h.Frame()
				ready := next == "ready"
				if !ready {
					check("while hovered", false)
				}
				h.MoveTo(ui.Point{})
				check("rest", false)
				h.MoveTo(center)
				check("hover", ready)
				h.Press(center, 0)
				check("press", ready)
				h.Release(center)
				check("release", ready)
				if calls != wantCalls {
					t.Fatalf("%s action: got %d calls, want %d", next, calls, wantCalls)
				}
			}
			exercise("ready", 1)
			for i, unavailable := range []string{"disabled", "busy", "no handler"} {
				exercise(unavailable, i+1)
				exercise("ready", i+2)
			}
		})
	}
}

func TestBarAvailabilityAndCapture(t *testing.T) {
	count := ui.NewSignal(2)
	disabled := ui.NewSignal(true)
	var actions, clears int
	h := testkit.New(t, func() {
		selectionbar.Bar(count, []selectionbar.Action{{Label: "Archive", OnClick: func() { actions++ }}}, selectionbar.Options{
			OnClear: func() { clears++ },
		}).Disabled(disabled)
	}, testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleMotion(0)
	a, b := h.MustFind("Archive").Center(), h.MustFind("Clear selection").Center()
	h.ClickAt(a)
	if actions != 0 {
		t.Fatal("disabled action fired")
	}
	disabled.Set(false)
	h.Frame()
	h.ClickAt(a)
	if actions != 1 {
		t.Fatal("first enabled click was lost")
	}
	for _, button := range []int{1, 2} {
		h.Press(a, 0)
		h.PressButton(b, button, 1)
		h.ReleaseButton(b, 0)
		h.ReleaseButton(b, button)
		if actions != 1 || clears != 0 {
			t.Fatalf("button %d transferred an action press", button)
		}
	}
	h.MustFocus("Clear selection")
	h.Key(0, ui.KeyEnter)
	if clears != 1 {
		t.Fatal("subsequent keyboard activation was blocked")
	}
	count.Set(0)
	disabled.Set(true)
	h.Frame()
	if h.Timers() != 0 {
		t.Fatalf("disabled bar retained %d timers", h.Timers())
	}
	h.SettleMotion(0)
	h.Frame()
	if h.FrameRequested() {
		t.Fatal("settled bar requested another frame")
	}
}
