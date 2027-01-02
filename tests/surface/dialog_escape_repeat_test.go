package surface_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
)

func TestDialogRepeatEscapeDoesNotDismissAfterChildHandlesFirstPress(t *testing.T) {
	t.Run("SearchInput OnClear moves focus to another dialog button", func(t *testing.T) {
		open := ui.NewSignal(true)
		query := ui.NewSignal("hello")
		dismisses := 0
		var nextBtn ui.Element

		h := testkit.New(t, func() {
			surface.Dialog(open, surface.DialogOptions{
				Title:     prop.Str("Filter"),
				OnDismiss: func() { dismisses++ },
			}, func() {
				input.SearchInput(query, input.SearchOptions{
					Label: prop.Str("Search"),
					OnClear: func() {
						nextBtn.Focus()
					},
				}).AutoFocus()
			}, func() {
				nextBtn = ui.Button("Done")
			}, nil)
		}, testkit.WithSize(480, 360))

		if !h.Focused("Search") {
			t.Fatal("SearchInput did not receive initial focus")
		}

		// Hold Escape: first press clears SearchInput and moves focus to Done.
		// Repeat events in the same hold must not penetrate to dismiss Dialog.
		h.KeyPress(0, ui.KeyEscape)
		if query.Peek() != "" || !open.Peek() || dismisses != 0 || !h.Focused("Done") {
			t.Fatalf("after first Escape: query=%q open=%v dismisses=%d doneFocused=%v",
				query.Peek(), open.Peek(), dismisses, h.Focused("Done"))
		}
		h.KeyRepeat(0, ui.KeyEscape)
		h.KeyRepeat(0, ui.KeyEscape)
		h.KeyRelease(0, ui.KeyEscape)
		if !open.Peek() || dismisses != 0 {
			t.Fatalf("repeat Escape dismissed Dialog after OnClear moved focus: open=%v dismisses=%d",
				open.Peek(), dismisses)
		}

		// A fresh Escape press must still dismiss the Dialog and invoke OnDismiss once.
		h.Key(0, ui.KeyEscape)
		if open.Peek() || dismisses != 1 {
			t.Fatalf("fresh Escape did not dismiss Dialog: open=%v dismisses=%d", open.Peek(), dismisses)
		}
	})

	t.Run("SearchInput OnClear blurs focus completely", func(t *testing.T) {
		open := ui.NewSignal(true)
		query := ui.NewSignal("hello")
		dismisses := 0
		var ctx *ui.Context

		h := testkit.New(t, func() {
			ctx = ui.Current()
			surface.Dialog(open, surface.DialogOptions{
				Title:     prop.Str("Filter"),
				OnDismiss: func() { dismisses++ },
			}, func() {
				input.SearchInput(query, input.SearchOptions{
					Label: prop.Str("Search"),
					OnClear: func() {
						ctx.Blur()
					},
				}).AutoFocus()
			}, func() {
				ui.Button("Done")
			}, nil)
		}, testkit.WithSize(480, 360))

		h.KeyPress(0, ui.KeyEscape)
		if query.Peek() != "" || !open.Peek() || dismisses != 0 {
			t.Fatalf("after first Escape: query=%q open=%v dismisses=%d",
				query.Peek(), open.Peek(), dismisses)
		}
		h.KeyRepeat(0, ui.KeyEscape)
		h.KeyRepeat(0, ui.KeyEscape)
		h.KeyRelease(0, ui.KeyEscape)
		if !open.Peek() || dismisses != 0 {
			t.Fatalf("repeat Escape dismissed Dialog after OnClear blurred focus: open=%v dismisses=%d",
				open.Peek(), dismisses)
		}

		h.Key(0, ui.KeyEscape)
		if open.Peek() || dismisses != 1 {
			t.Fatalf("fresh Escape did not dismiss Dialog after blur: open=%v dismisses=%d",
				open.Peek(), dismisses)
		}
	})

	t.Run("nested child overlay takes first Escape and repeat does not close outer Dialog", func(t *testing.T) {
		outerOpen := ui.NewSignal(true)
		popOpen := ui.NewSignal(false)
		outerDismisses, popDismisses := 0, 0

		h := testkit.New(t, func() {
			surface.Dialog(outerOpen, surface.DialogOptions{
				Title:     prop.Str("Outer"),
				OnDismiss: func() { outerDismisses++ },
			}, func() {
				trigger := ui.Button("More").AutoFocus().OnClick(func() { popOpen.Set(true) })
				surface.PopoverWith(trigger, popOpen, surface.PopoverOptions{
					Label:     prop.Str("Details"),
					OnDismiss: func() { popDismisses++ },
				}, func() {
					ui.Button("Popover Action")
				})
			}, nil, nil)
		}, testkit.WithSize(480, 360))

		h.MustClick("More")
		if !popOpen.Peek() || !outerOpen.Peek() {
			t.Fatalf("expected child popover open: outer=%v pop=%v", outerOpen.Peek(), popOpen.Peek())
		}

		// First Escape closes only the child popover; held repeat must not close outer Dialog.
		h.KeyPress(0, ui.KeyEscape)
		if popOpen.Peek() || popDismisses != 1 || !outerOpen.Peek() || outerDismisses != 0 {
			t.Fatalf("first Escape: pop=%v(%d) outer=%v(%d)",
				popOpen.Peek(), popDismisses, outerOpen.Peek(), outerDismisses)
		}
		h.KeyRepeat(0, ui.KeyEscape)
		h.KeyRepeat(0, ui.KeyEscape)
		h.KeyRelease(0, ui.KeyEscape)
		if !outerOpen.Peek() || outerDismisses != 0 {
			t.Fatalf("repeat Escape closed outer Dialog after child popover closed: outer=%v dismisses=%d",
				outerOpen.Peek(), outerDismisses)
		}

		// Next fresh Escape dismisses outer Dialog.
		h.Key(0, ui.KeyEscape)
		if outerOpen.Peek() || outerDismisses != 1 {
			t.Fatalf("fresh Escape did not close outer Dialog: outer=%v dismisses=%d",
				outerOpen.Peek(), outerDismisses)
		}
	})
}
