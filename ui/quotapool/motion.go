package quotapool

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
)

func motionInView(c *ui.Context, e ui.Element) bool {
	return !c.WindowHidden() && c.WindowActive() && e.InView()
}

// A host can disable the returned element or an ancestor after construction.
// Sample the final tree at paint and rebuild once when the motion policy changes.
type motionOwner struct {
	handle   *ui.Handle
	disabled bool
}

func bindMotionOwner(c *ui.Context, e ui.Element) *motionOwner {
	o := ui.Local(e, "quotapool-motion-owner", func() motionOwner {
		return motionOwner{handle: handlepool.Local(c, e, "quotapool-motion-handle")}
	})
	e.Bind(o.handle)
	return o
}

func (o *motionOwner) disabledAtPaint(c *ui.Context) bool {
	el := c.Resolve(*o.handle)
	if !el.Valid() {
		return true
	}
	disabled := el.IsDisabled()
	if o.disabled != disabled {
		o.disabled = disabled
		c.Invalidate()
	}
	return disabled
}
