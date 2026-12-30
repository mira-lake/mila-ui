package commandpalette_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/commandpalette"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestPaletteResultTouchScroll(t *testing.T) {
	state := commandpalette.NewState()
	state.Open.Set(true)
	var chosen []string
	items := []commandpalette.Item{
		{
			ID:     "alpha",
			Label:  "Alpha",
			Detail: strings.Repeat("Long wrapping detail explaining this command thoroughly. ", 9),
		},
	}
	for i := range 4 {
		items = append(items, commandpalette.Item{
			ID:    fmt.Sprintf("item-%d", i),
			Label: fmt.Sprintf("Item %d", i),
		})
	}

	h := testkit.New(t, func() {
		commandpalette.Palette(state, items, commandpalette.Options{
			Title:     prop.Str("Commands"),
			Width:     220,
			MaxHeight: 280,
			OnChoose:  func(id string) { chosen = append(chosen, id) },
		})
	}, testkit.WithSize(260, 360), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	row := func() ui.AccessInfo { return h.MustAccessByRole(ui.RoleListItem, "Alpha") }
	before := row()
	if before.UnclippedBounds.H <= before.UnclippedBounds.W {
		t.Fatalf("need a tall row, got bounds=%+v unclipped=%+v", before.Bounds, before.UnclippedBounds)
	}
	p := before.Bounds.Center()
	h.FingerDown(p)
	for range 4 {
		p.Y -= 13
		h.FingerMove(p)
	}
	h.FingerUp(p)
	if after, ok := h.AccessByRole(ui.RoleListItem, "Alpha"); !ok || after.UnclippedBounds.Y >= before.UnclippedBounds.Y-10 {
		t.Fatalf("swipe did not scroll: before=%+v after=%+v chosen=%v", before.UnclippedBounds, after.UnclippedBounds, chosen)
	}
	if len(chosen) != 0 || !state.Open.Peek() || !h.Focused("Commands") {
		t.Fatalf("swipe activated or lost focus: chosen=%v open=%v focused=%v", chosen, state.Open.Peek(), h.Focused("Commands"))
	}
	for i := 0; i < 180 && h.FingersMoving(); i++ {
		h.Frame()
	}

	// Tap selects once after settling.
	tapAt := row().Bounds.Center()
	h.FingerDown(tapAt)
	h.FingerUp(tapAt)
	if !slices.Equal(chosen, []string{"alpha"}) || state.Open.Peek() {
		t.Fatalf("tap failed: chosen=%v open=%v", chosen, state.Open.Peek())
	}

	// Reopen and verify normal mouse click, keyboard typing, held arrow navigation, and Enter.
	state.Open.Set(true)
	h.Frame()
	if !h.Focused("Commands") {
		t.Fatal("reopened palette did not focus editor")
	}
	// Right/middle clicks and press-drag-out must not choose or lose editor focus.
	pt := row().Bounds.Center()
	for _, btn := range []int{1, 2} {
		h.PressButton(pt, btn, 1)
		h.ReleaseButton(pt, btn)
	}
	h.PressButton(pt, 0, 1)
	h.MoveTo(ui.Point{X: 2, Y: 2})
	h.ReleaseButton(ui.Point{X: 2, Y: 2}, 0)
	if len(chosen) != 1 || !state.Open.Peek() || !h.Focused("Commands") {
		t.Fatalf("cancelled mouse gestures acted: chosen=%v open=%v focused=%v", chosen, state.Open.Peek(), h.Focused("Commands"))
	}
	// Rapid typing filters and held ArrowDown navigates cleanly before Enter confirms.
	h.Type("Item")
	h.KeyPress(0, ui.KeyDown)
	h.KeyRepeat(0, ui.KeyDown)
	h.KeyRelease(0, ui.KeyDown)
	h.Key(0, ui.KeyEnter)
	if !slices.Equal(chosen, []string{"alpha", "item-2"}) || state.Open.Peek() {
		t.Fatalf("keyboard filter/nav/enter failed: chosen=%v open=%v", chosen, state.Open.Peek())
	}

	// Normal single mouse click still selects once.
	state.Query.Set("")
	state.Open.Set(true)
	h.Frame()
	h.ClickAt(row().Bounds.Center())
	if !slices.Equal(chosen, []string{"alpha", "item-2", "alpha"}) || state.Open.Peek() {
		t.Fatalf("mouse click failed: chosen=%v open=%v", chosen, state.Open.Peek())
	}
}

func TestPaletteTouchFlingAndLongPressHighlight(t *testing.T) {
	items := make([]commandpalette.Item, 24)
	for i := range items {
		items[i] = commandpalette.Item{
			ID:    fmt.Sprintf("item-%02d", i),
			Label: fmt.Sprintf("Command %02d", i),
		}
	}
	state := commandpalette.NewState()
	state.Open.Set(true)
	var chosen []string

	h := testkit.New(t, func() {
		commandpalette.Palette(state, items, commandpalette.Options{
			Title:     prop.Str("Commands"),
			Width:     300,
			MaxHeight: 260,
			OnChoose:  func(id string) { chosen = append(chosen, id) },
		})
	}, testkit.WithSize(360, 360), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	// Pick a non-selected row near the middle of the viewport so crossing touch
	// slop keeps it fully visible for an unconditional color comparison.
	target := h.MustAccessByRole(ui.RoleListItem, "Command 02")
	if target.Offscreen || target.Bounds != target.UnclippedBounds {
		t.Fatalf("target row not fully visible: offscreen=%v bounds=%+v unclipped=%+v", target.Offscreen, target.Bounds, target.UnclippedBounds)
	}
	b0 := target.Bounds
	sample := func(r ui.Rect) (int, int) { return int(r.X + r.W - 6), int(r.Y + r.H/2) }
	sx, sy := sample(b0)
	rest := h.Image().RGBAAt(sx, sy)

	p := b0.Center()
	h.FingerDown(p)
	h.Advance(150 * time.Millisecond)
	h.Frame()
	pressed := h.Image().RGBAAt(sx, sy)
	if pressed == rest {
		t.Fatalf("long touch press did not show pressed background: %v", pressed)
	}

	// Cross MyGo's touch slop and scroll a few DIP so the row has moved while staying fully visible.
	for range 2 {
		h.Advance(16 * time.Millisecond)
		p.Y -= 12
		h.FingerMove(p)
	}
	cur, ok := h.AccessByRole(ui.RoleListItem, target.Name)
	if !ok || cur.Offscreen || cur.Bounds != cur.UnclippedBounds {
		t.Fatalf("target row must stay fully visible after crossing slop: ok=%v offscreen=%v bounds=%+v unclipped=%+v", ok, cur.Offscreen, cur.Bounds, cur.UnclippedBounds)
	}
	if cur.UnclippedBounds.Y >= b0.Y {
		t.Fatalf("swipe past slop did not start scrolling: before=%+v after=%+v", b0, cur.UnclippedBounds)
	}
	mx, my := sample(cur.Bounds)
	if got := h.Image().RGBAAt(mx, my); got != rest {
		t.Fatalf("pressed background did not clear on swipe: got=%v want=%v (pressed=%v)", got, rest, pressed)
	}

	// Continue the swipe to launch fling momentum and lift.
	for range 4 {
		h.Advance(16 * time.Millisecond)
		p.Y -= 22
		h.FingerMove(p)
	}
	h.Advance(16 * time.Millisecond)
	p.Y -= 22
	h.FingerUp(p)
	if len(chosen) != 0 || !state.Open.Peek() {
		t.Fatalf("hold-then-swipe activated: chosen=%v open=%v", chosen, state.Open.Peek())
	}

	// Verify fling momentum is active and a tap stops scrolling without selecting.
	findVisible := func() ui.AccessInfo {
		for _, a := range h.AccessAll() {
			if a.Role == ui.RoleListItem && !a.Offscreen && a.Bounds.H > 12 {
				return a
			}
		}
		t.Fatal("no visible command during fling")
		return ui.AccessInfo{}
	}
	probe := findVisible()
	y0 := probe.UnclippedBounds.Y
	h.Advance(48 * time.Millisecond)
	y1 := h.MustAccessByRole(ui.RoleListItem, probe.Name).UnclippedBounds.Y
	if y1 >= y0-1 {
		t.Fatalf("fling did not keep moving: y0=%v y1=%v", y0, y1)
	}
	vis := findVisible()
	tap := vis.Bounds.Center()
	h.FingerDown(tap)
	h.FingerUp(tap)
	stoppedY := h.MustAccessByRole(ui.RoleListItem, vis.Name).UnclippedBounds.Y
	h.Advance(64 * time.Millisecond)
	afterWaitY := h.MustAccessByRole(ui.RoleListItem, vis.Name).UnclippedBounds.Y
	if afterWaitY != stoppedY {
		t.Fatalf("tap during fling did not stop scroll: stopped=%v after=%v", stoppedY, afterWaitY)
	}
	if len(chosen) != 0 || !state.Open.Peek() {
		t.Fatalf("tap during fling chose %v", chosen)
	}
}
