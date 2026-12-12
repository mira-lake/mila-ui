package checklist_test

import (
	"bytes"
	"fmt"
	"image"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/checklist"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTodoSegmentRailUsesEachItemStateAndOrder(t *testing.T) {
	items := []checklist.TodoItem{
		{ID: "first", Title: "First"},
		{ID: "second", Title: "Second", Status: checklist.TodoCompleted},
		{ID: "third", Title: "Third"},
	}
	rev := ui.NewSignal(0)
	bump := func() { rev.Set(rev.Peek() + 1) }
	var rail ui.Element
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(360), s.Padding(20)).Children(func() {
			rail = checklist.TodoRail(checklist.TodoOptions{
				ItemsFunc:    func() []checklist.TodoItem { rev.Get(); return items },
				ReduceMotion: true,
			})
		})
	}, testkit.WithSize(400, 80), testkit.WithMode(theme.AppearanceDark))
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

func TestTodoPopoverExternalReadOnlyUpdatesAndDismissal(t *testing.T) {
	var popup checklist.TodoState
	items := []checklist.TodoItem{
		{ID: "read", Title: "Read", Status: checklist.TodoCompleted},
		{ID: "edit", Title: "Edit", ActiveTitle: "Editing", Detail: "Keep the selection", Status: checklist.TodoInProgress},
		{ID: "verify", Title: "Verify"},
	}
	rev := ui.NewSignal(0)
	bump := func() { rev.Set(rev.Peek() + 1) }

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Justify(s.End)).Children(func() {
			checklist.TodoPopover(&popup, checklist.TodoOptions{
				ItemsFunc:    func() []checklist.TodoItem { rev.Get(); return items },
				ReduceMotion: true,
			})
			ui.Button("Outside")
		})
	}, testkit.WithSize(500, 500))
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
	items[1].Status = checklist.TodoCompleted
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
	if items[0].Status != checklist.TodoPending {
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

func TestTodoPopoverEmptyLoadingUnknownAndCompleted(t *testing.T) {
	state := checklist.TodoState{Open: ui.NewSignal(true)}
	items := ui.NewSignalFunc([]checklist.TodoItem(nil), nil)
	loading := ui.NewSignal(true)
	h := testkit.New(t, func() {
		checklist.TodoPopover(&state, checklist.TodoOptions{
			ItemsFunc:    items.Get,
			LoadingFunc:  loading.Get,
			ReduceMotion: true,
		})
	}, testkit.WithSize(420, 500))
	h.SetLocale("en")
	if !h.HasText("Updating plan…") || h.HasText("0 / 0") || h.HasText("All done") {
		t.Fatal("empty loading plan claimed completion or rendered a zero denominator")
	}
	items.Set([]checklist.TodoItem{
		{ID: "done", Title: "Done", Status: checklist.TodoCompleted},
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

func TestTodoPopoverBoundsAndLongListScrolling(t *testing.T) {
	for _, size := range [][2]float32{{280, 360}, {420, 700}} {
		for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
			t.Run(fmt.Sprintf("%vx%v/%s", size[0], size[1], mode), func(t *testing.T) {
				state := checklist.TodoState{Open: ui.NewSignal(true)}
				var items []checklist.TodoItem
				for i := range 30 {
					items = append(items, checklist.TodoItem{ID: fmt.Sprint(i), Title: fmt.Sprintf("Task %d: %s", i, strings.Repeat("long wrapped title ", 3)), Detail: "Keep every task readable"})
				}
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Justify(s.End)).Children(func() {
						checklist.TodoPopover(&state, checklist.TodoOptions{Items: items, ReduceMotion: true})
					})
				}, testkit.WithSize(size[0], size[1]), testkit.WithMode(mode))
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

func TestTodoPopoverDisabledUnmountAndSeparateOwners(t *testing.T) {
	var first, second checklist.TodoState
	show := ui.NewSignal(true)
	disabled := ui.NewSignal(false)
	hidden := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Show(show, func() {
				ui.Column().Disabled(disabled).Hidden(hidden).Children(func() {
					checklist.TodoPopover(&first, checklist.TodoOptions{Title: "First"})
				})
			})
			checklist.TodoPopover(&second, checklist.TodoOptions{Title: "Second"})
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

func TestTodoPopoverClosedAndSettledMotionIdle(t *testing.T) {
	state := checklist.TodoState{Open: ui.NewSignal(true)}
	items := []checklist.TodoItem{{ID: "task", Title: "Task", Status: checklist.TodoCompleted}}
	rev := ui.NewSignal(0)
	bump := func() { rev.Set(rev.Peek() + 1) }

	h := testkit.New(t, func() {
		checklist.TodoPopover(&state, checklist.TodoOptions{
			ItemsFunc: func() []checklist.TodoItem { rev.Get(); return items },
		})
	}, testkit.WithSize(420, 500))
	h.Advance(time.Second)
	if motionPending(h) {
		t.Fatal("settled completed list continuously schedules frames")
	}
	items[0].Status = checklist.TodoInProgress
	bump()
	h.Frame()
	state.SetOpen(false)
	h.Frame()
	h.Advance(300 * time.Millisecond)
	if _, ok := h.AccessByRole(ui.RoleListItem, ""); ok {
		t.Fatal("closed popup still mounted TodoList item rows")
	}
	h.AssertBudget("closed breathing ring", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
		h.Advance(time.Second)
	})
	items[0].Status = checklist.TodoCompleted
	bump()
	h.Frame()
	h.Advance(time.Second)
	if motionPending(h) {
		t.Fatal("completed closed trigger did not settle to idle")
	}

	// Offscreen trigger with closed popup must stop all frame scheduling.
	offState := checklist.TodoState{Open: ui.NewSignal(true)}
	offItems := []checklist.TodoItem{{ID: "run", Title: "Run", Status: checklist.TodoInProgress}}
	offH := testkit.New(t, func() {
		ui.ScrollView().Style(s.Size(200, 60)).Children(func() {
			ui.Box().Style(s.Height(200), s.NoShrink(true))
			checklist.TodoPopover(&offState, checklist.TodoOptions{Items: offItems})
		})
	}, testkit.WithSize(200, 60))
	offState.SetOpen(false)
	offH.Frame()
	offH.Advance(time.Second)
	if motionPending(offH) {
		t.Fatal("closed popup with offscreen trigger leaked hidden spinner frames while task stayed in progress")
	}
}

func TestTodoRailBreathingWindowActiveAndTroughCompletion(t *testing.T) {
	items := []checklist.TodoItem{{ID: "a", Title: "Active", Status: checklist.TodoInProgress}}
	rev := ui.NewSignal(0)
	bump := func() { rev.Set(rev.Peek() + 1) }
	var rail ui.Element
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(200), s.Padding(16)).Children(func() {
			rail = checklist.TodoRail(checklist.TodoOptions{
				ItemsFunc: func() []checklist.TodoItem { rev.Get(); return items },
			})
		})
	}, testkit.WithSize(240, 80), testkit.WithMode(theme.AppearanceDark))
	if !motionPending(h) {
		t.Fatal("in-progress TodoRail did not start breathing")
	}
	railBounds := rail.Bounds()
	rx, ry := int(railBounds.X+railBounds.W/2), int(railBounds.Y+1)

	h.SetWindowActive(false)
	h.Frame()
	if motionPending(h) {
		t.Fatal("inactive window TodoRail kept scheduling frames")
	}
	inactiveSnap := bytes.Clone(h.Image().Pix)
	h.Advance(500 * time.Millisecond)
	if !bytes.Equal(inactiveSnap, h.Image().Pix) || motionPending(h) {
		t.Fatal("inactive window TodoRail mutated pixels or scheduled frames")
	}
	h.SetWindowActive(true)
	h.Frame()
	if !motionPending(h) {
		t.Fatal("active window did not resume TodoRail breathing")
	}

	darkTok := h.Tokens().Peek()
	for step := 0; step < 35; step++ {
		if h.Image().RGBAAt(rx, ry).R <= darkTok.Progress.ActiveDim.R+6 {
			break
		}
		h.Advance(50 * time.Millisecond)
	}
	beforeCompleteR := h.Image().RGBAAt(rx, ry).R
	items[0].Status = checklist.TodoCompleted
	bump()
	h.Frame()
	for step := 0; step < 8; step++ {
		gotR := h.Image().RGBAAt(rx, ry).R
		if gotR > beforeCompleteR+2 {
			t.Fatalf("TodoRail completing at trough flashed bright at step %d: R=%d > before=%d (Complete=%d, Active=%d)",
				step, gotR, beforeCompleteR, darkTok.Progress.Complete.R, darkTok.Progress.Active.R)
		}
		h.Advance(40 * time.Millisecond)
	}
}

func TestTodoRailAndTodoListInlineComposition(t *testing.T) {
	items := []checklist.TodoItem{
		{ID: "a", Title: "First", Status: checklist.TodoCompleted},
		{ID: "b", Title: "Second", ActiveTitle: "Running second", Detail: "Verify detail", Status: checklist.TodoInProgress},
		{ID: "c", Title: "Third", Status: checklist.TodoPending},
	}
	rev := ui.NewSignal(0)
	bump := func() { rev.Set(rev.Peek() + 1) }
	loading := ui.NewSignal(false)
	var rail ui.Element
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(360), s.Padding(16), s.Gap(12)).Children(func() {
			rail = checklist.TodoRail(checklist.TodoOptions{
				ItemsFunc:    func() []checklist.TodoItem { rev.Get(); return items },
				ReduceMotion: true,
			})
			checklist.TodoList(checklist.TodoOptions{
				Title:        "Plan",
				ItemsFunc:    func() []checklist.TodoItem { rev.Get(); return items },
				LoadingFunc:  loading.Get,
				ReduceMotion: true,
			})
		})
	}, testkit.WithSize(400, 420), testkit.WithMode(theme.AppearanceDark))
	h.SetLocale("en")
	railBounds := rail.Bounds()
	if railBounds.W <= 0 || railBounds.H != 2 {
		t.Fatalf("inline TodoRail did not size to host: %+v", railBounds)
	}
	h.MustAccessByRole(ui.RoleList, "Plan")
	active := h.MustAccessByRole(ui.RoleListItem, "Running second, In progress")
	if active.Description != "Verify detail" {
		t.Fatalf("inline TodoList missed active title or detail: %+v", active)
	}
	read := func(img *image.RGBA, x, y float32) uint8 { return img.RGBAAt(int(x), int(y)).R }
	y := railBounds.Y + 1
	if read(h.Image(), railBounds.X+railBounds.W/6, y) <= read(h.Image(), railBounds.X+railBounds.W*5/6, y)+60 {
		t.Fatal("inline TodoRail did not highlight completed item before pending item")
	}
	slices.Reverse(items)
	loading.Set(true)
	bump()
	h.Frame()
	if !h.HasText("Updating plan…") {
		t.Fatal("inline TodoList did not show loading announcement")
	}
	if read(h.Image(), railBounds.X+railBounds.W*5/6, y) <= read(h.Image(), railBounds.X+railBounds.W/6, y)+60 {
		t.Fatal("inline TodoRail did not follow reordered items")
	}
	loading.Set(false)
	items = nil
	bump()
	h.Frame()
	if !h.HasText("No execution steps yet") {
		t.Fatal("empty inline TodoList did not show empty message")
	}
	h.Advance(time.Second)
	if motionPending(h) {
		t.Fatal("empty inline TodoList did not settle")
	}
}

func TestTodoPopoverProgressRingTriggerAndHeader(t *testing.T) {
	var state checklist.TodoState
	items := ui.NewSignalFunc([]checklist.TodoItem(nil), nil)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Justify(s.End)).Children(func() {
			checklist.TodoPopover(&state, checklist.TodoOptions{ItemsFunc: items.Get})
		})
	}, testkit.WithSize(440, 500), testkit.WithMode(theme.AppearanceDark))
	h.SetLocale("en")
	if motionPending(h) {
		t.Fatal("empty TodoPopover started an unrequested animation")
	}
	emptyImg := bytes.Clone(h.Image().Pix)

	list := []checklist.TodoItem{
		{ID: "a", Title: "First", Status: checklist.TodoCompleted},
		{ID: "b", Title: "Second", Status: checklist.TodoInProgress},
		{ID: "c", Title: "Third", Status: checklist.TodoPending},
		{ID: "d", Title: "Fourth", Status: checklist.TodoPending},
		{ID: "e", Title: "Fifth", Status: checklist.TodoPending},
	}
	items.Set(list)
	h.Frame()
	h.Advance(time.Second)
	if !motionPending(h) {
		t.Fatal("in-progress TodoPopover trigger ring did not breathe")
	}
	if !h.HasText("1 / 5") || bytes.Equal(emptyImg, h.Image().Pix) {
		t.Fatal("trigger did not switch from empty icon to segmented ProgressRing and ratio")
	}

	oneDoneTrigger := bytes.Clone(h.Image().Pix)
	list2 := slices.Clone(list)
	list2[1].Status = checklist.TodoCompleted
	list2[2].Status = checklist.TodoInProgress
	items.Set(list2)
	h.Frame()
	h.Advance(time.Second)
	if !motionPending(h) {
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
	list3[2].Status = checklist.TodoCompleted
	items.Set(list3)
	h.Frame()
	h.Advance(time.Second)
	if motionPending(h) {
		t.Fatal("live popup update without running items did not settle")
	}
	if !h.HasText("3 / 5") || bytes.Equal(openTwoDone, h.Image().Pix) {
		t.Fatal("open popup header ring did not reflect progress update")
	}
}

func TestUnmountClosesReplacementStateAtStableTrigger(t *testing.T) {
	first := checklist.TodoState{Open: ui.NewSignal(true)}
	next := checklist.TodoState{Open: ui.NewSignal(true)}
	owner := ui.NewSignal(&first)
	mounted := ui.NewSignal(true)
	var trigger ui.Element
	h := testkit.New(t, func() {
		ui.Show(mounted, func() {
			trigger = checklist.TodoPopover(nil, checklist.TodoOptions{
				StateFunc:    owner.Get,
				ReduceMotion: true,
			})
		})
	}, testkit.WithSize(640, 480))
	firstID := trigger.ID()
	owner.Set(&next)
	h.Frame()
	if firstID == 0 || trigger.ID() != firstID || !next.IsOpen() {
		t.Fatal("replacement did not mount open at the original trigger identity")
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

func TestTodoRailPaintEligibility(t *testing.T) {
	for _, mode := range []string{"option", "ancestor", "touching", "inactive"} {
		t.Run(mode, func(t *testing.T) {
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(200, 32), s.Overflow(s.Clip)).Disabled(mode == "ancestor").Children(func() {
					if mode == "touching" {
						ui.Box().Style(s.Height(32), s.NoShrink(true))
					}
					checklist.TodoRail(checklist.TodoOptions{
						Disabled: mode == "option",
						Items:    []checklist.TodoItem{{ID: "a", Status: checklist.TodoInProgress}},
					})
				})
			}, testkit.WithSize(200, 64))
			if mode == "inactive" {
				h.SetWindowActive(false)
			}
			h.Frame()
			if motionPending(h) {
				t.Fatalf("%s: rail scheduled a breathing frame (frame=%v anim=%v timers=%d)", mode, h.FrameRequested(), h.Animating(), h.Timers())
			}
		})
	}
}

func TestTodoPopoverOpensBelowWhenMidViewportAvoidingTopHeading(t *testing.T) {
	state := checklist.TodoState{Open: ui.NewSignal(true)}
	var items []checklist.TodoItem
	for i := range 20 {
		items = append(items, checklist.TodoItem{ID: fmt.Sprint(i), Title: fmt.Sprintf("Step %d", i+1), Detail: "Supporting detail"})
	}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			ui.Box().Style(s.Height(420), s.NoShrink(true))
			checklist.TodoPopover(&state, checklist.TodoOptions{Items: items, ReduceMotion: true})
		})
	}, testkit.WithSize(900, 900))
	h.SetLocale("en")
	trigger := h.MustAccessByRole(ui.RoleButton, "Todos")
	panel := h.MustAccessByRole(ui.RolePopup, "Todos")
	if panel.Bounds.Y < trigger.Bounds.Y {
		t.Fatalf("mid-viewport TodoPopover flipped upward over top content: trigger=%+v panel=%+v", trigger.Bounds, panel.Bounds)
	}
	if panel.Bounds.H > 345 {
		t.Fatalf("TodoPopover exceeded constrained height cap: panel=%+v", panel.Bounds)
	}
}

func TestTodoLabelTipYieldsToPopup(t *testing.T) {
	state := checklist.TodoState{Open: ui.NewSignal(false)}
	h := testkit.New(t, func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			checklist.TodoPopover(&state, checklist.TodoOptions{Title: "Plan", Items: []checklist.TodoItem{{ID: "a", Title: "Task"}}, ReduceMotion: true})
		})
	}, testkit.WithSize(480, 400))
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
