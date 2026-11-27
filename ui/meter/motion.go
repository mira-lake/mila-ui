package meter

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/ui/motion"
)

type disabledObserverKey struct{}

func motionPaused(c *ui.Context, e ui.Element) bool {
	return c.WindowHidden() || !c.WindowActive() || e.IsDisabled() || !e.InView()
}

func metricText(c *ui.Context, text string, value float64, reduced bool) ui.Element {
	el := motion.NumericText(c, text, value, motion.NumericOptions{Tempo: motion.NumericMetric, ReduceMotion: reduced})
	if !reduced && !el.InView() {
		// Native text paints within a small margin outside the viewport.
		// Clip the rolling digits to their actual box while it is out of view.
		el.ClipInset(0, 0, 0, 0, 0)
	}
	return el
}

// A host can disable a public control or its ancestor after building it.
// Append the observer after the content to preserve child identities and the
// owner's drawing slots. It spans the owner so any visible portion observes
// the committed state, including re-enabling after a late disable.
func watchDisabled(c *ui.Context, owner ui.Element) (disabled bool, attach func()) {
	committed := ui.Local(owner, "motion-disabled", func() bool { return false })
	if owner.IsDisabled() {
		*committed = true
	}
	return *committed, func() {
		owner.Children(func() {
			probe := ui.Box(c.Key(disabledObserverKey{})).Absolute().Left(0).Right(0).Top(0).Bottom(0).
				AccessHidden(true).IgnoreInput(true)
			ref := handlepool.Local(c, probe, "owner")
			services := c.Services()
			probe.Bind(ref).Draw(func(_ *ui.Painter, _ ui.Rect) {
				if target := c.Resolve(*ref); target.Valid() {
					if current := target.IsDisabled(); current != *committed {
						*committed = current
						services.Invalidate()
					}
				}
			})
		})
	}
}
