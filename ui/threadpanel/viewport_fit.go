package threadpanel

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
)

// resolveViewportFitHeight returns the committed height of handle when positive,
// falling back to the current context window height before layout commits.
func resolveViewportFitHeight(handle ui.Element) float32 {
	c := ui.Current()
	boundsH := handle.Bounds().H
	if threadcore.IsFinitePositive(boundsH) {
		return boundsH
	}
	_, winH := c.Size().Peek().Width, c.Size().Peek().Height
	return threadcore.ResolvePanelHeight(boundsH, winH)
}
