package imageviewer_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
)

func TestImageViewerZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	var state imageviewer.State
	t.Cleanup(state.Dismiss)

	bmp := solidBitmap(320, 200)
	item := imageviewer.Item{
		Origin:   imageviewer.Origin{Window: "main", Source: "gallery", Item: "img-1"},
		Image:    bmp,
		Title:    "Blueprint Preview",
		Metadata: "320 × 200",
	}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			ui.Show(mounted, func() {
				ui.Column().Style(s.Gap(12)).Children(func() {
					imageviewer.Thumbnail(&state, item, imageviewer.ThumbnailOptions{
						Width:  160,
						Height: 100,
					}).Key("thumb-idle")
					imageviewer.Viewer(&state, imageviewer.Options{}).Key("viewer-idle")
				})
			})
		})
	}, testkit.WithSize(720, 520))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Open the viewer lightbox overlay, zoom in, settle, and verify zero idle repaints.
	state.Open(item)
	h.Frame()
	testkit.Settle(t, h, 120)
	if !state.IsOpen() || !h.HasText("Blueprint Preview") {
		t.Fatalf("ImageViewer did not open: open=%t texts=%v", state.IsOpen(), h.Texts())
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)

	state.ZoomIn()
	h.Frame()
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Unmount while the lightbox overlay is open.
	testkit.AssertCleanUnmount(t, h, mounted)
	state.Dismiss()
}
