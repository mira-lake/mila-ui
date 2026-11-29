package reorderlist_test

import (
	"fmt"
	"image/color"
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
	appearances := []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight},
		{Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	}

	for _, surf := range surfaces {
		for _, app := range appearances {
			t.Run(fmt.Sprintf("%s/%s/contrast=%t", surf.name, app.Mode, app.HighContrast), func(t *testing.T) {
				appearance := theme.NewAppearance(app)
				mark := theme.TokensForAppearance(appearance).Selection.Mark
				wantMark := color.RGBA{R: mark.R, G: mark.G, B: mark.B, A: 255}
				var state reorderlist.State
				entries := []modelEntry{
					{id: "a", title: "Alpha"},
					{id: "b", title: "Beta"},
					{id: "c", title: "Gamma"},
				}
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(appearance.Theme)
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
						Surface:    surf.s,
						Compact:    true,
						SelectedID: "a",
						OnReorder: func(m reorderlist.Move) {
							entries = reorderlist.MoveSlice(entries, m.From, m.To)
						},
					})
				}, 420, 320)
				tt.SetLocale("en")
				tt.Frame()

				gx0, gy0, _ := gripCenter(t, tt, "Alpha", 1, 3)
				img := tt.Image()
				marked := false
				for x := 0; x < int(gx0)-10; x++ {
					marked = marked || img.RGBAAt(x, int(gy0)) == wantMark
				}
				if !marked {
					t.Fatalf("selected row is missing its leading token mark %v", wantMark)
				}
				_, gy2, _ := gripCenter(t, tt, "Gamma", 3, 3)
				if app.Mode == theme.AppearanceBlack {
					sel := theme.TokensForAppearance(appearance).Selection.Surface
					wantSel := color.RGBA{R: sel.R, G: sel.G, B: sel.B, A: 255}
					if px := img.RGBAAt(300, int(gy0)); px != wantSel {
						t.Fatalf("OLED selected row interior = %v, want %v", px, wantSel)
					}
					if px := img.RGBAAt(300, int(gy2)); px != (color.RGBA{A: 255}) {
						t.Fatalf("OLED unselected row interior = %v, want opaque black", px)
					}
				}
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
					button.IconButton(c, "Run "+e.id, icons.Zap(), button.Style{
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

	// 4. Custom GroupOptions.CanMove blocks cross-group transfer into "bot-ok" and makes
	//    items with zero legal destinations expose an inert grip.
	var canState reorderlist.State
	canGroups := []reorderlist.Group{
		{ID: "a", Title: "Alpha", Items: []reorderlist.Item{{ID: "solo", Title: "Solo"}, {ID: "free", Title: "Free"}}},
		{ID: "b", Title: "Beta", Items: []reorderlist.Item{{ID: "b1", Title: "Beta One"}}},
	}
	canMoves := 0
	ttCan := ui.NewTester(func(c *ui.Context) {
		c.Key("g-can")
		reorderlist.Groups(c, &canState, canGroups, reorderlist.GroupOptions{
			List: reorderlist.Options{Compact: true},
			CanMove: func(m reorderlist.GroupMove) bool {
				if m.ID == "solo" {
					return false
				}
				return m.ToGroup != "b"
			},
			OnMove: func(m reorderlist.GroupMove) {
				canMoves++
				canGroups = reorderlist.ApplyGroupMove(canGroups, m)
			},
		})
	}, 420, 420)
	ttCan.SetLocale("en")
	ttCan.Frame()
	if g, ok := ttCan.AccessByRole(ui.RoleButton, "Solo, item 1 of 3"); !ok || !g.Disabled {
		t.Fatalf("item blocked by GroupOptions.CanMove for all destinations should expose inert grip: %+v", g)
	}
	canState.FocusHandle(nil, "free")
	ttCan.Frame()
	ttCan.Key(0, ui.KeyDown) // blocked from entering "b" by CanMove
	ttCan.Advance(500 * time.Millisecond)
	if canMoves != 0 {
		t.Fatalf("GroupOptions.CanMove allowed forbidden keyboard cross-group move: %d", canMoves)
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
			button.Button(c, "Add", button.Options{
				Style: button.Style{Variant: button.Quiet, Size: button.Small},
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

func TestHandleRowWidthSwitchDoesNotPrematurelyCommitAndDisableDoesNotResurrect(t *testing.T) {
	// Shrinking container across the 440 DIP narrow breakpoint mid-body-drag must NOT commit while held.
	var state reorderlist.State
	entries := []modelEntry{
		{id: "a", title: "Alpha"},
		{id: "b", title: "Beta"},
		{id: "c", title: "Gamma"},
	}
	boxW := float32(520)
	moves := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Width(boxW).Children(func() {
			items := make([]reorderlist.Item, len(entries))
			for i, e := range entries {
				e := e
				items[i] = reorderlist.Item{
					ID:       e.id,
					Title:    e.title,
					Disabled: e.disabled,
					Actions: func(c *ui.Context) {
						ui.Text(c, "Tag")
					},
				}
			}
			c.Key("resize-drag")
			reorderlist.List(c, &state, items, reorderlist.Options{
				DragHandle: reorderlist.HandleRow,
				OnReorder: func(m reorderlist.Move) {
					moves++
					entries = reorderlist.MoveSlice(entries, m.From, m.To)
				},
			})
		})
	}, 560, 420)
	tt.SetLocale("en")
	tt.Frame()

	tA, ok := tt.Find("Alpha")
	if !ok {
		t.Fatal("missing Alpha")
	}
	tC, ok := tt.Find("Gamma")
	if !ok {
		t.Fatal("missing Gamma")
	}
	tt.Press(tA.X+20, tA.Y+tA.H/2)
	tt.Move(tA.X+20, tC.Y+tC.H/2+6)
	if !state.Dragging() {
		t.Fatal("expected active HandleRow drag before width switch")
	}
	// Shrink across narrow breakpoint while pointer is still held!
	boxW = 370
	tt.Frame()
	tt.Frame()
	if moves != 0 {
		t.Fatalf("width breakpoint switch mid-drag prematurely committed move: moves=%d order=%v", moves, entryIDs(entries))
	}
	tt.Release(tA.X+20, tC.Y+tC.H/2+6)
	tt.Advance(500 * time.Millisecond)
	if moves != 0 {
		t.Fatalf("lost source node after width switch committed on release: moves=%d", moves)
	}

	// Disabling and re-enabling the active item mid-press must NOT resurrect the canceled gesture.
	boxW = 520
	tt.Frame()
	tt.Frame()
	gxA, gyA, _ := gripCenter(t, tt, "Alpha", 1, 3)
	_, gyC, _ := gripCenter(t, tt, "Gamma", 3, 3)
	tt.Press(gxA, gyA)
	tt.Move(gxA, gyC)
	entries[0].disabled = true
	tt.Frame()
	if state.Dragging() {
		t.Fatal("disabling active item did not cancel drag")
	}
	// Re-enable before releasing pointer: same press must stay canceled!
	entries[0].disabled = false
	tt.Frame()
	tt.Move(gxA, gyC+10)
	if state.Dragging() {
		t.Fatal("re-enabling disabled item mid-press resurrected canceled gesture")
	}
	tt.Release(gxA, gyC+10)
	tt.Advance(500 * time.Millisecond)
	if moves != 0 {
		t.Fatalf("resurrected gesture emitted move: %d", moves)
	}
}

func TestGroupsUpwardDragOntoCollapsedOrFirstHeaderAndHiddenMutationCancel(t *testing.T) {
	// Dragging UP from Open onto collapsed RejectIncoming middle header must mark
	//        TargetDisallowed and must NOT drop into Previous!
	var state reorderlist.State
	groups := []reorderlist.Group{
		{ID: "prev", Title: "Previous", Items: []reorderlist.Item{{ID: "p1", Title: "Prev One"}}},
		{ID: "restricted", Title: "Restricted", Collapsed: true, RejectIncoming: true, Items: []reorderlist.Item{{ID: "r1", Title: "Hidden R1"}, {ID: "r2", Title: "Hidden R2"}}},
		{ID: "open", Title: "Open", Items: []reorderlist.Item{{ID: "o1", Title: "Open One"}}},
	}
	var moves []reorderlist.GroupMove
	tt := ui.NewTester(func(c *ui.Context) {
		c.Key("upward-hdr")
		reorderlist.Groups(c, &state, groups, reorderlist.GroupOptions{
			List: reorderlist.Options{Compact: true},
			OnMove: func(m reorderlist.GroupMove) {
				moves = append(moves, m)
				groups = reorderlist.ApplyGroupMove(groups, m)
			},
		})
	}, 420, 460)
	tt.SetLocale("en")
	tt.Frame()

	gx, gy, _ := gripCenter(t, tt, "Open One", 2, 2)
	restrHdr, ok := tt.AccessByRole(ui.RoleHeading, "Restricted · 2")
	if !ok {
		t.Fatal("missing Restricted header")
	}
	tt.Press(gx, gy)
	tt.Move(gx, restrHdr.Bounds.Y+restrHdr.Bounds.H/2)
	if !state.Dragging() || !state.TargetDisallowed() {
		t.Fatalf("dragging upward onto collapsed RejectIncoming header should flag disallowed: dragging=%v disallowed=%v target=%d", state.Dragging(), state.TargetDisallowed(), state.TargetIndex())
	}
	tt.Release(gx, restrHdr.Bounds.Y+restrHdr.Bounds.H/2)
	tt.Advance(500 * time.Millisecond)
	if len(moves) != 0 || len(groups[0].Items) != 1 {
		t.Fatalf("upward drop onto collapsed RejectIncoming header leaked into Previous: moves=%+v prev=%+v", moves, groups[0].Items)
	}

	// Dragging UP onto collapsed ACCEPTING FIRST group header drops into Group 0!
	var firstState reorderlist.State
	firstGroups := []reorderlist.Group{
		{ID: "first", Title: "First", Collapsed: true, Items: []reorderlist.Item{{ID: "f1", Title: "First Hidden"}, {ID: "f2", Title: "Second Hidden"}}},
		{ID: "open", Title: "Open", Items: []reorderlist.Item{{ID: "o1", Title: "Open Item"}}},
	}
	var firstMoves []reorderlist.GroupMove
	ttFirst := ui.NewTester(func(c *ui.Context) {
		c.Key("first-collapsed")
		reorderlist.Groups(c, &firstState, firstGroups, reorderlist.GroupOptions{
			List: reorderlist.Options{Compact: true},
			OnMove: func(m reorderlist.GroupMove) {
				firstMoves = append(firstMoves, m)
				firstGroups = reorderlist.ApplyGroupMove(firstGroups, m)
			},
		})
	}, 420, 360)
	ttFirst.SetLocale("en")
	ttFirst.Frame()

	fx, fy, _ := gripCenter(t, ttFirst, "Open Item", 1, 1)
	firstHdr, ok := ttFirst.AccessByRole(ui.RoleHeading, "First · 2")
	if !ok {
		t.Fatal("missing First header")
	}
	// First test that mutating hidden items inside collapsed First mid-drag cancels the gesture!
	ttFirst.Press(fx, fy)
	ttFirst.Move(fx, firstHdr.Bounds.Y+firstHdr.Bounds.H/2)
	if !firstState.Dragging() || firstState.TargetDisallowed() {
		t.Fatalf("upward drag onto accepting collapsed first header failed: dragging=%v disallowed=%v", firstState.Dragging(), firstState.TargetDisallowed())
	}
	firstGroups[0].Items[0], firstGroups[0].Items[1] = firstGroups[0].Items[1], firstGroups[0].Items[0]
	ttFirst.Frame()
	if firstState.Dragging() {
		t.Fatal("mutating hidden items inside collapsed group did not cancel active gesture")
	}
	ttFirst.Release(fx, firstHdr.Bounds.Y+firstHdr.Bounds.H/2)
	ttFirst.Advance(500 * time.Millisecond)
	if len(firstMoves) != 0 {
		t.Fatalf("stale gesture after collapsed-group mutation emitted move: %+v", firstMoves)
	}

	// Now perform clean upward drop onto accepting collapsed first header -> commits into "first"!
	fx, fy, _ = gripCenter(t, ttFirst, "Open Item", 1, 1)
	ttFirst.Press(fx, fy)
	ttFirst.Move(fx, firstHdr.Bounds.Y+firstHdr.Bounds.H/2)
	ttFirst.Release(fx, firstHdr.Bounds.Y+firstHdr.Bounds.H/2)
	ttFirst.Advance(500 * time.Millisecond)
	if len(firstMoves) != 1 || firstMoves[0].ToGroup != "first" || len(firstGroups[0].Items) != 3 {
		t.Fatalf("upward drop onto accepting collapsed first header failed: moves=%+v len=%d", firstMoves, len(firstGroups[0].Items))
	}
}

func TestHandleRowHorizontalSwipeOutsideReleaseAndReadOnlyFLIP(t *testing.T) {
	// Horizontal swipe (20 DIP) and releasing outside row body must NOT fire OnSelect.
	var state reorderlist.State
	entries := []modelEntry{
		{id: "a", title: "Alpha"},
		{id: "b", title: "Beta"},
	}
	selects := 0
	tt := ui.NewTester(func(c *ui.Context) {
		items := make([]reorderlist.Item, len(entries))
		for i, e := range entries {
			items[i] = reorderlist.Item{ID: e.id, Title: e.title}
		}
		c.Key("swipe-select")
		reorderlist.List(c, &state, items, reorderlist.Options{
			Surface:    reorderlist.SurfaceInset,
			DragHandle: reorderlist.HandleRow,
			OnSelect:   func(string) { selects++ },
			OnReorder:  func(m reorderlist.Move) { entries = reorderlist.MoveSlice(entries, m.From, m.To) },
		})
	}, 420, 260)
	tt.SetLocale("en")
	tt.Frame()

	tA, ok := tt.Find("Alpha")
	if !ok {
		t.Fatal("missing Alpha")
	}
	// Horizontal 20 DIP swipe within row -> must NOT select!
	tt.Press(tA.X+10, tA.Y+tA.H/2)
	tt.Move(tA.X+30, tA.Y+tA.H/2)
	tt.Release(tA.X+30, tA.Y+tA.H/2)
	tt.Frame()
	if selects != 0 {
		t.Fatalf("horizontal 20 DIP swipe falsely fired OnSelect: %d", selects)
	}
	// Press on row, move outside window/row, release -> must NOT select!
	tt.Press(tA.X+10, tA.Y+tA.H/2)
	tt.Move(-20, tA.Y+tA.H/2)
	tt.Release(-20, tA.Y+tA.H/2)
	tt.Frame()
	if selects != 0 {
		t.Fatalf("releasing outside row falsely fired OnSelect: %d", selects)
	}

	// Read-only list (OnReorder == nil) still animates host-driven FLIP and consecutive reversals smoothly!
	var roState reorderlist.State
	roEntries := []modelEntry{
		{id: "a", title: "Alpha"},
		{id: "b", title: "Beta"},
		{id: "c", title: "Gamma"},
	}
	ttRO := ui.NewTester(func(c *ui.Context) {
		items := make([]reorderlist.Item, len(roEntries))
		for i, e := range roEntries {
			items[i] = reorderlist.Item{ID: e.id, Title: e.title}
		}
		c.Key("ro-flip")
		reorderlist.List(c, &roState, items, reorderlist.Options{
			Surface: reorderlist.SurfaceFlush,
		})
	}, 420, 300)
	ttRO.SetLocale("en")
	ttRO.Frame()

	_, _, beforeA := gripCenter(t, ttRO, "Alpha", 1, 3)
	slices.Reverse(roEntries)
	ttRO.Frame()
	_, _, immA := gripCenter(t, ttRO, "Alpha", 3, 3)
	if immA.Y-beforeA.Y > 10 {
		t.Fatalf("read-only list skipped FLIP and snapped immediately: before=%v immediate=%v", beforeA.Y, immA.Y)
	}
	// Mid-flight reverse back while Alpha is still gliding down: must stay on-screen and settle cleanly!
	ttRO.Advance(80 * time.Millisecond)
	_, _, midA := gripCenter(t, ttRO, "Alpha", 3, 3)
	slices.Reverse(roEntries)
	ttRO.Frame()
	_, _, revImmA := gripCenter(t, ttRO, "Alpha", 1, 3)
	if diff := revImmA.Y - midA.Y; diff < -12 || diff > 12 {
		t.Fatalf("consecutive mid-flight host reorder jumped discontinuously: mid=%v immediate=%v", midA.Y, revImmA.Y)
	}
	ttRO.Advance(700 * time.Millisecond)
	if ttRO.FramePending() {
		t.Fatal("read-only consecutive FLIP left pending frames")
	}
}

func TestFlatSurfaceLiftPreservesRowContentWidth(t *testing.T) {
	// Lifting a row on SurfaceInset / SurfaceFlush must paint an overlay stroke
	//       rather than adding a layout Border(1), preserving exact inner content width.
	for _, surf := range []reorderlist.Surface{reorderlist.SurfaceInset, reorderlist.SurfaceFlush} {
		var state reorderlist.State
		items := []reorderlist.Item{
			{ID: "a", Title: "Wrapped row title that measures inner layout width"},
			{ID: "b", Title: "Second row"},
		}
		tt := ui.NewTester(func(c *ui.Context) {
			c.Key("flat-width")
			reorderlist.List(c, &state, items, reorderlist.Options{
				Surface:   surf,
				Wrap:      true,
				OnReorder: func(reorderlist.Move) {},
			})
		}, 360, 260)
		tt.SetLocale("en")
		tt.Frame()

		titleRest, ok := tt.Find(items[0].Title)
		if !ok {
			t.Fatal("missing title at rest")
		}
		gx, gy, _ := gripCenter(t, tt, items[0].Title, 1, 2)
		tt.Press(gx, gy)
		tt.Move(gx, gy+24)
		tt.Frame()
		titleLifted, ok := tt.Find(items[0].Title)
		if !ok {
			t.Fatal("missing title while lifted")
		}
		if diff := titleLifted.W - titleRest.W; diff < -0.5 || diff > 0.5 {
			t.Fatalf("surface %d changed inner title width on lift: rest=%v lifted=%v", surf, titleRest.W, titleLifted.W)
		}
		tt.Release(gx, gy+24)
		tt.Advance(500 * time.Millisecond)
	}
}

func TestFlatSurfaceDragKeepsSelectionMark(t *testing.T) {
	for _, surface := range []reorderlist.Surface{reorderlist.SurfaceInset, reorderlist.SurfaceFlush} {
		for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
			t.Run(fmt.Sprintf("surface=%d/direction=%d", surface, direction), func(t *testing.T) {
				a := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
				mark := theme.TokensForAppearance(a).Selection.Mark
				ink := color.RGBA{R: mark.R, G: mark.G, B: mark.B, A: mark.A}
				var state reorderlist.State
				selected := "a"
				items := []reorderlist.Item{{ID: "a", Title: "Alpha"}, {ID: "b", Title: "Beta"}}
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(a.Theme)
					ui.Column(c).Padding(16).Children(func() {
						reorderlist.List(c, &state, items, reorderlist.Options{
							Surface: surface, SelectedID: selected, ReduceMotion: true,
							OnReorder: func(reorderlist.Move) {},
						})
					})
				}, 420, 260)
				tt.SetDirection(direction)
				x, y, _ := gripCenter(t, tt, "Alpha", 1, 2)
				tt.Press(x, y)
				tt.Move(x, y+18)
				if !state.Dragging() || state.ActiveID() != "a" {
					t.Fatal("Alpha did not lift")
				}
				row, ok := tt.AccessByRole(ui.RoleListItem, "")
				if !ok || !row.Selected {
					t.Fatalf("could not read the selected lifted row: %+v", row)
				}
				r := row.Bounds
				markX := int(r.X) + 2
				if direction == ui.RightToLeft {
					markX = int(r.X+r.W) - 3
				}
				markY := int(r.Y + r.H/2)
				img := tt.Image()
				if got := img.RGBAAt(int(r.X+r.W/2), int(r.Y)); got != ink {
					t.Errorf("lifted row outline = %v, want %v", got, ink)
				}
				if got := img.RGBAAt(markX, markY); got != ink {
					t.Errorf("lifted row selection mark = %v, want %v", got, ink)
				}
				selected = ""
				tt.Frame()
				if got := tt.Image().RGBAAt(markX, markY); got == ink {
					t.Fatal("unselected lifted row still paints the mark")
				}
				tt.Release(x, y+18)
			})
		}
	}
}

func TestGroupDisclosureGlyphFollowsReadingDirection(t *testing.T) {
	var state reorderlist.State
	group := reorderlist.Group{ID: "work", Title: "Work", Collapsed: true}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		reorderlist.Groups(c, &state, []reorderlist.Group{group}, reorderlist.GroupOptions{
			List: reorderlist.Options{ReduceMotion: true}, OnToggleCollapse: func(string, bool) {},
		})
	}, 460, 160)
	tt.SetLocale("en")
	glyph := func(label string) [12][12]int {
		t.Helper()
		btn, ok := tt.AccessByRole(ui.RoleButton, label)
		if !ok {
			t.Fatalf("missing %q", label)
		}
		img := tt.Image()
		x0, y0 := int(btn.Bounds.X+(btn.Bounds.W-12)/2), int(btn.Bounds.Y+(btn.Bounds.H-12)/2)
		background := int(img.RGBAAt(x0, y0).R)
		var ink [12][12]int
		for y := range ink {
			for x := range ink[y] {
				ink[y][x] = max(0, background-int(img.RGBAAt(x0+x, y0+y).R))
			}
		}
		return ink
	}
	for _, collapsed := range []bool{true, false} {
		group.Collapsed = collapsed
		label := "Collapse group Work"
		if collapsed {
			label = "Expand group Work"
		}
		tt.SetDirection(ui.LeftToRight)
		tt.Frame()
		ltr := glyph(label)
		tt.SetDirection(ui.RightToLeft)
		rtl := glyph(label)
		var difference, mirroredDifference, total int
		for y := range ltr {
			for x, ink := range ltr[y] {
				total += ink
				d := ink - rtl[y][x]
				difference += max(d, -d)
				d = ink - rtl[y][len(ltr[y])-1-x]
				mirroredDifference += max(d, -d)
			}
		}
		if total < 100 || collapsed && !(mirroredDifference < difference/2) || !collapsed && difference > total/4 {
			t.Fatalf("collapsed=%t: glyph ink=%d, same direction delta=%d, reflected delta=%d", collapsed, total, difference, mirroredDifference)
		}
	}
}

func TestInactiveListSkipsHostMovePolicy(t *testing.T) {
	items := make([]reorderlist.Item, 32)
	for i := range items {
		items[i] = reorderlist.Item{ID: fmt.Sprint(i), Title: fmt.Sprint(i)}
	}
	for _, grouped := range []bool{false, true} {
		t.Run(fmt.Sprintf("grouped=%t", grouped), func(t *testing.T) {
			var state reorderlist.State
			mode, calls := "enabled", 0
			tt := ui.NewTester(func(c *ui.Context) {
				calls = 0
				ui.Column(c).Disabled(mode == "ancestor").Children(func() {
					o := reorderlist.Options{Disabled: mode == "disabled", ReduceMotion: true}
					if grouped {
						options := reorderlist.GroupOptions{List: o, CanMove: func(reorderlist.GroupMove) bool { calls++; return false }}
						if mode != "readonly" {
							options.OnMove = func(reorderlist.GroupMove) {}
						}
						reorderlist.Groups(c, &state, []reorderlist.Group{{ID: "queue", Items: items}}, options)
					} else {
						o.CanMove = func(reorderlist.Move) bool { calls++; return false }
						if mode != "readonly" {
							o.OnReorder = func(reorderlist.Move) {}
						}
						reorderlist.List(c, &state, items, o)
					}
				})
			}, 360, 600)
			for _, mode = range []string{"readonly", "disabled", "ancestor", "hidden", "enabled"} {
				tt.SetWindowHidden(mode == "hidden")
				tt.Frame()
				if mode == "enabled" {
					if calls != len(items)*(len(items)-1) {
						t.Errorf("enabled policy calls = %d", calls)
					}
				} else if calls != 0 {
					t.Errorf("%s policy calls = %d, want 0", mode, calls)
				}
			}
		})
	}
}
