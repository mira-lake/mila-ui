package tabs_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/tabs"
)

func moveSliceItem[T any](items []T, from, to int) []T {
	if from < 0 || from >= len(items) || to < 0 || to >= len(items) || from == to {
		return items
	}
	next := slices.Clone(items)
	item := next[from]
	next = append(next[:from], next[from+1:]...)
	next = append(next[:to], append([]T{item}, next[to:]...)...)
	return next
}

func indexOfString(items []string, target string) int {
	for i, v := range items {
		if v == target {
			return i
		}
	}
	return -1
}

func tabCenter(t *testing.T, tt *ui.Tester, label string) (float32, float32, ui.Rect) {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleTab, label)
	if !ok {
		t.Fatalf("missing tab %q", label)
	}
	b := info.Bounds
	return b.X + b.W/2, b.Y + b.H/2, b
}

func TestTabsPointerDragClickThresholdAndNeighborDisplacement(t *testing.T) {
	selected := "alpha"
	order := []string{"alpha", "architecture-spec", "metrics", "audit"}
	labels := map[string]string{
		"alpha":             "Overview",
		"architecture-spec": "Release Architecture Notes",
		"metrics":           "Telemetry",
		"audit":             "Audit",
	}
	var events []string
	builds := 0

	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		ui.Column(c).Fill().Padding(16).Children(func() {
			items := make([]tabs.TabItem, len(order))
			for i, id := range order {
				id := id
				items[i] = tabs.TabItem{
					ID:       id,
					Label:    labels[id],
					Icon:     icons.FileText(),
					Closable: true,
					Content:  func(c *ui.Context) { ui.Text(c, "body:"+id) },
				}
			}
			tabs.Tabs(c, &selected, items, tabs.Options{
				Variant: tabs.TabsDeck,
				OnClose: func(string) {},
				OnAdd:   func() {},
				OnReorder: func(id string, toIndex int) {
					events = append(events, fmt.Sprintf("%s->%d", id, toIndex))
					from := indexOfString(order, id)
					order = moveSliceItem(order, from, toIndex)
				},
			})
		})
	}, 720, 260)

	// Sub-threshold movement (< 5 DIP) acts as a click to select, not a drag.
	mx, my, _ := tabCenter(t, tt, "Telemetry")
	tt.Press(mx, my)
	tt.Move(mx+3, my)
	tt.Release(mx+3, my)
	if selected != "metrics" || len(events) != 0 {
		t.Fatalf("sub-threshold press did not behave as click: selected=%q events=%v", selected, events)
	}

	// Drag active "Overview" after clicking it first, then drag it right across two variable-width neighbors.
	if err := tt.Click("Overview"); err != nil {
		t.Fatal(err)
	}
	if selected != "alpha" {
		t.Fatalf("expected alpha selected, got %q", selected)
	}
	ax, ay, alphaBefore := tabCenter(t, tt, "Overview")
	_, _, specBefore := tabCenter(t, tt, "Release Architecture Notes")
	_, _, metricsBefore := tabCenter(t, tt, "Telemetry")

	tt.Press(ax, ay)
	targetX := metricsBefore.X + metricsBefore.W - alphaBefore.W/2 + 6
	tt.Move(targetX, ay)
	tt.Advance(260 * time.Millisecond)

	// While held, the crossed neighbor must already have shifted left to expose the landing slot.
	_, _, specDuring := tabCenter(t, tt, "Release Architecture Notes")
	if specDuring.X >= specBefore.X-10 {
		t.Fatalf("neighbor did not displace left during drag: before=%v during=%v", specBefore.X, specDuring.X)
	}

	tt.Release(targetX, ay)
	tt.Advance(400 * time.Millisecond)

	wantOrder := []string{"architecture-spec", "metrics", "alpha", "audit"}
	if !slices.Equal(order, wantOrder) {
		t.Fatalf("unexpected order after active drag: got=%v want=%v events=%v", order, wantOrder, events)
	}
	if selected != "alpha" || !tt.HasText("body:alpha") {
		t.Fatalf("active drag lost selection: selected=%q", selected)
	}

	// Dragging an INACTIVE tab ("Audit") left to index 1 must reorder without changing selected ("alpha").
	ux, uy, _ := tabCenter(t, tt, "Audit")
	_, _, metricsNow := tabCenter(t, tt, "Telemetry")
	tt.Press(ux, uy)
	tt.Move(metricsNow.X+8, uy)
	tt.Release(metricsNow.X+8, uy)
	tt.Advance(400 * time.Millisecond)

	wantOrder2 := []string{"architecture-spec", "audit", "metrics", "alpha"}
	if !slices.Equal(order, wantOrder2) {
		t.Fatalf("unexpected order after inactive drag: got=%v want=%v", order, wantOrder2)
	}
	if selected != "alpha" || !tt.HasText("body:alpha") {
		t.Fatalf("dragging inactive tab switched selection to %q", selected)
	}

	// Dragging an inactive tab out and back to its original slot emits no OnReorder and does not select it.
	prevEvents := len(events)
	ux, uy, _ = tabCenter(t, tt, "Audit")
	tt.Press(ux, uy)
	tt.Move(ux+140, uy)
	tt.Move(ux, uy)
	tt.Release(ux, uy)
	tt.Advance(400 * time.Millisecond)
	if len(events) != prevEvents || selected != "alpha" {
		t.Fatalf("return-to-origin drag emitted event or switched selection: events=%v selected=%q", events, selected)
	}

	// Settle must be finite with zero idle rebuilds.
	beforeBuilds := builds
	tt.Advance(time.Second)
	if builds != beforeBuilds || tt.FramePending() {
		t.Fatalf("draggable tabs keep rebuilding when idle: builds %d -> %d, pending=%v", beforeBuilds, builds, tt.FramePending())
	}
}

func TestTabsReorderPreservesDraftUndoAndAttention(t *testing.T) {
	selected := "one"
	order := []string{"one", "two", "three"}
	drafts := map[string]*string{
		"one":   new(string),
		"two":   new(string),
		"three": new(string),
	}

	tt := ui.NewTester(func(c *ui.Context) {
		items := make([]tabs.TabItem, len(order))
		for i, id := range order {
			id := id
			items[i] = tabs.TabItem{
				ID:       id,
				Label:    "Tab " + id,
				Closable: true,
				Content: func(c *ui.Context) {
					input.Input(c, drafts[id], input.Options{Label: "editor " + id})
				},
			}
			if id == "two" {
				items[i].Attention = "Unsaved schema diff"
			}
		}
		tabs.Tabs(c, &selected, items, tabs.Options{
			Variant: tabs.TabsDeck,
			OnClose: func(string) {},
			OnReorder: func(id string, toIndex int) {
				order = moveSliceItem(order, indexOfString(order, id), toIndex)
			},
		})
	}, 520, 260)

	if err := tt.Click("editor one"); err != nil {
		t.Fatal(err)
	}
	tt.Type("initial draft")
	if err := tt.Click("Tab two"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("editor two"); err != nil {
		t.Fatal(err)
	}
	tt.Type("second page draft")
	if err := tt.Click("Tab one"); err != nil {
		t.Fatal(err)
	}

	// Pointer-drag "Tab one" to the end (index 2).
	x1, y1, _ := tabCenter(t, tt, "Tab one")
	_, _, b3 := tabCenter(t, tt, "Tab three")
	tt.Press(x1, y1)
	tt.Move(b3.X+b3.W-10, y1)
	tt.Release(b3.X+b3.W-10, y1)
	tt.Advance(350 * time.Millisecond)

	if !slices.Equal(order, []string{"two", "three", "one"}) || selected != "one" {
		t.Fatalf("unexpected order/selection after drag: order=%v selected=%q", order, selected)
	}
	if *drafts["one"] != "initial draft" || *drafts["two"] != "second page draft" {
		t.Fatalf("drafts corrupted after drag: one=%q two=%q", *drafts["one"], *drafts["two"])
	}

	// Keyboard reorder "Tab one" left one step via Alt+Shift+Left -> ["two", "one", "three"].
	if err := tt.Click("Tab one"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Alt|ui.Shift, ui.KeyLeft)
	tt.Advance(350 * time.Millisecond)
	if !slices.Equal(order, []string{"two", "one", "three"}) || !tt.Focused("Tab one") {
		t.Fatalf("keyboard reorder failed or lost focus: order=%v focused=%v", order, tt.Focused("Tab one"))
	}

	// Verify native undo stack inside "editor one" survived both pointer drag and keyboard reorder!
	if err := tt.Click("editor one"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if *drafts["one"] != "" {
		t.Fatalf("native undo stack lost across tab reorder: got %q", *drafts["one"])
	}

	infoTwo, ok := tt.AccessByRole(ui.RoleTab, "Tab two")
	if !ok || !strings.Contains(infoTwo.Description, "Unsaved schema diff") || infoTwo.Checked {
		t.Fatalf("attention metadata lost or stole selection: ok=%v info=%+v", ok, infoTwo)
	}
}

func TestTabsReorderHostDeclineAndCloseAddIsolation(t *testing.T) {
	selected := "a"
	order := []string{"a", "b", "c"}
	acceptReorder := false
	reorderCalls := 0
	closed := ""
	added := 0

	tt := ui.NewTester(func(c *ui.Context) {
		items := make([]tabs.TabItem, len(order))
		for i, id := range order {
			items[i] = tabs.TabItem{ID: id, Label: "Page " + id, Closable: true}
		}
		tabs.Tabs(c, &selected, items, tabs.Options{
			Variant: tabs.TabsDeck,
			OnClose: func(id string) { closed = id },
			OnAdd:   func() { added++ },
			OnReorder: func(id string, toIndex int) {
				reorderCalls++
				if acceptReorder {
					order = moveSliceItem(order, indexOfString(order, id), toIndex)
				}
			},
		})
	}, 500, 220)

	// Host declines reorder: intent is emitted once, order and selection stay intact, strip settles cleanly.
	ax, ay, aBefore := tabCenter(t, tt, "Page a")
	_, _, cBefore := tabCenter(t, tt, "Page c")
	tt.Press(ax, ay)
	tt.Move(cBefore.X+cBefore.W-10, ay)
	tt.Release(cBefore.X+cBefore.W-10, ay)
	tt.Advance(500 * time.Millisecond)

	if reorderCalls != 1 || !slices.Equal(order, []string{"a", "b", "c"}) || selected != "a" {
		t.Fatalf("declined reorder mutated state: calls=%d order=%v selected=%q", reorderCalls, order, selected)
	}
	_, _, aAfter := tabCenter(t, tt, "Page a")
	if abs := aAfter.X - aBefore.X; abs < -1 || abs > 1 {
		t.Fatalf("declined tab did not settle back to original slot: before=%v after=%v", aBefore.X, aAfter.X)
	}

	// Close button and Add button must never trigger drag reorder even if pointer drags slightly on them.
	closeRect, ok := tt.Find("关闭Page b")
	if !ok {
		t.Fatal("missing close button for Page b")
	}
	tt.Press(closeRect.X+closeRect.W/2, closeRect.Y+closeRect.H/2)
	tt.Move(closeRect.X+closeRect.W/2+20, closeRect.Y+closeRect.H/2)
	tt.Release(closeRect.X+closeRect.W/2+20, closeRect.Y+closeRect.H/2)
	if reorderCalls != 1 {
		t.Fatalf("dragging from close button triggered OnReorder: calls=%d", reorderCalls)
	}
	if err := tt.Click("关闭Page b"); err != nil {
		t.Fatal(err)
	}
	if closed != "b" || reorderCalls != 1 {
		t.Fatalf("close click isolation failed: closed=%q reorderCalls=%d", closed, reorderCalls)
	}

	if err := tt.Click("新增标签页"); err != nil {
		t.Fatal(err)
	}
	if added != 1 || reorderCalls != 1 {
		t.Fatalf("add click isolation failed: added=%d reorderCalls=%d", added, reorderCalls)
	}
}

func TestTabsDragCancelViaEscapePressCancelAndTargetLoss(t *testing.T) {
	selected := "one"
	order := []string{"one", "two", "three"}
	disableTwo := false
	reorders := 0

	tt := ui.NewTester(func(c *ui.Context) {
		items := make([]tabs.TabItem, len(order))
		for i, id := range order {
			items[i] = tabs.TabItem{
				ID:       id,
				Label:    "Doc " + id,
				Disabled: id == "two" && disableTwo,
			}
		}
		tabs.Tabs(c, &selected, items, tabs.Options{
			Variant: tabs.TabsDeck,
			OnReorder: func(id string, toIndex int) {
				reorders++
				order = moveSliceItem(order, indexOfString(order, id), toIndex)
			},
		})
	}, 480, 200)

	// 1. Escape during active drag of inactive tab "Doc two" cancels drag and preserves selected="one".
	x2, y2, _ := tabCenter(t, tt, "Doc two")
	_, _, b3 := tabCenter(t, tt, "Doc three")
	tt.Press(x2, y2)
	tt.Move(b3.X+b3.W-8, y2)
	tt.Key(0, ui.KeyEscape)
	tt.Move(b3.X+b3.W, y2)
	tt.Release(b3.X+b3.W, y2)
	tt.Advance(400 * time.Millisecond)

	if reorders != 0 || selected != "one" || !slices.Equal(order, []string{"one", "two", "three"}) {
		t.Fatalf("Escape did not cancel drag cleanly: reorders=%d selected=%q order=%v", reorders, selected, order)
	}

	// 2. System PressCancel mid-drag cancels without committing or selecting.
	x3, y3, _ := tabCenter(t, tt, "Doc three")
	_, _, b1 := tabCenter(t, tt, "Doc one")
	tt.Press(x3, y3)
	tt.Move(b1.X+4, y3)
	tt.CancelPress()
	tt.Advance(400 * time.Millisecond)

	if reorders != 0 || selected != "one" || !slices.Equal(order, []string{"one", "two", "three"}) {
		t.Fatalf("CancelPress did not cancel drag cleanly: reorders=%d selected=%q order=%v", reorders, selected, order)
	}

	// 3. Target becoming disabled mid-drag aborts cleanly without emitting OnReorder.
	x2, y2, _ = tabCenter(t, tt, "Doc two")
	tt.Press(x2, y2)
	tt.Move(b3.X+b3.W-8, y2)
	disableTwo = true
	tt.Frame()
	tt.Release(b3.X+b3.W-8, y2)
	tt.Advance(400 * time.Millisecond)

	if reorders != 0 || selected != "one" {
		t.Fatalf("disabled target mid-drag still committed: reorders=%d selected=%q", reorders, selected)
	}
}

func TestTabsDragOverflowAutoScrollRTLDisabledAndReduceMotion(t *testing.T) {
	// 1. Horizontal overflow auto-scroll during drag.
	selected := "tab-0"
	order := make([]string, 10)
	for i := range order {
		order[i] = fmt.Sprintf("tab-%d", i)
	}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(12).Children(func() {
			items := make([]tabs.TabItem, len(order))
			for i, id := range order {
				items[i] = tabs.TabItem{ID: id, Label: fmt.Sprintf("Workspace %s", id)}
			}
			tabs.Tabs(c, &selected, items, tabs.Options{
				Variant: tabs.TabsDeck,
				OnReorder: func(id string, toIndex int) {
					order = moveSliceItem(order, indexOfString(order, id), toIndex)
				},
			})
		})
	}, 390, 220)

	x0, y0, _ := tabCenter(t, tt, "Workspace tab-0")
	tt.Press(x0, y0)
	// Hold near the right edge of the 390px strip viewport to trigger horizontal auto-scroll.
	tt.Move(372, y0)
	tt.Advance(700 * time.Millisecond)
	tt.Move(370, y0)
	tt.Release(370, y0)
	tt.Advance(500 * time.Millisecond)

	movedIdx := indexOfString(order, "tab-0")
	if movedIdx < 4 {
		t.Fatalf("edge auto-scroll did not advance dragged tab into overflowed slots: movedIdx=%d order=%v", movedIdx, order)
	}
	if tt.FramePending() {
		t.Fatal("overflow drag left pending timers after release")
	}

	// 2. RTL pointer drag and Alt+Shift+Left/Right keyboard reorder, plus Disabled and ReduceMotion.
	rtlSelected := "a"
	rtlOrder := []string{"a", "b", "c", "d"}
	stripDisabled := false
	ttRTL := ui.NewTesterWith(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(12).Children(func() {
			items := make([]tabs.TabItem, len(rtlOrder))
			for i, id := range rtlOrder {
				items[i] = tabs.TabItem{
					ID:       id,
					Label:    "RTL " + id,
					Disabled: id == "c",
				}
			}
			tabs.Tabs(c, &rtlSelected, items, tabs.Options{
				Variant:      tabs.TabsDeck,
				Disabled:     stripDisabled,
				ReduceMotion: true,
				OnReorder: func(id string, toIndex int) {
					rtlOrder = moveSliceItem(rtlOrder, indexOfString(rtlOrder, id), toIndex)
				},
			})
		})
	}, 520, 220, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	ttRTL.SetDirection(ui.RightToLeft)

	// In RTL, "RTL a" (index 0) is on the physical right, and "RTL b" (index 1) is to its physical left.
	ax, ay, _ := tabCenter(t, ttRTL, "RTL a")
	_, _, bRect := tabCenter(t, ttRTL, "RTL b")
	if !(ax > bRect.X) {
		t.Fatalf("expected RTL layout with index 0 on the right: a.X=%v b.X=%v", ax, bRect.X)
	}

	// Drag "RTL a" physically left across "RTL b" -> logical order ["b", "a", "c", "d"].
	ttRTL.Press(ax, ay)
	ttRTL.Move(bRect.X+4, ay)
	ttRTL.Release(bRect.X+4, ay)
	if !slices.Equal(rtlOrder, []string{"b", "a", "c", "d"}) {
		t.Fatalf("RTL pointer drag failed: got %v", rtlOrder)
	}
	if ttRTL.FramePending() {
		t.Fatal("ReduceMotion drag left pending animation frames")
	}

	// Focus "RTL a" and press Alt+Shift+Left (moves physically left -> higher index in RTL, past disabled "c" step-by-step).
	if err := ttRTL.Click("RTL a"); err != nil {
		t.Fatal(err)
	}
	ttRTL.Key(ui.Alt|ui.Shift, ui.KeyLeft)
	if !slices.Equal(rtlOrder, []string{"b", "c", "a", "d"}) {
		t.Fatalf("RTL Alt+Shift+Left failed: got %v", rtlOrder)
	}
	ttRTL.Key(ui.Alt|ui.Shift, ui.KeyRight)
	if !slices.Equal(rtlOrder, []string{"b", "a", "c", "d"}) {
		t.Fatalf("RTL Alt+Shift+Right failed: got %v", rtlOrder)
	}

	// Disabled tab "RTL c" must ignore pointer drag.
	cx, cy, _ := tabCenter(t, ttRTL, "RTL c")
	ttRTL.Press(cx, cy)
	ttRTL.Move(cx-120, cy)
	ttRTL.Release(cx-120, cy)
	if !slices.Equal(rtlOrder, []string{"b", "a", "c", "d"}) {
		t.Fatalf("disabled tab was reordered: %v", rtlOrder)
	}

	// Disabled strip must ignore keyboard and pointer reorder.
	stripDisabled = true
	ttRTL.Frame()
	ttRTL.Key(ui.Alt|ui.Shift, ui.KeyLeft)
	if !slices.Equal(rtlOrder, []string{"b", "a", "c", "d"}) {
		t.Fatalf("disabled strip handled keyboard reorder: %v", rtlOrder)
	}
}

func TestTabsRapidConsecutiveDragsMidSpringAndNilSelectedID(t *testing.T) {
	// 1. Nil selectedID must not panic and still renders enabled pages cleanly.
	ttNil := ui.NewTester(func(c *ui.Context) {
		tabs.Tabs(c, nil, []tabs.TabItem{
			{ID: "first", Label: "First"},
			{ID: "second", Label: "Second"},
		}, tabs.Options{Variant: tabs.TabsDeck})
	}, 360, 160)
	if !ttNil.HasText("First") || !ttNil.HasText("Second") {
		t.Fatal("nil selectedID failed to render tabs")
	}

	// 2. Starting a second drag only 30ms after releasing the first drag (mid-spring)
	// must compute clean layout slots rather than snapshotting in-flight AnimatePose offsets.
	selected := "a"
	order := []string{"a", "b", "c", "d"}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(12).Children(func() {
			items := make([]tabs.TabItem, len(order))
			for i, id := range order {
				items[i] = tabs.TabItem{ID: id, Label: "Item " + id, Closable: true}
			}
			tabs.Tabs(c, &selected, items, tabs.Options{
				Variant: tabs.TabsDeck,
				OnClose: func(string) {},
				OnAdd:   func() {},
				OnReorder: func(id string, toIndex int) {
					order = moveSliceItem(order, indexOfString(order, id), toIndex)
				},
			})
		})
	}, 600, 220)

	ax, ay, _ := tabCenter(t, tt, "Item a")
	_, _, cRect := tabCenter(t, tt, "Item c")
	tt.Press(ax, ay)
	tt.Move(cRect.X+cRect.W-8, ay)
	tt.Release(cRect.X+cRect.W-8, ay)
	// Advance only 30ms (spring is still in flight!) and immediately start a second drag.
	tt.Advance(30 * time.Millisecond)

	dx, dy, _ := tabCenter(t, tt, "Item d")
	_, _, bRect := tabCenter(t, tt, "Item b")
	tt.Press(dx, dy)
	tt.Move(bRect.X+4, dy)
	tt.Release(bRect.X+4, dy)
	tt.Advance(450 * time.Millisecond)

	if !slices.Equal(order, []string{"d", "b", "c", "a"}) {
		t.Fatalf("rapid mid-spring second drag drifted: got %v, want [d b c a]", order)
	}
	if tt.FramePending() {
		t.Fatal("pending frames remained after rapid consecutive drags settled")
	}
}

func TestTabsDragCancelsWhenHostReordersDuringPress(t *testing.T) {
	selected := "a"
	order := []string{"a", "b", "c", "d"}
	reorders := 0
	tt := ui.NewTester(func(c *ui.Context) {
		items := make([]tabs.TabItem, len(order))
		for i, id := range order {
			items[i] = tabs.TabItem{ID: id, Label: "Document " + id}
		}
		tabs.Tabs(c, &selected, items, tabs.Options{
			Variant: tabs.TabsDeck, ReduceMotion: true,
			OnReorder: func(string, int) { reorders++ },
		})
	}, 540, 200)
	x, y, _ := tabCenter(t, tt, "Document b")
	_, _, last := tabCenter(t, tt, "Document d")
	drop := last.X + last.W - 8
	tt.Press(x, y)
	tt.Move(drop, y)
	order = []string{"a", "b", "d", "c"}
	selected = "d"
	tt.Frame()
	tt.Release(drop, y)
	tt.Advance(time.Second)
	if reorders != 0 || selected != "d" || tt.FramePending() {
		t.Fatalf("stale drag survived host changes: reorder calls=%d, selected=%q, pending=%t", reorders, selected, tt.FramePending())
	}

	x, y, _ = tabCenter(t, tt, "Document b")
	_, _, last = tabCenter(t, tt, "Document c")
	tt.Press(x, y)
	tt.Move(last.X+last.W-8, y)
	tt.Release(last.X+last.W-8, y)
	if reorders != 1 || selected != "d" {
		t.Fatalf("fresh drag did not recover: reorder calls=%d, selected=%q", reorders, selected)
	}
}

func TestTabsHostMoveRevealsSelectionAfterDeclinedDrag(t *testing.T) {
	selected := "a"
	order := []string{"a", "b", "c", "d", "e", "f"}
	requests := 0
	const width = 310
	tt := ui.NewTester(func(c *ui.Context) {
		items := make([]tabs.TabItem, len(order))
		for i, id := range order {
			items[i] = tabs.TabItem{ID: id, Label: "Document " + id}
		}
		tabs.Tabs(c, &selected, items, tabs.Options{
			Variant: tabs.TabsDeck, ReduceMotion: true,
			OnReorder: func(string, int) { requests++ },
		})
	}, width, 200)
	x, y, _ := tabCenter(t, tt, "Document b")
	_, _, last := tabCenter(t, tt, "Document c")
	tt.Press(x, y)
	dropX := min(last.X+last.W-8, float32(width-8))
	tt.Move(dropX, y)
	tt.Release(dropX, y)
	if requests != 1 || selected != "a" {
		t.Fatalf("declined inactive drag: requests=%d, selected=%q", requests, selected)
	}

	order = []string{"b", "c", "d", "e", "f", "a"}
	tt.Frame()
	tt.Advance(time.Second)
	a, ok := tt.AccessByRole(ui.RoleTab, "Document a")
	if !ok || a.Bounds.X < 0 || a.Bounds.X+a.Bounds.W > width {
		t.Fatalf("independent host move left selected tab offscreen: %+v", a.Bounds)
	}
}

func TestTabsDragDoesNotDropOutsideTheStrip(t *testing.T) {
	for _, outside := range []string{"below strip", "outside window", "window hidden", "ancestor disabled"} {
		t.Run(outside, func(t *testing.T) {
			selected := "first"
			disabled := false
			reorders := 0
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Padding(12).Disabled(disabled).Children(func() {
					tabs.Tabs(c, &selected, []tabs.TabItem{
						{ID: "first", Label: "First page"},
						{ID: "middle", Label: "Middle page"},
						{ID: "last", Label: "Last page"},
					}, tabs.Options{Variant: tabs.TabsDeck, ReduceMotion: true,
						OnReorder: func(string, int) { reorders++ },
					})
				})
			}, 480, 200)
			x, y, _ := tabCenter(t, tt, "Middle page")
			_, _, last := tabCenter(t, tt, "Last page")
			tt.Press(x, y)
			x = last.X + last.W - 4
			tt.Move(x, y)
			switch outside {
			case "below strip":
				y += 50
			case "outside window":
				x = 510
			case "window hidden":
				tt.SetWindowHidden(true)
				tt.SetWindowHidden(false)
			case "ancestor disabled":
				disabled = true
				tt.Frame()
				disabled = false
				tt.Frame()
			}
			tt.Release(x, y)
			tt.Advance(time.Second)
			if reorders != 0 || selected != "first" || tt.FramePending() {
				t.Fatalf("canceled drag: reorders=%d selected=%q pending=%v", reorders, selected, tt.FramePending())
			}
		})
	}
}

func TestTabsDragAutoScrollStopsWhenPointerLeavesStrip(t *testing.T) {
	selected := "0"
	items := make([]tabs.TabItem, 20)
	for i := range items {
		items[i] = tabs.TabItem{ID: fmt.Sprint(i), Label: fmt.Sprintf("Workspace page %d", i)}
	}
	tt := ui.NewTester(func(c *ui.Context) {
		tabs.Tabs(c, &selected, items, tabs.Options{
			Variant: tabs.TabsDeck, ReduceMotion: true, OnReorder: func(string, int) {},
		})
	}, 320, 200)
	x, y, _ := tabCenter(t, tt, items[0].Label)
	tt.Press(x, y)
	tt.Move(302, y)
	_, _, before := tabCenter(t, tt, items[1].Label)
	tt.Advance(100 * time.Millisecond)
	_, _, scrolled := tabCenter(t, tt, items[1].Label)
	if scrolled.X >= before.X {
		t.Fatalf("in-strip edge drag did not scroll: x=%g then %g", before.X, scrolled.X)
	}
	tt.Move(302, y+60)
	_, _, outside := tabCenter(t, tt, items[1].Label)
	tt.Advance(100 * time.Millisecond)
	_, _, stopped := tabCenter(t, tt, items[1].Label)
	if stopped.X != outside.X || tt.FramePending() {
		t.Fatalf("drag outside the strip changed scroll: x=%g then %g, pending=%v", outside.X, stopped.X, tt.FramePending())
	}
	tt.CancelPress()
}

func TestTabsDragUsesLayoutCoordinatesInScaledStrip(t *testing.T) {
	selected := "a"
	movedID, movedTo := "", -1
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(600).Scale(.5, .5).Children(func() {
			tabs.Tabs(c, &selected, []tabs.TabItem{
				{ID: "a", Label: "Page A"},
				{ID: "b", Label: "Page B"},
				{ID: "c", Label: "Page C"},
			}, tabs.Options{Variant: tabs.TabsDeck, ReduceMotion: true,
				OnReorder: func(id string, to int) { movedID, movedTo = id, to },
			})
		})
	}, 620, 220)
	x, y, _ := tabCenter(t, tt, "Page A")
	drop, _, _ := tabCenter(t, tt, "Page B")
	tt.Press(x, y)
	tt.Move(drop, y)
	tt.Release(drop, y)
	if movedID != "a" || movedTo != 1 || selected != "a" {
		t.Fatalf("scaled strip reordered %q to %d with selection %q", movedID, movedTo, selected)
	}
}

func TestTabsRevalidateOrderAtReorderDelivery(t *testing.T) {
	for _, change := range []string{"unchanged", "disabled", "replacement", "destination order"} {
		t.Run(change, func(t *testing.T) {
			items := []tabs.TabItem{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}, {ID: "c", Label: "Gamma"}}
			selected := "b"
			calls := 0
			arm := false
			tt := ui.NewTester(func(c *ui.Context) {
				tabs.Tabs(c, &selected, items, tabs.Options{Variant: tabs.TabsDeck, ReduceMotion: true, OnReorder: func(id string, to int) {
					calls++
					if id != "a" || to != 2 {
						t.Errorf("unexpected reorder %q -> %d", id, to)
					}
				}})
				if arm {
					arm = false
					switch change {
					case "disabled":
						items[0].Disabled = true
					case "replacement":
						items[0].ID = "new"
					case "destination order":
						items[1], items[2] = items[2], items[1]
					}
				}
			}, 600, 240)
			drag := func(interrupt bool) {
				x, y, source := tabCenter(t, tt, "Alpha")
				_, _, target := tabCenter(t, tt, "Gamma")
				end := target.X + target.W - source.W/2 + 3
				tt.Press(x, y)
				tt.Move(end, y)
				arm = interrupt
				tt.Release(end, y)
				tt.Frame()
			}
			original := slices.Clone(items)
			drag(true)
			if change == "unchanged" {
				if calls != 1 {
					t.Fatalf("delivered %d reorders, want one", calls)
				}
				return
			}
			if calls != 0 {
				t.Fatalf("delivered %d stale reorders", calls)
			}
			copy(items, original)
			tt.Frame()
			drag(false)
			if calls != 1 || selected != "b" {
				t.Fatalf("fresh drag: calls=%d selected=%q", calls, selected)
			}
		})
	}
}
