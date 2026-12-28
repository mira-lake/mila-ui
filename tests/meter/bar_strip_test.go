package meter_test

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func barTrackSlice(btn ui.Rect, yFracStart, yFracEnd float32) ui.Rect {
	// Vertical bar is centered horizontally (16 DIP wide) and vertically (~38 DIP high).
	cx := btn.X + btn.W/2
	cy := btn.Y + btn.H/2
	trackTop := cy - 19
	trackH := float32(38)
	return ui.Rect{
		X: cx - 5,
		Y: trackTop + trackH*yFracStart,
		W: 10,
		H: trackH * (yFracEnd - yFracStart),
	}
}

func TestBarStripSelectionProjectionAndModes(t *testing.T) {
	mounted := ui.NewSignal(true)
	selected := ui.NewSignal("w4")
	stripDisabled := ui.NewSignal(false)
	scaleSig := ui.NewSignal(0.0)
	customColor := theme.Resolve(theme.AppearanceLight, false).Accent.Teal.Mark
	items := ui.NewSignalFunc([]meter.BarStripItem{
		{ID: "w1", Label: "12/01", ValueText: "20×", Value: 20, Color: customColor, Tooltip: "Week 1"},
		{ID: "w2", Label: "12/08", ValueText: "0×", Value: 0},
		{ID: "w3", Label: "12/15", ValueText: "12×", Value: 12, Projection: 30, Unknown: true},
		{ID: "w4", Label: "Current", ValueText: "20×", Value: 20, Projection: 40, AccessibleLabel: "Current bucket"},
		{ID: "w5", Label: "Locked", ValueText: "10×", Value: 10, Disabled: true},
	}, nil)

	var picks []string
	var primaryInk, wellBg s.Color
	h := testkit.New(t, func() {
		tok := theme.TokensOf().Peek()
		primaryInk, wellBg = tok.Text.Primary, tok.Surface.Well
		ui.Show(mounted, func() {
			ui.Column().Style(s.Width(480), s.Padding(theme.SpaceControl)).Children(func() {
				meter.BarStrip(items, meter.BarStripOptions{
					Label:      prop.Str("Period history"),
					SelectedID: selected.Get,
					Scale:      scaleSig.Get,
					OnSelect: func(id string) {
						picks = append(picks, id)
						selected.Set(id)
					},
				}).Disabled(stripDisabled.Get)
			})
		})
	}, testkit.WithSize(520, 180))

	if _, ok := h.AccessByRole(ui.RoleGroup, "Period history"); !ok {
		t.Fatal("missing accessible group label")
	}
	curBtn := h.MustAccessByRole(ui.RoleButton, "Current bucket")
	if !curBtn.Checked {
		t.Fatal("initial SelectedID tile was not marked checked")
	}
	if !h.HasExactText("—") {
		t.Fatalf("unknown tile did not replace ValueText with em dash: %v", h.Texts())
	}

	// Track-scoped pixel checks: w4 has Value=20 (bottom half observed) and Projection=40 (top half cap).
	if !h.AreaHasColor(barTrackSlice(curBtn.Bounds, 0.60, 0.92), primaryInk, 8) {
		t.Fatal("selected bar track bottom half missing primary observed bar ink")
	}
	topCapSlice := barTrackSlice(curBtn.Bounds, 0.08, 0.40)
	if h.AreaHasColor(topCapSlice, primaryInk, 8) || h.AreaHasColor(topCapSlice, wellBg, 4) {
		t.Fatal("projection cap region did not paint distinct translucent forecast fill")
	}

	// Zero tile track stays empty well across bottom and top.
	w2Btn := h.MustAccessByRole(ui.RoleButton, "12/08 · 0×")
	if !h.AreaHasColor(barTrackSlice(w2Btn.Bounds, 0.15, 0.85), wellBg, 6) ||
		h.AreaHasColor(barTrackSlice(w2Btn.Bounds, 0.55, 0.90), primaryInk, 8) {
		t.Fatal("zero bar track painted unexpected fill instead of empty well")
	}

	// Custom Color tile paints its custom color in the bottom observed band.
	w1Btn := h.MustAccessByRole(ui.RoleButton, "12/01 · 20×")
	if !h.AreaHasColor(barTrackSlice(w1Btn.Bounds, 0.60, 0.92), customColor, 8) {
		t.Fatal("custom item Color did not paint in observed bar track")
	}

	// Increasing explicit Scale shrinks w4's projection cap below the top of the rail, exposing wellBg.
	scaleSig.Set(80)
	h.SettleFrames(3)
	if !h.AreaHasColor(barTrackSlice(curBtn.Bounds, 0.08, 0.35), wellBg, 6) {
		t.Fatal("increasing explicit Scale did not shorten bar track fill")
	}
	scaleSig.Set(0)
	h.SettleFrames(3)

	// Clicking an enabled tile selects it and updates Checked state.
	h.ClickAt(w1Btn.Bounds.Center())
	h.SettleFrames(3)
	if len(picks) != 1 || picks[0] != "w1" || selected.Peek() != "w1" {
		t.Fatalf("clicking w1 yielded picks=%v selected=%q", picks, selected.Peek())
	}
	if !h.MustAccessByRole(ui.RoleButton, "12/01 · 20×").Checked || h.MustAccessByRole(ui.RoleButton, "Current bucket").Checked {
		t.Fatal("checked state did not move to w1")
	}

	// Keyboard Tab + Space activates the next enabled tile.
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeySpace)
	h.SettleFrames(3)
	if len(picks) != 2 || picks[1] != "w2" || selected.Peek() != "w2" {
		t.Fatalf("keyboard activation yielded picks=%v selected=%q", picks, selected.Peek())
	}

	// Clicking an individually disabled tile must not fire OnSelect.
	lockedBtn := h.MustAccessByRole(ui.RoleButton, "Locked · 10×")
	h.ClickAt(lockedBtn.Bounds.Center())
	h.SettleFrames(2)
	if len(picks) != 2 {
		t.Fatalf("disabled tile fired OnSelect: %v", picks)
	}

	// Disabling the strip blocks interaction on enabled tiles too.
	stripDisabled.Set(true)
	h.SettleFrames(3)
	h.ClickAt(h.MustAccessByRole(ui.RoleButton, "Current bucket").Bounds.Center())
	h.SettleFrames(2)
	if len(picks) != 2 {
		t.Fatalf("disabled strip fired OnSelect: %v", picks)
	}
	stripDisabled.Set(false)
	h.SettleFrames(3)

	// Clearing items empties the strip cleanly, and restoring items mounts fresh tiles.
	items.Set(nil)
	h.SettleFrames(3)
	if _, ok := h.AccessByRole(ui.RoleButton, "Current bucket"); ok {
		t.Fatal("empty list left stale tile button mounted")
	}
	items.Set([]meter.BarStripItem{
		{ID: "w1", Label: "12/01", ValueText: "30×", Value: 30},
		{ID: "w2", Label: "12/08", ValueText: "10×", Value: 10},
	})
	h.SettleFrames(3)
	if !h.HasExactText("30×") || !h.HasExactText("10×") {
		t.Fatalf("restoring items failed: %v", h.Texts())
	}

	// Verify dark and pure black OLED modes settle cleanly without idle repaints.
	for _, mode := range []theme.AppearanceMode{theme.AppearanceDark, theme.AppearanceBlack, theme.AppearanceLight} {
		h.SetMode(mode)
		h.SettleFrames(3)
		testkit.AssertZeroIdleRepaints(t, h, 80)
	}

	testkit.AssertCleanUnmount(t, h, mounted)
}

func TestBarStripKeyCollisionInvalidIDsAndPressReleaseGuard(t *testing.T) {
	mounted := ui.NewSignal(true)
	selected := ui.NewSignal("a")
	items := ui.NewSignalFunc([]meter.BarStripItem{
		{ID: "", Label: "Empty", ValueText: "5×", Value: 5},
		{ID: "idx-0", Label: "IdxZero", ValueText: "10×", Value: 10},
		{ID: "a", Label: "FirstA", ValueText: "20×", Value: 20},
		{ID: "a", Label: "DupA", ValueText: "25×", Value: 25},
		{ID: "1-a", Label: "OneDashA", ValueText: "15×", Value: 15},
	}, nil)

	var picks []string
	h := testkit.New(t, func() {
		ui.Show(mounted, func() {
			ui.Column().Style(s.Width(520), s.Padding(theme.SpaceControl)).Children(func() {
				meter.BarStrip(items, meter.BarStripOptions{
					Label:      prop.Str("Collision guard"),
					SelectedID: selected.Get,
					OnSelect:   func(id string) { picks = append(picks, id) },
				})
			})
		})
	}, testkit.WithSize(560, 180))

	// All 5 tiles must exist with zero key overwrite, and empty/duplicate IDs must be disabled & unchecked.
	emptyBtn := h.MustAccessByRole(ui.RoleButton, "Empty · 5×")
	idxBtn := h.MustAccessByRole(ui.RoleButton, "IdxZero · 10×")
	firstA := h.MustAccessByRole(ui.RoleButton, "FirstA · 20×")
	dupA := h.MustAccessByRole(ui.RoleButton, "DupA · 25×")
	oneDashA := h.MustAccessByRole(ui.RoleButton, "OneDashA · 15×")

	if !emptyBtn.Disabled || emptyBtn.Checked {
		t.Fatalf("empty ID tile must be disabled and unchecked: %+v", emptyBtn)
	}
	if !dupA.Disabled || dupA.Checked {
		t.Fatalf("duplicate ID tile must be disabled and unchecked: %+v", dupA)
	}
	if idxBtn.Disabled || !firstA.Checked || oneDashA.Disabled {
		t.Fatalf("valid unique tiles had wrong state: idx=%+v firstA=%+v oneDashA=%+v", idxBtn, firstA, oneDashA)
	}

	// Pointer press on "1-a", then swap items so "1-a" becomes disabled before release -> must NOT fire.
	pt := oneDashA.Bounds.Center()
	h.Press(pt, 0)
	items.Set([]meter.BarStripItem{
		{ID: "a", Label: "FirstA", ValueText: "20×", Value: 20},
		{ID: "1-a", Label: "OneDashA", ValueText: "15×", Value: 15, Disabled: true},
	})
	h.SettleFrames(2)
	h.Release(pt)
	h.SettleFrames(2)
	if len(picks) != 0 {
		t.Fatalf("mid-press disabled target still fired OnSelect: %v", picks)
	}

	// Pointer press on "a", then unmount strip before release -> must NOT fire.
	aPt := h.MustAccessByRole(ui.RoleButton, "FirstA · 20×").Bounds.Center()
	h.Press(aPt, 0)
	mounted.Set(false)
	h.SettleFrames(2)
	h.Release(aPt)
	h.SettleFrames(2)
	if len(picks) != 0 {
		t.Fatalf("unmounted strip fired OnSelect on release: %v", picks)
	}

	// Remount and test Space press -> swap target disabled -> Space release does NOT fire.
	items.Set([]meter.BarStripItem{
		{ID: "a", Label: "FirstA", ValueText: "20×", Value: 20},
		{ID: "b", Label: "SecondB", ValueText: "15×", Value: 15},
	})
	mounted.Set(true)
	h.SettleFrames(3)
	h.Key(0, ui.KeyTab)
	h.KeyPress(0, ui.KeySpace)
	items.Set([]meter.BarStripItem{
		{ID: "a", Label: "FirstA", ValueText: "20×", Value: 20, Disabled: true},
		{ID: "b", Label: "SecondB", ValueText: "15×", Value: 15},
	})
	h.SettleFrames(2)
	h.KeyUp(0, ui.KeySpace)
	h.SettleFrames(2)
	if len(picks) != 0 {
		t.Fatalf("Space mid-press disabled target fired OnSelect: %v", picks)
	}

	testkit.AssertZeroIdleRepaints(t, h, 80)
	testkit.AssertCleanUnmount(t, h, mounted)
}

func TestBarStripNaNItemStableOnSiblingUpdate(t *testing.T) {
	measure := func(firstVal float64) int {
		items := ui.NewSignalFunc([]meter.BarStripItem{
			{ID: "first", Label: "Missing", ValueText: "—", Value: firstVal, Projection: firstVal, Unknown: true},
			{ID: "ok", Label: "Active", ValueText: "10×", Value: 10},
		}, nil)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(300)).Children(func() {
				meter.BarStrip(items, meter.BarStripOptions{Label: prop.Str("History")})
			})
		}, testkit.WithSize(340, 140), testkit.WithReduceMotion(true))
		h.SettleFrames(2)
		before := h.Stats().Bindings
		items.Set([]meter.BarStripItem{
			{ID: "first", Label: "Missing", ValueText: "—", Value: firstVal, Projection: firstVal, Unknown: true},
			{ID: "ok", Label: "Active", ValueText: "20×", Value: 20},
		})
		h.Frame()
		return h.Stats().Bindings - before
	}
	finiteBindings := measure(0)
	nanBindings := measure(math.NaN())
	if nanBindings > finiteBindings {
		t.Fatalf("sibling update woke extra bindings for NaN row: nan=%d finite=%d", nanBindings, finiteBindings)
	}
}

func TestBarStripMissingCopyFallsBackToID(t *testing.T) {
	items := []meter.BarStripItem{
		{ID: "A", Value: 10},
		{ID: "B", Value: 20},
	}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(320), s.Padding(theme.SpaceControl)).Children(func() {
			meter.BarStrip(items, meter.BarStripOptions{
				Label: prop.Str("Buckets"),
			})
		})
	}, testkit.WithSize(360, 140), testkit.WithReduceMotion(true))
	h.SettleFrames(2)

	btnA, okA := h.AccessByRole(ui.RoleButton, "A")
	btnB, okB := h.AccessByRole(ui.RoleButton, "B")
	if !okA || !okB {
		t.Fatalf("expected fallback accessible names A and B, got access=%+v", h.AccessAll())
	}
	if btnA.Name == "—" || btnB.Name == "—" || btnA.Name == btnB.Name {
		t.Fatalf("missing-copy tiles collided on accessible name: A=%q B=%q", btnA.Name, btnB.Name)
	}
}

func BenchmarkBarStripDataUpdate(b *testing.B) {
	mk := func(v float64) []meter.BarStripItem {
		return []meter.BarStripItem{
			{ID: "w1", Label: "11/24", ValueText: "18×", Value: 18},
			{ID: "w2", Label: "12/01", ValueText: "29×", Value: 29},
			{ID: "w3", Label: "12/08", ValueText: "12×", Value: v, Projection: v + 10},
			{ID: "w4", Label: "Now", ValueText: "24×", Value: 24},
		}
	}
	items := ui.NewSignalFunc(mk(12), nil)
	h := testkit.New(b, func() {
		ui.Column().Style(s.Width(400)).Children(func() {
			meter.BarStrip(items, meter.BarStripOptions{
				Label:      prop.Str("History"),
				SelectedID: prop.Str("w4"),
			})
		})
	}, testkit.WithSize(440, 160), testkit.WithReduceMotion(true))
	h.Frame()
	b.ReportAllocs()
	var i int
	for b.Loop() {
		items.Set(mk(float64(10 + i%20)))
		h.Frame()
		i++
	}
}
