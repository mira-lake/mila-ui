package reorderlist_test

import (
	"context"
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/reorderlist"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestListPendingItems(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var flat, grouped reorderlist.State
		ready := make(chan struct{})
		key := ui.NewSignal(1)
		h := testkit.New(t, func() {
			items := ui.NewAsync(key.Get, func(ctx context.Context, _ int) ([]reorderlist.Item, error) {
				select {
				case <-ready:
					return []reorderlist.Item{{ID: "one", Title: "First row"}}, nil
				case <-ctx.Done():
					return nil, ctx.Err()
				}
			})
			ui.Column().Children(func() {
				reorderlist.List(&flat, items, reorderlist.Options{EmptyMessage: prop.Str("Waiting")})
				reorderlist.Groups(&grouped, func() []reorderlist.Group {
					return []reorderlist.Group{{ID: "main", Title: "Main group", Items: items.Get()}}
				}, reorderlist.GroupOptions{})
			})
		})
		synctest.Wait()
		h.Frame()
		if !h.HasText("Waiting") || h.HasText("Main group") {
			t.Fatal("pending lists should start empty")
		}
		close(ready)
		synctest.Wait()
		h.Frame()
		if h.HasText("Waiting") || !h.HasText("First row") || !h.HasText("Main group") {
			t.Fatal("lists did not publish the first items")
		}
	})
}

type modelEntry struct {
	id       string
	title    string
	detail   string
	disabled bool
}

func gripCenter(t *testing.T, tt *testkit.Harness, title string, pos, total int) (float32, float32, ui.Rect) {
	t.Helper()
	zh := fmt.Sprintf("%s，第 %d 项（共 %d 项）", title, pos, total)
	if info, ok := tt.AccessByRole(ui.RoleButton, zh); ok {
		b := info.Bounds
		return b.X + b.W/2, b.Y + b.H/2, b
	}
	en := fmt.Sprintf("%s, item %d of %d", title, pos, total)
	if info, ok := tt.AccessByRole(ui.RoleButton, en); ok {
		b := info.Bounds
		return b.X + b.W/2, b.Y + b.H/2, b
	}
	t.Fatalf("missing grip handle for %q at %d/%d", title, pos, total)
	return 0, 0, ui.Rect{}
}

func entryIDs(entries []modelEntry) []string {
	out := make([]string, len(entries))
	for i := range entries {
		out[i] = entries[i].id
	}
	return out
}

func TestNewPressMeasuresGrabOffsetWhenRowBoundsBecomeAvailable(t *testing.T) {
	var state reorderlist.State
	items := ui.NewSignalFunc([]reorderlist.Item{{ID: "a", Title: "Alpha"}, {ID: "b", Title: "Beta"}}, nil)
	tt := testkit.New(t, func() {
		reorderlist.List(&state, items, reorderlist.Options{
			OnReorder: func(reorderlist.Move) {},
		})
	}, testkit.WithSize(560, 420), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	x, _, grip := gripCenter(t, tt, "Alpha", 1, 2)
	firstY := grip.Y + grip.H - 3
	tt.Press(ui.Point{X: x, Y: firstY}, 0)
	tt.Release(ui.Point{X: x, Y: firstY})
	if state.ActiveID() != "" {
		t.Fatalf("first press did not end, active item %q", state.ActiveID())
	}

	// Add a row in the press frame so the new slot has no committed bounds yet.
	items.Set(append(slices.Clone(items.Peek()), reorderlist.Item{ID: "c", Title: "Gamma"}))
	secondY := grip.Y + 3
	tt.Press(ui.Point{X: x, Y: secondY}, 0)
	if state.ActiveID() != "a" || state.Dragging() {
		t.Fatalf("second press did not start on Alpha, active=%q dragging=%v", state.ActiveID(), state.Dragging())
	}
	const travel = 18
	tt.MoveTo(ui.Point{X: x, Y: secondY + travel})
	if !state.Dragging() || state.TargetIndex() != 0 {
		t.Fatalf("expected lifted Alpha in its original slot, dragging=%v target=%d", state.Dragging(), state.TargetIndex())
	}
	_, _, moved := gripCenter(t, tt, "Alpha", 1, 3)
	if delta := moved.Y - grip.Y; delta < travel-2 || delta > travel+2 {
		t.Fatalf("second grab moved the grip by %.1f DIP, want %d", delta, travel)
	}
	tt.Release(ui.Point{X: x, Y: secondY + travel})
}

func TestMoveSliceHelper(t *testing.T) {
	orig := []string{"a", "b", "c", "d"}
	gotForward := reorderlist.MoveSlice(orig, 0, 2)
	if !slices.Equal(gotForward, []string{"b", "c", "a", "d"}) {
		t.Fatalf("MoveSlice forward got %v", gotForward)
	}
	if !slices.Equal(orig, []string{"a", "b", "c", "d"}) {
		t.Fatalf("MoveSlice mutated input slice: %v", orig)
	}
	gotBackward := reorderlist.MoveSlice(gotForward, 3, 1)
	if !slices.Equal(gotBackward, []string{"b", "d", "c", "a"}) {
		t.Fatalf("MoveSlice backward got %v", gotBackward)
	}
	for _, tc := range [][2]int{{1, 1}, {-1, 2}, {0, 9}, {9, 0}} {
		unchanged := reorderlist.MoveSlice(orig, tc[0], tc[1])
		if !slices.Equal(unchanged, orig) {
			t.Fatalf("MoveSlice(%v) mutated order: %v", tc, unchanged)
		}
	}
}

func TestGripOnlyInitiationClickThresholdNeighborDisplacementAndIdleFrames(t *testing.T) {
	var state reorderlist.State
	entries := ui.NewSignalFunc([]modelEntry{
		{id: "first", title: "Primary Profile", detail: "Deep synthesis and architecture"},
		{id: "second", title: "Balanced Profile", detail: "Structured code execution"},
		{id: "third", title: "Fast Profile", detail: "Multimodal long-context analysis"},
		{id: "local", title: "Offline Profile", detail: "Offline low-latency completions"},
	}, nil)
	var moves []reorderlist.Move
	actionClicks := map[string]int{}

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
			itemsFn := func() []reorderlist.Item {
				cur := entries.Get()
				items := make([]reorderlist.Item, len(cur))
				for i, e := range cur {
					id := e.id
					items[i] = reorderlist.Item{
						ID:     id,
						Title:  e.title,
						Detail: e.detail,
						Icon:   icons.Sparkles(),
						Actions: func() {
							button.IconButton("Pin "+id, icons.Zap(), button.Style{
								Variant: button.Quiet,
								Size:    button.Small,
							}).OnClick(func() {
								actionClicks[id]++
							})
						},
					}
				}
				return items
			}
			reorderlist.List(&state, itemsFn, reorderlist.Options{
				Label: prop.Str("Profile priority"),
				OnReorder: func(m reorderlist.Move) {
					moves = append(moves, m)
					entries.Set(reorderlist.MoveSlice(entries.Peek(), m.From, m.To))
				},
			})
		})
	}, testkit.WithSize(560, 420))
	tt.SetLocale("en")

	// 1. Dragging on row body title or inline action button must never initiate reorder.
	titleRect, ok := tt.Find("Primary Profile")
	if !ok {
		t.Fatal("missing title text Primary Profile")
	}
	tt.Press(ui.Point{X: titleRect.X + 20, Y: titleRect.Y + titleRect.H/2}, 0)
	tt.MoveTo(ui.Point{X: titleRect.X + 20, Y: titleRect.Y + 140})
	if state.Dragging() || state.ActiveID() != "" {
		t.Fatalf("dragging body text initiated reorder: dragging=%v active=%q", state.Dragging(), state.ActiveID())
	}
	tt.Release(ui.Point{X: titleRect.X + 20, Y: titleRect.Y + 140})
	if len(moves) != 0 {
		t.Fatalf("body text drag emitted move: %v", moves)
	}

	pinRect, ok := tt.Find("Pin second")
	if !ok {
		t.Fatal("missing inline action button Pin second")
	}
	tt.Press(ui.Point{X: pinRect.X + pinRect.W/2, Y: pinRect.Y + pinRect.H/2}, 0)
	tt.MoveTo(ui.Point{X: pinRect.X + pinRect.W/2, Y: pinRect.Y + 90})
	tt.Release(ui.Point{X: pinRect.X + pinRect.W/2, Y: pinRect.Y + 90})
	if len(moves) != 0 {
		t.Fatalf("action button drag emitted move: %v", moves)
	}
	if err := tt.Click("Pin second"); err != nil {
		t.Fatal(err)
	}
	if actionClicks["second"] != 1 || len(moves) != 0 {
		t.Fatalf("inline action did not stay isolated: clicks=%v moves=%v", actionClicks, moves)
	}

	// 2. Sub-threshold grip press/move (< 4 DIP) lifts subtly while held and settles without OnReorder.
	gx, gy, _ := gripCenter(t, tt, "Primary Profile", 1, 4)
	tt.Press(ui.Point{X: gx, Y: gy}, 0)
	if state.ActiveID() != "first" || state.Dragging() {
		t.Fatalf("unexpected press state before threshold: active=%q dragging=%v", state.ActiveID(), state.Dragging())
	}
	tt.MoveTo(ui.Point{X: gx, Y: gy + 2.5})
	tt.Release(ui.Point{X: gx, Y: gy + 2.5})
	tt.Advance(300 * time.Millisecond)
	if len(moves) != 0 || state.ActiveID() != "" {
		t.Fatalf("sub-threshold grip press emitted move or stuck active: moves=%v active=%q", moves, state.ActiveID())
	}

	// 3. Dragging grip across two neighbors displaces crossed neighbors mid-gesture, tracks grab point, and commits once on release.
	gx0, gy0, g0Before := gripCenter(t, tt, "Primary Profile", 1, 4)
	_, _, g1Before := gripCenter(t, tt, "Balanced Profile", 2, 4)
	_, _, g2Before := gripCenter(t, tt, "Fast Profile", 3, 4)

	tt.Press(ui.Point{X: gx0, Y: gy0}, 0)
	targetY := g2Before.Y + g2Before.H - g0Before.H/2 + 4
	tt.MoveTo(ui.Point{X: gx0, Y: targetY})
	// Steady neighbor animation frames incur Made == 0, Measured == 0.
	tt.AssertBudget("neighbor-spring-pure-paint", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
		tt.Frame()
		tt.Frame()
	})
	tt.Advance(260 * time.Millisecond)

	if !state.Dragging() || state.ActiveID() != "first" || state.TargetIndex() != 2 {
		t.Fatalf("expected active drag targeting slot 2: dragging=%v active=%q target=%d", state.Dragging(), state.ActiveID(), state.TargetIndex())
	}
	// Crossed neighbor ("Balanced Profile", preview position 1/4) must shift upward while held.
	_, _, g1During := gripCenter(t, tt, "Balanced Profile", 1, 4)
	if g1During.Y >= g1Before.Y-16 {
		t.Fatalf("crossed neighbor did not shift upward during drag: before=%v during=%v", g1Before.Y, g1During.Y)
	}
	// Grabbed grip center should track pointer Y closely (1:1 grab point).
	_, dragGripY, _ := gripCenter(t, tt, "Primary Profile", 3, 4)
	if diff := dragGripY - targetY; diff < -3 || diff > 3 {
		t.Fatalf("grab point drifted from pointer: pointerY=%v gripCenterY=%v", targetY, dragGripY)
	}

	tt.Release(ui.Point{X: gx0, Y: targetY})
	tt.Advance(450 * time.Millisecond)

	if len(moves) != 1 || moves[0] != (reorderlist.Move{ID: "first", From: 0, To: 2}) {
		t.Fatalf("unexpected committed moves: %+v", moves)
	}
	if !slices.Equal(entryIDs(entries.Peek()), []string{"second", "third", "first", "local"}) {
		t.Fatalf("unexpected order after drop: %v", entryIDs(entries.Peek()))
	}

	// 4. Dragging out and returning to origin slot emits no OnReorder.
	gxFirst, gyFirst, _ := gripCenter(t, tt, "Primary Profile", 3, 4)
	tt.Press(ui.Point{X: gxFirst, Y: gyFirst}, 0)
	tt.MoveTo(ui.Point{X: gxFirst, Y: gyFirst - 110})
	tt.Advance(120 * time.Millisecond)
	tt.MoveTo(ui.Point{X: gxFirst, Y: gyFirst})
	tt.Release(ui.Point{X: gxFirst, Y: gyFirst})
	tt.Advance(450 * time.Millisecond)
	if len(moves) != 1 {
		t.Fatalf("return-to-origin drag emitted extra move: %+v", moves)
	}

	// 5. Once settled, time advance and post-hover rest request zero extra frames or timers.
	tt.Advance(500 * time.Millisecond)
	tt.Advance(time.Second)
	if tt.FrameRequested() || tt.Animating() || tt.Timers() != 0 {
		t.Fatalf("reorderable list kept scheduling frames while stationary: pending=%v animating=%v timers=%d", tt.FrameRequested(), tt.Animating(), tt.Timers())
	}
	tt.MoveTo(ui.Point{X: 180, Y: 120})
	tt.MoveTo(ui.Point{X: 10, Y: 10})
	tt.Advance(300 * time.Millisecond)
	tt.Advance(time.Second)
	if tt.FrameRequested() || tt.Animating() || tt.Timers() != 0 {
		t.Fatalf("reorderable list kept requesting frames after pointer move: pending=%v animating=%v timers=%d", tt.FrameRequested(), tt.Animating(), tt.Timers())
	}
}

func TestCancelHostDeclineExternalMutationDisableAndUnmountSafety(t *testing.T) {
	var state reorderlist.State
	entries := ui.NewSignalFunc([]modelEntry{
		{id: "one", title: "Step One", detail: "Initial"},
		{id: "two", title: "Step Two", detail: "Secondary"},
		{id: "three", title: "Step Three", detail: "Tertiary"},
	}, nil)
	acceptReorder := true
	mounted := ui.NewSignal(true)
	listDisabled := ui.NewSignal(false)
	var moves []reorderlist.Move

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
			ui.Show(mounted, func() {
				itemsFn := func() []reorderlist.Item {
					cur := entries.Get()
					items := make([]reorderlist.Item, len(cur))
					for i, e := range cur {
						items[i] = reorderlist.Item{
							ID:       e.id,
							Title:    e.title,
							Detail:   e.detail,
							Disabled: e.disabled,
						}
					}
					return items
				}
				reorderlist.List(&state, itemsFn, reorderlist.Options{
					OnReorder: func(m reorderlist.Move) {
						moves = append(moves, m)
						if acceptReorder {
							entries.Set(reorderlist.MoveSlice(entries.Peek(), m.From, m.To))
						}
					},
				}).Disabled(listDisabled)
			})
			ui.Show(func() bool { return !mounted.Get() }, func() {
				ui.Text("unmounted")
			})
		})
	}, testkit.WithSize(480, 340))
	tt.SetLocale("en")

	// 1. Escape cancels active drag without emitting OnReorder even if pointer moves further and releases.
	gx1, gy1, _ := gripCenter(t, tt, "Step One", 1, 3)
	_, gy3, _ := gripCenter(t, tt, "Step Three", 3, 3)
	tt.Press(ui.Point{X: gx1, Y: gy1}, 0)
	tt.MoveTo(ui.Point{X: gx1, Y: gy3})
	if !state.Dragging() {
		t.Fatal("expected drag active before Escape")
	}
	tt.Key(0, ui.KeyEscape)
	if state.Dragging() || state.ActiveID() != "" {
		t.Fatalf("Escape did not clear active drag: dragging=%v active=%q", state.Dragging(), state.ActiveID())
	}
	tt.MoveTo(ui.Point{X: gx1, Y: gy3 + 12})
	tt.Release(ui.Point{X: gx1, Y: gy3 + 12})
	tt.Advance(400 * time.Millisecond)
	if len(moves) != 0 {
		t.Fatalf("Escape-canceled drag still emitted move: %+v", moves)
	}

	// 2. System CancelPress mid-drag aborts cleanly.
	tt.Press(ui.Point{X: gx1, Y: gy1}, 0)
	tt.MoveTo(ui.Point{X: gx1, Y: gy3})
	tt.CancelPress()
	tt.Advance(400 * time.Millisecond)
	if len(moves) != 0 || state.Dragging() {
		t.Fatalf("CancelPress did not abort cleanly: moves=%+v dragging=%v", moves, state.Dragging())
	}

	// 3. Host declines OnReorder: callback fires once, order stays unchanged, card springs back to slot 0, and no move announcement is emitted.
	_ = tt.Announcements()
	acceptReorder = false
	_, _, beforeDecline := gripCenter(t, tt, "Step One", 1, 3)
	tt.Press(ui.Point{X: gx1, Y: gy1}, 0)
	tt.MoveTo(ui.Point{X: gx1, Y: gy3})
	tt.Release(ui.Point{X: gx1, Y: gy3})
	tt.Advance(500 * time.Millisecond)
	if len(moves) != 1 || !slices.Equal(entryIDs(entries.Peek()), []string{"one", "two", "three"}) {
		t.Fatalf("host-declined reorder corrupted state: moves=%+v order=%v", moves, entryIDs(entries.Peek()))
	}
	if anns := tt.Announcements(); len(anns) != 0 {
		t.Fatalf("declined reorder emitted false announcement: %v", anns)
	}
	_, _, afterDecline := gripCenter(t, tt, "Step One", 1, 3)
	if diff := afterDecline.Y - beforeDecline.Y; diff < -1 || diff > 1 {
		t.Fatalf("declined item did not settle back to original Y: before=%v after=%v", beforeDecline.Y, afterDecline.Y)
	}
	acceptReorder = true
	moves = nil

	// 4. External copy update (same IDs in same order) preserves active drag, whereas external order/membership mutation mid-drag aborts.
	gx1, gy1, _ = gripCenter(t, tt, "Step One", 1, 3)
	_, gy2, _ := gripCenter(t, tt, "Step Two", 2, 3)
	tt.Press(ui.Point{X: gx1, Y: gy1}, 0)
	tt.MoveTo(ui.Point{X: gx1, Y: gy2 + 8})
	nextDetail := slices.Clone(entries.Peek())
	nextDetail[1].detail = "Updated live detail"
	entries.Set(nextDetail)
	tt.Frame()
	if !state.Dragging() || state.ActiveID() != "one" {
		t.Fatalf("harmless external detail refresh broke active drag: dragging=%v active=%q", state.Dragging(), state.ActiveID())
	}
	// Host externally inserts an entry mid-drag: in-flight gesture cancels rather than moving wrong slot on release.
	entries.Set(append([]modelEntry{{id: "zero", title: "Step Zero", detail: "Inserted"}}, entries.Peek()...))
	tt.Frame()
	if state.Dragging() {
		t.Fatal("external insertion mid-drag did not cancel stale slot gesture")
	}
	tt.Release(ui.Point{X: gx1, Y: gy2 + 8})
	tt.Advance(350 * time.Millisecond)
	if len(moves) != 0 {
		t.Fatalf("external mid-drag insertion emitted stale move: %+v", moves)
	}

	// 5. Disabling the list or unmounting mid-drag releases cleanly with zero OnReorder.
	gxOne, gyOne, _ := gripCenter(t, tt, "Step One", 2, 4)
	_, gyThree, _ := gripCenter(t, tt, "Step Three", 4, 4)
	tt.Press(ui.Point{X: gxOne, Y: gyOne}, 0)
	tt.MoveTo(ui.Point{X: gxOne, Y: gyThree})
	listDisabled.Set(true)
	tt.Frame()
	tt.Release(ui.Point{X: gxOne, Y: gyThree})
	tt.Advance(300 * time.Millisecond)
	if len(moves) != 0 || state.Dragging() {
		t.Fatalf("disabling list mid-drag emitted move: moves=%+v", moves)
	}
	listDisabled.Set(false)
	tt.Frame()

	gxOne, gyOne, _ = gripCenter(t, tt, "Step One", 2, 4)
	tt.Press(ui.Point{X: gxOne, Y: gyOne}, 0)
	tt.MoveTo(ui.Point{X: gxOne, Y: gyThree})
	mounted.Set(false)
	tt.Frame()
	tt.Release(ui.Point{X: gxOne, Y: gyThree})
	mounted.Set(true)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	if len(moves) != 0 || state.Dragging() || state.ActiveID() != "" {
		t.Fatalf("unmount mid-drag leaked state or emitted move: moves=%+v active=%q", moves, state.ActiveID())
	}
}

func TestKeyboardReorderFocusRetentionStatePreservationAndBoundaries(t *testing.T) {
	var state reorderlist.State
	entries := ui.NewSignalFunc([]modelEntry{
		{id: "alpha", title: "Alpha Command", detail: "Primary"},
		{id: "beta", title: "Beta Command", detail: "Secondary"},
		{id: "gamma", title: "Gamma Command", detail: "Locked", disabled: true},
	}, nil)
	drafts := map[string]*ui.Signal[string]{
		"alpha": ui.NewSignal(""),
		"beta":  ui.NewSignal(""),
		"gamma": ui.NewSignal(""),
	}
	var moves []reorderlist.Move

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
			itemsFn := func() []reorderlist.Item {
				cur := entries.Get()
				items := make([]reorderlist.Item, len(cur))
				for i, e := range cur {
					id := e.id
					items[i] = reorderlist.Item{
						ID:       id,
						Revision: 1,
						Title:    e.title,
						Detail:   e.detail,
						Disabled: e.disabled,
						Actions: func() {
							input.Input(drafts[id], input.Options{
								Label: prop.Str("note " + id),
							}).Style(s.Width(120))
						},
					}
				}
				return items
			}
			reorderlist.List(&state, itemsFn, reorderlist.Options{
				OnReorder: func(m reorderlist.Move) {
					moves = append(moves, m)
					entries.Set(reorderlist.MoveSlice(entries.Peek(), m.From, m.To))
				},
			})
		})
	}, testkit.WithSize(620, 320))
	tt.SetLocale("en")

	// Type draft into alpha's inline input to verify original-ID state + undo survival across moves.
	if err := tt.Click("note alpha"); err != nil {
		t.Fatal(err)
	}
	tt.Type("keep-me")

	// Focus alpha grip at 1/3; Up and Home at top boundary must no-op.
	state.FocusHandle("alpha")
	tt.Frame()
	alphaLabel1 := "Alpha Command, item 1 of 3"
	if !tt.Focused(alphaLabel1) {
		t.Fatalf("FocusHandle did not focus alpha grip at 1/3")
	}
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyHome)
	tt.Advance(250 * time.Millisecond)
	if len(moves) != 0 {
		t.Fatalf("top-boundary Up/Home emitted move: %+v", moves)
	}

	// ArrowDown moves alpha 0 -> 1, announces new 1-based position, and retains focus on alpha's grip.
	_ = tt.Announcements()
	tt.Key(0, ui.KeyDown)
	tt.Advance(350 * time.Millisecond)
	if len(moves) != 1 || moves[0] != (reorderlist.Move{ID: "alpha", From: 0, To: 1}) {
		t.Fatalf("ArrowDown unexpected move: %+v", moves)
	}
	alphaLabel2 := "Alpha Command, item 2 of 3"
	if !tt.Focused(alphaLabel2) {
		t.Fatalf("focus did not stay on moved alpha grip: order=%v", entryIDs(entries.Peek()))
	}
	anns := tt.Announcements()
	if len(anns) == 0 || !strings.Contains(anns[0], "Alpha Command") || !strings.Contains(anns[0], "2") {
		t.Fatalf("expected live move announcement for Alpha Command -> 2, got %v", anns)
	}

	// End moves alpha 1 -> 2 (bottom boundary); another Down or End at bottom must no-op.
	tt.Key(0, ui.KeyEnd)
	tt.Advance(350 * time.Millisecond)
	alphaLabel3 := "Alpha Command, item 3 of 3"
	if !slices.Equal(entryIDs(entries.Peek()), []string{"beta", "gamma", "alpha"}) || !tt.Focused(alphaLabel3) {
		t.Fatalf("End move failed or lost focus: order=%v", entryIDs(entries.Peek()))
	}
	prevMoves := len(moves)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnd)
	tt.Advance(250 * time.Millisecond)
	if len(moves) != prevMoves {
		t.Fatalf("bottom-boundary Down/End emitted move: %+v", moves)
	}

	// Home returns alpha 2 -> 0; verify inline draft and native undo stack stayed bound to "alpha".
	tt.Key(0, ui.KeyHome)
	tt.Advance(350 * time.Millisecond)
	if !slices.Equal(entryIDs(entries.Peek()), []string{"alpha", "beta", "gamma"}) || !tt.Focused(alphaLabel1) {
		t.Fatalf("Home move failed or lost focus: order=%v", entryIDs(entries.Peek()))
	}
	if drafts["alpha"].Peek() != "keep-me" || drafts["beta"].Peek() != "" {
		t.Fatalf("item child state drifted across reorders: alpha=%q beta=%q", drafts["alpha"].Peek(), drafts["beta"].Peek())
	}
	if err := tt.Click("note alpha"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	if drafts["alpha"].Peek() != "" {
		t.Fatalf("native undo history lost on reordered item: got %q", drafts["alpha"].Peek())
	}

	// Disabled item ("gamma") grip handle cannot initiate pointer drag.
	gxGamma, gyGamma, _ := gripCenter(t, tt, "Gamma Command", 3, 3)
	prevMoves = len(moves)
	tt.Press(ui.Point{X: gxGamma, Y: gyGamma}, 0)
	tt.MoveTo(ui.Point{X: gxGamma, Y: gyGamma - 120})
	tt.Release(ui.Point{X: gxGamma, Y: gyGamma - 120})
	tt.Advance(300 * time.Millisecond)
	if len(moves) != prevMoves || state.Dragging() {
		t.Fatalf("disabled row grip initiated move: moves=%+v", moves)
	}
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("keyboard reorder left pending frames after settle")
	}
}

func TestEmptySingleItemBoundedEdgeAutoScrollWrapAndReduceMotion(t *testing.T) {
	// 1. Empty and single-item boundary states.
	var emptyState, singleState reorderlist.State
	singleMoves := 0
	ttBoundary := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(12), s.Gap(12)).Children(func() {
			reorderlist.List(&emptyState, []reorderlist.Item(nil), reorderlist.Options{
				EmptyMessage: prop.Str("Custom empty queue"),
			})
			reorderlist.List(&singleState, []reorderlist.Item{
				{ID: "solo", Title: "Solo Profile", Detail: "Only option"},
			}, reorderlist.Options{
				OnReorder: func(reorderlist.Move) { singleMoves++ },
			})
		})
	}, testkit.WithSize(420, 260))
	ttBoundary.SetLocale("en")
	if !ttBoundary.HasText("Custom empty queue") || !ttBoundary.HasText("Solo Profile") || !ttBoundary.HasText("01") {
		t.Fatalf("missing empty or single-item texts: %v", ttBoundary.Texts())
	}
	gxSolo, gySolo, _ := gripCenter(t, ttBoundary, "Solo Profile", 1, 1)
	ttBoundary.Press(ui.Point{X: gxSolo, Y: gySolo}, 0)
	ttBoundary.MoveTo(ui.Point{X: gxSolo, Y: gySolo + 50})
	ttBoundary.Release(ui.Point{X: gxSolo, Y: gySolo + 50})
	if singleMoves != 0 {
		t.Fatalf("single-item list emitted OnReorder: %d", singleMoves)
	}

	// 2. Bounded viewport normal wheel scroll + grip-drag edge auto-scroll + immediate stop on release.
	var scrollState reorderlist.State
	initOrder := make([]modelEntry, 9)
	for i := range initOrder {
		initOrder[i] = modelEntry{
			id:     fmt.Sprintf("cmd-%d", i),
			title:  fmt.Sprintf("Quick Command %d with extended description for narrow width", i),
			detail: " wraps cleanly across narrow containers without hijacking scroll",
		}
	}
	order := ui.NewSignalFunc(initOrder, nil)
	scrollMoves := 0
	ttScroll := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(12)).Children(func() {
			itemsFn := func() []reorderlist.Item {
				cur := order.Get()
				items := make([]reorderlist.Item, len(cur))
				for i, e := range cur {
					items[i] = reorderlist.Item{
						ID:     e.id,
						Title:  e.title,
						Detail: e.detail,
					}
				}
				return items
			}
			reorderlist.List(&scrollState, itemsFn, reorderlist.Options{
				MaxHeight: 210,
				Wrap:      true,
				OnReorder: func(m reorderlist.Move) {
					scrollMoves++
					order.Set(reorderlist.MoveSlice(order.Peek(), m.From, m.To))
				},
			})
		})
	}, testkit.WithAlwaysShowScrollbars(), testkit.WithSize(300, 280), testkit.WithReduceMotion(true))
	ttScroll.SetLocale("en")

	// Wheel scrolling over row body scrolls viewport normally without starting drag.
	_, gyFirstBefore, _ := gripCenter(t, ttScroll, order.Peek()[0].title, 1, 9)
	ttScroll.Scroll(ui.Point{X: 160, Y: 100}, 0, 80)
	ttScroll.Frame()
	_, gyFirstScrolled, _ := gripCenter(t, ttScroll, order.Peek()[0].title, 1, 9)
	if gyFirstScrolled >= gyFirstBefore-60 || scrollState.Dragging() || scrollMoves != 0 {
		t.Fatalf("body scroll failed or triggered drag: before=%v after=%v dragging=%v", gyFirstBefore, gyFirstScrolled, scrollState.Dragging())
	}
	// Scroll back to top and drag item 0 near bottom edge of the 210 DIP viewport to trigger bounded auto-scroll.
	ttScroll.Scroll(ui.Point{X: 160, Y: 100}, 0, -200)
	ttScroll.Frame()
	gx0, gy0, _ := gripCenter(t, ttScroll, order.Peek()[0].title, 1, 9)
	ttScroll.Press(ui.Point{X: gx0, Y: gy0}, 0)
	ttScroll.MoveTo(ui.Point{X: gx0, Y: 212})
	ttScroll.Advance(650 * time.Millisecond)
	ttScroll.MoveTo(ui.Point{X: gx0, Y: 214})
	ttScroll.Release(ui.Point{X: gx0, Y: 214})
	ttScroll.Frame()

	movedIdx := slices.IndexFunc(order.Peek(), func(e modelEntry) bool { return e.id == "cmd-0" })
	if movedIdx < 3 {
		t.Fatalf("bounded edge auto-scroll did not advance cmd-0 into lower overflowed slots: movedIdx=%d", movedIdx)
	}
	if ttScroll.FrameRequested() || ttScroll.Animating() || ttScroll.Timers() != 0 {
		t.Fatal("ReduceMotion + bounded auto-scroll left pending frames or timers after release")
	}

	// 3. Narrow container (<440 DIP) with Trailing tags and inline Actions stacks accessories onto a secondary shelf.
	var narrowState reorderlist.State
	narrowEntries := ui.NewSignalFunc([]modelEntry{
		{id: "rev", title: "Review staged diff", detail: "Inspect architecture risks"},
		{id: "sec", title: "Run security guardrails", detail: "Scan secrets before push"},
	}, nil)
	ttNarrow := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(12)).Children(func() {
			itemsFn := func() []reorderlist.Item {
				cur := narrowEntries.Get()
				items := make([]reorderlist.Item, len(cur))
				for i, e := range cur {
					id := e.id
					items[i] = reorderlist.Item{
						ID:     id,
						Title:  e.title,
						Detail: e.detail,
						Trailing: func() {
							ui.Text("Pinned")
							ui.Text("⌘⇧G")
						},
						Actions: func() {
							button.IconButton("Remove "+id, icons.X(), button.Style{
								Variant: button.Quiet,
								Size:    button.Small,
							})
						},
					}
				}
				return items
			}
			reorderlist.List(&narrowState, itemsFn, reorderlist.Options{
				OnReorder: func(m reorderlist.Move) {
					narrowEntries.Set(reorderlist.MoveSlice(narrowEntries.Peek(), m.From, m.To))
				},
			})
		})
	}, testkit.WithSize(320, 320))
	ttNarrow.SetLocale("en")

	ttNarrow.Advance(100 * time.Millisecond)
	titleRect, ok := ttNarrow.Find("Review staged diff")
	if !ok {
		t.Fatal("missing narrow row title")
	}
	removeRect, ok := ttNarrow.Find("Remove rev")
	if !ok {
		t.Fatal("missing narrow row action button")
	}
	if titleRect.W < 120 {
		t.Fatalf("narrow container crushed primary title width: got %v DIP", titleRect.W)
	}
	if removeRect.Y <= titleRect.Y+8 {
		t.Fatalf("expected narrow accessory shelf to stack below primary title: titleY=%v actionY=%v", titleRect.Y, removeRect.Y)
	}
	gxRev, gyRev, _ := gripCenter(t, ttNarrow, "Review staged diff", 1, 2)
	_, gySec, secGrip := gripCenter(t, ttNarrow, "Run security guardrails", 2, 2)
	ttNarrow.Press(ui.Point{X: gxRev, Y: gyRev}, 0)
	ttNarrow.MoveTo(ui.Point{X: gxRev, Y: gySec + secGrip.H})
	ttNarrow.Release(ui.Point{X: gxRev, Y: gySec + secGrip.H})
	ttNarrow.Advance(450 * time.Millisecond)
	if !slices.Equal(entryIDs(narrowEntries.Peek()), []string{"sec", "rev"}) {
		t.Fatalf("narrow stacked drag reorder failed: got %v", entryIDs(narrowEntries.Peek()))
	}
	ttNarrow.Advance(time.Second)
	if ttNarrow.FrameRequested() || ttNarrow.Animating() || ttNarrow.Timers() != 0 {
		t.Fatalf("narrow stacked list kept scheduling frames while stationary")
	}
}

func TestVariableHeightNeighborPreviewAndFastMidSpringReleaseContinuity(t *testing.T) {
	var state reorderlist.State
	entries := ui.NewSignalFunc([]modelEntry{
		{
			id:     "tall",
			title:  "Tall Multi-Line Entry With Extensive Architectural Context Across Narrow Width",
			detail: "Wraps across multiple lines so its height significantly exceeds compact single-line sibling entries below it.",
		},
		{id: "short1", title: "Short Alpha", detail: "Brief"},
		{id: "short2", title: "Short Beta", detail: "Brief"},
	}, nil)

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(340), s.Padding(8)).Children(func() {
			itemsFn := func() []reorderlist.Item {
				cur := entries.Get()
				items := make([]reorderlist.Item, len(cur))
				for i, e := range cur {
					items[i] = reorderlist.Item{
						ID:     e.id,
						Title:  e.title,
						Detail: e.detail,
					}
				}
				return items
			}
			reorderlist.List(&state, itemsFn, reorderlist.Options{
				Wrap: true,
				OnReorder: func(m reorderlist.Move) {
					entries.Set(reorderlist.MoveSlice(entries.Peek(), m.From, m.To))
				},
			})
		})
	}, testkit.WithSize(420, 460))
	tt.SetLocale("en")
	tt.Advance(50 * time.Millisecond)

	// 1. Tall-Short-Short dragged 0 -> 2: once neighbor springs settle in preview, both Short Alpha and Short Beta
	// occupy the exact Y coordinates they will hold in the post-drop [short1, short2, tall] layout.
	gxTall, gyTall, gTall := gripCenter(t, tt, entries.Peek()[0].title, 1, 3)
	_, _, gShort2Before := gripCenter(t, tt, "Short Beta", 3, 3)
	targetY := gShort2Before.Y + gShort2Before.H - gTall.H/2 + 6
	tt.Press(ui.Point{X: gxTall, Y: gyTall}, 0)
	tt.MoveTo(ui.Point{X: gxTall, Y: targetY})
	tt.Advance(320 * time.Millisecond)

	_, _, gShort1Preview := gripCenter(t, tt, "Short Alpha", 1, 3)
	_, _, gShort2Preview := gripCenter(t, tt, "Short Beta", 2, 3)
	tt.Release(ui.Point{X: gxTall, Y: targetY})
	tt.Advance(450 * time.Millisecond)

	if !slices.Equal(entryIDs(entries.Peek()), []string{"short1", "short2", "tall"}) {
		t.Fatalf("unexpected order after heterogeneous drag: %v", entryIDs(entries.Peek()))
	}
	_, _, gShort1After := gripCenter(t, tt, "Short Alpha", 1, 3)
	_, _, gShort2After := gripCenter(t, tt, "Short Beta", 2, 3)
	if diff := gShort1Preview.Y - gShort1After.Y; diff < -1.5 || diff > 1.5 {
		t.Fatalf("Short Alpha preview Y (%v) mismatched final layout Y (%v)", gShort1Preview.Y, gShort1After.Y)
	}
	if diff := gShort2Preview.Y - gShort2After.Y; diff < -1.5 || diff > 1.5 {
		t.Fatalf("Short Beta preview Y (%v) mismatched final layout Y (%v)", gShort2Preview.Y, gShort2After.Y)
	}

	// 2. Fast flick-release mid-spring: accepted drop preserves continuous neighbor visual Y without snapping.
	gx0, gy0, _ := gripCenter(t, tt, "Short Alpha", 1, 3)
	_, gy2, g2 := gripCenter(t, tt, entries.Peek()[2].title, 3, 3)
	tt.Press(ui.Point{X: gx0, Y: gy0}, 0)
	tt.MoveTo(ui.Point{X: gx0, Y: gy2 + g2.H/2})
	tt.Advance(35 * time.Millisecond)

	_, midSpringYBeforeRelease, _ := gripCenter(t, tt, "Short Beta", 1, 3)
	tt.Release(ui.Point{X: gx0, Y: gy2 + g2.H/2})
	_, immediatePostCommitY, _ := gripCenter(t, tt, "Short Beta", 1, 3)
	if jump := immediatePostCommitY - midSpringYBeforeRelease; jump < -6 || jump > 6 {
		t.Fatalf("in-flight neighbor snapped discontinuously on fast accepted release: beforeRelease=%v immediatePostCommit=%v (jump=%v)", midSpringYBeforeRelease, immediatePostCommitY, jump)
	}

	// 3. Re-grabbing while settle springs are still in flight tracks smoothly and settles cleanly.
	tt.Advance(25 * time.Millisecond)
	gxRegrab, gyRegrab, _ := gripCenter(t, tt, "Short Beta", 1, 3)
	tt.Press(ui.Point{X: gxRegrab, Y: gyRegrab}, 0)
	tt.MoveTo(ui.Point{X: gxRegrab, Y: gyRegrab + 75})
	tt.Advance(40 * time.Millisecond)
	tt.Release(ui.Point{X: gxRegrab, Y: gyRegrab + 75})
	tt.Advance(550 * time.Millisecond)
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("fast flick-release + mid-settle re-grab left pending animation frames")
	}
}

func TestDirectStateCancelActiveItemDisableNarrowConstrainedContainerAndAutoScrollRate(t *testing.T) {
	// 1. Direct State.Cancel() (sub-threshold & lifted) + active item becoming Disabled mid-drag.
	var state reorderlist.State
	entries := ui.NewSignalFunc([]modelEntry{
		{id: "a", title: "Item A"},
		{id: "b", title: "Item B"},
		{id: "c", title: "Item C"},
	}, nil)
	moves := 0
	boxW := ui.NewSignal[float32](300)
	tt := testkit.New(t, func() {
		ui.Box().Style(s.Dynamic(func() s.Attr { return s.Width(boxW.Get()) })).Children(func() {
			itemsFn := func() []reorderlist.Item {
				cur := entries.Get()
				items := make([]reorderlist.Item, len(cur))
				for i, e := range cur {
					items[i] = reorderlist.Item{
						ID:       e.id,
						Title:    e.title,
						Disabled: e.disabled,
					}
				}
				return items
			}
			reorderlist.List(&state, itemsFn, reorderlist.Options{
				OnReorder: func(m reorderlist.Move) {
					moves++
					entries.Set(reorderlist.MoveSlice(entries.Peek(), m.From, m.To))
				},
			})
		})
	}, testkit.WithSize(800, 420))
	tt.SetLocale("en")

	// Constrained 300 DIP parent inside 800 DIP window adopts 36x36 compact grip after initial measurement,
	// and respects <440 enter / >468 exit hysteresis across container resizes.
	tt.Frame()
	_, _, gNarrow := gripCenter(t, tt, "Item A", 1, 3)
	if gNarrow.W != 36 {
		t.Fatalf("narrow constrained container without accessories kept desktop grip width=%v, want 36", gNarrow.W)
	}
	boxW.Set(455) // Inside [440, 468] hysteresis dead-band -> stays narrow (36)
	tt.Frame()
	tt.Frame()
	_, _, gBand := gripCenter(t, tt, "Item A", 1, 3)
	if gBand.W != 36 {
		t.Fatalf("hysteresis dead-band 455 DIP exited narrow mode prematurely: grip width=%v, want 36", gBand.W)
	}
	boxW.Set(480) // > 468 -> exits narrow mode (40)
	tt.Frame()
	tt.Frame()
	_, _, gWide := gripCenter(t, tt, "Item A", 1, 3)
	if gWide.W != 40 {
		t.Fatalf("width 480 DIP (>468) did not exit narrow mode: grip width=%v, want 40", gWide.W)
	}

	// Sub-threshold State.Cancel()
	gxA, gyA, _ := gripCenter(t, tt, "Item A", 1, 3)
	_, gyC, _ := gripCenter(t, tt, "Item C", 3, 3)
	tt.Press(ui.Point{X: gxA, Y: gyA}, 0)
	state.Cancel()
	tt.MoveTo(ui.Point{X: gxA, Y: gyC})
	tt.Release(ui.Point{X: gxA, Y: gyC})
	if moves != 0 || state.Dragging() {
		t.Fatalf("sub-threshold State.Cancel() still allowed drag/move: moves=%d dragging=%v", moves, state.Dragging())
	}

	// Lifted State.Cancel()
	tt.Press(ui.Point{X: gxA, Y: gyA}, 0)
	tt.MoveTo(ui.Point{X: gxA, Y: gyC})
	if !state.Dragging() {
		t.Fatal("expected active drag before lifted State.Cancel()")
	}
	state.Cancel()
	tt.Frame()
	tt.Release(ui.Point{X: gxA, Y: gyC})
	tt.Advance(350 * time.Millisecond)
	if moves != 0 || state.Dragging() {
		t.Fatalf("lifted State.Cancel() emitted move: moves=%d", moves)
	}

	// Active item itself flips Item.Disabled = true mid-drag
	tt.Press(ui.Point{X: gxA, Y: gyA}, 0)
	tt.MoveTo(ui.Point{X: gxA, Y: gyC})
	disNext := slices.Clone(entries.Peek())
	disNext[0].disabled = true
	entries.Set(disNext)
	tt.Frame()
	if state.Dragging() {
		t.Fatal("disabling active item mid-drag did not cancel drag")
	}
	tt.Release(ui.Point{X: gxA, Y: gyC})
	enNext := slices.Clone(entries.Peek())
	enNext[0].disabled = false
	entries.Set(enNext)
	tt.Advance(350 * time.Millisecond)
	if moves != 0 {
		t.Fatalf("mid-drag active item disable emitted move: %d", moves)
	}

	// 2. Bounded auto-scroll dt velocity cap (<= 420 DIP/s) and immediate stop on leaving edge zone.
	var scrollState reorderlist.State
	many := make([]reorderlist.Item, 20)
	for i := range many {
		many[i] = reorderlist.Item{ID: fmt.Sprintf("r-%d", i), Title: fmt.Sprintf("Row %02d", i)}
	}
	ttRate := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(10)).Children(func() {
			reorderlist.List(&scrollState, many, reorderlist.Options{
				Height:    220,
				OnReorder: func(reorderlist.Move) {},
			})
		})
	}, testkit.WithAlwaysShowScrollbars(), testkit.WithSize(420, 300), testkit.WithReduceMotion(true))
	ttRate.SetLocale("en")
	sx0, sy0, _ := gripCenter(t, ttRate, "Row 00", 1, 20)
	_, beforeRow18Y, _ := gripCenter(t, ttRate, "Row 18", 19, 20)
	ttRate.Press(ui.Point{X: sx0, Y: sy0}, 0)
	ttRate.MoveTo(ui.Point{X: sx0, Y: 228}) // Bottom edge of 10..230 viewport -> max speed (420 DIP/s)
	ttRate.Advance(500 * time.Millisecond)
	_, afterRow18Y, _ := gripCenter(t, ttRate, "Row 18", 19, 20)
	scrolled := beforeRow18Y - afterRow18Y
	// Over 0.5s (+ initial tick), 420 DIP/s scrolls ~210-220 DIP.
	if scrolled < 150 || scrolled > 240 {
		t.Fatalf("auto-scroll distance over 500ms out of <=420 DIP/s contract: got %v DIP", scrolled)
	}
	// Move pointer back to viewport center (outside 44 DIP edge zone) -> auto-scroll stops immediately.
	ttRate.MoveTo(ui.Point{X: sx0, Y: 120})
	ttRate.Advance(50 * time.Millisecond)
	_, pausedRow18Y, _ := gripCenter(t, ttRate, "Row 18", 19, 20)
	ttRate.Advance(300 * time.Millisecond)
	_, stillPausedRow18Y, _ := gripCenter(t, ttRate, "Row 18", 19, 20)
	if abs := stillPausedRow18Y - pausedRow18Y; abs < -.5 || abs > .5 {
		t.Fatalf("auto-scroll kept moving after leaving edge zone: %v -> %v", pausedRow18Y, stillPausedRow18Y)
	}
	ttRate.Release(ui.Point{X: sx0, Y: 120})
	ttRate.Frame()
	if ttRate.FrameRequested() || ttRate.Animating() || ttRate.Timers() != 0 {
		t.Fatal("auto-scroll left pending frames or timers after release")
	}
}

func TestFocusHandleWaitsForAnEnabledGrip(t *testing.T) {
	for _, start := range []string{"empty", "missing", "disabled", "blocked"} {
		t.Run(start, func(t *testing.T) {
			var state reorderlist.State
			ready := ui.NewSignal(false)
			tt := testkit.New(t, func() {
				itemsFn := func() []reorderlist.Item {
					isReady := ready.Get()
					items := []reorderlist.Item{{ID: "a", Title: "Alpha"}, {ID: "b", Title: "Beta"}}
					if !isReady {
						switch start {
						case "empty":
							return nil
						case "missing":
							items[1] = reorderlist.Item{ID: "c", Title: "Gamma"}
						case "disabled":
							items[1].Disabled = true
						}
					}
					return items
				}
				reorderlist.List(&state, itemsFn, reorderlist.Options{
					OnReorder: func(reorderlist.Move) {},
					CanMove:   func(m reorderlist.Move) bool { return ready.Peek() || start != "blocked" || m.ID != "b" },
				})
			}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			state.FocusHandle("b")
			tt.Frame()
			ready.Set(true)
			tt.Frame()
			tt.Frame()
			if !tt.Focused("Beta, item 2 of 2") {
				t.Fatal("focus request was lost before Beta had an enabled grip")
			}
		})
	}
}

func TestNativeWindowHideCancelsLiftedReorder(t *testing.T) {
	var state reorderlist.State
	items := []reorderlist.Item{{ID: "a", Title: "Alpha"}, {ID: "b", Title: "Beta"}, {ID: "c", Title: "Gamma"}}
	var moves []reorderlist.Move
	tt := testkit.New(t, func() {
		reorderlist.List(&state, items, reorderlist.Options{
			OnReorder: func(m reorderlist.Move) { moves = append(moves, m) },
		})
	}, testkit.WithSize(600, 440), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	x, y, _ := gripCenter(t, tt, "Alpha", 1, 3)
	_, bottom, _ := gripCenter(t, tt, "Gamma", 3, 3)
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.MoveTo(ui.Point{X: x, Y: bottom})
	if !state.Dragging() {
		t.Fatal("drag did not lift")
	}
	tt.SetWindowHidden(true)
	tt.Frame()
	if state.Dragging() || state.ActiveID() != "" {
		t.Error("native window hide left the drag active")
	}
	tt.SetWindowHidden(false)
	tt.Frame()
	tt.Release(ui.Point{X: x, Y: bottom})
	if len(moves) != 0 {
		t.Fatalf("release after hide committed a move: %v", moves)
	}
}

func TestDisablingListUntilNextBuildCancelsPress(t *testing.T) {
	var state reorderlist.State
	disabled := ui.NewSignal(false)
	items := []reorderlist.Item{{ID: "a", Title: "Alpha"}, {ID: "b", Title: "Beta"}, {ID: "c", Title: "Gamma"}}
	var moves []reorderlist.Move
	tt := testkit.New(t, func() {
		reorderlist.List(&state, items, reorderlist.Options{
			OnReorder: func(m reorderlist.Move) { moves = append(moves, m) },
		}).Disabled(disabled)
	}, testkit.WithSize(600, 440), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	x, y, _ := gripCenter(t, tt, "Alpha", 1, 3)
	_, middle, _ := gripCenter(t, tt, "Beta", 2, 3)
	_, bottom, _ := gripCenter(t, tt, "Gamma", 3, 3)
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.MoveTo(ui.Point{X: x, Y: middle})
	if !state.Dragging() {
		t.Fatal("drag did not lift")
	}
	disabled.Set(true)
	tt.Frame()
	disabled.Set(false)
	tt.Frame()
	tt.MoveTo(ui.Point{X: x, Y: bottom})
	if state.Dragging() || state.ActiveID() != "" {
		t.Error("re-enabling the list resurrected the original press")
	}
	tt.Release(ui.Point{X: x, Y: bottom})
	if len(moves) != 0 {
		t.Fatalf("release of canceled press = %v", moves)
	}
}

func TestReleaseOutsideWindowCancelsDrag(t *testing.T) {
	var state reorderlist.State
	items := []reorderlist.Item{{ID: "a", Title: "Alpha"}, {ID: "b", Title: "Beta"}, {ID: "c", Title: "Gamma"}}
	var moves []reorderlist.Move
	tt := testkit.New(t, func() {
		reorderlist.List(&state, items, reorderlist.Options{
			OnReorder: func(m reorderlist.Move) { moves = append(moves, m) },
		})
	}, testkit.WithSize(600, 440), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	x, y, _ := gripCenter(t, tt, "Alpha", 1, 3)
	_, bottom, _ := gripCenter(t, tt, "Gamma", 3, 3)
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.MoveTo(ui.Point{X: x, Y: bottom})
	if state.TargetIndex() != 2 {
		t.Fatal("drag did not preview the last slot")
	}
	tt.MoveTo(ui.Point{X: -20, Y: bottom})
	tt.Release(ui.Point{X: -20, Y: bottom})
	if state.Dragging() || len(moves) != 0 {
		t.Fatalf("releasing outside the window did not cancel: moves=%v dragging=%v", moves, state.Dragging())
	}
}

func TestAncestorDisableCancelsCapturedReorder(t *testing.T) {
	for _, wholeRow := range []bool{false, true} {
		for _, reenable := range []bool{false, true} {
			for _, outside := range []bool{false, true} {
				t.Run(fmt.Sprintf("row=%t/reenable=%t/outside=%t", wholeRow, reenable, outside), func(t *testing.T) {
					var state reorderlist.State
					disabled := ui.NewSignal(false)
					moves := 0
					items := []reorderlist.Item{{ID: "a", Title: "Alpha"}, {ID: "b", Title: "Beta"}, {ID: "c", Title: "Gamma"}}
					o := reorderlist.Options{OnReorder: func(reorderlist.Move) { moves++ }}
					if wholeRow {
						o.DragHandle = reorderlist.HandleRow
					}
					tt := testkit.New(t, func() {
						ui.Column().Style(s.Size(s.Fill)).Disabled(disabled).Children(func() {
							reorderlist.List(&state, items, o)
						})
					}, testkit.WithSize(600, 440), testkit.WithReduceMotion(true))
					tt.SetLocale("en")
					x, y, _ := gripCenter(t, tt, "Alpha", 1, 3)
					_, middle, _ := gripCenter(t, tt, "Beta", 2, 3)
					_, bottom, _ := gripCenter(t, tt, "Gamma", 3, 3)
					if wholeRow {
						label, _ := tt.Find("Alpha")
						x = label.X + 5
					}
					tt.Press(ui.Point{X: x, Y: y}, 0)
					tt.MoveTo(ui.Point{X: x, Y: middle})
					if !state.Dragging() {
						t.Fatal("drag did not lift")
					}
					disabled.Set(true)
					tt.Frame()
					tt.Frame()
					if reenable {
						disabled.Set(false)
						tt.Frame()
						tt.Frame()
					}
					tt.MoveTo(ui.Point{X: x, Y: bottom})
					if state.Dragging() || state.ActiveID() != "" {
						t.Error("ancestor disable left the captured gesture active")
					}
					if outside {
						x = -20
						tt.MoveTo(ui.Point{X: x, Y: bottom})
					}
					tt.Release(ui.Point{X: x, Y: bottom})
					if moves != 0 {
						t.Fatalf("canceled press emitted %d moves", moves)
					}
				})
			}
		}
	}
}

func TestResponsiveAccessoriesUseUnscaledWidth(t *testing.T) {
	for _, tc := range []struct {
		width, scale float32
		stacked      bool
	}{{430, 1.2, true}, {480, .85, false}} {
		t.Run(fmt.Sprint(tc.width), func(t *testing.T) {
			var state reorderlist.State
			scaleSig := ui.NewSignal[float32](1)
			tt := testkit.New(t, func() {
				ui.Column().Style(
					s.Width(tc.width),
					s.Origin(0, 0),
					s.Dynamic(func() s.Attr { return s.Scale(scaleSig.Get()) }),
				).Children(func() {
					reorderlist.List(&state, []reorderlist.Item{{ID: "a", Title: "Alpha", Trailing: func() {
						ui.Text("Accessory")
					}}}, reorderlist.Options{})
				})
			}, testkit.WithSize(650, 440), testkit.WithReduceMotion(true))
			for _, sc := range []float32{1, tc.scale} {
				scaleSig.Set(sc)
				tt.Frame()
				tt.Frame()
				title, titleOK := tt.Find("Alpha")
				accessory, accessoryOK := tt.Find("Accessory")
				if !titleOK || !accessoryOK || (accessory.Y > title.Y+title.H) != tc.stacked {
					t.Fatalf("width %v at scale %v: title=%+v accessory=%+v, want stacked=%t", tc.width, sc, title, accessory, tc.stacked)
				}
			}
		})
	}
}

func TestGripInsetMirrorsWithDirection(t *testing.T) {
	var state reorderlist.State
	items := []reorderlist.Item{{ID: "a", Title: "Alpha"}, {ID: "b", Title: "Beta"}}
	tt := testkit.New(t, func() {
		reorderlist.List(&state, items, reorderlist.Options{OnReorder: func(reorderlist.Move) {}}).Style(s.Width(320))
	}, testkit.WithSize(320, 240), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	lx, _, _ := gripCenter(t, tt, "Alpha", 1, 2)
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	rx, _, _ := gripCenter(t, tt, "Alpha", 1, 2)
	if diff := lx + rx - 320; diff < -1 || diff > 1 {
		t.Fatalf("grip centers %.1f and %.1f are asymmetric", lx, rx)
	}
}

func TestKeyboardMoveSyncsOrdinalWithRowMotion(t *testing.T) {
	var state reorderlist.State
	items := ui.NewSignalFunc([]reorderlist.Item{
		{ID: "a", Title: "Alpha"},
		{ID: "b", Title: "Beta"},
		{ID: "c", Title: "Gamma"},
	}, nil)
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
			reorderlist.List(&state, items, reorderlist.Options{
				OnReorder: func(m reorderlist.Move) {
					items.Set(reorderlist.MoveSlice(items.Peek(), m.From, m.To))
				},
			})
		})
	}, testkit.WithSize(520, 360), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")

	alpha0, ok := tt.Find("Alpha")
	if !ok {
		t.Fatal("missing Alpha")
	}
	beta0, ok := tt.Find("Beta")
	if !ok {
		t.Fatal("missing Beta")
	}
	ord01Before, ok := tt.Find("01")
	if !ok {
		t.Fatal("missing initial 01 ordinal")
	}
	ord02Before, ok := tt.Find("02")
	if !ok {
		t.Fatal("missing initial 02 ordinal")
	}
	if math.Abs(float64(ord01Before.Y-alpha0.Y)) > 20 {
		t.Fatalf("initial 01 (%+v) not aligned with Alpha (%+v)", ord01Before, alpha0)
	}
	cropBytes := func(r ui.Rect) []byte {
		img := tt.Image()
		x0, y0 := int(r.X)-2, int(r.Y)-2
		x1, y1 := int(r.X+r.W)+2, int(r.Y+r.H)+2
		out := make([]byte, 0, max(0, (x1-x0)*(y1-y0)*4))
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				p := img.RGBAAt(x, y)
				out = append(out, p.R, p.G, p.B, p.A)
			}
		}
		return out
	}
	before01Pix := cropBytes(ord01Before)
	before02Pix := cropBytes(ord02Before)
	if string(before01Pix) == string(before02Pix) {
		t.Fatal("baseline 01 and 02 ordinal crops should differ")
	}

	state.FocusHandle("a")
	tt.Frame()
	tt.Key(0, ui.KeyDown)

	// At t=0 of the synchronized launch frame, Alpha is still seated at its prior
	// slot Y and its painted ordinal still shows "01" (not already snapped to "02").
	alphaLaunch, ok := tt.Find("Alpha")
	if !ok {
		t.Fatal("missing Alpha at launch")
	}
	if math.Abs(float64(alphaLaunch.Y-alpha0.Y)) > 1 {
		t.Fatalf("Alpha jumped before spring started: before=%.1f launch=%.1f", alpha0.Y, alphaLaunch.Y)
	}
	if string(cropBytes(ord01Before)) != string(before01Pix) {
		t.Fatal("ordinal painted a premature jump while Alpha was still at its old Y")
	}
	if !tt.FrameRequested() && !tt.Animating() {
		t.Fatal("expected active spring animation after keyboard move")
	}

	// Advancing to the first moving frames moves both Alpha and Beta off their old
	// slot Ys in lockstep with the rolling ordinal.
	tt.Advance(32 * time.Millisecond)
	alphaMid, _ := tt.Find("Alpha")
	betaMid, _ := tt.Find("Beta")
	if alphaMid.Y <= alpha0.Y+2 {
		t.Fatalf("Alpha did not begin moving immediately after launch: before=%.1f mid=%.1f", alpha0.Y, alphaMid.Y)
	}
	if betaMid.Y >= beta0.Y-2 {
		t.Fatalf("Beta did not begin moving up immediately after launch: before=%.1f mid=%.1f", beta0.Y, betaMid.Y)
	}
	ordAlphaMid, ok := tt.AccessNamed("02")
	if !ok {
		t.Fatal("missing Alpha moving ordinal at 32ms")
	}
	if string(cropBytes(ordAlphaMid.Bounds)) == string(before01Pix) {
		t.Fatal("ordinal stayed frozen at static 01 while Alpha was already mid-flight")
	}

	// Rapid consecutive keyboard move while mid-flight advances cleanly to slot 3.
	tt.Key(0, ui.KeyDown)
	tt.Advance(time.Second)
	got := items.Peek()
	if got[0].ID != "b" || got[1].ID != "c" || got[2].ID != "a" {
		t.Fatalf("rapid consecutive keyboard moves produced unexpected order: %+v", got)
	}
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("rapid consecutive keyboard moves left pending frames after settle")
	}
	alphaSettled, _ := tt.Find("Alpha")
	ord03Settled, ok := tt.AccessNamed("03")
	if !ok || math.Abs(float64(ord03Settled.Bounds.Y-alphaSettled.Y)) > 20 {
		t.Fatalf("settled Alpha (%+v) not aligned with 03 (%+v)", alphaSettled, ord03Settled.Bounds)
	}
	if alphaMid.Y >= alphaSettled.Y-1 {
		t.Fatalf("Alpha had already snapped to settled Y=%.1f at 32ms (mid=%.1f)", alphaSettled.Y, alphaMid.Y)
	}
}

func TestHostDirectSwapPermutesWithoutOrdinalOscillation(t *testing.T) {
	var state reorderlist.State
	items := ui.NewSignalFunc([]reorderlist.Item{
		{ID: "a", Title: "Alpha"},
		{ID: "b", Title: "Beta"},
		{ID: "c", Title: "Gamma"},
	}, nil)
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
			reorderlist.List(&state, items, reorderlist.Options{})
		})
	}, testkit.WithSize(520, 360), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")
	tt.Frame()

	alphaBefore, _ := tt.Find("Alpha")
	betaBefore, _ := tt.Find("Beta")
	// Direct host swap of stable IDs without keyboard or drag commit.
	swapped := slices.Clone(items.Peek())
	swapped[0], swapped[1] = swapped[1], swapped[0]
	items.Set(swapped)
	tt.Frame()
	if !tt.FrameRequested() && !tt.Animating() {
		t.Fatal("host direct swap did not trigger FLIP motion")
	}
	// At launch (t=0), Alpha is seeded at its prior Y with its target ordinal "02"
	// already committed (no 02 -> 01 -> 02 oscillation). Use AccessNamed so the
	// AccessHidden outgoing rolling digit on Beta does not shadow Alpha's ordinal.
	alphaLaunch, _ := tt.Find("Alpha")
	ord02Launch, ok := tt.AccessNamed("02")
	if !ok || math.Abs(float64(ord02Launch.Bounds.Y-alphaLaunch.Y)) > 20 {
		t.Fatalf("host swap launch ordinal did not stay on 02 with Alpha: alpha=%+v ord02=%+v", alphaLaunch, ord02Launch.Bounds)
	}
	for step := range 4 {
		tt.Advance(16 * time.Millisecond)
		if _, ok := tt.AccessByRole(ui.RoleButton, "Alpha, item 2 of 3"); !ok {
			t.Fatalf("step %d lost Alpha at item 2 of 3 during host swap", step)
		}
	}
	tt.Advance(time.Second)
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("host direct swap did not settle")
	}
	tt.Frame()
	alphaAfter, _ := tt.Find("Alpha")
	ord02After, ok := tt.AccessNamed("02")
	if !ok || math.Abs(float64(alphaAfter.Y-betaBefore.Y)) > 2 || alphaAfter.Y <= alphaBefore.Y+20 || math.Abs(float64(ord02After.Bounds.Y-alphaAfter.Y)) > 20 {
		t.Fatalf("host swap did not settle Alpha at slot 2 with 02: before=%+v betaBefore=%+v after=%+v ord02=%+v", alphaBefore, betaBefore, alphaAfter, ord02After.Bounds)
	}
}

func TestPointerFocusHandleThenArrowShowsKeyboardFocusRing(t *testing.T) {
	var state reorderlist.State
	items := ui.NewSignalFunc([]reorderlist.Item{
		{ID: "a", Title: "Alpha"},
		{ID: "b", Title: "Beta"},
		{ID: "c", Title: "Gamma"},
	}, nil)
	disabled := ui.NewSignal(false)
	tok := theme.Resolve(theme.AppearanceLight, false)
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(20), s.Gap(12)).Children(func() {
			ui.Button("Focus first handle").OnClick(func() {
				cur := items.Peek()
				if len(cur) > 0 {
					state.FocusHandle(cur[0].ID)
				}
			})
			reorderlist.List(&state, items, reorderlist.Options{
				OnReorder: func(m reorderlist.Move) {
					items.Set(reorderlist.MoveSlice(items.Peek(), m.From, m.To))
				},
			}).Disabled(disabled)
		})
	}, testkit.WithSize(520, 420), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	hasFocusRing := func(box ui.Rect) bool {
		img := tt.Image()
		want := tok.Focus.Ring.SRGB()
		x := int(box.X + box.W/2)
		for dy := 1; dy <= 5; dy++ {
			p := img.RGBAAt(x, int(box.Y)-dy)
			dr := int(p.R) - int(want.R)
			dg := int(p.G) - int(want.G)
			db := int(p.B) - int(want.B)
			if dr < 0 {
				dr = -dr
			}
			if dg < 0 {
				dg = -dg
			}
			if db < 0 {
				db = -db
			}
			if dr < 45 && dg < 45 && db < 45 {
				return true
			}
		}
		return false
	}

	// Pointer-click Focus first handle (pointer modality: focus ring initially hidden).
	if err := tt.Click("Focus first handle"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.Focused("Alpha, item 1 of 3") {
		t.Fatal("Focus first handle did not focus Alpha grip")
	}

	// Move handle with Down arrow without ever pressing Tab: focus ring appears immediately.
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	tt.Frame()
	if items.Peek()[1].ID != "a" {
		t.Fatalf("Down arrow did not move Alpha to index 1: %+v", items.Peek())
	}
	movedLabel := "Alpha, item 2 of 3"
	if !tt.Focused(movedLabel) {
		t.Fatalf("moved handle lost focus after Down arrow")
	}
	movedGrip, ok := tt.AccessByRole(ui.RoleButton, movedLabel)
	if !ok {
		t.Fatal("missing moved handle access node")
	}
	if !hasFocusRing(movedGrip.Bounds) {
		t.Fatalf("moved handle %+v did not display keyboard focus ring after arrow reorder", movedGrip.Bounds)
	}

	// Clicking the SAME grip with pointer exits keyboard focus modality (ring disappears).
	tt.ClickAt(ui.Point{X: movedGrip.Bounds.X + movedGrip.Bounds.W/2, Y: movedGrip.Bounds.Y + movedGrip.Bounds.H/2})
	tt.Frame()
	if hasFocusRing(movedGrip.Bounds) {
		t.Fatal("pointer click on the same grip did not clear keyboard focus ring")
	}

	// Moving again with Up arrow restores keyboard focus modality and ring immediately.
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	tt.Frame()
	topGrip, ok := tt.AccessByRole(ui.RoleButton, "Alpha, item 1 of 3")
	if !ok || !tt.Focused("Alpha, item 1 of 3") || !hasFocusRing(topGrip.Bounds) {
		t.Fatalf("Up arrow did not restore keyboard focus ring on moved grip: %+v", topGrip)
	}

	// Disabling and re-enabling clears keyboard focus modality so no stale ring persists.
	disabled.Set(true)
	tt.Frame()
	if hasFocusRing(topGrip.Bounds) {
		t.Fatal("disabled list retained keyboard focus ring")
	}
	disabled.Set(false)
	tt.Frame()
	if hasFocusRing(topGrip.Bounds) {
		t.Fatal("re-enabled list restored stale keyboard focus ring without keyboard input")
	}

	// Emptying and repopulating the list also clears keyboard focus modality cleanly.
	if err := tt.Click("Focus first handle"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	saved := slices.Clone(items.Peek())
	items.Set(nil)
	tt.Frame()
	items.Set(saved)
	tt.Frame()
	restoredGrip, ok := tt.AccessByRole(ui.RoleButton, "Alpha, item 2 of 3")
	if !ok {
		t.Fatal("missing restored Alpha grip")
	}
	if hasFocusRing(restoredGrip.Bounds) {
		t.Fatal("emptying and restoring list retained stale keyboard focus ring")
	}
}

func TestTransformedAncestorWindowToLocalDragAndSecondaryPressCancel(t *testing.T) {
	// 1. Drag reorder inside a scaled + translated ancestor projects coordinates accurately via WindowToLocal.
	var state reorderlist.State
	items := ui.NewSignalFunc([]reorderlist.Item{
		{ID: "a", Title: "Alpha"},
		{ID: "b", Title: "Beta"},
		{ID: "c", Title: "Gamma"},
	}, nil)
	var moves []reorderlist.Move
	tt := testkit.New(t, func() {
		ui.Row().Style(s.Size(s.Fill), s.Gap(16), s.Padding(12)).Children(func() {
			ui.Column().Style(
				s.Width(320),
				s.Origin(0, 0),
				s.Translate(24, 18),
				s.Scale(0.8),
			).Children(func() {
				reorderlist.List(&state, items, reorderlist.Options{
					Compact: true,
					OnReorder: func(m reorderlist.Move) {
						moves = append(moves, m)
						items.Set(reorderlist.MoveSlice(items.Peek(), m.From, m.To))
					},
				})
			})
			ui.ButtonBase().Label("Sibling").Style(s.Width(72), s.Height(36))
		})
	}, testkit.WithSize(520, 400), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	gx0, gy0, _ := gripCenter(t, tt, "Alpha", 1, 3)
	_, gy2, _ := gripCenter(t, tt, "Gamma", 3, 3)
	tt.Press(ui.Point{X: gx0, Y: gy0}, 0)
	tt.MoveTo(ui.Point{X: gx0, Y: gy2 + 4})
	if !state.Dragging() || state.TargetIndex() != 2 {
		t.Fatalf("scaled+translated drag did not reach slot 2: dragging=%v target=%d", state.Dragging(), state.TargetIndex())
	}
	tt.Release(ui.Point{X: gx0, Y: gy2 + 4})
	tt.Frame()
	if len(moves) != 1 || moves[0] != (reorderlist.Move{ID: "a", From: 0, To: 2}) {
		t.Fatalf("scaled+translated drop emitted unexpected moves: %+v", moves)
	}

	// 2. Sibling secondary press cancels active drag cleanly without committing on subsequent release.
	sib, ok := tt.AccessByRole(ui.RoleButton, "Sibling")
	if !ok {
		t.Fatal("missing Sibling button")
	}
	sibPt := ui.Point{X: sib.Bounds.X + sib.Bounds.W/2, Y: sib.Bounds.Y + sib.Bounds.H/2}
	gxB, gyB, _ := gripCenter(t, tt, "Beta", 1, 3)
	_, gyA, _ := gripCenter(t, tt, "Alpha", 3, 3)
	tt.Press(ui.Point{X: gxB, Y: gyB}, 0)
	tt.MoveTo(ui.Point{X: gxB, Y: gyA})
	if !state.Dragging() {
		t.Fatal("expected active drag before sibling secondary press")
	}
	tt.PressButton(sibPt, 2, 1)
	tt.ReleaseButton(sibPt, 2)
	if state.Dragging() || state.ActiveID() != "" {
		t.Fatalf("sibling secondary press did not cancel active drag: dragging=%v active=%q", state.Dragging(), state.ActiveID())
	}
	tt.MoveTo(ui.Point{X: gxB, Y: gyA + 8})
	tt.Release(ui.Point{X: gxB, Y: gyA + 8})
	tt.Frame()
	if len(moves) != 1 {
		t.Fatalf("canceled drag after sibling secondary press emitted move: %+v", moves)
	}
}

func TestSameIDClosureRebuildDynamicThemeAndNilConstantInputs(t *testing.T) {
	// 1. Same-ID custom Body & Actions closures rebuild cleanly when updated in place.
	var state reorderlist.State
	makeBody := func(text string) func() {
		return func() { ui.Text(text) }
	}
	items := ui.NewSignalFunc([]reorderlist.Item{
		{ID: "x", Title: "X", Body: makeBody("Body v1")},
		{ID: "y", Title: "Y"},
	}, nil)
	ttClosure := testkit.New(t, func() {
		reorderlist.List(&state, items, reorderlist.Options{})
	}, testkit.WithSize(360, 220), testkit.WithReduceMotion(true))
	if !ttClosure.HasText("Body v1") {
		t.Fatalf("initial custom body missing: %v", ttClosure.Texts())
	}
	items.Set([]reorderlist.Item{
		{ID: "x", Title: "X", Body: makeBody("Body v2")},
		{ID: "y", Title: "Y"},
	})
	ttClosure.Frame()
	if !ttClosure.HasText("Body v2") || ttClosure.HasText("Body v1") {
		t.Fatalf("same-ID custom body closure did not rebuild: %v", ttClosure.Texts())
	}

	// 2. Nil state, nil typed ListValue pointer/closure, reactive EmptyMessage,
	//    and caller-chained .Disabled(true) preservation with zero panics and zero StaticEffects.
	var nilSig *ui.Signal[[]reorderlist.Item]
	var nilFn func() []reorderlist.Group
	ttNil := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			reorderlist.List(nil, nilSig, reorderlist.Options{
				EmptyMessage: func() string { return "Func empty" },
			})
			reorderlist.Groups(nil, nilFn, reorderlist.GroupOptions{
				List: reorderlist.Options{EmptyMessage: prop.Str("Empty groups")},
			})
			reorderlist.List(nil, []reorderlist.Item{{ID: "1", Title: "One"}, {ID: "2", Title: "Two"}}, reorderlist.Options{
				OnReorder: func(reorderlist.Move) { t.Error("caller-disabled list emitted reorder") },
			}).Disabled(true)
		})
	}, testkit.WithSize(400, 320))
	ttNil.SetLocale("en")
	ttNil.Frame()
	if !ttNil.HasText("Func empty") {
		t.Fatalf("reactive EmptyMessage did not render: %v", ttNil.Texts())
	}
	g, ok := ttNil.AccessByRole(ui.RoleButton, "One, item 1 of 2")
	if !ok || !g.Disabled {
		t.Fatalf("caller-chained .Disabled(true) was overwritten: ok=%v grip=%+v", ok, g)
	}

	// 3. Dynamic ui.Themed(signal) subtree switch updates painted row surface.
	lightTheme := theme.Resolve(theme.AppearanceLight, false).Native
	oledTheme := theme.Resolve(theme.AppearanceBlack, false).Native
	subTheme := ui.NewSignal(lightTheme)
	var stTheme reorderlist.State
	ttTheme := testkit.New(t, func() {
		ui.Themed(subTheme).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(12)).Children(func() {
				reorderlist.List(&stTheme, []reorderlist.Item{
					{ID: "a", Title: "Alpha"},
					{ID: "b", Title: "Beta"},
				}, reorderlist.Options{})
			})
		})
	}, testkit.WithSize(360, 200), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	ttTheme.SetLocale("en")
	rowInfo, ok := ttTheme.AccessByRole(ui.RoleListItem, "")
	if !ok {
		t.Fatal("missing themed row")
	}
	lightImg := ttTheme.Image()
	lightPx := lightImg.RGBAAt(int(rowInfo.Bounds.X+rowInfo.Bounds.W-20), int(rowInfo.Bounds.Y+rowInfo.Bounds.H/2))
	subTheme.Set(oledTheme)
	ttTheme.Frame()
	ttTheme.Frame()
	oledImg := ttTheme.Image()
	oledPx := oledImg.RGBAAt(int(rowInfo.Bounds.X+rowInfo.Bounds.W-20), int(rowInfo.Bounds.Y+rowInfo.Bounds.H/2))
	if int(oledPx.R)+int(oledPx.G)+int(oledPx.B) >= int(lightPx.R)+int(lightPx.G)+int(lightPx.B) {
		t.Fatalf("dynamic ui.Themed switch did not darken row surface: light=%+v oled=%+v", lightPx, oledPx)
	}
}

func TestHandleRowPreservesRevisionSubtreeAndFocusWhenSiblingDeleted(t *testing.T) {
	var state reorderlist.State
	mounts := 0
	makeItem := func(id, title string) reorderlist.Item {
		return reorderlist.Item{
			ID:       id,
			Title:    title,
			Revision: 1,
			Body: func() {
				if id == "keep" {
					mounts++
				}
				ui.Button("Action " + id)
			},
		}
	}
	items := ui.NewSignalFunc([]reorderlist.Item{
		makeItem("keep", "Keep"),
		makeItem("drop", "Drop"),
	}, nil)

	h := testkit.New(t, func() {
		reorderlist.List(&state, items, reorderlist.Options{
			DragHandle: reorderlist.HandleRow,
			OnReorder:  func(reorderlist.Move) {},
		})
	}, testkit.WithSize(420, 260))

	if err := h.Focus("Action keep"); err != nil {
		t.Fatalf("focus failed: %v", err)
	}
	beforeMounts := mounts
	items.Set([]reorderlist.Item{makeItem("keep", "Keep")})
	h.Frame()

	if mounts != beforeMounts || !h.Focused("Action keep") {
		t.Fatalf("HandleRow remounted Revision=1 Body or dropped focus on sibling delete: mounts %d->%d focused=%v", beforeMounts, mounts, h.Focused("Action keep"))
	}
}

func TestListCallerObserveInputPreservesSecondaryDragCancel(t *testing.T) {
	var state reorderlist.State
	items := []reorderlist.Item{
		{ID: "a", Title: "Alpha"},
		{ID: "b", Title: "Beta"},
	}
	callerSaw := 0
	h := testkit.New(t, func() {
		reorderlist.List(&state, items, reorderlist.Options{
			OnReorder: func(reorderlist.Move) {},
		}).ObserveInput(func(ev ui.InputEvent) {
			if ev.Kind == ui.InputPointerDown {
				callerSaw++
			}
		})
	}, testkit.WithSize(360, 220), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	gx, gy, _ := gripCenter(t, h, "Alpha", 1, 2)
	h.Press(ui.Point{X: gx, Y: gy}, 0)
	h.MoveTo(ui.Point{X: gx, Y: gy + 40})
	if !state.Dragging() {
		t.Fatal("expected active drag before secondary press")
	}
	h.PressButton(ui.Point{X: gx, Y: gy + 40}, 2, 1)
	h.ReleaseButton(ui.Point{X: gx, Y: gy + 40}, 2)
	h.Frame()
	if callerSaw == 0 {
		t.Fatal("caller ObserveInput did not receive pointer down")
	}
	if state.Dragging() {
		t.Fatal("caller ObserveInput clobbered internal secondary-button drag cancel")
	}
}

func TestSharedStateOldMountCleanupDoesNotRetireActiveMount(t *testing.T) {
	var state reorderlist.State
	oldItems := []reorderlist.Item{
		{ID: "a", Title: "AlphaOld"},
		{ID: "b", Title: "BetaOld"},
	}
	newItems := []reorderlist.Item{
		{ID: "a", Title: "AlphaNew"},
		{ID: "b", Title: "BetaNew"},
	}
	showOld := ui.NewSignal(true)
	showNew := ui.NewSignal(false)
	var moves []reorderlist.Move

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(360)).Children(func() {
			ui.Show(showOld, func() {
				reorderlist.List(&state, oldItems, reorderlist.Options{
					OnReorder: func(m reorderlist.Move) { moves = append(moves, m) },
				})
			})
			ui.Show(showNew, func() {
				reorderlist.List(&state, newItems, reorderlist.Options{
					OnReorder: func(m reorderlist.Move) { moves = append(moves, m) },
				})
			})
		})
	}, testkit.WithSize(380, 360), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	// Overlapping handoff: mount new list while old list is still mounted.
	showNew.Set(true)
	h.Frame()

	gx, gy, _ := gripCenter(t, h, "AlphaNew", 1, 2)
	h.Press(ui.Point{X: gx, Y: gy}, 0)
	h.MoveTo(ui.Point{X: gx, Y: gy + 45})
	if !state.Dragging() {
		t.Fatal("expected new list drag to start")
	}

	// Unmounting the old list must not retire the active new list's drag or onCancel hook.
	showOld.Set(false)
	h.Frame()
	if !state.Dragging() {
		t.Fatal("old list cleanup retired the active new list's drag")
	}

	// Cancel must still cleanly abort the active drag on the new list.
	state.Cancel()
	h.Frame()
	h.Release(ui.Point{X: gx, Y: gy + 45})
	h.Frame()
	if state.Dragging() || len(moves) != 0 {
		t.Fatalf("state.Cancel failed on active new list: dragging=%v moves=%+v", state.Dragging(), moves)
	}
}
