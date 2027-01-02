package todo_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/x/todo"
)

func TestTodoPopoverHeldEscapeInsideDialog(t *testing.T) {
	for _, startFocus := range []string{"inside", "trigger"} {
		t.Run(startFocus, func(t *testing.T) {
			dlgOpen := ui.NewSignal(true)
			var popup todo.State
			items := []todo.Item{
				{ID: "1", Title: "Plan work", Status: todo.InProgress},
				{ID: "2", Title: "Verify checks", Status: todo.Pending},
			}

			h := testkit.New(t, func() {
				surface.Dialog(dlgOpen, surface.DialogOptions{Title: prop.Str("Dialog")}, func() {
					todo.Popover(&popup, items, todo.Options{Title: prop.Str("Plan")})
				}, nil, nil)
			}, testkit.WithSize(560, 480), testkit.WithReduceMotion(true))
			h.SetLocale("en")

			h.MustFocus("Plan")
			h.Key(0, ui.KeyEnter)
			if !popup.IsOpen() {
				t.Fatal("precondition: todo popover did not open")
			}
			if startFocus == "inside" {
				h.MustFocus("Close todos")
			}

			h.KeyPress(0, ui.KeyEscape)
			if popup.IsOpen() {
				t.Fatal("initial Escape did not dismiss todo popover")
			}
			if !h.Focused("Plan") {
				t.Fatal("Escape dismissal did not restore focus to trigger")
			}
			if !dlgOpen.Peek() {
				t.Fatal("initial Escape closed outer dialog")
			}

			h.KeyRepeat(0, ui.KeyEscape)
			h.KeyRepeat(0, ui.KeyEscape)
			h.KeyRelease(0, ui.KeyEscape)
			if !dlgOpen.Peek() {
				t.Fatal("held Escape leaked from todo popover to outer dialog")
			}

			h.Key(0, ui.KeyEscape)
			if dlgOpen.Peek() {
				t.Fatal("fresh Escape after release did not close outer dialog")
			}
		})
	}
}

func TestTodoPopoverReopenedDuringHeldEscapeStaysOpen(t *testing.T) {
	dlgOpen := ui.NewSignal(true)
	var popup todo.State
	items := []todo.Item{
		{ID: "1", Title: "Draft", Status: todo.InProgress},
	}

	h := testkit.New(t, func() {
		surface.Dialog(dlgOpen, surface.DialogOptions{Title: prop.Str("Dialog")}, func() {
			todo.Popover(&popup, items, todo.Options{Title: prop.Str("Plan")})
		}, nil, nil)
	}, testkit.WithSize(560, 480), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	h.MustFocus("Plan")
	h.Key(0, ui.KeyEnter)
	if !popup.IsOpen() {
		t.Fatal("precondition: todo popover did not open")
	}

	h.KeyPress(0, ui.KeyEscape)
	if popup.IsOpen() || !dlgOpen.Peek() {
		t.Fatal("initial Escape did not dismiss only the popover")
	}

	popup.SetOpen(true)
	h.Frame()
	if !popup.IsOpen() {
		t.Fatal("precondition: programmatic reopen failed")
	}

	h.KeyRepeat(0, ui.KeyEscape)
	h.KeyRelease(0, ui.KeyEscape)
	if !popup.IsOpen() {
		t.Fatal("held Escape repeat dismissed popover reopened while key was still held")
	}
	if !dlgOpen.Peek() {
		t.Fatal("held Escape repeat closed outer dialog")
	}

	h.Key(0, ui.KeyEscape)
	if popup.IsOpen() || !dlgOpen.Peek() {
		t.Fatal("fresh Escape did not dismiss only the reopened popover")
	}
}

func TestTodoPopoverHeldEnterCloseAndTrigger(t *testing.T) {
	t.Run("close-button-held-enter", func(t *testing.T) {
		var popup todo.State
		items := []todo.Item{
			{ID: "1", Title: "Check logs", Status: todo.InProgress},
		}
		h := testkit.New(t, func() {
			todo.Popover(&popup, items, todo.Options{Title: prop.Str("Plan")})
		}, testkit.WithSize(520, 420), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		h.MustClick("Plan")
		if !popup.IsOpen() {
			t.Fatal("precondition: todo popover did not open")
		}
		h.MustFocus("Close todos")

		h.KeyPress(0, ui.KeyEnter)
		if popup.IsOpen() {
			t.Fatal("Enter on Close todos did not close popover")
		}
		if !h.Focused("Plan") {
			t.Fatal("Close todos did not return focus to trigger")
		}

		h.KeyRepeat(0, ui.KeyEnter)
		h.KeyRelease(0, ui.KeyEnter)
		if popup.IsOpen() {
			t.Fatal("held Enter on Close todos reopened popover via inherited repeat on trigger")
		}

		h.Key(0, ui.KeyEnter)
		if !popup.IsOpen() {
			t.Fatal("fresh Enter on trigger did not reopen popover")
		}
	})

	t.Run("trigger-held-enter", func(t *testing.T) {
		var popup todo.State
		items := []todo.Item{
			{ID: "1", Title: "Check logs", Status: todo.InProgress},
		}
		h := testkit.New(t, func() {
			todo.Popover(&popup, items, todo.Options{Title: prop.Str("Plan")})
		}, testkit.WithSize(520, 420), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.MustFocus("Plan")

		h.KeyPress(0, ui.KeyEnter)
		if !popup.IsOpen() {
			t.Fatal("initial Enter on trigger did not open popover")
		}
		h.KeyRepeat(0, ui.KeyEnter)
		h.KeyRelease(0, ui.KeyEnter)
		if !popup.IsOpen() {
			t.Fatal("held Enter on trigger oscillated popover back closed")
		}

		h.Key(0, ui.KeyEnter)
		if popup.IsOpen() {
			t.Fatal("fresh Enter on trigger did not close popover")
		}
	})
}
