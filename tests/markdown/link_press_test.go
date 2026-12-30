package markdown_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/markdown"
)

func TestReaderLinkPressDuringTailUpdate(t *testing.T) {
	src := ui.NewSignal("[Read](notes.md)\n\nFirst ▌")
	var st markdown.State
	var got string
	st.Native.OnLink = func(s string) bool { got = s; return true }
	h := testkit.New(t, func() { markdown.Reader(&st, src, markdown.ReaderOptions{}) }, testkit.WithReduceMotion(true))
	h.SettleFrames(3)
	r := h.MustFind("Read")
	p := ui.Point{X: r.X + 4, Y: r.Center().Y}
	h.Press(p, 0)
	src.Set("[Read](notes.md)\n\nFirst second ▌")
	h.SettleFrames(3)
	h.Release(p)
	if got != "notes.md" {
		t.Fatalf("opened %q", got)
	}
}
