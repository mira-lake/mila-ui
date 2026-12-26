package todo_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/todo"
)

func TestStateWindowFreeAndFirstReadTracking(t *testing.T) {
	var zero todo.State
	if zero.IsOpen() {
		t.Fatal("zero todo.State reported open")
	}
	zero.Dismiss()
	zero.SetOpen(true)
	if !zero.IsOpen() {
		t.Fatal("SetOpen(true) outside window did not open state")
	}
	zero.Dismiss()
	if zero.IsOpen() {
		t.Fatal("Dismiss outside window did not close state")
	}

	// Nil receiver safety.
	var nilState *todo.State
	if nilState.IsOpen() {
		t.Fatal("nil todo.State reported open")
	}
	nilState.SetOpen(true)
	nilState.Dismiss()

	// First tracked read on a fresh zero-value todo.State registers dependency.
	var tracked todo.State
	observed := 0
	h := testkit.New(t, func() {
		ui.Watch(tracked.IsOpen, func(_, _ bool) { observed++ })
		todo.Popover(&tracked, []todo.Item(nil), todo.Options{})
	}, testkit.WithSize(300, 200), testkit.WithReduceMotion(true))
	initial := observed
	tracked.SetOpen(true)
	h.Frame()
	if observed <= initial {
		t.Fatalf("first-read IsOpen did not subscribe to future SetOpen updates: observed=%d", observed)
	}
}

func TestPopoverSecondaryButtonCaptureDoesNotOpenSibling(t *testing.T) {
	for _, btn := range []int{1, 2} {
		t.Run(fmt.Sprintf("button=%d", btn), func(t *testing.T) {
			stA := todo.NewState()
			stB := todo.NewState()
			h := testkit.New(t, func() {
				ui.Row().Style(s.Padding(12), s.Gap(12)).Children(func() {
					todo.Popover(stA, []todo.Item(nil), todo.Options{Title: prop.Str("PlanA")})
					todo.Popover(stB, []todo.Item(nil), todo.Options{Title: prop.Str("PlanB")})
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
				t.Fatalf("button=%d capture opened sibling todo.Popover: A=%v B=%v", btn, stA.IsOpen(), stB.IsOpen())
			}
		})
	}
}

func TestPopoverChainedDisabledBlocksFocusAndActivation(t *testing.T) {
	st := todo.NewState()
	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12), s.Gap(8)).Children(func() {
			ui.Button("Anchor")
			todo.Popover(st, []todo.Item(nil), todo.Options{
				Title: prop.Str("LockedTodos"),
			}).Disabled(true)
		})
	}, testkit.WithSize(320, 200), testkit.WithReduceMotion(true))

	btn := h.MustAccessByRole(ui.RoleButton, "LockedTodos")
	if !btn.Disabled {
		t.Fatal("caller-chained .Disabled(true) did not disable todo.Popover")
	}
	for range 3 {
		h.Key(0, ui.KeyTab)
		if h.Focused("LockedTodos") {
			t.Fatal("caller-disabled todo.Popover took Tab focus")
		}
	}
	h.Key(0, ui.KeySpace)
	h.ClickAt(ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2})
	if st.IsOpen() {
		t.Fatal("caller-disabled todo.Popover opened on click/Space")
	}
}

func TestPopoverHideCountGeometryAndSemantics(t *testing.T) {
	st := todo.NewState()
	items := []todo.Item{
		{ID: "1", Title: "Done", Status: todo.Completed},
		{ID: "2", Title: "Next", Status: todo.Pending},
	}

	compact := ui.NewSignalFunc([]todo.Item{{ID: "task", Title: "Review"}}, nil)
	h := testkit.New(t, func() {
		ui.Row().Style(s.Padding(16), s.Gap(12)).Children(func() {
			todo.Popover(st, compact, todo.Options{
				Title:     prop.Str("CompactTasks"),
				HideCount: true,
			})
			todo.Popover(todo.NewState(), items, todo.Options{
				Title: prop.Str("FullTasks"),
			})
		})
	}, testkit.WithSize(320, 240), testkit.WithReduceMotion(true))

	h.SetLocale("en")
	compactBounds := h.MustAccessByRole(ui.RoleButton, "CompactTasks").Bounds
	if compactBounds.W < 23.5 || compactBounds.W > 24.5 || compactBounds.H < 23.5 || compactBounds.H > 24.5 {
		t.Fatalf("HideCount=true did not size trigger to 24x24: %+v", compactBounds)
	}
	fullBounds := h.MustAccessByRole(ui.RoleButton, "FullTasks").Bounds
	if !slices.Contains(h.Texts(), "1 / 2") || fullBounds.W <= 26 || fullBounds.H < 27 {
		t.Fatalf("full trigger unexpected: bounds=%+v texts=%v", fullBounds, h.Texts())
	}
	h.MoveTo(compactBounds.Center())
	for done := 0; done <= 1; done++ {
		if done == 1 {
			compact.Set([]todo.Item{{ID: "task", Title: "Review", Status: todo.Completed}})
		}
		h.Advance(time.Second)
		summary := fmt.Sprintf("%d of 1 completed", done)
		if desc := h.MustAccessByRole(ui.RoleButton, "CompactTasks").Description; desc != summary || h.HasText(fmt.Sprintf("%d / 1", done)) {
			t.Fatalf("compact description=%q texts=%v", desc, h.Texts())
		}
		h.MustAccessByRole(ui.RoleTooltip, "CompactTasks · "+summary)
	}
	if err := h.Click("CompactTasks"); err != nil {
		t.Fatal(err)
	}
	if !st.IsOpen() {
		t.Fatal("compact HideCount trigger did not open popover")
	}
}

func TestRailDynamicThemedSubtree(t *testing.T) {
	sub := ui.NewSignal(theme.Theme(false))
	var rail ui.Element
	h := testkit.New(t, func() {
		ui.Themed(sub).Children(func() {
			ui.Column().Style(s.Width(320), s.Padding(12), s.Gap(8)).Children(func() {
				rail = todo.Rail(func() []todo.Item {
					return []todo.Item{{ID: "x", Status: todo.Completed}}
				})
			})
		})
	}, testkit.WithSize(360, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

	rb := rail.Bounds()
	lightPx := h.Image().RGBAAt(int(rb.X+rb.W/2), int(rb.Y+1))
	sub.Set(theme.Theme(true))
	h.Frame()
	h.Frame()
	darkPx := h.Image().RGBAAt(int(rb.X+rb.W/2), int(rb.Y+1))
	if lightPx == darkPx {
		t.Fatalf("dynamic ui.Themed subtree did not update todo.Rail color: %v", lightPx)
	}
	h.Advance(time.Second)
	if testkit.MotionPending(h) {
		t.Fatal("settled themed todo.Rail left frames/timers pending")
	}
}
