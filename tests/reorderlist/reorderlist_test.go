package reorderlist_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/reorderlist"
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
						button.IconButton(c, "Pin "+e.id, icons.Zap(), button.ButtonStyle{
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
						input.Input(c, drafts[e.id], input.InputOptions{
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
						button.IconButton(c, "Remove "+e.id, icons.X(), button.ButtonStyle{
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
