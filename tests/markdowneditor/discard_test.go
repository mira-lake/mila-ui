package markdowneditor_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestRichDismissReplacement(t *testing.T) {
	for _, joined := range []bool{false, true} {
		name := "selection"
		if joined {
			name = "reconversion"
		}
		t.Run(name, func(t *testing.T) {
			var st markdowneditor.State
			st.SetMarkdown("abc")
			var changes []string
			tt := mountEditor(t, theme.AppearanceLight, &st, markdowneditor.Options{Label: prop.Str("Draft"), OnChange: func(md string) {
				changes = append(changes, md)
			}}, 940, 500)
			focus(t, tt, "Draft")
			doc := st.Document()
			want := "abc"
			var commits []string
			removed := ""
			client := tt.TextInputState().Client
			caret := ui.TextInputRange{Start: 1, End: 1}
			if joined {
				client.SetMarkedText(nil, "x", caret)
				client.UnmarkText()
				tt.Frame()
				want = "xabc"
				commits = []string{want}
				removed = "xbc"
			} else {
				tt.Key(ui.Cmd, ui.KeyA)
			}
			a, b := doc.Selection()
			if joined {
				client.SetMarkedText(&ui.TextInputRange{Start: 1, End: 2}, "y", caret)
			} else {
				tt.Compose("pin", 3)
			}
			tt.Frame()
			if !st.Composing() || st.Markdown() != removed {
				t.Fatalf("composing=%t markdown=%q", st.Composing(), st.Markdown())
			}
			st.Dismiss()
			tt.Frame()
			check := func(text string) {
				t.Helper()
				if st.Composing() || st.Markdown() != text || !slices.Equal(changes, commits) {
					t.Fatalf("text=%q changes=%q want %q changes=%q", st.Markdown(), changes, text, commits)
				}
			}
			check(want)
			focus(t, tt, "Draft")
			tt.Key(ui.Cmd|ui.Shift, ui.KeyZ)
			tt.Frame()
			check(want)
			if x, y := doc.Selection(); x != a || y != b || st.CanUndo() || st.CanRedo() {
				t.Fatalf("selection=%d..%d want %d..%d, redo=%t", x, y, a, b, st.CanRedo())
			}
			doc.SetSelection(0, 0)
			tt.Type("z")
			tt.Frame()
			commits = append(commits, "z"+want)
			check("z" + want)
			st.Undo()
			commits = append(commits, want)
			check(want)
			st.Redo()
			commits = append(commits, "z"+want)
			check("z" + want)
		})
	}
}

func TestRichDismissVirtualMarkKeepsHistory(t *testing.T) {
	var st markdowneditor.State
	st.SetMarkdown("abc")
	var changes []string
	tt := mountEditor(t, theme.AppearanceLight, &st, markdowneditor.Options{Label: prop.Str("Draft"), OnChange: func(md string) { changes = append(changes, md) }}, 940, 500)
	focus(t, tt, "Draft")
	tt.Type("x")
	st.Document().BreakUndoCoalescing()
	tt.Type("y")
	st.Undo()
	tt.Compose("pin", 3)
	tt.Frame()
	st.Dismiss()
	tt.Frame()
	if st.Composing() || st.Markdown() != "xabc" || !st.CanUndo() || !st.CanRedo() {
		t.Fatalf("after discard: %q undo=%t redo=%t", st.Markdown(), st.CanUndo(), st.CanRedo())
	}
	st.Undo()
	st.Redo()
	st.Redo()
	if want := []string{"xabc", "xyabc", "xabc", "abc", "xabc", "xyabc"}; !slices.Equal(changes, want) || st.Markdown() != "xyabc" {
		t.Fatalf("changes=%q text=%q", changes, st.Markdown())
	}
}
