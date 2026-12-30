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
						ui.Popover(more, pop, func(ui.Element) { ui.Button("Save").AutoFocus() })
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
				if !pop.Peek() || !h.Focused("Save") {
					t.Fatal("expected focus in popover")
				}
				hold(ui.KeyEscape)
				if !st.IsOpen() || pop.Peek() || !h.Focused("More") {
					t.Fatal("Escape bypassed popover")
				}
				h.Key(0, ui.KeyEscape)
				if st.IsOpen() || !dialog.Peek() || !h.Focused("Preview") {
					t.Fatal("next Escape did not dismiss just the viewer")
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

func TestThumbnailEscapeAcrossAnimatedReopen(t *testing.T) {
	var st imageviewer.State
	var repeats int
	bmp := solidBitmap(80, 60)
	h := testkit.New(t, func() {
		ui.Column().OnKey(func(k ui.KeyEvent) bool {
			if k.Key == ui.KeyEscape && k.Repeat {
				repeats++
			}
			return false
		}).Children(func() {
			imageviewer.Thumbnail(&st, imageviewer.Item{Image: bmp}, imageviewer.ThumbnailOptions{Label: prop.Str("Preview")})
			imageviewer.Viewer(&st, imageviewer.Options{})
		})
	}, testkit.WithSize(640, 440), testkit.WithReduceMotion(false))
	h.MustFocus("Preview")
	hold := func() {
		h.KeyPress(0, ui.KeyEscape)
		h.KeyRepeat(0, ui.KeyEscape)
		h.KeyRelease(0, ui.KeyEscape)
	}
	hold()
	if repeats != 1 {
		t.Error("thumbnail swallowed an unrelated Escape repeat")
	}
	for range 3 {
		h.Key(0, ui.KeyEnter)
		h.Advance(50 * time.Millisecond)
		if !st.IsOpen() {
			t.Fatal("Enter did not open viewer")
		}
		hold()
		if st.IsOpen() || !h.Focused("Preview") {
			t.Fatal("Escape did not return focus during animation")
		}
	}
	if repeats != 1 {
		t.Errorf("dismissal repeats reached host: %d", repeats)
	}
	hold()
	if repeats != 2 {
		t.Fatal("fresh Escape repeat did not reach host")
	}
}

func TestDismissAfterImageSwitch(t *testing.T) {
	for _, source := range []string{"expanded", "folded"} {
		for _, method := range []string{"escape", "close", "backdrop"} {
			t.Run(source+"/"+method, func(t *testing.T) {
				var state imageviewer.State
				var trigger imageviewer.Trigger
				first := imageviewer.Item{Origin: imageviewer.Origin{Item: "first"}, Image: solidBitmap(64, 64), Title: "First"}
				current := imageviewer.Item{Origin: imageviewer.Origin{Item: "current"}, Image: solidBitmap(64, 64), Title: "Current", Trigger: &trigger}
				folded := ui.NewSignal(false)
				focus := ui.NewSignal("")
				h := testkit.New(t, func() {
					c := ui.Current()
					ui.Row().IgnoreInput(folded.Get).AccessHidden(folded.Get).Children(func() {
						imageviewer.Thumbnail(&state, first, imageviewer.ThumbnailOptions{}).FocusBind(focus, "first")
						imageviewer.Thumbnail(&state, current, imageviewer.ThumbnailOptions{}).FocusBind(focus, "current")
					})
					imageviewer.Viewer(&state, imageviewer.Options{Actions: func() {
						id := state.Current().Origin.Item
						ui.Button("Next").Tooltip("Next").OnClick(func() { state.Open(current) })
						// The host reveals a folded source when the viewer releases its actions.
						ui.OnCleanup(func() {
							c.Post(func() {
								if !state.IsOpen() && folded.Peek() {
									folded.Set(false)
									focus.Set(id)
								}
							})
						})
					}})
				}, testkit.WithSize(800, 600), testkit.WithReduceMotion(false))
				h.SetLocale("en")
				h.MustClick("Inspect image: First")
				h.Advance(time.Second)
				h.MustClick("Next")
				h.Advance(time.Second)
				if state.Current().Origin != current.Origin {
					t.Fatal("image did not change")
				}
				folded.Set(source == "folded")
				h.Frame()
				switch method {
				case "escape":
					h.MustAccessByRole(ui.RoleTooltip, "Next")
					h.Key(0, ui.KeyEscape)
				case "close":
					h.MustClick("Close image viewer")
				case "backdrop":
					h.ClickAt(pt(12, 320))
				}
				h.Advance(time.Second)
				if state.IsOpen() || folded.Peek() || !h.Focused("Inspect image: Current") {
					t.Fatalf("open=%v folded=%v focus=%q", state.IsOpen(), folded.Peek(), focus.Peek())
				}
			})
		}
	}
}

func TestEscapeWithCloseTooltip(t *testing.T) {
	var state imageviewer.State
	h := testkit.New(t, func() {
		imageviewer.Thumbnail(&state, imageviewer.Item{Image: solidBitmap(64, 64)}, imageviewer.ThumbnailOptions{Label: prop.Str("Preview")})
		imageviewer.Viewer(&state, imageviewer.Options{})
	}, testkit.WithSize(640, 440), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.MustClick("Preview")
	h.MustHover("Close image viewer")
	h.Advance(time.Second)
	h.MustAccessByRole(ui.RoleTooltip, "Close image viewer")
	h.Key(0, ui.KeyEscape)
	if state.IsOpen() || !h.Focused("Preview") {
		t.Fatal("Escape left the viewer open or lost the thumbnail focus")
	}
}
