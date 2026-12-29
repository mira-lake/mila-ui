package composer_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestEditorVerbatimCommands(t *testing.T) {
	const text = "12312[[1231]]"
	for _, mode := range []string{"copy", "cut", "block", "edge"} {
		t.Run(mode, func(t *testing.T) {
			f := newCompletionInputTest(t)
			f.opts.VerbatimWrap = prop.True
			f.state.ReplaceDraft(text)
			f.remount()
			click(t, f.Harness, "Message composer")
			switch mode {
			case "copy", "cut":
				f.Key(ui.Cmd, ui.KeyA)
				f.Command(mode)
				if got := f.Clipboard(); got != text {
					t.Fatalf("clipboard %q", got)
				}
				if mode == "copy" {
					f.Frame()
					if lo, hi := f.state.TextSelection(); lo != 0 || hi != len(text) {
						t.Fatalf("copy selection %d..%d", lo, hi)
					}
					return
				}
			case "block":
				f.editor.SetTextSelection(16, 16)
				f.Key(0, ui.KeyBackspace)
				f.Key(0, ui.KeyBackspace)
			case "edge":
				f.editor.SetTextSelection(6, 6)
				f.Key(0, ui.KeyBackspace)
			}
			if f.state.Text == text {
				t.Fatal("no deletion")
			}
			f.Key(ui.Cmd, ui.KeyZ)
			if f.state.Text != text {
				t.Fatalf("undo %q", f.state.Text)
			}
		})
	}
}
