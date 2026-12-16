package imageviewer_test

import (
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestZoomCommandsBeforeFirstImageCompose(t *testing.T) {
	for _, loadLate := range []bool{false, true} {
		name := "before first layout"
		if loadLate {
			name = "while loading"
		}
		t.Run(name, func(t *testing.T) {
			var state imageviewer.State
			item := imageviewer.Item{Title: "Large image", Image: solidBitmap(1600, 1000)}
			first := item
			if loadLate {
				first.Image = nil
				first.Loading = true
			}
			req := state.Open(first)
			view := func() {
				imageviewer.Viewer(&state, imageviewer.Options{})
			}
			var h *testkit.Harness
			if loadLate {
				h = testkit.New(t, view, testkit.WithSize(800, 600), testkit.WithReduceMotion(true))
			}
			state.ZoomIn()
			state.ZoomIn()
			if !state.Apply(req, item) {
				t.Fatal("image delivery was rejected")
			}
			if h == nil {
				h = testkit.New(t, view, testkit.WithSize(800, 600), testkit.WithReduceMotion(true))
			}
			h.Frame()
			// The 752-DIP stage width limits fit to .47; two steps yield 1.0575.
			if scale := state.EffectiveScale(); scale < 1.0574 || scale > 1.0576 {
				t.Fatalf("two zoom commands yielded %.6f, want 1.0575", scale)
			}
		})
	}
}

func TestOutwardZoomAtFitFloorKeepsFitMode(t *testing.T) {
	var state imageviewer.State
	state.Open(imageviewer.Item{Image: solidBitmap(9000, 10)})
	h := testkit.New(t, func() {
		imageviewer.Viewer(&state, imageviewer.Options{})
	}, testkit.WithSize(800, 600), testkit.WithReduceMotion(true))
	initial := state.EffectiveScale()
	if initial >= .1 {
		t.Fatalf("test image fit scale %.4f must be below manual floor", initial)
	}
	state.ZoomOut()
	h.Frame()
	if !state.IsFitted() || state.EffectiveScale() != initial {
		t.Fatalf("zooming out at the fitted floor changed mode or scale: fit=%v scale=%.4f", state.IsFitted(), state.EffectiveScale())
	}
}

func TestManualScaleBelowFloorSurvivesResize(t *testing.T) {
	var state imageviewer.State
	state.Open(imageviewer.Item{Image: solidBitmap(12000, 10)})
	h := testkit.New(t, func() {
		imageviewer.Viewer(&state, imageviewer.Options{})
	}, testkit.WithSize(800, 600), testkit.WithReduceMotion(true))
	state.ZoomIn()
	h.Frame()
	scale := state.EffectiveScale()
	if state.IsFitted() || scale >= .1 {
		t.Fatalf("expected manual step below .1, got fit=%v scale=%.4f", state.IsFitted(), scale)
	}
	h.Resize(1600, 600)
	if got := state.EffectiveScale(); got != scale {
		t.Fatalf("resize changed manual zoom from %.4f to %.4f", scale, got)
	}
}

func TestViewerReplacementDropsPreviousFlightImmediately(t *testing.T) {
	fill := func(w, h int, ink color.RGBA) *ui.Bitmap {
		img := image.NewRGBA(image.Rect(0, 0, w, h))
		for y := range h {
			for x := range w {
				img.SetRGBA(x, y, ink)
			}
		}
		return ui.NewBitmap(img)
	}
	red := color.RGBA{R: 240, G: 30, B: 25, A: 255}
	blue := color.RGBA{R: 25, G: 30, B: 240, A: 255}
	for _, sameOrigin := range []bool{false, true} {
		name := "new occurrence"
		if sameOrigin {
			name = "reopened occurrence"
		}
		t.Run(name, func(t *testing.T) {
			var state imageviewer.State
			first := imageviewer.Item{Origin: imageviewer.Origin{Item: "first"}, Image: fill(300, 160, red)}
			state.Open(first)
			h := testkit.New(t, func() {
				imageviewer.Viewer(&state, imageviewer.Options{})
			}, testkit.WithSize(800, 600))
			h.Advance(time.Second)
			if got := h.Image().RGBAAt(300, 320); got != red {
				t.Fatalf("sample must begin inside the original image, got %v", got)
			}
			origin := first.Origin
			if !sameOrigin {
				origin.Item = "second"
			}
			state.Open(imageviewer.Item{Origin: origin, Image: fill(60, 40, blue)})
			h.Frame()
			got := h.Image().RGBAAt(300, 320)
			if got.R > got.B+30 || got.B > got.R+30 {
				t.Fatalf("replacement carried the previous flight size or pixels into the margin: %v", got)
			}
		})
	}
}

func TestHideCaptionKeepsOnlyStatusInFooter(t *testing.T) {
	var state imageviewer.State
	state.Open(imageviewer.Item{
		Image: solidBitmap(80, 60), Title: "Private title", Caption: "Private caption",
		Metadata: "Private metadata", Error: "Image upgrade failed",
	})
	h := testkit.New(t, func() {
		imageviewer.Viewer(&state, imageviewer.Options{Label: prop.Str("Image preview"), HideCaption: true})
	}, testkit.WithSize(800, 600), testkit.WithReduceMotion(true))
	if !h.HasText("Image upgrade failed") {
		t.Fatal("status should stay visible when captions are hidden")
	}
	for _, label := range []string{"Private title", "Private caption", "Private metadata"} {
		if h.HasText(label) {
			t.Fatalf("HideCaption exposed %q alongside status", label)
		}
	}
}

func TestTallImageFitDoesNotEnlargeSubpixelWidth(t *testing.T) {
	var state imageviewer.State
	state.Open(imageviewer.Item{Image: solidBitmap(1, 1200)})
	h := testkit.New(t, func() {
		imageviewer.Viewer(&state, imageviewer.Options{})
	}, testkit.WithSize(800, 600), testkit.WithReduceMotion(true))
	h.Advance(250 * time.Millisecond)
	// The fitted image starts at y=64. Its width is below one DIP, but
	// enlarging the width to one must not enlarge the entire fitted image.
	h.ClickAt(pt(400, 42))
	if state.IsOpen() {
		t.Fatal("fitted image incorrectly covered the stage's top margin")
	}
}

func TestImageDragContinuesFromPanAfterWheelZoom(t *testing.T) {
	var state imageviewer.State
	state.Open(imageviewer.Item{Image: solidBitmap(1000, 700)})
	h := testkit.New(t, func() {
		imageviewer.Viewer(&state, imageviewer.Options{})
	}, testkit.WithSize(800, 600), testkit.WithReduceMotion(true))
	state.ActualSize()
	h.Frame()
	h.Press(pt(360, 320), 0)
	h.MoveTo(pt(410, 320))
	h.Wheel(pt(410, 320), 0, -120, false, 0)
	before, _ := state.Pan()
	h.MoveTo(pt(420, 320))
	h.Release(pt(420, 320))
	x, _ := state.Pan()
	if before == 50 {
		t.Fatal("wheel zoom did not exercise a pan adjustment")
	}
	if x != before+10 {
		t.Fatalf("drag jumped after zoom: pan before=%.1f, after=%.1f", before, x)
	}
}

func TestImageDragDoesNotSurviveWindowHide(t *testing.T) {
	var state imageviewer.State
	state.Open(imageviewer.Item{Image: solidBitmap(1000, 700)})
	h := testkit.New(t, func() {
		imageviewer.Viewer(&state, imageviewer.Options{})
	}, testkit.WithSize(800, 600), testkit.WithReduceMotion(true))
	state.ActualSize()
	h.Frame()
	h.Press(pt(400, 320), 0)
	h.MoveTo(pt(450, 320))
	x, y := state.Pan()
	if x != 50 || y != 0 {
		t.Fatalf("drag setup did not move the viewport: (%v, %v)", x, y)
	}
	h.SetWindowHidden(true)
	h.SetWindowHidden(false)
	h.MoveTo(pt(475, 320))
	h.Release(pt(475, 320))
	if after, _ := state.Pan(); after != x || !state.IsOpen() {
		t.Fatalf("a press from before the window hid still acted on the viewer: pan=%v, open=%v", after, state.IsOpen())
	}
}

func TestViewerModalNumpadCommands(t *testing.T) {
	var state imageviewer.State
	state.Open(imageviewer.Item{Image: solidBitmap(1200, 800)})
	h := testkit.New(t, func() {
		imageviewer.Viewer(&state, imageviewer.Options{})
	}, testkit.WithSize(600, 400), testkit.WithReduceMotion(true))
	for _, key := range []ui.KeyCode{ui.CodeNumpadAdd, ui.CodeNumpad1, ui.CodeNumpadSubtract, ui.CodeNumpad0} {
		before := state.EffectiveScale()
		for _, mods := range []ui.Modifiers{ui.Ctrl, ui.Alt, ui.Super, ui.Shift} {
			h.CodeDown(mods, key)
			h.CodeUp(mods, key)
			if got := state.EffectiveScale(); got != before {
				t.Fatalf("modified keypad chord %v+%v changed scale from %v to %v", mods, key, before, got)
			}
		}
		h.CodeDown(0, key)
		h.CodeUp(0, key)
		if before == state.EffectiveScale() {
			t.Errorf("scale unchanged after %v", key)
		}
	}
	if !state.IsFitted() {
		t.Error("numpad zero did not restore fit")
	}
}

func TestAbsentViewerState(t *testing.T) {
	var state *imageviewer.State
	req := state.Open(imageviewer.Item{})
	state.ZoomIn()
	state.Dismiss()
	if state.IsOpen() || state.Apply(req, imageviewer.Item{}) || state.Request() != (imageviewer.Request{}) || state.EffectiveScale() != 1 {
		t.Error("absent viewer reported active image")
	}
}

func TestEmptyStageShowsErrorOnce(t *testing.T) {
	var state imageviewer.State
	state.Open(imageviewer.Item{Title: "Preview", Error: "Image unavailable"})
	h := testkit.New(t, func() {
		imageviewer.Viewer(&state, imageviewer.Options{})
	}, testkit.WithSize(600, 400), testkit.WithReduceMotion(true))
	count := 0
	for _, v := range h.Texts() {
		if v == "Image unavailable" {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("found %d copies of error", count)
	}
}
