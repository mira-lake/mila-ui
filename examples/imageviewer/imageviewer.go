// Package imageviewerexamples contains canonical, compilable Mila UI image viewer usage examples.
package imageviewerexamples

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
)

// Model holds host-owned image viewer state for one window.
type Model struct {
	Viewer imageviewer.State
}

// Close releases retained viewer state on permanent retirement.
func (m *Model) Close() { m.Viewer.Dismiss() }

// ImageViewer01 demonstrates standard image zoom with a request-scoped custom toolbar action.
//
//mila:example ImageViewer-01
func ImageViewer01(model *Model, windowID string, schematicBitmap *ui.Bitmap, pinFigure func()) {
	// Retain model.Viewer (imageviewer.State) on the window model and call Dismiss() to close the lightbox.
	item := imageviewer.Item{
		Origin:   imageviewer.Origin{Window: windowID, Source: "pipeline-note", Item: "latency-schematic"},
		Image:    schematicBitmap,
		Title:    "Render Pipeline Frame Timing Schematic",
		Caption:  "Pipeline stage budgets with 8.3ms and 4.0ms reference lines.",
		Metadata: "1600 × 1000",
	}
	imageviewer.Thumbnail(&model.Viewer, item, imageviewer.ThumbnailOptions{
		Width:  420,
		Height: 248,
	})
	imageviewer.Viewer(&model.Viewer, imageviewer.Options{
		HideCaption: false,
		Actions: func() {
			req := model.Viewer.Request()
			button.Button("Pin figure", button.Options{
				Style: button.Style{Variant: button.Quiet, Size: button.Small},
			}).OnClick(func() {
				if model.Viewer.Request() == req {
					pinFigure()
				}
			})
		},
	})
}

// ImageViewer02 demonstrates inspecting a tall capture with 1:1 panning and aspect bounds.
//
//mila:example ImageViewer-02
func ImageViewer02(model *Model, windowID string, bitmap *ui.Bitmap) {
	// Retain model.Viewer (imageviewer.State) on the window model and call Dismiss() to close the lightbox.
	item := imageviewer.Item{
		Origin:   imageviewer.Origin{Window: windowID, Source: "bounds-stage", Item: "tall-trace"},
		Image:    bitmap,
		Title:    "Vertical Multi-Stage Execution Trace",
		Caption:  "11 timeline spans; switch to 1:1 to pan vertically.",
		Metadata: "920 × 2640",
	}
	imageviewer.Thumbnail(&model.Viewer, item, imageviewer.ThumbnailOptions{
		Width:  236,
		Height: 292,
	})
	imageviewer.Viewer(&model.Viewer, imageviewer.Options{
		HideCaption: false,
	})
}
