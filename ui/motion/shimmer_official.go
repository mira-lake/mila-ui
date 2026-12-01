//go:build !mila_enhanced

package motion

import (
	"strings"

	"github.com/egoist/mygo/ui"
)

func shimmerNeedsBuildFallback(text string, singleLine bool) bool {
	return singleLine && strings.ContainsAny(text, "\r\n")
}

func shimmerNeedsWidthProbe(singleLine bool) bool {
	return singleLine
}

func shapeShimmerLayout(text string, font ui.Font, width float32, align ui.Align, dir ui.Direction, singleLine bool, _ string) (layout *ui.TextLayout, alignedInBox bool, nativeFallback bool) {
	if singleLine && strings.ContainsAny(text, "\r\n") {
		return nil, false, true
	}
	shape := ui.TextShape{
		Width:     width,
		Align:     align,
		Direction: dir,
	}
	if singleLine && width > 0 {
		// Official TextShape does not expose MaxLines or Ellipsis. Check whether
		// the text fits cleanly on one line; if native SingleLine would truncate
		// with an ellipsis, retain native ui.Text rendering so truncation never
		// shifts when Active or ReduceMotion toggles.
		unwrapped := ui.ShapeRichTextWith([]ui.Span{{Text: text}}, font, ui.TextShape{
			Width:     0,
			Align:     align,
			Direction: dir,
		})
		uw, _ := unwrapped.Size()
		if uw > width+0.01 {
			return nil, false, true
		}
		fitted := ui.ShapeRichTextWith([]ui.Span{{Text: text}}, font, shape)
		if len(fitted.Lines()) > 1 {
			return nil, false, true
		}
		return fitted, true, false
	}
	return ui.ShapeRichTextWith([]ui.Span{{Text: text}}, font, shape), width > 0, false
}
