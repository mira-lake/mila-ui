//go:build !mila_enhanced

package motion_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
)

func TestOfficialCollectionAdapters(t *testing.T) {
	var state ui.ListState
	for _, target := range []*ui.ListState{nil, &state} {
		for _, reduced := range []bool{false, true} {
			if motion.SetRowMotion(target, reduced) {
				t.Fatalf("official SetRowMotion(%p, %t) reported support", target, reduced)
			}
		}
		motion.SetTableSurfaces(target, ui.RGB(250, 250, 250), ui.RGB(240, 240, 240))
		if motion.SetTableSelectionColors(target, ui.RGB(30, 60, 120), ui.RGB(255, 255, 255)) {
			t.Fatalf("official SetTableSelectionColors(%p) reported support", target)
		}
		if motion.SetTableSelectionBorder(target, ui.RGB(255, 255, 255), 1) {
			t.Fatalf("official SetTableSelectionBorder(%p) reported support", target)
		}
	}
}
