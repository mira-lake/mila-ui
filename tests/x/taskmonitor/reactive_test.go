package taskmonitor_test

import (
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/taskmonitor"
)

func TestPanelAndPopoverRejectStolenRelease(t *testing.T) {
	for _, surface := range taskSurfaces {
		t.Run(surface.name, func(t *testing.T) {
			h := taskActionHost{}
			h.rawTasks = []taskmonitor.Task{{ID: "a", Title: "One", Status: taskmonitor.TaskCompleted, CanOpen: true}, {ID: "b", Title: "Two", Status: taskmonitor.TaskCompleted, CanOpen: true}}
			var calls []string
			h.recordActions(&calls)
			tt := h.mount(t, surface)
			for _, button := range []int{1, 2} {
				a, _ := tt.AccessByRole(ui.RoleButton, "View output: One")
				b, _ := tt.AccessByRole(ui.RoleButton, "View output: Two")
				ptA, ptB := a.Bounds.Center(), b.Bounds.Center()
				tt.MoveTo(ptA)
				tt.Press(ptA, 0)
				tt.MoveTo(ptB)
				tt.PressButton(ptB, button, 1)
				tt.Release(ptB)
				tt.ReleaseButton(ptB, button)
				if len(calls) != 0 {
					t.Fatalf("button %d stole primary activation: %v", button, calls)
				}
				pressTaskAction(t, tt, "View output: Two")()
				if len(calls) != 1 || calls[0] != "open/b" {
					t.Fatalf("fresh activation = %v", calls)
				}
				calls = nil
			}
		})
	}
}

func TestPopupKeyboardAndLiveTriggerAvailability(t *testing.T) {
	var st taskmonitor.State
	disabled := ui.NewSignal(false)
	var trigger ui.Element
	calls := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			trigger = taskmonitor.Popover(&st, []taskmonitor.Task{{ID: "job", Title: "Build", Status: taskmonitor.TaskCompleted, CanOpen: true}}, taskmonitor.Options{
				Title:  prop.Str("Jobs"),
				OnOpen: func(string) { calls++ },
			}).Disabled(disabled)
			ui.Button("After")
		})
	}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyEnter)
	if !st.Open() {
		t.Fatal("keyboard did not open the popup")
	}
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyEscape)
	if st.Open() || !trigger.Focused() {
		t.Fatalf("Escape: open=%v focus=%v close=%v after=%v texts=%v", st.Open(), trigger.Focused(), h.Focused("Close background tasks"), h.Focused("After"), h.Texts())
	}
	h.MustClick("Jobs")
	for range 8 {
		if h.Focused("View output: Build") {
			break
		}
		h.Key(0, ui.KeyTab)
	}
	if !h.Focused("View output: Build") {
		t.Fatal("tab did not reach row")
	}
	disabled.Set(true)
	h.Key(0, ui.KeyEnter)
	if calls != 0 || st.Open() {
		t.Fatalf("disabled popup dispatched %d calls, open=%v", calls, st.Open())
	}
	disabled.Set(false)
	h.Advance(time.Second)
	if h.Timers() != 0 || h.Animating() || h.FrameRequested() {
		t.Fatalf("closed popup not idle: timers=%d", h.Timers())
	}
}

func TestMonitorStatusUpdatePreservesRowActionFocusAndIdle(t *testing.T) {
	for _, surface := range taskSurfaces {
		t.Run(surface.name, func(t *testing.T) {
			var st taskmonitor.State
			if surface.name == "Popover" {
				st.SetOpen(true)
			}
			tasks := ui.NewSignalFunc([]taskmonitor.Task{{ID: "x", Title: "Build", CanOpen: true}}, nil)
			calls := 0
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill)).Children(func() {
					surface.view(&st, tasks.Get, taskmonitor.Options{Title: prop.Str("Jobs"), OnOpen: func(string) { calls++ }})
				})
			}, testkit.WithSize(600, 420), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Advance(time.Second)
			for range 8 {
				if h.Focused("View output: Build") {
					break
				}
				h.Key(0, ui.KeyTab)
			}
			if !h.Focused("View output: Build") {
				t.Fatal("tab did not reach row")
			}
			tasks.Set([]taskmonitor.Task{{ID: "x", Title: "Build", Elapsed: "3s", Status: taskmonitor.TaskCompleted, CanOpen: true}})
			h.Frame()
			if !h.Focused("View output: Build") || !h.HasText("3s") {
				t.Fatal("status update replaced a stable action")
			}
			h.Key(0, ui.KeyEnter)
			if calls != 1 {
				t.Fatal("current action did not activate")
			}
			h.MoveTo(ui.Point{X: 580, Y: 400})
			h.Advance(time.Second)
			if h.Timers() != 0 || h.Animating() || h.FrameRequested() {
				t.Fatalf("finished job not idle: timers=%d", h.Timers())
			}
			if surface.name == "Panel" {
				h.Key(0, ui.KeyEscape)
				if st.Expanded() || !h.Focused("Jobs") {
					t.Fatal("Escape left focus inside the collapsed panel")
				}
			}
		})
	}
}

func TestPopoverChoosesRoomierSideAndKeepsFocus(t *testing.T) {
	var st taskmonitor.State
	top := ui.NewSignal(float32(250))
	h := testkit.New(t, func() {
		ui.Box().Style(s.Position(s.Absolute), s.Top(top.Get), s.Right(16)).Children(func() {
			taskmonitor.Popover(&st, []taskmonitor.Task(nil), taskmonitor.Options{Title: prop.Str("Jobs")})
		})
	}, testkit.WithSize(500, 440), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.MustClick("Jobs")
	h.MustFocus("Close background tasks")
	for _, y := range []float32{126, 250} {
		top.Set(y)
		h.Frame()
		h.Frame()
		r := h.MustAccessByRole(ui.RolePopup, "Jobs").Bounds
		a := h.MustAccessByRole(ui.RoleButton, "Jobs").Bounds
		if r.H <= 0 || (y == 126 && r.Y != a.Y+a.H+6) || (y == 250 && r.Y+r.H != a.Y-6) || !h.Focused("Close background tasks") {
			t.Fatalf("anchor=%v popup=%v focus=%v", a, r, h.Focused("Close background tasks"))
		}
	}
}

func TestRunningTaskRetiresTimersImmediately(t *testing.T) {
	for _, surface := range taskSurfaces {
		t.Run(surface.name, func(t *testing.T) {
			var st taskmonitor.State
			st.SetOpen(surface.name == "Popover")
			tasks := ui.NewSignalFunc([]taskmonitor.Task{{ID: "a", Title: "Build"}}, nil)
			h := testkit.New(t, func() {
				surface.view(&st, tasks.Get, taskmonitor.Options{Title: prop.Str("Jobs")})
			}, testkit.WithSize(520, 440), testkit.WithReduceMotion(true))
			h.Advance(time.Second)
			if !h.HasText("Build") {
				t.Fatal("missing task row")
			}
			if surface.name == "Popover" {
				st.Dismiss()
			} else {
				tasks.Set([]taskmonitor.Task{{ID: "a", Title: "Build", Status: taskmonitor.TaskCompleted}})
			}
			if h.Timers() != 0 {
				t.Fatalf("retired spinner left %d timers", h.Timers())
			}
			h.Advance(time.Second)
			if h.Animating() || h.FrameRequested() || h.Timers() != 0 {
				t.Fatal("retired spinner left the view active")
			}
		})
	}
}

func TestPanelEscapeAndExternalFocus(t *testing.T) {
	var st taskmonitor.State
	hostEscapes := 0
	h := testkit.New(t, func() {
		ui.Shortcut(0, ui.KeyEscape, func() { hostEscapes++ })
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			taskmonitor.Panel(&st, []taskmonitor.Task(nil), taskmonitor.Options{Title: prop.Str("Jobs")})
			ui.Button("After")
		})
	}, testkit.WithSize(500, 440), testkit.WithReduceMotion(true))
	h.MustFocus("After")
	st.SetExpanded(false)
	h.Frame()
	if !h.Focused("After") {
		t.Fatal("external collapse stole unrelated focus")
	}
	st.SetExpanded(true)
	h.Frame()
	h.Key(0, ui.KeyEscape)
	if !st.Expanded() || !h.Focused("After") || hostEscapes != 1 {
		t.Fatalf("outside Escape: expanded=%v focus=%v host=%d", st.Expanded(), h.Focused("After"), hostEscapes)
	}
	h.MustFocus("Jobs")
	h.Key(0, ui.KeyEscape)
	if st.Expanded() || !h.Focused("Jobs") || hostEscapes != 1 {
		t.Fatal("Escape did not collapse and return focus")
	}
}

func TestPopoverHostCanReopenFromExpandAll(t *testing.T) {
	var st taskmonitor.State
	calls := 0
	h := testkit.New(t, func() {
		taskmonitor.Popover(&st, []taskmonitor.Task(nil), taskmonitor.Options{Title: prop.Str("Jobs"), OnExpandAll: func() {
			calls++
			if st.Open() {
				t.Error("host received expand before close")
			}
			st.SetOpen(true)
		}})
	}, testkit.WithSize(500, 440), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.MustClick("Jobs")
	h.MustClick("View all in sidebar")
	h.Frame()
	if calls != 1 || !st.Open() {
		t.Fatalf("reentrant open=%v calls=%d", st.Open(), calls)
	}
	h.ClickOutside(h.MustAccessByRole(ui.RolePopup, "Jobs").Bounds)
	if st.Open() {
		t.Fatal("outside click did not dismiss popup")
	}
}

func TestPanelEscapeFollowsFocusBetweenPanels(t *testing.T) {
	var first, second taskmonitor.State
	hostEscapes := 0
	h := testkit.New(t, func() {
		ui.Shortcut(0, ui.KeyEscape, func() { hostEscapes++ })
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			taskmonitor.Panel(&first, []taskmonitor.Task(nil), taskmonitor.Options{Title: prop.Str("First jobs")})
			taskmonitor.Panel(&second, []taskmonitor.Task(nil), taskmonitor.Options{Title: prop.Str("Second jobs"), Flat: true})
			ui.Button("After")
		})
	}, testkit.WithSize(480, 540), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	for _, tc := range []struct {
		title           string
		selected, other *taskmonitor.State
	}{
		{"First jobs", &first, &second},
		{"Second jobs", &second, &first},
	} {
		h.MustFocus(tc.title)
		h.Key(0, ui.KeyTab)
		if !h.Focused("Expand to full height") {
			t.Fatal("Tab missed the full-height button")
		}
		h.Key(0, ui.KeyEscape)
		if tc.selected.Expanded() || !tc.other.Expanded() || !h.Focused(tc.title) || hostEscapes != 0 {
			t.Fatalf("%s: first=%t second=%t focus=%t host=%d", tc.title, first.Expanded(), second.Expanded(), h.Focused(tc.title), hostEscapes)
		}
		h.Key(0, ui.KeyEscape)
		if hostEscapes != 1 || !tc.other.Expanded() || !h.Focused(tc.title) {
			t.Fatalf("Escape from collapsed %s did not reach host", tc.title)
		}
		hostEscapes = 0
		tc.selected.SetExpanded(true)
		h.Frame()
	}
}

func TestPanelHeaderLiveFocusRing(t *testing.T) {
	for _, tc := range []struct {
		name string
		flat bool
	}{{"Framed", false}, {"Flat", true}} {
		t.Run(tc.name, func(t *testing.T) {
			var st taskmonitor.State
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
					taskmonitor.Panel(&st, []taskmonitor.Task(nil), taskmonitor.Options{Title: prop.Str("Jobs"), Flat: tc.flat})
				})
			}, testkit.WithSize(440, 240), testkit.WithReduceMotion(true), testkit.WithAppearanceOptions(theme.AppearanceOptions{}))
			h.Key(0, ui.KeyTab)
			for _, opts := range []theme.AppearanceOptions{
				{Mode: theme.AppearanceLight}, {Mode: theme.AppearanceDark, Radius: theme.RadiusSoft},
				{Mode: theme.AppearanceBlack, HighContrast: true, Radius: theme.RadiusSharp}, {Mode: theme.AppearanceLight},
			} {
				h.SetAppearanceOptions(opts)
				info := h.MustAccessByRole(ui.RoleDisclosure, "Jobs")
				if !info.Focused {
					t.Fatal("theme change lost disclosure focus")
				}
				tok := h.Tokens().Peek()
				off := tok.Focus.Offset
				if !tc.flat {
					off = -max(tok.Focus.Width, 2) - 2
				}
				r := info.Bounds
				ring := tok.Focus.Ring
				ink := color.RGBA{R: ring.R, G: ring.G, B: ring.B, A: ring.A}
				x, top := int(r.X+r.W/2), int(r.Y-off-tok.Focus.Width)
				img := h.Image()
				for dy := -1; dy <= int(tok.Focus.Width); dy++ {
					pixel := img.RGBAAt(x, top+dy)
					if (pixel == ink) != (dy >= 0 && dy < int(tok.Focus.Width)) {
						t.Fatalf("%s ring at (%d,%d) = %v, want ink %v only in [%d,%d)", opts.Mode, x, top+dy, pixel, ink, top, top+int(tok.Focus.Width))
					}
				}
				if tc.flat && opts.Radius == theme.RadiusSharp {
					if got := img.RGBAAt(int(r.X-off-tok.Focus.Width)+1, top+1); got != ink {
						t.Fatalf("square corner ring=%v, want %v", got, ink)
					}
				}
			}
		})
	}
}

func TestTaskMonitorDisabledContract(t *testing.T) {
	t.Run("Panel", func(t *testing.T) {
		var st *taskmonitor.State
		tasks := ui.NewSignalFunc([]taskmonitor.Task{
			{ID: "job-1", Title: "Build", Status: taskmonitor.TaskCompleted, Elapsed: "1.2s", CanOpen: true, CanDismiss: true},
		}, nil)
		toggles := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				st = &taskmonitor.State{}
				return taskmonitor.Panel(st, tasks, taskmonitor.Options{
					Title:           prop.Str("Jobs"),
					OnOpen:          func(string) {},
					OnDismiss:       func(string) {},
					OnClearFinished: func() {},
				})
			},
			ChurnInternal: func(h *testkit.Harness) {
				tasks.Set([]taskmonitor.Task{
					{ID: "job-1", Title: "Build", Status: taskmonitor.TaskCompleted, Elapsed: "2.4s", CanOpen: true, CanDismiss: true},
				})
				h.Frame()
				tasks.Set([]taskmonitor.Task{
					{ID: "job-1", Title: "Build", Status: taskmonitor.TaskCompleted, Elapsed: "1.2s", CanOpen: true, CanDismiss: true},
				})
				h.Frame()
			},
			Trigger: func(h *testkit.Harness) {
				before := st.Expanded()
				_ = h.Click("Jobs")
				h.Frame()
				if st.Expanded() != before {
					toggles++
				}
			},
			Fires: func() int { return toggles },
		})
	})

	t.Run("Popover", func(t *testing.T) {
		var st *taskmonitor.State
		tasks := ui.NewSignalFunc([]taskmonitor.Task{
			{ID: "job-1", Title: "Build", Status: taskmonitor.TaskCompleted, Elapsed: "1.2s", CanOpen: true},
		}, nil)
		toggles := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				st = &taskmonitor.State{}
				return taskmonitor.Popover(st, tasks, taskmonitor.Options{
					Title:  prop.Str("Jobs"),
					OnOpen: func(string) {},
				})
			},
			ChurnInternal: func(h *testkit.Harness) {
				tasks.Set([]taskmonitor.Task{
					{ID: "job-1", Title: "Build", Status: taskmonitor.TaskCompleted, Elapsed: "2.4s", CanOpen: true},
				})
				h.Frame()
				tasks.Set([]taskmonitor.Task{
					{ID: "job-1", Title: "Build", Status: taskmonitor.TaskCompleted, Elapsed: "1.2s", CanOpen: true},
				})
				h.Frame()
			},
			Trigger: func(h *testkit.Harness) {
				before := st.Open()
				_ = h.Click("Jobs")
				h.Frame()
				if st.Open() != before {
					toggles++
				}
			},
			Fires: func() int { return toggles },
		})
	})
}
