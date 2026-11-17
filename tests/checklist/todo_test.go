package checklist_test

import (
	"fmt"
	"image"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/checklist"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTodoSegmentRailUsesEachItemStateAndOrder(t *testing.T) {
	state := checklist.TodoState{Open: true}
	items := []checklist.TodoItem{{ID: "first", Title: "First"}, {ID: "second", Title: "Second", Status: checklist.TodoCompleted}, {ID: "third", Title: "Third"}}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Fill().Padding(20).Justify(ui.End).Children(func() {
			checklist.TodoPopover(c, &state, checklist.TodoOptions{Items: items, ReduceMotion: true})
		})
	}, 440, 500)
	panel, _ := tt.AccessByRole(ui.RolePopup, "任务清单")
	// Locate the decorative rail by its pixel pattern: three equal slots and
	// two clear gaps, with the supplied middle item complete. This also rejects
	// the old continuous aggregate fraction, which would light the first third.
	read := func(img *image.RGBA, x, y float32) uint8 { return img.RGBAAt(int(x), int(y)).R }
	var railY float32
	w := panel.Bounds.W - 38
	for y := panel.Bounds.Y + 40; y < panel.Bounds.Y+70; y++ {
		left, middle, right := read(tt.Image(), panel.Bounds.X+19+w/6, y), read(tt.Image(), panel.Bounds.X+19+w/2, y), read(tt.Image(), panel.Bounds.X+19+w*5/6, y)
		gap := read(tt.Image(), panel.Bounds.X+19+w/3, y)
		if middle > left+60 && middle > right+60 && left > gap+5 {
			railY = y
			break
		}
	}
	if railY == 0 {
		t.Fatal("no per-item segmented rail: the middle completion was not shown independently")
	}
	items[0], items[1] = items[1], items[0]
	tt.Frame()
	if read(tt.Image(), panel.Bounds.X+19+w/6, railY) <= read(tt.Image(), panel.Bounds.X+19+w/2, railY)+60 {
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
	show, disabled := true, false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			if show {
				ui.Column(c).Disabled(disabled).Children(func() {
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
	show = false
	tt.Frame()
	if first.Open {
		t.Fatal("unmounted owner retained an open popup")
	}
}

func TestTodoPopoverClosedAndSettledMotionIdle(t *testing.T) {
	state := checklist.TodoState{Open: true}
	items := []checklist.TodoItem{{ID: "task", Title: "Task", Status: checklist.TodoCompleted}}
	tt := ui.NewTester(func(c *ui.Context) { checklist.TodoPopover(c, &state, checklist.TodoOptions{Items: items}) }, 420, 500)
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("settled completed list continuously schedules frames")
	}
	items[0].Status = checklist.TodoInProgress
	tt.Frame()
	state.Open = false
	tt.Frame()
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("closed popup retained its running animation")
	}
}
