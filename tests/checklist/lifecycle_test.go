package checklist_test

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/checklist"
	"github.com/mira-lake/mila-ui/ui/status"
)

func TestTaskChecklistReplacementRefreshesActionsWithoutReplacingFocus(t *testing.T) {
	items := []checklist.TaskChecklistItem{
		{ID: "first", Title: "First", Detail: "Earlier detail", ActionLabel: "View"},
		{ID: "second", Title: "Second", ActionLabel: "View"},
	}
	var calls []string
	action := func(id string) { calls = append(calls, "earlier:"+id) }
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(360).Children(func() {
			c.Key("group")
			checklist.TaskChecklist(c, checklist.TaskChecklistOptions{Items: items, ReduceMotion: true, OnAction: action})
			ui.Button(c, "After")
		})
	}, 390, 500)
	tt.SetLocale("en")
	if err := tt.Click("View: First"); err != nil {
		t.Fatal(err)
	}
	items = []checklist.TaskChecklistItem{
		{ID: "second", Title: "Second", Detail: "New detail", ActionLabel: "View"},
		{ID: "first", Title: "Updated first", ActionLabel: "Inspect"},
	}
	action = func(id string) { calls = append(calls, "current:"+id) }
	tt.Frame()
	if !tt.Focused("Inspect: Updated first") {
		t.Fatal("same-ID replacement lost focus when order, title and optional copy changed")
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	tt.Frame()
	if want := []string{"earlier:first", "current:first"}; !slices.Equal(calls, want) {
		t.Fatalf("replacement or extra builds delivered stale/duplicate actions: got %v, want %v", calls, want)
	}
	marker, ok := tt.AccessByRole(ui.RoleStatus, "Updated first, Status unknown")
	if !ok || marker.Description != "" || marker.Focusable {
		t.Fatalf("replacement retained stale detail or interactive status: %+v", marker)
	}
	// In-place caller edits must be observed too; no immutable-snapshot contract.
	items[1].ActionLabel = ""
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Inspect: Updated first"); ok {
		t.Fatal("removing the action label retained its native button")
	}
	tt.Key(0, ui.KeyEnter)
	tt.ClickAt(marker.Bounds.X+12, marker.Bounds.Y+12)
	if len(calls) != 2 {
		t.Fatalf("an absent action or read-only status activated: %v", calls)
	}
	action = nil
	tt.Frame()
	button, ok := tt.AccessByRole(ui.RoleButton, "View: Second")
	if !ok || !button.Disabled {
		t.Fatalf("removing the callback retained an enabled action: %+v", button)
	}
	tt.ClickAt(button.Bounds.X+button.Bounds.W/2, button.Bounds.Y+button.Bounds.H/2)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("After") || len(calls) != 2 {
		t.Fatalf("unavailable actions took focus or called an earlier callback: %v", calls)
	}
	items[0].ActionLabel = "Open"
	action = func(id string) {
		calls = append(calls, "replacement:"+id)
		items = []checklist.TaskChecklistItem{{ID: "next", Title: "Next task"}}
	}
	tt.Frame()
	if err := tt.Click("Open: Second"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if want := []string{"earlier:first", "current:first", "replacement:second"}; !slices.Equal(calls, want) || !tt.HasText("Next task") {
		t.Fatalf("action-triggered snapshot replacement did not settle exactly once: got %v, want %v", calls, want)
	}
}

func TestTaskChecklistInheritsDisabledActions(t *testing.T) {
	for _, onChecklist := range []bool{false, true} {
		t.Run(map[bool]string{false: "ancestor", true: "returned-group"}[onChecklist], func(t *testing.T) {
			disabled, calls := true, 0
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Width(300).Children(func() {
					ui.Button(c, "Before")
					ui.Column(c).Disabled(disabled && !onChecklist).Children(func() {
						checklist.TaskChecklist(c, checklist.TaskChecklistOptions{
							Items:        []checklist.TaskChecklistItem{{ID: "task", Title: "Task", ActionLabel: "View"}},
							ReduceMotion: true, OnAction: func(string) { calls++ },
						}).Disabled(disabled && onChecklist)
					})
					ui.Button(c, "After")
				})
			}, 390, 400)
			tt.SetLocale("en")
			button, ok := tt.AccessByRole(ui.RoleButton, "View: Task")
			if !ok || !button.Disabled {
				t.Fatalf("disabled parent did not reach the native action: %+v", button)
			}
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyTab)
			if !tt.Focused("After") {
				t.Fatal("disabled checklist inserted a Tab stop")
			}
			tt.ClickAt(button.Bounds.X+button.Bounds.W/2, button.Bounds.Y+button.Bounds.H/2)
			if calls != 0 {
				t.Fatal("disabled action delivered intent")
			}
			if err := tt.Click("After"); err != nil {
				t.Fatal(err)
			}
			disabled = false
			tt.Frame()
			tt.Key(ui.Shift, ui.KeyTab)
			if !tt.Focused("View: Task") {
				t.Fatal("re-enabled native action did not rejoin keyboard navigation")
			}
			tt.Key(0, ui.KeyEnter)
			if calls != 1 {
				t.Fatalf("enabled action delivered %d callbacks, want 1", calls)
			}
		})
	}
}

func TestTaskChecklistGroupsAndWindowsKeepOriginalOwners(t *testing.T) {
	var calls []string
	newWindow := func(window string) *ui.Tester {
		return ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Width(300).Children(func() {
				for _, group := range []string{"left", "right"} {
					c.Key(group)
					checklist.TaskChecklist(c, checklist.TaskChecklistOptions{
						Title: group, ReduceMotion: true,
						Items:    []checklist.TaskChecklistItem{{ID: "same-task", Title: group, ActionLabel: "View"}},
						OnAction: func(id string) { calls = append(calls, window+"/"+group+"/"+id) },
					})
				}
			})
		}, 390, 500)
	}
	first, second := newWindow("first"), newWindow("second")
	first.SetLocale("en")
	second.SetLocale("en")
	for _, target := range []struct {
		window *ui.Tester
		label  string
	}{{first, "View: left"}, {second, "View: right"}, {first, "View: right"}} {
		if err := target.window.Click(target.label); err != nil {
			t.Fatal(err)
		}
	}
	first.Frame()
	second.Frame()
	want := []string{"first/left/same-task", "second/right/same-task", "first/right/same-task"}
	if !slices.Equal(calls, want) || !first.Focused("View: right") || !second.Focused("View: right") {
		t.Fatalf("keyed groups or windows shared callback/focus state: got %v, want %v", calls, want)
	}
}

func TestTaskChecklistMotionSchedulesPaintNotRepeatedBuilds(t *testing.T) {
	state, reduced, hidden, mounted := status.StatusRunning, false, false, true
	builds, calls := 0, 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		ui.Column(c).Width(300).Hidden(hidden).Children(func() {
			if !mounted {
				return
			}
			c.Key("tasks")
			checklist.TaskChecklist(c, checklist.TaskChecklistOptions{
				Items:       []checklist.TaskChecklistItem{{ID: "task", Title: "Task", State: state}},
				ShowSummary: true, ReduceMotion: reduced, OnAction: func(string) { calls++ },
			})
		})
	}, 390, 400)
	before := builds
	pixels := slices.Clone(tt.Image().Pix)
	tt.Advance(time.Second)
	if builds != before || state != status.StatusRunning || calls != 0 {
		t.Fatalf("running paint rebuilt the view or changed host facts: builds %d -> %d, state %v, calls %d", before, builds, state, calls)
	}
	if slices.Equal(pixels, tt.Image().Pix) {
		t.Fatal("running checklist did not repaint its shared native spinner")
	}
	for _, mode := range []string{"local-reduced", "system-reduced", "hidden-parent", "hidden-window", "inactive-window", "settled-done"} {
		t.Run(mode, func(t *testing.T) {
			hidden, reduced, state = false, false, status.StatusRunning
			tt.SetWindowHidden(false)
			tt.SetWindowActive(true)
			tt.SetPreferences(ui.Preferences{})
			switch mode {
			case "local-reduced":
				reduced = true
			case "system-reduced":
				tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			case "hidden-parent":
				hidden = true
			case "hidden-window":
				tt.SetWindowHidden(true)
			case "inactive-window":
				tt.SetWindowActive(false)
			case "settled-done":
				state = status.StatusDone
			}
			tt.Frame()
			tt.Advance(time.Second)
			before := builds
			pixels := slices.Clone(tt.Image().Pix)
			tt.Advance(time.Second)
			moving := mode == "local-reduced" || mode == "system-reduced"
			if builds != before || tt.FramePending() || slices.Equal(pixels, tt.Image().Pix) == moving || calls != 0 {
				t.Fatalf("resting checklist kept working: builds %d -> %d, pending %t, calls %d", before, builds, tt.FramePending(), calls)
			}
		})
	}
	for _, mode := range []string{"hidden-parent", "unmounted"} {
		t.Run("resume/"+mode, func(t *testing.T) {
			state, hidden, mounted = status.StatusRunning, mode == "hidden-parent", mode != "unmounted"
			tt.Frame()
			tt.Advance(time.Second)
			before := builds
			pixels := slices.Clone(tt.Image().Pix)
			tt.Advance(time.Second)
			if builds != before || tt.FramePending() || !slices.Equal(pixels, tt.Image().Pix) {
				t.Fatal("unavailable checklist still repaints or rebuilds")
			}
			hidden, mounted = false, true
			tt.Frame()
			before = builds
			pixels = slices.Clone(tt.Image().Pix)
			tt.Advance(300 * time.Millisecond)
			if builds != before || slices.Equal(pixels, tt.Image().Pix) || calls != 0 {
				t.Fatal("visible running checklist did not resume paint independently of builds and actions")
			}
		})
	}
}

func TestTaskChecklistSummaryCountsOnlySuppliedExplicitDone(t *testing.T) {
	items := []checklist.TaskChecklistItem{
		{ID: "done", Title: "Done", State: status.StatusDone},
		{ID: "pending", Title: "Pending", State: status.StatusPending},
		{ID: "running", Title: "Running", State: status.StatusRunning},
		{ID: "failed", Title: "Failed", State: status.StatusFailed},
		{ID: "unknown", Title: "Unknown"},
		{ID: "unsupported", Title: "Unsupported", State: 255},
	}
	show := true
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(360).Children(func() {
			checklist.TaskChecklist(c, checklist.TaskChecklistOptions{Items: items, ShowSummary: show, ReduceMotion: true})
		})
	}, 390, 600)
	tt.SetLocale("en")
	if !tt.HasText("This list: 1 of 6 completed") {
		t.Fatal("summary did not distinguish explicit done from other supplied states")
	}
	show = false
	tt.Frame()
	if tt.HasText("This list: 1 of 6 completed") {
		t.Fatal("disabled summary was still constructed")
	}
	show, items = true, items[:1]
	tt.Frame()
	if !tt.HasText("This list: 1 of 1 completed") {
		t.Fatal("replacement retained a previous list's denominator")
	}
	items = items[:0]
	tt.Frame()
	if !tt.HasText("No checklist items supplied") || tt.HasText("This list: 0 of 0 completed") {
		t.Fatal("empty non-nil slice claimed completion")
	}
}

func TestTaskChecklistPressAcrossHostUpdates(t *testing.T) {
	for _, update := range []string{"reordered", "replaced", "action-removed", "action-restored", "callback-disabled", "callback-restored", "group-disabled"} {
		t.Run(update, func(t *testing.T) {
			items := []checklist.TaskChecklistItem{
				{ID: "first", Title: "First", ActionLabel: "View"},
				{ID: "second", Title: "Second", ActionLabel: "View"},
			}
			var calls []string
			current := func(id string) { calls = append(calls, "current:"+id) }
			action := func(id string) { calls = append(calls, "earlier:"+id) }
			disabled := false
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Width(360).Children(func() {
					c.Key("tasks")
					checklist.TaskChecklist(c, checklist.TaskChecklistOptions{
						Items: items, ReduceMotion: true, OnAction: action,
					}).Disabled(disabled)
					ui.Button(c, "After")
				})
			}, 390, 500)
			tt.SetLocale("en")
			r, ok := tt.Find("View: First")
			if !ok {
				t.Fatal("original action is missing")
			}
			x, y := r.X+r.W/2, r.Y+r.H/2
			tt.Press(x, y)
			action = current
			switch update {
			case "reordered":
				items = []checklist.TaskChecklistItem{items[1], items[0]}
			case "replaced":
				items[0].ID = "replacement"
			case "action-removed", "action-restored":
				items[0].ActionLabel = ""
			case "callback-disabled", "callback-restored":
				action = nil
			case "group-disabled":
				disabled = true
			}
			tt.Frame()
			switch update {
			case "callback-restored":
				action = current
			case "action-restored":
				items[0].ActionLabel = "View"
			}
			tt.Frame()
			tt.Release(x, y)
			if len(calls) != 0 {
				t.Fatalf("releasing a stale press dispatched %v", calls)
			}
			if update == "reordered" {
				if !tt.Focused("View: First") {
					t.Fatal("reordering lost the pressed row's focus")
				}
				tt.Key(0, ui.KeyEnter)
				if !slices.Equal(calls, []string{"current:first"}) {
					t.Fatalf("keyboard activation used the wrong ID or callback: %v", calls)
				}
			}
			if update == "callback-restored" || update == "action-restored" {
				if err := tt.Click("View: First"); err != nil {
					t.Fatal(err)
				}
				if !slices.Equal(calls, []string{"current:first"}) {
					t.Fatalf("fresh press after restoring the action dispatched %v", calls)
				}
			}
		})
	}
}
