package imageviewer_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
)

func TestImageViewerBottomCaptionClearsFittedImage(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 800, 1200))
	fill := color.RGBA{R: 40, G: 130, B: 220, A: 255}
	for y := 0; y < 1200; y++ {
		for x := 0; x < 800; x++ {
			src.SetRGBA(x, y, fill)
		}
	}
	var state imageviewer.State
	state.Open(imageviewer.Item{
		Image:    ui.NewBitmap(src),
		Title:    "Telemetry chart",
		Metadata: "800 × 1200",
		Caption:  "Detailed caption describing the lower axis ticks.",
	})
	h := testkit.New(t, func() {
		imageviewer.Viewer(&state, imageviewer.Options{})
	}, testkit.WithSize(900, 640), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	captionRect, ok := h.Find("Detailed caption describing the lower axis ticks.")
	if !ok {
		t.Fatal("missing footer caption")
	}
	// Sample the vertical center column from top to bottom: the fitted blue
	// chart pixels must end cleanly above the two-line caption pill.
	img := h.Image()
	bottomImageY := -1
	for y := 0; y < 640; y++ {
		p := img.RGBAAt(450, y)
		if p.B > 180 && p.R < 80 {
			bottomImageY = y
		}
	}
	if bottomImageY < 0 {
		t.Fatal("fitted image did not paint")
	}
	// Footer pill has title row (~18 DIP) + gap (2) + top padding (6) above caption text.
	footerTop := int(captionRect.Y) - 28
	if bottomImageY >= footerTop {
		t.Fatalf("fitted image bottom (y=%d) overlapped caption bar (top=%d, captionRect=%+v)", bottomImageY, footerTop, captionRect)
	}
}
