package messagenav_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/messagenav"
)

func TestCollapsedRailPreservesExistingFocus(t *testing.T) {
	height := ui.NewSignal(float32(100))
	var state messagenav.State
	var jumps []string
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			ui.Button("Before")
			messagenav.Rail(&state, railTurns(3), messagenav.Options{
				AvailableHeight: height.Get,
				OnNavigate:      func(id string) { jumps = append(jumps, id) },
			})
			ui.Button("After")
		})
	}, testkit.WithSize(400, 280), testkit.WithReduceMotion(true))
	h.MustClick("Turn 0")
	height.Set(1)
	h.Frame()
	h.Key(0, ui.KeyDown)
	height.Set(100)
	h.Frame()
	h.Key(0, ui.KeyDown)
	if len(jumps) != 2 || jumps[1] != "1" {
		t.Errorf("navigation across collapse = %v", jumps)
	}
	height.Set(1)
	h.Frame()
	h.Key(0, ui.KeyTab)
	if !h.Focused("After") {
		t.Error("Tab did not continue past the rail")
	}
}
