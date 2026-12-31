package editabletext_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/editabletext"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestConfirmAncestorDisabledBetweenPressAndReleaseBlocksNoFrame(t *testing.T) {
	var st editabletext.State
	src := ui.NewSignal(editabletext.Source{ID: "item-1", Revision: 1, Value: "Original"})
	parentDisabled := ui.NewSignal(false)
	var changes []editabletext.Change

	h := testkit.New(t, func() {
		ui.Column().Disabled(parentDisabled.Get).Style(s.Width(300), s.Padding(12)).Children(func() {
			editabletext.Text(&st, src.Get, editabletext.Options{
				Label: prop.Str("Title"),
				OnConfirm: func(ch editabletext.Change) error {
					changes = append(changes, ch)
					cur := src.Peek()
					cur.Value = ch.Value
					cur.Revision++
					src.Set(cur)
					return nil
				},
			})
		})
	}, testkit.WithSize(360, 200))
	h.SetLocale("en")
	h.Frame()

	// Edit pencil press -> ancestor Disabled(true) -> release in-bounds (NO Frame) must not enter edit mode.
	editBtn := h.MustFind("Edit text: Title")
	editPt := ui.Point{X: editBtn.X + editBtn.W/2, Y: editBtn.Y + editBtn.H/2}
	h.Press(editPt, 0)
	parentDisabled.Set(true)
	h.Release(editPt)
	if st.Editing() {
		t.Fatal("disabled ancestor release on Edit button entered edit mode")
	}

	// Re-enable, enter edit mode, type draft, press Confirm, disable ancestor (NO Frame), release on Confirm.
	parentDisabled.Set(false)
	h.Frame()
	h.MustClick("Title")
	if !st.Editing() {
		t.Fatal("expected edit mode")
	}
	h.Type("Edited")
	confirmBtn := h.MustFind("Confirm text: Title")
	confirmPt := ui.Point{X: confirmBtn.X + confirmBtn.W/2, Y: confirmBtn.Y + confirmBtn.H/2}
	h.Press(confirmPt, 0)
	parentDisabled.Set(true)
	h.Release(confirmPt)
	if len(changes) != 0 {
		t.Fatalf("disabled ancestor release on Confirm still committed: %+v", changes)
	}

	// Re-enable, enter edit mode, press Confirm, disable ancestor, release OFF-button,
	// re-enable, re-enter edit mode, and confirm via keyboard Tab -> Enter.
	parentDisabled.Set(false)
	h.Frame()
	h.MustClick("Title")
	h.Type("Final")
	confirmBtn = h.MustFind("Confirm text: Title")
	confirmPt = ui.Point{X: confirmBtn.X + confirmBtn.W/2, Y: confirmBtn.Y + confirmBtn.H/2}
	h.Press(confirmPt, 0)
	parentDisabled.Set(true)
	h.Release(ui.Point{X: 2, Y: 2})
	parentDisabled.Set(false)
	h.Frame()

	h.MustClick("Title")
	h.Type("Final")
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyTab)
	if !h.Focused("Confirm text: Title") {
		t.Fatal("Tab did not focus confirm button after re-enable")
	}
	h.Key(0, ui.KeyEnter)
	if len(changes) != 1 || changes[0].Value != "Final" {
		t.Fatalf("expected keyboard Enter after re-enable to commit Final, got %+v", changes)
	}
}

func TestOffButtonConfirmReleaseDiscardsStaleIMESample(t *testing.T) {
	t.Run("marked-off-button-then-unmarked-keyboard", func(t *testing.T) {
		f, h := setup(t)
		h.MustClick("First")
		h.Type("Draft")
		h.Compose("ni", 2)

		p := confirmCenter(t, h)
		h.Press(p, 0)
		h.Release(ui.Point{X: 2, Y: 2}) // Normal off-button release (not CancelPress).

		// Finish composition, Tab to Confirm, press Enter: must commit on first press.
		h.Type("你")
		f.checkDraft(t, h, "Draft你")
		h.Key(0, ui.KeyTab)
		h.Key(0, ui.KeyTab)
		if !h.Focused("Confirm text: First") {
			t.Fatal("Tab did not focus confirm button")
		}
		h.Key(0, ui.KeyEnter)
		f.checkConfirmed(t, h, "Draft你")
	})

	t.Run("marked-off-button-then-unmarked-mouse", func(t *testing.T) {
		f, h := setup(t)
		h.MustClick("First")
		h.Type("Draft")
		h.Compose("ni", 2)

		p := confirmCenter(t, h)
		h.Press(p, 0)
		h.Release(ui.Point{X: 2, Y: 2})

		h.Type("你")
		f.checkDraft(t, h, "Draft你")
		h.MustClick("Confirm text: First")
		f.checkConfirmed(t, h, "Draft你")
	})

	t.Run("unmarked-off-button-then-marked-mouse", func(t *testing.T) {
		f, h := setup(t)
		h.MustClick("First")
		h.Type("Draft")

		// Unmarked off-button release must not leave a stale unmarked sample blocking marked detection.
		p := confirmCenter(t, h)
		h.Press(p, 0)
		h.Release(ui.Point{X: 2, Y: 2})

		// Start composing and click Confirm: must NOT commit while marked.
		h.Compose("ni", 2)
		h.Press(p, 0)
		h.Release(p)
		if len(f.changes) != 0 || !f.state[0].Editing() {
			t.Fatalf("stale unmarked off-button sample committed during IME composition: changes=%+v", f.changes)
		}

		// Finish composition and confirm cleanly.
		h.Type("你")
		f.checkDraft(t, h, "Draft你")
		h.MustClick("Confirm text: First")
		f.checkConfirmed(t, h, "Draft你")
	})

	t.Run("unmarked-off-button-then-marked-keyboard", func(t *testing.T) {
		f, h := setup(t)
		h.MustClick("First")
		h.Type("Draft")

		p := confirmCenter(t, h)
		h.Press(p, 0)
		h.Release(ui.Point{X: 2, Y: 2})

		h.Compose("ni", 2)
		h.Key(0, ui.KeyEnter)
		if len(f.changes) != 0 || !f.state[0].Editing() {
			t.Fatalf("keyboard Enter committed during IME composition after unmarked off-button release: changes=%+v", f.changes)
		}
		h.Type("你")
		h.Key(0, ui.KeyEnter)
		f.checkConfirmed(t, h, "Draft你")
	})
}
