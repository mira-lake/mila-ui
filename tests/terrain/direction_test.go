package terrain_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/terrain"
)

func TestTerrainTicksAncestorDirection(t *testing.T) {
	mountView := func(prefix string) (*testkit.Harness, ui.Element) {
		days := [7]string{"1!", "2!", "3!", "4!", "5!", "6!", "7!"}
		for i := range days {
			days[i] = prefix + days[i]
		}
		st := terrainStateWithDays(t, days)
		var parent ui.Element
		h := testkit.New(t, func() {
			parent = ui.Column().Style(s.Size(s.Fill))
			parent.Children(func() { terrain.ActivityTerrain(st, terrain.ActivityTerrainOptions{Height: 280}) })
		}, testkit.WithSize(640, 420), testkit.WithReduceMotion(true))
		h.SettleFrames(3)
		return h, parent
	}
	h, parent := mountView("")
	// A strong direction mark fixes the reference label's punctuation order.
	for _, dir := range []ui.Direction{ui.RightToLeft, ui.LeftToRight} {
		mark := "\u200e"
		if dir == ui.RightToLeft {
			mark = "\u200f"
		}
		ref, other := mountView(mark)
		parent.Direction(dir)
		other.Direction(dir)
		h.SettleFrames(3)
		ref.SettleFrames(3)
		if n := testkit.DiffPixels(h.Image(), ref.Image()); n != 0 {
			t.Fatalf("%v neutral ticks differ from explicitly directed labels by %d pixels", dir, n)
		}
	}
}
