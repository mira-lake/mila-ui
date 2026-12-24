package terrain

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestTerrainSignalsSurviveDynamicSwitch(t *testing.T) {
	ui.TakeTurn(t)
	var s ActivityTerrainState
	days := [7]string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}
	hours := []TerrainHour{{ID: "start", Value: 1}}
	if err := s.Replace(days, hours); err != nil {
		t.Fatal(err)
	}
	s.ensureSignals()
	rev, sel, top := s.revSig, s.selSig, s.topSig
	current := ui.NewSignal(&s)
	var revision uint64
	var selected string
	var topView bool
	tt := ui.NewTester(func() {
		ui.Effect(func() {
			revision, selected, topView = rev.Get(), sel.Get(), top.Get()
		})
		ui.Dynamic(func() { ActivityTerrain(current.Get(), ActivityTerrainOptions{}) })
	}, 800, 600)
	t.Cleanup(tt.Close)
	tt.Frame()
	other := s
	current.Set(&other)
	tt.Frame()
	if other.revSig == rev || other.selSig == sel || other.topSig == top {
		t.Fatal("copied state still shares the original chart's signals")
	}
	s.TopView, s.Selected = true, "start"
	current.Set(&s)
	tt.Frame()
	if !topView || selected != "start" {
		t.Fatalf("remount missed by original subscription: top=%t selected=%q", topView, selected)
	}
	s.SetSelected("")
	s.SetTopView(false)
	hours[0].Value++
	if err := s.Replace(days, hours); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if topView || selected != "" || revision != s.dataRevision {
		t.Fatalf("update missed by original subscription: top=%t selected=%q revision=%d", topView, selected, revision)
	}
	if writes := tt.OwnedWrites(); len(writes) != 0 {
		t.Fatalf("unexpected writes during mount: %v", writes)
	}
}
