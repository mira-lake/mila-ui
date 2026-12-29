package todo_test

import (
	"bytes"
	"fmt"
	"image"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/todo"
)

func TestSegmentRailUsesEachItemStateAndOrder(t *testing.T) {
	items := []todo.Item{
		{ID: "first", Title: "First"},
		{ID: "second", Title: "Second", Status: todo.Completed},
		{ID: "third", Title: "Third"},
	}
	rev := ui.NewSignal(0)
	bump := func() { rev.Set(rev.Peek() + 1) }
	var rail ui.Element
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(360), s.Padding(20)).Children(func() {
			rail = todo.Rail(func() []todo.Item { rev.Get(); return items })
		})
	}, testkit.WithSize(400, 80), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.Frame()
	railBounds := rail.Bounds()
	// Locate the decorative rail by its pixel pattern: three equal slots and
	// two clear gaps, with the supplied middle item complete.
	read := func(img *image.RGBA, x, y float32) uint8 { return img.RGBAAt(int(x), int(y)).R }
	y := railBounds.Y + 1
	left := read(h.Image(), railBounds.X+railBounds.W/6, y)
	middle := read(h.Image(), railBounds.X+railBounds.W/2, y)
	right := read(h.Image(), railBounds.X+railBounds.W*5/6, y)
	gap := read(h.Image(), railBounds.X+railBounds.W/3, y)
	if middle <= left+60 || middle <= right+60 || left <= gap+5 {
		t.Fatal("no per-item segmented rail: the middle completion was not shown independently")
	}
	items[0], items[1] = items[1], items[0]
	bump()
	h.Frame()
	if read(h.Image(), railBounds.X+railBounds.W/6, y) <= read(h.Image(), railBounds.X+railBounds.W/2, y)+60 {
		t.Fatal("segments followed old visual indices after host reordering")
	}
}

func TestPopoverExternalReadOnlyUpdatesAndDismissal(t *testing.T) {
	var popup todo.State
	items := []todo.Item{
		{ID: "read", Title: "Read", Status: todo.Completed},
		{ID: "edit", Title: "Edit", ActiveTitle: "Editing", Detail: "Keep the selection", Status: todo.InProgress},
		{ID: "verify", Title: "Verify"},
	}
	rev := ui.NewSignal(0)
	bump := func() { rev.Set(rev.Peek() + 1) }

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Justify(s.End)).Children(func() {
			todo.Popover(&popup, func() []todo.Item { rev.Get(); return items }, todo.Options{})
			ui.Button("Outside")
		})
	}, testkit.WithSize(500, 500), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	if _, found := h.AccessByRole(ui.RoleListItem, "Editing, In progress"); found {
		t.Fatal("closed external popup mounted task rows")
	}
	if err := h.Click("Todos"); err != nil {
		t.Fatal(err)
	}
	if !popup.IsOpen() || !h.HasText("1 / 3") {
		t.Fatal("trigger did not open a popup with an explicit completion count")
	}
	item := h.MustAccessByRole(ui.RoleListItem, "Editing, In progress")
	if item.Description != "Keep the selection" {
		t.Fatalf("active title or detail semantics missing: %+v", item)
	}
	slices.Reverse(items)
	items[1].Status = todo.Completed
	bump()
	h.Frame()
	if !popup.IsOpen() || !h.HasText("2 / 3") {
		t.Fatal("host update/reorder closed the popup or lost the updated count")
	}
	h.MustAccessByRole(ui.RoleListItem, "Edit, Completed")

	h.Key(0, ui.KeyEscape)
	if popup.IsOpen() || !h.Focused("Todos") {
		t.Fatal("Escape did not dismiss and return focus to the trigger")
	}
	if items[0].Status != todo.Pending {
		t.Fatal("presentation changed a task fact")
	}
	if err := h.Click("Todos"); err != nil {
		t.Fatal(err)
	}
	if err := h.Click("Close todos"); err != nil {
		t.Fatal(err)
	}
	if popup.IsOpen() || !h.Focused("Todos") {
		t.Fatal("explicit close did not return focus")
	}
	if err := h.Click("Todos"); err != nil {
		t.Fatal(err)
	}
	if err := h.Click("Outside"); err != nil {
		t.Fatal(err)
	}
	if popup.IsOpen() || !h.Focused("Outside") {
		t.Fatal("outside dismissal stole the outside button's focus")
	}
}

func TestPopoverEmptyLoadingUnknownAndCompleted(t *testing.T) {
	state := todo.State{Open: ui.NewSignal(true)}
	items := ui.NewSignalFunc([]todo.Item(nil), nil)
	loading := ui.NewSignal(true)
	h := testkit.New(t, func() {
		todo.Popover(&state, items, todo.Options{
			Loading: loading.Get,
		})
	}, testkit.WithSize(420, 500), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	if !h.HasText("Updating plan…") || h.HasText("0 / 0") || h.HasText("All done") {
		t.Fatal("empty loading plan claimed completion or rendered a zero denominator")
	}
	items.Set([]todo.Item{
		{ID: "done", Title: "Done", Status: todo.Completed},
		{ID: "unknown", Title: "Unknown", Status: 255},
	})
	h.Frame()
	if !h.HasText("1 / 2") || !h.HasText("Updating plan…") {
		t.Fatal("loading update hid the last supplied plan")
	}
	h.MustAccessByRole(ui.RoleListItem, "Unknown, Unknown status")

	loading.Set(false)
	items.Set(items.Peek()[:1])
	h.Frame()
	h.MustAccessByRole(ui.RolePopup, "All done")

	items.Set(nil)
	h.Frame()
	if !h.HasText("No execution steps yet") || h.HasText("All done") {
		t.Fatal("cleared plan retained stale rows/completion")
	}
}

func TestPopoverBoundsAndLongListScrolling(t *testing.T) {
	for _, size := range [][2]float32{{280, 360}, {420, 700}} {
		for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
			t.Run(fmt.Sprintf("%vx%v/%s", size[0], size[1], mode), func(t *testing.T) {
				state := todo.State{Open: ui.NewSignal(true)}
				var items []todo.Item
				for i := range 30 {
					items = append(items, todo.Item{ID: fmt.Sprint(i), Title: fmt.Sprintf("Task %d: %s", i, strings.Repeat("long wrapped title ", 3)), Detail: "Keep every task readable"})
				}
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Justify(s.End)).Children(func() {
						todo.Popover(&state, items, todo.Options{})
					})
				}, testkit.WithSize(size[0], size[1]), testkit.WithMode(mode), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				panel := h.MustAccessByRole(ui.RolePopup, "Todos")
				if panel.Bounds.X < 0 || panel.Bounds.Y < 0 || panel.Bounds.X+panel.Bounds.W > size[0] || panel.Bounds.Y+panel.Bounds.H > size[1] {
					t.Fatalf("popup exceeds viewport: %+v", panel.Bounds)
				}
				lastName := items[29].Title + ", Pending"
				last := h.MustAccessByRole(ui.RoleListItem, lastName)
				if !last.Offscreen {
					t.Fatalf("long list did not use a bounded viewport: %+v", last)
				}
				h.Wheel(ui.Point{X: panel.Bounds.X + panel.Bounds.W/2, Y: panel.Bounds.Y + panel.Bounds.H - 30}, 0, 20000, false, 0)
				h.Advance(time.Second)
				last = h.MustAccessByRole(ui.RoleListItem, lastName)
				if last.Offscreen {
					t.Fatalf("last item cannot be reached by internal scrolling: panel=%+v last=%+v", panel.Bounds, last.Bounds)
				}
			})
		}
	}
}

func TestPopoverDisabledUnmountAndSeparateOwners(t *testing.T) {
	var first, second todo.State
	show := ui.NewSignal(true)
	disabled := ui.NewSignal(false)
	hidden := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Show(show, func() {
				ui.Column().Disabled(disabled).Hidden(hidden).Children(func() {
					todo.Popover(&first, []todo.Item(nil), todo.Options{Title: prop.Str("First")})
				})
			})
			todo.Popover(&second, []todo.Item(nil), todo.Options{Title: prop.Str("Second")})
		})
	}, testkit.WithSize(500, 600))
	if err := h.Click("First"); err != nil {
		t.Fatal(err)
	}
	if !first.IsOpen() || second.IsOpen() {
		t.Fatal("popup state leaked between plans")
	}
	disabled.Set(true)
	h.Frame()
	h.Frame()
	if first.IsOpen() {
		t.Fatal("ancestor-disabled trigger left its popup interactive")
	}
	disabled.Set(false)
	h.Frame()
	if err := h.Click("First"); err != nil {
		t.Fatal(err)
	}
	hidden.Set(true)
	h.Frame()
	h.Frame()
	hidden.Set(false)
	h.Frame()
	if first.IsOpen() {
		t.Fatal("returning to a retained route reopened the plan")
	}
	if err := h.Click("First"); err != nil {
		t.Fatal(err)
	}
	show.Set(false)
	h.Frame()
	if first.IsOpen() {
		t.Fatal("unmounted owner retained an open popup")
	}
}

func TestPopoverClosedAndSettledMotionIdle(t *testing.T) {
	state := todo.State{Open: ui.NewSignal(true)}
	items := []todo.Item{{ID: "task", Title: "Task", Status: todo.Completed}}
	rev := ui.NewSignal(0)
	bump := func() { rev.Set(rev.Peek() + 1) }

	h := testkit.New(t, func() {
		todo.Popover(&state, func() []todo.Item { rev.Get(); return items }, todo.Options{})
	}, testkit.WithSize(420, 500))
	h.Advance(time.Second)
	if testkit.MotionPending(h) {
		t.Fatal("settled completed list continuously schedules frames")
	}
	items[0].Status = todo.InProgress
	bump()
	h.Frame()
	state.SetOpen(false)
	h.Frame()
	h.Advance(300 * time.Millisecond)
	if _, ok := h.AccessByRole(ui.RoleListItem, ""); ok {
		t.Fatal("closed popup still mounted todo.List item rows")
	}
	h.AssertBudget("closed breathing ring", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
		h.Advance(time.Second)
	})
	items[0].Status = todo.Completed
	bump()
	h.Frame()
	h.Advance(time.Second)
	if testkit.MotionPending(h) {
		t.Fatal("completed closed trigger did not settle to idle")
	}

	// Offscreen trigger with closed popup must stop all frame scheduling.
	offState := todo.State{Open: ui.NewSignal(true)}
	offItems := []todo.Item{{ID: "run", Title: "Run", Status: todo.InProgress}}
	offH := testkit.New(t, func() {
		ui.ScrollView().Style(s.Size(200, 60)).Children(func() {
			ui.Box().Style(s.Height(200), s.NoShrink(true))
			todo.Popover(&offState, offItems, todo.Options{})
		})
	}, testkit.WithSize(200, 60))
	offState.SetOpen(false)
	offH.Frame()
	offH.Advance(time.Second)
	if testkit.MotionPending(offH) {
		t.Fatal("closed popup with offscreen trigger leaked hidden spinner frames while task stayed in progress")
	}
}

func TestRailBreathingWindowActiveAndTroughCompletion(t *testing.T) {
	items := []todo.Item{{ID: "a", Title: "Active", Status: todo.InProgress}}
	rev := ui.NewSignal(0)
	bump := func() { rev.Set(rev.Peek() + 1) }
	var rail ui.Element
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(200), s.Padding(16)).Children(func() {
			rail = todo.Rail(func() []todo.Item { rev.Get(); return items })
		})
	}, testkit.WithSize(240, 80), testkit.WithMode(theme.AppearanceDark))
	if !testkit.MotionPending(h) {
		t.Fatal("in-progress todo.Rail did not start breathing")
	}
	railBounds := rail.Bounds()
	rx, ry := int(railBounds.X+railBounds.W/2), int(railBounds.Y+1)

	h.SetWindowActive(false)
	h.Frame()
	if testkit.MotionPending(h) {
		t.Fatal("inactive window todo.Rail kept scheduling frames")
	}
	inactiveSnap := bytes.Clone(h.Image().Pix)
	h.Advance(500 * time.Millisecond)
	if !bytes.Equal(inactiveSnap, h.Image().Pix) || testkit.MotionPending(h) {
		t.Fatal("inactive window todo.Rail mutated pixels or scheduled frames")
	}
	h.SetWindowActive(true)
	h.Frame()
	if !testkit.MotionPending(h) {
		t.Fatal("active window did not resume todo.Rail breathing")
	}

	darkTok := h.Tokens().Peek()
	for step := 0; step < 35; step++ {
		if h.Image().RGBAAt(rx, ry).R <= darkTok.Progress.ActiveDim.R+6 {
			break
		}
		h.Advance(50 * time.Millisecond)
	}
	beforeCompleteR := h.Image().RGBAAt(rx, ry).R
	items[0].Status = todo.Completed
	bump()
	h.Frame()
	for step := 0; step < 8; step++ {
		gotR := h.Image().RGBAAt(rx, ry).R
		if gotR > beforeCompleteR+2 {
			t.Fatalf("todo.Rail completing at trough flashed bright at step %d: R=%d > before=%d (Complete=%d, Active=%d)",
				step, gotR, beforeCompleteR, darkTok.Progress.Complete.R, darkTok.Progress.Active.R)
		}
		h.Advance(40 * time.Millisecond)
	}
}

func TestRailAndListInlineComposition(t *testing.T) {
	items := []todo.Item{
		{ID: "a", Title: "First", Status: todo.Completed},
		{ID: "b", Title: "Second", ActiveTitle: "Running second", Detail: "Verify detail", Status: todo.InProgress},
		{ID: "c", Title: "Third", Status: todo.Pending},
	}
	rev := ui.NewSignal(0)
	bump := func() { rev.Set(rev.Peek() + 1) }
	loading := ui.NewSignal(false)
	var rail ui.Element
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(360), s.Padding(16), s.Gap(12)).Children(func() {
			rail = todo.Rail(func() []todo.Item { rev.Get(); return items })
			todo.List(func() []todo.Item { rev.Get(); return items }, todo.Options{
				Title:   prop.Str("Plan"),
				Loading: loading.Get,
			})
		})
	}, testkit.WithSize(400, 420), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	railBounds := rail.Bounds()
	if railBounds.W <= 0 || railBounds.H != 2 {
		t.Fatalf("inline todo.Rail did not size to host: %+v", railBounds)
	}
	h.MustAccessByRole(ui.RoleList, "Plan")
	active := h.MustAccessByRole(ui.RoleListItem, "Running second, In progress")
	if active.Description != "Verify detail" {
		t.Fatalf("inline todo.List missed active title or detail: %+v", active)
	}
	read := func(img *image.RGBA, x, y float32) uint8 { return img.RGBAAt(int(x), int(y)).R }
	y := railBounds.Y + 1
	if read(h.Image(), railBounds.X+railBounds.W/6, y) <= read(h.Image(), railBounds.X+railBounds.W*5/6, y)+60 {
		t.Fatal("inline todo.Rail did not highlight completed item before pending item")
	}
	slices.Reverse(items)
	loading.Set(true)
	bump()
	h.Frame()
	if !h.HasText("Updating plan…") {
		t.Fatal("inline todo.List did not show loading announcement")
	}
	if read(h.Image(), railBounds.X+railBounds.W*5/6, y) <= read(h.Image(), railBounds.X+railBounds.W/6, y)+60 {
		t.Fatal("inline todo.Rail did not follow reordered items")
	}
	loading.Set(false)
	items = nil
	bump()
	h.Frame()
	if !h.HasText("No execution steps yet") {
		t.Fatal("empty inline todo.List did not show empty message")
	}
	h.Advance(time.Second)
	if testkit.MotionPending(h) {
		t.Fatal("empty inline todo.List did not settle")
	}
}

func TestPopoverProgressRingTriggerAndHeader(t *testing.T) {
	var state todo.State
	items := ui.NewSignalFunc([]todo.Item(nil), nil)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Justify(s.End)).Children(func() {
			todo.Popover(&state, items, todo.Options{})
		})
	}, testkit.WithSize(440, 500), testkit.WithMode(theme.AppearanceDark))
	h.SetLocale("en")
	if testkit.MotionPending(h) {
		t.Fatal("empty todo.Popover started an unrequested animation")
	}
	emptyImg := bytes.Clone(h.Image().Pix)

	list := []todo.Item{
		{ID: "a", Title: "First", Status: todo.Completed},
		{ID: "b", Title: "Second", Status: todo.InProgress},
		{ID: "c", Title: "Third", Status: todo.Pending},
		{ID: "d", Title: "Fourth", Status: todo.Pending},
		{ID: "e", Title: "Fifth", Status: todo.Pending},
	}
	items.Set(list)
	h.Frame()
	h.Advance(time.Second)
	if !testkit.MotionPending(h) {
		t.Fatal("in-progress todo.Popover trigger ring did not breathe")
	}
	if !h.HasText("1 / 5") || bytes.Equal(emptyImg, h.Image().Pix) {
		t.Fatal("trigger did not switch from empty icon to segmented ProgressRing and ratio")
	}

	oneDoneTrigger := bytes.Clone(h.Image().Pix)
	list2 := slices.Clone(list)
	list2[1].Status = todo.Completed
	list2[2].Status = todo.InProgress
	items.Set(list2)
	h.Frame()
	h.Advance(time.Second)
	if !testkit.MotionPending(h) {
		t.Fatal("updated in-progress trigger ring did not breathe")
	}
	if !h.HasText("2 / 5") || bytes.Equal(oneDoneTrigger, h.Image().Pix) {
		t.Fatal("trigger ring did not reflect progress update")
	}

	if err := h.Click("Todos"); err != nil {
		t.Fatal(err)
	}
	h.Advance(250 * time.Millisecond)
	h.MustAccessByRole(ui.RolePopup, "Todos")
	if !h.HasText("2") {
		t.Fatal("open popup header did not render ProgressRing center count")
	}
	openTwoDone := bytes.Clone(h.Image().Pix)
	list3 := slices.Clone(list2)
	list3[2].Status = todo.Completed
	items.Set(list3)
	h.Frame()
	h.Advance(time.Second)
	if testkit.MotionPending(h) {
		t.Fatal("live popup update without running items did not settle")
	}
	if !h.HasText("3 / 5") || bytes.Equal(openTwoDone, h.Image().Pix) {
		t.Fatal("open popup header ring did not reflect progress update")
	}
}

func TestUnmountClosesOwnerOnKeyedReplacement(t *testing.T) {
	first := todo.State{Open: ui.NewSignal(true)}
	next := todo.State{Open: ui.NewSignal(true)}
	owner := ui.NewSignal(&first)
	mounted := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Show(mounted, func() {
			ui.DynamicOn(owner.Get, func(st *todo.State) {
				todo.Popover(st, []todo.Item(nil), todo.Options{})
			})
		})
	}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
	owner.Set(&next)
	h.Frame()
	if !next.IsOpen() {
		t.Fatal("replacement did not mount open")
	}
	if first.IsOpen() {
		t.Error("the replaced owner stayed open")
	}
	mounted.Set(false)
	h.Frame()
	if next.IsOpen() {
		t.Fatal("the replacement owner stayed open after unmount")
	}
}

func TestRailPaintEligibility(t *testing.T) {
	for _, mode := range []string{"chained", "ancestor", "touching", "inactive"} {
		t.Run(mode, func(t *testing.T) {
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(200, 32), s.Overflow(s.Clip)).Disabled(mode == "ancestor").Children(func() {
					if mode == "touching" {
						ui.Box().Style(s.Height(32), s.NoShrink(true))
					}
					el := todo.Rail([]todo.Item{{ID: "a", Status: todo.InProgress}})
					if mode == "chained" {
						el.Disabled(true)
					}
				})
			}, testkit.WithSize(200, 64))
			if mode == "inactive" {
				h.SetWindowActive(false)
			}
			h.Frame()
			if testkit.MotionPending(h) {
				t.Fatalf("%s: rail scheduled a breathing frame (frame=%v anim=%v timers=%d)", mode, h.FrameRequested(), h.Animating(), h.Timers())
			}
		})
	}
}

func TestPopoverOpensBelowWhenMidViewportAvoidingTopHeading(t *testing.T) {
	state := todo.State{Open: ui.NewSignal(true)}
	var items []todo.Item
	for i := range 20 {
		items = append(items, todo.Item{ID: fmt.Sprint(i), Title: fmt.Sprintf("Step %d", i+1), Detail: "Supporting detail"})
	}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			ui.Box().Style(s.Height(420), s.NoShrink(true))
			todo.Popover(&state, items, todo.Options{})
		})
	}, testkit.WithSize(900, 900), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	trigger := h.MustAccessByRole(ui.RoleButton, "Todos")
	panel := h.MustAccessByRole(ui.RolePopup, "Todos")
	if panel.Bounds.Y < trigger.Bounds.Y {
		t.Fatalf("mid-viewport todo.Popover flipped upward over top content: trigger=%+v panel=%+v", trigger.Bounds, panel.Bounds)
	}
	if panel.Bounds.H > 345 {
		t.Fatalf("todo.Popover exceeded constrained height cap: panel=%+v", panel.Bounds)
	}
}

func TestLabelTipYieldsToPopup(t *testing.T) {
	state := todo.State{Open: ui.NewSignal(false)}
	h := testkit.New(t, func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			todo.Popover(&state, []todo.Item{{ID: "a", Title: "Task"}}, todo.Options{Title: prop.Str("Plan")})
		})
	}, testkit.WithSize(480, 400), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	b := h.MustAccessByRole(ui.RoleButton, "Plan").Bounds
	h.MoveTo(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	h.Advance(time.Second)
	h.MustAccessByRole(ui.RoleTooltip, "Plan · 0 of 1 completed")
	state.SetOpen(true)
	h.Advance(time.Second)
	h.MustAccessByRole(ui.RolePopup, "Plan")
	if _, ok := h.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatal("popup and tooltip stayed open together")
	}
}

func TestTodoDisabledContract(t *testing.T) {
	items := ui.NewSignalFunc([]todo.Item{
		{ID: "a", Title: "First", Status: todo.Pending},
	}, nil)
	var st *todo.State
	fires := 0
	testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
		Build: func() ui.Element {
			st = todo.NewState()
			return todo.Popover(st, items, todo.Options{
				Title: prop.Str("Plan"),
			})
		},
		ChurnInternal: func(h *testkit.Harness) {
			items.Set([]todo.Item{
				{ID: "a", Title: "First", Status: todo.Completed},
			})
		},
		Trigger: func(h *testkit.Harness) {
			wasOpen := st.IsOpen()
			_ = h.Click("Plan")
			if st.IsOpen() != wasOpen {
				fires++
			}
		},
		Fires: func() int { return fires },
	})
}

func TestPopoverLongHeadingKeepsControlsVisible(t *testing.T) {
	state := todo.NewState()
	state.SetOpen(true)
	title := ui.NewSignal("Plan")
	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12)).Children(func() {
			todo.Popover(state, []todo.Item{{ID: "one", Title: "First"}}, todo.Options{Title: title.Get})
		})
	}, testkit.WithSize(280, 240), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	for _, heading := range []string{"Plan", strings.Repeat("Plan ", 100) + "end", "Short"} {
		title.Set(heading)
		h.Frame()
		h.Frame()
		panel := h.MustAccessByRole(ui.RolePopup, heading)
		first := h.MustAccessByRole(ui.RoleListItem, "First, Pending")
		closeBtn := h.MustAccessByRole(ui.RoleButton, "Close todos")
		if first.Offscreen || closeBtn.Offscreen || first.Bounds.Y+first.Bounds.H > panel.Bounds.Y+panel.Bounds.H || closeBtn.Bounds.X+closeBtn.Bounds.W > panel.Bounds.X+panel.Bounds.W {
			t.Fatalf("heading length %d: panel=%v first=%v close=%v", len(heading), panel.Bounds, first.Bounds, closeBtn.Bounds)
		}
		if len(heading) > 100 {
			h.MoveTo(ui.Point{X: panel.Bounds.X + 85, Y: closeBtn.Bounds.Center().Y})
			h.Advance(time.Second)
			h.MustAccessByRole(ui.RoleTooltip, heading)
		}
	}
}

func TestPopoverFlipRetainsFocus(t *testing.T) {
	state := todo.NewState()
	state.SetOpen(true)
	items := make([]todo.Item, 30)
	for i := range items {
		items[i] = todo.Item{ID: fmt.Sprint(i), Title: fmt.Sprint(i)}
	}
	var ctx *ui.Context
	var outside ui.Element
	h := testkit.New(t, func() {
		ctx = ui.Current()
		ui.Column().Style(s.PaddingTop(300)).Children(func() {
			todo.Popover(state, items, todo.Options{})
			outside = ui.Button("Outside")
		})
	}, testkit.WithSize(460, 740), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.MustFocus("Close todos")
	for _, height := range []float32{700, 460, 740} {
		h.Resize(460, height)
		h.Frame()
		h.Frame()
		panel := h.MustAccessByRole(ui.RolePopup, "Todos")
		if (panel.Bounds.Y < 300) != (height == 460) || !h.Focused("Close todos") {
			t.Fatalf("height=%v panel=%v focused=%v", height, panel.Bounds, h.Focused("Close todos"))
		}
	}
	h.Key(0, ui.KeyEnter)
	if state.IsOpen() || !h.Focused("Todos") {
		t.Fatal("Enter did not close and restore focus")
	}
	state.SetOpen(true)
	h.Frame()
	h.MustFocus("Outside")
	h.Resize(460, 460)
	h.Frame()
	h.Frame()
	if !h.Focused("Outside") {
		t.Fatal("flip stole external focus")
	}

	// Resize publishes the new size before draining posts and laying out
	// the replacement panel. The host can move focus during that gap.
	h.MustFocus("Close todos")
	ctx.Post(func() {
		outside.Focus()
	})
	h.Resize(460, 740)
	h.Frame()
	h.Frame()
	if !state.IsOpen() || !h.Focused("Outside") {
		t.Fatal("flip overrode focus acquired during resize")
	}
}

func TestPopoverFlipAfterClick(t *testing.T) {
	state := todo.NewState()
	h := testkit.New(t, func() {
		ui.Column().Style(s.PaddingTop(300)).Children(func() {
			todo.Popover(state, []todo.Item{{ID: "a", Title: "First"}}, todo.Options{})
		})
	}, testkit.WithSize(460, 740), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.MustClick("Todos")
	h.Key(0, ui.KeyTab)
	if !h.Focused("Close todos") {
		t.Fatal("close did not receive focus")
	}
	h.Resize(460, 460)
	h.Frame()
	h.Frame()
	trigger := h.MustAccessByRole(ui.RoleButton, "Todos")
	if !trigger.Expanded || !h.Focused("Close todos") {
		t.Fatalf("expanded=%t close focused=%t", trigger.Expanded, h.Focused("Close todos"))
	}
}

func TestFlipFromExternalFocus(t *testing.T) {
	for _, redirect := range []bool{false, true} {
		t.Run(fmt.Sprint(redirect), func(t *testing.T) {
			state := todo.NewState()
			var ctx *ui.Context
			var trigger ui.Element
			h := testkit.New(t, func() {
				ctx = ui.Current()
				ui.Column().Style(s.PaddingTop(300)).Children(func() {
					trigger = todo.Popover(state, []todo.Item{{ID: "a", Title: "First"}}, todo.Options{})
					ui.Button("Outside")
				})
			}, testkit.WithSize(460, 740), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.MustFocus("Outside")
			state.SetOpen(true)
			h.Frame()
			h.MustFocus("Close todos")
			want := "Close todos"
			if redirect {
				ctx.Post(func() { trigger.Focus() })
				want = "Todos"
			}
			h.Resize(460, 460)
			h.Frame()
			h.Frame()
			if !h.Focused(want) {
				t.Errorf("want focus on %q, outside=%t", want, h.Focused("Outside"))
			}
		})
	}
}

func TestOpenSignalReleasesWindow(t *testing.T) {
	var context weak.Pointer[ui.Context]
	var open *ui.Signal[bool]
	t.Run("mount", func(t *testing.T) {
		open = ui.NewSignal(false)
		testkit.New(t, func() {
			context = weak.Make(ui.Current())
			todo.Popover(&todo.State{Open: open}, []todo.Item{{ID: "a", Title: "First"}}, todo.Options{})
		}, testkit.WithSize(460, 740))
	})
	for range 3 {
		runtime.GC()
	}
	if context.Value() != nil {
		t.Error("open signal retained the closed window")
	}
	runtime.KeepAlive(open)
}

func TestFlipFocus(t *testing.T) {
	for _, name := range []string{"escape", "enter", "dismiss", "inactive"} {
		t.Run(name, func(t *testing.T) {
			st := todo.NewState()
			var trigger ui.Element
			h := testkit.New(t, func() {
				ui.Column().Style(s.PaddingTop(300)).Children(func() {
					ui.Button("Before")
					trigger = todo.Popover(st, []todo.Item{{ID: "1", Title: "Task"}}, todo.Options{})
					ui.Button("After")
				})
			}, testkit.WithSize(460, 740), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.MustFocus("Todos")
			h.Key(0, ui.KeyEnter)
			h.Key(0, ui.KeyTab)
			if !h.Focused("Close todos") {
				t.Fatal("close button did not receive focus")
			}
			if name == "inactive" {
				h.SetWindowActive(false)
			}
			h.Resize(460, 460)
			h.SettleFrames(2)
			if !st.IsOpen() || h.MustAccessByRole(ui.RolePopup, "Todos").Bounds.Y >= 300 {
				t.Fatal("panel did not flip")
			}
			if name == "inactive" {
				h.SetWindowActive(true)
				h.Frame()
			}
			switch name {
			case "escape":
				h.Key(0, ui.KeyEscape)
			case "dismiss":
				st.Dismiss()
			default:
				h.Key(0, ui.KeyEnter)
			}
			h.Frame()
			if st.IsOpen() || !trigger.FocusVisible() {
				t.Errorf("open=%t trigger focused=%t visible=%t", st.IsOpen(), trigger.Focused(), trigger.FocusVisible())
			}
			h.Key(0, ui.KeyTab)
			if !h.Focused("After") {
				t.Error("Tab missed After")
			}
		})
	}
}

func TestFlipRespectsImmediateFocusChange(t *testing.T) {
	for _, action := range []string{"redirect", "dismiss", "blur"} {
		t.Run(action, func(t *testing.T) {
			st := todo.NewState()
			var redirect bool
			var returns int
			h := testkit.New(t, func() {
				c := ui.Current()
				ui.Column().Style(s.PaddingTop(300)).Children(func() {
					outside := ui.Button("Outside")
					todo.Popover(st, []todo.Item{{ID: "1", Title: "Task"}}, todo.Options{}).OnFocus(func(on bool) {
						if !on || !redirect {
							return
						}
						returns++
						switch action {
						case "redirect":
							outside.Focus()
						case "dismiss":
							st.Dismiss()
						case "blur":
							c.Blur()
						}
					})
				})
			}, testkit.WithSize(460, 740), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.MustFocus("Todos")
			h.Key(0, ui.KeyEnter)
			h.Key(0, ui.KeyTab)
			if !h.Focused("Close todos") {
				t.Fatal("missing close focus")
			}
			redirect = true
			h.Resize(460, 460)
			h.SettleFrames(2)
			if returns != 1 {
				t.Errorf("trigger received focus %d times during flip", returns)
			}
			if h.Focused("Close todos") || action == "redirect" && !h.Focused("Outside") || st.IsOpen() != (action != "dismiss") {
				t.Errorf("open=%t close focused=%t outside focused=%t", st.IsOpen(), h.Focused("Close todos"), h.Focused("Outside"))
			}
		})
	}
}
