package recorder

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/recordercore"
)

func resolveSlidePlacement(
	m *recorderMotion,
	windowWidth float32,
	slideBounds ui.Rect,
	anchorBounds ui.Rect,
	expansion Expansion,
	phase recordercore.Phase,
	width, amount float32,
	metrics recorderMetrics,
) recordercore.SlidePlacementResult {
	return m.core.ResolveSlidePlacement(recordercore.SlidePlacementInput{
		WindowWidth:  windowWidth,
		SlideBounds:  toCoreRect(slideBounds),
		AnchorBounds: toCoreRect(anchorBounds),
		Expansion:    recordercore.Expansion(expansion),
		Phase:        phase,
		Width:        width,
		Amount:       amount,
		Metrics:      metrics.Metrics,
	})
}
