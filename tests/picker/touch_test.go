package picker_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestTreeMultiSelectTouchScroll(t *testing.T) {
	var state picker.TreeSelectState
	sel := ui.NewSignalFunc([]string{"0", "1", "2"}, slices.Equal)
	changes := 0

	longDesc := strings.Repeat("Long wrapping description explaining this parent branch in detail. ", 5)
	nodes := []picker.TreeSelectNode{
		{
			ID:          "parent",
			Label:       "Parent",
			Description: longDesc,
			Children: []picker.TreeSelectNode{
				{ID: "0", Label: "Leaf 0", Selectable: true},
				{ID: "1", Label: "Leaf 1", Selectable: true},
				{ID: "2", Label: "Leaf 2", Selectable: true},
			},
		},
		{ID: "after-0", Label: "After 0", Selectable: true},
		{ID: "after-1", Label: "After 1", Selectable: true},
		{ID: "after-2", Label: "After 2", Selectable: true},
	}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(8)).Children(func() {
			picker.TreeMultiSelect(sel, &state, nodes, picker.TreeMultiSelectOptions{
				TreeSelectOptions: picker.TreeSelectOptions{
					Label:    prop.Str("Items"),
					OnChange: func() { changes++ },
				},
				Cascade: true,
			})
		})
	}, testkit.WithSize(232, 360), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	trig := h.MustAccessByRole(ui.RolePopUpButton, "Items")
	h.ClickRect(trig.Bounds)
	h.Frame()

	tap := swipeOption(t, h, ui.RoleTreeItem, "Parent")
	for i, want := range [][]string{{"0", "1", "2"}, {}, {"0", "1", "2"}} {
		if i > 0 {
			tap()
		}
		if changes != i || !slices.Equal(sel.Peek(), want) {
			t.Fatalf("after swipe and %d taps: selected=%v changes=%d", i, sel.Peek(), changes)
		}
	}
}

func TestSearchSelectTouchScroll(t *testing.T) {
	choices := []picker.SearchOption{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}, {ID: "c", Label: "Gamma"}, {ID: "d", Label: "Delta"}}
	var selected []string
	h := testkit.New(t, func() {
		picker.SearchSelect(ui.NewSignal(""), "", choices, picker.SearchOptions{
			Label: prop.Str("Search"),
			Detail: func() map[string]string {
				return map[string]string{"a": strings.Repeat("Long wrapping description for this choice. ", 9)}
			},
			OnSelect: func(id string) { selected = append(selected, id) },
		})
	}, testkit.WithSize(232, 360), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	pickerClickRole(t, h.Tester, ui.RoleComboBox, "Search")
	h.Frame()
	tap := swipeOption(t, h, ui.RoleListItem, "Alpha")
	if len(selected) != 0 {
		t.Fatalf("swipe selected %v", selected)
	}
	tap()
	if !slices.Equal(selected, []string{"a"}) {
		t.Fatalf("selected %v", selected)
	}
}

func swipeOption(t *testing.T, h *testkit.Harness, role ui.AccessRole, label string) func() {
	t.Helper()
	row := func() ui.AccessInfo { return h.MustAccessByRole(role, label) }
	before := row()
	if before.Bounds.H <= before.Bounds.W {
		t.Fatalf("need a tall row, got %+v", before.Bounds)
	}
	p := before.Bounds.Center()
	h.FingerDown(p)
	for range 4 {
		p.Y -= 13
		h.FingerMove(p)
	}
	h.FingerUp(p)
	// A wrapped row can fill the viewport throughout the pan.
	if after, ok := h.AccessByRole(role, label); !ok || after.UnclippedBounds.Y >= before.UnclippedBounds.Y-10 {
		t.Fatalf("swipe: before=%+v after=%+v", before.UnclippedBounds, after.UnclippedBounds)
	}
	for i := 0; i < 180 && h.FingersMoving(); i++ {
		h.Frame()
	}
	return func() {
		p := row().Bounds.Center()
		h.FingerDown(p)
		h.FingerUp(p)
	}
}

func TestTreeArrowTouchScroll(t *testing.T) {
	for _, multi := range []bool{false, true} {
		name := "single"
		if multi {
			name = "multi"
		}
		t.Run(name, func(t *testing.T) {
			var state picker.TreeSelectState
			single := ui.NewSignal("")
			multiSel := ui.NewSignalFunc([]string(nil), slices.Equal)
			changes := 0

			nodes := []picker.TreeSelectNode{
				{
					ID:         "parent",
					Label:      "Parent",
					Selectable: true,
					Children: []picker.TreeSelectNode{
						{ID: "child-0", Label: "Child 0", Selectable: true},
					},
				},
			}
			for i := range 12 {
				nodes = append(nodes, picker.TreeSelectNode{
					ID:         strings.Repeat("x", i+1),
					Label:      "Item " + string(rune('A'+i)),
					Selectable: true,
				})
			}

			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(8)).Children(func() {
					if multi {
						picker.TreeMultiSelect(multiSel, &state, nodes, picker.TreeMultiSelectOptions{
							TreeSelectOptions: picker.TreeSelectOptions{
								Label:    prop.Str("Items"),
								OnChange: func() { changes++ },
							},
						})
					} else {
						picker.TreeSelect(single, &state, nodes, picker.TreeSelectOptions{
							Label:    prop.Str("Items"),
							OnChange: func() { changes++ },
						})
					}
				})
			}, testkit.WithSize(260, 320), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			trig := h.MustAccessByRole(ui.RolePopUpButton, "Items")
			h.ClickRect(trig.Bounds)
			h.Frame()

			row := func() ui.AccessInfo { return h.MustAccessByRole(ui.RoleTreeItem, "Parent") }
			before := row()
			// Disclosure arrow sits at PaddingStart(12) with 20x20 bounds.
			arrowPt := func() ui.Point {
				b := row().Bounds
				return ui.Point{X: b.X + 22, Y: b.Center().Y}
			}

			// Short upward swipe starting inside the 20x20 arrow must scroll and not mis-expand.
			short := ui.Point{X: before.Bounds.X + 22, Y: before.Bounds.Center().Y + 6}
			h.FingerDown(short)
			short.Y -= 12
			h.FingerMove(short)
			h.FingerUp(short)
			if state.Expanded("parent") || changes != 0 {
				t.Fatalf("short arrow swipe expanded=%v changes=%d", state.Expanded("parent"), changes)
			}
			for i := 0; i < 180 && h.FingersMoving(); i++ {
				h.Frame()
			}
			h.Scroll(ui.Point{X: before.Bounds.Center().X, Y: before.Bounds.Y + 40}, 0, -600)
			h.Frame()

			// Full swipe vertically starting on the 20x20 arrow: must scroll and not expand.
			beforeFull := row()
			p := arrowPt()
			h.FingerDown(p)
			for range 4 {
				p.Y -= 13
				h.FingerMove(p)
			}
			h.FingerUp(p)
			if after, ok := h.AccessByRole(ui.RoleTreeItem, "Parent"); ok && !after.Offscreen && after.UnclippedBounds.Y >= beforeFull.UnclippedBounds.Y-10 {
				t.Fatalf("arrow swipe did not scroll: before=%+v after=%+v expanded=%v", beforeFull.UnclippedBounds, after.UnclippedBounds, state.Expanded("parent"))
			}
			if state.Expanded("parent") || changes != 0 {
				t.Fatalf("arrow swipe expanded=%v changes=%d", state.Expanded("parent"), changes)
			}
			for i := 0; i < 180 && h.FingersMoving(); i++ {
				h.Frame()
			}

			// Scroll back to the top so Parent's arrow is visible again.
			h.Scroll(ui.Point{X: before.Bounds.Center().X, Y: before.Bounds.Y + 40}, 0, -600)
			h.Frame()

			// Clean touch tap on arrow expands; mouse clicks toggle reliably.
			ap := arrowPt()
			h.FingerDown(ap)
			h.FingerUp(ap)
			if !state.Expanded("parent") || changes != 0 {
				t.Fatalf("arrow tap did not expand: expanded=%v changes=%d", state.Expanded("parent"), changes)
			}
			// Right and middle clicks on arrow must not toggle.
			for _, btn := range []int{1, 2} {
				h.PressButton(arrowPt(), btn, 1)
				h.ReleaseButton(arrowPt(), btn)
				if !state.Expanded("parent") {
					t.Fatalf("button %d toggled arrow", btn)
				}
			}
			// Press on arrow, drag out and release outside must not toggle.
			ap = arrowPt()
			h.PressButton(ap, 0, 1)
			h.MoveTo(ui.Point{X: ap.X + 120, Y: ap.Y})
			h.ReleaseButton(ui.Point{X: ap.X + 120, Y: ap.Y}, 0)
			if !state.Expanded("parent") {
				t.Fatal("press-drag-out toggled arrow")
			}
			// Same-row secondary capture steal must not toggle.
			ap = arrowPt()
			h.PressButton(ap, 0, 1)
			h.PressButton(ap, 1, 1)
			h.ReleaseButton(ap, 0)
			h.ReleaseButton(ap, 1)
			if !state.Expanded("parent") {
				t.Fatal("secondary capture steal toggled arrow")
			}
			// Rapid mouse clicks toggle collapse -> expand cleanly.
			h.ClickAt(arrowPt())
			if state.Expanded("parent") {
				t.Fatal("first mouse click did not collapse")
			}
			h.ClickAt(arrowPt())
			if !state.Expanded("parent") {
				t.Fatal("second mouse click did not expand")
			}
			// Keyboard collapse and expand still work.
			h.Key(0, ui.KeyLeft)
			if state.Expanded("parent") {
				t.Fatal("Left key did not collapse")
			}
			h.Key(0, ui.KeyRight)
			if !state.Expanded("parent") {
				t.Fatal("Right key did not expand")
			}
		})
	}
}

func TestPickerTouchFlingTapStopsOnly(t *testing.T) {
	choices := make([]picker.SearchOption, 20)
	for i := range choices {
		choices[i] = picker.SearchOption{
			ID:    string(rune('a' + i)),
			Label: "Option " + string(rune('A'+i)),
		}
	}
	var selected []string
	h := testkit.New(t, func() {
		picker.SearchSelect(ui.NewSignal(""), "", choices, picker.SearchOptions{
			Label:    prop.Str("Search"),
			OnSelect: func(id string) { selected = append(selected, id) },
		})
	}, testkit.WithSize(260, 320), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	pickerClickRole(t, h.Tester, ui.RoleComboBox, "Search")
	h.Frame()

	first := h.MustAccessByRole(ui.RoleListItem, "Option A")
	p := first.Bounds.Center()
	h.FingerDown(p)
	for range 4 {
		h.Advance(16 * time.Millisecond)
		p.Y -= 24
		h.FingerMove(p)
	}
	h.Advance(16 * time.Millisecond)
	p.Y -= 24
	h.FingerUp(p)

	// Confirm momentum is actively advancing the scroll offset.
	findVisible := func() ui.AccessInfo {
		for _, a := range h.AccessAll() {
			if a.Role == ui.RoleListItem && !a.Offscreen && a.Bounds.H > 10 {
				return a
			}
		}
		t.Fatal("no visible option during fling")
		return ui.AccessInfo{}
	}
	probe := findVisible()
	y0 := probe.UnclippedBounds.Y
	h.Advance(48 * time.Millisecond)
	y1 := h.MustAccessByRole(ui.RoleListItem, probe.Name).UnclippedBounds.Y
	if y1 >= y0-1 {
		t.Fatalf("fling did not keep scrolling: y0=%v y1=%v", y0, y1)
	}

	// Tap a visible option during inertia: must stop scrolling without selecting.
	visible := findVisible()
	tap := visible.Bounds.Center()
	h.FingerDown(tap)
	h.FingerUp(tap)
	stoppedY := h.MustAccessByRole(ui.RoleListItem, visible.Name).UnclippedBounds.Y
	h.Advance(64 * time.Millisecond)
	afterWaitY := h.MustAccessByRole(ui.RoleListItem, visible.Name).UnclippedBounds.Y
	if afterWaitY != stoppedY {
		t.Fatalf("tap during fling did not stop momentum: stoppedY=%v afterWaitY=%v", stoppedY, afterWaitY)
	}
	if len(selected) != 0 {
		t.Fatalf("tap during fling selected %v", selected)
	}

	// Next tap after stopping must select normally.
	stopped := h.MustAccessByRole(ui.RoleListItem, visible.Name)
	tap = stopped.Bounds.Center()
	h.FingerDown(tap)
	h.FingerUp(tap)
	if len(selected) != 1 {
		t.Fatalf("tap after stopping selected %v", selected)
	}
}

func TestPickerTouchLongPressHighlightClearsOnSwipe(t *testing.T) {
	var state picker.TreeSelectState
	sel := ui.NewSignalFunc([]string{"0", "1", "2"}, slices.Equal)
	changes := 0

	longDesc := strings.Repeat("Long wrapping description explaining this parent branch in detail. ", 5)
	nodes := []picker.TreeSelectNode{
		{
			ID:          "parent",
			Label:       "Parent",
			Description: longDesc,
			Children: []picker.TreeSelectNode{
				{ID: "0", Label: "Leaf 0", Selectable: true},
				{ID: "1", Label: "Leaf 1", Selectable: true},
				{ID: "2", Label: "Leaf 2", Selectable: true},
			},
		},
		{ID: "after-0", Label: "After 0", Selectable: true},
		{ID: "after-1", Label: "After 1", Selectable: true},
		{ID: "after-2", Label: "After 2", Selectable: true},
	}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(8)).Children(func() {
			picker.TreeMultiSelect(sel, &state, nodes, picker.TreeMultiSelectOptions{
				TreeSelectOptions: picker.TreeSelectOptions{
					Label:    prop.Str("Items"),
					OnChange: func() { changes++ },
				},
				Cascade: true,
			})
		})
	}, testkit.WithSize(232, 360), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	trig := h.MustAccessByRole(ui.RolePopUpButton, "Items")
	h.ClickRect(trig.Bounds)
	h.Frame()

	row := func() ui.AccessInfo { return h.MustAccessByRole(ui.RoleTreeItem, "Parent") }
	before := row()
	sampleAt := func(b ui.Rect) (int, int) {
		return int(b.X + b.W - 6), int(b.Y + 6)
	}
	sx, sy := sampleAt(before.Bounds)
	restColor := h.Image().RGBAAt(sx, sy)

	p := before.Bounds.Center()
	h.FingerDown(p)
	// Hold past MyGo's 100ms pressDelay so the row's pressed highlight appears.
	h.Advance(150 * time.Millisecond)
	h.Frame()
	pressedColor := h.Image().RGBAAt(sx, sy)
	if pressedColor == restColor {
		t.Fatalf("long touch hold did not show pressed background: color=%v", pressedColor)
	}

	// Swipe up while still holding: pressed background must clear and list must scroll.
	for range 4 {
		p.Y -= 13
		h.FingerMove(p)
	}
	mid := row()
	mx, my := sampleAt(mid.Bounds)
	swipingColor := h.Image().RGBAAt(mx, my)
	if swipingColor != restColor {
		t.Fatalf("pressed background remained while swiping: got=%v want=%v (pressed=%v)", swipingColor, restColor, pressedColor)
	}
	if mid.UnclippedBounds.Y >= before.UnclippedBounds.Y-10 {
		t.Fatalf("hold then swipe did not scroll: before=%+v mid=%+v", before.UnclippedBounds, mid.UnclippedBounds)
	}
	h.FingerUp(p)
	if changes != 0 {
		t.Fatalf("hold then swipe triggered %d changes", changes)
	}
}
