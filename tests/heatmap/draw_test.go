package heatmap_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/heatmap"
)

func TestHeatmapAvailabilityAndCapture(t *testing.T) {
	var st heatmap.ActivityHeatmapState
	const date = "2025-01-05"
	if err := st.Replace("2025-01-01", "2025-01-14", []heatmap.HeatmapDay{{Date: date, Value: 4}}); err != nil {
		t.Fatal(err)
	}
	disabled := ui.NewSignal(true)
	calls := 0
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			ui.Button("Other")
			heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{
				OnSelect: func(heatmap.HeatmapDay) { calls++ },
			}).Disabled(disabled)
		})
	}, testkit.WithReduceMotion(true))
	a, b := h.MustFind("Other").Center(), h.MustAccessByRole(ui.RoleButton, date+" · 4").Bounds.Center()
	h.ClickAt(b)
	if calls != 0 {
		t.Fatal("disabled cell was selected")
	}
	disabled.Set(false)
	h.Frame()
	h.ClickAt(b)
	if calls != 1 || st.Selected != date {
		t.Fatal("first enabled click was lost")
	}
	for _, button := range []int{1, 2} {
		h.Press(a, 0)
		h.PressButton(b, button, 1)
		h.ReleaseButton(b, 0)
		h.ReleaseButton(b, button)
		if calls != 1 {
			t.Fatalf("button %d transferred the cell press", button)
		}
	}
	h.ClickAt(b)
	if calls != 2 {
		t.Fatal("subsequent primary click was blocked")
	}
	disabled.Set(true)
	h.Frame()
	if h.Timers() != 0 {
		t.Fatalf("disabled heatmap retained %d timers", h.Timers())
	}
}
