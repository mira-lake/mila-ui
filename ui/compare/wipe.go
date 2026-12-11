package compare

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/comparecore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Wipe switches between two stationary full-size viewports with a programmatic
// horizontal curtain-wipe transition and a pure sweep hairline.
//
// At rest (Before at 1 or After at 0), the active viewport is unclipped and
// fully interactive while the inactive viewport is marked Invisible so it
// retains layout and local state without painting or taking input. Changing
// active sweeps a restrained hairline painted via DrawOver across the container
// without blocking input, keeping each pane's exposed clipped region
// interactive mid-sweep; toggling active mid-sweep reverses smoothly from the
// current position. Initial mounts, hidden windows or routes, disabled
// ancestors and ReduceMotion settle immediately without motion.
//
// Both before and after may be nil. Because both viewport layers are absolutely
// positioned, callers must size the returned root element explicitly with
// Height, Size, Fill, or Grow.
func Wipe(c *ui.Context, active Pane, o WipeOptions, before, after func()) ui.Element {
	radius := comparecore.SanitizeRadius(o.Radius)
	root := ui.Box(c).FillWidth().MinWidth(0).MinHeight(0).Clip()
	if radius > 0 {
		root.Radius(radius)
	}

	st := ui.Local(root, "compare-wipe", func() comparecore.WipeState { return comparecore.WipeState{} })
	plan := st.BeginFrame(comparecore.WipeFrameInput{
		Active:      toCorePane(active),
		Visible:     root.InView() && !c.WindowHidden(),
		DisabledNow: root.IsDisabled(),
		Reduced:     motion.Reduced(c, o.ReduceMotion) || c.Instant(),
		Duration:    o.Duration,
		DefaultDur:  theme.DurationRelease,
	})

	var shown float32
	var drawSweep bool
	switch plan.Action {
	case comparecore.WipeJump:
		shown = st.FinishJump(root.Jump("compare-wipe-pos", plan.Target))
	case comparecore.WipeHoldDisabled:
		shown = plan.Target
	case comparecore.WipeAnimate:
		if plan.PreJump {
			root.Jump("compare-wipe-pos", plan.PreJumpValue)
		}
		anim := wipeSpring(plan.Duration, plan.Velocity)
		rawShown := root.AnimateTo("compare-wipe-pos", plan.Target, anim)
		shown, drawSweep = st.FinishAnimate(rawShown, plan.Target, root.Settled("compare-wipe-pos"))
	}

	rtl := c.Direction() == ui.RightToLeft

	root.Children(func() {
		renderDualViewport(c, shown, rtl, false, before, after)
	})

	// Observe late ancestor Disabled(true) and paint the pure sweep hairline
	// directly in DrawOver on root so resting Wipe mounts zero extra chrome nodes.
	watch := paintutil.BindDisabledWatch(c, root)
	var pal comparePalette
	if drawSweep {
		tok := theme.TokensOf(c)
		pal = resolveComparePalette(&tok, false)
	}
	root.DrawOver(func(p *ui.Painter, r ui.Rect) {
		paintDisabled, changed := watch.Sample(c, &st.PaintDisabled)
		st.ObservePaint(shown, paintDisabled, changed)
		if !drawSweep || paintDisabled || c.WindowHidden() || !paintutil.VisibleOverlap(r, p.Visible()) {
			return
		}
		paintWipeSweepLine(p, r, shown, rtl, pal)
	})

	return root
}
