package imageviewer_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
)

type toolbarCommand struct {
	label string
	key   ui.Key
}

func TestToolbarPressBelongsToOpening(t *testing.T) {
	preview, full := solidBitmap(1200, 600), solidBitmap(2400, 1200)
	for _, cmd := range []toolbarCommand{
		{"Zoom in", ui.KeyEqual},
		{"Zoom out", ui.KeyMinus},
		{"Fit to window", ui.Key0},
		{"Actual size", ui.Key1},
		{"Close image viewer", ui.KeyEscape},
	} {
		for _, change := range []string{"unchanged", "apply", "replace", "reopen"} {
			for _, timing := range []string{"at-release", "after-two-frames"} {
				t.Run(cmd.label+"/"+change+"/"+timing, func(t *testing.T) {
					testToolbarPress(t, cmd, change, timing == "after-two-frames", preview, full)
				})
			}
		}
	}
}

func testToolbarPress(t *testing.T, cmd toolbarCommand, change string, redraw bool, preview, full *ui.Bitmap) {
	t.Helper()
	var state imageviewer.State
	item := imageviewer.Item{Origin: imageviewer.Origin{Item: "first"}, Image: preview}
	open := func() imageviewer.Request {
		req := state.Open(item)
		if cmd.key == ui.Key0 {
			state.ActualSize() // Enable Fit on both openings.
		}
		return req
	}
	req := open()
	fit := float32(0.5) // 600 DIP stage for a 1200 px image.
	update := func() {
		switch change {
		case "apply":
			item.Image = full
			if !state.Apply(req, item) {
				t.Fatal("current request rejected the larger image")
			}
			fit = 0.25
		case "replace", "reopen":
			if change == "replace" {
				item.Origin.Item = "second"
			}
			req = open()
		}
	}
	tt := releaseToolbarPress(t, &state, cmd.label, update, redraw)
	if change == "replace" || change == "reopen" {
		wantFit := cmd.key != ui.Key0
		wantScale := fit
		if !wantFit {
			wantScale = 1
		}
		checkToolbarViewport(t, &state, req, wantFit, wantScale)

		if change == "reopen" {
			tt.Key(0, cmd.key)
		} else if err := tt.Click(cmd.label); err != nil {
			t.Fatal(err)
		}
	}
	if cmd.key == ui.KeyEscape {
		if state.IsOpen() {
			t.Fatal("close did not dismiss the viewer")
		}
		return
	}
	wantScale := fit
	switch cmd.key {
	case ui.KeyEqual:
		wantScale = fit * 1.5
	case ui.KeyMinus:
		wantScale = fit / 1.5
	case ui.Key1:
		wantScale = 1
	}
	checkToolbarViewport(t, &state, req, cmd.key == ui.Key0, wantScale)
}

func checkToolbarViewport(t *testing.T, s *imageviewer.State, req imageviewer.Request, fitted bool, scale float32) {
	t.Helper()
	if !s.IsOpen() || s.Request() != req || s.IsFitted() != fitted || s.EffectiveScale() != scale {
		t.Fatalf("open=%v request=%v fitted=%v scale=%v, want open request=%v fitted=%v scale=%v",
			s.IsOpen(), s.Request(), s.IsFitted(), s.EffectiveScale(), req, fitted, scale)
	}
}

func releaseToolbarPress(t *testing.T, state *imageviewer.State, label string, update func(), redraw bool) *ui.Tester {
	t.Helper()
	var afterViewer func()
	tt := ui.NewTester(func(c *ui.Context) {
		imageviewer.Viewer(c, state, imageviewer.Options{ReduceMotion: true})
		if afterViewer != nil {
			fn := afterViewer
			afterViewer = nil
			fn()
		}
	}, 648, 500)
	tt.SetLocale("en")
	button, ok := tt.AccessByRole(ui.RoleButton, label)
	if !ok || button.Disabled || !button.Focusable || button.Bounds.W <= 0 {
		t.Fatalf("expected enabled toolbar button %q, got %+v", label, button)
	}
	x, y := button.Bounds.X+button.Bounds.W/2, button.Bounds.Y+button.Bounds.H/2
	tt.Press(x, y)
	afterViewer = update
	if redraw {
		tt.Frame() // The host updates after the viewer has built.
		tt.Frame() // Commit the updated toolbar before releasing.
	}
	tt.Release(x, y)
	tt.Frame()
	return tt
}

func TestToolbarKeyboardActivationDuringUpdate(t *testing.T) {
	preview, full := solidBitmap(120, 60), solidBitmap(1200, 600)
	for _, input := range []struct {
		name string
		key  ui.Key
	}{{"shortcut", ui.KeyEqual}, {"enter", ui.KeyEnter}, {"space", ui.KeySpace}} {
		for _, change := range []string{"apply", "replace", "reopen"} {
			t.Run(input.name+"/"+change, func(t *testing.T) {
				var s imageviewer.State
				item := imageviewer.Item{Origin: imageviewer.Origin{Item: "first"}, Image: preview}
				req := s.Open(item)
				var update func()
				tt := ui.NewTester(func(c *ui.Context) {
					imageviewer.Viewer(c, &s, imageviewer.Options{ReduceMotion: true})
					if update != nil {
						update()
						update = nil
					}
				}, 648, 500)
				tt.SetLocale("en")
				focusZoomIn(t, tt)
				update = func() {
					item.Image = full
					switch change {
					case "apply":
						if !s.Apply(req, item) {
							t.Fatal("image upgrade rejected")
						}
					case "replace", "reopen":
						if change == "replace" {
							item.Origin.Item = "second"
						}
						req = s.Open(item)
					}
				}
				tt.Key(0, input.key)
				if change != "apply" {
					checkToolbarViewport(t, &s, req, true, 0.5)
					focusZoomIn(t, tt)
					tt.Key(0, input.key)
				}
				checkToolbarViewport(t, &s, req, false, 0.75)
			})
		}
	}
}

func focusZoomIn(t *testing.T, tt *ui.Tester) {
	t.Helper()
	for range 6 {
		if tt.Focused("Zoom in") {
			return
		}
		tt.Key(0, ui.KeyTab)
	}
	t.Fatal("Zoom in was unreachable by Tab")
}
