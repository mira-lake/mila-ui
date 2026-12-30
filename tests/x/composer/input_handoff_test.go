package composer_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestDraftNativeInputHandoff(t *testing.T) {
	for _, tc := range []struct{ name, prefix string }{
		{"clear", ""},
		{"replace", "new"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newCompletionInputTest(t)
			f.opts.SubmitShortcut = composer.SubmitEnter
			f.onSubmit = func(ev composer.SubmitEvent) {
				if ev.Text != "old" {
					t.Fatalf("submitted %q", ev.Text)
				}
				if tc.prefix == "" {
					f.state.ClearDraft()
				} else {
					f.state.ReplaceDraft(tc.prefix)
				}
			}
			f.remount()
			f.MustFocus("Message composer")
			f.Type("old")
			f.batch(func() { f.Key(0, ui.KeyEnter) }, func() {
				// Deliver successive commits through the window's text client
				// without advancing a frame between characters.
				for _, r := range "abcxyz" {
					client := f.TextInputState().Client
					if client == nil {
						t.Fatal("missing text input client")
					}
					client.ReplaceText(nil, string(r))
				}
			})
			want := tc.prefix + "abcxyz"
			a, z := f.editor.TextSelection()
			if f.state.Text != want || a != len(want) || z != a || !f.editor.Focused() {
				t.Fatalf("draft %q, want %q, caret %d..%d, focused=%v", f.state.Text, want, a, z, f.editor.Focused())
			}
			f.Key(ui.Cmd, ui.KeyZ)
			if f.state.Text != tc.prefix {
				t.Fatalf("undo restored %q, want %q", f.state.Text, tc.prefix)
			}
			f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
			if f.state.Text != want {
				t.Fatalf("redo restored %q, want %q", f.state.Text, want)
			}
		})
	}
}
