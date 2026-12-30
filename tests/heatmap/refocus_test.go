package heatmap_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/heatmap"
)

func TestHeatmapReadoutReturnsOnRefocus(t *testing.T) {
	var st heatmap.ActivityHeatmapState
	mustReplace(t, &st, "2025-01-05", "2025-01-18", nil)
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			ui.Button("before")
			heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{})
			ui.Button("after")
		})
	}, testkit.WithSize(520, 320), testkit.WithReduceMotion(true))

	h.Key(0, ui.KeyTab)
	if !h.Focused("before") {
		t.Fatal("expected focus on before")
	}
	h.Key(0, ui.KeyTab)
	const name = "2025-01-05 · 0"
	if !h.Focused(name) {
		t.Fatal("expected first day to have focus")
	}
	if _, ok := h.AccessByRole(ui.RoleTooltip, name); !ok {
		t.Fatalf("expected initial tooltip for %q", name)
	}

	h.Key(0, ui.KeyEscape)
	if _, ok := h.AccessByRole(ui.RoleTooltip, name); ok {
		t.Fatal("Escape left readout open")
	}
	h.Key(0, ui.KeyTab)
	h.Key(ui.Shift, ui.KeyTab)

	if !h.Focused(name) {
		t.Fatalf("expected focus returned to %q", name)
	}
	if _, ok := h.AccessByRole(ui.RoleTooltip, name); !ok {
		t.Fatalf("keyboard readout tooltip did not reappear on reentry for %q", name)
	}
}
