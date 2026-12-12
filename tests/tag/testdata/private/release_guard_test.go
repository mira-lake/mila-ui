package tag

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestAnimatedTagsOffscreenProbeState(t *testing.T) {
	selected := ui.NewSignalFunc([]string{"search"}, func(a, b []string) bool {
		if len(a) != len(b) {
			return false
		}
		for i := range a {
			if a[i] != b[i] {
				return false
			}
		}
		return true
	})
	items := ui.NewSignalFunc([]AnimatedItem{
		{ID: "search", Label: "Code Search"},
		{ID: "term", Label: "Terminal"},
	}, func(a, b []AnimatedItem) bool {
		if len(a) != len(b) {
			return false
		}
		for i := range a {
			if a[i] != b[i] {
				return false
			}
		}
		return true
	})
	var root ui.Element
	var inView ui.Reader[bool]
	var rootSize ui.Reader[ui.Size]
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Size(400, 220), s.Overflow(s.Scroll)).Children(func() {
			ui.Column().Style(s.Width(360), s.Padding(12), s.Gap(8), s.NoShrink(true)).Children(func() {
				ui.Box().Style(s.Height(600), s.NoShrink(true))
				root = AnimatedTags(selected, items, AnimatedTagsOptions{ShowClear: true})
				inView = root.InView(ui.InViewOptions{})
				rootSize = root.Size()
			})
		})
	}, 400, 220)
	defer tt.Close()
	tt.Frame()
	if inView.Peek() || rootSize.Peek().Width <= 0 || rootSize.Peek().Height <= 0 {
		t.Fatalf("expected committed offscreen layout: inView=%v rootSize=%+v", inView.Peek(), rootSize.Peek())
	}
	if tt.Animating() || tt.FrameRequested() {
		t.Fatalf("offscreen AnimatedTags left frames pending at rest: anim=%v frameReq=%v", tt.Animating(), tt.FrameRequested())
	}
	before := tt.Stats()
	selected.Set([]string{"search", "term"})
	tt.Frame()
	after := tt.Stats()
	if tt.Animating() || tt.FrameRequested() || after.Moved != before.Moved {
		t.Fatalf("offscreen AnimatedTags ran transitions: anim=%v frameReq=%v moved=%d->%d",
			tt.Animating(), tt.FrameRequested(), before.Moved, after.Moved)
	}
}
