package reorderlist_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/reorderlist"
)

func TestUnavailableListStopsEdgeDrag(t *testing.T) {
	items := make([]reorderlist.Item, 20)
	for i := range items {
		id := fmt.Sprintf("Row %d", i)
		items[i] = reorderlist.Item{ID: id, Title: id}
	}
	for _, mode := range []string{"hidden", "invisible", "clipped", "disabled", "late disable", "window hidden", "unmounted", "replaced viewport", "grip only"} {
		t.Run(mode, func(t *testing.T) {
			var state reorderlist.State
			var original, replacement ui.ScrollState
			scroll := &original
			interrupt := false
			builds, escapes, moves := 0, 0, 0
			tt := ui.NewTester(func(c *ui.Context) {
				builds++
				c.OnShortcut(0, ui.KeyEscape, func() { escapes++ })
				ui.Scroll(c).FillWidth().Height(200).Scrollbars(false).TrackScroll(scroll).Children(func() {
					route := ui.Column(c).FillWidth().Hidden(interrupt && mode == "hidden").Disabled(interrupt && mode == "disabled")
					if interrupt && mode == "invisible" {
						route.Invisible()
					}
					if interrupt && mode == "clipped" {
						route.Translate(800, 0)
					}
					route.Children(func() {
						if interrupt && mode == "unmounted" {
							return
						}
						options := reorderlist.Options{
							Scroll: scroll, ReduceMotion: true, OnReorder: func(reorderlist.Move) { moves++ },
						}
						if mode == "grip only" {
							options.OnSelect = func(string) { t.Error("drag release selected the row") }
							if !interrupt {
								options.DragHandle = reorderlist.HandleRow
							}
						}
						reorderlist.List(c, &state, items, options)
					})
					if interrupt && mode == "late disable" {
						route.Disabled(true)
					}
				})
			}, 420, 260)
			x, y, _ := gripCenter(t, tt, items[0].Title, 1, len(items))
			if mode == "grip only" {
				body, ok := tt.Find(items[0].Title)
				if !ok {
					t.Fatal("missing drag surface")
				}
				x, y = body.X+body.W/2, body.Y+body.H/2
			}
			tt.Press(x, y)
			const edge = 195
			tt.Move(x, edge)
			startY := scroll.Y
			tt.Advance(64 * time.Millisecond)
			if !state.Dragging() || state.TargetIndex() <= 0 || scroll.Y <= startY {
				t.Fatalf("edge drag did not scroll towards a new slot: target=%d scroll=%v -> %v", state.TargetIndex(), startY, scroll.Y)
			}

			interrupt = true
			if mode == "replaced viewport" {
				scroll = &replacement
			}
			tt.SetWindowHidden(mode == "window hidden")
			tt.Frame()
			if state.Dragging() || state.ActiveID() != "" || state.TargetIndex() != -1 {
				t.Fatal("unavailable list kept its pointer preview")
			}
			stoppedY, stoppedBuilds := scroll.Y, builds
			if mode == "replaced viewport" && stoppedY != 0 {
				t.Fatalf("old drag scrolled the replacement viewport to %v", stoppedY)
			}
			tt.Advance(96 * time.Millisecond)
			if scroll.Y != stoppedY || builds != stoppedBuilds {
				t.Fatalf("edge timer still ran: scroll %v -> %v, builds %d -> %d", stoppedY, scroll.Y, stoppedBuilds, builds)
			}
			if mode != "window hidden" {
				tt.Key(0, ui.KeyEscape)
				if escapes != 1 {
					t.Fatalf("window received %d Escapes", escapes)
				}
			}
			interrupt = false
			tt.SetWindowHidden(false)
			tt.Frame()
			tt.Move(x, edge-10)
			if state.ActiveID() != "" {
				t.Fatal("restoring the list resumed the canceled press")
			}
			tt.Release(x, edge-10)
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
			current := &a
			items := []reorderlist.Item{{ID: "a", Title: "First"}, {ID: "b", Title: "Second"}}
			moves := make(map[*reorderlist.State][]reorderlist.Move)
			tt := ui.NewTester(func(c *ui.Context) {
				owner := current
				reorderlist.List(c, owner, items, reorderlist.Options{
					Height: tc.height, DragHandle: tc.handle, ReduceMotion: true,
					OnReorder: func(m reorderlist.Move) {
						moves[owner] = append(moves[owner], m)
						items = reorderlist.MoveSlice(items, m.From, m.To)
					},
				})
			}, 520, 300)
			x, y, _ := gripCenter(t, tt, "First", 1, 2)
			_, end, _ := gripCenter(t, tt, "Second", 2, 2)
			if tc.handle == reorderlist.HandleRow {
				body, ok := tt.Find("First")
				if !ok {
					t.Fatal("missing row body")
				}
				x, y = body.X+body.W/2, body.Y+body.H/2
			}
			tt.Press(x, y)
			if tc.lifted {
				tt.Move(x, end)
			}
			if a.ActiveID() != "a" || a.Dragging() != tc.lifted {
				t.Fatal("original owner did not capture the row")
			}
			current = &b
			tt.Frame()
			tt.Move(x, end+4)
			if a.ActiveID() != "" || b.ActiveID() != "" {
				t.Fatalf("stale press after replacing State: old=%q new=%q", a.ActiveID(), b.ActiveID())
			}
			tt.Release(x, end+4)
			if len(moves) != 0 {
				t.Fatal("releasing the old press emitted a move")
			}
			tt.Press(x, y)
			tt.Move(x, end)
			if !b.Dragging() {
				t.Fatal("new owner did not accept a fresh drag")
			}
			tt.Release(x, end)
			if len(moves[&a]) != 0 || !slices.Equal(moves[&b], []reorderlist.Move{{ID: "a", From: 0, To: 1}}) {
				t.Fatalf("fresh drop: old=%v new=%v", moves[&a], moves[&b])
			}
		})
	}
}

func TestHideInReorderInputFrame(t *testing.T) {
	for _, input := range []string{"pointer", "keyboard"} {
		t.Run(input, func(t *testing.T) {
			var state reorderlist.State
			hidden, moves := false, 0
			items := []reorderlist.Item{{ID: "a", Title: "First"}, {ID: "b", Title: "Second"}}
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Hidden(hidden).Children(func() {
					reorderlist.List(c, &state, items, reorderlist.Options{
						ReduceMotion: true, OnReorder: func(reorderlist.Move) { moves++ },
					})
				})
			}, 420, 260)
			tt.SetLocale("en")
			x, y, _ := gripCenter(t, tt, "First", 1, 2)
			_, toY, _ := gripCenter(t, tt, "Second", 2, 2)
			if input == "pointer" {
				tt.Press(x, y)
				tt.Move(x, toY)
				if state.TargetIndex() != 1 {
					t.Fatal("drag did not reach the second slot")
				}
				hidden = true
				tt.Release(x, toY)
			} else {
				state.FocusHandle(nil, "a")
				tt.Frame()
				if !tt.Focused("First, item 1 of 2") {
					t.Fatal("first grip was not focused")
				}
				hidden = true
				tt.Key(0, ui.KeyDown)
			}
			if moves != 0 || state.ActiveID() != "" {
				t.Fatalf("input in hiding frame committed: moves=%d active=%q", moves, state.ActiveID())
			}
			hidden = false
			state.FocusHandle(nil, "a")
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
			items := []reorderlist.Item{{ID: "idx-0", Title: "Row"}, {ID: "second", Title: "Row"}}
			moves := 0
			tt := ui.NewTester(func(c *ui.Context) {
				reorderlist.List(c, &state, items, reorderlist.Options{
					ReduceMotion: true, OnReorder: func(reorderlist.Move) { moves++ },
				})
			}, 420, 260)
			x, y, _ := gripCenter(t, tt, "Row", 1, 2)
			_, toY, _ := gripCenter(t, tt, "Row", 2, 2)
			tt.Press(x, y)
			tt.Move(x, toY)
			if state.TargetIndex() != 1 {
				t.Fatal("equal titles prevented a valid drag")
			}
			items[1].ID = replacement
			tt.Frame()
			if state.ActiveID() != "" {
				t.Fatal("changing a destination ID in place kept the gesture active")
			}
			items[1].ID = "second"
			tt.Frame()
			tt.Move(x, toY+5)
			tt.Release(x, toY+5)
			if moves != 0 {
				t.Fatal("restoring the IDs revived the old drag")
			}
		})
	}
}

func TestListUnavailableAtMoveDelivery(t *testing.T) {
	for _, input := range []string{"pointer", "keyboard"} {
		for _, change := range []string{"hidden", "invisible", "clipped", "disabled", "replaced destination", "replaced grouped destination"} {
			t.Run(input+"/"+change, func(t *testing.T) {
				var state reorderlist.State
				items := []reorderlist.Item{{ID: "a", Title: "First"}, {ID: "b", Title: "Second"}}
				arm, interrupt := false, false
				moves, builds := 0, 0
				tt := ui.NewTester(func(c *ui.Context) {
					builds++
					route := ui.Column(c).FillWidth()
					route.Children(func() {
						options := reorderlist.Options{ReduceMotion: true}
						if change == "replaced grouped destination" {
							reorderlist.Groups(c, &state, []reorderlist.Group{{ID: "queue", Title: "Queue", Items: items}}, reorderlist.GroupOptions{
								List: options, OnMove: func(reorderlist.GroupMove) { moves++ },
							})
						} else {
							options.OnReorder = func(reorderlist.Move) { moves++ }
							reorderlist.List(c, &state, items, options)
						}
					})
					if interrupt {
						switch change {
						case "hidden":
							route.Hidden(true)
						case "invisible":
							route.Invisible()
						case "clipped":
							route.Translate(800, 0)
						case "disabled":
							route.Disabled(true)
						case "replaced destination", "replaced grouped destination":
							items[1].ID = "replacement"
						}
					}
					route.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
						if arm {
							// The input frame was visible. Change the following layout.
							arm, interrupt = false, true
							c.Invalidate()
						}
					})
				}, 420, 260)
				x, y, _ := gripCenter(t, tt, "First", 1, 2)
				_, end, _ := gripCenter(t, tt, "Second", 2, 2)
				if input == "pointer" {
					tt.Press(x, y)
					tt.Move(x, end)
					target := 1
					if change == "replaced grouped destination" {
						target++ // The group header has a slot.
					}
					if state.TargetIndex() != target {
						t.Fatal("drag did not reach the second slot")
					}
					arm = true
					tt.Release(x, end)
				} else {
					state.FocusHandle(nil, "a")
					tt.Frame()
					arm = true
					tt.Key(0, ui.KeyDown)
				}
				if !interrupt || moves != 0 || state.ActiveID() != "" {
					t.Fatalf("unavailable at delivery: interrupted=%v moves=%d active=%q", interrupt, moves, state.ActiveID())
				}
				idle := builds
				tt.Advance(96 * time.Millisecond)
				if builds != idle {
					t.Fatalf("idle builds after cancellation: %d", builds-idle)
				}
				interrupt = false
				state.FocusHandle(nil, "a")
				tt.Frame()
				tt.Key(0, ui.KeyDown)
				if moves != 1 {
					t.Fatalf("fresh move after restoring availability: got %d", moves)
				}
			})
		}
	}
}

func TestOnReorderDispatchesInBuildPhase(t *testing.T) {
	var state reorderlist.State
	items := []reorderlist.Item{{ID: "a", Title: "First"}, {ID: "b", Title: "Second"}}
	inPaint := false
	dispatched := 0
	tt := ui.NewTester(func(c *ui.Context) {
		root := ui.Column(c).FillWidth().Children(func() {
			reorderlist.List(c, &state, items, reorderlist.Options{
				ReduceMotion: true,
				OnReorder: func(m reorderlist.Move) {
					dispatched++
					if inPaint {
						t.Errorf("OnReorder dispatched during paint phase")
					}
					items[m.From], items[m.To] = items[m.To], items[m.From]
				},
			})
		})
		root.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
			inPaint = true
			defer func() { inPaint = false }()
		})
	}, 420, 260)
	state.FocusHandle(nil, "a")
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	if dispatched != 1 {
		t.Fatalf("expected 1 reorder dispatch, got %d", dispatched)
	}
	if items[0].ID != "b" || items[1].ID != "a" {
		t.Fatalf("items did not reorder: %+v", items)
	}
}

func TestListLateDisableOnDeliveryFrameSuppressesWithoutReplay(t *testing.T) {
	for _, input := range []string{"pointer", "keyboard"} {
		for _, target := range []string{"list", "ancestor", "grouped-ancestor"} {
			t.Run(input+"/"+target, func(t *testing.T) {
				var state reorderlist.State
				items := []reorderlist.Item{{ID: "a", Title: "First"}, {ID: "b", Title: "Second"}}
				paintsAfterInput := 0
				arm, disableDelivery := false, false
				moves, builds := 0, 0
				tt := ui.NewTester(func(c *ui.Context) {
					builds++
					route := ui.Column(c).FillWidth()
					route.Children(func() {
						options := reorderlist.Options{ReduceMotion: true}
						var listEl ui.Element
						if target == "grouped-ancestor" {
							listEl = reorderlist.Groups(c, &state, []reorderlist.Group{{ID: "queue", Title: "Queue", Items: items}}, reorderlist.GroupOptions{
								List: options, OnMove: func(reorderlist.GroupMove) { moves++ },
							})
						} else {
							options.OnReorder = func(reorderlist.Move) { moves++ }
							listEl = reorderlist.List(c, &state, items, options)
						}
						if disableDelivery && target == "list" {
							listEl.Disabled(true)
						}
					})
					if disableDelivery && target != "list" {
						route.Disabled(true)
					}
					route.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
						if arm {
							paintsAfterInput++
							// Wait for the verification frame (2nd paint) so disableDelivery
							// triggers strictly on the delivery frame after layout verification.
							if paintsAfterInput == 2 {
								arm, disableDelivery = false, true
								c.Invalidate()
							}
						}
					})
				}, 420, 260)

				x, y, _ := gripCenter(t, tt, "First", 1, 2)
				_, end, _ := gripCenter(t, tt, "Second", 2, 2)
				if input == "pointer" {
					tt.Press(x, y)
					tt.Move(x, end)
					arm = true
					tt.Release(x, end)
				} else {
					state.FocusHandle(nil, "a")
					tt.Frame()
					arm = true
					tt.Key(0, ui.KeyDown)
				}
				if !disableDelivery {
					t.Fatal("test did not reach delivery frame")
				}
				if moves != 0 || state.ActiveID() != "" {
					t.Fatalf("late disable on delivery frame leaked move: moves=%d active=%q", moves, state.ActiveID())
				}
				idle := builds
				tt.Advance(96 * time.Millisecond)
				if builds != idle {
					t.Fatalf("idle builds after suppressed delivery: %d", builds-idle)
				}

				// Re-enabling must never replay the suppressed commit.
				disableDelivery = false
				tt.Frame()
				if moves != 0 {
					t.Fatalf("re-enabling replayed suppressed commit: moves=%d", moves)
				}

				// A fresh move after recovery still delivers normally.
				state.FocusHandle(nil, "a")
				tt.Frame()
				tt.Key(0, ui.KeyDown)
				if moves != 1 {
					t.Fatalf("fresh move after recovery: got %d, want 1", moves)
				}
			})
		}
	}
}

func TestReleaseCanMoveObservesIdleStateAndSurvivesCancel(t *testing.T) {
	var state reorderlist.State
	items := []reorderlist.Item{{ID: "a", Title: "First"}, {ID: "b", Title: "Second"}}
	trackingRelease := false
	releaseBuild := 0
	callsInBuild := 0
	releaseChecks := 0
	var sawDragging bool
	var sawActive string
	sawTarget := 99
	moves := 0

	tt := ui.NewTester(func(c *ui.Context) {
		if trackingRelease {
			releaseBuild++
			callsInBuild = 0
		}
		reorderlist.List(c, &state, items, reorderlist.Options{
			ReduceMotion: true,
			CanMove: func(m reorderlist.Move) bool {
				if trackingRelease && releaseBuild == 1 {
					callsInBuild++
					// Calls 1..2 are prepareMovable for rows 0..1; call 3 is the
					// release-time CanMove check in stepReorderDrag.
					if callsInBuild == 3 {
						releaseChecks++
						sawDragging = state.Dragging()
						sawActive = state.ActiveID()
						sawTarget = state.TargetIndex()
						state.Cancel()
					}
				}
				return true
			},
			OnReorder: func(m reorderlist.Move) {
				moves++
				items = reorderlist.MoveSlice(items, m.From, m.To)
			},
		})
	}, 420, 260)
	tt.SetLocale("en")

	x, y, _ := gripCenter(t, tt, "First", 1, 2)
	_, endY, _ := gripCenter(t, tt, "Second", 2, 2)
	tt.Press(x, y)
	tt.Move(x, endY)
	if !state.Dragging() || state.ActiveID() != "a" || state.TargetIndex() != 1 {
		t.Fatalf("drag did not reach slot 1: dragging=%v active=%q target=%d", state.Dragging(), state.ActiveID(), state.TargetIndex())
	}

	trackingRelease = true
	tt.Release(x, endY)
	tt.Advance(200 * time.Millisecond)

	if releaseChecks != 1 {
		t.Fatalf("release CanMove checks = %d, want 1", releaseChecks)
	}
	if sawDragging || sawActive != "" || sawTarget != -1 {
		t.Fatalf("release CanMove observed non-idle state: dragging=%v active=%q target=%d", sawDragging, sawActive, sawTarget)
	}
	if moves != 1 || items[0].ID != "b" || items[1].ID != "a" {
		t.Fatalf("release after Cancel in CanMove: moves=%d order=[%s,%s]", moves, items[0].ID, items[1].ID)
	}
}
