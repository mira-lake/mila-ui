package taskmonitor_test

import (
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/taskmonitor"
)

type taskSurface struct {
	name string
	view func(*taskmonitor.State, func() []taskmonitor.Task, taskmonitor.Options) ui.Element
}

var taskSurfaces = []taskSurface{
	{"Panel", taskmonitor.Panel[func() []taskmonitor.Task]},
	{"Popover", taskmonitor.Popover[func() []taskmonitor.Task]},
}

type taskActionHost struct {
	taskmonitor.Options
	state    taskmonitor.State
	rawTasks []taskmonitor.Task

	disabled *ui.Signal[bool]
	hidden   *ui.Signal[bool]
	tasks    *ui.Signal[[]taskmonitor.Task]
}

func (h *taskActionHost) recordActions(calls *[]string) {
	h.OnOpen = func(id string) { *calls = append(*calls, "open/"+id) }
	h.OnStop = func(id string) { *calls = append(*calls, "stop/"+id) }
	h.OnDismiss = func(id string) { *calls = append(*calls, "dismiss/"+id) }
	h.OnClearFinished = func() { *calls = append(*calls, "clear") }
}

func (h *taskActionHost) mount(t *testing.T, surface taskSurface) *ui.Tester {
	t.Helper()
	h.Title = prop.Str("Jobs")
	h.disabled = ui.NewSignal(false)
	h.hidden = ui.NewSignal(false)
	h.tasks = ui.NewSignalFunc(h.rawTasks, nil)
	tt := testkit.New(t, func() {
		parent := ui.Column().Style(s.Size(s.Fill))
		parent.Children(func() { surface.view(&h.state, h.tasks.Get, h.Options) })
		parent.Disabled(h.disabled).Hidden(h.hidden)
	}, testkit.WithSize(640, 500), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	if surface.name == "Popover" {
		if err := tt.Click("Jobs"); err != nil {
			t.Fatal(err)
		}
	}
	tt.Advance(time.Second)
	return tt.Tester
}

func pressTaskAction(t *testing.T, tt *ui.Tester, label string) func() {
	t.Helper()
	button, ok := tt.AccessByRole(ui.RoleButton, label)
	if !ok || button.Disabled || button.Bounds.H <= 0 {
		t.Fatalf("missing enabled button %q: %+v", label, button)
	}
	x, y := button.Bounds.X+button.Bounds.W/2, button.Bounds.Y+button.Bounds.H/2
	tt.MoveTo(ui.Point{X: x, Y: y})
	tt.Press(ui.Point{X: x, Y: y}, 0)
	return func() { tt.Release(ui.Point{X: x, Y: y}) }
}

func TestTaskActionChecksCurrentTask(t *testing.T) {
	const open, stop, dismiss = "View output: Build", "Stop task: Build", "Dismiss task: Build"
	for _, surface := range taskSurfaces {
		t.Run(surface.name, func(t *testing.T) {
			for _, tc := range []struct {
				name    string
				button  string
				status  taskmonitor.TaskStatus
				edit    func([]taskmonitor.Task)
				rebuild bool
				want    string
			}{
				{name: "stable", button: stop, want: "stop/build"},
				{name: "reordered", button: stop, edit: func(tasks []taskmonitor.Task) { tasks[1], tasks[2] = tasks[2], tasks[1] }, want: "stop/build"},
				{name: "waiting", button: stop, edit: func(tasks []taskmonitor.Task) { tasks[1].Status = taskmonitor.TaskWaiting }, want: "stop/build"},
				{name: "finished", button: stop, edit: func(tasks []taskmonitor.Task) { tasks[1].Status = taskmonitor.TaskCompleted }},
				{name: "cannot stop", button: stop, edit: func(tasks []taskmonitor.Task) { tasks[1].CanStop = false }},
				{name: "new duplicate", button: stop, edit: func(tasks []taskmonitor.Task) { tasks[0].ID = "build"; tasks[1].CanStop = false }},
				{name: "replaced", button: stop, edit: func(tasks []taskmonitor.Task) { tasks[1].ID = "test" }},
				{name: "rebuilt finished", button: stop, edit: func(tasks []taskmonitor.Task) { tasks[1].Status = taskmonitor.TaskCompleted }, rebuild: true},
				{name: "open after completion", button: open, edit: func(tasks []taskmonitor.Task) { tasks[1].Status = taskmonitor.TaskCompleted }, want: "open/build"},
				{name: "cannot open", button: open, edit: func(tasks []taskmonitor.Task) { tasks[1].CanOpen = false }},
				{name: "dismiss canceled", button: dismiss, status: taskmonitor.TaskFailed, edit: func(tasks []taskmonitor.Task) { tasks[1].Status = taskmonitor.TaskCanceled }, want: "dismiss/build"},
				{name: "retried", button: dismiss, status: taskmonitor.TaskFailed, edit: func(tasks []taskmonitor.Task) { tasks[1].Status = taskmonitor.TaskRunning }},
				{name: "cannot dismiss", button: dismiss, status: taskmonitor.TaskCompleted, edit: func(tasks []taskmonitor.Task) { tasks[1].CanDismiss = false }},
			} {
				t.Run(tc.name, func(t *testing.T) {
					h := taskActionHost{}
					h.rawTasks = []taskmonitor.Task{
						{ID: "other", Title: "Other", Status: taskmonitor.TaskRunning, CanStop: true},
						{ID: "build", Title: "Build", Status: tc.status, CanOpen: true, CanStop: true, CanDismiss: true},
						{ID: "lint", Title: "Lint", Status: taskmonitor.TaskRunning, CanStop: true},
					}
					var calls []string
					h.recordActions(&calls)
					expectedTasks := slices.Clone(h.rawTasks)
					tt := h.mount(t, surface)
					release := pressTaskAction(t, tt, tc.button)
					if tc.edit != nil {
						tc.edit(expectedTasks)
						tc.edit(h.rawTasks)
					}
					if tc.rebuild {
						h.tasks.Set(h.rawTasks)
						tt.Frame()
						tt.Frame()
						if _, ok := tt.AccessByRole(ui.RoleButton, tc.button); ok {
							t.Fatalf("rebuilt row still offers %q", tc.button)
						}
					}
					release()
					var want []string
					if tc.want != "" {
						want = []string{tc.want}
					}
					if !slices.Equal(calls, want) {
						t.Errorf("calls = %v, want %v", calls, want)
					}
					if !slices.Equal(h.rawTasks, expectedTasks) {
						t.Errorf("host tasks = %+v, want %+v", h.rawTasks, expectedTasks)
					}
				})
			}
		})
	}
}

func TestOpenUsesSelectedOccurrence(t *testing.T) {
	for _, surface := range taskSurfaces {
		t.Run(surface.name, func(t *testing.T) {
			h := taskActionHost{}
			h.rawTasks = []taskmonitor.Task{
				{Title: "Archive", Status: taskmonitor.TaskCompleted, CanOpen: true},
				{Title: "Build", Status: taskmonitor.TaskRunning, CanOpen: true},
			}
			var calls []string
			h.OnOpen = func(id string) { calls = append(calls, "open/"+id) }
			tt := h.mount(t, surface)
			release := pressTaskAction(t, tt, "View output: Archive")
			h.rawTasks[1].CanOpen = false
			h.tasks.Set(h.rawTasks)
			release()
			if !slices.Equal(calls, []string{"open/"}) {
				t.Fatalf("opening the second anonymous row used %v", calls)
			}
			release = pressTaskAction(t, tt, "View output: Archive")

			h.rawTasks[0].CanOpen = false
			h.rawTasks[1].CanOpen = true
			h.tasks.Set(h.rawTasks)
			release()
			if len(calls) != 1 {
				t.Fatalf("opening the unavailable occurrence used %v", calls)
			}

			h.rawTasks[1].Status = taskmonitor.TaskCompleted
			h.tasks.Set(h.rawTasks)
			tt.Frame()
			release = pressTaskAction(t, tt, "View output: Build")
			h.rawTasks[0], h.rawTasks[1] = h.rawTasks[1], h.rawTasks[0]
			h.tasks.Set(h.rawTasks)
			release()
			if h.rawTasks[1].Title != "Archive" || len(calls) != 1 {
				t.Fatalf("opening the second occurrence after a same-status swap used %v", calls)
			}
		})
	}
}

func TestHeldStopDoesNotFollowAnotherTaskWithTheSameID(t *testing.T) {
	for _, surface := range taskSurfaces {
		t.Run(surface.name, func(t *testing.T) {
			for _, timing := range []string{"on release", "already rebuilt"} {
				t.Run(timing, func(t *testing.T) {
					h := taskActionHost{}
					h.rawTasks = []taskmonitor.Task{
						{ID: "build", Title: "Build", CanStop: true},
						{ID: "build", Title: "Build docs", CanStop: true},
					}
					var calls []string
					h.OnStop = func(id string) { calls = append(calls, id) }
					tt := h.mount(t, surface)
					slot, ok := tt.AccessByRole(ui.RoleListItem, "Build, Command, Running")
					if !ok {
						t.Fatal("missing first running row")
					}
					release := pressTaskAction(t, tt, "Stop task: Build")
					h.rawTasks[0].Status = taskmonitor.TaskCompleted
					h.tasks.Set(h.rawTasks)
					if timing == "already rebuilt" {
						tt.Frame()
						tt.Frame()
					}
					release()
					if len(calls) != 0 {
						t.Fatalf("releasing Stop for the completed occurrence stopped %v", calls)
					}
					next, ok := tt.AccessByRole(ui.RoleListItem, "Build docs, Command, Running")
					if !ok || next.Bounds.Y != slot.Bounds.Y {
						t.Fatal("the remaining running task did not move into the pressed row")
					}
					pressTaskAction(t, tt, "Stop task: Build docs")()
					if !slices.Equal(calls, []string{"build"}) {
						t.Fatalf("pressing the remaining Stop action stopped %v", calls)
					}
				})
			}
		})
	}
}

func TestHeldTaskActionRejectsSameStatusSwap(t *testing.T) {
	for _, surface := range taskSurfaces {
		t.Run(surface.name, func(t *testing.T) {
			for _, identity := range []struct{ name, id string }{
				{"duplicate", "shared"}, {"anonymous", ""},
			} {
				t.Run(identity.name, func(t *testing.T) {
					for _, action := range []struct {
						name, label string
						status      taskmonitor.TaskStatus
					}{
						{"open", "View output: ", taskmonitor.TaskRunning},
						{"stop", "Stop task: ", taskmonitor.TaskRunning},
						{"dismiss", "Dismiss task: ", taskmonitor.TaskFailed},
					} {
						t.Run(action.name, func(t *testing.T) {
							h := taskActionHost{}
							first := taskmonitor.Task{
								ID: identity.id, Title: "Build", Status: action.status,
								CanOpen: true, CanStop: true, CanDismiss: true,
							}
							second := first
							second.Title = "Docs"
							h.rawTasks = []taskmonitor.Task{first, second}
							var calls []string
							h.recordActions(&calls)
							tt := h.mount(t, surface)
							release := pressTaskAction(t, tt, action.label+first.Title)
							h.rawTasks[0], h.rawTasks[1] = h.rawTasks[1], h.rawTasks[0]
							h.tasks.Set(h.rawTasks)
							tt.Frame()
							release()
							if len(calls) != 0 {
								t.Fatalf("held action activated the replacement: %v", calls)
							}
							pressTaskAction(t, tt, action.label+second.Title)()
							if !slices.Equal(calls, []string{action.name + "/" + identity.id}) {
								t.Fatalf("a fresh press should activate the current task, got %v", calls)
							}
						})
					}
				})
			}
		})
	}
}

func TestAnonymousTaskActionsDistinguishEligibility(t *testing.T) {
	for _, surface := range taskSurfaces {
		t.Run(surface.name, func(t *testing.T) {
			h := taskActionHost{}
			h.rawTasks = []taskmonitor.Task{
				{Title: "Build", Elapsed: "12s", CanOpen: true, CanStop: true},
				{Title: "Build", Elapsed: "3s", CanOpen: true},
			}
			var calls []string
			h.recordActions(&calls)
			tt := h.mount(t, surface)
			release := pressTaskAction(t, tt, "Stop task: Build")
			h.rawTasks[0].Elapsed = "13s"
			h.tasks.Set(h.rawTasks)
			tt.Frame()
			release()
			if !slices.Equal(calls, []string{"stop/"}) {
				t.Fatalf("Stop for the eligible anonymous task dispatched %v", calls)
			}
		})
	}
}

func TestIndistinguishableTasksOmitRowActions(t *testing.T) {
	for _, surface := range taskSurfaces {
		t.Run(surface.name, func(t *testing.T) {
			for _, identity := range []struct{ name, id string }{
				{"duplicate", "shared"}, {"anonymous", ""},
			} {
				t.Run(identity.name, func(t *testing.T) {
					h := taskActionHost{}
					running := taskmonitor.Task{
						ID: identity.id, Title: "Build", Elapsed: "12s",
						CanOpen: true, CanStop: true, CanDismiss: true,
					}
					failed := running
					failed.Status = taskmonitor.TaskFailed
					h.rawTasks = []taskmonitor.Task{running, running, failed, failed}
					h.rawTasks[1].Elapsed = "3s"
					h.rawTasks[3].Elapsed = "3s"
					var calls []string
					h.recordActions(&calls)
					tt := h.mount(t, surface)
					if _, ok := tt.AccessByRole(ui.RoleListItem, "Build, Command, Running"); !ok {
						t.Fatal("missing running tasks")
					}
					if _, ok := tt.AccessByRole(ui.RoleListItem, "Build, Command, Failed"); !ok {
						t.Fatal("missing failed tasks")
					}
					for _, name := range []string{"View output: Build", "Stop task: Build", "Dismiss task: Build"} {
						if _, ok := tt.AccessByRole(ui.RoleButton, name); ok {
							t.Errorf("indistinguishable tasks offered %q", name)
						}
					}
				})
			}
		})
	}
}

func TestClearChecksCurrentFinishedTasks(t *testing.T) {
	for _, surface := range taskSurfaces {
		t.Run(surface.name, func(t *testing.T) {
			for _, tc := range []struct {
				name   string
				status taskmonitor.TaskStatus
				want   int
			}{
				{"none finished", taskmonitor.TaskWaiting, 0},
				{"different task finished", taskmonitor.TaskFailed, 1},
			} {
				t.Run(tc.name, func(t *testing.T) {
					h := taskActionHost{}
					h.rawTasks = []taskmonitor.Task{
						{ID: "docs", Title: "Docs", Status: taskmonitor.TaskCompleted},
						{ID: "build", Title: "Build", Status: taskmonitor.TaskRunning},
					}
					calls := 0
					h.OnClearFinished = func() { calls++ }
					tt := h.mount(t, surface)
					release := pressTaskAction(t, tt, "Clear finished")

					h.rawTasks[0].Status = taskmonitor.TaskRunning
					h.rawTasks[1].Status = tc.status
					h.tasks.Set(h.rawTasks)
					release()
					if calls != tc.want {
						t.Errorf("clear calls = %d, want %d", calls, tc.want)
					}
				})
			}
		})
	}
}

func TestTaskActionWithUnavailableOwner(t *testing.T) {
	for _, surface := range taskSurfaces {
		t.Run(surface.name, func(t *testing.T) {
			for _, change := range []string{"closed", "disabled", "hidden", "eligibility revoked"} {
				t.Run(change, func(t *testing.T) {
					h := taskActionHost{}
					h.rawTasks = []taskmonitor.Task{{ID: "build", Title: "Build", CanStop: true}}
					var calls []string
					h.OnStop = func(id string) { calls = append(calls, id) }
					tt := h.mount(t, surface)
					const action = "Stop task: Build"
					release := pressTaskAction(t, tt, action)
					release()
					if !slices.Equal(calls, []string{"build"}) {
						t.Fatalf("enabled Stop calls = %v", calls)
					}
					release = pressTaskAction(t, tt, action)
					switch change {
					case "closed":
						if surface.name == "Panel" {
							h.state.SetExpanded(false)
						} else {
							h.state.Dismiss()
						}
					case "disabled":
						h.disabled.Set(true)
					case "hidden":
						h.hidden.Set(true)
						tt.Frame()
					case "eligibility revoked":
						h.rawTasks[0].CanStop = false
						h.tasks.Set(h.rawTasks)
						tt.Frame()
					}
					release()
					if change == "closed" && ((surface.name == "Popover" && h.state.Open()) || (surface.name == "Panel" && h.state.Expanded())) {
						t.Fatal("the host did not finish closing the surface")
					}
					if button, ok := tt.AccessByRole(ui.RoleButton, action); ok && !button.Disabled {
						t.Fatalf("Stop is still available after %s", change)
					}
					if len(calls) != 1 {
						t.Errorf("unavailable Stop made additional calls: %v", calls)
					}
				})
			}
		})
	}
}

func TestKeyboardTaskActionChecksCurrentTask(t *testing.T) {
	for _, surface := range taskSurfaces {
		t.Run(surface.name, func(t *testing.T) {
			for _, tc := range []struct {
				label  string
				key    ui.Key
				status taskmonitor.TaskStatus
				want   string
			}{
				{"View output: Build", ui.KeyEnter, taskmonitor.TaskRunning, "open/build"},
				{"Stop task: Build", ui.KeySpace, taskmonitor.TaskRunning, "stop/build"},
				{"Dismiss task: Build", ui.KeyEnter, taskmonitor.TaskFailed, "dismiss/build"},
				{"Clear finished", ui.KeySpace, taskmonitor.TaskCompleted, "clear"},
			} {
				t.Run(tc.label, func(t *testing.T) {
					h := taskActionHost{}
					h.rawTasks = []taskmonitor.Task{{ID: "build", Title: "Build", Status: tc.status, CanOpen: true, CanStop: true, CanDismiss: true}}
					var calls []string
					h.recordActions(&calls)
					tt := h.mount(t, surface)
					for i := 0; i < 8 && !tt.Focused(tc.label); i++ {
						tt.Key(0, ui.KeyTab)
					}
					if !tt.Focused(tc.label) {
						t.Fatal("Tab did not reach the action")
					}
					tt.Key(0, tc.key)
					if !tt.Focused(tc.label) || !slices.Equal(calls, []string{tc.want}) {
						t.Fatalf("focused activation used calls=%v", calls)
					}

					h.rawTasks[0] = taskmonitor.Task{ID: "build", Title: "Build", Status: taskmonitor.TaskWaiting}
					h.tasks.Set(h.rawTasks)
					tt.Key(0, tc.key)
					if len(calls) != 1 {
						t.Fatalf("activation after revocation used calls=%v", calls)
					}
				})
			}
		})
	}
}

func TestStopDoesNotFollowNextTask(t *testing.T) {
	h := &taskActionHost{rawTasks: []taskmonitor.Task{{ID: "a", Title: "Build", Status: taskmonitor.TaskRunning, CanStop: true}, {ID: "b", Title: "Lint", Status: taskmonitor.TaskRunning, CanStop: true}}}
	var calls []string
	h.OnStop = func(id string) {
		calls = append(calls, id)
		next := slices.Clone(h.tasks.Peek())
		next[0].Status = taskmonitor.TaskCompleted
		next[0], next[1] = next[1], next[0]
		h.tasks.Set(next)
	}
	tt := h.mount(t, taskSurfaces[1])
	b, ok := tt.AccessByRole(ui.RoleButton, "Stop task: Build")
	if !ok {
		t.Fatal("missing stop")
	}
	p := b.Bounds.Center()
	tt.MoveTo(p)
	tt.ClickAt(p)
	tt.Advance(50 * time.Millisecond)
	if next, ok := tt.AccessByRole(ui.RoleButton, "Stop task: Lint"); !ok || next.Bounds.Contains(p) {
		t.Fatal("the next stop moved under the stationary pointer")
	}
	// Leaving releases the order. A native repeat must still be guarded.
	tt.MoveTo(ui.Point{})
	tt.Frame()
	tt.MoveTo(p)
	if next, ok := tt.AccessByRole(ui.RoleButton, "Stop task: Lint"); !ok || next.Bounds.Center() != p {
		t.Fatalf("second target did not move under pointer: %v, %v", p, next.Bounds)
	}
	tt.ClickCount(p, 2)
	if !slices.Equal(calls, []string{"a"}) {
		t.Fatalf("stopped %v", calls)
	}
}

func TestUnknownStatusClearsAction(t *testing.T) {
	h := &taskActionHost{rawTasks: []taskmonitor.Task{{ID: "a", Title: "Build", Status: taskmonitor.TaskUnknown, CanOpen: true}}}
	h.OnOpen = func(string) {}
	tt := h.mount(t, taskSurfaces[1])
	b, ok := tt.AccessByRole(ui.RoleButton, "View output: Build")
	if !ok {
		t.Fatal("missing output")
	}
	tt.MoveTo(b.Bounds.Center())
	tt.Advance(time.Second)
	if r, ok := tt.Find("Status unknown"); !ok || r.X+r.W > b.Bounds.X {
		t.Fatalf("status %v overlaps action %v", r, b.Bounds)
	}
}

func TestTaskDismissReplacementClick(t *testing.T) {
	for _, stop := range []bool{true, false} {
		h := &taskActionHost{rawTasks: []taskmonitor.Task{
			{ID: "a", Title: "A", Status: taskmonitor.TaskCompleted, CanDismiss: true},
			{ID: "b", Title: "B", Status: taskmonitor.TaskCompleted, CanDismiss: true},
		}}
		label := "Dismiss task: A"
		if stop {
			h.rawTasks[0].Status = taskmonitor.TaskRunning
			h.rawTasks[0].CanStop = true
			label = "Stop task: A"
		}
		var calls []string
		h.OnStop = func(id string) {
			calls = append(calls, "stop/"+id)
			next := slices.Clone(h.tasks.Peek())
			next[0].Status = taskmonitor.TaskCompleted
			h.tasks.Set(next)
		}
		h.OnDismiss = func(id string) { calls = append(calls, "dismiss/"+id); h.tasks.Set(h.tasks.Peek()[1:]) }
		tt := h.mount(t, taskSurfaces[0])
		b, ok := tt.AccessByRole(ui.RoleButton, label)
		if !ok {
			t.Fatal(label)
		}
		p := b.Bounds.Center()
		tt.MoveTo(p)
		tt.ClickAt(p)
		tt.Advance(60 * time.Millisecond)
		tt.ClickCount(p, 2)
		if len(calls) != 1 {
			t.Errorf("first action %s triggered %v", label, calls)
			continue
		}
		tt.ClickAt(p)
		if len(calls) != 2 {
			t.Error("independent click was swallowed")
		}
	}
}

func TestTaskActionAfterPostedChange(t *testing.T) {
	for _, action := range []string{"Stop", "Dismiss"} {
		t.Run(action, func(t *testing.T) {
			h := &taskActionHost{rawTasks: []taskmonitor.Task{{ID: "a", Title: "A"}, {ID: "b", Title: "B"}}}
			var calls []string
			remove := func(id string) {
				calls = append(calls, id)
				next := h.tasks.Peek()[1:]
				ui.Current().Post(func() { h.tasks.Set(next) })
			}
			h.OnStop, h.OnDismiss = remove, remove
			for i := range h.rawTasks {
				task := &h.rawTasks[i]
				if action == "Stop" {
					task.Status = taskmonitor.TaskRunning
					task.CanStop = true
				} else {
					task.Status = taskmonitor.TaskCompleted
					task.CanDismiss = true
				}
			}
			tt := h.mount(t, taskSurfaces[0])
			b, ok := tt.AccessByRole(ui.RoleButton, action+" task: A")
			if !ok {
				t.Fatal("missing first action")
			}
			p := b.Bounds.Center()
			tt.MoveTo(p)
			tt.ClickAt(p)
			tt.Advance(60 * time.Millisecond)
			if next, ok := tt.AccessByRole(ui.RoleButton, action+" task: B"); !ok || !next.Bounds.Contains(p) {
				t.Fatal("next action did not replace the first")
			}
			tt.ClickCount(p, 2)
			if !slices.Equal(calls, []string{"a"}) {
				t.Fatalf("calls=%v", calls)
			}
		})
	}
}

func TestStopReplacementRequiresPointerMovement(t *testing.T) {
	h := taskActionHost{rawTasks: []taskmonitor.Task{
		{ID: "a", Title: "Build", Status: taskmonitor.TaskRunning, CanStop: true},
		{ID: "b", Title: "Lint", Status: taskmonitor.TaskRunning, CanStop: true},
	}}
	var calls []string
	h.OnStop = func(id string) {
		calls = append(calls, id)
		h.tasks.Set(h.rawTasks[1:])
	}
	tt := h.mount(t, taskSurfaces[0])
	b, ok := tt.AccessByRole(ui.RoleButton, "Stop task: Build")
	if !ok {
		t.Fatal("missing stop")
	}
	p := b.Bounds.Center()
	tt.MoveTo(p)
	tt.ClickAt(p)
	tt.Advance(time.Second)
	tt.ClickAt(p)
	if !slices.Equal(calls, []string{"a"}) {
		t.Fatalf("stopped %v", calls)
	}
	tt.MoveTo(ui.Point{})
	tt.MoveTo(p)
	tt.ClickAt(p)
	if !slices.Equal(calls, []string{"a", "b"}) {
		t.Fatalf("fresh click stopped %v", calls)
	}
}

func TestPopoverClearKeepsFooter(t *testing.T) {
	h := taskActionHost{rawTasks: []taskmonitor.Task{
		{ID: "a", Title: "Build", Status: taskmonitor.TaskRunning, CanStop: true},
		{ID: "b", Title: "Lint", Status: taskmonitor.TaskCompleted},
	}}
	h.OnStop = func(string) {}
	h.OnClearFinished = func() { h.tasks.Set(h.rawTasks[:1]) }
	tt := h.mount(t, taskSurfaces[1])
	if err := tt.Click("Clear finished"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if b, ok := tt.AccessByRole(ui.RoleButton, "Clear finished"); !ok || !b.Disabled {
		t.Fatal("clear must leave its footer disabled until the popup closes")
	}
	if !tt.Focused("Close background tasks") {
		t.Error("clear lost focus inside the popup")
	}
	// The scroll area can also take a Tab stop.
	for range 2 {
		tt.Key(0, ui.KeyTab)
		if tt.Focused("Stop task: Build") {
			break
		}
		if tt.Focused("Jobs") {
			t.Fatal("Tab escaped the popup")
		}
	}
	if !tt.Focused("Stop task: Build") {
		t.Error("Tab did not reach the remaining task")
	}
	tt.Key(0, ui.KeyEscape)
	if h.state.Open() || !tt.Focused("Jobs") {
		t.Error("Escape did not return to the trigger")
	}
}

func TestPopoverKeyboardCannotStopScrolledOutTask(t *testing.T) {
	h := taskActionHost{}
	for _, id := range []string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J"} {
		h.rawTasks = append(h.rawTasks, taskmonitor.Task{ID: id, Title: id, Status: taskmonitor.TaskRunning, CanStop: true})
	}
	var calls []string
	h.OnStop = func(id string) { calls = append(calls, id) }
	tt := h.mount(t, taskSurfaces[1])
	if err := tt.Focus("Stop task: A"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	tt.Advance(time.Second)
	tt.Key(0, ui.KeyEnter)
	if len(calls) != 0 {
		t.Fatalf("stopped %v after scrolling", calls)
	}
}

func TestStopButtonEdgeClearsPanelScrollbar(t *testing.T) {
	h := taskActionHost{}
	for _, id := range []string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J"} {
		h.rawTasks = append(h.rawTasks, taskmonitor.Task{ID: id, Title: id, Status: taskmonitor.TaskRunning, CanStop: true})
	}
	var stopped string
	h.OnStop = func(id string) { stopped = id }
	tt := h.mount(t, taskSurfaces[0])
	b, ok := tt.AccessByRole(ui.RoleButton, "Stop task: B")
	if !ok {
		t.Fatal("missing second stop")
	}
	p := ui.Point{X: b.Bounds.X + b.Bounds.W - 1, Y: b.Bounds.Center().Y}
	tt.MoveTo(p)
	tt.ClickAt(p)
	if stopped != "B" {
		t.Fatalf("button edge stopped %q", stopped)
	}
}

func TestStopKeepsRowsUnderPointer(t *testing.T) {
	for _, other := range []taskmonitor.Task{
		{ID: "b", Title: "Lint", Status: taskmonitor.TaskFailed, CanDismiss: true},
		{ID: "b", Title: "Lint", Status: taskmonitor.TaskUnknown, CanOpen: true},
		{ID: "b", Title: "Lint", Status: taskmonitor.TaskRunning, CanStop: true},
	} {
		h := taskActionHost{rawTasks: []taskmonitor.Task{
			{ID: "a", Title: "Build", CanStop: true},
			other,
		}}
		var calls []string
		h.recordActions(&calls)
		h.OnStop = func(id string) {
			calls = append(calls, id)
			h.rawTasks[0].Status = taskmonitor.TaskCanceled
			h.tasks.Set(h.rawTasks)
		}
		tt := h.mount(t, taskSurfaces[0])
		b, _ := tt.AccessByRole(ui.RoleButton, "Stop task: Build")
		p := b.Bounds.Center()
		tt.MoveTo(p)
		tt.ClickAt(p)
		tt.Advance(time.Second)
		p.X++
		tt.MoveTo(p)
		tt.ClickAt(p)
		if !slices.Equal(calls, []string{"a"}) {
			t.Errorf("replacement status %v: calls=%v", other.Status, calls)
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "Stop task: Build"); ok {
			t.Fatal("stop still available after cancellation")
		}
		h.tasks.Set(append([]taskmonitor.Task{{ID: "c", Title: "New"}}, h.rawTasks...))
		tt.Frame()
		build, _ := tt.Find("Build")
		lint, _ := tt.Find("Lint")
		added, ok := tt.Find("New")
		if !ok || !(build.Y < lint.Y && lint.Y < added.Y) {
			t.Errorf("expected existing order then new task, got %v %v %v", build, lint, added)
		}
		tt.MoveTo(ui.Point{})
		tt.Frame()
		build, _ = tt.Find("Build")
		added, _ = tt.Find("New")
		if added.Y >= build.Y {
			t.Fatal("leaving list did not restore priority order")
		}
	}
}

func TestStopAfterWheelUsesVisibleTask(t *testing.T) {
	h := taskActionHost{}
	for _, id := range []string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J"} {
		h.rawTasks = append(h.rawTasks, taskmonitor.Task{ID: id, Title: id, CanStop: true})
	}
	var calls []string
	h.OnStop = func(id string) {
		calls = append(calls, id)
		h.rawTasks[0].Status = taskmonitor.TaskCanceled
		h.tasks.Set(h.rawTasks)
	}
	tt := h.mount(t, taskSurfaces[0])
	b, _ := tt.AccessByRole(ui.RoleButton, "Stop task: A")
	p := b.Bounds.Center()
	tt.MoveTo(p)
	tt.ClickAt(p)
	tt.Advance(time.Second)
	tt.Scroll(p, 0, 102)
	tt.Advance(time.Second)
	if e, ok := tt.AccessByRole(ui.RoleButton, "Stop task: E"); !ok || !e.Bounds.Contains(p) {
		t.Fatalf("expected E under %v after scrolling, got %v", p, e.Bounds)
	}
	tt.ClickAt(p)
	if !slices.Equal(calls, []string{"A", "E"}) {
		t.Fatalf("stopped %v", calls)
	}
}
