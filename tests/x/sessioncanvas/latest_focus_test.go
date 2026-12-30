package sessioncanvas_test

import (
	"image"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/sessioncanvas"
)

func TestLatestReturnsFocusToReadingTrack(t *testing.T) {
	var st sessioncanvas.State
	var canvas ui.Element
	height := ui.NewSignal(float32(1800))
	shortcuts := 0
	h := testkit.New(t, func() {
		ui.Shortcut(0, ui.KeyEnter, func() { shortcuts++ })
		ui.Column().Style(s.Size(s.Fill), s.Padding(12), s.Gap(14)).Children(func() {
			ui.Button("Before").AutoFocus()
			ui.Box().Style(s.Width(s.Fill), s.Height(540)).Children(func() {
				canvas = sessioncanvas.Canvas(&st, sessioncanvas.Options{
					LatestLabel: func() string { return "Latest" },
					Body:        func() { ui.Text("log").Style(s.Height(height.Get)) },
				})
			})
			ui.Button("After")
		})
	}, testkit.WithSize(800, 700), testkit.WithReduceMotion(true))
	h.Key(0, ui.KeyTab)
	if !h.Focused("Latest") {
		t.Fatal("Tab missed Latest")
	}
	h.KeyPress(0, ui.KeyEnter)
	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRelease(0, ui.KeyEnter)
	if shortcuts != 0 || !canvas.FocusWithin() || st.Scroll.Y() != st.Scroll.MaxY() {
		t.Fatalf("shortcuts=%d focused=%v y=%v", shortcuts, canvas.FocusWithin(), st.Scroll.Y())
	}
	h.Key(0, ui.KeyHome)
	if st.Scroll.Y() != 0 {
		t.Fatal("Home did not scroll to top")
	}
	h.KeyPress(0, ui.KeyDown)
	first := st.Scroll.Y()
	h.KeyRepeat(0, ui.KeyDown)
	h.KeyRelease(0, ui.KeyDown)
	if first <= 0 || st.Scroll.Y() <= first {
		t.Fatal("held Down did not scroll")
	}
	y := st.Scroll.Y()
	h.Key(0, ui.KeyPageDown)
	if st.Scroll.Y() <= y {
		t.Fatal("PageDown did not advance")
	}
	h.Key(0, ui.KeyEnd)
	if st.Scroll.Y() != st.Scroll.MaxY() {
		t.Fatal("End did not reach bottom")
	}
	h.Frame()
	focused := testkit.CloneRGBA(h.Image())
	h.Key(0, ui.KeyTab)
	if !h.Focused("After") {
		t.Fatal("Tab did not continue from canvas")
	}
	// Include the outside edge where a native keyboard focus ring would appear.
	b := canvas.Bounds()
	area := image.Rect(int(b.X), int(b.Y), int(b.X+b.W), int(b.Y+b.H)).Inset(-4)
	if n := diffCountInRect(focused, h.Image(), area); n != 0 {
		t.Fatalf("track focus changed %d pixels", n)
	}
	for _, v := range []float32{2000, 2100, 2200} {
		height.Set(v)
		h.Frame()
		if !h.Focused("After") {
			t.Fatal("stream stole focus")
		}
	}
	st.Scroll.ScrollTo(0, 0)
	h.Frame()
	st.FollowLatest()
	h.Frame()
	if !h.Focused("After") {
		t.Fatal("removing unfocused button stole focus")
	}
}
