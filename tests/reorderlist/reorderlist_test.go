package reorderlist_test

import (
	"fmt"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/reorderlist"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type modelEntry struct {
	id       string
	title    string
	detail   string
	disabled bool
}

func gripCenter(t *testing.T, tt *ui.Tester, title string, pos, total int) (float32, float32, ui.Rect) {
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
	items := []reorderlist.Item{{ID: "a", Title: "Alpha"}, {ID: "b", Title: "Beta"}}
	tt := ui.NewTester(func(c *ui.Context) {
		reorderlist.List(c, &state, items, reorderlist.Options{
			ReduceMotion: true,
			OnReorder:    func(reorderlist.Move) {},
		})
	}, 560, 420)

	x, _, grip := gripCenter(t, tt, "Alpha", 1, 2)
	firstY := grip.Y + grip.H - 3
	tt.Press(x, firstY)
	tt.Release(x, firstY)
	if state.ActiveID() != "" {
		t.Fatalf("first press did not end, active item %q", state.ActiveID())
	}

	// Add a row in the press frame so the new slot has no committed bounds.
	items = append(items, reorderlist.Item{ID: "c", Title: "Gamma"})
	secondY := grip.Y + 3
	tt.Press(x, secondY)
	if state.ActiveID() != "a" || state.Dragging() {
		t.Fatalf("second press did not start on Alpha, active=%q dragging=%v", state.ActiveID(), state.Dragging())
	}
	const travel = 18
	tt.Move(x, secondY+travel)
	if !state.Dragging() || state.TargetIndex() != 0 {
		t.Fatalf("expected lifted Alpha in its original slot, dragging=%v target=%d", state.Dragging(), state.TargetIndex())
	}
	_, _, moved := gripCenter(t, tt, "Alpha", 1, 3)
	if delta := moved.Y - grip.Y; delta < travel-2 || delta > travel+2 {
		t.Fatalf("second grab moved the grip by %.1f DIP, want %d", delta, travel)
	}
	tt.Release(x, secondY+travel)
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
	entries := []modelEntry{
		{id: "claude", title: "Claude Opus", detail: "Deep synthesis and architecture"},
		{id: "gpt", title: "GPT-5 Thinking", detail: "Structured code execution"},
		{id: "gemini", title: "Gemini Pro", detail: "Multimodal long-context analysis"},
		{id: "local", title: "Qwen Coder Local", detail: "Offline low-latency completions"},
	}
	var moves []reorderlist.Move
	actionClicks := map[string]int{}
	builds := 0

	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		ui.Column(c).Fill().Padding(16).Children(func() {
			items := make([]reorderlist.Item, len(entries))
			for i, e := range entries {
				e := e
				items[i] = reorderlist.Item{
					ID:     e.id,
					Title:  e.title,
					Detail: e.detail,
					Icon:   icons.Sparkles(),
					Actions: func(c *ui.Context) {
						button.IconButton(c, "Pin "+e.id, icons.Zap(), button.Style{
							Variant: button.Quiet,
							Size:    button.Small,
						}).OnClick(func() {
							actionClicks[e.id]++
						})
					},
				}
			}
			c.Key("models")
			reorderlist.List(c, &state, items, reorderlist.Options{
				Label: "Model priority",
				OnReorder: func(m reorderlist.Move) {
					moves = append(moves, m)
					entries = reorderlist.MoveSlice(entries, m.From, m.To)
				},
			})
		})
	}, 560, 420)

	// 1. Dragging on row body title or inline action button must never initiate reorder.
	titleRect, ok := tt.Find("Claude Opus")
	if !ok {
		t.Fatal("missing title text Claude Opus")
	}
	tt.Press(titleRect.X+20, titleRect.Y+titleRect.H/2)
	tt.Move(titleRect.X+20, titleRect.Y+140)
	if state.Dragging() || state.ActiveID() != "" {
		t.Fatalf("dragging body text initiated reorder: dragging=%v active=%q", state.Dragging(), state.ActiveID())
	}
	tt.Release(titleRect.X+20, titleRect.Y+140)
	if len(moves) != 0 {
		t.Fatalf("body text drag emitted move: %v", moves)
	}

	pinRect, ok := tt.Find("Pin gpt")
	if !ok {
		t.Fatal("missing inline action button Pin gpt")
	}
	tt.Press(pinRect.X+pinRect.W/2, pinRect.Y+pinRect.H/2)
	tt.Move(pinRect.X+pinRect.W/2, pinRect.Y+90)
	tt.Release(pinRect.X+pinRect.W/2, pinRect.Y+90)
	if len(moves) != 0 {
		t.Fatalf("action button drag emitted move: %v", moves)
	}
	if err := tt.Click("Pin gpt"); err != nil {
		t.Fatal(err)
	}
	if actionClicks["gpt"] != 1 || len(moves) != 0 {
		t.Fatalf("inline action did not stay isolated: clicks=%v moves=%v", actionClicks, moves)
	}

	// 2. Sub-threshold grip press/move (< 4 DIP) lifts subtly while held and settles without OnReorder.
	gx, gy, _ := gripCenter(t, tt, "Claude Opus", 1, 4)
	tt.Press(gx, gy)
	if state.ActiveID() != "claude" || state.Dragging() {
		t.Fatalf("unexpected press state before threshold: active=%q dragging=%v", state.ActiveID(), state.Dragging())
	}
	tt.Move(gx, gy+2.5)
	tt.Release(gx, gy+2.5)
	tt.Advance(300 * time.Millisecond)
	if len(moves) != 0 || state.ActiveID() != "" {
		t.Fatalf("sub-threshold grip press emitted move or stuck active: moves=%v active=%q", moves, state.ActiveID())
	}

	// 3. Dragging grip across two neighbors displaces crossed neighbors mid-gesture, tracks grab point, and commits once on release.
	gx0, gy0, g0Before := gripCenter(t, tt, "Claude Opus", 1, 4)
	_, _, g1Before := gripCenter(t, tt, "GPT-5 Thinking", 2, 4)
	_, _, g2Before := gripCenter(t, tt, "Gemini Pro", 3, 4)

	tt.Press(gx0, gy0)
	targetY := g2Before.Y + g2Before.H - g0Before.H/2 + 4
	tt.Move(gx0, targetY)
	tt.Advance(260 * time.Millisecond)

	if !state.Dragging() || state.ActiveID() != "claude" || state.TargetIndex() != 2 {
		t.Fatalf("expected active drag targeting slot 2: dragging=%v active=%q target=%d", state.Dragging(), state.ActiveID(), state.TargetIndex())
	}
	// Crossed neighbor ("GPT-5 Thinking", preview position 1/4) must shift upward while held.
	_, _, g1During := gripCenter(t, tt, "GPT-5 Thinking", 1, 4)
	if g1During.Y >= g1Before.Y-16 {
		t.Fatalf("crossed neighbor did not shift upward during drag: before=%v during=%v", g1Before.Y, g1During.Y)
	}
	// Grabbed grip center should track pointer Y closely (1:1 grab point).
	_, dragGripY, _ := gripCenter(t, tt, "Claude Opus", 3, 4)
	if diff := dragGripY - targetY; diff < -3 || diff > 3 {
		t.Fatalf("grab point drifted from pointer: pointerY=%v gripCenterY=%v", targetY, dragGripY)
	}

	tt.Release(gx0, targetY)
	tt.Advance(450 * time.Millisecond)

	if len(moves) != 1 || moves[0] != (reorderlist.Move{ID: "claude", From: 0, To: 2}) {
		t.Fatalf("unexpected committed moves: %+v", moves)
	}
	if !slices.Equal(entryIDs(entries), []string{"gpt", "gemini", "claude", "local"}) {
		t.Fatalf("unexpected order after drop: %v", entryIDs(entries))
	}

	// 4. Dragging out and returning to origin slot emits no OnReorder.
	gxClaude, gyClaude, _ := gripCenter(t, tt, "Claude Opus", 3, 4)
	tt.Press(gxClaude, gyClaude)
	tt.Move(gxClaude, gyClaude-110)
	tt.Advance(120 * time.Millisecond)
	tt.Move(gxClaude, gyClaude)
	tt.Release(gxClaude, gyClaude)
	tt.Advance(450 * time.Millisecond)
	if len(moves) != 1 {
		t.Fatalf("return-to-origin drag emitted extra move: %+v", moves)
	}

	// 5. Once settled, time advance and post-hover rest must request zero extra frames or rebuilds.
	tt.Advance(500 * time.Millisecond)
	beforeBuilds := builds
	tt.Advance(time.Second)
	if builds != beforeBuilds || tt.FramePending() {
		t.Fatalf("reorderable list kept rebuilding while stationary: builds %d -> %d, pending=%v", beforeBuilds, builds, tt.FramePending())
	}
	tt.Move(180, 120)
	tt.Move(10, 10)
	tt.Advance(300 * time.Millisecond)
	afterHoverBuilds := builds
	tt.Advance(time.Second)
	if builds != afterHoverBuilds || tt.FramePending() {
		t.Fatalf("reorderable list kept rebuilding or requesting frames after pointer move: builds %d -> %d, pending=%v", afterHoverBuilds, builds, tt.FramePending())
	}
}

func TestCancelHostDeclineExternalMutationDisableAndUnmountSafety(t *testing.T) {
	var state reorderlist.State
	entries := []modelEntry{
		{id: "one", title: "Step One", detail: "Initial"},
		{id: "two", title: "Step Two", detail: "Secondary"},
		{id: "three", title: "Step Three", detail: "Tertiary"},
	}
	acceptReorder := true
	mounted := true
	listDisabled := false
	var moves []reorderlist.Move

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(16).Children(func() {
			if !mounted {
				ui.Text(c, "unmounted")
				return
			}
			items := make([]reorderlist.Item, len(entries))
			for i, e := range entries {
				items[i] = reorderlist.Item{
					ID:       e.id,
					Title:    e.title,
					Detail:   e.detail,
					Disabled: e.disabled,
				}
			}
			c.Key("steps")
			reorderlist.List(c, &state, items, reorderlist.Options{
				Disabled: listDisabled,
				OnReorder: func(m reorderlist.Move) {
					moves = append(moves, m)
					if acceptReorder {
						entries = reorderlist.MoveSlice(entries, m.From, m.To)
					}
				},
			})
		})
	}, 480, 340)

	// 1. Escape cancels active drag without emitting OnReorder even if pointer moves further and releases.
	gx1, gy1, _ := gripCenter(t, tt, "Step One", 1, 3)
	_, gy3, _ := gripCenter(t, tt, "Step Three", 3, 3)
	tt.Press(gx1, gy1)
	tt.Move(gx1, gy3)
	if !state.Dragging() {
		t.Fatal("expected drag active before Escape")
	}
	tt.Key(0, ui.KeyEscape)
	if state.Dragging() || state.ActiveID() != "" {
		t.Fatalf("Escape did not clear active drag: dragging=%v active=%q", state.Dragging(), state.ActiveID())
	}
	tt.Move(gx1, gy3+12)
	tt.Release(gx1, gy3+12)
	tt.Advance(400 * time.Millisecond)
	if len(moves) != 0 {
		t.Fatalf("Escape-canceled drag still emitted move: %+v", moves)
	}

	// 2. System PressCancel mid-drag aborts cleanly.
	tt.Press(gx1, gy1)
	tt.Move(gx1, gy3)
	tt.CancelPress()
	tt.Advance(400 * time.Millisecond)
	if len(moves) != 0 || state.Dragging() {
		t.Fatalf("CancelPress did not abort cleanly: moves=%+v dragging=%v", moves, state.Dragging())
	}

	// 3. Host declines OnReorder: callback fires once, order stays unchanged, card springs back to slot 0, and no move announcement is emitted.
	_ = tt.Announcements()
	acceptReorder = false
	_, _, beforeDecline := gripCenter(t, tt, "Step One", 1, 3)
	tt.Press(gx1, gy1)
	tt.Move(gx1, gy3)
	tt.Release(gx1, gy3)
	tt.Advance(500 * time.Millisecond)
	if len(moves) != 1 || !slices.Equal(entryIDs(entries), []string{"one", "two", "three"}) {
		t.Fatalf("host-declined reorder corrupted state: moves=%+v order=%v", moves, entryIDs(entries))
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

	// 4. External copy update (same IDs in same order) preserves active drag, whereas external order/membership mutation mid-drag aborts without applying move to wrong item!
	gx1, gy1, _ = gripCenter(t, tt, "Step One", 1, 3)
	_, gy2, _ := gripCenter(t, tt, "Step Two", 2, 3)
	tt.Press(gx1, gy1)
	tt.Move(gx1, gy2+8)
	entries[1].detail = "Updated live detail"
	tt.Frame()
	if !state.Dragging() || state.ActiveID() != "one" {
		t.Fatalf("harmless external detail refresh broke active drag: dragging=%v active=%q", state.Dragging(), state.ActiveID())
	}
	// Now host externally inserts an entry mid-drag: in-flight gesture must cancel rather than move wrong slot on release.
	entries = append([]modelEntry{{id: "zero", title: "Step Zero", detail: "Inserted"}}, entries...)
	tt.Frame()
	if state.Dragging() {
		t.Fatal("external insertion mid-drag did not cancel stale slot gesture")
	}
	tt.Release(gx1, gy2+8)
	tt.Advance(350 * time.Millisecond)
	if len(moves) != 0 {
		t.Fatalf("external mid-drag insertion emitted stale move: %+v", moves)
	}

	// 5. Disabling the list or unmounting mid-drag releases cleanly with zero OnReorder.
	gxOne, gyOne, _ := gripCenter(t, tt, "Step One", 2, 4)
	_, gyThree, _ := gripCenter(t, tt, "Step Three", 4, 4)
	tt.Press(gxOne, gyOne)
	tt.Move(gxOne, gyThree)
	listDisabled = true
	tt.Frame()
	tt.Release(gxOne, gyThree)
	tt.Advance(300 * time.Millisecond)
	if len(moves) != 0 || state.Dragging() {
		t.Fatalf("disabling list mid-drag emitted move: moves=%+v", moves)
	}
	listDisabled = false
	tt.Frame()

	gxOne, gyOne, _ = gripCenter(t, tt, "Step One", 2, 4)
	tt.Press(gxOne, gyOne)
	tt.Move(gxOne, gyThree)
	mounted = false
	tt.Frame()
	tt.Release(gxOne, gyThree)
	mounted = true
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	if len(moves) != 0 || state.Dragging() || state.ActiveID() != "" {
		t.Fatalf("unmount mid-drag leaked state or emitted move: moves=%+v active=%q", moves, state.ActiveID())
	}
}

func TestKeyboardReorderFocusRetentionStatePreservationAndBoundaries(t *testing.T) {
	var state reorderlist.State
	entries := []modelEntry{
		{id: "alpha", title: "Alpha Command", detail: "Primary"},
		{id: "beta", title: "Beta Command", detail: "Secondary"},
		{id: "gamma", title: "Gamma Command", detail: "Locked", disabled: true},
	}
	drafts := map[string]*string{
		"alpha": new(string),
		"beta":  new(string),
		"gamma": new(string),
	}
	var moves []reorderlist.Move

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(16).Children(func() {
			items := make([]reorderlist.Item, len(entries))
			for i, e := range entries {
				e := e
				items[i] = reorderlist.Item{
					ID:       e.id,
					Title:    e.title,
					Detail:   e.detail,
					Disabled: e.disabled,
					Actions: func(c *ui.Context) {
						input.Input(c, drafts[e.id], input.Options{
							Label: "note " + e.id,
						}).Width(120)
					},
				}
			}
			c.Key("cmds")
			reorderlist.List(c, &state, items, reorderlist.Options{
				OnReorder: func(m reorderlist.Move) {
					moves = append(moves, m)
					entries = reorderlist.MoveSlice(entries, m.From, m.To)
				},
			})
		})
	}, 620, 320)

	// Type draft into alpha's inline input to verify original-ID state + undo survival across moves.
	if err := tt.Click("note alpha"); err != nil {
		t.Fatal(err)
	}
	tt.Type("keep-me")

	// Focus alpha grip at 1/3; Up and Home at top boundary must no-op.
	state.FocusHandle(nil, "alpha")
	tt.Frame()
	alphaLabel1 := "Alpha Command，第 1 项（共 3 项）"
	if !tt.Focused(alphaLabel1) {
		t.Fatalf("FocusHandle did not focus alpha grip at 1/3")
	}
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyHome)
	tt.Advance(250 * time.Millisecond)
	if len(moves) != 0 {
		t.Fatalf("top-boundary Up/Home emitted move: %+v", moves)
	}

	// ArrowDown moves alpha 0 -> 1, announces new 1-based position, and retains focus on alpha's grip!
	_ = tt.Announcements()
	tt.Key(0, ui.KeyDown)
	tt.Advance(350 * time.Millisecond)
	if len(moves) != 1 || moves[0] != (reorderlist.Move{ID: "alpha", From: 0, To: 1}) {
		t.Fatalf("ArrowDown unexpected move: %+v", moves)
	}
	alphaLabel2 := "Alpha Command，第 2 项（共 3 项）"
	if !tt.Focused(alphaLabel2) {
		t.Fatalf("focus did not stay on moved alpha grip: order=%v", entryIDs(entries))
	}
	anns := tt.Announcements()
	if len(anns) == 0 || !strings.Contains(anns[0], "Alpha Command") || !strings.Contains(anns[0], "2") {
		t.Fatalf("expected live move announcement for Alpha Command -> 2, got %v", anns)
	}

	// End moves alpha 1 -> 2 (bottom boundary); another Down or End at bottom must no-op.
	tt.Key(0, ui.KeyEnd)
	tt.Advance(350 * time.Millisecond)
	alphaLabel3 := "Alpha Command，第 3 项（共 3 项）"
	if !slices.Equal(entryIDs(entries), []string{"beta", "gamma", "alpha"}) || !tt.Focused(alphaLabel3) {
		t.Fatalf("End move failed or lost focus: order=%v", entryIDs(entries))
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
	if !slices.Equal(entryIDs(entries), []string{"alpha", "beta", "gamma"}) || !tt.Focused(alphaLabel1) {
		t.Fatalf("Home move failed or lost focus: order=%v", entryIDs(entries))
	}
	if *drafts["alpha"] != "keep-me" || *drafts["beta"] != "" {
		t.Fatalf("item child state drifted across reorders: alpha=%q beta=%q", *drafts["alpha"], *drafts["beta"])
	}
	if err := tt.Click("note alpha"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if *drafts["alpha"] != "" {
		t.Fatalf("native undo history lost on reordered item: got %q", *drafts["alpha"])
	}

	// Disabled item ("gamma") grip handle cannot initiate pointer drag.
	gxGamma, gyGamma, _ := gripCenter(t, tt, "Gamma Command", 3, 3)
	prevMoves = len(moves)
	tt.Press(gxGamma, gyGamma)
	tt.Move(gxGamma, gyGamma-120)
	tt.Release(gxGamma, gyGamma-120)
	tt.Advance(300 * time.Millisecond)
	if len(moves) != prevMoves || state.Dragging() {
		t.Fatalf("disabled row grip initiated move: moves=%+v", moves)
	}
	if tt.FramePending() {
		t.Fatal("keyboard reorder left pending frames after settle")
	}
}

func TestEmptySingleItemBoundedEdgeAutoScrollWrapAndReduceMotion(t *testing.T) {
	// 1. Empty and single-item boundary states.
	var emptyState, singleState reorderlist.State
	singleMoves := 0
	ttBoundary := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(12).Gap(12).Children(func() {
			c.Key("empty")
			reorderlist.List(c, &emptyState, nil, reorderlist.Options{
				EmptyMessage: "Custom empty queue",
			})
			c.Key("single")
			reorderlist.List(c, &singleState, []reorderlist.Item{
				{ID: "solo", Title: "Solo Model", Detail: "Only option"},
			}, reorderlist.Options{
				OnReorder: func(reorderlist.Move) { singleMoves++ },
			})
		})
	}, 420, 260)
	if !ttBoundary.HasText("Custom empty queue") || !ttBoundary.HasText("Solo Model") || !ttBoundary.HasText("01") {
		t.Fatalf("missing empty or single-item texts: %v", ttBoundary.Texts())
	}
	gxSolo, gySolo, _ := gripCenter(t, ttBoundary, "Solo Model", 1, 1)
	ttBoundary.Press(gxSolo, gySolo)
	ttBoundary.Move(gxSolo, gySolo+50)
	ttBoundary.Release(gxSolo, gySolo+50)
	if singleMoves != 0 {
		t.Fatalf("single-item list emitted OnReorder: %d", singleMoves)
	}

	// 2. Bounded viewport normal wheel scroll + grip-drag edge auto-scroll + immediate stop on release.
	var scrollState reorderlist.State
	order := make([]modelEntry, 9)
	for i := range order {
		order[i] = modelEntry{
			id:     fmt.Sprintf("cmd-%d", i),
			title:  fmt.Sprintf("Quick Command %d with extended description for narrow width", i),
			detail: " wraps cleanly across narrow containers without hijacking scroll",
		}
	}
	scrollMoves := 0
	ttScroll := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(12).Children(func() {
			items := make([]reorderlist.Item, len(order))
			for i, e := range order {
				items[i] = reorderlist.Item{
					ID:     e.id,
					Title:  e.title,
					Detail: e.detail,
				}
			}
			c.Key("bounded")
			reorderlist.List(c, &scrollState, items, reorderlist.Options{
				MaxHeight:    210,
				Wrap:         true,
				ReduceMotion: true,
				OnReorder: func(m reorderlist.Move) {
					scrollMoves++
					order = reorderlist.MoveSlice(order, m.From, m.To)
				},
			})
		})
	}, 300, 280)

	// Touchpad/wheel scrolling over row body scrolls viewport normally without starting drag.
	_, gyFirstBefore, _ := gripCenter(t, ttScroll, order[0].title, 1, 9)
	ttScroll.Scroll(160, 100, 0, 80)
	ttScroll.Frame()
	_, gyFirstScrolled, _ := gripCenter(t, ttScroll, order[0].title, 1, 9)
	if gyFirstScrolled >= gyFirstBefore-60 || scrollState.Dragging() || scrollMoves != 0 {
		t.Fatalf("body scroll failed or triggered drag: before=%v after=%v dragging=%v", gyFirstBefore, gyFirstScrolled, scrollState.Dragging())
	}
	// Scroll back to top and drag item 0 near bottom edge of the 210 DIP viewport to trigger bounded auto-scroll.
	ttScroll.Scroll(160, 100, 0, -200)
	ttScroll.Frame()
	gx0, gy0, _ := gripCenter(t, ttScroll, order[0].title, 1, 9)
	ttScroll.Press(gx0, gy0)
	ttScroll.Move(gx0, 212)
	ttScroll.Advance(650 * time.Millisecond)
	ttScroll.Move(gx0, 214)
	ttScroll.Release(gx0, 214)
	ttScroll.Frame()

	movedIdx := slices.IndexFunc(order, func(e modelEntry) bool { return e.id == "cmd-0" })
	if movedIdx < 3 {
		t.Fatalf("bounded edge auto-scroll did not advance cmd-0 into lower overflowed slots: movedIdx=%d", movedIdx)
	}
	if ttScroll.FramePending() {
		t.Fatal("ReduceMotion + bounded auto-scroll left pending frames after release")
	}

	// 3. Narrow container (<440 DIP) with Trailing tags and inline Actions stacks accessories onto a secondary shelf so Title retains wide readable space.
	var narrowState reorderlist.State
	narrowEntries := []modelEntry{
		{id: "rev", title: "Review staged diff", detail: "Inspect architecture risks"},
		{id: "sec", title: "Run security guardrails", detail: "Scan secrets before push"},
	}
	narrowBuilds := 0
	ttNarrow := ui.NewTester(func(c *ui.Context) {
		narrowBuilds++
		ui.Column(c).Fill().Padding(12).Children(func() {
			items := make([]reorderlist.Item, len(narrowEntries))
			for i, e := range narrowEntries {
				e := e
				items[i] = reorderlist.Item{
					ID:     e.id,
					Title:  e.title,
					Detail: e.detail,
					Trailing: func(c *ui.Context) {
						ui.Text(c, "Pinned")
						ui.Text(c, "⌘⇧G")
					},
					Actions: func(c *ui.Context) {
						button.IconButton(c, "Remove "+e.id, icons.X(), button.Style{
							Variant: button.Quiet,
							Size:    button.Small,
						})
					},
				}
			}
			c.Key("narrow")
			reorderlist.List(c, &narrowState, items, reorderlist.Options{
				OnReorder: func(m reorderlist.Move) {
					narrowEntries = reorderlist.MoveSlice(narrowEntries, m.From, m.To)
				},
			})
		})
	}, 320, 320)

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
	ttNarrow.Press(gxRev, gyRev)
	ttNarrow.Move(gxRev, gySec+secGrip.H)
	ttNarrow.Release(gxRev, gySec+secGrip.H)
	ttNarrow.Advance(450 * time.Millisecond)
	if !slices.Equal(entryIDs(narrowEntries), []string{"sec", "rev"}) {
		t.Fatalf("narrow stacked drag reorder failed: got %v", entryIDs(narrowEntries))
	}
	settledBuilds := narrowBuilds
	ttNarrow.Advance(time.Second)
	if narrowBuilds != settledBuilds || ttNarrow.FramePending() {
		t.Fatalf("narrow stacked list kept rebuilding while stationary: %d -> %d, pending=%v", settledBuilds, narrowBuilds, ttNarrow.FramePending())
	}
}

func TestVariableHeightNeighborPreviewAndFastMidSpringReleaseContinuity(t *testing.T) {
	var state reorderlist.State
	entries := []modelEntry{
		{
			id:     "tall",
			title:  "Tall Multi-Line Entry With Extensive Architectural Context Across Narrow Width",
			detail: "Wraps across multiple lines so its height significantly exceeds compact single-line sibling entries below it.",
		},
		{id: "short1", title: "Short Alpha", detail: "Brief"},
		{id: "short2", title: "Short Beta", detail: "Brief"},
	}

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(340).Padding(8).Children(func() {
			items := make([]reorderlist.Item, len(entries))
			for i, e := range entries {
				items[i] = reorderlist.Item{
					ID:     e.id,
					Title:  e.title,
					Detail: e.detail,
				}
			}
			c.Key("hetero")
			reorderlist.List(c, &state, items, reorderlist.Options{
				Wrap: true,
				OnReorder: func(m reorderlist.Move) {
					entries = reorderlist.MoveSlice(entries, m.From, m.To)
				},
			})
		})
	}, 420, 460)
	tt.Advance(50 * time.Millisecond)

	// 1. Tall-Short-Short dragged 0 -> 2: once neighbor springs settle in preview, both Short Alpha and Short Beta
	// must occupy the exact Y coordinates they will hold in the post-drop [short1, short2, tall] layout!
	gxTall, gyTall, gTall := gripCenter(t, tt, entries[0].title, 1, 3)
	_, _, gShort2Before := gripCenter(t, tt, "Short Beta", 3, 3)
	targetY := gShort2Before.Y + gShort2Before.H - gTall.H/2 + 6
	tt.Press(gxTall, gyTall)
	tt.Move(gxTall, targetY)
	tt.Advance(320 * time.Millisecond)

	_, _, gShort1Preview := gripCenter(t, tt, "Short Alpha", 1, 3)
	_, _, gShort2Preview := gripCenter(t, tt, "Short Beta", 2, 3)
	tt.Release(gxTall, targetY)
	tt.Advance(450 * time.Millisecond)

	if !slices.Equal(entryIDs(entries), []string{"short1", "short2", "tall"}) {
		t.Fatalf("unexpected order after heterogeneous drag: %v", entryIDs(entries))
	}
	_, _, gShort1After := gripCenter(t, tt, "Short Alpha", 1, 3)
	_, _, gShort2After := gripCenter(t, tt, "Short Beta", 2, 3)
	if diff := gShort1Preview.Y - gShort1After.Y; diff < -1.5 || diff > 1.5 {
		t.Fatalf("Short Alpha preview Y (%v) mismatched final layout Y (%v)", gShort1Preview.Y, gShort1After.Y)
	}
	if diff := gShort2Preview.Y - gShort2After.Y; diff < -1.5 || diff > 1.5 {
		t.Fatalf("Short Beta preview Y (%v) mismatched final layout Y (%v)", gShort2Preview.Y, gShort2After.Y)
	}

	// 2. Fast flick-release mid-spring (only 35ms after crossing neighbors, while neighbor springs are mid-flight):
	// accepted drop must preserve continuous neighbor visual Y without snapping instantaneously to final slot!
	gx0, gy0, _ := gripCenter(t, tt, "Short Alpha", 1, 3)
	_, gy2, g2 := gripCenter(t, tt, entries[2].title, 3, 3)
	tt.Press(gx0, gy0)
	tt.Move(gx0, gy2+g2.H/2)
	tt.Advance(35 * time.Millisecond)

	_, midSpringYBeforeRelease, _ := gripCenter(t, tt, "Short Beta", 1, 3)
	tt.Release(gx0, gy2+g2.H/2)
	tt.Frame()
	_, immediatePostCommitY, _ := gripCenter(t, tt, "Short Beta", 1, 3)
	if jump := immediatePostCommitY - midSpringYBeforeRelease; jump < -6 || jump > 6 {
		t.Fatalf("in-flight neighbor snapped discontinuously on fast accepted release: beforeRelease=%v immediatePostCommit=%v (jump=%v)", midSpringYBeforeRelease, immediatePostCommitY, jump)
	}

	// 3. Re-grabbing while settle springs are still in flight (25ms later) must track smoothly and settle cleanly.
	tt.Advance(25 * time.Millisecond)
	gxRegrab, gyRegrab, _ := gripCenter(t, tt, "Short Beta", 1, 3)
	tt.Press(gxRegrab, gyRegrab)
	tt.Move(gxRegrab, gyRegrab+75)
	tt.Advance(40 * time.Millisecond)
	tt.Release(gxRegrab, gyRegrab+75)
	tt.Advance(550 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("fast flick-release + mid-settle re-grab left pending animation frames")
	}
}

func TestDirectStateCancelActiveItemDisableNarrowConstrainedContainerAndAutoScrollRate(t *testing.T) {
	// 1. Direct State.Cancel() (sub-threshold & lifted) + active item becoming Disabled mid-drag.
	var state reorderlist.State
	entries := []modelEntry{
		{id: "a", title: "Item A"},
		{id: "b", title: "Item B"},
		{id: "c", title: "Item C"},
	}
	moves := 0
	boxW := float32(300)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Width(boxW).Children(func() {
			items := make([]reorderlist.Item, len(entries))
			for i, e := range entries {
				items[i] = reorderlist.Item{
					ID:       e.id,
					Title:    e.title,
					Disabled: e.disabled,
				}
			}
			c.Key("list")
			reorderlist.List(c, &state, items, reorderlist.Options{
				OnReorder: func(m reorderlist.Move) {
					moves++
					entries = reorderlist.MoveSlice(entries, m.From, m.To)
				},
			})
		})
	}, 800, 420)

	// Constrained 300 DIP parent inside 800 DIP window without Trailing/Actions must adopt 36x36 compact grip after initial measurement frame,
	// and respect <440 enter / >468 exit hysteresis across container resizes.
	tt.Frame()
	_, _, gNarrow := gripCenter(t, tt, "Item A", 1, 3)
	if gNarrow.W != 36 {
		t.Fatalf("narrow constrained container without accessories kept desktop grip width=%v, want 36", gNarrow.W)
	}
	boxW = 455 // Inside [440, 468] hysteresis dead-band -> stays narrow (36)
	tt.Frame()
	tt.Frame()
	_, _, gBand := gripCenter(t, tt, "Item A", 1, 3)
	if gBand.W != 36 {
		t.Fatalf("hysteresis dead-band 455 DIP exited narrow mode prematurely: grip width=%v, want 36", gBand.W)
	}
	boxW = 480 // > 468 -> exits narrow mode (40)
	tt.Frame()
	tt.Frame()
	_, _, gWide := gripCenter(t, tt, "Item A", 1, 3)
	if gWide.W != 40 {
		t.Fatalf("width 480 DIP (>468) did not exit narrow mode: grip width=%v, want 40", gWide.W)
	}

	// Sub-threshold State.Cancel()
	gxA, gyA, _ := gripCenter(t, tt, "Item A", 1, 3)
	_, gyC, _ := gripCenter(t, tt, "Item C", 3, 3)
	tt.Press(gxA, gyA)
	state.Cancel()
	tt.Move(gxA, gyC)
	tt.Release(gxA, gyC)
	if moves != 0 || state.Dragging() {
		t.Fatalf("sub-threshold State.Cancel() still allowed drag/move: moves=%d dragging=%v", moves, state.Dragging())
	}

	// Lifted State.Cancel()
	tt.Press(gxA, gyA)
	tt.Move(gxA, gyC)
	if !state.Dragging() {
		t.Fatal("expected active drag before lifted State.Cancel()")
	}
	state.Cancel()
	tt.Frame()
	tt.Release(gxA, gyC)
	tt.Advance(350 * time.Millisecond)
	if moves != 0 || state.Dragging() {
		t.Fatalf("lifted State.Cancel() emitted move: moves=%d", moves)
	}

	// Active item itself flips Item.Disabled = true mid-drag
	tt.Press(gxA, gyA)
	tt.Move(gxA, gyC)
	entries[0].disabled = true
	tt.Frame()
	if state.Dragging() {
		t.Fatal("disabling active item mid-drag did not cancel drag")
	}
	tt.Release(gxA, gyC)
	entries[0].disabled = false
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
	ttRate := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(10).Children(func() {
			c.Key("rate")
			reorderlist.List(c, &scrollState, many, reorderlist.Options{
				Height:       220,
				ReduceMotion: true,
				OnReorder:    func(reorderlist.Move) {},
			})
		})
	}, 420, 300)
	sx0, sy0, _ := gripCenter(t, ttRate, "Row 00", 1, 20)
	_, beforeRow18Y, _ := gripCenter(t, ttRate, "Row 18", 19, 20)
	ttRate.Press(sx0, sy0)
	ttRate.Move(sx0, 228) // Bottom edge of 10..230 viewport -> max speed (420 DIP/s)
	ttRate.Advance(500 * time.Millisecond)
	_, afterRow18Y, _ := gripCenter(t, ttRate, "Row 18", 19, 20)
	scrolled := beforeRow18Y - afterRow18Y
	// Over 0.5s (+ initial 16ms tick), 420 DIP/s scrolls ~210-217 DIP; must be well above 150 and never exceed ~235 DIP!
	if scrolled < 150 || scrolled > 235 {
		t.Fatalf("auto-scroll distance over 500ms out of <=420 DIP/s contract: got %v DIP", scrolled)
	}
	// Move pointer back to viewport center (outside 44 DIP edge zone) -> auto-scroll must stop immediately.
	ttRate.Move(sx0, 120)
	ttRate.Advance(50 * time.Millisecond)
	_, pausedRow18Y, _ := gripCenter(t, ttRate, "Row 18", 19, 20)
	ttRate.Advance(300 * time.Millisecond)
	_, stillPausedRow18Y, _ := gripCenter(t, ttRate, "Row 18", 19, 20)
	if abs := stillPausedRow18Y - pausedRow18Y; abs < -.5 || abs > .5 {
		t.Fatalf("auto-scroll kept moving after leaving edge zone: %v -> %v", pausedRow18Y, stillPausedRow18Y)
	}
	ttRate.Release(sx0, 120)
	ttRate.Frame()
	if ttRate.FramePending() {
		t.Fatal("auto-scroll left pending frames after release")
	}
}

func TestRowTurnoverKeepsWindowHandlesBounded(t *testing.T) {
	state := new(reorderlist.State)
	var rows []reorderlist.Item
	setRow := func(id string) { rows = []reorderlist.Item{{ID: "retained", Title: "Retained"}, {ID: id, Title: id}} }
	setRow("Initial row")
	var registered int
	tt := ui.NewTester(func(c *ui.Context) {
		reorderlist.List(c, state, rows, reorderlist.Options{Height: 180, ReduceMotion: true, OnReorder: func(reorderlist.Move) {}})
		// MyGo registers native focus handles for the lifetime of the window.
		registered = reflect.ValueOf(c).Elem().FieldByName("rt").Elem().FieldByName("refs").Len()
	}, 640, 480)
	tt.Frame()
	want := registered
	for i := range 10 {
		id := fmt.Sprintf("Replacement %d", i)
		setRow(id)
		tt.Frame()
		if !tt.HasText(id) {
			t.Fatalf("replacement %q did not render", id)
		}
		if registered != want {
			t.Fatalf("replacement %d registered %d handles, want %d", i, registered, want)
		}
	}
	for range 10 {
		state = new(reorderlist.State)
		tt.Frame()
		if registered != want {
			t.Fatalf("replacement State registered %d handles, want %d", registered, want)
		}
	}
}

func TestFocusHandleWaitsForAnEnabledGrip(t *testing.T) {
	for _, start := range []string{"empty", "missing", "disabled", "blocked"} {
		t.Run(start, func(t *testing.T) {
			var state reorderlist.State
			ready := false
			tt := ui.NewTester(func(c *ui.Context) {
				items := []reorderlist.Item{{ID: "a", Title: "Alpha"}, {ID: "b", Title: "Beta"}}
				if !ready {
					switch start {
					case "empty":
						items = nil
					case "missing":
						items[1] = reorderlist.Item{ID: "c", Title: "Gamma"}
					case "disabled":
						items[1].Disabled = true
					}
				}
				reorderlist.List(c, &state, items, reorderlist.Options{
					ReduceMotion: true,
					OnReorder:    func(reorderlist.Move) {},
					CanMove:      func(m reorderlist.Move) bool { return ready || start != "blocked" || m.ID != "b" },
				})
			}, 640, 480)
			tt.SetLocale("en")
			state.FocusHandle(nil, "b")
			tt.Frame()
			ready = true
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
	tt := ui.NewTester(func(c *ui.Context) {
		reorderlist.List(c, &state, items, reorderlist.Options{
			ReduceMotion: true, OnReorder: func(m reorderlist.Move) { moves = append(moves, m) },
		})
	}, 600, 440)
	tt.SetLocale("en")
	x, y, _ := gripCenter(t, tt, "Alpha", 1, 3)
	_, bottom, _ := gripCenter(t, tt, "Gamma", 3, 3)
	tt.Press(x, y)
	tt.Move(x, bottom)
	if !state.Dragging() {
		t.Fatal("drag did not lift")
	}
	tt.SetWindowHidden(true)
	if state.Dragging() || state.ActiveID() != "" {
		t.Error("native window hide left the drag active")
	}
	tt.SetWindowHidden(false)
	tt.Release(x, bottom)
	if len(moves) != 0 {
		t.Fatalf("release after hide committed a move: %v", moves)
	}
}

func TestDisablingListUntilNextBuildCancelsPress(t *testing.T) {
	var state reorderlist.State
	disabled := false
	items := []reorderlist.Item{{ID: "a", Title: "Alpha"}, {ID: "b", Title: "Beta"}, {ID: "c", Title: "Gamma"}}
	var moves []reorderlist.Move
	tt := ui.NewTester(func(c *ui.Context) {
		reorderlist.List(c, &state, items, reorderlist.Options{
			Disabled: disabled, ReduceMotion: true, OnReorder: func(m reorderlist.Move) { moves = append(moves, m) },
		})
	}, 600, 440)
	tt.SetLocale("en")
	x, y, _ := gripCenter(t, tt, "Alpha", 1, 3)
	_, middle, _ := gripCenter(t, tt, "Beta", 2, 3)
	_, bottom, _ := gripCenter(t, tt, "Gamma", 3, 3)
	tt.Press(x, y)
	tt.Move(x, middle)
	if !state.Dragging() {
		t.Fatal("drag did not lift")
	}
	disabled = true
	tt.Frame()
	disabled = false
	tt.Frame()
	tt.Move(x, bottom)
	if state.Dragging() || state.ActiveID() != "" {
		t.Error("re-enabling the list resurrected the original press")
	}
	tt.Release(x, bottom)
	if len(moves) != 0 {
		t.Fatalf("release of canceled press = %v", moves)
	}
}

func TestReleaseOutsideWindowCancelsDrag(t *testing.T) {
	var state reorderlist.State
	items := []reorderlist.Item{{ID: "a", Title: "Alpha"}, {ID: "b", Title: "Beta"}, {ID: "c", Title: "Gamma"}}
	var moves []reorderlist.Move
	tt := ui.NewTester(func(c *ui.Context) {
		reorderlist.List(c, &state, items, reorderlist.Options{
			ReduceMotion: true, OnReorder: func(m reorderlist.Move) { moves = append(moves, m) },
		})
	}, 600, 440)
	tt.SetLocale("en")
	x, y, _ := gripCenter(t, tt, "Alpha", 1, 3)
	_, bottom, _ := gripCenter(t, tt, "Gamma", 3, 3)
	tt.Press(x, y)
	tt.Move(x, bottom)
	if state.TargetIndex() != 2 {
		t.Fatal("drag did not preview the last slot")
	}
	tt.Move(-20, bottom)
	tt.Release(-20, bottom)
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
					disabled, moves := false, 0
					items := []reorderlist.Item{{ID: "a", Title: "Alpha"}, {ID: "b", Title: "Beta"}, {ID: "c", Title: "Gamma"}}
					o := reorderlist.Options{ReduceMotion: true, OnReorder: func(reorderlist.Move) { moves++ }}
					if wholeRow {
						o.DragHandle = reorderlist.HandleRow
					}
					tt := ui.NewTester(func(c *ui.Context) {
						ui.Column(c).Fill().Disabled(disabled).Children(func() {
							reorderlist.List(c, &state, items, o)
						})
					}, 600, 440)
					tt.SetLocale("en")
					x, y, _ := gripCenter(t, tt, "Alpha", 1, 3)
					_, middle, _ := gripCenter(t, tt, "Beta", 2, 3)
					_, bottom, _ := gripCenter(t, tt, "Gamma", 3, 3)
					if wholeRow {
						label, _ := tt.Find("Alpha")
						x = label.X + 5
					}
					tt.Press(x, y)
					tt.Move(x, middle)
					if !state.Dragging() {
						t.Fatal("drag did not lift")
					}
					disabled = true
					tt.Frame()
					if reenable {
						disabled = false
						tt.Frame()
					}
					tt.Move(x, bottom)
					if state.Dragging() || state.ActiveID() != "" {
						t.Error("ancestor disable left the captured gesture active")
					}
					if outside {
						x = -20
						tt.Move(x, bottom)
					}
					tt.Release(x, bottom)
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
			scale := float32(1)
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Width(tc.width).TransformOrigin(0, 0).Scale(scale, scale).Children(func() {
					reorderlist.List(c, &state, []reorderlist.Item{{ID: "a", Title: "Alpha", Trailing: func(c *ui.Context) {
						ui.Text(c, "Accessory")
					}}}, reorderlist.Options{ReduceMotion: true})
				})
			}, 650, 440)
			for _, scale = range []float32{1, tc.scale} {
				tt.Frame()
				tt.Frame()
				title, titleOK := tt.Find("Alpha")
				accessory, accessoryOK := tt.Find("Accessory")
				if !titleOK || !accessoryOK || (accessory.Y > title.Y+title.H) != tc.stacked {
					t.Fatalf("width %v at scale %v: title=%+v accessory=%+v, want stacked=%t", tc.width, scale, title, accessory, tc.stacked)
				}
			}
		})
	}
}

func TestGripInsetMirrorsWithDirection(t *testing.T) {
	var state reorderlist.State
	items := []reorderlist.Item{{ID: "a", Title: "Alpha"}, {ID: "b", Title: "Beta"}}
	tt := ui.NewTester(func(c *ui.Context) {
		reorderlist.List(c, &state, items, reorderlist.Options{ReduceMotion: true, OnReorder: func(reorderlist.Move) {}}).Width(320)
	}, 320, 240)
	lx, _, _ := gripCenter(t, tt, "Alpha", 1, 2)
	tt.SetDirection(ui.RightToLeft)
	rx, _, _ := gripCenter(t, tt, "Alpha", 1, 2)
	if diff := lx + rx - 320; diff < -1 || diff > 1 {
		t.Fatalf("grip centers %.1f and %.1f are asymmetric", lx, rx)
	}
}

func TestKeyboardMoveSyncsOrdinalWithRowMotion(t *testing.T) {
	var state reorderlist.State
	items := []reorderlist.Item{
		{ID: "a", Title: "Alpha"},
		{ID: "b", Title: "Beta"},
		{ID: "c", Title: "Gamma"},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(16).Children(func() {
			c.Key("list")
			reorderlist.List(c, &state, items, reorderlist.Options{
				OnReorder: func(m reorderlist.Move) {
					items = reorderlist.MoveSlice(items, m.From, m.To)
				},
			})
		})
	}, 520, 360)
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

	state.FocusHandle(nil, "a")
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
	if !tt.FramePending() {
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
	ordAlphaMid, ok := tt.Find("02")
	if !ok {
		t.Fatal("missing Alpha moving ordinal at 32ms")
	}
	if string(cropBytes(ordAlphaMid)) == string(before01Pix) {
		t.Fatal("ordinal stayed frozen at static 01 while Alpha was already mid-flight")
	}

	// Rapid consecutive keyboard move while mid-flight advances cleanly to slot 3.
	tt.Key(0, ui.KeyDown)
	tt.Advance(time.Second)
	if items[0].ID != "b" || items[1].ID != "c" || items[2].ID != "a" {
		t.Fatalf("rapid consecutive keyboard moves produced unexpected order: %+v", items)
	}
	if tt.FramePending() {
		t.Fatal("rapid consecutive keyboard moves left pending frames after settle")
	}
	alphaSettled, _ := tt.Find("Alpha")
	ord03Settled, _ := tt.Find("03")
	if math.Abs(float64(ord03Settled.Y-alphaSettled.Y)) > 20 {
		t.Fatalf("settled Alpha (%+v) not aligned with 03 (%+v)", alphaSettled, ord03Settled)
	}
	if alphaMid.Y >= alphaSettled.Y-1 {
		t.Fatalf("Alpha had already snapped to settled Y=%.1f at 32ms (mid=%.1f)", alphaSettled.Y, alphaMid.Y)
	}
}

func TestHostDirectSwapPermutesWithoutOrdinalOscillation(t *testing.T) {
	var state reorderlist.State
	items := []reorderlist.Item{
		{ID: "a", Title: "Alpha"},
		{ID: "b", Title: "Beta"},
		{ID: "c", Title: "Gamma"},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(16).Children(func() {
			c.Key("list")
			reorderlist.List(c, &state, items, reorderlist.Options{})
		})
	}, 520, 360)
	tt.SetLocale("en")
	tt.Frame()

	alphaBefore, _ := tt.Find("Alpha")
	betaBefore, _ := tt.Find("Beta")
	// Direct host swap of stable IDs without keyboard or drag commit.
	items[0], items[1] = items[1], items[0]
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("host direct swap did not trigger FLIP motion")
	}
	// At launch (t=0), Alpha is seeded at its prior Y with its target ordinal "02"
	// already committed (no 02 -> 01 -> 02 oscillation).
	alphaLaunch, _ := tt.Find("Alpha")
	ord02Launch, ok := tt.Find("02")
	if !ok || math.Abs(float64(ord02Launch.Y-alphaLaunch.Y)) > 20 {
		t.Fatalf("host swap launch ordinal did not stay on 02 with Alpha: alpha=%+v ord02=%+v", alphaLaunch, ord02Launch)
	}
	// Verify Alpha's accessible ordinal stays at slot 2 across animation frames.
	for step := range 4 {
		tt.Advance(16 * time.Millisecond)
		if _, ok := tt.AccessByRole(ui.RoleButton, "Alpha, item 2 of 3"); !ok {
			t.Fatalf("step %d lost Alpha at item 2 of 3 during host swap", step)
		}
	}
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("host direct swap did not settle")
	}
	// Paint-only repose frames animate without rebuilding labels; trigger one
	// build frame to read the settled label boxes.
	tt.Frame()
	alphaAfter, _ := tt.Find("Alpha")
	ord02After, _ := tt.Find("02")
	if math.Abs(float64(alphaAfter.Y-betaBefore.Y)) > 2 || alphaAfter.Y <= alphaBefore.Y+20 || math.Abs(float64(ord02After.Y-alphaAfter.Y)) > 20 {
		t.Fatalf("host swap did not settle Alpha at slot 2 with 02: before=%+v betaBefore=%+v after=%+v ord02=%+v", alphaBefore, betaBefore, alphaAfter, ord02After)
	}
}

func TestPointerFocusHandleThenArrowShowsKeyboardFocusRing(t *testing.T) {
	var state reorderlist.State
	items := []reorderlist.Item{
		{ID: "a", Title: "Alpha"},
		{ID: "b", Title: "Beta"},
		{ID: "c", Title: "Gamma"},
	}
	disabled := false
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tok := theme.TokensFor(app.Theme)
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(app.Theme)
		ui.Column(c).Fill().Padding(20).Gap(12).Children(func() {
			ui.Button(c, "Focus first handle").OnClick(func() {
				if len(items) > 0 {
					state.FocusHandle(c, items[0].ID)
				}
			})
			c.Key("list")
			reorderlist.List(c, &state, items, reorderlist.Options{
				Disabled:     disabled,
				ReduceMotion: true,
				OnReorder: func(m reorderlist.Move) {
					items = reorderlist.MoveSlice(items, m.From, m.To)
				},
			})
		})
	}, 520, 420)
	tt.SetLocale("en")

	hasFocusRing := func(box ui.Rect) bool {
		img := tt.Image()
		want := tok.Focus.Ring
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

	// Move handle with Down arrow without ever pressing Tab: focus ring must appear immediately.
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	tt.Frame()
	if items[1].ID != "a" {
		t.Fatalf("Down arrow did not move Alpha to index 1: %+v", items)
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
	tt.ClickAt(movedGrip.Bounds.X+movedGrip.Bounds.W/2, movedGrip.Bounds.Y+movedGrip.Bounds.H/2)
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
	disabled = true
	tt.Frame()
	if hasFocusRing(topGrip.Bounds) {
		t.Fatal("disabled list retained keyboard focus ring")
	}
	disabled = false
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
	saved := slices.Clone(items)
	items = nil
	tt.Frame()
	items = saved
	tt.Frame()
	restoredGrip, ok := tt.AccessByRole(ui.RoleButton, "Alpha, item 2 of 3")
	if !ok {
		t.Fatal("missing restored Alpha grip")
	}
	if hasFocusRing(restoredGrip.Bounds) {
		t.Fatal("emptying and restoring list retained stale keyboard focus ring")
	}
}
