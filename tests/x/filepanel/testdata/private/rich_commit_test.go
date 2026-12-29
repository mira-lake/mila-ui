package filepanel

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
)

func TestRichCommitAfterModeChange(t *testing.T) {
	w := newEffectHost(t, "rich.md", false, true)
	w.onChange = func() { w.state.Markdown.SetMode(markdowneditor.ModeSource) }
	w.Tester = ui.NewTester(func() { Panel(&w.state, w.data, w.opts) }, 760, 560)
	t.Cleanup(w.Close)
	w.Frame()
	for _, item := range w.AccessAll() {
		if item.Name == "rich.md" && item.Bounds.H > 40 {
			w.ClickAt(item.Bounds.Center())
			break
		}
	}
	w.Compose("文", 1)
	w.Frame()
	if !w.state.Markdown.Composing() {
		t.Fatal("missing composition")
	}
	input := codechrome.SavedMarkdown(&w.state.Markdown).CommitRich()
	if input.Valid() || w.state.Markdown.Mode() != markdowneditor.ModeSource {
		t.Fatalf("input valid=%t events=%v", input.Valid(), w.events)
	}
}
