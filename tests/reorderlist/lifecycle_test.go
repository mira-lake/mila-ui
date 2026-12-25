package reorderlist_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/reorderlist"
)

func TestUnavailableListStopsEdgeDrag(t *testing.T) {
	items := make([]reorderlist.Item, 20)
	for i := range items {
		id := fmt.Sprintf("Row %d", i)
		items[i] = reorderlist.Item{ID: id, Title: id}
	}
	for _, mode := range []string{"hidden", "invisible", "clipped", "disabled", "window hidden", "unmounted", "replaced viewport", "grip only"} {
		t.Run(mode, func(t *testing.T) {
			var state reorderlist.State
			original, replacement := ui.NewScrollState(), ui.NewScrollState()
			scrollSig := ui.NewSignal(original)
			interrupt := ui.NewSignal(false)
			escapes, moves := 0, 0
			tt := testkit.New(t, func() {
				ui.Shortcut(0, ui.KeyEscape, func() { escapes++ })
				ui.DynamicOn(scrollSig.Get, func(sc *ui.ScrollState) {
					ui.ScrollView().Style(s.Width(s.Fill), s.Height(200)).Scrollbars(false).TrackScroll(sc).Children(func() {
						route := ui.Column().
							Hidden(func() bool { return interrupt.Get() && mode == "hidden" }).
							Disabled(func() bool { return interrupt.Get() && mode == "disabled" }).
							Style(
								s.Width(s.Fill),
								s.Dynamic(func() s.Attr {
									if interrupt.Get() && mode == "invisible" {
										return s.Invisible(true)
									}
									if interrupt.Get() && mode == "clipped" {
										return s.Translate(800, 0)
									}
									return s.Of()
								}),
							)
						route.Children(func() {
							ui.Show(func() bool { return !(interrupt.Get() && mode == "unmounted") }, func() {
								if mode == "grip only" {
									ui.DynamicOn(func() reorderlist.DragHandle {
										if !interrupt.Get() {
											return reorderlist.HandleRow
										}
										return reorderlist.HandleGripOnly
									}, func(handle reorderlist.DragHandle) {
										reorderlist.List(&state, items, reorderlist.Options{
											Scroll:     sc,
											DragHandle: handle,
											Wrap:       true,
											OnSelect:   func(string) { t.Error("drag release selected the row") },
											OnReorder:  func(reorderlist.Move) { moves++ },
										})
									})
									return
								}
								reorderlist.List(&state, items, reorderlist.Options{
									Scroll:    sc,
									OnReorder: func(reorderlist.Move) { moves++ },
								})
							})
						})
					})
				})
			}, testkit.WithSize(420, 260), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			x, y, _ := gripCenter(t, tt, items[0].Title, 1, len(items))
			if mode == "grip only" {
				body, ok := tt.Find(items[0].Title)
				if !ok {
					t.Fatal("missing drag surface")
				}
				x, y = body.X+body.W/2, body.Y+body.H/2
			}
			tt.Press(ui.Point{X: x, Y: y}, 0)
			const edge = 195
			tt.MoveTo(ui.Point{X: x, Y: edge})
			startY := scrollSig.Peek().Y()
			tt.Advance(64 * time.Millisecond)
			if !state.Dragging() || state.TargetIndex() <= 0 || scrollSig.Peek().Y() <= startY {
				t.Fatalf("edge drag did not scroll towards a new slot: target=%d scroll=%v -> %v", state.TargetIndex(), startY, scrollSig.Peek().Y())
			}

			interrupt.Set(true)
			if mode == "replaced viewport" {
				scrollSig.Set(replacement)
			}
			tt.SetWindowHidden(mode == "window hidden")
			tt.Frame()
			tt.Frame()
			if state.Dragging() || state.ActiveID() != "" || state.TargetIndex() != -1 {
				t.Fatalf("unavailable list kept its pointer preview: dragging=%v active=%q target=%d", state.Dragging(), state.ActiveID(), state.TargetIndex())
			}
			stoppedY := scrollSig.Peek().Y()
			if mode == "replaced viewport" && stoppedY != 0 {
				t.Fatalf("old drag scrolled the replacement viewport to %v", stoppedY)
			}
			tt.Advance(96 * time.Millisecond)
			if scrollSig.Peek().Y() != stoppedY || tt.Timers() != 0 {
				t.Fatalf("edge timer still ran: scroll %v -> %v, timers=%d", stoppedY, scrollSig.Peek().Y(), tt.Timers())
			}
			if mode != "window hidden" {
				tt.Key(0, ui.KeyEscape)
				if escapes != 1 {
					t.Fatalf("window received %d Escapes", escapes)
				}
			}
			interrupt.Set(false)
			tt.SetWindowHidden(false)
			tt.Frame()
			tt.Frame()
			tt.MoveTo(ui.Point{X: x, Y: edge - 10})
			if state.ActiveID() != "" {
				t.Fatal("restoring the list resumed the canceled press")
			}
			tt.Release(ui.Point{X: x, Y: edge - 10})
			if moves != 0 {
				t.Fatalf("canceled release emitted %d moves", moves)
			}
		})
	}
}

func TestStateSwapIsolatesCapturedRow(t *testing.T) {
	for _, tc := range []struct {
		name   string
		handle reorderlist.DragHandle
		height float32
		lifted bool
	}{
		{name: "pressed grip"},
		{name: "lifted body in viewport", handle: reorderlist.HandleRow, height: 180, lifted: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var a, b reorderlist.State
			current := ui.NewSignal(&a)
			items := ui.NewSignalFunc([]reorderlist.Item{{ID: "a", Title: "First"}, {ID: "b", Title: "Second"}}, nil)
			moves := make(map[*reorderlist.State][]reorderlist.Move)
			tt := testkit.New(t, func() {
				ui.DynamicOn(current.Get, func(st *reorderlist.State) {
					reorderlist.List(st, items, reorderlist.Options{
						Height:     tc.height,
						DragHandle: tc.handle,
						OnReorder: func(m reorderlist.Move) {
							owner := current.Peek()
							moves[owner] = append(moves[owner], m)
							items.Set(reorderlist.MoveSlice(items.Peek(), m.From, m.To))
						},
					})
				})
			}, testkit.WithSize(520, 300), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			x, y, _ := gripCenter(t, tt, "First", 1, 2)
			_, end, _ := gripCenter(t, tt, "Second", 2, 2)
			if tc.handle == reorderlist.HandleRow {
				body, ok := tt.Find("First")
				if !ok {
					t.Fatal("missing row body")
				}
				x, y = body.X+body.W/2, body.Y+body.H/2
			}
			tt.Press(ui.Point{X: x, Y: y}, 0)
			if tc.lifted {
				tt.MoveTo(ui.Point{X: x, Y: end})
			}
			if a.ActiveID() != "a" || a.Dragging() != tc.lifted {
				t.Fatalf("original owner did not capture the row: active=%q dragging=%v", a.ActiveID(), a.Dragging())
			}
			current.Set(&b)
			tt.Frame()
			tt.MoveTo(ui.Point{X: x, Y: end + 4})
			if a.ActiveID() != "" || b.ActiveID() != "" {
				t.Fatalf("stale press after replacing State: old=%q new=%q", a.ActiveID(), b.ActiveID())
			}
			tt.Release(ui.Point{X: x, Y: end + 4})
			if len(moves) != 0 {
				t.Fatal("releasing the old press emitted a move")
			}
			tt.Press(ui.Point{X: x, Y: y}, 0)
			tt.MoveTo(ui.Point{X: x, Y: end})
			if !b.Dragging() {
				t.Fatal("new owner did not accept a fresh drag")
			}
			tt.Release(ui.Point{X: x, Y: end})
			if len(moves[&a]) != 0 || !slices.Equal(moves[&b], []reorderlist.Move{{ID: "a", From: 0, To: 1}}) {
				t.Fatalf("fresh drop: old=%v new=%v", moves[&a], moves[&b])
			}
		})
	}
}

func TestHideInReorderInputFrame(t *testing.T) {
	for _, inputKind := range []string{"pointer", "keyboard"} {
		t.Run(inputKind, func(t *testing.T) {
			var state reorderlist.State
			hidden := ui.NewSignal(false)
			moves := 0
			items := []reorderlist.Item{{ID: "a", Title: "First"}, {ID: "b", Title: "Second"}}
			tt := testkit.New(t, func() {
				ui.Column().Hidden(hidden).Children(func() {
					reorderlist.List(&state, items, reorderlist.Options{
						OnReorder: func(reorderlist.Move) { moves++ },
					})
				})
			}, testkit.WithSize(420, 260), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			x, y, _ := gripCenter(t, tt, "First", 1, 2)
			_, toY, _ := gripCenter(t, tt, "Second", 2, 2)
			if inputKind == "pointer" {
				tt.Press(ui.Point{X: x, Y: y}, 0)
				tt.MoveTo(ui.Point{X: x, Y: toY})
				if state.TargetIndex() != 1 {
					t.Fatal("drag did not reach the second slot")
				}
				hidden.Set(true)
				tt.Release(ui.Point{X: x, Y: toY})
			} else {
				state.FocusHandle("a")
				tt.Frame()
				if !tt.Focused("First, item 1 of 2") {
					t.Fatal("first grip was not focused")
				}
				hidden.Set(true)
				tt.Key(0, ui.KeyDown)
			}
			if moves != 0 || state.ActiveID() != "" {
				t.Fatalf("input in hiding frame committed: moves=%d active=%q", moves, state.ActiveID())
			}
			hidden.Set(false)
			tt.Frame()
			tt.Frame()
			state.FocusHandle("a")
			tt.Frame()
			tt.Key(0, ui.KeyDown)
			if moves != 1 {
				t.Fatalf("fresh keyboard move after showing the list: got %d", moves)
			}
		})
	}
}

func TestInvalidatedItemIDsCancelHeldGrip(t *testing.T) {
	for _, replacement := range []string{"idx-0", "", "new"} {
		t.Run(fmt.Sprintf("replace with %q", replacement), func(t *testing.T) {
			var state reorderlist.State
			items := ui.NewSignalFunc([]reorderlist.Item{{ID: "idx-0", Title: "Row"}, {ID: "second", Title: "Row"}}, nil)
			moves := 0
			tt := testkit.New(t, func() {
				reorderlist.List(&state, items, reorderlist.Options{
					OnReorder: func(reorderlist.Move) { moves++ },
				})
			}, testkit.WithSize(420, 260), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			x, y, _ := gripCenter(t, tt, "Row", 1, 2)
			_, toY, _ := gripCenter(t, tt, "Row", 2, 2)
			tt.Press(ui.Point{X: x, Y: y}, 0)
			tt.MoveTo(ui.Point{X: x, Y: toY})
			if state.TargetIndex() != 1 {
				t.Fatal("equal titles prevented a valid drag")
			}
			next := slices.Clone(items.Peek())
			next[1].ID = replacement
			items.Set(next)
			tt.Frame()
			if state.ActiveID() != "" {
				t.Fatal("changing a destination ID in place kept the gesture active")
			}
			restored := slices.Clone(items.Peek())
			restored[1].ID = "second"
			items.Set(restored)
			tt.Frame()
			tt.MoveTo(ui.Point{X: x, Y: toY + 5})
			tt.Release(ui.Point{X: x, Y: toY + 5})
			if moves != 0 {
				t.Fatal("restoring the IDs revived the old drag")
			}
		})
	}
}

func TestListUnavailableAtMoveDelivery(t *testing.T) {
	for _, inputKind := range []string{"pointer", "keyboard"} {
		for _, change := range []string{"hidden", "invisible", "clipped", "disabled", "replaced destination", "replaced grouped destination"} {
			t.Run(inputKind+"/"+change, func(t *testing.T) {
				var state reorderlist.State
				items := ui.NewSignalFunc([]reorderlist.Item{{ID: "a", Title: "First"}, {ID: "b", Title: "Second"}}, nil)
				interrupt := ui.NewSignal(false)
				arm := false
				moves := 0
				applyInterrupt := func() {
					interrupt.Set(true)
					if change == "replaced destination" || change == "replaced grouped destination" {
						next := slices.Clone(items.Peek())
						next[1].ID = "replacement"
						items.Set(next)
					}
				}
				tt := testkit.New(t, func() {
					c := ui.Current()
					route := ui.Column().
						Hidden(func() bool { return interrupt.Get() && change == "hidden" }).
						Disabled(func() bool { return interrupt.Get() && change == "disabled" }).
						Style(
							s.Width(s.Fill),
							s.Dynamic(func() s.Attr {
								if interrupt.Get() && change == "invisible" {
									return s.Invisible(true)
								}
								if interrupt.Get() && change == "clipped" {
									return s.Translate(800, 0)
								}
								return s.Of()
							}),
						)
					route.ObserveInput(func(ev ui.InputEvent) {
						if !arm {
							return
						}
						if (inputKind == "pointer" && ev.Kind == ui.InputPointerUp) ||
							(inputKind == "keyboard" && ev.Kind == ui.InputKeyDown) {
							// The input frame was visible. Interrupt before move delivery runs.
							arm = false
							c.Post(applyInterrupt)
						}
					})
					route.Children(func() {
						options := reorderlist.Options{}
						if change == "replaced grouped destination" {
							reorderlist.Groups(&state, func() []reorderlist.Group {
								return []reorderlist.Group{{ID: "queue", Title: "Queue", Items: items.Get()}}
							}, reorderlist.GroupOptions{
								List:   options,
								OnMove: func(reorderlist.GroupMove) { moves++ },
							})
						} else {
							options.OnReorder = func(reorderlist.Move) { moves++ }
							reorderlist.List(&state, items, options)
						}
					})
				}, testkit.WithSize(420, 260), testkit.WithReduceMotion(true))
				tt.SetLocale("en")
				x, y, _ := gripCenter(t, tt, "First", 1, 2)
				_, end, _ := gripCenter(t, tt, "Second", 2, 2)

				if inputKind == "pointer" {
					tt.Press(ui.Point{X: x, Y: y}, 0)
					tt.MoveTo(ui.Point{X: x, Y: end})
					target := 1
					if change == "replaced grouped destination" {
						target++ // The group header has a slot.
					}
					if state.TargetIndex() != target {
						t.Fatalf("drag did not reach slot %d, got %d", target, state.TargetIndex())
					}
					arm = true
					tt.Release(ui.Point{X: x, Y: end})
				} else {
					state.FocusHandle("a")
					tt.Frame()
					arm = true
					tt.Key(0, ui.KeyDown)
				}
				if !interrupt.Peek() || moves != 0 || state.ActiveID() != "" {
					t.Fatalf("unavailable at delivery: interrupted=%v moves=%d active=%q", interrupt.Peek(), moves, state.ActiveID())
				}
				tt.Advance(96 * time.Millisecond)
				if tt.FrameRequested() || tt.Timers() != 0 {
					t.Fatalf("idle frames/timers after cancellation: frame=%v timers=%d", tt.FrameRequested(), tt.Timers())
				}
				interrupt.Set(false)
				if change == "replaced destination" || change == "replaced grouped destination" {
					next := slices.Clone(items.Peek())
					next[1].ID = "b"
					items.Set(next)
				}
				tt.Frame()
				tt.Frame()
				// Re-enabling must never replay the suppressed commit.
				if moves != 0 {
					t.Fatalf("restoring availability replayed suppressed move: %d", moves)
				}
				state.FocusHandle("a")
				tt.Frame()
				tt.Key(0, ui.KeyDown)
				if moves != 1 {
					t.Fatalf("fresh move after restoring availability: got %d", moves)
				}
			})
		}
	}
}

func TestOnReorderDispatchesOutsidePaint(t *testing.T) {
	var state reorderlist.State
	items := ui.NewSignalFunc([]reorderlist.Item{{ID: "a", Title: "First"}, {ID: "b", Title: "Second"}}, nil)
	inPaint := false
	dispatched := 0
	tt := testkit.New(t, func() {
		root := ui.Column().Style(s.Width(s.Fill))
		root.Children(func() {
			reorderlist.List(&state, items, reorderlist.Options{
				OnReorder: func(m reorderlist.Move) {
					dispatched++
					if inPaint {
						t.Errorf("OnReorder dispatched during paint phase")
					}
					items.Set(reorderlist.MoveSlice(items.Peek(), m.From, m.To))
				},
			})
		})
		root.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
			inPaint = true
			defer func() { inPaint = false }()
		})
	}, testkit.WithSize(420, 260), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	state.FocusHandle("a")
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	if dispatched != 1 {
		t.Fatalf("expected 1 reorder dispatch, got %d", dispatched)
	}
	got := items.Peek()
	if got[0].ID != "b" || got[1].ID != "a" {
		t.Fatalf("items did not reorder: %+v", got)
	}
}

func TestReleaseCanMoveObservesIdleStateAndSurvivesCancel(t *testing.T) {
	var state reorderlist.State
	items := ui.NewSignalFunc([]reorderlist.Item{{ID: "a", Title: "First"}, {ID: "b", Title: "Second"}}, nil)
	trackingRelease := false
	releaseChecks := 0
	var sawDragging bool
	var sawActive string
	sawTarget := 99
	moves := 0

	tt := testkit.New(t, func() {
		reorderlist.List(&state, items, reorderlist.Options{
			CanMove: func(m reorderlist.Move) bool {
				if trackingRelease && releaseChecks == 0 {
					releaseChecks++
					sawDragging = state.Dragging()
					sawActive = state.ActiveID()
					sawTarget = state.TargetIndex()
					state.Cancel()
				}
				return true
			},
			OnReorder: func(m reorderlist.Move) {
				moves++
				items.Set(reorderlist.MoveSlice(items.Peek(), m.From, m.To))
			},
		})
	}, testkit.WithSize(420, 260), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	x, y, _ := gripCenter(t, tt, "First", 1, 2)
	_, endY, _ := gripCenter(t, tt, "Second", 2, 2)
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.MoveTo(ui.Point{X: x, Y: endY})
	if !state.Dragging() || state.ActiveID() != "a" || state.TargetIndex() != 1 {
		t.Fatalf("drag did not reach slot 1: dragging=%v active=%q target=%d", state.Dragging(), state.ActiveID(), state.TargetIndex())
	}

	trackingRelease = true
	tt.Release(ui.Point{X: x, Y: endY})
	tt.Advance(200 * time.Millisecond)

	if releaseChecks != 1 {
		t.Fatalf("release CanMove checks = %d, want 1", releaseChecks)
	}
	if sawDragging || sawActive != "" || sawTarget != -1 {
		t.Fatalf("release CanMove observed non-idle state: dragging=%v active=%q target=%d", sawDragging, sawActive, sawTarget)
	}
	got := items.Peek()
	if moves != 1 || got[0].ID != "b" || got[1].ID != "a" {
		t.Fatalf("release after Cancel in CanMove: moves=%d order=[%s,%s]", moves, got[0].ID, got[1].ID)
	}
}

func TestGroupCollapsePreservesFocusWithoutProbeChurn(t *testing.T) {
	var state reorderlist.State
	collapsed := ui.NewSignal(false)
	wrapDisabled := ui.NewSignal(false)
	toggles := 0
	var outsideFocus int

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			outside := ui.ButtonBase().Label("Outside").Style(s.Width(80), s.Height(28))
			outside.OnFocus(func(focused bool) {
				if focused {
					outsideFocus++
				}
			})
			ui.Column().Style(s.Width(s.Fill)).Disabled(wrapDisabled).Children(func() {
				reorderlist.Groups(&state, func() []reorderlist.Group {
					return []reorderlist.Group{{
						ID:        "g1",
						Title:     "Primary",
						Collapsed: collapsed.Get(),
						Items: []reorderlist.Item{
							{ID: "a", Title: "Alpha"},
							{ID: "b", Title: "Beta"},
						},
					}}
				}, reorderlist.GroupOptions{
					OnToggleCollapse: func(_ string, next bool) {
						toggles++
						collapsed.Set(next)
					},
				})
			})
		})
	}, testkit.WithSize(420, 260), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	if err := tt.Focus("Collapse group Primary"); err != nil {
		t.Fatal(err)
	}
	outsideFocus = 0

	// Toggle collapse via keyboard twice consecutively; focus must stay on the toggle button
	// without bouncing through any outside or probe node.
	tt.Key(0, ui.KeyEnter)
	if toggles != 1 || !collapsed.Peek() {
		t.Fatalf("first Enter collapse failed: toggles=%d collapsed=%v", toggles, collapsed.Peek())
	}
	if !tt.Focused("Expand group Primary") || outsideFocus != 0 {
		t.Fatalf("collapse did not keep focus cleanly on toggle button: focused=%v outside=%d", tt.Focused("Expand group Primary"), outsideFocus)
	}
	tt.Key(0, ui.KeyEnter)
	if toggles != 2 || collapsed.Peek() {
		t.Fatalf("second consecutive Enter expand failed: toggles=%d collapsed=%v", toggles, collapsed.Peek())
	}
	if !tt.Focused("Collapse group Primary") || outsideFocus != 0 {
		t.Fatalf("expand did not keep focus cleanly on toggle button: focused=%v outside=%d", tt.Focused("Collapse group Primary"), outsideFocus)
	}

	// Zero-frame ancestor disable negative control before click release must block toggle.
	collapseBtn, ok := tt.AccessByRole(ui.RoleButton, "Collapse group Primary")
	if !ok {
		t.Fatal("missing Collapse group Primary button")
	}
	pt := ui.Point{X: collapseBtn.Bounds.X + collapseBtn.Bounds.W/2, Y: collapseBtn.Bounds.Y + collapseBtn.Bounds.H/2}
	tt.Press(pt, 0)
	wrapDisabled.Set(true)
	tt.Release(pt)
	if toggles != 2 || collapsed.Peek() {
		t.Fatalf("zero-frame ancestor disable did not block group collapse: toggles=%d collapsed=%v", toggles, collapsed.Peek())
	}
}

func TestSameFactorySlotClosuresRebuildOnReorderSiblingMutationAndDrag(t *testing.T) {
	makeLeading := func(tag string) func() {
		return func() { ui.Text("L:" + tag) }
	}
	makeBody := func(tag string) func() {
		return func() { ui.Text("B:" + tag) }
	}
	makeTrailing := func(tag string) func() {
		return func() { ui.Text("T:" + tag) }
	}
	var actionLog []string
	makeActions := func(tag string) func() {
		return func() {
			button.Button("Act", button.Options{
				Style: button.Style{Size: button.Compact},
			}).OnClick(func() {
				actionLog = append(actionLog, tag)
			})
		}
	}

	var state reorderlist.State
	items := ui.NewSignalFunc([]reorderlist.Item{
		{
			ID:       "a",
			Title:    "Alpha",
			Leading:  makeLeading("v1"),
			Body:     makeBody("v1"),
			Trailing: makeTrailing("v1"),
			Actions:  makeActions("v1"),
		},
		{ID: "b", Title: "Beta"},
	}, nil)

	tt := testkit.New(t, func() {
		reorderlist.List(&state, items, reorderlist.Options{
			OnReorder: func(m reorderlist.Move) {
				items.Set(reorderlist.MoveSlice(items.Peek(), m.From, m.To))
			},
		})
	}, testkit.WithSize(460, 280), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	// Focus Alpha's grip to verify grip identity persists across slot rebuilds.
	state.FocusHandle("a")
	tt.Frame()
	if !tt.Focused("Alpha, item 1 of 2") {
		t.Fatal("failed to focus Alpha grip")
	}

	// 1. Simultaneous reorder + same-factory closure replacement in one Set.
	items.Set([]reorderlist.Item{
		{ID: "b", Title: "Beta"},
		{
			ID:       "a",
			Title:    "Alpha",
			Leading:  makeLeading("v2"),
			Body:     makeBody("v2"),
			Trailing: makeTrailing("v2"),
			Actions:  makeActions("v2"),
		},
	})
	tt.Frame()
	if !tt.HasText("L:v2") || !tt.HasText("B:v2") || !tt.HasText("T:v2") || tt.HasText("B:v1") {
		t.Fatalf("reorder+replace kept stale closures: %v", tt.Texts())
	}
	if !tt.Focused("Alpha, item 2 of 2") {
		t.Fatal("Alpha grip lost identity/focus during reorder+replace")
	}
	if err := tt.Click("Act"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(actionLog, []string{"v2"}) {
		t.Fatalf("reorder+replace Actions invoked %v, want [v2]", actionLog)
	}

	// 2. Sibling add + same-factory closure replacement in one Set.
	state.FocusHandle("a")
	tt.Frame()
	items.Set([]reorderlist.Item{
		{ID: "b", Title: "Beta"},
		{
			ID:       "a",
			Title:    "Alpha",
			Leading:  makeLeading("v3"),
			Body:     makeBody("v3"),
			Trailing: makeTrailing("v3"),
			Actions:  makeActions("v3"),
		},
		{ID: "c", Title: "Gamma"},
	})
	tt.Frame()
	if !tt.HasText("L:v3") || !tt.HasText("B:v3") || !tt.HasText("T:v3") || tt.HasText("B:v2") {
		t.Fatalf("sibling-add+replace kept stale closures: %v", tt.Texts())
	}
	if !tt.Focused("Alpha, item 2 of 3") {
		t.Fatal("Alpha grip lost identity/focus during sibling-add+replace")
	}
	if err := tt.Click("Act"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(actionLog, []string{"v2", "v3"}) {
		t.Fatalf("sibling-add+replace Actions invoked %v, want [v2 v3]", actionLog)
	}

	// 3. Same-factory closure replacement WHILE holding grip (active drag).
	gx, gy, _ := gripCenter(t, tt, "Alpha", 2, 3)
	tt.Press(ui.Point{X: gx, Y: gy}, 0)
	items.Set([]reorderlist.Item{
		{ID: "b", Title: "Beta"},
		{
			ID:       "a",
			Title:    "Alpha",
			Leading:  makeLeading("v4"),
			Body:     makeBody("v4"),
			Trailing: makeTrailing("v4"),
			Actions:  makeActions("v4"),
		},
		{ID: "c", Title: "Gamma"},
	})
	tt.Frame()
	tt.Release(ui.Point{X: gx, Y: gy})
	tt.Frame()
	if !tt.HasText("L:v4") || !tt.HasText("B:v4") || !tt.HasText("T:v4") || tt.HasText("B:v3") {
		t.Fatalf("mid-drag replace kept stale closures after release: %v", tt.Texts())
	}
	if err := tt.Click("Act"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(actionLog, []string{"v2", "v3", "v4"}) {
		t.Fatalf("mid-drag replace Actions invoked %v, want [v2 v3 v4]", actionLog)
	}

	// 4. Groups HeaderActions same-factory replacement across sibling group mutation.
	var hdrLog []string
	makeHdrActions := func(tag string) func() {
		return func() {
			button.Button("HdrAct", button.Options{
				Style: button.Style{Size: button.Mini},
			}).OnClick(func() {
				hdrLog = append(hdrLog, tag)
			})
		}
	}
	var gState reorderlist.State
	groups := ui.NewSignalFunc([]reorderlist.Group{
		{ID: "g1", Title: "One", HeaderActions: makeHdrActions("h1"), Items: []reorderlist.Item{{ID: "i1", Title: "Item 1"}}},
		{ID: "g2", Title: "Two", Items: []reorderlist.Item{{ID: "i2", Title: "Item 2"}}},
	}, nil)
	ttG := testkit.New(t, func() {
		reorderlist.Groups(&gState, groups, reorderlist.GroupOptions{})
	}, testkit.WithSize(420, 260), testkit.WithReduceMotion(true))
	ttG.SetLocale("en")
	groups.Set([]reorderlist.Group{
		{ID: "g2", Title: "Two", Items: []reorderlist.Item{{ID: "i2", Title: "Item 2"}}},
		{ID: "g1", Title: "One", HeaderActions: makeHdrActions("h2"), Items: []reorderlist.Item{{ID: "i1", Title: "Item 1"}}},
	})
	ttG.Frame()
	if err := ttG.Click("HdrAct"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(hdrLog, []string{"h2"}) {
		t.Fatalf("HeaderActions reorder+replace invoked %v, want [h2]", hdrLog)
	}
}

func TestFocusedActionsReplacementRetiresOldCallbackAndSiblingMutationPreservesBodyInput(t *testing.T) {
	// 1. Focused Actions button replaced -> immediate Enter/Space invokes old object ZERO times.
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		t.Run(fmt.Sprintf("key-%v", key), func(t *testing.T) {
			oldCalls, newCalls := 0, 0
			makeAction := func(counter *int) func() {
				return func() {
					button.Button("Commit", button.Options{
						Style: button.Style{Size: button.Compact},
					}).OnClick(func() {
						*counter++
					})
				}
			}
			var state reorderlist.State
			items := ui.NewSignalFunc([]reorderlist.Item{
				{ID: "a", Title: "Alpha", Actions: makeAction(&oldCalls)},
				{ID: "b", Title: "Beta"},
			}, nil)
			tt := testkit.New(t, func() {
				reorderlist.List(&state, items, reorderlist.Options{
					OnReorder: func(reorderlist.Move) {},
				})
			}, testkit.WithSize(420, 240), testkit.WithReduceMotion(true))
			tt.SetLocale("en")

			if err := tt.Focus("Commit"); err != nil {
				t.Fatal(err)
			}
			if !tt.Focused("Commit") {
				t.Fatal("failed to focus Actions button")
			}

			// Swap business object while Actions holds focus, then press Enter/Space immediately.
			items.Set([]reorderlist.Item{
				{ID: "a", Title: "Alpha", Actions: makeAction(&newCalls)},
				{ID: "b", Title: "Beta"},
			})
			tt.Key(0, key)
			if oldCalls != 0 {
				t.Fatalf("replaced focused Actions still invoked old callback: old=%d new=%d", oldCalls, newCalls)
			}
			if !tt.Focused("Alpha, item 1 of 2") {
				t.Fatalf("focus did not transfer cleanly to row grip after focused Actions replacement")
			}

			// Focusing the rebuilt Actions button invokes the new business object.
			if err := tt.Focus("Commit"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, key)
			if oldCalls != 0 || newCalls != 1 {
				t.Fatalf("rebuilt Actions callback counts: old=%d new=%d, want 0, 1", oldCalls, newCalls)
			}
		})
	}

	// 2. Updating an unrelated sibling row must NOT rebuild row A's focused Body input.
	var state reorderlist.State
	draftA := ui.NewSignal("")
	bodyA := func() {
		input.Input(draftA, input.Options{Label: prop.Str("Edit A")}).Style(s.Width(160))
	}
	items := ui.NewSignalFunc([]reorderlist.Item{
		{ID: "a", Revision: 1, Title: "Alpha", Body: bodyA},
		{ID: "b", Title: "Beta"},
	}, nil)
	tt := testkit.New(t, func() {
		reorderlist.List(&state, items, reorderlist.Options{})
	}, testkit.WithSize(420, 240), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	if err := tt.Click("Edit A"); err != nil {
		t.Fatal(err)
	}
	tt.Type("hello")
	if !tt.Focused("Edit A") || draftA.Peek() != "hello" {
		t.Fatalf("initial Body input edit failed: focused=%v draft=%q", tt.Focused("Edit A"), draftA.Peek())
	}

	// Mutate only sibling row B (and add sibling row C) keeping row A's Body closure intact.
	next := slices.Clone(items.Peek())
	next[1].Title = "Beta updated"
	next = append(next, reorderlist.Item{ID: "c", Title: "Gamma"})
	items.Set(next)
	tt.Frame()

	if !tt.Focused("Edit A") {
		t.Fatal("unrelated sibling mutation stole focus from row A's Body input")
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	if draftA.Peek() != "" {
		t.Fatalf("unrelated sibling mutation rebuilt row A's Body input and wiped undo history: draft=%q", draftA.Peek())
	}
}

func TestHandleRowReadOnlyPassesClicksToParentAndDynamicReorderIsolates(t *testing.T) {
	var state reorderlist.State
	parentClicks := 0
	moves := 0
	items := ui.NewSignalFunc([]reorderlist.Item{
		{ID: "a", Title: "Alpha Display"},
	}, nil)

	// 1. Completely read-only HandleRow list (OnReorder == nil, OnSelect == nil) inside clickable parent.
	ttRO := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Padding(8)).OnClick(func() { parentClicks++ }).Children(func() {
			reorderlist.List(&state, []reorderlist.Item{
				{ID: "a", Title: "ReadOnly Alpha"},
				{ID: "b", Title: "ReadOnly Beta"},
			}, reorderlist.Options{
				DragHandle: reorderlist.HandleRow,
			})
		})
	}, testkit.WithSize(420, 220), testkit.WithReduceMotion(true))
	ttRO.SetLocale("en")

	titleRect, ok := ttRO.Find("ReadOnly Alpha")
	if !ok {
		t.Fatal("missing ReadOnly Alpha title")
	}
	ttRO.ClickAt(ui.Point{X: titleRect.X + titleRect.W/2, Y: titleRect.Y + titleRect.H/2})
	if parentClicks != 1 {
		t.Fatalf("read-only HandleRow swallowed parent click: parentClicks=%d, want 1", parentClicks)
	}

	// 2. Dynamically enabling reorderability (1 item -> 2 items with OnReorder) transitions cleanly to isolated drag surface.
	parentClicks = 0
	var dynState reorderlist.State
	ttDyn := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Padding(8)).OnClick(func() { parentClicks++ }).Children(func() {
			reorderlist.List(&dynState, items, reorderlist.Options{
				DragHandle: reorderlist.HandleRow,
				OnReorder: func(m reorderlist.Move) {
					moves++
					items.Set(reorderlist.MoveSlice(items.Peek(), m.From, m.To))
				},
			})
		})
	}, testkit.WithSize(420, 260), testkit.WithReduceMotion(true))
	ttDyn.SetLocale("en")

	r1, ok := ttDyn.Find("Alpha Display")
	if !ok {
		t.Fatal("missing Alpha Display")
	}
	ttDyn.ClickAt(ui.Point{X: r1.X + r1.W/2, Y: r1.Y + r1.H/2})
	if parentClicks != 1 {
		t.Fatalf("non-reorderable single-item HandleRow swallowed parent click: parentClicks=%d, want 1", parentClicks)
	}

	// Add a second item so reorderability turns ON dynamically.
	items.Set([]reorderlist.Item{
		{ID: "a", Title: "Alpha Display"},
		{ID: "b", Title: "Beta Display"},
	})
	ttDyn.Frame()

	rAlpha, ok := ttDyn.Find("Alpha Display")
	if !ok {
		t.Fatal("missing Alpha Display after enabling reorder")
	}
	rBeta, ok := ttDyn.Find("Beta Display")
	if !ok {
		t.Fatal("missing Beta Display")
	}
	parentClicks = 0
	ttDyn.Press(ui.Point{X: rAlpha.X + rAlpha.W/2, Y: rAlpha.Y + rAlpha.H/2}, 0)
	ttDyn.MoveTo(ui.Point{X: rAlpha.X + rAlpha.W/2, Y: rBeta.Y + rBeta.H/2})
	ttDyn.Release(ui.Point{X: rAlpha.X + rAlpha.W/2, Y: rBeta.Y + rBeta.H/2})
	ttDyn.Frame()
	if parentClicks != 0 || moves != 1 {
		t.Fatalf("dynamically enabled HandleRow failed isolation or drag: parentClicks=%d moves=%d", parentClicks, moves)
	}
}

func TestHandleRowSingleItemWithRevisionOrPassiveBodyPassesClicksToParent(t *testing.T) {
	for _, tc := range []struct {
		name  string
		item  reorderlist.Item
		label string
	}{
		{
			name:  "revision",
			item:  reorderlist.Item{ID: "a", Title: "Alpha Revision", Revision: 1},
			label: "Alpha Revision",
		},
		{
			name: "passive_body",
			item: reorderlist.Item{
				ID:    "a",
				Title: "Alpha Body",
				Body:  func() { ui.Text("Passive Body Text") },
			},
			label: "Passive Body Text",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state reorderlist.State
			parentClicks := 0
			items := ui.NewSignalFunc([]reorderlist.Item{tc.item}, nil)

			tt := testkit.New(t, func() {
				ui.Row().Style(s.Width(s.Fill), s.Padding(8)).OnClick(func() { parentClicks++ }).Children(func() {
					reorderlist.List(&state, items, reorderlist.Options{
						DragHandle: reorderlist.HandleRow,
						OnReorder:  func(reorderlist.Move) {},
					})
				})
			}, testkit.WithSize(420, 220), testkit.WithReduceMotion(true))
			tt.SetLocale("en")

			r, ok := tt.Find(tc.label)
			if !ok {
				t.Fatalf("missing %q", tc.label)
			}
			tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
			if parentClicks != 1 {
				t.Fatalf("single-item HandleRow (%s) swallowed parent click: parentClicks=%d, want 1", tc.name, parentClicks)
			}
		})
	}
}

func TestHandleRowMidDragSiblingDeleteCleansUpAndDoesNotSelect(t *testing.T) {
	var state reorderlist.State
	selected := 0
	moves := 0
	itemA := reorderlist.Item{ID: "a", Title: "Alpha Drag", Revision: 1}
	itemB := reorderlist.Item{ID: "b", Title: "Beta Drag", Revision: 1}
	items := ui.NewSignalFunc([]reorderlist.Item{itemA, itemB}, nil)

	tt := testkit.New(t, func() {
		reorderlist.List(&state, items, reorderlist.Options{
			DragHandle: reorderlist.HandleRow,
			OnReorder: func(m reorderlist.Move) {
				moves++
				items.Set(reorderlist.MoveSlice(items.Peek(), m.From, m.To))
			},
			OnSelect: func(string) { selected++ },
		})
	}, testkit.WithSize(420, 260), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	rAlpha, ok := tt.Find("Alpha Drag")
	if !ok {
		t.Fatal("missing Alpha Drag")
	}
	rBeta, ok := tt.Find("Beta Drag")
	if !ok {
		t.Fatal("missing Beta Drag")
	}

	startPt := ui.Point{X: rAlpha.X + rAlpha.W/2, Y: rAlpha.Y + rAlpha.H/2}
	dragPt := ui.Point{X: rAlpha.X + rAlpha.W/2, Y: rBeta.Y + rBeta.H/2}
	tt.Press(startPt, 0)
	tt.MoveTo(dragPt)
	if !state.Dragging() {
		t.Fatal("expected HandleRow drag to lift before deleting sibling")
	}

	// Delete the sibling while dragging so row becomes non-reorderable mid-gesture,
	// then release over the remaining row surface.
	items.Set([]reorderlist.Item{itemA})
	tt.Frame()
	tt.Release(startPt)
	tt.Frame()

	if selected != 0 {
		t.Fatalf("mid-drag sibling deletion misfired OnSelect on release: selected=%d", selected)
	}
	if state.Dragging() {
		t.Fatal("mid-drag sibling deletion left drag state active after release")
	}

	// Restoring a second item must allow a fresh drag cleanly without stale ptr state.
	items.Set([]reorderlist.Item{itemA, itemB})
	tt.Frame()
	rAlpha2, ok := tt.Find("Alpha Drag")
	if !ok {
		t.Fatal("missing Alpha Drag after restore")
	}
	rBeta2, ok := tt.Find("Beta Drag")
	if !ok {
		t.Fatal("missing Beta Drag after restore")
	}
	pA := ui.Point{X: rAlpha2.X + rAlpha2.W/2, Y: rAlpha2.Y + rAlpha2.H/2}
	pB := ui.Point{X: rAlpha2.X + rAlpha2.W/2, Y: rBeta2.Y + rBeta2.H/2}
	tt.Press(pA, 0)
	tt.MoveTo(pB)
	tt.Release(pB)
	tt.Frame()
	if moves != 1 {
		t.Fatalf("fresh drag after mid-drag sibling delete cleanup did not commit: moves=%d, want 1", moves)
	}
}

func TestHandleRowDragEscapeYieldsToFocusedTextEditor(t *testing.T) {
	var state reorderlist.State
	items := ui.NewSignalFunc([]reorderlist.Item{
		{ID: "a", Title: "Alpha Surface"},
		{ID: "b", Title: "Beta Surface"},
	}, nil)
	editorText := ui.NewSignal("draft")
	var editor *ui.TextInputElement
	hostEscapes := 0
	moves := 0

	tt := testkit.New(t, func() {
		ui.Shortcut(0, ui.KeyEscape, func() { hostEscapes++ })
		ui.Column().Style(s.Width(s.Fill), s.Padding(12), s.Gap(12)).Children(func() {
			editor = input.Input(editorText, input.Options{Label: prop.Str("Notes")})
			reorderlist.List(&state, items, reorderlist.Options{
				DragHandle: reorderlist.HandleRow,
				OnReorder: func(m reorderlist.Move) {
					moves++
					items.Set(reorderlist.MoveSlice(items.Peek(), m.From, m.To))
				},
			})
		})
	}, testkit.WithSize(420, 320), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	rAlpha, ok := tt.Find("Alpha Surface")
	if !ok {
		t.Fatal("missing Alpha Surface")
	}
	rBeta, ok := tt.Find("Beta Surface")
	if !ok {
		t.Fatal("missing Beta Surface")
	}

	// 1. Hold HandleRow surface, programmatically focus editor, then press Escape:
	//    host Escape must fire once, drag gesture must exit, and release must not move.
	startPt := ui.Point{X: rAlpha.X + rAlpha.W/2, Y: rAlpha.Y + rAlpha.H/2}
	dragPt := ui.Point{X: rAlpha.X + rAlpha.W/2, Y: rBeta.Y + rBeta.H/2}
	tt.Press(startPt, 0)
	tt.MoveTo(dragPt)
	if !state.Dragging() {
		t.Fatal("expected HandleRow drag to be active before programmatic editor focus")
	}
	editor.Focus()
	tt.Frame()
	if !tt.Focused("Notes") {
		t.Fatal("programmatic Focus() did not focus editor")
	}

	tt.Key(0, ui.KeyEscape)
	if hostEscapes != 1 {
		t.Fatalf("reorderlist Escape shortcut swallowed editor/host Escape: hostEscapes=%d, want 1", hostEscapes)
	}
	if state.Dragging() || state.ActiveID() != "" {
		t.Fatalf("HandleRow drag did not exit on Escape while editor focused: dragging=%v active=%q", state.Dragging(), state.ActiveID())
	}
	tt.Release(dragPt)
	tt.Frame()
	if moves != 0 {
		t.Fatalf("canceled HandleRow drag committed on release: moves=%d", moves)
	}

	// 2. Positive control: without text editor focus, Escape cancels HandleRow drag
	//    and consumes the key so host Escape does not double-fire.
	hostEscapes = 0
	tt.Press(startPt, 0)
	tt.MoveTo(dragPt)
	if !state.Dragging() {
		t.Fatal("expected positive control HandleRow drag to start")
	}
	tt.Key(0, ui.KeyEscape)
	if state.Dragging() || state.ActiveID() != "" {
		t.Fatalf("positive Escape did not cancel HandleRow drag: dragging=%v active=%q", state.Dragging(), state.ActiveID())
	}
	if hostEscapes != 0 {
		t.Fatalf("positive HandleRow Escape leaked to host shortcut: hostEscapes=%d", hostEscapes)
	}
	tt.Release(dragPt)
	tt.Frame()
	if moves != 0 {
		t.Fatalf("positive canceled drag committed on release: moves=%d", moves)
	}
}

func TestReorderListAndGroupsDisabledContract(t *testing.T) {
	t.Run("List", func(t *testing.T) {
		var st reorderlist.State
		itemsSig := ui.NewSignalFunc([]reorderlist.Item{
			{ID: "a", Title: "Alpha"},
			{ID: "b", Title: "Beta"},
		}, nil)
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return reorderlist.List(&st, itemsSig, reorderlist.Options{
					OnSelect:  func(string) { fires++ },
					OnReorder: func(reorderlist.Move) { fires++ },
				}).Style(s.Width(320))
			},
			ChurnInternal: func(*testkit.Harness) {
				itemsSig.Set([]reorderlist.Item{
					{ID: "a", Title: "Alpha"},
					{ID: "b", Title: "Beta"},
				})
			},
			Trigger: func(h *testkit.Harness) {
				if r, ok := h.Find("Alpha"); ok {
					h.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
				}
			},
			Fires: func() int { return fires },
		})
	})

	t.Run("Groups", func(t *testing.T) {
		var st reorderlist.State
		groupsSig := ui.NewSignalFunc([]reorderlist.Group{
			{
				ID:    "g1",
				Title: "Primary",
				Items: []reorderlist.Item{
					{ID: "a", Title: "Alpha"},
					{ID: "b", Title: "Beta"},
				},
			},
		}, nil)
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return reorderlist.Groups(&st, groupsSig, reorderlist.GroupOptions{
					List:             reorderlist.Options{Label: prop.Str("Grouped tasks")},
					OnToggleCollapse: func(string, bool) { fires++ },
					OnMove:           func(reorderlist.GroupMove) { fires++ },
				}).Style(s.Width(320))
			},
			ChurnInternal: func(*testkit.Harness) {
				groupsSig.Set(groupsSig.Peek())
			},
			Trigger: func(h *testkit.Harness) {
				for _, node := range h.AccessAll() {
					if node.Role == ui.RoleButton && node.Expanded {
						h.ClickAt(node.Bounds.Center())
						return
					}
				}
			},
			Fires: func() int { return fires },
		})
	})
}

func TestOnReorderReplacingActionsRetiresOldCallback(t *testing.T) {
	var state reorderlist.State
	oldClicks, newClicks := 0, 0
	makeAct := func(counter *int) func() {
		return func() {
			button.Button("Trigger", button.Options{
				Style: button.Style{Size: button.Compact},
			}).OnClick(func() { *counter++ })
		}
	}
	items := ui.NewSignalFunc([]reorderlist.Item{
		{ID: "a", Title: "Alpha", Actions: makeAct(&oldClicks)},
		{ID: "b", Title: "Beta"},
	}, nil)

	tt := testkit.New(t, func() {
		reorderlist.List(&state, items, reorderlist.Options{
			OnReorder: func(m reorderlist.Move) {
				next := reorderlist.MoveSlice(items.Peek(), m.From, m.To)
				for i := range next {
					if next[i].ID == "a" {
						next[i].Actions = makeAct(&newClicks)
					}
				}
				items.Set(next)
			},
		})
	}, testkit.WithSize(420, 240), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	state.FocusHandle("a")
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Frame()

	if err := tt.Click("Trigger"); err != nil {
		t.Fatal(err)
	}
	if oldClicks != 0 || newClicks != 1 {
		t.Fatalf("OnReorder replaced Actions invoked old=%d new=%d, want 0, 1", oldClicks, newClicks)
	}
}

func TestFocusedBodyReplacedAlongsideSiblingMountsNewModel(t *testing.T) {
	var state reorderlist.State
	oldDraft := ui.NewSignal("")
	newDraft := ui.NewSignal("")
	makeBody := func(sig *ui.Signal[string]) func() {
		return func() {
			input.Input(sig, input.Options{Label: prop.Str("Row A Draft")}).Style(s.Width(160))
		}
	}
	items := ui.NewSignalFunc([]reorderlist.Item{
		{ID: "a", Title: "Alpha", Body: makeBody(oldDraft)},
		{ID: "b", Title: "Beta"},
	}, nil)

	tt := testkit.New(t, func() {
		reorderlist.List(&state, items, reorderlist.Options{})
	}, testkit.WithSize(420, 240), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	if err := tt.Click("Row A Draft"); err != nil {
		t.Fatal(err)
	}
	tt.Type("old")
	if oldDraft.Peek() != "old" {
		t.Fatalf("oldDraft = %q, want old", oldDraft.Peek())
	}

	// Mutate sibling row B while ALSO replacing row A's Body model (Revision == 0).
	items.Set([]reorderlist.Item{
		{ID: "a", Title: "Alpha", Body: makeBody(newDraft)},
		{ID: "b", Title: "Beta updated"},
		{ID: "c", Title: "Gamma"},
	})
	tt.Frame()

	if err := tt.Click("Row A Draft"); err != nil {
		t.Fatal(err)
	}
	tt.Type("fresh")
	if oldDraft.Peek() != "old" || newDraft.Peek() != "fresh" {
		t.Fatalf("replaced focused Body edited stale model: old=%q new=%q", oldDraft.Peek(), newDraft.Peek())
	}
}

func TestExternalPureReorderWithStableRevisionPreservesSlots(t *testing.T) {
	var state reorderlist.State
	slotMounts := 0
	hdrMounts := 0

	items := ui.NewSignalFunc([]reorderlist.Item{
		{
			ID:       "a",
			Revision: 7,
			Title:    "Alpha",
			Leading:  func() { slotMounts++; ui.Text("LA") },
			Body:     func() { ui.Text("BA") },
			Trailing: func() { ui.Text("TA") },
			Actions: func() {
				count := ui.NewSignal(0).OwnedWrite()
				ui.ButtonBase().
					Label(func() string { return fmt.Sprintf("Count %d", count.Get()) }).
					OnClick(func() { count.Set(count.Peek() + 1) }).
					Children(func() { ui.Text("Inc") })
			},
		},
		{ID: "b", Revision: 3, Title: "Beta"},
	}, nil)

	tt := testkit.New(t, func() {
		reorderlist.List(&state, items, reorderlist.Options{})
	}, testkit.WithSize(420, 240), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	if err := tt.Click("Count 0"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if slotMounts != 1 {
		t.Fatalf("initial slotMounts = %d, want 1", slotMounts)
	}

	// External pure reorder (no OnReorder delivery) keeping Revision == 7 must NOT remount.
	cur := items.Peek()
	items.Set([]reorderlist.Item{cur[1], cur[0]})
	tt.Frame()
	if slotMounts != 1 {
		t.Fatalf("external pure reorder with stable Revision remounted slot: slotMounts=%d", slotMounts)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Count 1"); !ok {
		t.Fatal("external pure reorder with stable Revision reset local child state")
	}

	// Groups HeaderActions also preserve mounted identity across external group reorder when Revision matches.
	var gState reorderlist.State
	groups := ui.NewSignalFunc([]reorderlist.Group{
		{
			ID:       "g1",
			Revision: 5,
			Title:    "One",
			HeaderActions: func() {
				hdrMounts++
				ui.Text("Hdr1")
			},
			Items: []reorderlist.Item{{ID: "i1", Title: "Item 1"}},
		},
		{ID: "g2", Revision: 2, Title: "Two", Items: []reorderlist.Item{{ID: "i2", Title: "Item 2"}}},
	}, nil)
	ttG := testkit.New(t, func() {
		reorderlist.Groups(&gState, groups, reorderlist.GroupOptions{})
	}, testkit.WithSize(420, 260), testkit.WithReduceMotion(true))
	ttG.SetLocale("en")
	if hdrMounts != 1 {
		t.Fatalf("initial hdrMounts = %d, want 1", hdrMounts)
	}
	curG := groups.Peek()
	groups.Set([]reorderlist.Group{curG[1], curG[0]})
	ttG.Frame()
	if hdrMounts != 1 {
		t.Fatalf("external group reorder with stable Revision remounted HeaderActions: hdrMounts=%d", hdrMounts)
	}
}

func TestEdgeAutoScrollStopsOnWindowDeactivate(t *testing.T) {
	var state reorderlist.State
	raw := make([]reorderlist.Item, 12)
	for i := range raw {
		raw[i] = reorderlist.Item{
			ID:    fmt.Sprintf("item-%02d", i),
			Title: fmt.Sprintf("Item %02d", i),
		}
	}
	items := ui.NewSignalFunc(raw, nil)
	tt := testkit.New(t, func() {
		reorderlist.List(&state, items, reorderlist.Options{
			Height: 160,
			OnReorder: func(m reorderlist.Move) {
				items.Set(reorderlist.MoveSlice(items.Peek(), m.From, m.To))
			},
		})
	}, testkit.WithAlwaysShowScrollbars(), testkit.WithSize(420, 220))
	tt.SetLocale("en")
	tt.Frame()

	gx, gy, _ := gripCenter(t, tt, "Item 00", 1, len(raw))
	tt.Press(ui.Point{X: gx, Y: gy}, 0)
	// Move into the bottom auto-scroll edge zone of the 160 DIP viewport.
	tt.MoveTo(ui.Point{X: gx, Y: 152})
	if tt.Timers() == 0 {
		t.Fatal("expected edge auto-scroll timer while dragging near bottom edge")
	}

	// Deactivate window without PointerCancel: auto-scroll timer must stop immediately.
	tt.SetWindowActive(false)
	tt.Frame()
	if tt.Timers() != 0 {
		t.Fatalf("edge auto-scroll timer remained active after window deactivation: timers=%d", tt.Timers())
	}
	beforeRect, _ := tt.Find("Item 00")
	tt.Advance(400 * time.Millisecond)
	afterRect, _ := tt.Find("Item 00")
	if afterRect.Y != beforeRect.Y || tt.Timers() != 0 {
		t.Fatalf("inactive window continued auto-scrolling: beforeY=%v afterY=%v timers=%d", beforeRect.Y, afterRect.Y, tt.Timers())
	}
	tt.Release(ui.Point{X: gx, Y: 152})
	tt.Frame()
}
