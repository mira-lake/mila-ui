package toggle

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/spinnerpaint"
	"github.com/mira-lake/mila-ui/ui/motion"
)

func lockBusyInput(c *ui.Context, row ui.Element) {
	// A release delivered to the previously editable switch can still be
	// pending in this build. Suppress its callbacks for this input pass.
	if row.Clicked() {
		row.Disabled(true)
		c.Services().Invalidate()
	}
	row.Children(func() {
		if row.Focused() {
			// The commit clears focus on an invisible node. The pointer
			// shield keeps covering the switch throughout that handoff.
			ui.Box(c.Key("release-focus")).Absolute().Invisible().Focus(ui.FocusOptions{PreventScroll: true})
		}
		// Absorb presses over the whole switch, including a clickable host
		// behind it. The disabled hit target is separate from the moving face.
		ui.ButtonBase(c.Key("busy-input")).Absolute().Left(0).Right(0).Top(0).Bottom(0).
			ZIndex(1).Disabled(true).AccessHidden(true)
	})
}

func busyArc(c *ui.Context, ink ui.Color) {
	arc := ui.Box(c).Size(14, 14).Shrink(0).AccessHidden(true)
	watch := paintutil.BindDisabledWatch(c, arc)
	lastDisabled := ui.Local(arc, "busy-arc-disabled", func() bool { return false })
	pace := motion.PaceOf(c, motion.CadenceAmbient)
	arc.Draw(func(p *ui.Painter, r ui.Rect) {
		clip := p.Visible()
		if !paintutil.VisibleOverlap(r, clip) {
			return
		}
		head := -math.Pi / 2
		if disabled, _ := watch.Sample(c, lastDisabled); !disabled && paintutil.PaintActive(c, r, clip) {
			// Sixteen positions retain the busy thumb's 75 ms paint cadence.
			const step = spinnerpaint.ArcPeriod / 16
			now := p.Now()
			sample := now.Truncate(step)
			head = spinnerpaint.ArcHead(sample, false)
			if fps := pace.EffectiveFPS(p.Accelerated()); fps > 0 && float64(fps) < 1/step.Seconds() {
				if delay := float64(time.Second) / float64(fps); delay < 1<<63 {
					p.After(time.Duration(delay))
				}
			} else {
				p.After(sample.Add(step).Sub(now))
			}
		}
		spinnerpaint.PaintArc(p, r, ink, ui.Transparent, head)
	})
}
