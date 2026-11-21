package reorderlist_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/reorderlist"
)

func TestGroupsTransferEmptyCancelRejectMutationAndFocus(t *testing.T) {
	var state reorderlist.State
	groups := []reorderlist.Group{{ID: "a", Title: "Favorites", Items: []reorderlist.Item{{ID: "one", Title: "One"}, {ID: "two", Title: "Two"}}}, {ID: "b", Title: "Available"}, {ID: "c", Title: "Later"}}
	var moves []reorderlist.GroupMove
	adopt := true
	disabled := false
	mounted := true
	tt := ui.NewTester(func(c *ui.Context) {
		if !mounted {
			ui.Text(c, "Unmounted")
			return
		}
		c.Key("groups")
		reorderlist.Groups(c, &state, groups, reorderlist.GroupOptions{List: reorderlist.Options{Compact: true, Disabled: disabled}, OnMove: func(m reorderlist.GroupMove) {
			moves = append(moves, m)
			if adopt {
				groups = reorderlist.ApplyGroupMove(groups, m)
			}
		}})
	}, 320, 600)
	tt.SetLocale("en")
	tt.Frame()
	state.FocusHandle(nil, "two")
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Advance(700 * time.Millisecond)
	if len(moves) != 1 || moves[0] != (reorderlist.GroupMove{ID: "two", FromGroup: "a", ToGroup: "b", From: 1, To: 0}) {
		t.Fatalf("empty transfer: %+v", moves)
	}
	if len(groups[0].Items) != 1 || len(groups[1].Items) != 1 || groups[1].Items[0].ID != "two" {
		t.Fatal("membership lost")
	}
	// The same retained grip remains focused across the group change.
	tt.Key(0, ui.KeyEnd)
	tt.Advance(700 * time.Millisecond)
	if len(moves) != 2 || groups[2].Items[0].ID != "two" || len(groups[1].Items) != 0 {
		t.Fatalf("focused cross-group move: %+v", moves)
	}
	// Host decline leaves the authoritative membership intact.
	adopt = false
	tt.Key(0, ui.KeyHome)
	tt.Advance(700 * time.Millisecond)
	if len(moves) != 3 || len(groups[2].Items) != 1 {
		t.Fatal("decline changed membership")
	}
	if tt.FramePending() {
		t.Fatal("decline did not settle")
	}
	// Pointer to another group previews without host mutation; Escape never commits.
	gx, gy, _ := gripCenter(t, tt, "One", 1, 2)
	tt.Press(gx, gy)
	tt.Move(gx, gy+140)
	if !state.Dragging() || len(groups[0].Items) != 1 || len(moves) != 3 {
		t.Fatal("preview wrote host")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Release(gx, gy+140)
	tt.Advance(700 * time.Millisecond)
	if len(moves) != 3 {
		t.Fatal("escape submitted")
	}
	// Host changes while held invalidate the old gesture.
	gx, gy, _ = gripCenter(t, tt, "One", 1, 2)
	tt.Press(gx, gy)
	tt.Move(gx, gy+120)
	groups[0].Items = append(groups[0].Items, reorderlist.Item{ID: "new", Title: "New"})
	tt.Frame()
	tt.Release(gx, gy+120)
	tt.Advance(700 * time.Millisecond)
	if len(moves) != 3 {
		t.Fatal("stale gesture submitted")
	}
	gx, gy, _ = gripCenter(t, tt, "One", 1, 3)
	tt.Press(gx, gy)
	tt.Move(gx, gy+120)
	disabled = true
	tt.Frame()
	tt.Release(gx, gy+120)
	if len(moves) != 3 || state.Dragging() {
		t.Fatal("disabled gesture survived")
	}
	disabled = false
	tt.Frame()
	gx, gy, _ = gripCenter(t, tt, "One", 1, 3)
	tt.Press(gx, gy)
	tt.Move(gx, gy+120)
	mounted = false
	tt.Frame()
	if state.Dragging() || len(moves) != 3 {
		t.Fatal("unmount did not cancel")
	}
}

func TestGroupMoveValidationAndCopy(t *testing.T) {
	groups := []reorderlist.Group{{ID: "a", Items: []reorderlist.Item{{ID: "x"}, {ID: "y", Disabled: true}}}, {ID: "b"}}
	m := reorderlist.GroupMove{ID: "x", FromGroup: "a", ToGroup: "b", From: 0, To: 0}
	out := reorderlist.ApplyGroupMove(groups, m)
	if len(out[0].Items) != 1 || out[1].Items[0].ID != "x" || len(groups[0].Items) != 2 || len(groups[1].Items) != 0 {
		t.Fatal("move copied or lost an item")
	}
	for _, bad := range []reorderlist.GroupMove{{ID: "wrong", FromGroup: "a", ToGroup: "b"}, {ID: "y", FromGroup: "a", ToGroup: "b", From: 1}, {ID: "x", FromGroup: "a", ToGroup: "b", To: 4}} {
		out = reorderlist.ApplyGroupMove(groups, bad)
		if len(out[0].Items) != 2 || len(out[1].Items) != 0 {
			t.Fatalf("invalid intent applied: %+v", bad)
		}
	}
	groups[1].RejectIncoming = true
	out = reorderlist.ApplyGroupMove(groups, m)
	if len(out[1].Items) != 0 {
		t.Fatal("rejecting group received item")
	}
}

func TestGroupsRevealAfterHostTransferUsesDestinationBounds(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		t.Run(fmt.Sprintf("reduced motion %t", reduced), func(t *testing.T) {
			var state reorderlist.State
			groups := []reorderlist.Group{
				{ID: "shown", Title: "Shown", Items: []reorderlist.Item{{ID: "a", Title: "Alpha"}}},
				{ID: "hidden", Title: "Hidden", Items: []reorderlist.Item{{ID: "b", Title: "Beta"}, {ID: "c", Title: "Gamma"}, {ID: "d", Title: "Delta"}}},
			}
			tt := ui.NewTester(func(c *ui.Context) {
				reorderlist.Groups(c, &state, groups, reorderlist.GroupOptions{
					List:   reorderlist.Options{Height: 145, Compact: true, ReduceMotion: reduced},
					OnMove: func(reorderlist.GroupMove) { t.Error("host transfer emitted a move intent") },
				})
			}, 400, 300)
			tt.SetLocale("en")
			tt.Frame()
			_, _, before := gripCenter(t, tt, "Alpha", 1, 4)
			if before.Y+before.H > 145 {
				t.Fatalf("source should start inside the viewport: %v", before)
			}

			groups = reorderlist.ApplyGroupMove(groups, reorderlist.GroupMove{ID: "a", FromGroup: "shown", ToGroup: "hidden", To: 3})
			state.Reveal("a")
			tt.Frame()
			tt.Advance(time.Second)
			_, _, after := gripCenter(t, tt, "Alpha", 4, 4)
			if after.Y < 0 || after.Y+after.H > 146 {
				t.Fatalf("destination grip was not revealed in the viewport: %v", after)
			}
			if tt.Focused("Alpha, item 4 of 4") || tt.FramePending() {
				t.Fatal("host reveal changed focus or left pending frames")
			}
		})
	}
}

func TestCompactSingleLineAndIndependentAction(t *testing.T) {
	var state reorderlist.State
	clicks, moves := 0, 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.Key("compact")
		reorderlist.List(c, &state, []reorderlist.Item{{ID: "long", Title: "A long command title with a complete readable tooltip", Detail: "Must not be shown", Actions: func(c *ui.Context) { ui.Button(c, "Run").OnClick(func() { clicks++ }) }}, {ID: "next", Title: "Next"}}, reorderlist.Options{Compact: true, HideNumbers: true, OnReorder: func(reorderlist.Move) { moves++ }})
	}, 280, 240)
	tt.SetLocale("en")
	tt.Frame()
	_, _, b := gripCenter(t, tt, "A long command title with a complete readable tooltip", 1, 2)
	if b.H != 32 || b.W != 32 {
		t.Fatalf("compact grip: %v", b)
	}
	if err := tt.Click("Run"); err != nil {
		t.Fatal(err)
	}
	if clicks != 1 || moves != 0 {
		t.Fatal("action initiated reorder")
	}
}

func TestGroupedPointerDropReversalAndNativeChildIdentity(t *testing.T) {
	var state reorderlist.State
	calls := 0
	groups := []reorderlist.Group{{ID: "a", Title: "Favorites", Items: []reorderlist.Item{{ID: "x", Title: "One", Actions: func(c *ui.Context) {
		c.Key("child")
		b := ui.ButtonBase(c)
		count := ui.Local(b, "value", func() int { return 0 })
		b.Label(fmt.Sprintf("Local counter %d", *count)).Children(func() { ui.Text(c, "Value") })
		b.OnClick(func() { *count++ })
	}}}}, {ID: "b", Title: "Available"}}
	tt := ui.NewTester(func(c *ui.Context) {
		c.Key("g")
		reorderlist.Groups(c, &state, groups, reorderlist.GroupOptions{List: reorderlist.Options{Compact: true}, OnMove: func(m reorderlist.GroupMove) { calls++; groups = reorderlist.ApplyGroupMove(groups, m) }})
	}, 320, 420)
	tt.SetLocale("en")
	tt.Frame()
	_, ok := tt.AccessByRole(ui.RoleButton, "Local counter 0")
	if !ok {
		t.Fatal("child absent")
	}
	if err := tt.Click("Local counter 0"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	x, y, _ := gripCenter(t, tt, "One", 1, 1)
	h, ok := tt.AccessByRole(ui.RoleHeading, "Available · 0")
	if !ok {
		t.Fatal("empty header absent")
	}
	tt.Press(x, y)
	tt.Move(x, h.Bounds.Y+20)
	tt.Move(x, y)
	tt.Move(x, h.Bounds.Y+22)
	if len(groups[0].Items) != 1 || calls != 0 {
		t.Fatal("preview mutated host")
	}
	tt.Release(x, h.Bounds.Y+22)
	tt.Advance(time.Second)
	if calls != 1 || len(groups[0].Items) != 0 || len(groups[1].Items) != 1 {
		t.Fatalf("drop failed: calls=%d groups=%+v", calls, groups)
	}
	_, ok = tt.AccessByRole(ui.RoleButton, "Local counter 1")
	if !ok {
		t.Fatal("native child value reset during cross-group move")
	}
	if tt.FramePending() {
		t.Fatal("drop not idle")
	}
	// A receiver policy change while held must never emit the old intent.
	x, y, _ = gripCenter(t, tt, "One", 1, 1)
	tt.Press(x, y)
	tt.Move(x, 20)
	groups[0].RejectIncoming = true
	tt.Frame()
	tt.Release(x, 20)
	tt.Advance(time.Second)
	if calls != 1 {
		t.Fatal("newly rejecting group received stale drop")
	}
}

func TestInvalidGroupedItemIDLeavesBodyAndActionsUsable(t *testing.T) {
	var state reorderlist.State
	clicks := 0
	groups := []reorderlist.Group{
		{ID: "first", Title: "First group", Items: []reorderlist.Item{{
			ID: "\x00group:first", Title: "Invalid item", Actions: func(c *ui.Context) {
				ui.Button(c, "Open invalid item").OnClick(func() { clicks++ })
			},
		}}},
		{ID: "second", Title: "Second group", Items: []reorderlist.Item{{ID: "valid", Title: "Valid item"}}},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		reorderlist.Groups(c, &state, groups, reorderlist.GroupOptions{
			List:   reorderlist.Options{ReduceMotion: true},
			OnMove: func(reorderlist.GroupMove) { t.Error("invalid identities allowed a move") },
		})
	}, 640, 480)
	tt.SetLocale("en")
	if !tt.HasText("Invalid item") {
		t.Fatal("invalid item ID replaced the item body with a group header")
	}
	if err := tt.Click("Open invalid item"); err != nil || clicks != 1 {
		t.Fatalf("invalid ID blocked the independent action: clicks=%d, err=%v", clicks, err)
	}
}
