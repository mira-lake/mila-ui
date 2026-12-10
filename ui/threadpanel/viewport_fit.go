package threadpanel

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
)

// resolveViewportFitHeight returns the committed height of handle when positive,
// falling back to the current context window height before layout commits.
func resolveViewportFitHeight(c *ui.Context, handle ui.Handle) float32 {
	boundsH := handle.Bounds(c).H
	if threadcore.IsFinitePositive(boundsH) {
		return boundsH
	}
	_, winH := c.Size()
	return threadcore.ResolvePanelHeight(boundsH, winH)
}
