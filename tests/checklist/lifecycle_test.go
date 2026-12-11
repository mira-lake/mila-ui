package checklist_test

import (
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/checklist"
	"github.com/mira-lake/mila-ui/ui/status"
)

func TestTaskChecklistReplacementRefreshesActionsWithoutReplacingFocus(t *testing.T) {
	items := []checklist.TaskChecklistItem{
		{ID: "first", Title: "First", Detail: "Earlier detail", ActionLabel: "View"},
		{ID: "second", Title: "Second", ActionLabel: "View"},
	}
	rev := ui.NewSignal(0)
	bump := func() { rev.Set(rev.Peek() + 1) }
	var calls []string
	action := ui.NewSignalFunc(func(id string) { calls = append(calls, "earlier:"+id) }, nil)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(360)).Children(func() {
			checklist.TaskChecklist(checklist.TaskChecklistOptions{
				ItemsFunc:    func() []checklist.TaskChecklistItem { rev.Get(); return items },
				ReduceMotion: true,
				OnActionFunc: action.Get,
			})
			ui.Button("After")
		})
	}, testkit.WithSize(390, 500))
	h.SetLocale("en")

	if err := h.Click("View: First"); err != nil {
		t.Fatal(err)
	}
	items = []checklist.TaskChecklistItem{
		{ID: "second", Title: "Second", Detail: "New detail", ActionLabel: "View"},
		{ID: "first", Title: "Updated first", ActionLabel: "Inspect"},
	}
	action.Set(func(id string) { calls = append(calls, "current:"+id) })
	bump()
	h.Frame()
	if !h.Focused("Inspect: Updated first") {
		t.Fatal("same-ID replacement lost focus when order, title and optional copy changed")
	}
	h.Key(0, ui.KeySpace)
	h.Frame()
	h.Frame()
	if want := []string{"earlier:first", "current:first"}; !slices.Equal(calls, want) {
		t.Fatalf("replacement or extra frames delivered stale/duplicate actions: got %v, want %v", calls, want)
	}
	marker := h.MustAccessByRole(ui.RoleStatus, "Updated first, Status unknown")
	if marker.Description != "" || marker.Focusable {
		t.Fatalf("replacement retained stale detail or interactive status: %+v", marker)
	}
	// In-place caller edits must be observed too; no immutable-snapshot contract.
	items[1].ActionLabel = ""
	bump()
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleButton, "Inspect: Updated first"); ok {
		t.Fatal("removing the action label retained its native button")
	}
	h.Key(0, ui.KeyEnter)
	h.ClickAt(ui.Point{X: marker.Bounds.X + 12, Y: marker.Bounds.Y + 12})
	if len(calls) != 2 {
		t.Fatalf("an absent action or read-only status activated: %v", calls)
	}
	action.Set(nil)
	h.Frame()
	btn := h.MustAccessByRole(ui.RoleButton, "View: Second")
	if !btn.Disabled {
		t.Fatalf("removing the callback retained an enabled action: %+v", btn)
	}
	h.ClickAt(ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2})
	h.Key(0, ui.KeyTab)
	if !h.Focused("After") || len(calls) != 2 {
		t.Fatalf("unavailable actions took focus or called an earlier callback: %v", calls)
	}
	items[0].ActionLabel = "Open"
	action.Set(func(id string) {
		calls = append(calls, "replacement:"+id)
		items = []checklist.TaskChecklistItem{{ID: "next", Title: "Next task"}}
		bump()
	})
	bump()
	h.Frame()
	if err := h.Click("Open: Second"); err != nil {
		t.Fatal(err)
	}
	h.Frame()
	if want := []string{"earlier:first", "current:first", "replacement:second"}; !slices.Equal(calls, want) || !h.HasText("Next task") {
		t.Fatalf("action-triggered snapshot replacement did not settle exactly once: got %v, want %v", calls, want)
	}
}

func TestTaskChecklistInheritsDisabledActions(t *testing.T) {
	for _, onChecklist := range []bool{false, true} {
		t.Run(map[bool]string{false: "ancestor", true: "returned-group"}[onChecklist], func(t *testing.T) {
			disabled := ui.NewSignal(true)
			calls := 0
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(300)).Children(func() {
					ui.Button("Before")
					ui.Column().Disabled(func() bool { return disabled.Get() && !onChecklist }).Children(func() {
						checklist.TaskChecklist(checklist.TaskChecklistOptions{
							Items:        []checklist.TaskChecklistItem{{ID: "task", Title: "Task", ActionLabel: "View"}},
							ReduceMotion: true,
							OnAction:     func(string) { calls++ },
						}).Disabled(func() bool { return disabled.Get() && onChecklist })
					})
					ui.Button("After")
				})
			}, testkit.WithSize(390, 400))
			h.SetLocale("en")
			btn := h.MustAccessByRole(ui.RoleButton, "View: Task")
			if !btn.Disabled {
				t.Fatalf("disabled parent did not reach the native action: %+v", btn)
			}
			h.Key(0, ui.KeyTab)
			h.Key(0, ui.KeyTab)
			if !h.Focused("After") {
				t.Fatal("disabled checklist inserted a Tab stop")
			}
			h.ClickAt(ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2})
			if calls != 0 {
				t.Fatal("disabled action delivered intent")
			}
			if err := h.Click("After"); err != nil {
				t.Fatal(err)
			}
			disabled.Set(false)
			h.Frame()
			h.Key(ui.Shift, ui.KeyTab)
			if !h.Focused("View: Task") {
				t.Fatal("re-enabled native action did not rejoin keyboard navigation")
			}
			h.Key(0, ui.KeyEnter)
			if calls != 1 {
				t.Fatalf("enabled action delivered %d callbacks, want 1", calls)
			}
		})
	}
}

func TestTaskChecklistGroupsAndWindowsKeepOriginalOwners(t *testing.T) {
	var calls []string
	newWindow := func(window string) *testkit.Harness {
		return testkit.New(t, func() {
			ui.Column().Style(s.Width(300)).Children(func() {
				for _, group := range []string{"left", "right"} {
					g := group
					checklist.TaskChecklist(checklist.TaskChecklistOptions{
						Title:        g,
						ReduceMotion: true,
						Items:        []checklist.TaskChecklistItem{{ID: "same-task", Title: g, ActionLabel: "View"}},
						OnAction:     func(id string) { calls = append(calls, window+"/"+g+"/"+id) },
					})
				}
			})
		}, testkit.WithSize(390, 500))
	}
	first, second := newWindow("first"), newWindow("second")
	first.SetLocale("en")
	second.SetLocale("en")
	for _, target := range []struct {
		window *testkit.Harness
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

func TestTaskChecklistMotionSchedulesPaintNotLayout(t *testing.T) {
	state := ui.NewSignal(status.StatusRunning)
	reduced := ui.NewSignal(false)
	hidden := ui.NewSignal(false)
	mounted := ui.NewSignal(true)
	calls := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(300)).Hidden(hidden).Children(func() {
			ui.Show(mounted, func() {
				checklist.TaskChecklist(checklist.TaskChecklistOptions{
					ItemsFunc: func() []checklist.TaskChecklistItem {
						return []checklist.TaskChecklistItem{{ID: "task", Title: "Task", State: state.Get()}}
					},
					ShowSummary:      true,
					ReduceMotionFunc: reduced.Get,
					OnAction:         func(string) { calls++ },
				})
			})
		})
	}, testkit.WithSize(390, 400))

	pixels := slices.Clone(h.Image().Pix)
	h.AssertBudget("running spinner paint", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
		h.Advance(time.Second)
	})
	if state.Peek() != status.StatusRunning || calls != 0 {
		t.Fatalf("running paint changed host facts: state=%v calls=%d", state.Peek(), calls)
	}
	if slices.Equal(pixels, h.Image().Pix) {
		t.Fatal("running checklist did not repaint its shared native spinner")
	}

	// Under MyGo 1.0 status.TaskMarker renders a static running glyph under
	// reduced motion, so every resting or reduced mode settles completely idle.
	for _, mode := range []string{"local-reduced", "system-reduced", "hidden-parent", "hidden-window", "inactive-window", "settled-done"} {
		t.Run(mode, func(t *testing.T) {
			hidden.Set(false)
			reduced.Set(false)
			state.Set(status.StatusRunning)
			h.SetWindowHidden(false)
			h.SetWindowActive(true)
			h.SetPreferences(ui.Preferences{})
			switch mode {
			case "local-reduced":
				reduced.Set(true)
			case "system-reduced":
				h.SetPreferences(ui.Preferences{ReduceMotion: true})
			case "hidden-parent":
				hidden.Set(true)
			case "hidden-window":
				h.SetWindowHidden(true)
			case "inactive-window":
				h.SetWindowActive(false)
			case "settled-done":
				state.Set(status.StatusDone)
			}
			h.Frame()
			h.Advance(time.Second)
			pixels := slices.Clone(h.Image().Pix)
			h.AssertBudget("resting "+mode, testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
				h.Advance(time.Second)
			})
			if motionPending(h) || !slices.Equal(pixels, h.Image().Pix) || calls != 0 {
				t.Fatalf("resting checklist (%s) kept working: frame=%t anim=%t timers=%d calls=%d", mode, h.FrameRequested(), h.Animating(), h.Timers(), calls)
			}
		})
	}

	for _, mode := range []string{"hidden-parent", "unmounted"} {
		t.Run("resume/"+mode, func(t *testing.T) {
			reduced.Set(false)
			h.SetWindowHidden(false)
			h.SetWindowActive(true)
			h.SetPreferences(ui.Preferences{})
			state.Set(status.StatusRunning)
			hidden.Set(mode == "hidden-parent")
			mounted.Set(mode != "unmounted")
			h.Frame()
			h.Advance(time.Second)
			pixels := slices.Clone(h.Image().Pix)
			h.AssertBudget("unavailable "+mode, testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
				h.Advance(time.Second)
			})
			if motionPending(h) || !slices.Equal(pixels, h.Image().Pix) {
				t.Fatal("unavailable checklist still repaints or keeps timers")
			}
			hidden.Set(false)
			mounted.Set(true)
			h.Frame()
			pixels = slices.Clone(h.Image().Pix)
			h.AssertBudget("resumed "+mode, testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
				h.Advance(300 * time.Millisecond)
			})
			if slices.Equal(pixels, h.Image().Pix) || calls != 0 {
				t.Fatal("visible running checklist did not resume paint independently of layout and actions")
			}
		})
	}
}

func TestTaskChecklistSummaryCountsOnlySuppliedExplicitDone(t *testing.T) {
	items := ui.NewSignalFunc([]checklist.TaskChecklistItem{
		{ID: "done", Title: "Done", State: status.StatusDone},
		{ID: "pending", Title: "Pending", State: status.StatusPending},
		{ID: "running", Title: "Running", State: status.StatusRunning},
		{ID: "failed", Title: "Failed", State: status.StatusFailed},
		{ID: "unknown", Title: "Unknown"},
		{ID: "unsupported", Title: "Unsupported", State: 255},
	}, nil)
	show := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(360)).Children(func() {
			checklist.TaskChecklist(checklist.TaskChecklistOptions{
				ItemsFunc:       items.Get,
				ShowSummaryFunc: show.Get,
				ReduceMotion:    true,
			})
		})
	}, testkit.WithSize(390, 600))
	h.SetLocale("en")
	if !h.HasText("This list: 1 of 6 completed") {
		t.Fatal("summary did not distinguish explicit done from other supplied states")
	}
	show.Set(false)
	h.Frame()
	if h.HasText("This list: 1 of 6 completed") {
		t.Fatal("disabled summary was still constructed")
	}
	show.Set(true)
	items.Set(items.Peek()[:1])
	h.Frame()
	if !h.HasText("This list: 1 of 1 completed") {
		t.Fatal("replacement retained a previous list's denominator")
	}
	items.Set(items.Peek()[:0])
	h.Frame()
	if !h.HasText("No checklist items supplied") || h.HasText("This list: 0 of 0 completed") {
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
			rev := ui.NewSignal(0)
			bump := func() { rev.Set(rev.Peek() + 1) }
			var calls []string
			current := func(id string) { calls = append(calls, "current:"+id) }
			action := ui.NewSignalFunc(func(id string) { calls = append(calls, "earlier:"+id) }, nil)
			disabled := ui.NewSignal(false)

			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(360)).Children(func() {
					checklist.TaskChecklist(checklist.TaskChecklistOptions{
						ItemsFunc:    func() []checklist.TaskChecklistItem { rev.Get(); return items },
						ReduceMotion: true,
						OnActionFunc: action.Get,
					}).Disabled(disabled)
					ui.Button("After")
				})
			}, testkit.WithSize(390, 500))
			h.SetLocale("en")
			r := h.MustFind("View: First")
			pt := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
			h.Press(pt, 0)
			action.Set(current)
			switch update {
			case "reordered":
				items = []checklist.TaskChecklistItem{items[1], items[0]}
			case "replaced":
				items[0].ID = "replacement"
			case "action-removed", "action-restored":
				items[0].ActionLabel = ""
			case "callback-disabled", "callback-restored":
				action.Set(nil)
			case "group-disabled":
				disabled.Set(true)
			}
			bump()
			h.Frame()
			switch update {
			case "callback-restored":
				action.Set(current)
			case "action-restored":
				items[0].ActionLabel = "View"
				bump()
			}
			h.Frame()
			h.Release(pt)
			if len(calls) != 0 {
				t.Fatalf("releasing a stale press dispatched %v", calls)
			}
			if update == "reordered" {
				if !h.Focused("View: First") {
					t.Fatal("reordering lost the pressed row's focus")
				}
				h.Key(0, ui.KeyEnter)
				if !slices.Equal(calls, []string{"current:first"}) {
					t.Fatalf("keyboard activation used the wrong ID or callback: %v", calls)
				}
			}
			if update == "callback-restored" || update == "action-restored" {
				if err := h.Click("View: First"); err != nil {
					t.Fatal(err)
				}
				if !slices.Equal(calls, []string{"current:first"}) {
					t.Fatalf("fresh press after restoring the action dispatched %v", calls)
				}
			}
		})
	}
}
