package reorderlist_test

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/reorderlist"
)

func TestGroupedPointerAnnouncementMatchesAdoptedOrder(t *testing.T) {
	for _, cross := range []bool{false, true} {
		t.Run(map[bool]string{false: "same group", true: "cross group"}[cross], func(t *testing.T) {
			var state reorderlist.State
			initGroups := []reorderlist.Group{{ID: "a", Title: "A", Items: []reorderlist.Item{{ID: "a1", Title: "A1"}, {ID: "a2", Title: "A2"}, {ID: "a3", Title: "A3"}}}}
			if cross {
				initGroups = []reorderlist.Group{{ID: "a", Title: "A", Items: []reorderlist.Item{{ID: "a1", Title: "A1"}, {ID: "a2", Title: "A2"}}}, {ID: "b", Title: "B", Items: []reorderlist.Item{{ID: "b1", Title: "B1"}}}}
			}
			groups := ui.NewSignalFunc(initGroups, nil)
			calls := 0
			tt := testkit.New(t, func() {
				reorderlist.Groups(&state, groups, reorderlist.GroupOptions{
					List: reorderlist.Options{Compact: true},
					OnMove: func(m reorderlist.GroupMove) {
						calls++
						groups.Set(reorderlist.ApplyGroupMove(groups.Peek(), m))
					},
				})
			}, testkit.WithSize(400, 500))
			tt.SetLocale("en")
			tt.Frame()
			_ = tt.Announcements()
			x, y, _ := gripCenter(t, tt, "A1", 1, 3)
			var toY float32
			want := "A1 moved to item 3 of 3"
			if cross {
				h, ok := tt.AccessByRole(ui.RoleHeading, "B · 1")
				if !ok {
					t.Fatal("missing group")
				}
				toY = h.Bounds.Y + 12
				want = "A1 moved to item 2 of 3"
			} else {
				_, toY, _ = gripCenter(t, tt, "A3", 3, 3)
			}
			tt.Press(ui.Point{X: x, Y: y}, 0)
			tt.MoveTo(ui.Point{X: x, Y: toY})
			tt.Release(ui.Point{X: x, Y: toY})
			tt.Advance(time.Second)
			if calls != 1 || !slices.Contains(tt.Announcements(), want) {
				t.Fatalf("calls=%d, announcements=%v, expected %q", calls, tt.Announcements(), want)
			}
			pos := 3
			if cross {
				pos = 2
			}
			gripCenter(t, tt, "A1", pos, 3)
		})
	}
}

func TestGroupsUntitledAndUnavailableGrips(t *testing.T) {
	for _, tc := range []struct {
		name     string
		groups   []reorderlist.Group
		disabled bool
	}{
		{"only item", []reorderlist.Group{{ID: "a", Title: "A", Items: []reorderlist.Item{{ID: "x"}}}}, true},
		{"empty receiver", []reorderlist.Group{{ID: "a", Title: "A"}, {ID: "b", Title: "B", Items: []reorderlist.Item{{ID: "x"}}}}, false},
		{"rejecting receiver", []reorderlist.Group{{ID: "a", Title: "A", RejectIncoming: true}, {ID: "b", Title: "B", Items: []reorderlist.Item{{ID: "x"}}}}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state reorderlist.State
			tt := testkit.New(t, func() {
				reorderlist.Groups(&state, tc.groups, reorderlist.GroupOptions{
					OnMove: func(reorderlist.GroupMove) { t.Fatal("unexpected move") },
				})
			}, testkit.WithSize(400, 400))
			tt.SetLocale("en")
			tt.Frame()
			g, ok := tt.AccessByRole(ui.RoleButton, "Item 1, item 1 of 1")
			if !ok || g.Disabled != tc.disabled {
				t.Fatalf("untitled grip unavailable/wrong: ok=%v %+v", ok, g)
			}
		})
	}
}

func TestHidingRetainedListCancelsDrag(t *testing.T) {
	for _, grouped := range []bool{false, true} {
		t.Run(map[bool]string{false: "List", true: "Groups"}[grouped], func(t *testing.T) {
			var state reorderlist.State
			hidden := ui.NewSignal(false)
			calls, escapes := 0, 0
			items := []reorderlist.Item{{ID: "a", Title: "A"}, {ID: "b", Title: "B"}}
			tt := testkit.New(t, func() {
				ui.Shortcut(0, ui.KeyEscape, func() { escapes++ })
				ui.Column().Hidden(hidden).Children(func() {
					if grouped {
						reorderlist.Groups(&state, []reorderlist.Group{{ID: "g", Title: "G", Items: items}}, reorderlist.GroupOptions{
							OnMove: func(reorderlist.GroupMove) { calls++ },
						})
					} else {
						reorderlist.List(&state, items, reorderlist.Options{
							OnReorder: func(reorderlist.Move) { calls++ },
						})
					}
				})
			}, testkit.WithSize(400, 400))
			tt.SetLocale("en")
			tt.Frame()
			x, y, _ := gripCenter(t, tt, "A", 1, 2)
			_, toY, _ := gripCenter(t, tt, "B", 2, 2)
			tt.Press(ui.Point{X: x, Y: y}, 0)
			tt.MoveTo(ui.Point{X: x, Y: toY})
			if !state.Dragging() {
				t.Fatal("drag did not lift")
			}
			hidden.Set(true)
			tt.Frame()
			tt.Frame()
			if state.Dragging() || state.ActiveID() != "" {
				t.Fatal("hidden list kept the captured row")
			}
			tt.Key(0, ui.KeyEscape)
			if escapes != 1 {
				t.Fatalf("window did not receive Escape while the list was hidden: escapes=%d", escapes)
			}
			tt.Release(ui.Point{X: x, Y: toY})
			tt.Advance(time.Second)
			if calls != 0 || state.Dragging() {
				t.Fatal("hidden gesture committed")
			}
			hidden.Set(false)
			tt.Frame()
			tt.Advance(time.Second)
			if tt.FrameRequested() || tt.Animating() {
				t.Fatal("reshown list did not settle")
			}
		})
	}
}

func TestRemovedSettlingItemReturnsAtAuthoritativePosition(t *testing.T) {
	var state reorderlist.State
	items := ui.NewSignalFunc([]reorderlist.Item{{ID: "a", Title: "A"}, {ID: "b", Title: "B"}, {ID: "c", Title: "C"}}, nil)
	tt := testkit.New(t, func() {
		reorderlist.List(&state, items, reorderlist.Options{OnReorder: func(reorderlist.Move) {}})
	}, testkit.WithSize(400, 400))
	tt.SetLocale("en")
	tt.Frame()
	x, y, before := gripCenter(t, tt, "A", 1, 3)
	_, end, _ := gripCenter(t, tt, "C", 3, 3)
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.MoveTo(ui.Point{X: x, Y: end})
	tt.Release(ui.Point{X: x, Y: end})
	cur := items.Peek()
	saved := cur[0]
	items.Set(slices.Clone(cur[1:]))
	tt.Frame()
	tt.Advance(time.Second)
	items.Set(append([]reorderlist.Item{saved}, items.Peek()...))
	tt.Frame()
	tt.Advance(time.Second)
	_, _, after := gripCenter(t, tt, "A", 1, 3)
	if after.Y != before.Y || tt.FrameRequested() || tt.Animating() {
		t.Fatalf("removed settle leaked: %v -> %v", before, after)
	}
}

func TestGroupedUntitledDropAnnouncement(t *testing.T) {
	var state reorderlist.State
	groups := ui.NewSignalFunc([]reorderlist.Group{{ID: "g", Title: "Group", Items: []reorderlist.Item{{ID: "a"}, {ID: "b", Title: "B"}}}}, nil)
	tt := testkit.New(t, func() {
		reorderlist.Groups(&state, groups, reorderlist.GroupOptions{
			OnMove: func(m reorderlist.GroupMove) {
				groups.Set(reorderlist.ApplyGroupMove(groups.Peek(), m))
			},
		})
	}, testkit.WithSize(400, 400))
	tt.SetLocale("en")
	tt.Frame()
	_ = tt.Announcements()
	x, y, _ := gripCenter(t, tt, "Item 1", 1, 2)
	_, to, _ := gripCenter(t, tt, "B", 2, 2)
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.MoveTo(ui.Point{X: x, Y: to})
	tt.Release(ui.Point{X: x, Y: to})
	tt.Advance(time.Second)
	if !slices.Contains(tt.Announcements(), "Item 2 moved to item 2 of 2") {
		t.Fatalf("unnamed drop announcement used a structural header position: %v", tt.Announcements())
	}
	// Move the same original item back, exercising reverse virtual-index mapping.
	x, y, _ = gripCenter(t, tt, "Item 2", 2, 2)
	_, to, _ = gripCenter(t, tt, "B", 1, 2)
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.MoveTo(ui.Point{X: x, Y: to})
	tt.Release(ui.Point{X: x, Y: to})
	tt.Advance(time.Second)
	if groups.Peek()[0].Items[0].ID != "a" {
		t.Fatal("reverse grouped move lost its original item")
	}
}
