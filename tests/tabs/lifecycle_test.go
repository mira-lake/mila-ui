package tabs_test

import (
	"context"
	"fmt"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/tabs"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTabsPendingFirstSnapshot(t *testing.T) {
	pages := []tabs.Item{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}}
	for _, tc := range []struct {
		name  string
		items []tabs.Item
		want  string
	}{
		{"preselected", pages, "b"},
		{"empty", nil, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				initial := ui.NewSignal("b")
				ready := make(chan struct{})
				h := testkit.New(t, func() {
					items := ui.NewAsync(nil, func(_ context.Context, _ int) ([]tabs.Item, error) {
						<-ready
						return tc.items, nil
					})
					tabs.Tabs(initial, items, tabs.Options{})
				}, testkit.WithSize(480, 160))
				synctest.Wait()
				h.SettleFrames(3)
				if initial.Peek() != "b" {
					t.Errorf("selection changed while pending: initial=%q", initial.Peek())
				}
				close(ready)
				synctest.Wait()
				h.SettleFrames(4)
				if got := initial.Peek(); got != tc.want {
					t.Errorf("after first snapshot selected=%q, want %q", got, tc.want)
				}
				if tc.want == "b" && !h.MustAccessByRole(ui.RoleTab, "Beta").Selected {
					t.Error("preselected tab not active after first snapshot")
				}
			})
		})
	}
}

func TestDeckRepaintReusesSnapshot(t *testing.T) {
	items := make([]tabs.Item, 12)
	for i := range items {
		items[i] = tabs.Item{ID: fmt.Sprint(i), Label: fmt.Sprintf("Tab %d", i)}
	}
	reads := 0
	h := testkit.New(t, func() {
		tabs.Tabs(ui.NewSignal("0"), func() []tabs.Item {
			reads++
			return slices.Clone(items)
		}, tabs.Options{Variant: tabs.Deck, Overflow: tabs.TabOverflowCompress, OnAdd: func() {}})
	}, testkit.WithSize(960, 160), testkit.WithMode(theme.AppearanceLight))
	h.Advance(time.Second)
	h.MustAccessByRole(ui.RoleTab, "Tab 11")
	before := h.Stats().Painted
	reads = 0
	h.SetMode(theme.AppearanceDark)
	h.SetMode(theme.AppearanceLight)
	if h.Stats().Painted <= before {
		t.Fatal("no repaint after theme changes")
	}
	if reads != 0 {
		t.Errorf("two Deck repaints with %d tabs regenerated the list %d times", len(items), reads)
	}
}

func TestTabsPluckedEmptyReleasesMotion(t *testing.T) {
	pages := []tabs.Item{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}}
	items := ui.NewSignalFunc(pages, nil)
	h := testkit.New(t, func() {
		motion.Adopt(motion.Policy{MaxFPS: 15})
		tabs.Tabs(ui.NewSignal("a"), items, tabs.Options{Variant: tabs.Plucked, Overflow: tabs.TabOverflowCompress})
	}, testkit.WithSize(460, 160))
	h.Advance(time.Second)
	x, y, _ := tabCenter(t, h, "Beta")
	h.MoveTo(pt(x, y))
	h.Frame()
	if h.Timers() == 0 {
		t.Fatal("hover did not start a pluck")
	}
	items.Set(nil)
	h.Frame()
	if h.Timers() != 0 {
		t.Errorf("empty strip kept timers: %s", framePendingDesc(h))
	}
	h.MoveTo(pt(10, 100))
	items.Set(pages)
	h.SettleFrames(3)
	h.MustAccessByRole(ui.RoleTab, "Beta")
	assertZeroComponentTimersAndIdle(t, h, 0)
}

func TestTabsDismissLateFocusTipOnPointerDown(t *testing.T) {
	for _, reorder := range []bool{false, true} {
		t.Run(fmt.Sprint(reorder), func(t *testing.T) {
			items := ui.NewSignalFunc([]tabs.Item{{ID: "a", Label: "Alpha"}}, nil)
			o := tabs.Options{}
			if reorder {
				o.OnReorder = func(string, int) {}
			}
			h := testkit.New(t, func() {
				tabs.Tabs(ui.NewSignal("a"), items, o)
			}, testkit.WithSize(460, 160), testkit.WithReduceMotion(true))
			h.Key(0, ui.KeyTab)
			items.Set([]tabs.Item{{ID: "a", Label: "Alpha", Attention: "Updated"}})
			h.Frame()
			h.MustAccessByRole(ui.RoleTooltip, "Alpha\nUpdated")
			x, y, _ := tabCenter(t, h, "Alpha")
			h.PressButton(pt(x, y), 2, 1)
			h.Frame()
			if _, ok := h.AccessByRole(ui.RoleTooltip, "Alpha\nUpdated"); ok || !h.Focused("Alpha") {
				t.Errorf("after middle press tooltip=%t focused=%t", ok, h.Focused("Alpha"))
			}
			h.ReleaseButton(pt(x, y), 2)
		})
	}
}

func TestTabsDeclinedKeyboardMoveYieldsToHostSelection(t *testing.T) {
	items := make([]tabs.Item, 10)
	for i := range items {
		items[i] = tabs.Item{ID: fmt.Sprint(i), Label: fmt.Sprintf("Document %d", i)}
	}
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(direction.String(), func(t *testing.T) {
			selected := ui.NewSignal("0")
			requests := 0
			h := testkit.New(t, func() {
				tabs.Tabs(selected, items, tabs.Options{
					OnReorder: func(id string, to int) {
						requests++
						if id != "0" || to != 1 {
							t.Errorf("move %q to %d", id, to)
						}
					},
				})
			}, testkit.WithSize(320, 160))
			h.SetDirection(direction)
			h.Advance(time.Second)
			h.Key(0, ui.KeyTab)
			key := ui.KeyRight
			if direction == ui.RightToLeft {
				key = ui.KeyLeft
			}
			h.Key(ui.Alt|ui.Shift, key)
			if requests != 1 {
				t.Fatalf("move requests=%d, want 1", requests)
			}
			selected.Set("9")
			h.Frame()
			h.Advance(time.Second)
			assertRevealedTab(t, h, "Document 9", 320)
			last := h.MustAccessByRole(ui.RoleTab, "Document 9")
			if last.Offscreen || last.Bounds.W <= 0 || last.Bounds.X < 0 || last.Bounds.X+last.Bounds.W > 320 {
				t.Fatalf("new selection not visible after declined move: %+v", last)
			}

			dx := float32(-200)
			if direction == ui.RightToLeft {
				dx = -dx
			}
			h.Scroll(pt(160, 18), dx, 0)
			moved := h.MustFind("Document 9")
			h.Advance(time.Second)
			if selected.Peek() != "9" || !h.MustAccessByRole(ui.RoleTab, "Document 9").Offscreen || h.MustFind("Document 9") != moved {
				t.Fatalf("manual scroll away from selection did not hold: %v -> %v", moved, h.MustFind("Document 9"))
			}
			assertNoIdleFrames(t, h)
		})
	}
}
