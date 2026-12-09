package reorderlist_test

import (
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/reorderlist"
)

func BenchmarkGroupsMovePolicy(b *testing.B) {
	for _, size := range []int{64, 256} {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			groups := []reorderlist.Group{{ID: "g", Title: "Group"}}
			for i := range size {
				id := fmt.Sprintf("row-%03d", i)
				groups[0].Items = append(groups[0].Items, reorderlist.Item{ID: id, Title: id})
			}
			var state reorderlist.State
			calls, builds := 0, 0
			options := reorderlist.GroupOptions{
				List: reorderlist.Options{Height: 240, ReduceMotion: true},
				CanMove: func(reorderlist.GroupMove) bool {
					calls++
					return false
				},
				OnMove: func(reorderlist.GroupMove) {},
			}
			tt := ui.NewTester(func(c *ui.Context) {
				builds++
				reorderlist.Groups(c, &state, groups, options)
			}, 400, 280)
			tt.Advance(time.Second)
			calls, builds = 0, 0
			b.ReportAllocs()
			for b.Loop() {
				tt.Frame()
			}
			if builds != b.N || calls != b.N*size*(size-1) {
				b.Fatalf("got %d builds and %d policy calls in %d frames", builds, calls, b.N)
			}
			b.ReportMetric(float64(calls)/float64(b.N), "policy/op")
		})
	}
}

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
	x := reorderlist.Item{ID: "x"}
	y := reorderlist.Item{ID: "y", Disabled: true}
	z := reorderlist.Item{ID: "z"}
	newGroups := func() []reorderlist.Group {
		return []reorderlist.Group{
			{ID: "a", RejectIncoming: true, Items: []reorderlist.Item{x, y}},
			{ID: "b", Items: []reorderlist.Item{z}},
			{ID: "c", Collapsed: true, Items: []reorderlist.Item{{ID: "w"}}},
		}
	}
	a, b := []reorderlist.Item{x, y}, []reorderlist.Item{z}
	for _, tc := range []struct {
		name         string
		move         reorderlist.GroupMove
		wantA, wantB []reorderlist.Item
	}{
		{"cross group", reorderlist.GroupMove{ID: "x", FromGroup: "a", ToGroup: "b", To: 1}, []reorderlist.Item{y}, []reorderlist.Item{z, x}},
		{"same group", reorderlist.GroupMove{ID: "x", FromGroup: "a", ToGroup: "a", To: 1}, []reorderlist.Item{y, x}, b},
		{"stale source", reorderlist.GroupMove{ID: "y", FromGroup: "a", ToGroup: "b", From: 0}, a, b},
		{"disabled item", reorderlist.GroupMove{ID: "y", FromGroup: "a", ToGroup: "b", From: 1}, a, b},
		{"past destination", reorderlist.GroupMove{ID: "x", FromGroup: "a", ToGroup: "b", To: 2}, a, b},
		{"missing group", reorderlist.GroupMove{ID: "x", FromGroup: "a", ToGroup: "missing"}, a, b},
		{"reject incoming", reorderlist.GroupMove{ID: "z", FromGroup: "b", ToGroup: "a"}, a, b},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input, want := newGroups(), newGroups()
			want[0].Items, want[1].Items = tc.wantA, tc.wantB
			got := reorderlist.ApplyGroupMove(input, tc.move)
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("ApplyGroupMove(%+v) = %+v, want %+v", tc.move, got, want)
			}
			for i := range got {
				got[i].Title = "Edited group"
				for j := range got[i].Items {
					got[i].Items[j].Title = "Edited item"
				}
			}
			if !reflect.DeepEqual(input, newGroups()) {
				t.Fatalf("original groups changed: %+v", input)
			}
		})
	}
}

func TestMoveToGroupSameGroupAndMissingIDs(t *testing.T) {
	x, y := reorderlist.Item{ID: "x"}, reorderlist.Item{ID: "y"}
	original, reordered := []reorderlist.Item{x, y}, []reorderlist.Item{y, x}
	for _, tc := range []struct {
		name, id, target string
		to               int
		want             []reorderlist.Item
	}{
		{"negative index", "x", "a", -1, reordered},
		{"past end", "x", "a", 4, reordered},
		{"same position", "y", "a", 1, original},
		{"missing item", "missing", "a", 0, original},
		{"missing group", "x", "missing", 0, original},
	} {
		t.Run(tc.name, func(t *testing.T) {
			groups := []reorderlist.Group{{ID: "a", Items: []reorderlist.Item{x, y}}}
			got := reorderlist.MoveToGroup(groups, tc.id, tc.target, tc.to)
			if len(got) != 1 || got[0].ID != "a" || !reflect.DeepEqual(got[0].Items, tc.want) {
				t.Fatalf("MoveToGroup returned %+v, want group a with %+v", got, tc.want)
			}
			got[0].ID = "edited"
			got[0].Items[0].ID = "edited"
			if groups[0].ID != "a" || !reflect.DeepEqual(groups[0].Items, original) {
				t.Fatalf("original group changed: %+v", groups[0])
			}
		})
	}
}

func TestGroupMoveIdentityRules(t *testing.T) {
	for _, tc := range []struct {
		name, groupID, hiddenItemID string
		invalid                     bool
	}{
		{"separate ID namespaces", "hidden\x00group", "source", false},
		{"empty group ID", "", "other", true},
		{"duplicate group ID", "target", "other", true},
		{"empty hidden item ID", "hidden", "", true},
		{"NUL in hidden item ID", "hidden", "a\x00b", true},
		{"duplicate across groups", "hidden", "y", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			groups := []reorderlist.Group{
				{ID: "source", Items: []reorderlist.Item{{ID: "x", Title: "First"}, {ID: "y"}}},
				{ID: "target"},
				{ID: tc.groupID, Collapsed: true, Items: []reorderlist.Item{{ID: tc.hiddenItemID}}},
			}
			move := reorderlist.GroupMove{ID: "x", FromGroup: "source", ToGroup: "target"}
			got := reorderlist.ApplyGroupMove(groups, move)
			if byID := reorderlist.MoveToGroup(groups, move.ID, move.ToGroup, -1); !reflect.DeepEqual(byID, got) {
				t.Fatalf("MoveToGroup returned %+v, ApplyGroupMove returned %+v", byID, got)
			}
			if tc.invalid {
				if !reflect.DeepEqual(got, groups) {
					t.Fatalf("invalid IDs allowed move: %+v", got)
				}
			} else if len(got[1].Items) != 1 || got[1].Items[0].ID != move.ID {
				t.Fatalf("valid IDs blocked move: %+v", got)
			}

			var state reorderlist.State
			tt := ui.NewTester(func(c *ui.Context) {
				reorderlist.Groups(c, &state, groups, reorderlist.GroupOptions{OnMove: func(reorderlist.GroupMove) {}})
			}, 400, 400)
			tt.SetLocale("en")
			tt.Frame()
			if grip, ok := tt.AccessByRole(ui.RoleButton, "First, item 1 of 2"); !ok || grip.Disabled != tc.invalid {
				t.Fatalf("first grip present=%t disabled=%t, want present and disabled=%t", ok, grip.Disabled, tc.invalid)
			}
		})
	}
}

func BenchmarkApplyGroupMove(b *testing.B) {
	for _, collapsed := range []bool{false, true} {
		b.Run(fmt.Sprintf("collapsed=%t", collapsed), func(b *testing.B) {
			groups := make([]reorderlist.Group, 8)
			for g := range groups {
				items := make([]reorderlist.Item, 64)
				for i := range items {
					items[i].ID = fmt.Sprintf("item-%d-%d", g, i)
				}
				groups[g] = reorderlist.Group{ID: fmt.Sprintf("group-%d", g), Items: items, Collapsed: collapsed}
			}
			move := reorderlist.GroupMove{ID: groups[0].Items[0].ID, FromGroup: groups[0].ID, ToGroup: groups[7].ID, To: 20}
			var moved []reorderlist.Group
			b.ReportAllocs()
			for b.Loop() {
				moved = reorderlist.ApplyGroupMove(groups, move)
			}
			if len(moved[0].Items) != 63 || len(moved[7].Items) != 65 || moved[7].Items[20].ID != move.ID {
				b.Fatal("item did not reach the destination index")
			}
		})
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
		reorderlist.List(c, &state, []reorderlist.Item{{ID: "long", Title: "A long command title with a complete readable tooltip", Detail: "Must not be shown", Actions: func() { ui.Button(c, "Run").OnClick(func() { clicks++ }) }}, {ID: "next", Title: "Next"}}, reorderlist.Options{Compact: true, HideNumbers: true, OnReorder: func(reorderlist.Move) { moves++ }})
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
	groups := []reorderlist.Group{{ID: "a", Title: "Favorites", Items: []reorderlist.Item{{ID: "x", Title: "One"}}}, {ID: "b", Title: "Available"}}
	tt := ui.NewTester(func(c *ui.Context) {
		for gi := range groups {
			for ii := range groups[gi].Items {
				if groups[gi].Items[ii].ID == "x" {
					groups[gi].Items[ii].Actions = func() {
						c.Key("child")
						b := ui.ButtonBase(c)
						count := ui.Local(b, "value", func() int { return 0 })
						b.Label(fmt.Sprintf("Local counter %d", *count)).Children(func() { ui.Text(c, "Value") })
						b.OnClick(func() { *count++ })
					}
				}
			}
		}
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
	tt := ui.NewTester(func(c *ui.Context) {
		groups := []reorderlist.Group{
			{ID: "first", Title: "First group", Items: []reorderlist.Item{{
				ID: "\x00group:first", Title: "Invalid item", Actions: func() {
					ui.Button(c, "Open invalid item").OnClick(func() { clicks++ })
				},
			}}},
			{ID: "second", Title: "Second group", Items: []reorderlist.Item{{ID: "valid", Title: "Valid item"}}},
		}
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

func TestGroupsCheckLivePermissionsAtDelivery(t *testing.T) {
	for _, input := range []string{"pointer", "keyboard"} {
		for _, change := range []string{"disabled item", "reject incoming", "policy", "cancel in policy", "move out", "same group"} {
			t.Run(input+"/"+change, func(t *testing.T) {
				groups := []reorderlist.Group{
					{ID: "source", RejectIncoming: true, Items: []reorderlist.Item{{ID: "a", Title: "A"}}},
					{ID: "target", Items: []reorderlist.Item{{ID: "b", Title: "B"}}},
				}
				if change == "same group" {
					groups[0].Items = append(groups[0].Items, groups[1].Items...)
					groups = groups[:1]
				}
				var state reorderlist.State
				var moves []reorderlist.GroupMove
				arm, delivering, permit := false, false, true
				options := reorderlist.GroupOptions{
					List:   reorderlist.Options{ReduceMotion: true},
					OnMove: func(m reorderlist.GroupMove) { moves = append(moves, m) },
				}
				if change == "policy" || change == "cancel in policy" {
					options.CanMove = func(reorderlist.GroupMove) bool {
						if !permit && change == "cancel in policy" {
							state.Cancel()
							return true
						}
						return permit
					}
				}
				tt := ui.NewTester(func(c *ui.Context) {
					root := ui.Column(c).FillWidth()
					root.Children(func() { reorderlist.Groups(c, &state, groups, options) })
					if delivering {
						switch change {
						case "disabled item":
							groups[0].Items[0].Disabled = true
						case "reject incoming":
							groups[1].RejectIncoming = true
						case "policy", "cancel in policy":
							permit = false
						}
					}
					root.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
						if arm {
							arm, delivering = false, true
							c.Invalidate()
						}
					})
				}, 500, 440)
				if input == "pointer" {
					x, y, _ := gripCenter(t, tt, "A", 1, 2)
					_, end, _ := gripCenter(t, tt, "B", 2, 2)
					tt.Press(x, y)
					tt.Move(x, end)
					arm = true
					tt.Release(x, end)
				} else {
					state.FocusHandle(nil, "a")
					tt.Frame()
					arm = true
					tt.Key(0, ui.KeyEnd)
				}
				if !delivering {
					t.Fatal("missed the delivery frame")
				}
				if change != "move out" && change != "same group" {
					if len(moves) != 0 {
						t.Fatalf("delivered stale move: %+v", moves)
					}
					return
				}
				want := reorderlist.GroupMove{ID: "a", FromGroup: "source", ToGroup: groups[len(groups)-1].ID, From: 0, To: 1}
				if len(moves) != 1 || moves[0] != want {
					t.Fatalf("got %+v, want one %+v", moves, want)
				}
			})
		}
	}
}

func TestGroupsMovePolicyTrace(t *testing.T) {
	for _, last := range []bool{false, true} {
		group := reorderlist.Group{ID: "g", Items: []reorderlist.Item{{ID: "a"}, {ID: "b"}, {ID: "c"}, {ID: "d"}}}
		var state reorderlist.State
		var trace []reorderlist.GroupMove
		tt := ui.NewTester(func(c *ui.Context) {
			reorderlist.Groups(c, &state, []reorderlist.Group{group}, reorderlist.GroupOptions{CanMove: func(m reorderlist.GroupMove) bool { trace = append(trace, m); return last && m.To == 3 }, OnMove: func(reorderlist.GroupMove) {}})
		}, 400, 300)
		trace = nil
		tt.Frame()
		var want []reorderlist.GroupMove
		for i, it := range group.Items {
			for j := range group.Items {
				if i != j {
					want = append(want, reorderlist.GroupMove{ID: it.ID, FromGroup: "g", ToGroup: "g", From: i, To: j})
				}
			}
		}
		if !reflect.DeepEqual(trace, want) {
			t.Fatalf("last=%v: got %+v want %+v", last, trace, want)
		}
	}
}
