package heatmap_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/heatmap"
)

func TestCalendarWeekAxisFollowsArrowKeys(t *testing.T) {
	var st heatmap.ActivityHeatmapState
	if err := st.Replace("2025-01-01", "2025-03-31", nil); err != nil {
		t.Fatal(err)
	}
	h := testkit.New(t, func() {
		heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{})
	}, testkit.WithSize(600, 260), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft, ui.LeftToRight} {
		h.SetDirection(dir)
		h.Frame()
		first, ok := h.AccessByRole(ui.RoleButton, "2025-01-01 · 0")
		next, found := h.AccessByRole(ui.RoleButton, "2025-01-08 · 0")
		if !ok || !found || first.Bounds.Y != next.Bounds.Y || first.Bounds.X+first.Bounds.W > next.Bounds.X {
			t.Fatalf("%v: successive weeks at %v and %v", dir, first.Bounds, next.Bounds)
		}
		h.ClickAt(ui.Point{X: first.Bounds.X + first.Bounds.W/2, Y: first.Bounds.Y + first.Bounds.H/2})
		if st.Selected != "2025-01-01" {
			t.Fatalf("%v: first cell selected %q", dir, st.Selected)
		}
		h.Key(0, ui.KeyRight)
		h.Key(0, ui.KeyEnter)
		if st.Selected != "2025-01-08" {
			t.Fatalf("%v: right arrow selected %q", dir, st.Selected)
		}
		h.Key(0, ui.KeyLeft)
		h.Key(0, ui.KeyEnter)
		if st.Selected != "2025-01-01" {
			t.Fatalf("%v: left arrow selected %q", dir, st.Selected)
		}
	}
}
