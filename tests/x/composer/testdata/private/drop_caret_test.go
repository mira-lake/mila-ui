package composer

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/internal/uishared/composerface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDropStaleProjection(t *testing.T) {
	ui.TakeTurn(t)
	s := NewState()
	defer s.Close()
	s.ReplaceDraft("old")
	b := composerBinding{state: s}
	tt := ui.NewTester(func() {
		b.ctx = ui.Current()
		b.gate = composerface.ObserveHostGate(ui.Column())
		b.frame = ui.NewSignal(&composerFrame{tok: theme.TokensOf().Peek()})
		b.editor = ui.TextArea(ui.NewSignal(syncDisplayProjection(s, resolvedOptions{}).Display))
	}, 640, 320)
	defer tt.Close()
	tt.Frame()
	at := b.editor.Bounds().Center()
	if _, ok := b.dropCaret(at); !ok {
		t.Fatal("missing fresh caret")
	}
	s.Text = "new text"
	if i, ok := b.dropCaret(at); ok {
		t.Fatalf("used stale caret %d", i)
	}
}
