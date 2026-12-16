package reorderlist_test

import (
	"fmt"
	"image"
	"reflect"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/reorderlist"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func BenchmarkGroupsMovePolicy(b *testing.B) {
	for _, size := range []int{64, 256} {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			initGroups := []reorderlist.Group{{ID: "g", Title: "Group"}}
			for i := range size {
				id := fmt.Sprintf("row-%03d", i)
				initGroups[0].Items = append(initGroups[0].Items, reorderlist.Item{ID: id, Title: id})
			}
			groups := ui.NewSignalFunc(initGroups, nil)
			var state reorderlist.State
			calls := 0
			options := reorderlist.GroupOptions{
				List: reorderlist.Options{Height: 240},
				CanMove: func(reorderlist.GroupMove) bool {
					calls++
					return false
				},
				OnMove: func(reorderlist.GroupMove) {},
			}
			tt := testkit.New(b, func() {
				reorderlist.Groups(&state, groups, options)
			}, testkit.WithSize(400, 280), testkit.WithReduceMotion(true))
			tt.Advance(time.Second)
			calls = 0
			b.ReportAllocs()
			for b.Loop() {
				groups.Set(initGroups)
				tt.Frame()
			}
			if calls != b.N*size*(size-1) {
				b.Fatalf("got %d policy calls in %d updates, want %d", calls, b.N, b.N*size*(size-1))
			}
			b.ReportMetric(float64(calls)/float64(b.N), "policy/op")
		})
	}
}

func TestGroupsTransferEmptyCancelRejectMutationAndFocus(t *testing.T) {
	var state reorderlist.State
	groups := ui.NewSignalFunc([]reorderlist.Group{
		{ID: "a", Title: "Favorites", Items: []reorderlist.Item{{ID: "one", Title: "One"}, {ID: "two", Title: "Two"}}},
		{ID: "b", Title: "Available"},
		{ID: "c", Title: "Later"},
	}, nil)
	var moves []reorderlist.GroupMove
	adopt := true
	disabled := ui.NewSignal(false)
	mounted := ui.NewSignal(true)
	tt := testkit.New(t, func() {
		ui.Show(mounted, func() {
			reorderlist.Groups(&state, groups, reorderlist.GroupOptions{
				List: reorderlist.Options{Compact: true},
				OnMove: func(m reorderlist.GroupMove) {
					moves = append(moves, m)
					if adopt {
						groups.Set(reorderlist.ApplyGroupMove(groups.Peek(), m))
					}
				},
			}).Disabled(disabled)
		})
		ui.Show(func() bool { return !mounted.Get() }, func() {
			ui.Text("Unmounted")
		})
	}, testkit.WithSize(320, 600))
	tt.SetLocale("en")
	tt.Frame()
	state.FocusHandle("two")
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Advance(700 * time.Millisecond)
	if len(moves) != 1 || moves[0] != (reorderlist.GroupMove{ID: "two", FromGroup: "a", ToGroup: "b", From: 1, To: 0}) {
		t.Fatalf("empty transfer: %+v", moves)
	}
	gs := groups.Peek()
	if len(gs[0].Items) != 1 || len(gs[1].Items) != 1 || gs[1].Items[0].ID != "two" {
		t.Fatal("membership lost")
	}
	// The same retained grip remains focused across the group change.
	tt.Key(0, ui.KeyEnd)
	tt.Advance(700 * time.Millisecond)
	gs = groups.Peek()
	if len(moves) != 2 || gs[2].Items[0].ID != "two" || len(gs[1].Items) != 0 {
		t.Fatalf("focused cross-group move: %+v", moves)
	}
	// Host decline leaves the authoritative membership intact.
	adopt = false
	tt.Key(0, ui.KeyHome)
	tt.Advance(700 * time.Millisecond)
	gs = groups.Peek()
	if len(moves) != 3 || len(gs[2].Items) != 1 {
		t.Fatal("decline changed membership")
	}
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("decline did not settle")
	}
	// Pointer to another group previews without host mutation; Escape never commits.
	gx, gy, _ := gripCenter(t, tt, "One", 1, 2)
	tt.Press(ui.Point{X: gx, Y: gy}, 0)
	tt.MoveTo(ui.Point{X: gx, Y: gy + 140})
	if !state.Dragging() || len(groups.Peek()[0].Items) != 1 || len(moves) != 3 {
		t.Fatal("preview wrote host")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Release(ui.Point{X: gx, Y: gy + 140})
	tt.Advance(700 * time.Millisecond)
	if len(moves) != 3 {
		t.Fatal("escape submitted")
	}
	// Host changes while held invalidate the old gesture.
	gx, gy, _ = gripCenter(t, tt, "One", 1, 2)
	tt.Press(ui.Point{X: gx, Y: gy}, 0)
	tt.MoveTo(ui.Point{X: gx, Y: gy + 120})
	next := slices.Clone(groups.Peek())
	next[0].Items = append(slices.Clone(next[0].Items), reorderlist.Item{ID: "new", Title: "New"})
	groups.Set(next)
	tt.Frame()
	tt.Release(ui.Point{X: gx, Y: gy + 120})
	tt.Advance(700 * time.Millisecond)
	if len(moves) != 3 {
		t.Fatal("stale gesture submitted")
	}
	gx, gy, _ = gripCenter(t, tt, "One", 1, 3)
	tt.Press(ui.Point{X: gx, Y: gy}, 0)
	tt.MoveTo(ui.Point{X: gx, Y: gy + 120})
	disabled.Set(true)
	tt.Frame()
	tt.Release(ui.Point{X: gx, Y: gy + 120})
	if len(moves) != 3 || state.Dragging() {
		t.Fatal("disabled gesture survived")
	}
	disabled.Set(false)
	tt.Frame()
	gx, gy, _ = gripCenter(t, tt, "One", 1, 3)
	tt.Press(ui.Point{X: gx, Y: gy}, 0)
	tt.MoveTo(ui.Point{X: gx, Y: gy + 120})
	mounted.Set(false)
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
			tt := testkit.New(t, func() {
				reorderlist.Groups(&state, groups, reorderlist.GroupOptions{OnMove: func(reorderlist.GroupMove) {}})
			}, testkit.WithSize(400, 400))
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
			groups := ui.NewSignalFunc([]reorderlist.Group{
				{ID: "shown", Title: "Shown", Items: []reorderlist.Item{{ID: "a", Title: "Alpha"}}},
				{ID: "hidden", Title: "Hidden", Items: []reorderlist.Item{{ID: "b", Title: "Beta"}, {ID: "c", Title: "Gamma"}, {ID: "d", Title: "Delta"}}},
			}, nil)
			tt := testkit.New(t, func() {
				reorderlist.Groups(&state, groups, reorderlist.GroupOptions{
					List:   reorderlist.Options{Height: 145, Compact: true},
					OnMove: func(reorderlist.GroupMove) { t.Error("host transfer emitted a move intent") },
				})
			}, testkit.WithSize(400, 300), testkit.WithReduceMotion(reduced))
			tt.SetLocale("en")
			tt.Frame()
			_, _, before := gripCenter(t, tt, "Alpha", 1, 4)
			if before.Y+before.H > 145 {
				t.Fatalf("source should start inside the viewport: %v", before)
			}

			groups.Set(reorderlist.ApplyGroupMove(groups.Peek(), reorderlist.GroupMove{ID: "a", FromGroup: "shown", ToGroup: "hidden", To: 3}))
			state.Reveal("a")
			tt.Frame()
			tt.Advance(time.Second)
			_, _, after := gripCenter(t, tt, "Alpha", 4, 4)
			if after.Y < 0 || after.Y+after.H > 146 {
				t.Fatalf("destination grip was not revealed in the viewport: %v", after)
			}
			if tt.Focused("Alpha, item 4 of 4") || tt.FrameRequested() || tt.Animating() {
				t.Fatal("host reveal changed focus or left pending frames")
			}
		})
	}
}

func TestCompactSingleLineAndIndependentAction(t *testing.T) {
	var state reorderlist.State
	clicks, moves := 0, 0
	tt := testkit.New(t, func() {
		reorderlist.List(&state, []reorderlist.Item{
			{
				ID:     "long",
				Title:  "A long command title with a complete readable tooltip",
				Detail: "Must not be shown",
				Actions: func() {
					ui.Button("Run").OnClick(func() { clicks++ })
				},
			},
			{ID: "next", Title: "Next"},
		}, reorderlist.Options{Compact: true, HideNumbers: true, OnReorder: func(reorderlist.Move) { moves++ }})
	}, testkit.WithSize(280, 240))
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
	buildAction := func() {
		count := ui.NewSignal(0).OwnedWrite()
		ui.ButtonBase().
			Label(func() string { return fmt.Sprintf("Local counter %d", count.Get()) }).
			OnClick(func() { count.Set(count.Peek() + 1) }).
			Children(func() { ui.Text("Value") })
	}
	groups := ui.NewSignalFunc([]reorderlist.Group{
		{ID: "a", Title: "Favorites", Items: []reorderlist.Item{{ID: "x", Revision: 1, Title: "One", Actions: buildAction}}},
		{ID: "b", Title: "Available"},
	}, nil)
	tt := testkit.New(t, func() {
		reorderlist.Groups(&state, groups, reorderlist.GroupOptions{
			List: reorderlist.Options{Compact: true},
			OnMove: func(m reorderlist.GroupMove) {
				calls++
				groups.Set(reorderlist.ApplyGroupMove(groups.Peek(), m))
			},
		})
	}, testkit.WithSize(320, 420))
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
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.MoveTo(ui.Point{X: x, Y: h.Bounds.Y + 20})
	tt.MoveTo(ui.Point{X: x, Y: y})
	tt.MoveTo(ui.Point{X: x, Y: h.Bounds.Y + 22})
	if len(groups.Peek()[0].Items) != 1 || calls != 0 {
		t.Fatal("preview mutated host")
	}
	tt.Release(ui.Point{X: x, Y: h.Bounds.Y + 22})
	tt.Advance(time.Second)
	gs := groups.Peek()
	if calls != 1 || len(gs[0].Items) != 0 || len(gs[1].Items) != 1 {
		t.Fatalf("drop failed: calls=%d groups=%+v", calls, gs)
	}
	_, ok = tt.AccessByRole(ui.RoleButton, "Local counter 1")
	if !ok {
		t.Fatal("native child value reset during cross-group move")
	}
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("drop not idle")
	}
	// A receiver policy change while held must never emit the old intent.
	x, y, _ = gripCenter(t, tt, "One", 1, 1)
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.MoveTo(ui.Point{X: x, Y: 20})
	next := slices.Clone(groups.Peek())
	next[0].RejectIncoming = true
	groups.Set(next)
	tt.Frame()
	tt.Release(ui.Point{X: x, Y: 20})
	tt.Advance(time.Second)
	if calls != 1 {
		t.Fatal("newly rejecting group received stale drop")
	}
}

func TestInvalidGroupedItemIDLeavesBodyAndActionsUsable(t *testing.T) {
	var state reorderlist.State
	clicks := 0
	tt := testkit.New(t, func() {
		groups := []reorderlist.Group{
			{ID: "first", Title: "First group", Items: []reorderlist.Item{{
				ID: "\x00group:first", Title: "Invalid item", Actions: func() {
					ui.Button("Open invalid item").OnClick(func() { clicks++ })
				},
			}}},
			{ID: "second", Title: "Second group", Items: []reorderlist.Item{{ID: "valid", Title: "Valid item"}}},
		}
		reorderlist.Groups(&state, groups, reorderlist.GroupOptions{
			OnMove: func(reorderlist.GroupMove) { t.Error("invalid identities allowed a move") },
		})
	}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	if !tt.HasText("Invalid item") {
		t.Fatal("invalid item ID replaced the item body with a group header")
	}
	if err := tt.Click("Open invalid item"); err != nil || clicks != 1 {
		t.Fatalf("invalid ID blocked the independent action: clicks=%d, err=%v", clicks, err)
	}
}

func TestGroupsCheckLivePermissionsAtDelivery(t *testing.T) {
	for _, inputKind := range []string{"pointer", "keyboard"} {
		for _, change := range []string{"disabled item", "reject incoming", "policy", "cancel in policy", "move out", "same group"} {
			t.Run(inputKind+"/"+change, func(t *testing.T) {
				initGroups := []reorderlist.Group{
					{ID: "source", RejectIncoming: true, Items: []reorderlist.Item{{ID: "a", Title: "A"}}},
					{ID: "target", Items: []reorderlist.Item{{ID: "b", Title: "B"}}},
				}
				if change == "same group" {
					initGroups[0].Items = append(initGroups[0].Items, initGroups[1].Items...)
					initGroups = initGroups[:1]
				}
				groups := ui.NewSignalFunc(initGroups, nil)
				var state reorderlist.State
				var moves []reorderlist.GroupMove
				permit := true
				options := reorderlist.GroupOptions{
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
				tt := testkit.New(t, func() {
					ui.Column().Style(s.Width(s.Fill)).Children(func() {
						reorderlist.Groups(&state, groups, options)
					})
				}, testkit.WithSize(500, 440), testkit.WithReduceMotion(true))
				tt.SetLocale("en")

				applyChange := func() {
					next := slices.Clone(groups.Peek())
					for i := range next {
						next[i].Items = slices.Clone(next[i].Items)
					}
					switch change {
					case "disabled item":
						next[0].Items[0].Disabled = true
						groups.Set(next)
					case "reject incoming":
						next[1].RejectIncoming = true
						groups.Set(next)
					case "policy", "cancel in policy":
						permit = false
					}
				}

				if inputKind == "pointer" {
					x, y, _ := gripCenter(t, tt, "A", 1, 2)
					_, end, _ := gripCenter(t, tt, "B", 2, 2)
					tt.Press(ui.Point{X: x, Y: y}, 0)
					tt.MoveTo(ui.Point{X: x, Y: end})
					applyChange()
					tt.Release(ui.Point{X: x, Y: end})
				} else {
					state.FocusHandle("a")
					tt.Frame()
					applyChange()
					tt.Key(0, ui.KeyEnd)
				}
				if change != "move out" && change != "same group" {
					if len(moves) != 0 {
						t.Fatalf("delivered stale move: %+v", moves)
					}
					return
				}
				gs := groups.Peek()
				want := reorderlist.GroupMove{ID: "a", FromGroup: "source", ToGroup: gs[len(gs)-1].ID, From: 0, To: 1}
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
		groupsSig := ui.NewSignalFunc([]reorderlist.Group{group}, nil)
		var state reorderlist.State
		var trace []reorderlist.GroupMove
		tt := testkit.New(t, func() {
			reorderlist.Groups(&state, groupsSig, reorderlist.GroupOptions{
				CanMove: func(m reorderlist.GroupMove) bool {
					trace = append(trace, m)
					return last && m.To == 3
				},
				OnMove: func(reorderlist.GroupMove) {},
			})
		}, testkit.WithSize(400, 300))
		trace = nil
		groupsSig.Set([]reorderlist.Group{group})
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

func assertRegionMatches(t *testing.T, label string, got, want *image.RGBA, r ui.Rect) {
	t.Helper()
	actual, baseline := testkit.CropRGBA(got, r), testkit.CropRGBA(want, r)
	if actual.Bounds().Empty() || actual.Bounds() != baseline.Bounds() || !slices.Equal(actual.Pix, baseline.Pix) {
		t.Fatalf("%s: region %v differs from the resting list", label, r)
	}
}

func TestLandingWellClearedAfterDropsAndCancels(t *testing.T) {
	appearances := []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight},
		{Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceBlack},
	}

	t.Run("cross group empty drop decline cancel and reduced motion", func(t *testing.T) {
		for _, app := range appearances {
			cases := []string{"rest", "reduced"}
			if app.Mode == theme.AppearanceLight {
				cases = append(cases, "cancel-press", "invalid-groups")
			}
			for _, scenario := range cases {
				reduced := scenario == "reduced"
				name := fmt.Sprintf("%s/%s", app.Mode, scenario)
				t.Run(name, func(t *testing.T) {
					tok := theme.Resolve(app.Mode, app.HighContrast)

					initialGroups := func() []reorderlist.Group {
						return []reorderlist.Group{
							{ID: "available", Title: "Available", Items: []reorderlist.Item{
								{ID: "one", Title: "First command"},
								{ID: "two", Title: "Second command"},
							}},
							{ID: "later", Title: "Later", EmptyMessage: "Drop commands here"},
						}
					}
					droppedGroups := reorderlist.ApplyGroupMove(initialGroups(), reorderlist.GroupMove{
						ID: "two", FromGroup: "available", ToGroup: "later", From: 1, To: 0,
					})

					mountList := func(state *reorderlist.State, groups *ui.Signal[[]reorderlist.Group], move func(reorderlist.GroupMove)) *testkit.Harness {
						h := testkit.New(t, func() {
							tks := theme.TokensOf()
							ui.Column().Style(s.Size(s.Fill), s.Padding(16), s.Dynamic(func() s.Attr {
								return s.Background(tks.Get().Surface.Canvas)
							})).Children(func() {
								reorderlist.Groups(state, groups, reorderlist.GroupOptions{
									List:   reorderlist.Options{Compact: true, MaxHeight: 360},
									OnMove: move,
								})
							})
						}, testkit.WithSize(420, 420), testkit.WithAppearanceOptions(app), testkit.WithReduceMotion(reduced))
						h.SetLocale("en")
						h.MoveTo(ui.Point{X: 2, Y: 2})
						h.Frame()
						return h
					}
					refImg := mountList(&reorderlist.State{}, ui.NewSignalFunc(droppedGroups, nil), func(reorderlist.GroupMove) {}).Image()
					var state reorderlist.State
					groups := ui.NewSignalFunc(initialGroups(), nil)
					var moves []reorderlist.GroupMove
					tt := mountList(&state, groups, func(m reorderlist.GroupMove) {
						moves = append(moves, m)
						if len(moves) == 1 {
							groups.Set(reorderlist.ApplyGroupMove(groups.Peek(), m))
						}
					})

					gx, gy, _ := gripCenter(t, tt, "Second command", 2, 2)
					emptyBox, ok := tt.Find("Drop commands here")
					if !ok {
						t.Fatal("missing empty group placeholder")
					}
					dropPt := ui.Point{X: gx, Y: emptyBox.Y + emptyBox.H/2}
					tt.Press(ui.Point{X: gx, Y: gy}, 0)
					tt.MoveTo(ui.Point{X: gx, Y: gy + 12})
					tt.MoveTo(dropPt)
					if !state.Dragging() {
						t.Fatal("cross-group drag did not lift")
					}
					tt.Release(dropPt)
					tt.MoveTo(ui.Point{X: 2, Y: 2})

					if !reduced {
						// Brief landing feedback must remain active right after drop.
						tt.Advance(24 * time.Millisecond)
						listNode, ok := tt.AccessByRole(ui.RoleList, "Reorderable list")
						if !ok {
							t.Fatal("missing list after drop")
						}
						_, _, movedGrip := gripCenter(t, tt, "Second command", 2, 2)
						glowArea := ui.Rect{X: listNode.Bounds.X, Y: movedGrip.Y - 10, W: listNode.Bounds.W, H: movedGrip.H + 20}
						if !tt.AreaHasColor(glowArea, tok.Selection.Mark, 18) {
							t.Fatal("expected brief drop glow right after accepted drop")
						}
					}

					// Interrupt the glow before its timer expires. Restoring a
					// valid list must not bring back the mark.
					switch scenario {
					case "cancel-press":
						x, y, _ := gripCenter(t, tt, "First command", 1, 2)
						pos := ui.Point{X: x, Y: y}
						tt.Press(pos, 0)
						if state.ActiveID() != "one" || state.Dragging() {
							t.Fatalf("expected a pending press, got %q", state.ActiveID())
						}
						state.Cancel()
						tt.Release(pos)
						tt.MoveTo(ui.Point{X: 2, Y: 2})
					case "invalid-groups":
						invalid := initialGroups()
						invalid[0].Items[1].ID = "one"
						groups.Set(invalid)
						tt.Frame()
						groups.Set(droppedGroups)
						tt.Frame()
					}
					tt.Advance(800 * time.Millisecond)
					if tt.FrameRequested() || tt.Animating() {
						t.Fatal("list did not settle idle after cross-group drop")
					}
					if gs := groups.Peek(); len(gs[1].Items) != 1 || gs[1].Items[0].ID != "two" {
						t.Fatalf("empty group did not adopt item: %+v", gs)
					}

					listNode, ok := tt.AccessByRole(ui.RoleList, "Reorderable list")
					if !ok {
						t.Fatal("missing settled list")
					}
					rowNode, ok := tt.AccessByRole(ui.RoleListItem, "Second command, item 2 of 2 Second command")
					if !ok {
						t.Fatal("missing moved row item")
					}
					assertRegionMatches(t, "after cross-group drop", tt.Image(), refImg, listNode.Bounds)

					// The host declines the next move. Canceling a later drag to the
					// same target must not deliver another move.
					for _, cancel := range []bool{false, true} {
						x, y, _ := gripCenter(t, tt, "First command", 1, 2)
						to := ui.Point{X: x, Y: rowNode.Bounds.Center().Y}
						tt.Press(ui.Point{X: x, Y: y}, 0)
						tt.MoveTo(to)
						if !state.Dragging() || state.TargetDisallowed() || state.TargetIndex() <= 1 {
							t.Fatalf("cancel=%t: missing drag into second group, target=%d", cancel, state.TargetIndex())
						}
						if cancel {
							tt.Key(0, ui.KeyEscape)
						}
						tt.Release(to)
						tt.MoveTo(ui.Point{X: 2, Y: 2})
						tt.Advance(800 * time.Millisecond)
						if len(moves) != 2 || moves[1].ID != "one" || moves[1].ToGroup != "later" || tt.FrameRequested() || tt.Animating() {
							t.Fatalf("cancel=%t: moves=%+v idle=%t", cancel, moves, !tt.FrameRequested() && !tt.Animating())
						}
						assertRegionMatches(t, fmt.Sprintf("cancel=%t", cancel), tt.Image(), refImg, listNode.Bounds)
					}
				})
			}
		}
	})

	t.Run("same group flush surface clears landing well after drop", func(t *testing.T) {
		for _, reduced := range []bool{false, true} {
			t.Run(fmt.Sprintf("reduced=%t", reduced), func(t *testing.T) {
				initial := []reorderlist.Item{
					{ID: "a", Title: "Alpha"},
					{ID: "b", Title: "Beta"},
					{ID: "c", Title: "Gamma"},
				}
				reordered := reorderlist.MoveSlice(initial, 0, 2)

				var refState reorderlist.State
				refTT := testkit.New(t, func() {
					tks := theme.TokensOf()
					ui.Column().Style(s.Size(s.Fill), s.Padding(16), s.Dynamic(func() s.Attr {
						return s.Background(tks.Get().Surface.Canvas)
					})).Children(func() {
						reorderlist.List(&refState, reordered, reorderlist.Options{
							Surface:   reorderlist.SurfaceFlush,
							Compact:   true,
							OnReorder: func(reorderlist.Move) {},
						})
					})
				}, testkit.WithSize(360, 260), testkit.WithReduceMotion(reduced))
				refTT.SetLocale("en")
				refTT.MoveTo(ui.Point{X: 2, Y: 2})
				refTT.Frame()
				refImg := refTT.Image()

				var state reorderlist.State
				items := ui.NewSignalFunc(initial, nil)
				tt := testkit.New(t, func() {
					tks := theme.TokensOf()
					ui.Column().Style(s.Size(s.Fill), s.Padding(16), s.Dynamic(func() s.Attr {
						return s.Background(tks.Get().Surface.Canvas)
					})).Children(func() {
						reorderlist.List(&state, items, reorderlist.Options{
							Surface: reorderlist.SurfaceFlush,
							Compact: true,
							OnReorder: func(m reorderlist.Move) {
								items.Set(reorderlist.MoveSlice(items.Peek(), m.From, m.To))
							},
						})
					})
				}, testkit.WithSize(360, 260), testkit.WithReduceMotion(reduced))
				tt.SetLocale("en")
				tt.Frame()

				gx0, gy0, _ := gripCenter(t, tt, "Alpha", 1, 3)
				_, gy2, _ := gripCenter(t, tt, "Gamma", 3, 3)
				tt.Press(ui.Point{X: gx0, Y: gy0}, 0)
				tt.MoveTo(ui.Point{X: gx0, Y: gy2 + 6})
				tt.Release(ui.Point{X: gx0, Y: gy2 + 6})
				tt.MoveTo(ui.Point{X: 2, Y: 2})
				tt.Advance(800 * time.Millisecond)

				if got := items.Peek(); got[2].ID != "a" {
					t.Fatalf("same-group flush reorder failed: %+v", got)
				}
				if tt.FrameRequested() || tt.Animating() {
					t.Fatal("flush reorder did not settle idle")
				}
				listNode, ok := tt.AccessByRole(ui.RoleList, "Reorderable list")
				if !ok {
					t.Fatal("missing settled flush list")
				}
				assertRegionMatches(t, "after same-group flush drop", tt.Image(), refImg, listNode.Bounds)
			})
		}
	})
}
