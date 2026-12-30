package imageviewer_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestViewerKeyboardHandoff(t *testing.T) {
	for _, key := range []string{"enter", "popover", "escape"} {
		t.Run(key, func(t *testing.T) {
			dialog, pop := ui.NewSignal(false), ui.NewSignal(false)
			var st imageviewer.State
			bmp := solidBitmap(80, 60)
			h := testkit.New(t, func() {
				ui.Button("Open").OnClick(func() { dialog.Set(true) })
				ui.DialogBase(dialog, func(_, _ ui.Element) {
					imageviewer.Thumbnail(&st, imageviewer.Item{Image: bmp}, imageviewer.ThumbnailOptions{Width: 80, Height: 60, Label: prop.Str("Preview")}).AutoFocus()
					imageviewer.Viewer(&st, imageviewer.Options{Actions: func() {
						more := ui.Button("More").OnClick(func() { pop.Set(true) })
						ui.Popover(more, pop, func(ui.Element) { ui.Button("Save") })
					}})
				})
			}, testkit.WithSize(640, 440), testkit.WithReduceMotion(true))
			h.MustClick("Open")
			if !h.Focused("Preview") {
				t.Fatal("expected thumbnail focus")
			}
			hold := func(k ui.Key) {
				h.KeyPress(0, k)
				h.Advance(500 * time.Millisecond)
				h.KeyRepeat(0, k)
				h.KeyRelease(0, k)
			}
			switch key {
			case "enter":
				hold(ui.KeyEnter)
				if !st.IsOpen() {
					t.Fatal("held Enter closed viewer")
				}
				hold(ui.KeyEnter)
				if st.IsOpen() || !h.Focused("Preview") {
					t.Fatal("Enter on close did not return to thumbnail")
				}
			case "popover":
				h.Key(0, ui.KeyEnter)
				h.Key(ui.Shift, ui.KeyTab)
				h.Key(0, ui.KeyEnter)
				if !pop.Peek() {
					t.Fatal("expected popover")
				}
				hold(ui.KeyEscape)
				if !st.IsOpen() || pop.Peek() || !h.Focused("More") {
					t.Fatal("Escape bypassed popover")
				}
			case "escape":
				h.Key(0, ui.KeyEnter)
				if !st.IsOpen() {
					t.Fatal("Enter did not open viewer")
				}
				hold(ui.KeyEscape)
				if st.IsOpen() || !dialog.Peek() || !h.Focused("Preview") {
					t.Fatal("held Escape did not dismiss just the viewer")
				}
				h.Key(0, ui.KeyEscape)
				if dialog.Peek() {
					t.Fatal("new Escape did not dismiss dialog")
				}
			}
		})
	}
}
