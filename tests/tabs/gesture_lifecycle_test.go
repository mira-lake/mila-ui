package tabs_test

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/tabs"
)

func gestureItems() []tabs.Item {
	return []tabs.Item{{ID: "a", Label: "Alpha", Closable: true}, {ID: "b", Label: "Bravo", Closable: true}, {ID: "c", Label: "Charlie", Closable: true}}
}

func TestDragRemovedSource(t *testing.T) {
	for _, mode := range []tabs.TabOverflowMode{tabs.TabOverflowScroll, tabs.TabOverflowCompress} {
		for _, empty := range []bool{false, true} {
			t.Run(fmt.Sprintf("overflow=%d/empty=%t", mode, empty), func(t *testing.T) {
				selected := ui.NewSignal("a")
				items := ui.NewSignalFunc(gestureItems(), nil)
				calls := 0
				h := testkit.New(t, func() {
					tabs.Tabs(selected, items, tabs.Options{Overflow: mode, OnReorder: func(string, int) { calls++ }})
				}, testkit.WithSize(520, 200))
				x, y, _ := tabCenter(t, h, "Alpha")
				end, _, _ := tabCenter(t, h, "Charlie")
				h.Press(pt(x, y), 0)
				h.MoveTo(pt(end, y))
				if empty {
					items.Set(nil)
				} else {
					items.Set(gestureItems()[1:])
				}
				h.Frame()
				h.Release(pt(end, y))
				items.Set(gestureItems())
				selected.Set("a")
				h.Advance(time.Second)
				assertIndicatorAt(t, h, "Alpha")
				label := "Bravo"
				if empty {
					label = "Alpha"
				}
				x, y, _ = tabCenter(t, h, label)
				end, _, _ = tabCenter(t, h, "Charlie")
				h.Press(pt(x, y), 0)
				h.MoveTo(pt(end, y))
				h.Release(pt(end, y))
				if calls != 1 {
					t.Fatalf("got %d commits, want 1", calls)
				}
			})
		}
	}
}

func TestDragHoldsPointerAcrossResize(t *testing.T) {
	items := ui.NewSignalFunc(gestureItems(), nil)
	selected := ui.NewSignal("a")
	h := testkit.New(t, func() { tabs.Tabs(selected, items, tabs.Options{OnReorder: func(string, int) {}}) }, testkit.WithSize(800, 200))
	x, y, _ := tabCenter(t, h, "Bravo")
	end, _, _ := tabCenter(t, h, "Charlie")
	h.Press(pt(x, y), 0)
	h.MoveTo(pt(end, y))
	h.Advance(time.Second)
	before, _, _ := tabCenter(t, h, "Bravo")
	next := gestureItems()
	next[0].Label = expandedPlanTitle
	items.Set(next)
	h.Frame()
	for _, dt := range []time.Duration{0, time.Second} {
		h.Advance(dt)
		if got, _, _ := tabCenter(t, h, "Bravo"); math.Abs(float64(got-before)) > 1 {
			t.Errorf("after %v held center %g want %g", dt, got, before)
		}
	}
	h.Release(pt(end, y))
}

func TestDragConsumesListActions(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyDelete, ui.KeyLeft, ui.KeyRight} {
		selected := ui.NewSignal("a")
		var events []string
		h := testkit.New(t, func() {
			tabs.Tabs(selected, gestureItems(), tabs.Options{
				OnReorder: func(id string, to int) { events = append(events, fmt.Sprint(id, to)) },
				OnClose:   func(string) { events = append(events, "close") },
				OnSelect:  func(string) { events = append(events, "select") },
			})
		}, testkit.WithSize(520, 200))
		x, y, _ := tabCenter(t, h, "Bravo")
		end, _, _ := tabCenter(t, h, "Charlie")
		h.Press(pt(x, y), 0)
		h.MoveTo(pt(end, y))
		if key == ui.KeyLeft {
			h.Key(ui.Alt|ui.Shift, key)
		} else {
			h.Key(0, key)
		}
		h.Release(pt(end, y))
		if !slices.Equal(events, []string{"b2"}) {
			t.Errorf("key %v events %v", key, events)
		}
	}
}

func TestFlushUnmountStopsCallbacks(t *testing.T) {
	for _, drag := range []bool{false, true} {
		selected := ui.NewSignal("a")
		mounted := ui.NewSignal(true)
		disposed := false
		reads, selects, moves := 0, 0, 0
		h := testkit.New(t, func() {
			ui.Show(func() bool { return mounted.Get() && selected.Get() == "a" }, func() {
				ui.OnCleanup(func() { disposed = true })
				tabs.Tabs(selected, func() []tabs.Item {
					if disposed {
						reads++
					}
					return gestureItems()
				}, tabs.Options{
					OnSelect: func(string) { selects++ }, OnReorder: func(string, int) { moves++; mounted.Set(false) },
				})
			})
		}, testkit.WithSize(520, 200))
		if drag {
			x, y, _ := tabCenter(t, h, "Alpha")
			end, _, _ := tabCenter(t, h, "Charlie")
			h.Press(pt(x, y), 0)
			h.MoveTo(pt(end, y))
			h.Release(pt(end, y))
		} else {
			h.MustClick("Bravo")
		}
		h.Frame()
		if !disposed || reads != 0 || selects != 0 || (drag && moves != 1) {
			t.Errorf("drag=%t disposed=%t reads=%d selects=%d moves=%d", drag, disposed, reads, selects, moves)
		}
	}
}

func TestRejectedCloseDoesNotStealFocus(t *testing.T) {
	selected := ui.NewSignal("a")
	items := ui.NewSignalFunc(gestureItems(), nil)
	called := false
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			tabs.Tabs(selected, items, tabs.Options{OnClose: func(string) { called = true }})
			button.Button("Target", button.Options{})
		})
	}, testkit.WithSize(520, 200))
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyDelete)
	h.MustClick("Target")
	h.Advance(time.Second)
	items.Set(gestureItems()[1:])
	h.Frame()
	if !called || !h.Focused("Target") {
		t.Fatalf("called=%t target focused=%t", called, h.Focused("Target"))
	}
}

func TestStaticNavigationUsesRenderedIDs(t *testing.T) {
	items := gestureItems()
	selected := ui.NewSignal("a")
	got := ""
	h := testkit.New(t, func() { tabs.Tabs(selected, items, tabs.Options{OnSelect: func(id string) { got = id }}) })
	h.Key(0, ui.KeyTab)
	items[1].ID = "other"
	h.Key(0, ui.KeyRight)
	h.Frame()
	if got == "other" || got != "" && got != selected.Peek() {
		t.Fatalf("notified %q while showing %q", got, selected.Peek())
	}
}

func TestRevealAfterLayoutChange(t *testing.T) {
	for _, page := range []bool{false, true} {
		list := make([]tabs.Item, 12)
		for i := range list {
			list[i] = tabs.Item{ID: fmt.Sprint(i), Label: fmt.Sprintf("Doc %d", i)}
		}
		items := ui.NewSignalFunc(list, nil)
		selected := ui.NewSignal("6")
		if page {
			selected.Set("0")
		}
		h := testkit.New(t, func() { tabs.Tabs(selected, items, tabs.Options{OnReorder: func(string, int) {}}) }, testkit.WithSize(310, 180))
		h.SetLocale("en")
		h.Advance(time.Second)
		next := slices.Clone(list)
		if page {
			h.Key(0, ui.KeyTab)
			h.Key(ui.Alt|ui.Shift, ui.KeyRight)
			h.MustClick("Scroll to later tabs")
			h.Advance(time.Second)
			next[9].Attention = "notice"
		} else {
			for i := range 4 {
				next[i].Label = expandedPlanTitle
			}
		}
		label := "Doc " + selected.Peek()
		before := h.MustFind(label)
		items.Set(next)
		h.Advance(time.Second)
		after := h.MustFind(label)
		if page && before.X != after.X || !page && (after.X < 0 || after.X+after.W > 310) {
			t.Errorf("page=%t before=%v after=%v", page, before, after)
		}
	}
}

func TestActivePanelsReuseControlTargets(t *testing.T) {
	selected := ui.NewSignal("a")
	h := testkit.New(t, func() { tabs.Tabs(selected, gestureItems(), tabs.Options{MountActiveOnly: true}) }, testkit.WithReduceMotion(true))
	h.Frame()
	h.AssertBudget("switch empty panels", testkit.Budget{Made: testkit.Zero}, func() {
		selected.Set("b")
		h.Frame()
		selected.Set("a")
		h.Frame()
	})
	if got := h.MustAccessByRole(ui.RoleTab, "Alpha").Controls; !slices.Equal(got, []string{"Alpha"}) {
		t.Fatalf("controls %v", got)
	}
}

func getterHarness(t testing.TB) (*testkit.Harness, *int) {
	calls := 0
	selected := ui.NewSignal("a")
	h := testkit.New(t, func() {
		tabs.Tabs(selected, func() []tabs.Item { calls++; return gestureItems() }, tabs.Options{Variant: tabs.Plucked, OnReorder: func(string, int) {}})
	}, testkit.WithSize(600, 200))
	h.Advance(time.Second)
	return h, &calls
}

func TestGetterReadsDuringAnimationAndDrag(t *testing.T) {
	h, calls := getterHarness(t)
	h.Key(0, ui.KeyTab)
	*calls = 0
	h.Key(0, ui.KeyA)
	if *calls != 0 {
		t.Errorf("unhandled key read %d times", *calls)
	}
	x, y, _ := tabCenter(t, h, "Bravo")
	end, _, _ := tabCenter(t, h, "Charlie")
	h.MoveTo(pt(x, y))
	*calls = 0
	for range 10 {
		h.Frame()
	}
	if *calls != 0 {
		t.Errorf("animation read %d times", *calls)
	}
	h.Press(pt(x, y), 0)
	*calls = 0
	h.MoveTo(pt(end, y))
	if *calls > 1 {
		t.Errorf("drag move read %d times", *calls)
	}
	h.Release(pt(end, y))
}

func BenchmarkTabsInteraction(b *testing.B) {
	for _, mode := range []string{"hover", "move", "switch"} {
		b.Run(mode, func(b *testing.B) {
			h, calls := getterHarness(b)
			from := h.MustAccessByRole(ui.RoleTab, "Bravo").Bounds.Center()
			end := h.MustAccessByRole(ui.RoleTab, "Charlie").Bounds.Center()
			h.MoveTo(from)
			if mode == "move" {
				h.Press(from, 0)
			}
			if mode == "switch" {
				h.Key(0, ui.KeyTab)
			}
			*calls = 0
			b.ReportAllocs()
			for b.Loop() {
				switch mode {
				case "hover":
					h.Frame()
				case "move":
					h.MoveTo(end)
					from, end = end, from
				case "switch":
					h.Key(0, ui.KeyRight)
				}
			}
			b.ReportMetric(float64(*calls)/float64(b.N), "reads/op")
		})
	}
}

func BenchmarkActivePanelSwitch(b *testing.B) {
	selected := ui.NewSignal("a")
	h := testkit.New(b, func() { tabs.Tabs(selected, gestureItems(), tabs.Options{MountActiveOnly: true}) }, testkit.WithReduceMotion(true))
	h.Frame()
	b.ReportAllocs()
	for b.Loop() {
		selected.Set("b")
		h.Frame()
		selected.Set("a")
		h.Frame()
	}
}

func TestRejectedCloseWithExternalFocus(t *testing.T) {
	for _, via := range []string{"pointer", "keyboard"} {
		t.Run(via, func(t *testing.T) {
			items := ui.NewSignalFunc(gestureItems(), nil)
			selected := ui.NewSignal("a")
			var target ui.Element
			var h *testkit.Harness
			var closed string
			h = testkit.New(t, func() {
				ui.Column().Children(func() {
					tabs.Tabs(selected, items, tabs.Options{
						OnSelect: func(string) {
							// Close before the previous tab's blur has drained.
							h.Key(0, ui.KeyDelete)
						},
						OnClose: func(id string) {
							closed = id
							if via == "keyboard" {
								target.Focus()
							}
						},
					})
					target = button.Button("Target", button.Options{})
				})
			}, testkit.WithSize(520, 200))
			h.SetLocale("en")
			t.Cleanup(func() { h.SetLocale("") })
			h.Advance(time.Second)
			if via == "pointer" {
				h.MustClick("Target")
				h.MustClick("Close Alpha")
			} else {
				if err := h.Focus("Bravo"); err != nil {
					t.Fatal(err)
				}
				h.Key(0, ui.KeyLeft)
			}
			h.Advance(time.Second)
			if closed != "a" || !h.Focused("Target") {
				t.Fatalf("requested %q, target focused=%t", closed, h.Focused("Target"))
			}
			items.Set(gestureItems()[1:])
			h.Frame()
			if !h.Focused("Target") {
				t.Fatal("unrelated removal moved focus away from Target")
			}
		})
	}
}

func TestDragNeedsTwoLiveItems(t *testing.T) {
	for _, stage := range []string{"press", "lifted"} {
		t.Run(stage, func(t *testing.T) {
			items := gestureItems()
			selected := ui.NewSignal("a")
			h := testkit.New(t, func() {
				tabs.Tabs(selected, func() []tabs.Item { return items }, tabs.Options{
					OnReorder: func(string, int) { t.Error("single tab reordered") },
				})
			}, testkit.WithSize(520, 200))
			x, y, orig := tabCenter(t, h, "Alpha")
			end, _, _ := tabCenter(t, h, "Charlie")
			if stage == "press" {
				items = items[:1]
			}
			h.Press(pt(x, y), 0)
			if stage == "lifted" {
				h.MoveTo(pt(end, y))
				items = items[:1]
			}
			h.MoveTo(pt(end+2, y))
			h.Advance(time.Second)
			if _, _, got := tabCenter(t, h, "Alpha"); got.X != orig.X || got.Y != orig.Y {
				t.Errorf("single live tab moved from %v to %v", orig, got)
			}
			h.Release(pt(end+2, y))
		})
	}
}

func TestClosePreservesPendingSelection(t *testing.T) {
	for _, refresh := range []bool{false, true} {
		t.Run(fmt.Sprintf("refresh=%t", refresh), func(t *testing.T) {
			sel, swap := ui.NewSignal("b"), ui.NewSignal(false)
			items := ui.NewSignalFunc(gestureItems()[:2], nil)
			var src *ui.AsyncSource[[]tabs.Item]

			h := testkit.New(t, func() {
				incoming, s := ui.NewAsyncSource[[]tabs.Item]()
				src = s
				ctx := ui.Current()
				if refresh {
					src.Resolve(gestureItems()[:2])
				}

				tabs.Tabs(sel, func() []tabs.Item {
					if refresh || swap.Get() {
						return incoming.Get()
					}
					return items.Get()
				}, tabs.Options{OnClose: func(id string) {
					if id != "b" {
						t.Fatal(id)
					}
					if refresh {
						src.Resolve(gestureItems()[:1])
					} else {
						items.Set(gestureItems()[:1])
					}
					ctx.Post(func() {
						if refresh {
							src.SetPending()
						}
						swap.Set(true)
						sel.Set("z")
					})
				}})
			}, testkit.WithSize(600, 200))

			h.SettleFrames(3)
			h.MustClick("Alpha")
			if sel.Peek() != "a" {
				t.Fatal("click did not select Alpha")
			}
			h.MustClick("Bravo")
			h.Key(0, ui.KeyDelete)
			h.SettleFrames(3)

			if !swap.Peek() {
				t.Fatal("no switch")
			}
			pending := sel.Peek()

			src.Resolve([]tabs.Item{
				{ID: "y", Label: "Y"},
				{ID: "z", Label: "Z"},
			})
			h.SettleFrames(3)

			if pending != "z" || sel.Peek() != "z" {
				t.Fatalf("pending=%q final=%q Y.selected=%v",
					pending, sel.Peek(),
					h.MustAccessByRole(ui.RoleTab, "Y").Selected)
			}
		})
	}
}

func TestDragSettlesWhileItemsPending(t *testing.T) {
	swap := ui.NewSignal(false)
	var src *ui.AsyncSource[[]tabs.Item]

	h := testkit.New(t, func() {
		incoming, s := ui.NewAsyncSource[[]tabs.Item]()
		src = s

		tabs.Tabs(ui.NewSignal("a"), func() []tabs.Item {
			if swap.Get() {
				return incoming.Get()
			}
			return gestureItems()
		}, tabs.Options{OnReorder: func(id string, to int) {
			if id != "a" || to != 2 {
				t.Fatalf("unexpected move %s %d", id, to)
			}
			swap.Set(true)
		}})
	}, testkit.WithSize(620, 200))

	h.SettleFrames(3)
	a, y, _ := tabCenter(t, h, "Alpha")
	c, _, _ := tabCenter(t, h, "Charlie")

	h.Press(pt(a, y), 0)
	h.MoveTo(pt(c, y))
	h.Advance(time.Second)
	h.Release(pt(c, y))
	h.Advance(time.Second)

	if !swap.Peek() {
		t.Fatal("no reorder")
	}

	src.Resolve(gestureItems())
	h.Advance(2 * time.Second)

	h.MustClick("Bravo")
	if !h.MustAccessByRole(ui.RoleTab, "Bravo").Selected {
		t.Fatal("click did not select Bravo after drag")
	}
	x, _, _ := tabCenter(t, h, "Alpha")
	if x > a+1 || x < a-1 {
		t.Fatalf("Alpha %g -> %g, pending motion=%v",
			a, x, h.MotionPending())
	}
}
