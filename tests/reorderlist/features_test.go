package reorderlist_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/reorderlist"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSurfaceVariantsAndCompactIconInAllAppearances(t *testing.T) {
	surfaces := []struct {
		name string
		s    reorderlist.Surface
	}{
		{"cards", reorderlist.SurfaceCards},
		{"inset", reorderlist.SurfaceInset},
		{"flush", reorderlist.SurfaceFlush},
	}
	appearances := []theme.AppearanceMode{
		theme.AppearanceLight,
		theme.AppearanceDark,
		theme.AppearanceBlack,
	}

	for _, surf := range surfaces {
		for _, app := range appearances {
			t.Run(fmt.Sprintf("%s-%s", surf.name, app), func(t *testing.T) {
				var state reorderlist.State
				entries := []modelEntry{
					{id: "a", title: "Alpha"},
					{id: "b", title: "Beta"},
					{id: "c", title: "Gamma"},
				}
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.NewAppearance(theme.AppearanceOptions{Mode: app}).Theme)
					items := make([]reorderlist.Item, len(entries))
					for i, e := range entries {
						items[i] = reorderlist.Item{
							ID:    e.id,
							Title: e.title,
							Icon:  icons.Sparkles(),
						}
					}
					c.Key("surf")
					reorderlist.List(c, &state, items, reorderlist.Options{
						Surface: surf.s,
						Compact: true,
						OnReorder: func(m reorderlist.Move) {
							entries = reorderlist.MoveSlice(entries, m.From, m.To)
						},
					})
				}, 420, 320)
				tt.SetLocale("en")
				tt.Frame()

				gx0, gy0, _ := gripCenter(t, tt, "Alpha", 1, 3)
				_, gy2, _ := gripCenter(t, tt, "Gamma", 3, 3)
				tt.Press(gx0, gy0)
				tt.Move(gx0, gy2+8)
				if !state.Dragging() || state.TargetIndex() != 2 {
					t.Fatalf("expected active drag on %s: dragging=%v target=%d", surf.name, state.Dragging(), state.TargetIndex())
				}
				tt.Release(gx0, gy2+8)
				tt.Advance(600 * time.Millisecond)

				if !slices.Equal(entryIDs(entries), []string{"b", "c", "a"}) {
					t.Fatalf("surface %s reorder failed: got %v", surf.name, entryIDs(entries))
				}
				if tt.FramePending() {
					t.Fatalf("surface %s left pending frames after settle", surf.name)
				}
			})
		}
	}
}

func TestHandleRowDragSelectionAndActionIsolation(t *testing.T) {
	var state reorderlist.State
	entries := []modelEntry{
		{id: "first", title: "First Setting", detail: "Drag anywhere on row"},
		{id: "second", title: "Second Setting", detail: "Select by clicking body"},
		{id: "third", title: "Third Setting", detail: "Keep actions independent"},
	}
	selected := ""
	actionClicks := 0
	var moves []reorderlist.Move

	tt := ui.NewTester(func(c *ui.Context) {
		items := make([]reorderlist.Item, len(entries))
		for i, e := range entries {
			e := e
			items[i] = reorderlist.Item{
				ID:     e.id,
				Title:  e.title,
				Detail: e.detail,
				Actions: func(c *ui.Context) {
					button.IconButton(c, "Run "+e.id, icons.Zap(), button.ButtonStyle{
						Variant: button.Quiet,
						Size:    button.Small,
					}).OnClick(func() {
						actionClicks++
					})
				},
			}
		}
		c.Key("row-handle")
		reorderlist.List(c, &state, items, reorderlist.Options{
			Surface:    reorderlist.SurfaceInset,
			DragHandle: reorderlist.HandleRow,
			SelectedID: selected,
			OnSelect:   func(id string) { selected = id },
			OnReorder: func(m reorderlist.Move) {
				moves = append(moves, m)
				entries = reorderlist.MoveSlice(entries, m.From, m.To)
			},
		})
	}, 520, 360)
	tt.SetLocale("en")
	tt.Frame()

	// 1. Sub-threshold click on row title selects without reordering.
	title2, ok := tt.Find("Second Setting")
	if !ok {
		t.Fatal("missing Second Setting")
	}
	tt.Press(title2.X+20, title2.Y+title2.H/2)
	tt.Release(title2.X+20, title2.Y+title2.H/2)
	tt.Frame()
	if selected != "second" || len(moves) != 0 {
		t.Fatalf("row tap did not select cleanly: selected=%q moves=%v", selected, moves)
	}

	// 2. Clicking action button neither selects nor reorders.
	if err := tt.Click("Run third"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if actionClicks != 1 || selected != "second" || len(moves) != 0 {
		t.Fatalf("action click leaked into selection or reorder: clicks=%d selected=%q moves=%v", actionClicks, selected, moves)
	}

	// 3. Dragging from row body title (away from grip) reorders without changing selection.
	title1, ok := tt.Find("First Setting")
	if !ok {
		t.Fatal("missing First Setting")
	}
	title3, ok := tt.Find("Third Setting")
	if !ok {
		t.Fatal("missing Third Setting")
	}
	tt.Press(title1.X+30, title1.Y+title1.H/2)
	tt.Move(title1.X+30, title3.Y+title3.H/2+10)
	if !state.Dragging() || state.ActiveID() != "first" {
		t.Fatalf("HandleRow body drag did not lift row: dragging=%v active=%q", state.Dragging(), state.ActiveID())
	}
	tt.Release(title1.X+30, title3.Y+title3.H/2+10)
	tt.Advance(600 * time.Millisecond)

	if len(moves) != 1 || !slices.Equal(entryIDs(entries), []string{"second", "third", "first"}) {
		t.Fatalf("HandleRow body drag did not reorder: moves=%v order=%v", moves, entryIDs(entries))
	}
	if selected != "second" {
		t.Fatalf("completed HandleRow drag unexpectedly changed selection to %q", selected)
	}
	if tt.FramePending() {
		t.Fatal("HandleRow drag left pending frames after settle")
	}
}

func TestCanMovePreValidationBlocksDropAndKeyboardSkipsDisallowedSlots(t *testing.T) {
	var state reorderlist.State
	entries := []modelEntry{
		{id: "pinned", title: "Slot Zero"},
		{id: "a", title: "Item Alpha"},
		{id: "b", title: "Item Beta"},
		{id: "c", title: "Item Gamma"},
	}
	var moves []reorderlist.Move

	tt := ui.NewTester(func(c *ui.Context) {
		items := make([]reorderlist.Item, len(entries))
		for i, e := range entries {
			items[i] = reorderlist.Item{ID: e.id, Title: e.title}
		}
		c.Key("can-move")
		reorderlist.List(c, &state, items, reorderlist.Options{
			CanMove: func(m reorderlist.Move) bool {
				return m.From != 0 && m.To != 0
			},
			OnReorder: func(m reorderlist.Move) {
				moves = append(moves, m)
				entries = reorderlist.MoveSlice(entries, m.From, m.To)
			},
		})
	}, 460, 360)
	tt.SetLocale("en")
	tt.Frame()

	// 1. Pointer drag onto disallowed slot 0 flags TargetDisallowed and commits no move.
	gx2, gy2, _ := gripCenter(t, tt, "Item Beta", 3, 4)
	_, gy0, _ := gripCenter(t, tt, "Slot Zero", 1, 4)
	tt.Press(gx2, gy2)
	tt.Move(gx2, gy0)
	if !state.Dragging() || !state.TargetDisallowed() || state.TargetIndex() != 2 {
		t.Fatalf("expected disallowed drag target over slot 0: dragging=%v disallowed=%v target=%d", state.Dragging(), state.TargetDisallowed(), state.TargetIndex())
	}
	tt.Release(gx2, gy0)
	tt.Advance(600 * time.Millisecond)
	if len(moves) != 0 {
		t.Fatalf("disallowed drop emitted OnReorder: %+v", moves)
	}

	// 2. Keyboard Home from slot 3 skips disallowed slot 0 and lands on slot 1!
	state.FocusHandle(nil, "c")
	tt.Frame()
	tt.Key(0, ui.KeyHome)
	tt.Advance(600 * time.Millisecond)
	if len(moves) != 1 || moves[0] != (reorderlist.Move{ID: "c", From: 3, To: 1}) {
		t.Fatalf("keyboard Home did not skip disallowed slot 0: moves=%+v order=%v", moves, entryIDs(entries))
	}
	if tt.FramePending() {
		t.Fatal("CanMove keyboard move left pending frames")
	}
}

func TestGroupsKeyboardSkipsRejectIncomingAndCustomCanMove(t *testing.T) {
	var state reorderlist.State
	groups := []reorderlist.Group{
		{ID: "top", Title: "Locked Top", RejectIncoming: true, Items: []reorderlist.Item{{ID: "t1", Title: "Top One"}}},
		{ID: "mid-ok", Title: "Active", Items: []reorderlist.Item{{ID: "a1", Title: "Active One"}}},
		{ID: "mid-block", Title: "Blocked Mid", RejectIncoming: true, Items: []reorderlist.Item{{ID: "m1", Title: "Mid One"}}},
		{ID: "bot-ok", Title: "Queue", Items: []reorderlist.Item{{ID: "q1", Title: "Queue One"}}},
		{ID: "bot-block", Title: "Locked End", RejectIncoming: true, Items: []reorderlist.Item{{ID: "e1", Title: "End One"}}},
	}
	var moves []reorderlist.GroupMove

	tt := ui.NewTester(func(c *ui.Context) {
		c.Key("g-skip")
		reorderlist.Groups(c, &state, groups, reorderlist.GroupOptions{
			List: reorderlist.Options{Compact: true},
			OnMove: func(m reorderlist.GroupMove) {
				moves = append(moves, m)
				groups = reorderlist.ApplyGroupMove(groups, m)
			},
		})
	}, 420, 620)
	tt.SetLocale("en")
	tt.Frame()

	// 1. ArrowUp from Queue (bot-ok) skips Blocked Mid (RejectIncoming) and lands in Active (mid-ok)!
	state.FocusHandle(nil, "q1")
	tt.Frame()
	tt.Key(0, ui.KeyUp)
	tt.Advance(600 * time.Millisecond)
	if len(moves) != 1 || moves[0].ToGroup != "mid-ok" {
		t.Fatalf("ArrowUp was trapped by RejectIncoming middle group: moves=%+v", moves)
	}

	// 2. End skips Locked End (RejectIncoming) and lands in Queue (bot-ok)!
	tt.Key(0, ui.KeyEnd)
	tt.Advance(600 * time.Millisecond)
	if len(moves) != 2 || moves[1].ToGroup != "bot-ok" {
		t.Fatalf("End failed to skip trailing RejectIncoming group: moves=%+v", moves)
	}

	// 3. Home skips Locked Top (RejectIncoming) and lands at start of Active (mid-ok)!
	tt.Key(0, ui.KeyHome)
	tt.Advance(600 * time.Millisecond)
	if len(moves) != 3 || moves[2].ToGroup != "mid-ok" || moves[2].To != 0 {
		t.Fatalf("Home failed to skip leading RejectIncoming group: moves=%+v", moves)
	}
	if tt.FramePending() {
		t.Fatal("grouped keyboard skip left pending frames")
	}
}

func TestGroupsCollapseEmptyPlaceholderShowNumbersHeaderActionsAndMoveToGroup(t *testing.T) {
	var state reorderlist.State
	groups := []reorderlist.Group{
		{ID: "active", Title: "Active", Items: []reorderlist.Item{{ID: "a1", Title: "First"}, {ID: "a2", Title: "Second"}}},
		{ID: "archived", Title: "Archived", Collapsed: true, Items: []reorderlist.Item{{ID: "x1", Title: "Hidden One"}}},
		{ID: "inbox", Title: "Inbox", EmptyMessage: "Drop items here"},
	}
	headerActionClicks := 0
	var moves []reorderlist.GroupMove

	tt := ui.NewTester(func(c *ui.Context) {
		groups[0].HeaderActions = func(c *ui.Context) {
			button.Button(c, "Add", button.ButtonOptions{
				Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small},
			}).OnClick(func() { headerActionClicks++ })
		}
		c.Key("g-rich")
		reorderlist.Groups(c, &state, groups, reorderlist.GroupOptions{
			List:        reorderlist.Options{Compact: true},
			ShowNumbers: true,
			OnToggleCollapse: func(groupID string, collapsed bool) {
				for i := range groups {
					if groups[i].ID == groupID {
						groups[i].Collapsed = collapsed
					}
				}
			},
			OnMove: func(m reorderlist.GroupMove) {
				moves = append(moves, m)
				groups = reorderlist.ApplyGroupMove(groups, m)
			},
		})
	}, 440, 520)
	tt.SetLocale("en")
	tt.Frame()

	// Collapsed group hides its items, empty group shows EmptyMessage, ShowNumbers shows 01/02.
	if tt.HasText("Hidden One") {
		t.Fatal("collapsed group rendered its hidden item")
	}
	if !tt.HasText("Drop items here") {
		t.Fatal("empty group did not render EmptyMessage placeholder")
	}
	if !tt.HasText("01") || !tt.HasText("02") {
		t.Fatalf("ShowNumbers did not render per-group ordinals: %v", tt.Texts())
	}

	// HeaderActions button works independently.
	if err := tt.Click("Add"); err != nil {
		t.Fatal(err)
	}
	if headerActionClicks != 1 || len(moves) != 0 {
		t.Fatalf("HeaderActions failed: clicks=%d moves=%v", headerActionClicks, moves)
	}

	// Dragging an item onto the collapsed group header drops it into that group!
	gx, gy, _ := gripCenter(t, tt, "Second", 2, 2)
	archHdr, ok := tt.AccessByRole(ui.RoleHeading, "Archived · 1")
	if !ok {
		t.Fatal("missing collapsed group heading")
	}
	tt.Press(gx, gy)
	tt.Move(gx, archHdr.Bounds.Y+10)
	tt.Release(gx, archHdr.Bounds.Y+10)
	tt.Advance(600 * time.Millisecond)
	if len(moves) != 1 || moves[0].ToGroup != "archived" || len(groups[1].Items) != 2 {
		t.Fatalf("drop onto collapsed group header failed: moves=%+v archived=%d", moves, len(groups[1].Items))
	}

	// Clicking collapse toggle expands Archived and reveals both items.
	if err := tt.Click("Expand group Archived"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if groups[1].Collapsed || !tt.HasText("Hidden One") || !tt.HasText("Second") {
		t.Fatalf("expanding collapsed group failed: collapsed=%v texts=%v", groups[1].Collapsed, tt.Texts())
	}

	// Verify MoveToGroup helper (append with -1, insert at 0, immutable input).
	beforeLen := len(groups[2].Items)
	moved := reorderlist.MoveToGroup(groups, "a1", "inbox", -1)
	if len(groups[2].Items) != beforeLen || len(moved[2].Items) != 1 || moved[2].Items[0].ID != "a1" {
		t.Fatalf("MoveToGroup append failed: before=%d moved=%+v", beforeLen, moved[2].Items)
	}
}

func TestAutoScrollVerticalOvershootAndExternalScrollState(t *testing.T) {
	// 1. Bounded viewport continues auto-scrolling when pointer overshoots slightly past bottom edge,
	//    and stops when pointer moves far outside (> 96 DIP).
	var state reorderlist.State
	many := make([]reorderlist.Item, 20)
	for i := range many {
		many[i] = reorderlist.Item{ID: fmt.Sprintf("r-%d", i), Title: fmt.Sprintf("Row %02d", i)}
	}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(10).Children(func() {
			c.Key("over")
			reorderlist.List(c, &state, many, reorderlist.Options{
				Height:       200,
				ReduceMotion: true,
				OnReorder:    func(reorderlist.Move) {},
			})
		})
	}, 420, 400)
	tt.SetLocale("en")
	tt.Frame()

	sx0, sy0, _ := gripCenter(t, tt, "Row 00", 1, 20)
	_, beforeY, _ := gripCenter(t, tt, "Row 18", 19, 20)
	tt.Press(sx0, sy0)
	// Overshoot 30 DIP below the 10..210 viewport (y = 240): should continue auto-scrolling!
	tt.Move(sx0, 240)
	tt.Advance(400 * time.Millisecond)
	_, afterOvershootY, _ := gripCenter(t, tt, "Row 18", 19, 20)
	if beforeY-afterOvershootY < 100 {
		t.Fatalf("vertical overshoot past viewport edge failed to auto-scroll: delta=%v", beforeY-afterOvershootY)
	}
	// Move far outside (> 96 DIP below viewport, y = 340): auto-scroll must stop!
	tt.Move(sx0, 340)
	tt.Advance(50 * time.Millisecond)
	_, pausedY, _ := gripCenter(t, tt, "Row 18", 19, 20)
	tt.Advance(300 * time.Millisecond)
	_, stillY, _ := gripCenter(t, tt, "Row 18", 19, 20)
	if abs := stillY - pausedY; abs < -.5 || abs > .5 {
		t.Fatalf("auto-scroll continued far outside viewport: %v -> %v", pausedY, stillY)
	}
	tt.Release(sx0, 340)
	tt.Frame()

	// 2. Unbounded list with external Options.Scroll auto-scrolls parent scroll container.
	var outerScroll ui.ScrollState
	var extState reorderlist.State
	ttExt := ui.NewTester(func(c *ui.Context) {
		ui.Scroll(c).FillWidth().Height(200).TrackScroll(&outerScroll).Children(func() {
			c.Key("ext-list")
			reorderlist.List(c, &extState, many, reorderlist.Options{
				Scroll:       &outerScroll,
				ReduceMotion: true,
				OnReorder:    func(reorderlist.Move) {},
			})
		})
	}, 420, 260)
	ttExt.SetLocale("en")
	ttExt.Frame()

	ex0, ey0, _ := gripCenter(t, ttExt, "Row 00", 1, 20)
	ttExt.Press(ex0, ey0)
	ttExt.Move(ex0, 195)
	ttExt.Advance(400 * time.Millisecond)
	if outerScroll.Y < 80 {
		t.Fatalf("external Options.Scroll did not auto-scroll during drag: scroll.Y=%v", outerScroll.Y)
	}
	ttExt.Release(ex0, 195)
	ttExt.Frame()
	if ttExt.FramePending() {
		t.Fatal("external scroll drag left pending frames")
	}
}

func TestHostDrivenPermutationFLIPAndCustomBody(t *testing.T) {
	var state reorderlist.State
	entries := []modelEntry{
		{id: "a", title: "Alpha"},
		{id: "b", title: "Beta"},
		{id: "c", title: "Gamma"},
	}

	tt := ui.NewTester(func(c *ui.Context) {
		items := make([]reorderlist.Item, len(entries))
		for i, e := range entries {
			title := e.title
			items[i] = reorderlist.Item{
				ID:    e.id,
				Title: title,
				Body: func(c *ui.Context) {
					ui.Text(c, "Custom: "+title)
				},
			}
		}
		c.Key("flip")
		reorderlist.List(c, &state, items, reorderlist.Options{
			OnReorder: func(m reorderlist.Move) {
				entries = reorderlist.MoveSlice(entries, m.From, m.To)
			},
		})
	}, 420, 320)
	tt.SetLocale("en")
	tt.Frame()

	if !tt.HasText("Custom: Alpha") {
		t.Fatal("custom Item.Body did not render")
	}
	_, _, alphaBefore := gripCenter(t, tt, "Alpha", 1, 3)

	// Host reverses order programmatically without user drag: FLIP should start smoothly and settle cleanly.
	slices.Reverse(entries)
	tt.Frame()
	_, _, alphaImmediate := gripCenter(t, tt, "Alpha", 3, 3)
	// On the first frame after programmatic reversal, FLIP holds Alpha near its old Y before gliding down.
	if alphaImmediate.Y-alphaBefore.Y > 10 {
		t.Fatalf("host-driven reorder snapped immediately instead of FLIPing: before=%v immediate=%v", alphaBefore.Y, alphaImmediate.Y)
	}
	tt.Advance(700 * time.Millisecond)
	_, _, alphaSettled := gripCenter(t, tt, "Alpha", 3, 3)
	if alphaSettled.Y <= alphaBefore.Y+80 {
		t.Fatalf("FLIP did not settle Alpha into slot 3: before=%v settled=%v", alphaBefore.Y, alphaSettled.Y)
	}
	if tt.FramePending() {
		t.Fatal("host-driven FLIP left pending frames after settle")
	}
}
