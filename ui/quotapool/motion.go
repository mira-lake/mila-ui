package quotapool

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
)

func motionInView(c *ui.Context, e ui.Element) bool {
	return !c.WindowHidden() && c.WindowActive() && e.InView()
}

type motionOwner struct {
	watch    paintutil.DisabledWatch
	disabled bool
}

func bindMotionOwner(c *ui.Context, e ui.Element) *motionOwner {
	o := ui.Local(e, "quotapool-motion-owner", func() motionOwner { return motionOwner{} })
	o.watch = paintutil.BindDisabledWatch(c, e)
	return o
}

func (o *motionOwner) disabledAtPaint(c *ui.Context) bool {
	disabled, _ := o.watch.Sample(c, &o.disabled)
	return disabled
}
