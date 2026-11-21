//go:build mila_enhanced

package toolbar

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
)

func observeToolbarLayout(c *ui.Context, root ui.Element, budget float32) {
	handle := handlepool.Local(c, root, "toolbar-layout-handle")
	root.Bind(handle)
	services := c.Services()
	// This callback belongs only to the final build pass and is released before
	// the frame ends. Keep no build-scoped value beyond that boundary.
	ui.AfterLayout(c, func() {
		// Compare the outer DIP width used by partitionToolbar, before Chrome's
		// inset subtraction. Exact equality preserves fractional fit thresholds;
		// committed and next-build bounds share the same layout geometry, so no
		// tolerance or rounding feedback is needed.
		// A collapsed or absent bar has no positive budget to settle.
		if width := handle.Bounds(c).W; width > 0 && width != budget {
			services.Invalidate()
		}
	})
}
