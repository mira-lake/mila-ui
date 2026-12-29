package reorderlist

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/reordercore"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestScheduleCommitDeliveryAbortsWhenProbesRemoved(t *testing.T) {
	ui.TakeTurn(t)
	var state State
	var root ui.Element
	tt := ui.NewTester(func() {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		theme.WithAppearance(app, func() {
			root = List(&state, []Item{
				{ID: "a", Title: "Alpha"},
				{ID: "b", Title: "Beta"},
			}, Options{
				Compact:   true,
				OnReorder: func(Move) {},
			})
		})
	}, 360, 200)
	defer tt.Close()
	tt.Frame()

	ctrl := state.owner
	if ctrl == nil {
		t.Fatal("missing controller")
	}
	state.drag.Commit = &reordercore.MoveCommit{
		Move:  reordercore.Move{ID: "a", From: 0, To: 1},
		Phase: reordercore.PhaseWaitForLayout,
	}
	// Remove root directly while the outer reactive owner stays alive so both delivery probes become invalid.
	root.Remove()
	ctrl.scheduleCommitDelivery()
	if state.drag.Commit != nil || ctrl.deliverRetryQueued {
		t.Fatalf("invalid delivery probes left commit or retry post active: commit=%+v retry=%v",
			state.drag.Commit, ctrl.deliverRetryQueued)
	}
	tt.Frame()
}

func TestAssistiveActivationOnDraggableSurfaceCallsOnSelect(t *testing.T) {
	ui.TakeTurn(t)
	for _, mode := range []DragHandle{HandleRow, HandleHeader} {
		name := "HandleRow"
		if mode == HandleHeader {
			name = "HandleHeader"
		}
		t.Run(name, func(t *testing.T) {
			var state State
			var selected []string
			var moves []Move
			tt := ui.NewTester(func() {
				app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
				theme.WithAppearance(app, func() {
					List(&state, []Item{
						{ID: "a", Title: "Alpha"},
						{ID: "b", Title: "Beta"},
					}, Options{
						DragHandle: mode,
						OnSelect:   func(id string) { selected = append(selected, id) },
						OnReorder:  func(m Move) { moves = append(moves, m) },
					})
				})
			}, 400, 240)
			defer tt.Close()
			tt.Frame()

			ctrl := state.owner
			rec := ctrl.rowAt(0)
			if rec == nil || !rec.surfaceEl.Valid() {
				t.Fatal("missing surface element")
			}

			// Activate surface directly via engine activate path (no pointer events),
			// matching assistive technology Press action dispatch.
			rec.surfaceEl.Focusable()
			tt.Frame()
			rec.surfaceEl.Focus()
			tt.Frame()
			tt.Key(0, ui.KeyEnter)
			if !slices.Equal(selected, []string{"a"}) {
				t.Fatalf("assistive activation on %s did not invoke OnSelect: selected=%v", name, selected)
			}

			// Pointer tap still fires OnSelect once (deduplicated between StepDrag and OnClick).
			selected = nil
			sb := rec.surfaceEl.Bounds()
			tt.ClickAt(ui.Point{X: sb.X + sb.W/2, Y: sb.Y + sb.H/2})
			if !slices.Equal(selected, []string{"a"}) {
				t.Fatalf("pointer tap on %s selected %v, want [a]", name, selected)
			}
			if len(moves) != 0 {
				t.Fatalf("unexpected moves: %+v", moves)
			}
		})
	}
}

func TestCancelPendingFollowUpKeyboardMoveClearsPriorFromOrd(t *testing.T) {
	ui.TakeTurn(t)
	for _, viaBlur := range []bool{false, true} {
		name := "state-cancel"
		if viaBlur {
			name = "grip-blur"
		}
		t.Run(name, func(t *testing.T) {
			var state State
			var otherBtn ui.Element
			entries := ui.NewSignalFunc([]Item{
				{ID: "a", Title: "Alpha"},
				{ID: "b", Title: "Beta"},
				{ID: "c", Title: "Gamma"},
			}, nil)
			tt := ui.NewTester(func() {
				app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
				theme.WithAppearance(app, func() {
					ui.Column().Children(func() {
						otherBtn = ui.Button("Other")
						List(&state, entries, Options{
							Compact: true,
							OnReorder: func(m Move) {
								entries.Set(MoveSlice(entries.Peek(), m.From, m.To))
							},
						})
					})
				})
			}, 360, 260)
			defer tt.Close()
			tt.SetLocale("en")
			tt.Frame()

			state.FocusHandle("a")
			tt.Frame()
			tt.Key(0, ui.KeyDown)
			tt.Frame()
			if entries.Peek()[0].ID != "b" || entries.Peek()[1].ID != "a" {
				t.Fatalf("move 1 not adopted: %+v", entries.Peek())
			}
			if sp, ok := state.drag.Settles["a"]; !ok || sp.FromOrd != 1 {
				t.Fatalf("expected move 1 FromOrd=1 before stepSettleLoop frame 2, got settles=%+v", state.drag.Settles)
			}

			// Start follow-up keyboard move 2, then cancel before move 2 delivers.
			if !state.owner.handleKeyboardMove("a", reordercore.KeyMoveDown) {
				t.Fatal("follow-up handleKeyboardMove failed")
			}
			if viaBlur {
				otherBtn.Focus()
			} else {
				state.Cancel()
			}
			tt.Advance(600 * time.Millisecond)

			if len(state.drag.Settles) != 0 {
				t.Fatalf("stale Settles retained after %s: %+v", name, state.drag.Settles)
			}
			afterA, _ := tt.Find("Alpha")
			afterB, _ := tt.Find("Beta")
			ord01, ok1 := tt.AccessNamed("01")
			ord02, ok2 := tt.AccessNamed("02")
			if !ok1 || !ok2 {
				t.Fatalf("missing ordinals after %s: ok1=%v ok2=%v", name, ok1, ok2)
			}
			abs32 := func(v float32) float32 {
				if v < 0 {
					return -v
				}
				return v
			}
			if abs32(ord01.Bounds.Y-afterB.Y) > 12 || abs32(ord02.Bounds.Y-afterA.Y) > 12 {
				t.Fatalf("stale move-1 ordinals stuck after %s: alphaY=%.1f betaY=%.1f ord01Y=%.1f ord02Y=%.1f",
					name, afterA.Y, afterB.Y, ord01.Bounds.Y, ord02.Bounds.Y)
			}
		})
	}
}

func TestGridRefreshDragTargetAbortsAfterOrderChangeCancelsDrag(t *testing.T) {
	ui.TakeTurn(t)
	initial := make([]GridItem, 6)
	for i := range initial {
		initial[i] = GridItem{ID: fmt.Sprintf("t%d", i), Label: fmt.Sprintf("Tile %d", i)}
	}
	curItems := slices.Clone(initial)
	var positions map[string]int
	var drag *gridDragState
	var badCanMove []Move

	readItems := func() []GridItem {
		if !slices.EqualFunc(curItems, initial, func(a, b GridItem) bool { return a.ID == b.ID }) {
			positions = gridPositions(positions, curItems)
			if drag != nil {
				drag.onOrderChanged()
			}
		} else {
			positions = gridPositions(positions, curItems)
		}
		return curItems
	}

	tt := ui.NewTester(func() {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		theme.WithAppearance(app, func() {
			c := ui.Current()
			opts := GridOptions{
				MinWidth: 120,
				Height:   64,
				CanMove: func(m Move) bool {
					if m.ID == "" || m.From < 0 || m.From >= len(curItems) || m.To < 0 || m.To >= len(curItems) {
						badCanMove = append(badCanMove, m)
					}
					return true
				},
				OnReorder: func(Move) {},
			}
			drag = newGridDragState(c, opts, readItems, func() map[string]int { return positions })
			g := ui.GridView(curItems, func(it GridItem) string { return it.ID }, func(it GridItem, r ui.ListRow) {
				drag.registerCell(it, r.Element())
				ui.Text(it.Label)
			}).CellSize(120, 64)
			scroll := ui.NewScrollState()
			g.Element.TrackScroll(scroll)
			drag.bindGrid(g, scroll, theme.TokensOf(), ui.NewSignal(false), ui.Element{})
			drag.mountOverlay()
		})
	}, 420, 260)
	defer tt.Close()
	tt.Frame()

	readItems()
	cell5 := drag.mounted["t5"]
	if cell5 == nil {
		t.Fatal("missing mounted cell t5")
	}
	r5 := cell5.el.Bounds()
	from := ui.Point{X: r5.X + r5.W/2, Y: r5.Y + r5.H/2}
	drag.pressing = true
	drag.pressID = "t5"
	drag.pressEl = cell5.el
	drag.pressOrderGen = drag.orderGen
	drag.fromIdx = 5
	drag.targetIdx = 5
	drag.lifted = true
	drag.lastWinPt = from
	if !drag.refreshDragTarget(from, false) {
		t.Fatal("initial refreshDragTarget failed")
	}

	// Shrink items without running bindItems first so refreshDragTarget's readItems()
	// synchronously triggers onOrderChanged() -> cancel(true) mid-call.
	curItems = slices.Clone(initial[:4])
	r0 := drag.mounted["t0"].el.Bounds()
	pt0 := ui.Point{X: r0.X + r0.W/2, Y: r0.Y + r0.H/2}
	if drag.refreshDragTarget(pt0, false) {
		t.Fatal("refreshDragTarget returned true after order change canceled drag")
	}
	if len(badCanMove) != 0 {
		t.Fatalf("CanMove called with out-of-bounds or empty-ID move: %+v", badCanMove)
	}
	if drag.landingWell.Visible {
		t.Fatalf("ghost landing well remained visible after canceled refreshDragTarget: %+v", drag.landingWell)
	}
	for id, rec := range drag.mounted {
		if rec.target.Peek() != (ui.Point{}) {
			t.Fatalf("tile %q retained displaced target pose after cancel: %+v", id, rec.target.Peek())
		}
	}
}

func BenchmarkListSameSlotPointerStep(b *testing.B) {
	items := make([]Item, 64)
	for i := range items {
		items[i] = Item{
			ID:     fmt.Sprintf("item-%02d", i),
			Title:  fmt.Sprintf("Item %02d", i),
			Detail: "Benchmark row",
		}
	}
	var state State
	tt := ui.NewTester(func() {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		theme.WithAppearance(app, func() {
			List(&state, items, Options{
				Compact:   true,
				OnReorder: func(Move) {},
			})
		})
	}, 440, 3200)
	defer tt.Close()
	tt.Frame()

	ctrl := state.owner
	rec := ctrl.rowAt(0)
	gb := rec.gripEl.Bounds()
	start := ui.Point{X: gb.X + gb.W/2, Y: gb.Y + gb.H/2}
	tt.Press(start, 0)
	lifted := ui.Point{X: start.X, Y: start.Y + 10}
	tt.MoveTo(lifted)
	if !state.Dragging() {
		b.Fatal("benchmark drag did not lift")
	}

	b.ReportAllocs()
	b.ResetTimer()
	dx := float32(1)
	for b.Loop() {
		ctrl.ptr.lastLocalX += dx
		ctrl.runPointerStep(0, false, reordercore.SourceSample{Pressed: true, Dragging: true, DX: dx}, false)
		dx = -dx
	}
	b.StopTimer()
	tt.Key(0, ui.KeyEscape)
	tt.Release(lifted)
}

func TestConsumePendingFocusRestoreRefusesExternalFocusOverlayAndInactiveWindow(t *testing.T) {
	ui.TakeTurn(t)
	var state State
	var otherBtn ui.Element
	var overlayBtn ui.Element
	showOverlay := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		theme.WithAppearance(app, func() {
			ui.Column().Children(func() {
				otherBtn = ui.Button("ExternalBtn")
				List(&state, []Item{
					{ID: "a", Title: "Alpha"},
					{ID: "b", Title: "Beta"},
				}, Options{
					Compact:   true,
					OnReorder: func(Move) {},
				})
				ui.Show(showOverlay, func() {
					ui.Overlay(func() {
						overlayBtn = ui.Button("OverlayBtn")
					})
				})
			})
		})
	}, 360, 260)
	defer tt.Close()
	tt.SetLocale("en")
	tt.Frame()

	ctrl := state.owner
	recA := ctrl.rowAt(0)
	if ctrl == nil || recA == nil || !recA.gripEl.Valid() {
		t.Fatal("missing controller or Alpha record")
	}
	queueRestore := func() {
		state.focus.PendingFocusID = "a"
		ctrl.pendingFocusIsRestore = true
	}

	// 1. Focus held by external widget in main view -> automatic restore must not steal.
	otherBtn.Focus()
	tt.Frame()
	queueRestore()
	ctrl.consumePendingFocusAndReveal()
	tt.Frame()
	if !ui.Untrack(otherBtn.Focused) || ui.Untrack(recA.gripEl.Focused) {
		t.Fatalf("consumePendingFocusAndReveal stole focus from external button: other=%v alpha=%v",
			ui.Untrack(otherBtn.Focused), ui.Untrack(recA.gripEl.Focused))
	}
	if ctrl.pendingFocusIsRestore || state.focus.PendingFocusID != "" {
		t.Fatalf("expected restore state cleared after refusal: isRestore=%v pendingID=%q",
			ctrl.pendingFocusIsRestore, state.focus.PendingFocusID)
	}

	// 2. Focus held inside an overlay -> automatic restore must not steal.
	showOverlay.Set(true)
	tt.Frame()
	overlayBtn.Focus()
	tt.Frame()
	queueRestore()
	ctrl.consumePendingFocusAndReveal()
	tt.Frame()
	if !ui.Untrack(overlayBtn.Focused) || ui.Untrack(recA.gripEl.Focused) {
		t.Fatalf("consumePendingFocusAndReveal stole focus from overlay button: overlay=%v alpha=%v",
			ui.Untrack(overlayBtn.Focused), ui.Untrack(recA.gripEl.Focused))
	}
	showOverlay.Set(false)
	tt.Frame()

	// 3. Window inactive -> automatic restore must not focus grip.
	tt.SetFocused(false)
	tt.SetWindowActive(false)
	queueRestore()
	ctrl.consumePendingFocusAndReveal()
	tt.Frame()
	if ui.Untrack(recA.gripEl.Focused) {
		t.Fatal("consumePendingFocusAndReveal focused grip while window was inactive")
	}
	tt.SetWindowActive(true)
	tt.SetFocused(true)
	tt.Frame()

	// 4. Focus dropped (nobody holds focus) while window active -> automatic restore succeeds.
	ctrl.ctx().Blur()
	tt.Frame()
	queueRestore()
	ctrl.consumePendingFocusAndReveal()
	tt.Frame()
	if !ui.Untrack(recA.gripEl.Focused) {
		t.Fatal("consumePendingFocusAndReveal failed to restore dropped focus while window was active")
	}

	// 5. Explicit FocusHandle still focuses Alpha even when an external button holds focus.
	otherBtn.Focus()
	tt.Frame()
	state.FocusHandle("a")
	tt.Frame()
	if !ui.Untrack(recA.gripEl.Focused) || ui.Untrack(otherBtn.Focused) {
		t.Fatalf("explicit FocusHandle did not move focus from external button: other=%v alpha=%v",
			ui.Untrack(otherBtn.Focused), ui.Untrack(recA.gripEl.Focused))
	}
}

func TestRebuildRetiresListAnimations(t *testing.T) {
	ui.TakeTurn(t)
	var state State
	compact := ui.NewSignal(false)
	entries := ui.NewSignalFunc([]Item{{ID: "a", Title: "Alpha"}, {ID: "b", Title: "Beta"}, {ID: "c", Title: "Gamma"}}, nil)
	tt := ui.NewTester(func() {
		theme.WithAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}), func() {
			ui.DynamicOn(compact.Get, func(value bool) {
				List(&state, entries, Options{Compact: value, OnReorder: func(m Move) {
					entries.Set(MoveSlice(entries.Peek(), m.From, m.To))
				}})
			})
		})
	}, 360, 320)
	defer tt.Close()
	tt.Frame()
	state.FocusHandle("a")
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if entries.Peek()[1].ID != "a" || len(state.drag.Settles) == 0 {
		t.Fatal("move did not start settling")
	}
	compact.Set(true)
	tt.Advance(time.Second)
	if state.drag.DropGlowID != "" || len(state.drag.Settles) != 0 {
		t.Fatalf("replacement retained glow=%q settles=%v", state.drag.DropGlowID, state.drag.Settles)
	}
}
