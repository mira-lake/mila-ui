package compare

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type wipeState struct {
	initialized   bool
	paintDisabled bool
	resumed       bool
	paintedShown  float32
	channelVal    float32
}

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
	radius := sanitizeRadius(o.Radius)
	root := ui.Box(c).FillWidth().MinWidth(0).MinHeight(0).Clip()
	if radius > 0 {
		root.Radius(radius)
	}

	st := ui.Local(root, "compare-wipe", func() wipeState { return wipeState{} })
	visible := root.InView() && !c.WindowHidden()
	disabledNow := root.IsDisabled()
	if disabledNow {
		st.paintDisabled = true
		st.resumed = false
	}
	reduced := motion.Reduced(c, o.ReduceMotion) || c.Instant()

	target := float32(1)
	if active == After {
		target = 0
	}

	hardInstant := !st.initialized || !visible || reduced || disabledNow

	var shown float32
	var settled bool
	switch {
	case hardInstant:
		shown = root.Jump("compare-wipe-pos", target)
		st.channelVal = shown
		st.paintedShown = shown
		st.resumed = false
		settled = true
	case st.paintDisabled:
		// Previous frame saw a late ancestor Disabled(true) after Children
		// returned. Jump shown to target for this pass; if DrawOver observes
		// that the ancestor re-enabled on this same frame, it keeps
		// st.paintedShown intact and schedules the resumed sweep from there.
		shown = target
		settled = true
	default:
		anim := wipeSpring(o.Duration)
		if st.resumed {
			st.resumed = false
			if st.channelVal != st.paintedShown {
				root.Jump("compare-wipe-pos", st.paintedShown)
				st.channelVal = st.paintedShown
				if target != st.paintedShown {
					// Clear any synthetic Jump velocity on the resumed sweep.
					if target > st.paintedShown {
						anim.Spring.Velocity = 1e-6
					} else {
						anim.Spring.Velocity = -1e-6
					}
				}
			}
		}
		shown = uimath.Clamp01Finite(root.AnimateTo("compare-wipe-pos", target, anim))
		settled = root.Settled("compare-wipe-pos")
		if settled {
			shown = target
		}
		st.channelVal = shown
	}
	st.initialized = true

	rtl := c.Direction() == ui.RightToLeft

	root.Children(func() {
		renderDualViewport(c, shown, rtl, false, before, after)
	})

	// Observe late ancestor Disabled(true) and paint the pure sweep hairline
	// directly in DrawOver on root so resting Wipe mounts zero extra chrome nodes.
	watch := paintutil.BindDisabledWatch(c, root)
	drawSweep := !settled && shown > 0 && shown < 1
	var pal comparePalette
	if drawSweep {
		tok := theme.TokensOf(c)
		pal = resolveComparePalette(&tok, false)
	}
	root.DrawOver(func(p *ui.Painter, r ui.Rect) {
		paintDisabled, changed := watch.Sample(c, &st.paintDisabled)
		if !paintDisabled && changed {
			st.resumed = true
		} else {
			st.paintedShown = shown
		}
		if !drawSweep || paintDisabled || c.WindowHidden() || !paintutil.VisibleOverlap(r, p.Visible()) {
			return
		}
		paintWipeSweepLine(p, r, shown, rtl, pal)
	})

	return root
}
