package markdown_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/markdown"
)

func TestReaderLinkPressRequiresSameDocument(t *testing.T) {
	dir := ui.NewSignal("alpha")
	var st markdown.State
	var got string
	st.Native.OnLink = func(s string) bool {
		got = dir.Peek() + "/" + s
		return true
	}
	h := testkit.New(t, func() {
		markdown.Reader(&st, func() string {
			return "[Read](notes.md)\n\n" + dir.Get()
		}, markdown.ReaderOptions{})
	}, testkit.WithReduceMotion(true))

	h.SettleFrames(3)
	r := h.MustFind("Read")
	p := ui.Point{X: r.X + 4, Y: r.Center().Y}
	h.Press(p, 0)
	dir.Set("bravo")
	h.SettleFrames(3)
	h.MustFind("bravo")
	h.Release(p)

	if got != "" {
		t.Errorf("opened %q", got)
	}
	h.Press(p, 0)
	h.Release(p)
	if got != "bravo/notes.md" {
		t.Fatalf("fresh click opened %q", got)
	}
}
