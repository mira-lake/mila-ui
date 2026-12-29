package heatmap_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/heatmap"
	"github.com/mira-lake/mila-ui/ui/terrain"
)

func checkLoadingFocus(t *testing.T, h *testkit.Harness) {
	t.Helper()
	for _, a := range h.AccessAll() {
		if a.Focused && a.Disabled {
			h.Key(0, ui.KeyRight)
			h.Key(0, ui.KeyEnter)
			return
		}
	}
	t.Fatal("refresh did not retain a focused, disabled target")
}

func TestLoadingPreservesKeyboardNavigation(t *testing.T) {
	t.Run("Heatmap", func(t *testing.T) {
		var a heatmap.ActivityHeatmapState
		if err := a.Replace("2025-01-05", "2025-01-18", nil); err != nil {
			t.Fatal(err)
		}
		busy := ui.NewSignal(false)
		sent := ""

		h := testkit.New(t, func() {
			ui.Shortcut(0, ui.KeyEnter, func() {
				if !ui.Current().ShortcutRepeated() {
					sent = a.Selected
				}
			})
			ui.Column().Children(func() {
				ui.Button("before")
				heatmap.ActivityHeatmap(&a, heatmap.ActivityHeatmapOptions{
					Loading: busy.Get,
					OnSelect: func(heatmap.HeatmapDay) {
						busy.Set(true)
					},
				})
				ui.Button("after")
			})
		}, testkit.WithSize(520, 320), testkit.WithReduceMotion(true))

		h.Key(0, ui.KeyTab)
		if !h.Focused("before") {
			t.Fatal("expected focus on before")
		}
		h.Key(0, ui.KeyTab)
		h.Key(0, ui.KeyHome)
		h.Key(0, ui.KeyEnter)
		if a.Selected != "2025-01-05" || !busy.Peek() {
			t.Fatalf("initial select failed: selected=%q busy=%t", a.Selected, busy.Peek())
		}

		checkLoadingFocus(t, h)
		busy.Set(false)
		h.Frame()

		h.Key(0, ui.KeyRight)
		h.Key(0, ui.KeyEnter)

		if sent != "" || a.Selected != "2025-01-12" {
			t.Fatalf("focus dropped after Loading cleared: selected=%q sent=%q", a.Selected, sent)
		}
		h.MustFocus("after")
		busy.Set(false)
		h.Frame()
		if !h.Focused("after") {
			t.Fatal("refresh stole focus back from host")
		}
	})

	t.Run("Terrain", func(t *testing.T) {
		var st terrain.ActivityTerrainState
		days := [7]string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}
		hours := []terrain.TerrainHour{
			{ID: "x", Day: 0, Hour: 0, Value: 5},
			{ID: "y", Day: 0, Hour: 1, Value: 8},
		}
		if err := st.Replace(days, hours); err != nil {
			t.Fatal(err)
		}
		busy := ui.NewSignal(false)
		sent := ""

		h := testkit.New(t, func() {
			ui.Shortcut(0, ui.KeyEnter, func() {
				if !ui.Current().ShortcutRepeated() {
					sent = st.Selected
				}
			})
			ui.Column().Children(func() {
				ui.Button("before")
				terrain.ActivityTerrain(&st, terrain.ActivityTerrainOptions{
					Loading: busy.Get,
					OnSelect: func(terrain.TerrainHour) {
						busy.Set(true)
					},
				})
				ui.Button("after")
			})
		}, testkit.WithSize(800, 620), testkit.WithReduceMotion(true))

		h.Key(0, ui.KeyTab)
		if !h.Focused("before") {
			t.Fatal("expected focus on before")
		}
		focusedStage := false
		for range 12 {
			h.Key(0, ui.KeyTab)
			for _, a := range h.AccessAll() {
				if a.Focused && a.Role == ui.RoleGroup {
					focusedStage = true
					break
				}
			}
			if focusedStage {
				break
			}
		}
		if !focusedStage {
			t.Fatal("did not focus terrain stage via Tab")
		}

		h.Key(0, ui.KeyHome)
		h.Key(0, ui.KeyEnter)
		if st.Selected != "x" || !busy.Peek() {
			t.Fatalf("initial terrain select failed: selected=%q busy=%t", st.Selected, busy.Peek())
		}

		checkLoadingFocus(t, h)
		busy.Set(false)
		h.Frame()

		h.Key(0, ui.KeyRight)
		h.Key(0, ui.KeyEnter)

		if sent != "" || st.Selected != "y" {
			t.Fatalf("terrain focus dropped after Loading cleared: selected=%q sent=%q", st.Selected, sent)
		}
		h.MustFocus("after")
		busy.Set(false)
		h.Frame()
		if !h.Focused("after") {
			t.Fatal("refresh stole focus back from host")
		}
	})
}

func TestLoadingRejectsPressUntilRelease(t *testing.T) {
	var st heatmap.ActivityHeatmapState
	mustReplace(t, &st, "2025-01-05", "2025-01-18", nil)
	busy := ui.NewSignal(false)
	calls := 0
	h := testkit.New(t, func() {
		heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{
			Loading:  busy.Get,
			OnSelect: func(heatmap.HeatmapDay) { calls++ },
		})
	}, testkit.WithSize(520, 320), testkit.WithReduceMotion(true))
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyHome)
	for _, a := range h.AccessAll() {
		if !a.Focused {
			continue
		}
		pt := testkit.AccessCenter(a)
		busy.Set(true)
		h.Frame()
		h.Press(pt, 0)
		busy.Set(false)
		h.Frame()
		h.Release(pt)
		if calls != 0 {
			t.Fatal("press during loading selected a day after refresh")
		}
		return
	}
	t.Fatal("missing focused day")
}
