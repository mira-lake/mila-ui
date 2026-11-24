//go:build !mila_enhanced

package motion

import "github.com/egoist/mygo/ui"

func shapeShimmerLayout(text string, font ui.Font, width float32, align ui.Align, dir ui.Direction, singleLine bool, _ string) (*ui.TextLayout, bool) {
	shapeW := width
	alignedInBox := width > 0
	if singleLine {
		shapeW = 0
		alignedInBox = false
	}
	return ui.ShapeRichTextWith([]ui.Span{{Text: text}}, font, ui.TextShape{
		Width:     shapeW,
		Align:     align,
		Direction: dir,
	}), alignedInBox
}
