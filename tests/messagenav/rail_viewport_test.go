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
	h.SetPreferences(ui.Preferences{Pointer: ui.PointerCoarse, AnyPointer: ui.PointerCoarse})
	h.SettleFrames(4)
	if rail.Bounds().H != 88 {
		t.Fatalf("expected two full coarse ticks, got %v", rail.Bounds())
	}
}

func TestRailWaveFollowsPointerThroughScroll(t *testing.T) {
	var state messagenav.State
	entries := railTurns(10000)
	h := testkit.New(t, func() {
		messagenav.Rail(&state, entries, messagenav.Options{Height: 240})
	}, testkit.WithSize(600, 400))
	row := func(i int) ui.Rect {
		return h.MustAccessByRole(ui.RoleButton, entries[i].Label).Bounds
	}
	// The card can follow the hovered row even when the painted wave is stuck.
	check := func(peak, near, far int) {
		t.Helper()
		h.Advance(400 * time.Millisecond)
		_, _, crest := tickSpan(t, h.Tester, entries[peak].Label, 590)
		_, _, closer := tickSpan(t, h.Tester, entries[near].Label, 590)
		_, _, farther := tickSpan(t, h.Tester, entries[far].Label, 590)
		if !h.HasText(entries[peak].Detail) {
			t.Errorf("missing preview for turn %d", peak)
		}
		if crest <= closer || closer <= farther {
			t.Errorf("expected decreasing tick widths at %d, %d, %d, got %d, %d, %d",
				peak, near, far, crest, closer, farther)
		}
	}

	h.MoveTo(row(3).Center())
	h.Advance(400 * time.Millisecond)
	r := row(6)
	p := r.Center()
	p.Y += r.H / 3
	h.MoveTo(p)
	check(6, 7, 5)
	h.Scroll(p, 0, 9000*r.H)
	check(9006, 9007, 9005)
	p.Y -= 2 * r.H / 3
	h.MoveTo(p)
	check(9006, 9005, 9007)
}

func TestRailClosesClippedPreview(t *testing.T) {
	var state messagenav.State
	var rail ui.Element
	space := ui.NewSignal[float32](120)
	entries := railTurns(100)
	h := testkit.New(t, func() {
		rail = messagenav.Rail(&state, entries, messagenav.Options{AvailableHeight: space.Get})
	}, testkit.WithSize(600, 400), testkit.WithReduceMotion(true))
	if err := h.Click("Turn 1"); err != nil {
		t.Fatal(err)
	}
	h.Key(0, ui.KeyUp)
	h.SettleFrames(3)
	h.Scroll(rail.Bounds().Center(), 0, 4)
	h.SettleFrames(3)
	top := h.MustAccessByRole(ui.RoleButton, "Turn 1").Bounds.Y - rail.Bounds().Y - 12
	if top != -4 || !h.HasText("Detail 0") {
		t.Fatalf("expected a partially clipped preview: top %v, texts %v", top, h.Texts())
	}
	space.Set(4)
	h.Frame()
	if _, open := h.AccessByRole(ui.RoleTooltip, ""); rail.Bounds().H != 0 || open {
		t.Fatalf("collapsed rail kept its preview: %v, texts %v", rail.Bounds(), h.Texts())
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
		{ID: "e", Label: "Reverted", Meta: "13:40", Round: 1026, Reverted: true},
	}
	prefs := ui.NewSignal(messagenav.NavigatorPrefs{IncludeReverted: true})
	h := testkit.New(t, func() {
		messagenav.Navigator(&state, entries, messagenav.NavigatorOptions{TotalTurns: total.Get, Prefs: prefs})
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
	hover("Reverted")
	if h.HasText("1,026 /") || !slices.Contains(h.Texts(), "13:40") {
		t.Fatal("reverted entry counted toward the current conversation")
	}
	total.Set(1000)
	hover("Prompt")
	if h.HasText("1,024 /") || !slices.Contains(h.Texts(), "13:20") {
		t.Fatal("out-of-range preview showed a turn position")
	}
	total.Set(-1)
	h.Frame()
	if h.HasText("1,024 /") || !slices.Contains(h.Texts(), "13:20") {
		t.Fatal("unknown total replaced the original metadata")
	}
}
