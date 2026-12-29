package tag_test

import (
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/tag"
)

func TestAnimatedTagsLocalWrapClick(t *testing.T) {
	items := append(sampleAnimatedItems()[:4], tag.AnimatedItem{ID: "long", Label: longReflowLabel})
	sel := ui.NewSignalFunc([]string{"search", "terminal", "git", "browser", "long"}, slices.Equal)
	width := ui.NewSignal(float32(940))
	var got []string
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(width.Get)).Children(func() {
			tag.AnimatedTags(sel, items, tag.AnimatedTagsOptions{Variant: tag.Outline, OnChange: func(ids []string) { got = ids }})
		})
	}, testkit.WithSize(940, 300), testkit.WithReduceMotion(false))
	h.SetLocale("en")
	h.SettleMotion(time.Second)
	r := h.MustAccessNamed("Remove Web Browser").Bounds
	p := ui.Point{X: r.X + r.W - 14.5, Y: r.Center().Y + .5}
	width.Set(640)
	h.Frame()
	h.Advance(2 * time.Millisecond)
	if !h.MustAccessNamed("Remove "+longReflowLabel).Bounds.Contains(p) || h.MustAccessNamed("Remove Web Browser").Bounds != r {
		t.Fatal("expected moving tag to overlap the stationary close mark")
	}
	h.Press(p, 0)
	h.SettleFrames(2)
	h.Release(p)
	want := []string{"search", "terminal", "git", "long"}
	if !slices.Equal(sel.Peek(), want) || !slices.Equal(got, want) {
		t.Fatalf("selected=%v change=%v, want %v", sel.Peek(), got, want)
	}
}
