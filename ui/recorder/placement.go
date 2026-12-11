package recorder

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/recordercore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
)

func toCoreRect(r ui.Rect) recordercore.Rect {
	return recordercore.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H}
}

func fromCoreRect(r recordercore.Rect) ui.Rect {
	return ui.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H}
}

func slidePlacement(c *ui.Context, root ui.Element, o Options, m *recorderMotion, phase recordercore.Phase, width, amount float32, metrics recorderMetrics) (right bool, extent float32) {
	window, _ := c.Size()
	res := m.core.ResolveSlidePlacement(recordercore.SlidePlacementInput{
		WindowWidth:  window,
		SlideBounds:  toCoreRect(o.SlideBounds),
		AnchorBounds: toCoreRect(root.Bounds()),
		Expansion:    recordercore.Expansion(o.Expansion),
		Phase:        phase,
		Width:        width,
		Amount:       amount,
		Metrics:      metrics.Metrics,
	})
	if res.NeedsMeasure {
		c.After(0)
	}
	rootLayout := root.LayoutBounds()
	services := c.Services()
	root.DrawOver(func(_ *ui.Painter, pr ui.Rect) {
		if !res.NeedsMeasure && pr != rootLayout {
			services.Invalidate()
		}
	})
	if res.HideUnmeasured {
		root.Opacity(0)
	}
	return res.Right, res.Extent
}

func rectVisible(p *ui.Painter, r ui.Rect) bool {
	return paintutil.VisibleOverlap(r, p.Visible())
}
