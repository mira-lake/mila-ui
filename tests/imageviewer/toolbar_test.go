package imageviewer_test

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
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

func TestToolbarRTLWideWithActionsDoesNotWrap(t *testing.T) {
	var state imageviewer.State
	state.Open(imageviewer.Item{
		Origin: imageviewer.Origin{Item: "rtl-wide"},
		Image:  solidBitmap(800, 600),
	})
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Direction(ui.RightToLeft).Children(func() {
			imageviewer.Viewer(c, &state, imageviewer.Options{
				ReduceMotion: true,
				Actions: func() {
					button.Button(c.Key("dl"), "Download", button.Options{
						Style: button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: true},
					})
				},
			})
		})
	}, 800, 500)
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	closeBtn, ok := tt.AccessByRole(ui.RoleButton, "Close image viewer")
	if !ok {
		t.Fatal("missing close button")
	}
	dlBtn, ok := tt.AccessByRole(ui.RoleButton, "Download")
	if !ok {
		t.Fatal("missing Download action button")
	}
	if closeBtn.Bounds.X >= 400 {
		t.Fatalf("RTL toolbar did not anchor to end (left) edge: close=%+v", closeBtn.Bounds)
	}
	if math.Abs(float64(dlBtn.Bounds.Y-closeBtn.Bounds.Y)) > 4 {
		t.Fatalf("RTL wide toolbar falsely wrapped Actions onto a second row: close=%+v download=%+v", closeBtn.Bounds, dlBtn.Bounds)
	}
	if closeBtn.Bounds.X+closeBtn.Bounds.W > dlBtn.Bounds.X {
		t.Fatalf("expected close button to sit to the left of Download in RTL: close=%+v download=%+v", closeBtn.Bounds, dlBtn.Bounds)
	}
}

func TestToolbarRTLNarrowOverflowStacksAndRecoversOnWiden(t *testing.T) {
	var state imageviewer.State
	state.Open(imageviewer.Item{
		Origin: imageviewer.Origin{Item: "rtl-narrow"},
		Image:  solidBitmap(800, 600),
	})
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Direction(ui.RightToLeft).Children(func() {
			imageviewer.Viewer(c, &state, imageviewer.Options{
				ReduceMotion: true,
				Actions: func() {
					button.Button(c.Key("act1"), "Export PNG", button.Options{
						Style: button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: true},
					}).Width(130)
					button.Button(c.Key("act2"), "Copy Link", button.Options{
						Style: button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: true},
					}).Width(130)
				},
			})
		})
	}, 480, 500)
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()
	tt.Frame()

	closeBtn, ok := tt.AccessByRole(ui.RoleButton, "Close image viewer")
	if !ok {
		t.Fatal("missing close button")
	}
	act1, ok := tt.AccessByRole(ui.RoleButton, "Export PNG")
	if !ok {
		t.Fatal("missing Export PNG button")
	}
	act2, ok := tt.AccessByRole(ui.RoleButton, "Copy Link")
	if !ok {
		t.Fatal("missing Copy Link button")
	}
	// At 480 DIP (> 420 narrowBar threshold), two 130-DIP actions overflow the single RTL row and must stack below.
	if act1.Bounds.Y < closeBtn.Bounds.Y+closeBtn.Bounds.H-0.5 || act2.Bounds.Y < closeBtn.Bounds.Y+closeBtn.Bounds.H-0.5 {
		t.Fatalf("expected RTL overflow to stack Actions below Close without overlap: close=%+v act1=%+v act2=%+v",
			closeBtn.Bounds, act1.Bounds, act2.Bounds)
	}
	for name, b := range map[string]ui.Rect{"close": closeBtn.Bounds, "act1": act1.Bounds, "act2": act2.Bounds} {
		if b.X < 10-0.5 || b.X+b.W > 480-10+0.5 {
			t.Fatalf("stacked RTL toolbar button %s escaped viewport padding: %+v", name, b)
		}
	}

	// Widening past stackedAtW+24 must recover onto a single row in RTL order.
	tt.SetSize(800, 500)
	tt.Frame()
	tt.Frame()

	closeWide, ok := tt.AccessByRole(ui.RoleButton, "Close image viewer")
	if !ok {
		t.Fatal("missing close button after widen")
	}
	act1Wide, ok := tt.AccessByRole(ui.RoleButton, "Export PNG")
	if !ok {
		t.Fatal("missing Export PNG button after widen")
	}
	act2Wide, ok := tt.AccessByRole(ui.RoleButton, "Copy Link")
	if !ok {
		t.Fatal("missing Copy Link button after widen")
	}
	if math.Abs(float64(act1Wide.Bounds.Y-closeWide.Bounds.Y)) > 4 || math.Abs(float64(act2Wide.Bounds.Y-closeWide.Bounds.Y)) > 4 {
		t.Fatalf("widened RTL toolbar did not recover to single row: close=%+v act1=%+v act2=%+v",
			closeWide.Bounds, act1Wide.Bounds, act2Wide.Bounds)
	}
	if closeWide.Bounds.X+closeWide.Bounds.W > act1Wide.Bounds.X || closeWide.Bounds.X+closeWide.Bounds.W > act2Wide.Bounds.X {
		t.Fatalf("widened RTL toolbar order invalid: close=%+v act1=%+v act2=%+v",
			closeWide.Bounds, act1Wide.Bounds, act2Wide.Bounds)
	}
}
