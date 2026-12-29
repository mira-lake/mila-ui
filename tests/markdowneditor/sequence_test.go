package markdowneditor_test

import (
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestMarkdownEditSequence(t *testing.T) {
	r := rand.New(rand.NewPCG(731, 9))
	var st markdowneditor.State
	draft := "abc\n"
	st.SetMarkdown(draft)
	calls := 0
	tt := mountEditor(t, theme.AppearanceLight, &st, markdowneditor.Options{
		Label: prop.Str("Draft"),
		OnChange: func(md string) {
			if !st.Composing() {
				draft = md
				calls++
			}
		},
	}, 940, 500)
	rich := func() {
		st.SetMode(markdowneditor.ModeRich)
		tt.Frame()
		focus(t, tt, "Draft")
	}
	for step := range 100 {
		before, count := draft, calls
		action := r.IntN(10)
		switch action {
		case 0:
			focus(t, tt, "Draft")
			tt.Type("x")
		case 1:
			rich()
			d := st.Document()
			n := d.Text().Len() + 1
			d.SetSelection(r.IntN(n), r.IntN(n))
		case 2, 3:
			rich()
			tt.Compose("pin", 3)
			if action == 2 {
				tt.Type("q")
			} else {
				st.Dismiss()
			}
		case 4:
			rich()
			d := st.Document()
			d.SetSelection(0, 0)
			c := tt.TextInputState().Client
			caret := ui.TextInputRange{Start: 1, End: 1}
			c.SetMarkedText(nil, "a", caret)
			c.UnmarkText()
			tt.Frame()
			if draft != "a"+before || calls != count+1 {
				t.Fatalf("step %d: first commit %q after %q, notifications=%d", step, draft, before, calls-count)
			}
			before, count = draft, calls
			c.SetMarkedText(&ui.TextInputRange{End: 1}, "b", caret)
			st.Dismiss()
		case 5:
			st.Undo()
		case 6:
			st.Redo()
		case 7:
			if st.Mode() == markdowneditor.ModeSource {
				st.SetMode(markdowneditor.ModeRich)
			} else {
				st.SetMode(markdowneditor.ModeSource)
			}
		case 8:
			st.SetMode(markdowneditor.ModeSource)
			tt.Frame()
			src := st.SourceState()
			ending := "\r\n"
			if src.Buffer.LineEnding() == ending {
				ending = "\n"
			}
			src.Buffer.SetLineEnding(ending)
			// Programmatic writes belong to the host.
			draft = strings.ReplaceAll(strings.ReplaceAll(draft, "\r\n", "\n"), "\n", ending)
		case 9:
			draft = "fresh\n"
			st.SetMarkdown(draft)
		}
		tt.Frame()
		if st.Composing() || st.Markdown() != draft || (action == 3 || action == 4) && (draft != before || calls != count) {
			t.Fatalf("step %d action %d after %q: text=%q draft=%q notifications=%d", step, action, before, st.Markdown(), draft, calls-count)
		}
	}
}
