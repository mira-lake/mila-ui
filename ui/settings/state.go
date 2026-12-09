package settings

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
)

// A host can disable an ancestor after its children have built. Sample the
// completed tree from the component's content so the root can have its own Draw.
func effectiveDisabled(c *ui.Context, root ui.Element, local bool) (bool, func(*ui.Painter, ui.Rect)) {
	last := ui.Local(root, "inherited-disabled", func() bool { return false })
	if local || root.IsDisabled() {
		*last = false
		return true, nil
	}
	watch := paintutil.BindDisabledWatch(c, root)
	return *last, func(_ *ui.Painter, _ ui.Rect) { watch.Sample(c, last) }
}

func canAnimate(c *ui.Context, root ui.Element, reduceMotion bool) bool {
	return !motion.Reduced(c, reduceMotion) && !c.WindowHidden() && c.WindowActive() && root.InView()
}
