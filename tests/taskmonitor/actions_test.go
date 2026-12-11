package taskmonitor_test

import (
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/taskmonitor"
)

type taskSurface struct {
	name string
	view func(*taskmonitor.State, taskmonitor.Options) ui.Element
}

var taskSurfaces = []taskSurface{
	{"Panel", taskmonitor.Panel},
	{"Popover", taskmonitor.Popover},
}

type taskActionHost struct {
	taskmonitor.Options
	state taskmonitor.State

	disabled *ui.Signal[bool]
	hidden   *ui.Signal[bool]
	tasks    *ui.Signal[[]taskmonitor.Task]
	stop     *ui.Signal[func(string)]
}

func (h *taskActionHost) recordActions(calls *[]string) {
	h.OnOpen = func(id string) { *calls = append(*calls, "open/"+id) }
	h.OnStop = func(id string) { *calls = append(*calls, "stop/"+id) }
	h.OnDismiss = func(id string) { *calls = append(*calls, "dismiss/"+id) }
	h.OnClearFinished = func() { *calls = append(*calls, "clear") }
}

func (h *taskActionHost) mount(t *testing.T, surface taskSurface) *ui.Tester {
	t.Helper()
	h.Title = "Jobs"
	h.ReduceMotion = true
	h.disabled = ui.NewSignal(false)
	h.hidden = ui.NewSignal(false)
	h.tasks = ui.NewSignalFunc(h.Tasks, nil)
	h.TasksFunc = h.tasks.Get
	h.OnOpenFunc = func() func(string) { return h.OnOpen }
	h.stop = ui.NewSignalFunc(h.OnStop, nil)
	h.OnStopFunc = h.stop.Get
	h.OnDismissFunc = func() func(string) { return h.OnDismiss }
	h.OnClearFinishedFunc = func() func() { return h.OnClearFinished }
	tt := testkit.New(t, func() {
		parent := ui.Column().Style(s.Size(s.Fill))
		parent.Children(func() { surface.view(&h.state, h.Options) })
		parent.Disabled(h.disabled).Hidden(h.hidden)
	}, testkit.WithSize(640, 500))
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
					h.Tasks = []taskmonitor.Task{
						{ID: "other", Title: "Other", Status: taskmonitor.TaskRunning, CanStop: true},
						{ID: "build", Title: "Build", Status: tc.status, CanOpen: true, CanStop: true, CanDismiss: true},
						{ID: "lint", Title: "Lint", Status: taskmonitor.TaskRunning, CanStop: true},
					}
					var calls []string
					h.recordActions(&calls)
					expectedTasks := slices.Clone(h.Tasks)
					tt := h.mount(t, surface)
					release := pressTaskAction(t, tt, tc.button)
					if tc.edit != nil {
						tc.edit(expectedTasks)
						tc.edit(h.Tasks)
					}
					if tc.rebuild {
						h.tasks.Set(h.Tasks)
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
					if !slices.Equal(h.Tasks, expectedTasks) {
						t.Errorf("host tasks = %+v, want %+v", h.Tasks, expectedTasks)
					}
				})
			}
		})
	}
}

func TestOpenUsesSelectedOccurrenceAndCurrentCallback(t *testing.T) {
	for _, surface := range taskSurfaces {
		t.Run(surface.name, func(t *testing.T) {
			h := taskActionHost{}
			h.Tasks = []taskmonitor.Task{
				{Title: "Archive", Status: taskmonitor.TaskCompleted, CanOpen: true},
				{Title: "Build", Status: taskmonitor.TaskRunning, CanOpen: true},
			}
			var calls []string
			h.OnOpen = func(id string) { calls = append(calls, "old/"+id) }
			tt := h.mount(t, surface)
			release := pressTaskAction(t, tt, "View output: Archive")
			h.OnOpen = func(id string) { calls = append(calls, "current/"+id) }
			h.Tasks[1].CanOpen = false
			h.tasks.Set(h.Tasks)
			release()
			if !slices.Equal(calls, []string{"current/"}) {
				t.Fatalf("opening the second anonymous row used %v", calls)
			}
			release = pressTaskAction(t, tt, "View output: Archive")

			h.Tasks[0].CanOpen = false
			h.Tasks[1].CanOpen = true
			h.tasks.Set(h.Tasks)
			release()
			if len(calls) != 1 {
				t.Fatalf("opening the unavailable occurrence used %v", calls)
			}

			h.Tasks[1].Status = taskmonitor.TaskCompleted
			h.tasks.Set(h.Tasks)
			tt.Frame()
			release = pressTaskAction(t, tt, "View output: Build")
			h.Tasks[0], h.Tasks[1] = h.Tasks[1], h.Tasks[0]
			h.tasks.Set(h.Tasks)
			release()
			if h.Tasks[1].Title != "Archive" || len(calls) != 1 {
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
					h.Tasks = []taskmonitor.Task{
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
					h.Tasks[0].Status = taskmonitor.TaskCompleted
					h.tasks.Set(h.Tasks)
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
							h.Tasks = []taskmonitor.Task{first, second}
							var calls []string
							h.recordActions(&calls)
							tt := h.mount(t, surface)
							release := pressTaskAction(t, tt, action.label+first.Title)
							h.Tasks[0], h.Tasks[1] = h.Tasks[1], h.Tasks[0]
							h.tasks.Set(h.Tasks)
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
			h.Tasks = []taskmonitor.Task{
				{Title: "Build", Elapsed: "12s", CanOpen: true, CanStop: true},
				{Title: "Build", Elapsed: "3s", CanOpen: true},
			}
			var calls []string
			h.recordActions(&calls)
			tt := h.mount(t, surface)
			release := pressTaskAction(t, tt, "Stop task: Build")
			h.Tasks[0].Elapsed = "13s"
			h.tasks.Set(h.Tasks)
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
					h.Tasks = []taskmonitor.Task{running, running, failed, failed}
					h.Tasks[1].Elapsed = "3s"
					h.Tasks[3].Elapsed = "3s"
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
					h.Tasks = []taskmonitor.Task{
						{ID: "docs", Title: "Docs", Status: taskmonitor.TaskCompleted},
						{ID: "build", Title: "Build", Status: taskmonitor.TaskRunning},
					}
					h.OnClearFinished = func() { t.Error("used previous clear callback") }
					tt := h.mount(t, surface)
					release := pressTaskAction(t, tt, "Clear finished")
					calls := 0
					h.OnClearFinished = func() { calls++ }

					h.Tasks[0].Status = taskmonitor.TaskRunning
					h.Tasks[1].Status = tc.status
					h.tasks.Set(h.Tasks)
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
			for _, change := range []string{"closed", "disabled", "hidden", "callback removed"} {
				t.Run(change, func(t *testing.T) {
					h := taskActionHost{}
					h.Tasks = []taskmonitor.Task{{ID: "build", Title: "Build", CanStop: true}}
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
							h.state.Close()
						}
					case "disabled":
						h.disabled.Set(true)
					case "hidden":
						h.hidden.Set(true)
						tt.Frame()
					case "callback removed":
						h.OnStop = nil
						h.stop.Set(nil)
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

func TestKeyboardTaskActionChecksCurrentOptions(t *testing.T) {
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
					h.Tasks = []taskmonitor.Task{{ID: "build", Title: "Build", Status: tc.status, CanOpen: true, CanStop: true, CanDismiss: true}}
					var previous, current []string
					h.recordActions(&previous)
					tt := h.mount(t, surface)
					for i := 0; i < 8 && !tt.Focused(tc.label); i++ {
						tt.Key(0, ui.KeyTab)
					}
					if !tt.Focused(tc.label) {
						t.Fatal("Tab did not reach the action")
					}
					h.recordActions(&current)
					h.stop.Set(h.OnStop)
					tt.Key(0, tc.key)
					if !tt.Focused(tc.label) || !slices.Equal(current, []string{tc.want}) || len(previous) != 0 {
						t.Fatalf("focused activation used previous=%v current=%v", previous, current)
					}

					h.Tasks[0] = taskmonitor.Task{ID: "build", Title: "Build", Status: taskmonitor.TaskWaiting}
					h.tasks.Set(h.Tasks)
					tt.Key(0, tc.key)
					if len(previous) != 0 || len(current) != 1 {
						t.Fatalf("activation after revocation used previous=%v current=%v", previous, current)
					}
				})
			}
		})
	}
}
