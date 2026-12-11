package checklist_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/checklist"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTodoStateWindowFreeAndFirstReadTracking(t *testing.T) {
	var zero checklist.TodoState
	if zero.IsOpen() {
		t.Fatal("zero TodoState reported open")
	}
	zero.Close()
	zero.SetOpen(true)
	if !zero.IsOpen() {
		t.Fatal("SetOpen(true) outside window did not open state")
	}
	zero.Close()
	if zero.IsOpen() {
		t.Fatal("Close outside window did not close state")
	}

	// Nil receiver safety.
	var nilState *checklist.TodoState
	if nilState.IsOpen() {
		t.Fatal("nil TodoState reported open")
	}
	nilState.SetOpen(true)
	nilState.Close()

	// First tracked read on a fresh zero-value TodoState registers dependency.
	var tracked checklist.TodoState
	observed := 0
	h := testkit.New(t, func() {
		ui.Watch(tracked.IsOpen, func(_, _ bool) { observed++ })
		checklist.TodoPopover(&tracked, checklist.TodoOptions{ReduceMotion: true})
	}, testkit.WithSize(300, 200))
	initial := observed
	tracked.SetOpen(true)
	h.Frame()
	if observed <= initial {
		t.Fatalf("first-read IsOpen did not subscribe to future SetOpen updates: observed=%d", observed)
	}
}

func TestTaskChecklistZeroFrameKeepFocusAndSecondaryButtonCapture(t *testing.T) {
	for _, btn := range []int{1, 2} {
		t.Run(fmt.Sprintf("button=%d", btn), func(t *testing.T) {
			ancDis := ui.NewSignal(false)
			var calls []string
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(360), s.Padding(12), s.Gap(8)).Children(func() {
					ui.Button("FocusHost")
					ui.Column().KeepFocus().Disabled(ancDis).Children(func() {
						checklist.TaskChecklist(checklist.TaskChecklistOptions{
							Items: []checklist.TaskChecklistItem{
								{ID: "a", Title: "Alpha", ActionLabel: "Run", State: status.StatusPending},
								{ID: "b", Title: "Beta", ActionLabel: "Run", State: status.StatusPending},
							},
							ReduceMotion: true,
							OnAction:     func(id string) { calls = append(calls, id) },
						})
					})
				})
			}, testkit.WithSize(400, 260))
			h.SetLocale("en")

			h.Key(0, ui.KeyTab)
			if !h.Focused("FocusHost") {
				t.Fatal("FocusHost did not take focus")
			}
			ra := h.MustFind("Run: Alpha")
			rb := h.MustFind("Run: Beta")
			pa := ui.Point{X: ra.X + ra.W/2, Y: ra.Y + ra.H/2}
			pb := ui.Point{X: rb.X + rb.W/2, Y: rb.Y + rb.H/2}

			// Secondary/middle button press capture on Beta while primary is held on Alpha.
			h.Press(pa, 0)
			h.PressButton(pb, btn, 0)
			h.Release(pb)
			h.ReleaseButton(pb, btn)
			if len(calls) != 0 {
				t.Fatalf("button=%d capture activated Beta: %v", btn, calls)
			}
			if !h.Focused("FocusHost") {
				t.Fatalf("button=%d capture disturbed FocusHost", btn)
			}

			// Zero-frame ancestor disable under KeepFocus.
			h.Press(pa, 0)
			ancDis.Set(true)
			h.Release(pa)
			if len(calls) != 0 {
				t.Fatalf("zero-frame KeepFocus ancestor disable fired OnAction: %v", calls)
			}
			if !h.Focused("FocusHost") {
				t.Fatal("KeepFocus action stole focus from FocusHost")
			}
		})
	}
}

func TestTodoPopoverSecondaryButtonCaptureDoesNotOpenSibling(t *testing.T) {
	for _, btn := range []int{1, 2} {
		t.Run(fmt.Sprintf("button=%d", btn), func(t *testing.T) {
			stA := checklist.NewTodoState()
			stB := checklist.NewTodoState()
			h := testkit.New(t, func() {
				ui.Row().Style(s.Padding(12), s.Gap(12)).Children(func() {
					checklist.TodoPopover(stA, checklist.TodoOptions{Title: "PlanA", ReduceMotion: true})
					checklist.TodoPopover(stB, checklist.TodoOptions{Title: "PlanB", ReduceMotion: true})
				})
			}, testkit.WithSize(360, 200))

			ra := h.MustAccessByRole(ui.RoleButton, "PlanA").Bounds
			rb := h.MustAccessByRole(ui.RoleButton, "PlanB").Bounds
			pa := ui.Point{X: ra.X + ra.W/2, Y: ra.Y + ra.H/2}
			pb := ui.Point{X: rb.X + rb.W/2, Y: rb.Y + rb.H/2}

			h.Press(pa, 0)
			h.PressButton(pb, btn, 0)
			h.Release(pb)
			h.ReleaseButton(pb, btn)
			if stA.IsOpen() || stB.IsOpen() {
				t.Fatalf("button=%d capture opened sibling TodoPopover: A=%v B=%v", btn, stA.IsOpen(), stB.IsOpen())
			}
		})
	}
}

func TestTodoPopoverInternalDisabledNeverClobbersChainedDisabled(t *testing.T) {
	st := checklist.NewTodoState()
	optDis := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12), s.Gap(8)).Children(func() {
			ui.Button("Anchor")
			checklist.TodoPopover(st, checklist.TodoOptions{
				Title:        "LockedTodos",
				DisabledFunc: optDis.Get,
				ReduceMotion: true,
			}).Disabled(true)
		})
	}, testkit.WithSize(320, 200))

	optDis.Set(false)
	h.Frame()

	btn := h.MustAccessByRole(ui.RoleButton, "LockedTodos")
	if !btn.Disabled {
		t.Fatal("DisabledFunc true->false clobbered caller-chained .Disabled(true) on TodoPopover")
	}
	for range 3 {
		h.Key(0, ui.KeyTab)
		if h.Focused("LockedTodos") {
			t.Fatal("caller-disabled TodoPopover took Tab focus")
		}
	}
	h.Key(0, ui.KeySpace)
	h.ClickAt(ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2})
	if st.IsOpen() {
		t.Fatal("caller-disabled TodoPopover opened on click/Space")
	}
}

func TestTodoPopoverSameDispatchStateFuncSwapDoesNotOpenNewOwner(t *testing.T) {
	stA := checklist.NewTodoState()
	stB := checklist.NewTodoState()
	owner := ui.NewSignal(stA)
	swapOnUp := false

	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16)).ObserveInput(func(ev ui.InputEvent) {
			if swapOnUp && ev.Kind == ui.InputPointerUp && ev.Button == 0 {
				swapOnUp = false
				// Swap owner inside the exact same pointer-up dispatch before Watch flushes.
				owner.Set(stB)
			}
		}).Children(func() {
			checklist.TodoPopover(nil, checklist.TodoOptions{
				StateFunc:    owner.Get,
				Title:        "Todos",
				ReduceMotion: true,
			})
		})
	}, testkit.WithSize(320, 220))

	btn := h.MustAccessByRole(ui.RoleButton, "Todos").Bounds
	pt := ui.Point{X: btn.X + btn.W/2, Y: btn.Y + btn.H/2}
	h.Press(pt, 0)
	swapOnUp = true
	h.Release(pt)
	h.Frame()

	if stA.IsOpen() || stB.IsOpen() {
		t.Fatalf("same-dispatch StateFunc swap A->B opened popover: A=%v B=%v", stA.IsOpen(), stB.IsOpen())
	}
}

func TestTodoPopoverHideCountFuncBidirectionalToggleResizesAndKeepsFocus(t *testing.T) {
	st := checklist.NewTodoState()
	hideCount := ui.NewSignal(false)
	items := []checklist.TodoItem{
		{ID: "1", Title: "Done", Status: checklist.TodoCompleted},
		{ID: "2", Title: "Next", Status: checklist.TodoPending},
	}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			checklist.TodoPopover(st, checklist.TodoOptions{
				Title:         "Tasks",
				Items:         items,
				HideCountFunc: hideCount.Get,
				ReduceMotion:  true,
			})
		})
	}, testkit.WithSize(320, 240))

	h.Key(0, ui.KeyTab)
	if !h.Focused("Tasks") {
		t.Fatal("TodoPopover trigger did not focus")
	}
	fullBounds := h.MustAccessByRole(ui.RoleButton, "Tasks").Bounds
	if !h.HasText("1 / 2") || fullBounds.W <= 26 || fullBounds.H < 27 {
		t.Fatalf("initial full trigger unexpected: bounds=%+v texts=%v", fullBounds, h.Texts())
	}

	// Switch false -> true: shrinks to 24x24 compact icon-only while preserving focus
	// and keeping the full count in tooltip/AX.
	hideCount.Set(true)
	h.Frame()
	compactBounds := h.MustAccessByRole(ui.RoleButton, "Tasks").Bounds
	if slices.Contains(h.Texts(), "1 / 2") {
		t.Fatalf("HideCountFunc=true did not hide trigger count text: texts=%v", h.Texts())
	}
	if compactBounds.W < 23.5 || compactBounds.W > 24.5 || compactBounds.H < 23.5 || compactBounds.H > 24.5 {
		t.Fatalf("HideCountFunc=true did not resize trigger to 24x24: %+v", compactBounds)
	}
	if !h.Focused("Tasks") {
		t.Fatal("HideCountFunc false->true lost trigger focus")
	}

	// Switch true -> false: restores text, full width, height, and focus, and still opens popover.
	hideCount.Set(false)
	h.Frame()
	restoredBounds := h.MustAccessByRole(ui.RoleButton, "Tasks").Bounds
	if !slices.Contains(h.Texts(), "1 / 2") || restoredBounds.W <= 26 || restoredBounds.H < 27 {
		t.Fatalf("HideCountFunc=false did not restore full trigger: bounds=%+v texts=%v", restoredBounds, h.Texts())
	}
	if !h.Focused("Tasks") {
		t.Fatal("HideCountFunc true->false lost trigger focus")
	}
	h.Key(0, ui.KeyEnter)
	if !st.IsOpen() {
		t.Fatal("popover failed to open after HideCountFunc round-trip")
	}
}

func TestChecklistDynamicThemedSubtreeAndConstantClosures(t *testing.T) {
	sub := ui.NewSignal(theme.Theme(false))
	var rail ui.Element
	h := testkit.New(t, func() {
		ui.Themed(sub).Children(func() {
			ui.Column().Style(s.Width(320), s.Padding(12), s.Gap(8)).Children(func() {
				rail = checklist.TodoRail(checklist.TodoOptions{
					ItemsFunc:        func() []checklist.TodoItem { return []checklist.TodoItem{{ID: "x", Status: checklist.TodoCompleted}} },
					ReduceMotionFunc: func() bool { return true },
				})
				checklist.TaskChecklist(checklist.TaskChecklistOptions{
					TitleFunc: func() string { return "Static Title" },
					ItemsFunc: func() []checklist.TaskChecklistItem {
						return []checklist.TaskChecklistItem{{ID: "1", Title: "One", State: status.StatusDone}}
					},
					ShowSummaryFunc:  func() bool { return true },
					ReduceMotionFunc: func() bool { return true },
				})
			})
		})
	}, testkit.WithSize(360, 200), testkit.WithMode(theme.AppearanceLight))

	rb := rail.Bounds()
	lightPx := h.Image().RGBAAt(int(rb.X+rb.W/2), int(rb.Y+1))
	sub.Set(theme.Theme(true))
	h.Frame()
	h.Frame()
	darkPx := h.Image().RGBAAt(int(rb.X+rb.W/2), int(rb.Y+1))
	if lightPx == darkPx {
		t.Fatalf("dynamic ui.Themed subtree did not update TodoRail color: %v", lightPx)
	}
	h.Advance(time.Second)
	if motionPending(h) {
		t.Fatal("settled themed checklist left frames/timers pending")
	}
}

func TestTodoPopoverStateFuncNilGapAndHideCount(t *testing.T) {
	st := checklist.NewTodoState()
	cur := ui.NewSignal(st)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			checklist.TodoPopover(nil, checklist.TodoOptions{
				StateFunc:    cur.Get,
				Items:        []checklist.TodoItem{{ID: "a", Title: "Step", Status: checklist.TodoCompleted}},
				HideCount:    true,
				ReduceMotion: true,
			})
		})
	}, testkit.WithSize(320, 200))
	h.SetLocale("en")

	btn := h.MustAccessByRole(ui.RoleButton, "All done")
	pt := ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2}
	// Press trigger, swap StateFunc A -> nil -> A, then release: stale press retires.
	h.Press(pt, 0)
	cur.Set(nil)
	cur.Set(st)
	h.Release(pt)
	if st.IsOpen() {
		t.Fatal("A->nil->A mid-press opened stale TodoPopover state")
	}

	// Fresh click opens normally.
	h.ClickAt(pt)
	if !st.IsOpen() {
		t.Fatal("fresh click after A->nil->A did not open TodoPopover")
	}
}
