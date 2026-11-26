//go:build !mila_enhanced

package markdown

import "github.com/egoist/mygo/ui"

const previewNativeVertical = false

type previewNativeScroll struct{}

func (*previewNativeScroll) bind(*ui.Context, ui.Element, *ImagePreview, *previewViewport, float32, float32) {
}

func stopPreviewScroll(s *ui.ScrollState) {
	if s.Scrolling() {
		*s = ui.ScrollState{Handle: s.Handle, X: s.X, Y: s.Y, MaxX: s.MaxX, MaxY: s.MaxY}
	}
}
