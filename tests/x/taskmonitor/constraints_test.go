package taskmonitor_test

import (
	"fmt"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/taskmonitor"
)

func TestCompactPanelRespectsShortParent(t *testing.T) {
	for _, flat := range []bool{false, true} {
		t.Run(fmt.Sprint(flat), func(t *testing.T) {
			var st taskmonitor.State
			tasks := make([]taskmonitor.Task, 12)
			for i := range tasks {
				name := fmt.Sprintf("Job %d", i)
				tasks[i] = taskmonitor.Task{ID: name, Title: name, Status: taskmonitor.TaskCompleted}
			}
			cleared := false
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Overflow(s.Clip)).Children(func() {
					taskmonitor.Panel(&st, tasks, taskmonitor.Options{Flat: flat, OnClearFinished: func() { cleared = true }})
				})
			}, testkit.WithSize(360, 480), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Resize(360, 180)
			h.Frame()
			h.Scroll(ui.Point{X: 40, Y: 80}, 0, 1800)
			h.Frame()
			last := h.MustAccessByRole(ui.RoleListItem, "Job 11, Command, Completed").Bounds
			clear := h.MustAccessByRole(ui.RoleButton, "Clear finished").Bounds
			if last.H < 32 || clear.H < 24 || last.Y+last.H > clear.Y || clear.Y+clear.H > 180 {
				t.Fatalf("tail=%v clear=%v", last, clear)
			}
			h.MustClick("Clear finished")
			if !cleared {
				t.Fatal("clear did not fire")
			}
		})
	}
}

func TestNarrowPopupHeaderActions(t *testing.T) {
	var st taskmonitor.State
	expanded := false
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			taskmonitor.Popover(&st, sampleTasks()[:2], taskmonitor.Options{Title: prop.Str("Jobs"), OnExpandAll: func() { expanded = true }})
		})
	}, testkit.WithSize(180, 440), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	for _, label := range []string{"Close background tasks", "View all in sidebar"} {
		h.MustClick("Jobs")
		h.Frame()
		panel := h.MustAccessByRole(ui.RolePopup, "Jobs").Bounds
		b := h.MustAccessByRole(ui.RoleButton, label).Bounds
		if b.W < 24 || b.H < 24 || b.X < panel.X || b.X+b.W > panel.X+panel.W {
			t.Fatalf("%s bounds=%v popup=%v", label, b, panel)
		}
		h.MustClick(label)
		if st.Open() {
			t.Fatal("popup did not close")
		}
	}
	if !expanded {
		t.Fatal("expand did not fire")
	}
}

func TestLongElapsedLeavesTitleVisible(t *testing.T) {
	for _, surface := range taskSurfaces {
		t.Run(surface.name, func(t *testing.T) {
			var st taskmonitor.State
			st.SetOpen(surface.name == "Popover")
			elapsed := strings.Repeat("9", 100)
			tasks := []taskmonitor.Task{{ID: "job", Title: "Build", Elapsed: elapsed}}
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill)).Children(func() {
					surface.view(&st, func() []taskmonitor.Task { return tasks }, taskmonitor.Options{})
				})
			}, testkit.WithSize(450, 400), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			title, ok := h.Find("Build")
			tail, found := h.Find(elapsed)
			if !ok || !found || title.W < 40 || tail.W <= 0 || tail.W > title.W {
				t.Fatalf("title=%v elapsed=%v", title, tail)
			}
		})
	}
}

func TestPanelLosingFocusedAction(t *testing.T) {
	for _, tc := range []struct{ name, want string }{
		{"completed", "Jobs"}, {"removed", "Jobs"}, {"sibling", "View output: Build"}, {"replacement", "Dismiss task: Build"}, {"external", "After"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var st taskmonitor.State
			job := taskmonitor.Task{ID: "job", Title: "Build", CanStop: true, CanOpen: tc.name == "sibling", CanDismiss: tc.name == "replacement"}
			tasks := ui.NewSignalFunc([]taskmonitor.Task{job}, nil)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill)).Children(func() {
					ui.Button("Before")
					taskmonitor.Panel(&st, tasks, taskmonitor.Options{Title: prop.Str("Jobs"), OnOpen: func(string) {}, OnStop: func(string) {}, OnDismiss: func(string) {}})
					ui.Button("After")
				})
			}, testkit.WithSize(500, 400), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.MustFocus("Stop task: Build")
			if tc.name == "external" {
				h.MustFocus("After")
			}
			job.Status = taskmonitor.TaskCompleted
			if tc.name == "removed" {
				tasks.Set(nil)
			} else {
				tasks.Set([]taskmonitor.Task{job})
			}
			h.Frame()
			h.Frame()
			if !h.Focused(tc.want) {
				t.Errorf("expected focus on %s", tc.want)
			}
			h.Key(0, ui.KeyEscape)
			if st.Expanded() != (tc.name == "external") {
				t.Fatal("Escape did not follow focus")
			}
		})
	}
}

func TestCollapsedPanelChevronRTL(t *testing.T) {
	for _, flat := range []bool{false, true} {
		t.Run(fmt.Sprint(flat), func(t *testing.T) {
			var st taskmonitor.State
			st.SetExpanded(false)
			h := testkit.New(t, func() {
				taskmonitor.Panel(&st, []taskmonitor.Task(nil), taskmonitor.Options{Title: prop.Str("Jobs"), Flat: flat})
			}, testkit.WithSize(360, 180), testkit.WithReduceMotion(true))
			h.SetDirection(ui.RightToLeft)
			h.Frame()
			h.Frame()
			b := h.MustAccessByRole(ui.RoleDisclosure, "Jobs").Bounds
			x, y := int(b.X)+15, int(b.Center().Y)
			if flat {
				x = int(b.X+b.W) - 15
			}
			img := h.Image()
			// The tip in the middle should lie to the left of both ends.
			bg := int(img.RGBAAt(x, y-10).R)
			var moment int
			for dy := -7; dy < 7; dy++ {
				for dx := -7; dx < 7; dx++ {
					ink := bg - int(img.RGBAAt(x+dx, y+dy).R)
					if dy >= -2 && dy < 2 {
						ink = -ink
					}
					moment += (2*dx + 1) * ink
				}
			}
			if moment <= 0 {
				t.Fatalf("chevron at %d,%d points away from inline end: %d", x, y, moment)
			}
		})
	}
}

func TestDisabledPanelDoesNotRefocusOrRequestFrames(t *testing.T) {
	var st taskmonitor.State
	disabled := ui.NewSignal(false)
	tasks := ui.NewSignalFunc([]taskmonitor.Task{{ID: "job", Title: "Build", Status: taskmonitor.TaskCompleted, CanOpen: true}}, nil)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Disabled(disabled).Children(func() {
			taskmonitor.Panel(&st, tasks, taskmonitor.Options{Title: prop.Str("Jobs"), OnOpen: func(string) {}})
		})
	}, testkit.WithSize(360, 300), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.MustFocus("View output: Build")
	disabled.Set(true)
	tasks.Set(nil)
	h.Frame()
	h.Frame()
	if h.Focused("Jobs") || h.FrameRequested() {
		t.Fatal("disabled panel recovered focus or kept requesting frames")
	}
	st.SetExpanded(false)
	h.Frame()
	h.Frame()
	if h.Focused("Jobs") || h.FrameRequested() {
		t.Fatal("disabled collapse recovered focus or kept requesting frames")
	}
}

func TestPanelFocusFollowsReplacedActions(t *testing.T) {
	for _, tc := range []struct {
		name, id, want string
	}{
		{"anonymous", "", "View output: Build"},
		{"duplicate", "shared", "Dismiss task: Build"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			job := taskmonitor.Task{ID: tc.id, Title: "Build", CanStop: true, CanOpen: tc.id == "", CanDismiss: true}
			rows := []taskmonitor.Task{job}
			if tc.id != "" {
				rows = append(rows, taskmonitor.Task{ID: tc.id, Title: "Docs", Status: taskmonitor.TaskCompleted, CanDismiss: true})
			}
			var st taskmonitor.State
			tasks := ui.NewSignalFunc(rows, nil)
			h := testkit.New(t, func() {
				taskmonitor.Panel(&st, tasks, taskmonitor.Options{Title: prop.Str("Jobs"), OnOpen: func(string) {}, OnStop: func(string) {}, OnDismiss: func(string) {}})
			}, testkit.WithSize(500, 400), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.MustFocus("Stop task: Build")
			rows[0].Status = taskmonitor.TaskCompleted
			tasks.Set(rows)
			h.Frame()
			h.Frame()
			if !h.Focused(tc.want) {
				t.Fatalf("expected focus on %q, disclosure focused=%t", tc.want, h.Focused("Jobs"))
			}
			h.Key(0, ui.KeyEscape)
			if st.Expanded() || !h.Focused("Jobs") {
				t.Fatal("Escape did not return focus to the disclosure")
			}
		})
	}
}

func TestMonitorFocusAfterActionRemoval(t *testing.T) {
	testActionRemoval(t, false)
}

func TestPostedBlur(t *testing.T) {
	testActionRemoval(t, true)
}

func testActionRemoval(t *testing.T, blur bool) {
	t.Helper()
	for _, mode := range []string{"panel-clear", "popup-clear", "popup-stop"} {
		t.Run(mode, func(t *testing.T) {
			var st taskmonitor.State
			var ctx *ui.Context
			var opens int
			jobs := []taskmonitor.Task{{ID: "one", Title: "Build", CanStop: true, CanOpen: true}, {ID: "two", Title: "Test", Status: taskmonitor.TaskCompleted}}
			tasks := ui.NewSignalFunc(jobs, nil)
			finish := func(next []taskmonitor.Task) {
				tasks.Set(next)
				if blur {
					ctx.Post(ctx.Blur)
				}
			}
			o := taskmonitor.Options{Title: prop.Str("Jobs"), OnOpen: func(string) { opens++ }, OnStop: func(string) {
				job := jobs[0]
				job.Status = taskmonitor.TaskCompleted
				finish([]taskmonitor.Task{job, jobs[1]})
			}, OnClearFinished: func() { finish(jobs[:1]) }}
			h := testkit.New(t, func() {
				ctx = ui.Current()
				if mode == "panel-clear" {
					taskmonitor.Panel(&st, tasks, o)
				} else {
					taskmonitor.Popover(&st, tasks, o)
				}
			}, testkit.WithSize(500, 440), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			action, want := "Clear finished", "Jobs"
			if mode != "panel-clear" {
				h.MustClick("Jobs")
				h.Frame()
				want = "Close background tasks"
			}
			if mode == "popup-stop" {
				action, want = "Stop task: Build", "View output: Build"
			}
			h.MustFocus(action)
			h.Key(0, ui.KeyEnter)
			h.Frame()
			h.Frame()
			if blur {
				if h.Focused(want) || h.Focused(action) {
					t.Errorf("host blur lost after %s", action)
				}
				h.Key(0, ui.KeyEnter)
				if opens != 0 || mode == "panel-clear" && !st.Expanded() || mode != "panel-clear" && !st.Open() {
					t.Fatal("Enter activated a fallback after host blur")
				}
				return
			}
			if !h.Focused(want) {
				t.Fatalf("focus did not move from %s to %s", action, want)
			}
			h.Key(0, ui.KeyEscape)
			if mode == "panel-clear" && st.Expanded() || st.Open() {
				t.Fatal("Escape did not close the monitor")
			}
		})
	}
}

func TestPopoverReopenDoesNotInheritActionFocus(t *testing.T) {
	var st taskmonitor.State
	reopened := false
	tasks := []taskmonitor.Task{{ID: "job", Title: "Build", CanStop: true}, {ID: "done", Title: "Test", Status: taskmonitor.TaskCompleted}}
	h := testkit.New(t, func() {
		taskmonitor.Popover(&st, tasks, taskmonitor.Options{Title: prop.Str("Jobs"), OnStop: func(string) {}, OnClearFinished: func() {
			st.Dismiss()
			ui.Flush()
			st.SetOpen(true)
			reopened = true
		}})
	}, testkit.WithSize(500, 440), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	st.SetOpen(true)
	h.Frame()
	h.Frame()
	if h.Focused("Close background tasks") {
		t.Fatal("initial open focused close")
	}
	h.MustFocus("Clear finished")
	h.Key(0, ui.KeyEnter)
	h.Frame()
	h.Frame()
	if !reopened || !st.Open() {
		t.Fatal("popover did not reopen")
	}
	if h.Focused("Close background tasks") {
		t.Fatal("the old action moved focus into the reopened popover")
	}
}
