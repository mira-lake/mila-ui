package tabs_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/tabs"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTabsPointerDragClickThresholdAndNeighborDisplacement(t *testing.T) {
	selected := ui.NewSignal("alpha")
	order := ui.NewSignalFunc([]string{"alpha", "architecture-spec", "metrics", "audit"}, slices.Equal)
	labels := map[string]string{
		"alpha":             "Overview",
		"architecture-spec": "Release Architecture Notes",
		"metrics":           "Telemetry",
		"audit":             "Audit",
	}
	var events []string

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			tabs.Tabs(selected, func() []tabs.Item {
				cur := order.Get()
				items := make([]tabs.Item, len(cur))
				for i, id := range cur {
					id := id
					items[i] = tabs.Item{
						ID:       id,
						Label:    labels[id],
						Icon:     icons.FileText(),
						Closable: true,
						Content:  func() { ui.Text("body:" + id) },
					}
				}
				return items
			}, tabs.Options{
				Variant: tabs.Deck,
				OnClose: func(string) {},
				OnAdd:   func() {},
				OnReorder: func(id string, toIndex int) {
					events = append(events, fmt.Sprintf("%s->%d", id, toIndex))
					cur := order.Peek()
					order.Set(moveSliceItem(cur, indexOfString(cur, id), toIndex))
				},
			})
		})
	}, testkit.WithSize(720, 260))

	// Sub-threshold movement (< 5 DIP) acts as a click to select, not a drag.
	mx, my, _ := tabCenter(t, h, "Telemetry")
	h.Press(pt(mx, my), 0)
	h.MoveTo(pt(mx+3, my))
	h.Release(pt(mx+3, my))
	if selected.Peek() != "metrics" || len(events) != 0 {
		t.Fatalf("sub-threshold press did not behave as click: selected=%q events=%v", selected.Peek(), events)
	}

	// Drag active "Overview" after clicking it first, then drag it right across two variable-width neighbors.
	if err := h.Click("Overview"); err != nil {
		t.Fatal(err)
	}
	if selected.Peek() != "alpha" {
		t.Fatalf("expected alpha selected, got %q", selected.Peek())
	}
	ax, ay, alphaBefore := tabCenter(t, h, "Overview")
	_, _, specBefore := tabCenter(t, h, "Release Architecture Notes")
	_, _, metricsBefore := tabCenter(t, h, "Telemetry")

	h.Press(pt(ax, ay), 0)
	targetX := metricsBefore.X + metricsBefore.W - alphaBefore.W/2 + 6
	h.MoveTo(pt(targetX, ay))
	h.Advance(260 * time.Millisecond)

	// While held, the crossed neighbor must already have shifted left to expose the landing slot.
	_, _, specDuring := tabCenter(t, h, "Release Architecture Notes")
	if specDuring.X >= specBefore.X-10 {
		t.Fatalf("neighbor did not displace left during drag: before=%v during=%v", specBefore.X, specDuring.X)
	}

	h.Release(pt(targetX, ay))
	h.Advance(400 * time.Millisecond)

	wantOrder := []string{"architecture-spec", "metrics", "alpha", "audit"}
	if !slices.Equal(order.Peek(), wantOrder) {
		t.Fatalf("unexpected order after active drag: got=%v want=%v events=%v", order.Peek(), wantOrder, events)
	}
	if selected.Peek() != "alpha" || !h.HasText("body:alpha") {
		t.Fatalf("active drag lost selection: selected=%q", selected.Peek())
	}

	// Dragging an INACTIVE tab ("Audit") left to index 1 must reorder without changing selected ("alpha").
	ux, uy, _ := tabCenter(t, h, "Audit")
	_, _, metricsNow := tabCenter(t, h, "Telemetry")
	h.Press(pt(ux, uy), 0)
	h.MoveTo(pt(metricsNow.X+8, uy))
	h.Release(pt(metricsNow.X+8, uy))
	h.Advance(400 * time.Millisecond)

	wantOrder2 := []string{"architecture-spec", "audit", "metrics", "alpha"}
	if !slices.Equal(order.Peek(), wantOrder2) {
		t.Fatalf("unexpected order after inactive drag: got=%v want=%v", order.Peek(), wantOrder2)
	}
	if selected.Peek() != "alpha" || !h.HasText("body:alpha") {
		t.Fatalf("dragging inactive tab switched selection to %q", selected.Peek())
	}

	// Dragging an inactive tab out and back to its original slot emits no OnReorder and does not select it.
	prevEvents := len(events)
	ux, uy, _ = tabCenter(t, h, "Audit")
	h.Press(pt(ux, uy), 0)
	h.MoveTo(pt(ux+140, uy))
	h.MoveTo(pt(ux, uy))
	h.Release(pt(ux, uy))
	h.Advance(400 * time.Millisecond)
	if len(events) != prevEvents || selected.Peek() != "alpha" {
		t.Fatalf("return-to-origin drag emitted event or switched selection: events=%v selected=%q", events, selected.Peek())
	}

	// Settle must be finite with zero idle rebuilds.
	assertNoIdleFrames(t, h)
}

func TestTabsReorderPreservesDraftUndoAndAttention(t *testing.T) {
	selected := ui.NewSignal("one")
	order := ui.NewSignalFunc([]string{"one", "two", "three"}, slices.Equal)
	drafts := map[string]*ui.Signal[string]{
		"one":   ui.NewSignal(""),
		"two":   ui.NewSignal(""),
		"three": ui.NewSignal(""),
	}
	panels := map[string]func(){
		"one":   func() { input.Input(drafts["one"], input.Options{Label: prop.Str("editor one")}) },
		"two":   func() { input.Input(drafts["two"], input.Options{Label: prop.Str("editor two")}) },
		"three": func() { input.Input(drafts["three"], input.Options{Label: prop.Str("editor three")}) },
	}

	h := testkit.New(t, func() {
		tabs.Tabs(selected, func() []tabs.Item {
			cur := order.Get()
			items := make([]tabs.Item, len(cur))
			for i, id := range cur {
				items[i] = tabs.Item{
					ID:       id,
					Label:    "Tab " + id,
					Closable: true,
					Content:  panels[id],
				}
				if id == "two" {
					items[i].Attention = "Unsaved schema diff"
				}
			}
			return items
		}, tabs.Options{
			Variant: tabs.Deck,
			OnClose: func(string) {},
			OnReorder: func(id string, toIndex int) {
				cur := order.Peek()
				order.Set(moveSliceItem(cur, indexOfString(cur, id), toIndex))
			},
		})
	}, testkit.WithSize(520, 260))

	if err := h.Click("editor one"); err != nil {
		t.Fatal(err)
	}
	h.Type("initial draft")
	if err := h.Click("Tab two"); err != nil {
		t.Fatal(err)
	}
	if err := h.Click("editor two"); err != nil {
		t.Fatal(err)
	}
	h.Type("second page draft")
	if err := h.Click("Tab one"); err != nil {
		t.Fatal(err)
	}

	// Pointer-drag "Tab one" to the end (index 2).
	x1, y1, _ := tabCenter(t, h, "Tab one")
	_, _, b3 := tabCenter(t, h, "Tab three")
	h.Press(pt(x1, y1), 0)
	h.MoveTo(pt(b3.X+b3.W-10, y1))
	h.Release(pt(b3.X+b3.W-10, y1))
	h.Advance(350 * time.Millisecond)

	if !slices.Equal(order.Peek(), []string{"two", "three", "one"}) || selected.Peek() != "one" {
		t.Fatalf("unexpected order/selection after drag: order=%v selected=%q", order.Peek(), selected.Peek())
	}
	if drafts["one"].Peek() != "initial draft" || drafts["two"].Peek() != "second page draft" {
		t.Fatalf("drafts corrupted after drag: one=%q two=%q", drafts["one"].Peek(), drafts["two"].Peek())
	}

	// Keyboard reorder "Tab one" left one step via Alt+Shift+Left -> ["two", "one", "three"].
	if err := h.Click("Tab one"); err != nil {
		t.Fatal(err)
	}
	h.Key(ui.Alt|ui.Shift, ui.KeyLeft)
	h.Advance(350 * time.Millisecond)
	if !slices.Equal(order.Peek(), []string{"two", "one", "three"}) || !h.Focused("Tab one") {
		t.Fatalf("keyboard reorder failed or lost focus: order=%v focused=%v", order.Peek(), h.Focused("Tab one"))
	}

	// Verify native undo stack inside "editor one" survived both pointer drag and keyboard reorder!
	if err := h.Click("editor one"); err != nil {
		t.Fatal(err)
	}
	h.Key(ui.Ctrl, ui.KeyZ)
	if drafts["one"].Peek() != "" {
		t.Fatalf("native undo stack lost across tab reorder: got %q", drafts["one"].Peek())
	}

	infoTwo, ok := h.AccessByRole(ui.RoleTab, "Tab two")
	if !ok || !strings.Contains(infoTwo.Description, "Unsaved schema diff") || infoTwo.Selected {
		t.Fatalf("attention metadata lost or stole selection: ok=%v info=%+v", ok, infoTwo)
	}
}

func TestTabsReorderHostDeclineAndCloseAddIsolation(t *testing.T) {
	selected := ui.NewSignal("a")
	order := ui.NewSignalFunc([]string{"a", "b", "c"}, slices.Equal)
	acceptReorder := false
	reorderCalls := 0
	closed := ""
	added := 0

	h := testkit.New(t, func() {
		tabs.Tabs(selected, func() []tabs.Item {
			cur := order.Get()
			items := make([]tabs.Item, len(cur))
			for i, id := range cur {
				items[i] = tabs.Item{ID: id, Label: "Page " + id, Closable: true}
			}
			return items
		}, tabs.Options{
			Variant: tabs.Deck,
			OnClose: func(id string) { closed = id },
			OnAdd:   func() { added++ },
			OnReorder: func(id string, toIndex int) {
				reorderCalls++
				if acceptReorder {
					cur := order.Peek()
					order.Set(moveSliceItem(cur, indexOfString(cur, id), toIndex))
				}
			},
		})
	}, testkit.WithSize(500, 220))

	// Host declines reorder: intent is emitted once, order and selection stay intact, strip settles cleanly.
	ax, ay, aBefore := tabCenter(t, h, "Page a")
	_, _, cBefore := tabCenter(t, h, "Page c")
	h.Press(pt(ax, ay), 0)
	h.MoveTo(pt(cBefore.X+cBefore.W-10, ay))
	h.Release(pt(cBefore.X+cBefore.W-10, ay))
	h.Advance(500 * time.Millisecond)

	if reorderCalls != 1 || !slices.Equal(order.Peek(), []string{"a", "b", "c"}) || selected.Peek() != "a" {
		t.Fatalf("declined reorder mutated state: calls=%d order=%v selected=%q", reorderCalls, order.Peek(), selected.Peek())
	}
	_, _, aAfter := tabCenter(t, h, "Page a")
	if abs := aAfter.X - aBefore.X; abs < -1 || abs > 1 {
		t.Fatalf("declined tab did not settle back to original slot: before=%v after=%v", aBefore.X, aAfter.X)
	}

	// Close button and Add button must never trigger drag reorder even if pointer drags slightly on them.
	closeRect, ok := h.Find("关闭Page b")
	if !ok {
		t.Fatal("missing close button for Page b")
	}
	cx, cy := closeRect.X+closeRect.W/2, closeRect.Y+closeRect.H/2
	h.Press(pt(cx, cy), 0)
	h.MoveTo(pt(cx+20, cy))
	h.Release(pt(cx+20, cy))
	if reorderCalls != 1 {
		t.Fatalf("dragging from close button triggered OnReorder: calls=%d", reorderCalls)
	}
	if err := h.Click("关闭Page b"); err != nil {
		t.Fatal(err)
	}
	if closed != "b" || reorderCalls != 1 {
		t.Fatalf("close click isolation failed: closed=%q reorderCalls=%d", closed, reorderCalls)
	}

	if err := h.Click("新增标签页"); err != nil {
		t.Fatal(err)
	}
	if added != 1 || reorderCalls != 1 {
		t.Fatalf("add click isolation failed: added=%d reorderCalls=%d", added, reorderCalls)
	}
}

func TestTabsDragCancelViaEscapePressCancelAndTargetLoss(t *testing.T) {
	selected := ui.NewSignal("one")
	order := ui.NewSignalFunc([]string{"one", "two", "three"}, slices.Equal)
	disableTwo := ui.NewSignal(false)
	reorders := 0

	h := testkit.New(t, func() {
		tabs.Tabs(selected, func() []tabs.Item {
			cur := order.Get()
			dis2 := disableTwo.Get()
			items := make([]tabs.Item, len(cur))
			for i, id := range cur {
				items[i] = tabs.Item{
					ID:       id,
					Label:    "Doc " + id,
					Disabled: id == "two" && dis2,
				}
			}
			return items
		}, tabs.Options{
			Variant: tabs.Deck,
			OnReorder: func(id string, toIndex int) {
				reorders++
				cur := order.Peek()
				order.Set(moveSliceItem(cur, indexOfString(cur, id), toIndex))
			},
		})
	}, testkit.WithSize(480, 200))

	// 1. Escape during active drag of inactive tab "Doc two" cancels drag and preserves selected="one".
	x2, y2, _ := tabCenter(t, h, "Doc two")
	_, _, b3 := tabCenter(t, h, "Doc three")
	h.Press(pt(x2, y2), 0)
	h.MoveTo(pt(b3.X+b3.W-8, y2))
	h.Key(0, ui.KeyEscape)
	h.MoveTo(pt(b3.X+b3.W, y2))
	h.Release(pt(b3.X+b3.W, y2))
	h.Advance(400 * time.Millisecond)

	if reorders != 0 || selected.Peek() != "one" || !slices.Equal(order.Peek(), []string{"one", "two", "three"}) {
		t.Fatalf("Escape did not cancel drag cleanly: reorders=%d selected=%q order=%v", reorders, selected.Peek(), order.Peek())
	}

	// 2. System PressCancel mid-drag cancels without committing or selecting.
	x3, y3, _ := tabCenter(t, h, "Doc three")
	_, _, b1 := tabCenter(t, h, "Doc one")
	h.Press(pt(x3, y3), 0)
	h.MoveTo(pt(b1.X+4, y3))
	h.CancelPress()
	h.Advance(400 * time.Millisecond)

	if reorders != 0 || selected.Peek() != "one" || !slices.Equal(order.Peek(), []string{"one", "two", "three"}) {
		t.Fatalf("CancelPress did not cancel drag cleanly: reorders=%d selected=%q order=%v", reorders, selected.Peek(), order.Peek())
	}

	// 3. Target becoming disabled mid-drag aborts cleanly without emitting OnReorder.
	x2, y2, _ = tabCenter(t, h, "Doc two")
	h.Press(pt(x2, y2), 0)
	h.MoveTo(pt(b3.X+b3.W-8, y2))
	disableTwo.Set(true)
	h.Frame()
	h.Release(pt(b3.X+b3.W-8, y2))
	h.Advance(400 * time.Millisecond)

	if reorders != 0 || selected.Peek() != "one" {
		t.Fatalf("disabled target mid-drag still committed: reorders=%d selected=%q", reorders, selected.Peek())
	}
}

func TestTabsDragOverflowAutoScrollRTLDisabledAndReduceMotion(t *testing.T) {
	// 1. Horizontal overflow auto-scroll during drag.
	selected := ui.NewSignal("tab-0")
	initOrder := make([]string, 10)
	for i := range initOrder {
		initOrder[i] = fmt.Sprintf("tab-%d", i)
	}
	order := ui.NewSignalFunc(initOrder, slices.Equal)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
			tabs.Tabs(selected, func() []tabs.Item {
				cur := order.Get()
				items := make([]tabs.Item, len(cur))
				for i, id := range cur {
					items[i] = tabs.Item{ID: id, Label: fmt.Sprintf("Workspace %s", id)}
				}
				return items
			}, tabs.Options{
				Variant: tabs.Deck,
				OnReorder: func(id string, toIndex int) {
					cur := order.Peek()
					order.Set(moveSliceItem(cur, indexOfString(cur, id), toIndex))
				},
			})
		})
	}, testkit.WithAlwaysShowScrollbars(), testkit.WithSize(390, 220))

	x0, y0, _ := tabCenter(t, h, "Workspace tab-0")
	h.Press(pt(x0, y0), 0)
	// Hold near the right edge of the 390px strip viewport to trigger horizontal auto-scroll.
	h.MoveTo(pt(372, y0))
	h.Advance(700 * time.Millisecond)
	h.MoveTo(pt(370, y0))
	h.Release(pt(370, y0))
	h.Advance(500 * time.Millisecond)

	movedIdx := indexOfString(order.Peek(), "tab-0")
	if movedIdx < 4 {
		t.Fatalf("edge auto-scroll did not advance dragged tab into overflowed slots: movedIdx=%d order=%v", movedIdx, order.Peek())
	}
	if h.MotionPending() {
		t.Fatal("overflow drag left pending timers after release")
	}

	// 2. RTL pointer drag and Alt+Shift+Left/Right keyboard reorder, plus Disabled and ReduceMotion.
	rtlSelected := ui.NewSignal("a")
	rtlOrder := ui.NewSignalFunc([]string{"a", "b", "c", "d"}, slices.Equal)
	stripDisabled := ui.NewSignal(false)
	hRTL := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
			tabs.Tabs(rtlSelected, func() []tabs.Item {
				cur := rtlOrder.Get()
				items := make([]tabs.Item, len(cur))
				for i, id := range cur {
					items[i] = tabs.Item{
						ID:       id,
						Label:    "RTL " + id,
						Disabled: id == "c",
					}
				}
				return items
			}, tabs.Options{
				Variant: tabs.Deck,
				OnReorder: func(id string, toIndex int) {
					cur := rtlOrder.Peek()
					rtlOrder.Set(moveSliceItem(cur, indexOfString(cur, id), toIndex))
				},
			}).Disabled(stripDisabled)
		})
	}, testkit.WithSize(520, 220), testkit.WithReduceMotion(true))
	hRTL.SetDirection(ui.RightToLeft)

	// In RTL, "RTL a" (index 0) is on the physical right, and "RTL b" (index 1) is to its physical left.
	ax, ay, _ := tabCenter(t, hRTL, "RTL a")
	_, _, bRect := tabCenter(t, hRTL, "RTL b")
	if !(ax > bRect.X) {
		t.Fatalf("expected RTL layout with index 0 on the right: a.X=%v b.X=%v", ax, bRect.X)
	}

	// Drag "RTL a" physically left across "RTL b" -> logical order ["b", "a", "c", "d"].
	hRTL.Press(pt(ax, ay), 0)
	hRTL.MoveTo(pt(bRect.X+4, ay))
	hRTL.Release(pt(bRect.X+4, ay))
	if !slices.Equal(rtlOrder.Peek(), []string{"b", "a", "c", "d"}) {
		t.Fatalf("RTL pointer drag failed: got %v", rtlOrder.Peek())
	}
	if hRTL.MotionPending() {
		t.Fatal("ReduceMotion drag left pending animation frames")
	}

	// Focus "RTL a" and press Alt+Shift+Left (moves physically left -> higher index in RTL, past disabled "c" step-by-step).
	if err := hRTL.Click("RTL a"); err != nil {
		t.Fatal(err)
	}
	hRTL.Key(ui.Alt|ui.Shift, ui.KeyLeft)
	if !slices.Equal(rtlOrder.Peek(), []string{"b", "c", "a", "d"}) {
		t.Fatalf("RTL Alt+Shift+Left failed: got %v", rtlOrder.Peek())
	}
	hRTL.Key(ui.Alt|ui.Shift, ui.KeyRight)
	if !slices.Equal(rtlOrder.Peek(), []string{"b", "a", "c", "d"}) {
		t.Fatalf("RTL Alt+Shift+Right failed: got %v", rtlOrder.Peek())
	}

	// Disabled tab "RTL c" must ignore pointer drag.
	cx, cy, _ := tabCenter(t, hRTL, "RTL c")
	hRTL.Press(pt(cx, cy), 0)
	hRTL.MoveTo(pt(cx-120, cy))
	hRTL.Release(pt(cx-120, cy))
	if !slices.Equal(rtlOrder.Peek(), []string{"b", "a", "c", "d"}) {
		t.Fatalf("disabled tab was reordered: %v", rtlOrder.Peek())
	}

	// Disabled strip must ignore keyboard and pointer reorder.
	stripDisabled.Set(true)
	hRTL.Frame()
	hRTL.Key(ui.Alt|ui.Shift, ui.KeyLeft)
	if !slices.Equal(rtlOrder.Peek(), []string{"b", "a", "c", "d"}) {
		t.Fatalf("disabled strip handled keyboard reorder: %v", rtlOrder.Peek())
	}
}

func TestTabsRapidConsecutiveDragsMidSpringAndNilSelectedID(t *testing.T) {
	// 1. Nil selectedID must not panic and still renders enabled pages cleanly.
	hNil := testkit.New(t, func() {
		tabs.Tabs(nil, []tabs.Item{
			{ID: "first", Label: "First"},
			{ID: "second", Label: "Second"},
		}, tabs.Options{Variant: tabs.Deck})
	}, testkit.WithSize(360, 160))
	if !hNil.HasText("First") || !hNil.HasText("Second") {
		t.Fatal("nil selectedID failed to render tabs")
	}

	// 2. Starting a second drag only 30ms after releasing the first drag (mid-spring)
	// must compute clean layout slots rather than snapshotting in-flight pose offsets.
	selected := ui.NewSignal("a")
	order := ui.NewSignalFunc([]string{"a", "b", "c", "d"}, slices.Equal)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
			tabs.Tabs(selected, func() []tabs.Item {
				cur := order.Get()
				items := make([]tabs.Item, len(cur))
				for i, id := range cur {
					items[i] = tabs.Item{ID: id, Label: "Item " + id, Closable: true}
				}
				return items
			}, tabs.Options{
				Variant: tabs.Deck,
				OnClose: func(string) {},
				OnAdd:   func() {},
				OnReorder: func(id string, toIndex int) {
					cur := order.Peek()
					order.Set(moveSliceItem(cur, indexOfString(cur, id), toIndex))
				},
			})
		})
	}, testkit.WithSize(600, 220))

	ax, ay, _ := tabCenter(t, h, "Item a")
	_, _, cRect := tabCenter(t, h, "Item c")
	h.Press(pt(ax, ay), 0)
	h.MoveTo(pt(cRect.X+cRect.W-8, ay))
	h.Release(pt(cRect.X+cRect.W-8, ay))
	// Advance only 30ms (spring is still in flight!) and immediately start a second drag.
	h.Advance(30 * time.Millisecond)

	dx, dy, _ := tabCenter(t, h, "Item d")
	_, _, bRect := tabCenter(t, h, "Item b")
	h.Press(pt(dx, dy), 0)
	h.MoveTo(pt(bRect.X+4, dy))
	h.Release(pt(bRect.X+4, dy))
	h.Advance(450 * time.Millisecond)

	if !slices.Equal(order.Peek(), []string{"d", "b", "c", "a"}) {
		t.Fatalf("rapid mid-spring second drag drifted: got %v, want [d b c a]", order.Peek())
	}
	if h.MotionPending() {
		t.Fatal("pending frames remained after rapid consecutive drags settled")
	}
}

func TestTabsDragCancelsWhenHostReordersDuringPress(t *testing.T) {
	selected := ui.NewSignal("a")
	order := ui.NewSignalFunc([]string{"a", "b", "c", "d"}, slices.Equal)
	reorders := 0
	h := testkit.New(t, func() {
		tabs.Tabs(selected, func() []tabs.Item {
			cur := order.Get()
			items := make([]tabs.Item, len(cur))
			for i, id := range cur {
				items[i] = tabs.Item{ID: id, Label: "Document " + id}
			}
			return items
		}, tabs.Options{
			Variant:   tabs.Deck,
			OnReorder: func(string, int) { reorders++ },
		})
	}, testkit.WithSize(540, 200), testkit.WithReduceMotion(true))

	x, y, _ := tabCenter(t, h, "Document b")
	_, _, last := tabCenter(t, h, "Document d")
	drop := last.X + last.W - 8
	h.Press(pt(x, y), 0)
	h.MoveTo(pt(drop, y))
	order.Set([]string{"a", "b", "d", "c"})
	selected.Set("d")
	h.Frame()
	h.Release(pt(drop, y))
	h.Advance(time.Second)
	if reorders != 0 || selected.Peek() != "d" || h.MotionPending() {
		t.Fatalf("stale drag survived host changes: reorder calls=%d, selected=%q, pending=%t", reorders, selected.Peek(), h.MotionPending())
	}

	x, y, _ = tabCenter(t, h, "Document b")
	_, _, last = tabCenter(t, h, "Document c")
	h.Press(pt(x, y), 0)
	h.MoveTo(pt(last.X+last.W-8, y))
	h.Release(pt(last.X+last.W-8, y))
	if reorders != 1 || selected.Peek() != "d" {
		t.Fatalf("fresh drag did not recover: reorder calls=%d, selected=%q", reorders, selected.Peek())
	}
}

func TestTabsHostMoveRevealsSelectionAfterDeclinedDrag(t *testing.T) {
	selected := ui.NewSignal("a")
	order := ui.NewSignalFunc([]string{"a", "b", "c", "d", "e", "f"}, slices.Equal)
	requests := 0
	const width = 310
	h := testkit.New(t, func() {
		tabs.Tabs(selected, func() []tabs.Item {
			cur := order.Get()
			items := make([]tabs.Item, len(cur))
			for i, id := range cur {
				items[i] = tabs.Item{ID: id, Label: "Document " + id}
			}
			return items
		}, tabs.Options{
			Variant:   tabs.Deck,
			OnReorder: func(string, int) { requests++ },
		})
	}, testkit.WithSize(width, 200), testkit.WithReduceMotion(true))

	x, y, _ := tabCenter(t, h, "Document b")
	_, _, last := tabCenter(t, h, "Document c")
	h.Press(pt(x, y), 0)
	dropX := min(last.X+last.W-8, float32(width-8))
	h.MoveTo(pt(dropX, y))
	h.Release(pt(dropX, y))
	if requests != 1 || selected.Peek() != "a" {
		t.Fatalf("declined inactive drag: requests=%d, selected=%q", requests, selected.Peek())
	}

	order.Set([]string{"b", "c", "d", "e", "f", "a"})
	h.Frame()
	h.Advance(time.Second)
	a, ok := h.AccessByRole(ui.RoleTab, "Document a")
	if !ok || a.Bounds.X < 0 || a.Bounds.X+a.Bounds.W > width {
		t.Fatalf("independent host move left selected tab offscreen: %+v", a.Bounds)
	}
}

func TestTabsDragDoesNotDropOutsideTheStrip(t *testing.T) {
	for _, outside := range []string{"below strip", "outside window", "window hidden", "ancestor disabled"} {
		t.Run(outside, func(t *testing.T) {
			selected := ui.NewSignal("first")
			disabled := ui.NewSignal(false)
			reorders := 0
			h := testkit.New(t, func() {
				ui.Column().Style(s.Padding(12)).Disabled(disabled).Children(func() {
					tabs.Tabs(selected, []tabs.Item{
						{ID: "first", Label: "First page"},
						{ID: "middle", Label: "Middle page"},
						{ID: "last", Label: "Last page"},
					}, tabs.Options{
						Variant:   tabs.Deck,
						OnReorder: func(string, int) { reorders++ },
					})
				})
			}, testkit.WithSize(480, 200), testkit.WithReduceMotion(true))

			x, y, _ := tabCenter(t, h, "Middle page")
			_, _, last := tabCenter(t, h, "Last page")
			h.Press(pt(x, y), 0)
			x = last.X + last.W - 4
			h.MoveTo(pt(x, y))
			switch outside {
			case "below strip":
				y += 50
			case "outside window":
				x = 510
			case "window hidden":
				h.SetWindowHidden(true)
				h.SetWindowHidden(false)
			case "ancestor disabled":
				disabled.Set(true)
				h.Frame()
				disabled.Set(false)
				h.Frame()
			}
			h.Release(pt(x, y))
			h.Advance(time.Second)
			if reorders != 0 || selected.Peek() != "first" || h.MotionPending() {
				t.Fatalf("canceled drag: reorders=%d selected=%q pending=%v", reorders, selected.Peek(), h.MotionPending())
			}
		})
	}
}

func TestTabsDragAutoScrollStopsWhenPointerLeavesStrip(t *testing.T) {
	selected := ui.NewSignal("0")
	items := make([]tabs.Item, 20)
	for i := range items {
		items[i] = tabs.Item{ID: fmt.Sprint(i), Label: fmt.Sprintf("Workspace page %d", i)}
	}
	h := testkit.New(t, func() {
		tabs.Tabs(selected, items, tabs.Options{
			Variant:   tabs.Deck,
			OnReorder: func(string, int) {},
		})
	}, testkit.WithAlwaysShowScrollbars(), testkit.WithSize(320, 200), testkit.WithReduceMotion(true))

	x, y, _ := tabCenter(t, h, items[0].Label)
	h.Press(pt(x, y), 0)
	h.MoveTo(pt(302, y))
	_, _, before := tabCenter(t, h, items[1].Label)
	beforeRight := before.X + before.W
	h.Advance(100 * time.Millisecond)
	_, _, scrolled := tabCenter(t, h, items[1].Label)
	scrolledRight := scrolled.X + scrolled.W
	if scrolledRight >= beforeRight {
		t.Fatalf("in-strip edge drag did not scroll: right=%g then %g", beforeRight, scrolledRight)
	}
	h.MoveTo(pt(302, y+60))
	_, _, outside := tabCenter(t, h, items[1].Label)
	outsideRight := outside.X + outside.W
	h.Advance(100 * time.Millisecond)
	_, _, stopped := tabCenter(t, h, items[1].Label)
	stoppedRight := stopped.X + stopped.W
	if stoppedRight != outsideRight || h.MotionPending() {
		t.Fatalf("drag outside the strip changed scroll: right=%g then %g, pending=%v", outsideRight, stoppedRight, h.MotionPending())
	}
	h.CancelPress()
}

func TestTabsDragUsesLayoutCoordinatesInScaledStrip(t *testing.T) {
	selected := ui.NewSignal("a")
	movedID, movedTo := "", -1
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(600), s.Scale(.5)).Children(func() {
			tabs.Tabs(selected, []tabs.Item{
				{ID: "a", Label: "Page A"},
				{ID: "b", Label: "Page B"},
				{ID: "c", Label: "Page C"},
			}, tabs.Options{
				Variant:   tabs.Deck,
				OnReorder: func(id string, to int) { movedID, movedTo = id, to },
			})
		})
	}, testkit.WithSize(620, 220), testkit.WithReduceMotion(true))
	x, y, _ := tabCenter(t, h, "Page A")
	drop, _, _ := tabCenter(t, h, "Page B")
	h.Press(pt(x, y), 0)
	h.MoveTo(pt(drop, y))
	h.Release(pt(drop, y))
	if movedID != "a" || movedTo != 1 || selected.Peek() != "a" {
		t.Fatalf("scaled strip reordered %q to %d with selection %q", movedID, movedTo, selected.Peek())
	}
}

func TestTabsRevalidateOrderAtReorderDelivery(t *testing.T) {
	for _, change := range []string{"unchanged", "disabled", "replacement", "destination order"} {
		t.Run(change, func(t *testing.T) {
			items := []tabs.Item{
				{ID: "a", Label: "Alpha"},
				{ID: "b", Label: "Beta"},
				{ID: "c", Label: "Gamma"},
			}
			selected := ui.NewSignal("b")
			calls := 0
			h := testkit.New(t, func() {
				tabs.Tabs(selected, items, tabs.Options{
					Variant: tabs.Deck,
					OnReorder: func(id string, to int) {
						calls++
						if id != "a" || to != 2 {
							t.Errorf("unexpected reorder %q -> %d", id, to)
						}
					},
				})
			}, testkit.WithSize(600, 240), testkit.WithReduceMotion(true))
			drag := func(interrupt bool) {
				x, y, source := tabCenter(t, h, "Alpha")
				_, _, target := tabCenter(t, h, "Gamma")
				end := target.X + target.W - source.W/2 + 3
				h.Press(pt(x, y), 0)
				h.MoveTo(pt(end, y))
				if interrupt {
					switch change {
					case "disabled":
						items[0].Disabled = true
					case "replacement":
						items[0].ID = "new"
					case "destination order":
						items[1], items[2] = items[2], items[1]
					}
				}
				h.Release(pt(end, y))
				h.Frame()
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
			h.Frame()
			drag(false)
			if calls != 1 || selected.Peek() != "b" {
				t.Fatalf("fresh drag: calls=%d selected=%q", calls, selected.Peek())
			}
		})
	}
}

func TestTabsEscapeRevealsDraggedSelectionAfterAutoScroll(t *testing.T) {
	for _, cancel := range []string{"escape", "release outside", "cancel press"} {
		t.Run(cancel, func(t *testing.T) { checkCanceledAutoScroll(t, cancel) })
	}
}

func checkCanceledAutoScroll(t *testing.T, cancel string) {
	items := make([]tabs.Item, 10)
	for i := range items {
		items[i] = tabs.Item{ID: fmt.Sprint(i), Label: fmt.Sprintf("Workspace page %d", i)}
	}
	h := testkit.New(t, func() {
		tabs.Tabs(ui.NewSignal("0"), items, tabs.Options{Variant: tabs.Deck, OnReorder: func(string, int) { t.Fatal("cancelled reorder") }})
	}, testkit.WithSize(320, 200), testkit.WithReduceMotion(true))
	x, y, _ := tabCenter(t, h, items[0].Label)
	h.Press(pt(x, y), 0)
	h.MoveTo(pt(313, y))
	h.Advance(700 * time.Millisecond)
	switch cancel {
	case "escape":
		h.Key(0, ui.KeyEscape)
		h.Release(pt(313, y))
	case "release outside":
		h.MoveTo(pt(313, y+60))
		h.Release(pt(313, y+60))
	case "cancel press":
		h.CancelPress()
	}
	h.Advance(time.Second)
	if r := h.MustFind(items[0].Label); r.X < 0 || r.X+r.W > 320 {
		t.Fatalf("selected tab outside viewport after cancel: %v", r)
	}
}

func TestTabsDragCutoffRecoversActivationAndIndicator(t *testing.T) {
	for _, cutoff := range []string{"window_hidden", "reduced_motion", "scroll_out"} {
		t.Run(cutoff, func(t *testing.T) {
			selected := ui.NewSignal("alpha")
			reduced := ui.NewSignal(false)
			scroll := ui.NewScrollState()
			reorders := 0
			h := testkit.New(t, func() {
				ui.ScrollView().TrackScroll(scroll).Style(s.Width(420), s.Height(140)).Children(func() {
					theme.WithReducedMotion(reduced, func() {
						tabs.Tabs(selected, []tabs.Item{
							{ID: "alpha", Label: "Alpha"},
							{ID: "beta", Label: "Beta"},
							{ID: "gamma", Label: "Gamma"},
						}, tabs.Options{
							Variant:   tabs.Line,
							Accent:    s.Palette.Accent,
							OnReorder: func(string, int) { reorders++ },
						})
					})
					ui.Box().Style(s.Height(400), s.NoShrink(true))
				})
			}, testkit.WithSize(440, 160))
			h.SettleFrames(3)

			mark := h.Tokens().Peek().Native.Resolve(s.Palette.Accent)
			triggerCutoff := func() {
				switch cutoff {
				case "window_hidden":
					h.SetWindowHidden(true)
					h.SettleFrames(2)
					h.SetWindowHidden(false)
					h.SettleFrames(2)
				case "reduced_motion":
					reduced.Set(true)
					h.SettleFrames(2)
					reduced.Set(false)
					h.SettleFrames(2)
				case "scroll_out":
					scroll.ScrollTo(0, 320)
					h.SettleFrames(3)
					scroll.ScrollTo(0, 0)
					h.SettleFrames(3)
				}
			}

			// Drag Beta past the lift threshold, then interrupt via cutoff without pointer release.
			bx, by, _ := tabCenter(t, h, "Beta")
			h.Press(pt(bx, by), 0)
			h.MoveTo(pt(bx+30, by))
			h.Frame()
			triggerCutoff()

			// Keyboard Enter and Space must still activate the previously dragged tab.
			h.MustFocus("Beta")
			h.Key(0, ui.KeyEnter)
			h.Frame()
			if selected.Peek() != "beta" {
				t.Fatalf("%s: Enter on previously dragged tab was swallowed, selected=%q", cutoff, selected.Peek())
			}

			selected.Set("alpha")
			h.SettleMotion(time.Second)
			h.MustFocus("Beta")
			h.Key(0, ui.KeySpace)
			h.Frame()
			if selected.Peek() != "beta" {
				t.Fatalf("%s: Space on previously dragged tab was swallowed, selected=%q", cutoff, selected.Peek())
			}

			// Sliding underline indicator animation must still run after cutoff recovery.
			selected.Set("alpha")
			h.SettleMotion(time.Second)
			alphaTab := h.MustAccessByRole(ui.RoleTab, "Alpha")
			gammaTab := h.MustAccessByRole(ui.RoleTab, "Gamma")
			startSpan := indicatorSpan(t, h, alphaTab.Bounds, mark)

			h.MustFocus("Alpha")
			h.Key(0, ui.KeyEnd)
			h.SettleFrames(2)
			midSpan := indicatorSpan(t, h, gammaTab.Bounds, mark)
			if !h.Animating() || midSpan.Min.X <= startSpan.Min.X || midSpan.Max.X >= int(gammaTab.Bounds.X+gammaTab.Bounds.W)-4 {
				t.Fatalf("%s: indicator animation did not resume after cutoff: animating=%v start=%v mid=%v gamma=%v",
					cutoff, h.Animating(), startSpan, midSpan, gammaTab.Bounds)
			}
			h.SettleMotion(time.Second)

			// A late PointerRelease arriving on the tab after cutoff must not mis-activate or reorder.
			selected.Set("alpha")
			h.SettleMotion(time.Second)
			bx, by, _ = tabCenter(t, h, "Beta")
			h.Press(pt(bx, by), 0)
			h.MoveTo(pt(bx+30, by))
			h.Frame()
			triggerCutoff()
			h.Release(pt(bx, by))
			h.SettleFrames(3)
			if reorders != 0 || selected.Peek() != "alpha" {
				t.Fatalf("%s: late release after cutoff mutated state: reorders=%d selected=%q", cutoff, reorders, selected.Peek())
			}

			// Subsequent keyboard activation after the rejected late release still works.
			h.MustFocus("Beta")
			h.Key(0, ui.KeyEnter)
			h.Frame()
			if selected.Peek() != "beta" {
				t.Fatalf("%s: Enter after rejected late release failed, selected=%q", cutoff, selected.Peek())
			}
		})
	}
}
