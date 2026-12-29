package markdown_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestStreamingFindReturnsToReader(t *testing.T) {
	var st markdown.State
	stream := ui.NewSignal(false)
	h := testkit.New(t, func() {
		markdown.Reader(&st, "second", markdown.ReaderOptions{
			Title:     prop.Str("test"),
			Find:      true,
			Streaming: stream.Get,
			Controls:  true,
		})
	}, testkit.WithSize(640, 640), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(4)

	h.MustFocus("Find in document")
	stream.Set(true)
	h.SettleFrames(4)
	if st.View() == nil || !ui.Untrack(st.View().Element.Focused) {
		t.Fatal("expected focus on reader")
	}
}
