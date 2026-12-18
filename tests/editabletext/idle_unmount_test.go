package editabletext_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/editabletext"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestEditableTextZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	for _, tc := range []struct {
		name      string
		multiline bool
	}{
		{"SingleLine", false},
		{"Multiline", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mounted := ui.NewSignal(true)
			var state editabletext.State
			source := ui.NewSignal(editabletext.Source{
				ID:       "doc-title-" + tc.name,
				Revision: 1,
				Value:    "Release checklist",
			})

			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(320), s.Gap(12), s.Padding(16)).Children(func() {
					ui.Show(mounted, func() {
						editabletext.Text(&state, source.Get, editabletext.Options{
							Label:     prop.Str("Document title"),
							Multiline: tc.multiline,
							OnConfirm: func(c editabletext.Change) error {
								cur := source.Peek()
								cur.Value = c.Value
								cur.Revision++
								source.Set(cur)
								return nil
							},
						}).Key("editabletext-idle-" + tc.name)
					})
					ui.Button("Outside focus target")
				})
			}, testkit.WithSize(400, 260))
			h.SetLocale("en")

			testkit.Settle(t, h, 120)
			testkit.AssertZeroIdleRepaints(t, h, 100)

			// Enter editing, commit an edit, move focus outside, and verify return to zero idle repaints.
			h.MustClick("Document title")
			if !state.Editing() {
				t.Fatal("EditableText did not enter editing mode on click")
			}
			h.Type("Updated checklist")
			if tc.multiline {
				h.Key(ui.Ctrl, ui.KeyEnter)
			} else {
				h.Key(0, ui.KeyEnter)
			}
			if state.Editing() {
				t.Fatal("EditableText did not exit editing mode on confirm")
			}
			h.MustClick("Outside focus target")
			testkit.Settle(t, h, 120)
			testkit.AssertZeroIdleRepaints(t, h, 100)

			// Re-enter active editing mode (focusing native text input/area) and verify clean unmount tears down timers.
			h.MustClick("Document title")
			if !state.Editing() {
				t.Fatal("EditableText did not re-enter editing mode before unmount")
			}
			h.SettleFrames(4)
			h.UnmountFocusedInput(mounted)
			testkit.AssertCleanUnmount(t, h, mounted)
		})
	}
}
