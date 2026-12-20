package messagenav_test

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/messagenav"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestRailAvailableHeight(t *testing.T) {
	var state messagenav.State
	var rail ui.Element
	space := ui.NewSignal[float32](480)
	entries := ui.NewSignalFunc(railTurns(100), nil)
	jumps := 0
	h := testkit.New(t, func() {
		rail = messagenav.Rail(&state, entries, messagenav.Options{
			Height: 360, AvailableHeight: space.Get, ActiveID: prop.Str("99"),
			OnNavigate: func(string) { jumps++ },
		})
	}, testkit.WithSize(640, 500), testkit.WithReduceMotion(true))
	for _, step := range []struct{ available, want float32 }{
		{480, 360}, {302, 300}, {240, 240}, {359, 348}, {121, 120},
	} {
		space.Set(step.available)
		h.SettleFrames(4)
		b := rail.Bounds()
		row := h.MustAccessByRole(ui.RoleButton, "Turn 99")
		if b.H != step.want || row.Offscreen || row.Bounds.Y < b.Y || row.Bounds.Y+row.Bounds.H > b.Y+b.H {
			t.Fatalf("available %v: want %v with the last turn visible, got %v, row %v", step.available, step.want, b, row.Bounds)
		}
	}
	space.Set(4)
	h.SettleFrames(4)
	if rail.Bounds().H != 0 {
		t.Fatal("a partial row remained visible")
	}
	space.Set(120)
	h.SettleFrames(4)
	if row := h.MustAccessByRole(ui.RoleButton, "Turn 99"); row.Offscreen || row.Bounds.Y+row.Bounds.H > 120 {
		t.Fatal("lost reading position when the rail fit again")
	}
	h.Scroll(rail.Bounds().Center(), 0, -600)
	h.SettleFrames(4)
	space.Set(96)
	h.SettleFrames(4)
	if row, ok := h.AccessByRole(ui.RoleButton, "Turn 99"); ok && !row.Offscreen {
		t.Fatal("resizing pulled the independently scrolled rail back to the current turn")
	}
	entries.Set(railTurns(3))
	h.SettleFrames(4)
	if rail.Bounds().H != 36 || jumps != 0 {
		t.Fatalf("short rail height %v, unexpected jumps %d", rail.Bounds().H, jumps)
	}
}

func TestNavigatorPreviewTurnPosition(t *testing.T) {
	var state messagenav.NavigatorState
	total := ui.NewSignal(10000)
	entries := []messagenav.Entry{
		{ID: "a", Label: "Prompt", Round: 1024, Meta: "13:20"},
		{ID: "b", Label: "Chapter", Round: 1024, Kind: messagenav.Chapter},
		{ID: "c", Label: "Next\nOriginal prompt", Detail: "Next\nOriginal prompt", Round: 1025},
		{ID: "d", Label: "Unnumbered", Meta: "13:30"},
	}
	h := testkit.New(t, func() {
		messagenav.Navigator(&state, entries, messagenav.NavigatorOptions{TotalTurns: total.Get})
	}, testkit.WithSize(600, 400), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	hover := func(name string) {
		t.Helper()
		h.MoveTo(h.MustAccessByRole(ui.RoleButton, name).Bounds.Center())
		h.Advance(300 * time.Millisecond)
		h.MustAccessByRole(ui.RoleTooltip, "")
	}
	hover("Prompt")
	if !h.HasText("1,024 / 10,000") || !slices.Contains(h.Texts(), "13:20") {
		t.Fatalf("missing turn position or time: %v", h.Texts())
	}
	hover("Chapter")
	if !h.HasText("1,024 / 10,000") || slices.Contains(h.Texts(), "13:20") {
		t.Fatalf("chapter lost its turn or kept previous metadata: %v", h.Texts())
	}
	total.Set(10001)
	h.Frame()
	if !h.HasText("1,024 / 10,001") {
		t.Fatalf("stale total: %v", h.Texts())
	}
	hover(entries[2].Label)
	if !h.HasText("1,025 / 10,001") || !slices.Contains(h.Texts(), "Next") || !slices.Contains(h.Texts(), "Original prompt") {
		t.Fatalf("preview did not follow the hovered turn: %v", h.Texts())
	}
	hover("Unnumbered")
	if h.HasText("1,025 / 10,001") || !slices.Contains(h.Texts(), "13:30") {
		t.Fatal("unnumbered entry retained the previous position")
	}
	total.Set(-1)
	hover("Prompt")
	if h.HasText("1,024 /") || !slices.Contains(h.Texts(), "13:20") {
		t.Fatal("unknown total replaced the original metadata")
	}
}
