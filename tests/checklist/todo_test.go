package checklist_test

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/checklist"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTodoSegmentRailUsesEachItemStateAndOrder(t *testing.T) {
	items := []checklist.TodoItem{{ID: "first", Title: "First"}, {ID: "second", Title: "Second", Status: checklist.TodoCompleted}, {ID: "third", Title: "Third"}}
	var railBounds ui.Rect
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Width(360).Padding(20).Children(func() {
			railBounds = checklist.TodoRail(c, checklist.TodoOptions{Items: items, ReduceMotion: true}).Bounds()
		})
	}, 400, 80)
	tt.Frame()
	// Locate the decorative rail by its pixel pattern: three equal slots and
	// two clear gaps, with the supplied middle item complete. This also rejects
	// a continuous aggregate fraction, which would light the first third.
	read := func(img *image.RGBA, x, y float32) uint8 { return img.RGBAAt(int(x), int(y)).R }
	y := railBounds.Y + 1
	left := read(tt.Image(), railBounds.X+railBounds.W/6, y)
	middle := read(tt.Image(), railBounds.X+railBounds.W/2, y)
	right := read(tt.Image(), railBounds.X+railBounds.W*5/6, y)
	gap := read(tt.Image(), railBounds.X+railBounds.W/3, y)
	if middle <= left+60 || middle <= right+60 || left <= gap+5 {
		t.Fatal("no per-item segmented rail: the middle completion was not shown independently")
	}
	items[0], items[1] = items[1], items[0]
	tt.Frame()
	if read(tt.Image(), railBounds.X+railBounds.W/6, y) <= read(tt.Image(), railBounds.X+railBounds.W/2, y)+60 {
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
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(20).Justify(ui.End).Children(func() {
			c.Key("plan")
			checklist.TodoPopover(c, &popup, checklist.TodoOptions{Items: items, ReduceMotion: true})
			ui.Button(c, "Outside")
		})
	}, 500, 500)
	tt.SetLocale("en")
	if _, found := tt.AccessByRole(ui.RoleListItem, "Editing, In progress"); found {
		t.Fatal("closed external popup mounted task rows")
	}
	if err := tt.Click("Todos"); err != nil {
		t.Fatal(err)
	}
	if !popup.Open || !tt.HasText("1 / 3") {
		t.Fatal("trigger did not open a popup with an explicit completion count")
	}
	item, ok := tt.AccessByRole(ui.RoleListItem, "Editing, In progress")
	if !ok || item.Description != "Keep the selection" {
		t.Fatalf("active title or detail semantics missing: %+v", item)
	}
	slices.Reverse(items)
	items[1].Status = checklist.TodoCompleted
	tt.Frame()
	if !popup.Open || !tt.HasText("2 / 3") {
		t.Fatal("host update/reorder closed the popup or lost the updated count")
	}
	if _, ok := tt.AccessByRole(ui.RoleListItem, "Edit, Completed"); !ok {
		t.Fatal("completed row retained its active title")
	}
	tt.Key(0, ui.KeyEscape)
	if popup.Open || !tt.Focused("Todos") {
		t.Fatal("Escape did not dismiss and return focus to the trigger")
	}
	if items[0].Status != checklist.TodoPending {
		t.Fatal("presentation changed a task fact")
	}
	if err := tt.Click("Todos"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Close todos"); err != nil {
		t.Fatal(err)
	}
	if popup.Open || !tt.Focused("Todos") {
		t.Fatal("explicit close did not return focus")
	}
	if err := tt.Click("Todos"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Outside"); err != nil {
		t.Fatal(err)
	}
	if popup.Open || !tt.Focused("Outside") {
		t.Fatal("outside dismissal stole the outside button's focus")
	}
}

func TestTodoPopoverEmptyLoadingUnknownAndCompleted(t *testing.T) {
	state := checklist.TodoState{Open: true}
	o := checklist.TodoOptions{Loading: true, ReduceMotion: true}
	tt := ui.NewTester(func(c *ui.Context) { checklist.TodoPopover(c, &state, o) }, 420, 500)
	tt.SetLocale("en")
	if !tt.HasText("Updating plan…") || tt.HasText("0 / 0") || tt.HasText("All done") {
		t.Fatal("empty loading plan claimed completion or rendered a zero denominator")
	}
	o.Items = []checklist.TodoItem{{ID: "done", Title: "Done", Status: checklist.TodoCompleted}, {ID: "unknown", Title: "Unknown", Status: 255}}
	tt.Frame()
	if !tt.HasText("1 / 2") || !tt.HasText("Updating plan…") {
		t.Fatal("loading update hid the last supplied plan")
	}
	if _, ok := tt.AccessByRole(ui.RoleListItem, "Unknown, Unknown status"); !ok {
		t.Fatal("unsupported status was presented as an accepted plan state")
	}
	o.Loading, o.Items = false, o.Items[:1]
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RolePopup, "All done"); !ok {
		t.Fatal("completed plan is not available for review")
	}
	o.Items = nil
	tt.Frame()
	if !tt.HasText("No execution steps yet") || tt.HasText("All done") {
		t.Fatal("cleared plan retained stale rows/completion")
	}
}

func TestTodoPopoverBoundsAndLongListScrolling(t *testing.T) {
	for _, size := range [][2]int{{280, 360}, {420, 700}} {
		for _, dark := range []bool{false, true} {
			t.Run(fmt.Sprintf("%dx%d/dark=%t", size[0], size[1], dark), func(t *testing.T) {
				state := checklist.TodoState{Open: true}
				var items []checklist.TodoItem
				for i := range 30 {
					items = append(items, checklist.TodoItem{ID: fmt.Sprint(i), Title: fmt.Sprintf("Task %d: %s", i, strings.Repeat("long wrapped title ", 3)), Detail: "Keep every task readable"})
				}
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(dark))
					ui.Column(c).Fill().Padding(16).Justify(ui.End).Children(func() {
						checklist.TodoPopover(c, &state, checklist.TodoOptions{Items: items, ReduceMotion: true})
					})
				}, size[0], size[1])
				tt.SetLocale("en")
				panel, found := tt.AccessByRole(ui.RolePopup, "Todos")
				if !found || panel.Bounds.X < 0 || panel.Bounds.Y < 0 || panel.Bounds.X+panel.Bounds.W > float32(size[0]) || panel.Bounds.Y+panel.Bounds.H > float32(size[1]) {
					t.Fatalf("popup exceeds viewport: %+v", panel.Bounds)
				}
				lastName := items[29].Title + ", Pending"
				last, ok := tt.AccessByRole(ui.RoleListItem, lastName)
				if !ok || !last.Offscreen {
					t.Fatalf("long list did not use a bounded viewport: %+v", last)
				}
				tt.Wheel(panel.Bounds.X+panel.Bounds.W/2, panel.Bounds.Y+panel.Bounds.H-30, 0, 20000)
				tt.Advance(time.Second)
				last, _ = tt.AccessByRole(ui.RoleListItem, lastName)
				if last.Offscreen {
					t.Fatalf("last item cannot be reached by internal scrolling: panel=%+v last=%+v", panel.Bounds, last.Bounds)
				}
			})
		}
	}
}

func TestTodoPopoverDisabledUnmountAndSeparateOwners(t *testing.T) {
	var first, second checklist.TodoState
	show, disabled, hidden := true, false, false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			if show {
				ui.Column(c).Disabled(disabled).Hidden(hidden).Children(func() {
					c.Key("first")
					checklist.TodoPopover(c, &first, checklist.TodoOptions{Title: "First"})
				})
			}
			c.Key("second")
			checklist.TodoPopover(c, &second, checklist.TodoOptions{Title: "Second"})
		})
	}, 500, 600)
	if err := tt.Click("First"); err != nil {
		t.Fatal(err)
	}
	if !first.Open || second.Open {
		t.Fatal("popup state leaked between plans")
	}
	disabled = true
	tt.Frame()
	if first.Open {
		t.Fatal("ancestor-disabled trigger left its popup interactive")
	}
	disabled = false
	tt.Frame()
	if err := tt.Click("First"); err != nil {
		t.Fatal(err)
	}
	hidden = true
	tt.Frame()
	hidden = false
	tt.Frame()
	if first.Open {
		t.Fatal("returning to a retained route reopened the plan")
	}
	if err := tt.Click("First"); err != nil {
		t.Fatal(err)
	}
	show = false
	tt.Frame()
	if first.Open {
		t.Fatal("unmounted owner retained an open popup")
	}
}

func TestTodoPopoverClosedAndSettledMotionIdle(t *testing.T) {
	state := checklist.TodoState{Open: true}
	items := []checklist.TodoItem{{ID: "task", Title: "Task", Status: checklist.TodoCompleted}}
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		checklist.TodoPopover(c, &state, checklist.TodoOptions{Items: items})
	}, 420, 500)
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("settled completed list continuously schedules frames")
	}
	items[0].Status = checklist.TodoInProgress
	tt.Frame()
	state.Open = false
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	// Closed popup unmounts row spinners while the visible trigger ring keeps
	// paint-only breathing with zero extra view builds until completion.
	if _, ok := tt.AccessByRole(ui.RoleListItem, ""); ok {
		t.Fatal("closed popup still mounted TodoList item rows")
	}
	closedBuilds := builds
	tt.Advance(time.Second)
	if builds != closedBuilds {
		t.Fatalf("closed popup triggered extra builds: %d -> %d", closedBuilds, builds)
	}
	items[0].Status = checklist.TodoCompleted
	tt.Frame()
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("completed closed trigger did not settle to idle")
	}

	// Independently isolate the trigger offscreen while keeping the task InProgress:
	// closing the popup must stop all frame scheduling (no leaked hidden row spinner).
	var offState checklist.TodoState
	offState.Open = true
	offItems := []checklist.TodoItem{{ID: "run", Title: "Run", Status: checklist.TodoInProgress}}
	offTT := ui.NewTester(func(c *ui.Context) {
		ui.Scroll(c).Size(200, 60).Children(func() {
			ui.Box(c).Height(200).Shrink(0)
			checklist.TodoPopover(c, &offState, checklist.TodoOptions{Items: offItems})
		})
	}, 200, 60)
	offState.Open = false
	offTT.Frame()
	offTT.Advance(time.Second)
	if offTT.FramePending() {
		t.Fatal("closed popup with offscreen trigger leaked hidden spinner frames while task stayed in progress")
	}
}

func TestTodoRailBreathingWindowActiveAndTroughCompletion(t *testing.T) {
	items := []checklist.TodoItem{{ID: "a", Title: "Active", Status: checklist.TodoInProgress}}
	var railBounds ui.Rect
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Width(200).Padding(16).Children(func() {
			railBounds = checklist.TodoRail(c, checklist.TodoOptions{Items: items}).Bounds()
		})
	}, 240, 80)
	if !tt.FramePending() {
		t.Fatal("in-progress TodoRail did not start breathing")
	}
	rx, ry := int(railBounds.X+railBounds.W/2), int(railBounds.Y+1)

	tt.SetWindowActive(false)
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("inactive window TodoRail kept scheduling frames")
	}
	inactiveSnap := bytes.Clone(tt.Image().Pix)
	tt.Advance(500 * time.Millisecond)
	if !bytes.Equal(inactiveSnap, tt.Image().Pix) || tt.FramePending() {
		t.Fatal("inactive window TodoRail mutated pixels or scheduled frames")
	}
	tt.SetWindowActive(true)
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("active window did not resume TodoRail breathing")
	}

	darkTok := theme.TokensFor(theme.Theme(true))
	for step := 0; step < 35; step++ {
		if tt.Image().RGBAAt(rx, ry).R <= darkTok.Progress.ActiveDim.R+6 {
			break
		}
		tt.Advance(50 * time.Millisecond)
	}
	beforeCompleteR := tt.Image().RGBAAt(rx, ry).R
	items[0].Status = checklist.TodoCompleted
	tt.Frame()
	for step := 0; step < 8; step++ {
		gotR := tt.Image().RGBAAt(rx, ry).R
		if gotR > beforeCompleteR+2 {
			t.Fatalf("TodoRail completing at trough flashed bright at step %d: R=%d > before=%d (Complete=%d, Active=%d)",
				step, gotR, beforeCompleteR, darkTok.Progress.Complete.R, darkTok.Progress.Active.R)
		}
		tt.Advance(40 * time.Millisecond)
	}
}

func TestTodoRailAndTodoListInlineComposition(t *testing.T) {
	items := []checklist.TodoItem{
		{ID: "a", Title: "First", Status: checklist.TodoCompleted},
		{ID: "b", Title: "Second", ActiveTitle: "Running second", Detail: "Verify detail", Status: checklist.TodoInProgress},
		{ID: "c", Title: "Third", Status: checklist.TodoPending},
	}
	loading := false
	var railBounds ui.Rect
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Width(360).Padding(16).Gap(12).Children(func() {
			railBounds = checklist.TodoRail(c, checklist.TodoOptions{Items: items, ReduceMotion: true}).Bounds()
			checklist.TodoList(c, checklist.TodoOptions{Title: "Plan", Items: items, Loading: loading, ReduceMotion: true})
		})
	}, 400, 420)
	tt.SetLocale("en")
	if railBounds.W <= 0 || railBounds.H != 2 {
		t.Fatalf("inline TodoRail did not size to host: %+v", railBounds)
	}
	if _, ok := tt.AccessByRole(ui.RoleList, "Plan"); !ok {
		t.Fatal("inline TodoList did not expose named list role")
	}
	active, ok := tt.AccessByRole(ui.RoleListItem, "Running second, In progress")
	if !ok || active.Description != "Verify detail" {
		t.Fatalf("inline TodoList missed active title or detail: %+v", active)
	}
	read := func(img *image.RGBA, x, y float32) uint8 { return img.RGBAAt(int(x), int(y)).R }
	y := railBounds.Y + 1
	if read(tt.Image(), railBounds.X+railBounds.W/6, y) <= read(tt.Image(), railBounds.X+railBounds.W*5/6, y)+60 {
		t.Fatal("inline TodoRail did not highlight completed item before pending item")
	}
	slices.Reverse(items)
	loading = true
	tt.Frame()
	if !tt.HasText("Updating plan…") {
		t.Fatal("inline TodoList did not show loading announcement")
	}
	if read(tt.Image(), railBounds.X+railBounds.W*5/6, y) <= read(tt.Image(), railBounds.X+railBounds.W/6, y)+60 {
		t.Fatal("inline TodoRail did not follow reordered items")
	}
	loading, items = false, nil
	tt.Frame()
	if !tt.HasText("No execution steps yet") {
		t.Fatal("empty inline TodoList did not show empty message")
	}
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("empty inline TodoList did not settle")
	}
}

func TestTodoPopoverProgressRingTriggerAndHeader(t *testing.T) {
	var state checklist.TodoState
	var items []checklist.TodoItem
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Fill().Padding(20).Justify(ui.End).Children(func() {
			checklist.TodoPopover(c, &state, checklist.TodoOptions{Items: items})
		})
	}, 440, 500)
	tt.SetLocale("en")
	if tt.FramePending() {
		t.Fatal("empty TodoPopover started an unrequested animation")
	}
	emptyImg := bytes.Clone(tt.Image().Pix)

	items = []checklist.TodoItem{
		{ID: "a", Title: "First", Status: checklist.TodoCompleted},
		{ID: "b", Title: "Second", Status: checklist.TodoInProgress},
		{ID: "c", Title: "Third", Status: checklist.TodoPending},
		{ID: "d", Title: "Fourth", Status: checklist.TodoPending},
		{ID: "e", Title: "Fifth", Status: checklist.TodoPending},
	}
	tt.Frame()
	tt.Advance(time.Second)
	if !tt.FramePending() {
		t.Fatal("in-progress TodoPopover trigger ring did not breathe")
	}
	if !tt.HasText("1 / 5") || bytes.Equal(emptyImg, tt.Image().Pix) {
		t.Fatal("trigger did not switch from empty icon to segmented ProgressRing and ratio")
	}

	oneDoneTrigger := bytes.Clone(tt.Image().Pix)
	items[1].Status = checklist.TodoCompleted
	items[2].Status = checklist.TodoInProgress
	tt.Frame()
	tt.Advance(time.Second)
	if !tt.FramePending() {
		t.Fatal("updated in-progress trigger ring did not breathe")
	}
	if !tt.HasText("2 / 5") || bytes.Equal(oneDoneTrigger, tt.Image().Pix) {
		t.Fatal("trigger ring did not reflect progress update")
	}

	if err := tt.Click("Todos"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(250 * time.Millisecond)
	if _, ok := tt.AccessByRole(ui.RolePopup, "Todos"); !ok || !tt.HasText("2") {
		t.Fatal("open popup header did not render ProgressRing center count")
	}
	openTwoDone := bytes.Clone(tt.Image().Pix)
	items[2].Status = checklist.TodoCompleted
	tt.Frame()
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("live popup update without running items did not settle")
	}
	if !tt.HasText("3 / 5") || bytes.Equal(openTwoDone, tt.Image().Pix) {
		t.Fatal("open popup header ring did not reflect progress update")
	}

	if dir := os.Getenv("MILA_TODO_EVIDENCE"); dir != "" {
		save := func(name string, dark, open bool, list []checklist.TodoItem) {
			st := checklist.TodoState{Open: open}
			ev := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(dark))
				ui.Column(c).Fill().Padding(20).Justify(ui.End).AlignItems(ui.End).Children(func() {
					checklist.TodoPopover(c, &st, checklist.TodoOptions{Items: list, ReduceMotion: true})
				})
			}, 440, 420)
			ev.Frame()
			f, err := os.Create(filepath.Join(dir, name+".png"))
			if err != nil {
				t.Fatal(err)
			}
			err = png.Encode(f, ev.Image())
			closeErr := f.Close()
			if err != nil {
				t.Fatal(err)
			}
			if closeErr != nil {
				t.Fatal(closeErr)
			}
		}
		five := []checklist.TodoItem{
			{ID: "1", Title: "检查现有界面", Status: checklist.TodoCompleted},
			{ID: "2", Title: "调整布局与间距", Status: checklist.TodoCompleted},
			{ID: "3", Title: "验证键盘交互", Status: checklist.TodoCompleted},
			{ID: "4", Title: "运行回归检查", ActiveTitle: "正在运行回归检查", Status: checklist.TodoInProgress},
			{ID: "5", Title: "整理交付说明", Status: checklist.TodoPending},
		}
		save("todo-trigger-empty-dark", true, false, nil)
		save("todo-trigger-5-dark", true, false, five)
		save("todo-trigger-5-light", false, false, five)
		save("todo-popover-5-dark", true, true, five)
		save("todo-popover-5-light", false, true, five)
	}
}

func TestUnmountClosesReplacementStateAtStableKey(t *testing.T) {
	first := checklist.TodoState{Open: true}
	next := checklist.TodoState{Open: true}
	owner := &first
	mounted := true
	var triggerID uint64
	tt := ui.NewTester(func(c *ui.Context) {
		if mounted {
			triggerID = checklist.TodoPopover(c.Key("trigger"), owner, checklist.TodoOptions{ReduceMotion: true}).ID()
		}
	}, 640, 480)
	firstID := triggerID
	owner = &next
	tt.Frame()
	if firstID == 0 || triggerID != firstID || !next.Open {
		t.Fatal("replacement did not mount open at the original trigger identity")
	}
	if first.Open {
		t.Error("the replaced owner stayed open")
	}
	mounted = false
	tt.Frame()
	if next.Open {
		t.Fatal("the replacement owner stayed open after unmount")
	}
}

func TestTodoRailPaintEligibility(t *testing.T) {
	for _, mode := range []string{"option", "ancestor", "touching", "inactive"} {
		t.Run(mode, func(t *testing.T) {
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Size(200, 32).Clip().Children(func() {
					if mode == "touching" {
						ui.Box(c).Height(32).Shrink(0)
					}
					checklist.TodoRail(c, checklist.TodoOptions{Disabled: mode == "option", Items: []checklist.TodoItem{{ID: "a", Status: checklist.TodoInProgress}}})
				}).Disabled(mode == "ancestor")
			}, 200, 64)
			if mode == "inactive" {
				tt.SetWindowActive(false)
			}
			tt.Frame()
			if tt.FramePending() {
				t.Fatal("rail scheduled a breathing frame")
			}
		})
	}
}

func TestTodoPopoverOpensBelowWhenMidViewportAvoidingTopHeading(t *testing.T) {
	state := checklist.TodoState{Open: true}
	var items []checklist.TodoItem
	for i := range 20 {
		items = append(items, checklist.TodoItem{ID: fmt.Sprint(i), Title: fmt.Sprintf("Step %d", i+1), Detail: "Supporting detail"})
	}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(16).Children(func() {
			ui.Box(c).Height(420)
			c.Key("plan")
			checklist.TodoPopover(c, &state, checklist.TodoOptions{Items: items, ReduceMotion: true})
		})
	}, 900, 900)
	tt.SetLocale("en")
	trigger, ok := tt.AccessByRole(ui.RoleButton, "Todos")
	if !ok {
		t.Fatal("missing trigger")
	}
	panel, ok := tt.AccessByRole(ui.RolePopup, "Todos")
	if !ok {
		t.Fatal("missing popup")
	}
	if panel.Bounds.Y < trigger.Bounds.Y {
		t.Fatalf("mid-viewport TodoPopover flipped upward over top content: trigger=%+v panel=%+v", trigger.Bounds, panel.Bounds)
	}
	if panel.Bounds.H > 345 {
		t.Fatalf("TodoPopover exceeded constrained height cap: panel=%+v", panel.Bounds)
	}
}
