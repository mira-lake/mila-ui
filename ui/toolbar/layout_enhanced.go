//go:build mila_enhanced

package toolbar

import "github.com/egoist/mygo/ui"

func observeToolbarLayout(c *ui.Context, root ui.Element, budget float32) {
	services := c.Services()
	// AfterLayout runs only for this pass's committed tree, before its
	// elements expire. Fit against the same pre-transform box on both reads.
	ui.AfterLayout(c, func() {
		if width := root.LayoutBounds().W; width > 0 && width != budget {
			services.Invalidate()
		}
	})
}
