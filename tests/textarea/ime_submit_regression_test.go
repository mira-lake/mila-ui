package textarea_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/textarea"
)

func TestTextAreaComposingCmdEnterDoesNotSubmit(t *testing.T) {
	for _, borderless := range []bool{false, true} {
		name := "bordered"
		if borderless {
			name = "borderless"
		}
		t.Run(name, func(t *testing.T) {
			dialogOpen := ui.NewSignal(true)
			value := ui.NewSignal("draft")
			ro := ui.NewSignal(false)
			submits := 0
			customKeys := 0
			textKeys := 0
			var ta *ui.TextAreaElement

			h := testkit.New(t, func() {
				surface.Dialog(dialogOpen, surface.DialogOptions{
					Title: prop.Str("Edit"),
				}, func() {
					ta = textarea.TextArea(value, textarea.Options{
						Label:      prop.Str("Notes"),
						ReadOnly:   ro.Get,
						Borderless: borderless,
					})
					ta.OnSubmit(func() { submits++ })
					ta.OnTextKey(func(k ui.TextKey) bool {
						if k.Key == ui.KeyTab && k.Mods == 0 {
							textKeys++
							return true
						}
						return false
					})
					ta.Element.OnKey(func(k ui.KeyEvent) bool {
						if k.Key == ui.KeyF2 {
							customKeys++
							return true
						}
						return false
					})
				}, nil, nil)
			}, testkit.WithSize(420, 280))
			h.Frame()

			h.MustClick("Notes")
			h.Key(ui.Ctrl, ui.KeyEnd)
			h.Compose("ni", 2)
			h.Frame()
			if !ta.Composing() {
				t.Fatal("expected active IME composition")
			}

			// Cmd+Enter during IME composition must not fire OnSubmit.
			h.Key(ui.Cmd, ui.KeyEnter)
			h.Frame()
			if submits != 0 {
				t.Fatalf("Cmd+Enter during IME composition fired OnSubmit (%d)", submits)
			}
			if !ta.Composing() {
				t.Fatal("Cmd+Enter unexpectedly terminated IME composition")
			}

			// Direct raw key delivery (KeyPress/KeyRelease) for Enter, Shift+Enter,
			// Cmd+Enter, and unmodified Escape during IME composition must neither
			// mutate/submit the editor nor dismiss an enclosing Dialog.
			for _, mods := range []ui.Modifiers{0, ui.Shift, ui.Cmd} {
				h.KeyPress(mods, ui.KeyEnter)
				h.KeyRelease(mods, ui.KeyEnter)
				h.Frame()
				if submits != 0 || value.Peek() != "draft" || !ta.Composing() {
					t.Fatalf("raw Enter (mods=%v) during IME composition leaked: submits=%d value=%q composing=%v",
						mods, submits, value.Peek(), ta.Composing())
				}
			}

			// Platform-filtered unmodified Escape and raw unmodified Escape must not
			// leak through to close the enclosing Dialog while composing.
			h.Key(0, ui.KeyEscape)
			h.Frame()
			if !dialogOpen.Peek() || !ta.Composing() {
				t.Fatalf("filtered Escape during IME composition failed: dialog=%v composing=%v", dialogOpen.Peek(), ta.Composing())
			}
			h.KeyPress(0, ui.KeyEscape)
			h.KeyRelease(0, ui.KeyEscape)
			h.Frame()
			if !dialogOpen.Peek() {
				t.Fatal("raw unmodified Escape during IME composition leaked and closed enclosing Dialog")
			}

			// Ending composition via ReadOnly still retires it cleanly.
			ro.Set(true)
			h.Frame()
			if ta.Composing() {
				t.Fatal("ReadOnly=true did not cancel IME composition")
			}
			ro.Set(false)
			h.Frame()

			// Outside composition, host OnKey, OnTextKey, and Cmd+Enter submit all work.
			h.Key(0, ui.KeyF2)
			if customKeys != 1 {
				t.Fatalf("host custom OnKey count = %d, want 1", customKeys)
			}
			h.Key(0, ui.KeyTab)
			if textKeys != 1 {
				t.Fatalf("host custom OnTextKey count = %d, want 1", textKeys)
			}
			h.Key(ui.Cmd, ui.KeyEnter)
			h.Frame()
			if submits != 1 {
				t.Fatalf("Cmd+Enter outside composition fired OnSubmit %d times, want 1", submits)
			}

			// Once composition has ended, a fresh Escape closes the enclosing Dialog.
			h.Key(0, ui.KeyEscape)
			h.Frame()
			if dialogOpen.Peek() {
				t.Fatal("fresh Escape after ending IME composition did not close enclosing Dialog")
			}
		})
	}
}
