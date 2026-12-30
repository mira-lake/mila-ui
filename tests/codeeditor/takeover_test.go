package codeeditor_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestComposingEditorTakeover(t *testing.T) {
	st := editor.State{Buffer: editor.NewBuffer("hello")}
	key := ui.NewSignal(0)
	var input ui.Element
	h := testkit.New(t, func() {
		ui.DynamicOn(key.Get, func(int) { input = codeeditor.CodeEditor(&st, codeeditor.Options{}) })
	})
	input.Focus()
	h.Compose("ni", 2)
	key.Set(1)
	h.Frame()
	if !st.Composing() {
		t.Error("takeover ended composition")
	}
	h.Type("你")
	if got := st.Buffer.String(); got != "你hello" {
		t.Fatalf("committed text = %q", got)
	}
}

func TestMarkdownSourceCompositionAcrossAppearance(t *testing.T) {
	for _, change := range []string{"style", "color"} {
		t.Run(change, func(t *testing.T) {
			var st markdowneditor.State
			st.SetMode(markdowneditor.ModeSource)
			st.SetMarkdown("abc")
			var edits []string
			h := testkit.New(t, func() {
				markdowneditor.MarkdownEditor(&st, markdowneditor.Options{Label: prop.Str("Draft"), OnChange: func(text string) { edits = append(edits, text) }})
			}, testkit.WithSize(940, 500), testkit.WithReduceMotion(true))
			h.MustFocus("Draft")
			h.Key(0, ui.KeyEnd)
			h.Compose("zh", 2)
			if change == "style" {
				st.SetCodeStyle(codeblock.CodeStyleGitHub)
			} else {
				st.SetColorMode(codeblock.CodeColorDark)
			}
			h.Frame()
			if !st.Composing() {
				t.Error("appearance change ended composition")
			}
			h.Type("中")
			if got := st.Markdown(); got != "abc中" || !slices.Equal(edits, []string{"abczh", "abc中"}) {
				t.Fatalf("text = %q, changes = %q", got, edits)
			}
		})
	}
}
