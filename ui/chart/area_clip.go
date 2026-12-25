package chart

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/chartcore"
)

func clipAreaPaths(fill, stroke *ui.Path, r chartcore.Rect, v *chartcore.TrendMotionSeries, curve chartcore.Curve, scale float32) *ui.Path {
	if fill == nil {
		fill = &ui.Path{}
	} else {
		fill.Reset()
	}
	v.GradientTop, v.GradientBottom = chartcore.ClipAreaPaths(uiPathSink{fill}, uiPathSink{stroke}, r, v.Xs, v.Ys, v.Lows, v.Wide, curve, scale)
	return fill
}
