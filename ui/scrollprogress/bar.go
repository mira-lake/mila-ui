package scrollprogress

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Bar renders a monochrome hairline progress line attached flush to the top
// or bottom inner edge of its parent container.
//
// At 0% progress or when the bound ScrollState is not scrollable (MaxY <= 0),
// Bar paints nothing and schedules zero idle frames. Bar passes pointer events
// through to content underneath and never takes keyboard focus.
func Bar(c *ui.Context, o BarOptions) ui.Element {
	thickness := finiteClamped(o.Thickness, DefaultBarThickness, minBarThickness, maxBarThickness)
	builtTarget, builtScrollable := resolveSource(o.Scroll, o.Progress, o.HasProgress)
	explicit := o.HasProgress || o.Scroll == nil
	rtl := c.Direction() == ui.RightToLeft

	box := ui.Box(c).Absolute().Left(0).Right(0).Height(thickness).ZIndex(1).
		PassThrough().IgnoreInput(true).
		Label(resolveLabel(c, o.Label)).
		Role(ui.RoleProgress).
		Range(0, 1, float64(builtTarget)).
		Value(formatPercent(builtTarget))
	if o.Position == Bottom {
		box.Bottom(0)
	} else {
		box.Top(0)
	}

	tok := theme.TokensFor(c.Theme())
	ink := tok.Text.Primary
	if o.Color.A != 0 {
		ink = o.Color
	}
	disabledInk := tok.Disabled.Text

	reduced := o.ReduceMotion || c.Preferences().ReduceMotion
	snapBuild := reduced || o.NoSpring || c.Instant() || c.WindowHidden() || !c.WindowActive() || box.IsDisabled() || !builtScrollable

	st := ui.Local(box, "scrollprogress-bar-state", func() springState { return springState{} })
	st.prepareBuild(c.Now(), o.Scroll, explicit, snapBuild)
	watch := paintutil.BindDisabledWatch(c, box)
	services := c.Services()

	snapDraw := reduced || o.NoSpring || c.Instant()
	scrollRef := o.Scroll
	progressVal := o.Progress
	hasProgress := o.HasProgress

	box.Draw(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 {
			return
		}
		liveTarget, liveScrollable := resolveSource(scrollRef, progressVal, hasProgress)
		disabledNow := watch.Disabled(c)
		if !explicit && !c.WindowHidden() && !disabledNow && paintutil.VisibleOverlap(r, p.Visible()) &&
			math.Abs(float64(liveTarget-builtTarget)) >= accessSyncDelta {
			services.Invalidate()
		}

		shown := st.samplePaint(p, c, r, liveTarget, liveScrollable, snapDraw, disabledNow)
		if shown <= 0 {
			return
		}
		fillW := r.W * shown
		if fillW <= 0 {
			return
		}

		col := ink
		if disabledNow {
			col = disabledInk
		}

		var fill ui.Rect
		var radii [4]float32
		tip := float32(0)
		if shown < 0.999 {
			tip = min(r.H/2, fillW/2)
		}
		if rtl {
			fill = ui.Rect{X: r.X + r.W - fillW, Y: r.Y, W: fillW, H: r.H}
			radii = [4]float32{tip, 0, 0, tip}
		} else {
			fill = ui.Rect{X: r.X, Y: r.Y, W: fillW, H: r.H}
			radii = [4]float32{0, tip, tip, 0}
		}
		p.FillRadii(fill, radii, col)
	})

	return box
}
