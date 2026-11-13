package motion_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
)

func TestSetRowMotionHandlesNilAndReducedModes(t *testing.T) {
	if motion.SetRowMotion(nil, false) {
		t.Fatal("nil ListState reported active motion support")
	}
	var state ui.ListState
	supported := motion.SetRowMotion(&state, false)
	if got := motion.SetRowMotion(&state, true); got != supported {
		t.Fatalf("reduced mode changed SDK capability report: got %v, want %v", got, supported)
	}
	motion.SetTableSurfaces(nil, ui.Color{}, ui.Color{})
	motion.SetTableSurfaces(&state, ui.RGB(250, 250, 250), ui.RGB(240, 240, 240))
	if got := motion.SetTableSelectionColors(&state, ui.RGB(30, 60, 120), ui.RGB(255, 255, 255)); got != supported {
		t.Fatalf("selection color support mismatch: got %v, want %v", got, supported)
	}
}
