package treetable_test

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/treetable"
)

func TestDisclosureChevronTouchScroll(t *testing.T) {
	rows := make([]treetable.Row, 20)
	for i := range rows {
		rows[i] = treetable.Row{
			ID:       fmt.Sprintf("r-%02d", i),
			Label:    fmt.Sprintf("Row %02d", i),
			Children: []treetable.Row{{ID: fmt.Sprintf("c-%02d", i), Label: "Child"}},
		}
	}
	st, err := treetable.NewState(rows)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	h := testkit.New(t, func() {
		treetable.TreeTable(st, []ui.TableColumn{
			{ID: "name", Title: "Name", Width: 240},
		}, nil, treetable.Options{}).Style(s.Size(s.Fill, s.Fill))
	}, testkit.WithSize(300, 220), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	row0 := func() ui.AccessInfo { return h.MustAccessByRole(ui.RoleRow, "Row 00") }
	chev0 := func() ui.AccessInfo { return h.MustAccessByRole(ui.RoleDisclosure, "Expand Row 00") }

	// Short swipe starting on the 16x16 chevron must not mis-expand.
	b0 := chev0().Bounds
	short := ui.Point{X: b0.Center().X, Y: b0.Y + b0.H - 2}
	h.FingerDown(short)
	short.Y -= 12
	h.FingerMove(short)
	h.FingerUp(short)
	if st.IsExpanded("r-00") {
		t.Fatal("short swipe on disclosure chevron expanded row")
	}
	for i := 0; i < 180 && h.FingersMoving(); i++ {
		h.Frame()
	}
	h.Scroll(ui.Point{X: 150, Y: 100}, 0, -600)
	h.Frame()

	// Full swipe starting on the 16x16 chevron scrolls and does not expand.
	before := row0()
	p := chev0().Bounds.Center()
	h.FingerDown(p)
	for range 4 {
		h.Advance(16 * time.Millisecond)
		p.Y -= 22
		h.FingerMove(p)
	}
	h.Advance(16 * time.Millisecond)
	p.Y -= 22
	h.FingerUp(p)
	if after, ok := h.AccessByRole(ui.RoleRow, "Row 00"); ok && !after.Offscreen && after.UnclippedBounds.Y >= before.UnclippedBounds.Y-10 {
		t.Fatalf("chevron swipe did not scroll: before=%+v after=%+v", before.UnclippedBounds, after.UnclippedBounds)
	}
	if st.IsExpanded("r-00") {
		t.Fatal("chevron swipe expanded row")
	}

	// Tap a visible disclosure chevron during inertia fling: stops scrolling without expanding.
	findVisibleChevron := func() ui.AccessInfo {
		for _, a := range h.AccessAll() {
			if a.Role == ui.RoleDisclosure && !a.Offscreen && a.Bounds.H > 8 {
				return a
			}
		}
		t.Fatal("no visible chevron during fling")
		return ui.AccessInfo{}
	}
	probe := findVisibleChevron()
	y0 := probe.UnclippedBounds.Y
	h.Advance(48 * time.Millisecond)
	y1 := h.MustAccessByRole(ui.RoleDisclosure, probe.Name).UnclippedBounds.Y
	if y1 >= y0-1 {
		t.Fatalf("fling did not keep scrolling: y0=%v y1=%v", y0, y1)
	}
	vis := findVisibleChevron()
	tap := vis.Bounds.Center()
	h.FingerDown(tap)
	h.FingerUp(tap)
	stoppedY := h.MustAccessByRole(ui.RoleDisclosure, vis.Name).UnclippedBounds.Y
	h.Advance(64 * time.Millisecond)
	afterWaitY := h.MustAccessByRole(ui.RoleDisclosure, vis.Name).UnclippedBounds.Y
	if afterWaitY != stoppedY {
		t.Fatalf("tap during fling did not stop scroll: stopped=%v after=%v", stoppedY, afterWaitY)
	}
	for i := range rows {
		if st.IsExpanded(rows[i].ID) {
			t.Fatalf("tap during fling expanded %s", rows[i].ID)
		}
	}

	// Scroll back to top and verify touch tap, mouse clicks, cancelled clicks, and keyboard nav.
	h.Scroll(ui.Point{X: 150, Y: 100}, 0, -1000)
	h.Frame()
	cp := chev0().Bounds.Center()
	h.FingerDown(cp)
	h.FingerUp(cp)
	if !st.IsExpanded("r-00") {
		t.Fatal("touch tap on chevron did not expand")
	}

	// Right/middle clicks and press-drag-out on chevron must not toggle.
	cp = h.MustAccessByRole(ui.RoleDisclosure, "Collapse Row 00").Bounds.Center()
	for _, btn := range []int{1, 2} {
		h.PressButton(cp, btn, 1)
		h.ReleaseButton(cp, btn)
	}
	h.PressButton(cp, 0, 1)
	h.MoveTo(ui.Point{X: 250, Y: cp.Y})
	h.ReleaseButton(ui.Point{X: 250, Y: cp.Y}, 0)
	if !st.IsExpanded("r-00") {
		t.Fatal("cancelled mouse gestures collapsed row")
	}

	// Rapid mouse clicks toggle collapse -> expand cleanly.
	h.ClickAt(cp)
	if st.IsExpanded("r-00") {
		t.Fatal("first mouse click did not collapse")
	}
	h.ClickAt(chev0().Bounds.Center())
	if !st.IsExpanded("r-00") {
		t.Fatal("second mouse click did not expand")
	}
	// Keyboard navigation still works.
	h.ClickAt(row0().Bounds.Center())
	h.Key(0, ui.KeyRight)
	if !st.IsExpanded("r-00") {
		t.Fatal("Right key did not expand")
	}
	h.Key(0, ui.KeyLeft)
	if st.IsExpanded("r-00") {
		t.Fatal("Left key did not collapse")
	}
}
