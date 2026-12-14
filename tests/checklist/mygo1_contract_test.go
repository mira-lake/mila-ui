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
	"github.com/mira-lake/mila-ui/ui/prop"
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
		checklist.TodoPopover(&tracked, []checklist.TodoItem(nil), checklist.TodoOptions{})
	}, testkit.WithSize(300, 200), testkit.WithReduceMotion(true))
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
						checklist.TaskChecklist(
							[]checklist.TaskChecklistItem{
								{ID: "a", Title: "Alpha", ActionLabel: "Run", State: status.StatusPending},
								{ID: "b", Title: "Beta", ActionLabel: "Run", State: status.StatusPending},
							},
							checklist.TaskChecklistOptions{
								OnAction: func(id string) { calls = append(calls, id) },
							},
						)
					})
				})
			}, testkit.WithSize(400, 260), testkit.WithReduceMotion(true))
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
					checklist.TodoPopover(stA, []checklist.TodoItem(nil), checklist.TodoOptions{Title: prop.Str("PlanA")})
					checklist.TodoPopover(stB, []checklist.TodoItem(nil), checklist.TodoOptions{Title: prop.Str("PlanB")})
				})
			}, testkit.WithSize(360, 200), testkit.WithReduceMotion(true))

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

func TestTodoPopoverChainedDisabledBlocksFocusAndActivation(t *testing.T) {
	st := checklist.NewTodoState()
	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12), s.Gap(8)).Children(func() {
			ui.Button("Anchor")
			checklist.TodoPopover(st, []checklist.TodoItem(nil), checklist.TodoOptions{
				Title: prop.Str("LockedTodos"),
			}).Disabled(true)
		})
	}, testkit.WithSize(320, 200), testkit.WithReduceMotion(true))

	btn := h.MustAccessByRole(ui.RoleButton, "LockedTodos")
	if !btn.Disabled {
		t.Fatal("caller-chained .Disabled(true) did not disable TodoPopover")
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

func TestTodoPopoverHideCountGeometryAndSemantics(t *testing.T) {
	st := checklist.NewTodoState()
	items := []checklist.TodoItem{
		{ID: "1", Title: "Done", Status: checklist.TodoCompleted},
		{ID: "2", Title: "Next", Status: checklist.TodoPending},
	}

	h := testkit.New(t, func() {
		ui.Row().Style(s.Padding(16), s.Gap(12)).Children(func() {
			checklist.TodoPopover(st, items, checklist.TodoOptions{
				Title:     prop.Str("CompactTasks"),
				HideCount: true,
			})
			checklist.TodoPopover(checklist.NewTodoState(), items, checklist.TodoOptions{
				Title: prop.Str("FullTasks"),
			})
		})
	}, testkit.WithSize(320, 240), testkit.WithReduceMotion(true))

	compactBounds := h.MustAccessByRole(ui.RoleButton, "CompactTasks").Bounds
	if compactBounds.W < 23.5 || compactBounds.W > 24.5 || compactBounds.H < 23.5 || compactBounds.H > 24.5 {
		t.Fatalf("HideCount=true did not size trigger to 24x24: %+v", compactBounds)
	}
	fullBounds := h.MustAccessByRole(ui.RoleButton, "FullTasks").Bounds
	if !slices.Contains(h.Texts(), "1 / 2") || fullBounds.W <= 26 || fullBounds.H < 27 {
		t.Fatalf("full trigger unexpected: bounds=%+v texts=%v", fullBounds, h.Texts())
	}
	if err := h.Click("CompactTasks"); err != nil {
		t.Fatal(err)
	}
	if !st.IsOpen() {
		t.Fatal("compact HideCount trigger did not open popover")
	}
}

func TestChecklistDynamicThemedSubtreeAndConstantClosures(t *testing.T) {
	sub := ui.NewSignal(theme.Theme(false))
	var rail ui.Element
	h := testkit.New(t, func() {
		ui.Themed(sub).Children(func() {
			ui.Column().Style(s.Width(320), s.Padding(12), s.Gap(8)).Children(func() {
				rail = checklist.TodoRail(func() []checklist.TodoItem {
					return []checklist.TodoItem{{ID: "x", Status: checklist.TodoCompleted}}
				})
				checklist.TaskChecklist(
					func() []checklist.TaskChecklistItem {
						return []checklist.TaskChecklistItem{{ID: "1", Title: "One", State: status.StatusDone}}
					},
					checklist.TaskChecklistOptions{
						Title:       prop.Str("Static Title"),
						ShowSummary: true,
					},
				)
			})
		})
	}, testkit.WithSize(360, 200), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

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
