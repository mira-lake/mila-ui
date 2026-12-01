//go:build mila_enhanced

package motion

import "github.com/egoist/mygo/ui"

func shimmerNeedsBuildFallback(string, bool) bool {
	return false
}

func shimmerNeedsWidthProbe(bool) bool {
	return false
}

func shapeShimmerLayout(text string, font ui.Font, width float32, align ui.Align, dir ui.Direction, singleLine bool, ellipsis string) (layout *ui.TextLayout, alignedInBox bool, nativeFallback bool) {
	shape := ui.TextShape{
		Width:     width,
		Align:     align,
		Direction: dir,
	}
	if singleLine {
		shape.MaxLines = 1
		shape.Ellipsis = ellipsis
	}
	return ui.ShapeRichTextWith([]ui.Span{{Text: text}}, font, shape), width > 0, false
}
