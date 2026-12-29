package terrain_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/terrain"
)

func TestFillHour(t *testing.T) {
	st := &terrain.ActivityTerrainState{Days: [7]string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}}
	hours := []terrain.TerrainHour{{ID: "hour-0"}, {ID: "hour-2", Hour: 2, Value: 2}}
	replaceWeek(t, st, hours)
	var ids []string
	h := testkit.New(t, func() {
		terrain.ActivityTerrain(st, terrain.ActivityTerrainOptions{
			OnSelect: func(v terrain.TerrainHour) { ids = append(ids, v.ID) },
		})
	})
	h.SettleMotion(0)
	focusTerrainStage(t, h.Tester)
	h.Key(0, ui.KeyHome)
	h.Key(0, ui.KeyRight)
	check := func(want string) {
		t.Helper()
		h.SettleMotion(0)
		if got := h.MustAccessByRole(ui.RoleStatus, "").Name; got != want {
			t.Fatalf("readout = %q, want %q", got, want)
		}
	}
	check("Mon 01:00 · —")
	hours = append(hours, terrain.TerrainHour{ID: "hour-1", Hour: 1, Value: 1})
	replaceWeek(t, st, hours)
	check("Mon 01:00 · 1")
	h.Key(0, ui.KeyRight)
	h.Key(0, ui.KeyEnter)
	if len(ids) != 1 || ids[0] != "hour-2" || st.Selected != "hour-2" {
		t.Errorf("selected %q, callbacks %v, want only hour-2", st.Selected, ids)
	}
}
