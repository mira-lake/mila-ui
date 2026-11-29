package button

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// RetryField paints a continuous neutral pixel wave on an existing control.
// Attach it while a retry is pending. It preserves input and layout, and holds
// still when motion is reduced or the window is inactive.
func RetryField(c *ui.Context, target ui.Element) {
	RetryFieldWithMotion(c, target, false)
}

// RetryFieldWithMotion paints the same field as RetryField and also honors an instance-level reduced-motion preference.
func RetryFieldWithMotion(c *ui.Context, target ui.Element, reduceMotion bool) {
	const lap = 4 * time.Second
	f := ui.Local(target, "retry-field", func() pixelField { return pixelField{} })
	t := c.Theme()
	f.base = theme.TokensFor(t).Text.Tertiary
	f.lit, f.radius = f.base, t.Radius
	still := reduceMotion || c.Preferences().ReduceMotion || target.IsDisabled() || c.WindowHidden() || !c.WindowActive()
	availability := watchButton(c, target)
	target.Draw(func(p *ui.Painter, r ui.Rect) {
		if !paintutil.VisibleOverlap(r, p.Visible()) {
			return
		}
		f.ensureSize(r)
		if f.w <= 0 || len(f.cells) == 0 {
			return
		}
		moving := !still && !availability.disabledAtPaint(c)
		phase := float32(.35)
		if moving {
			phase = float32(paintutil.CyclePhase(p.Now(), lap))
		}
		// A single tilted crest wraps at the edge. Each square retains its
		// own brightness across frames, so the soft wave never flickers.
		for i := range f.cells {
			cell := &f.cells[i]
			d := float64((cell.x+.85*(cell.y-f.h/2))/f.w - phase)
			d -= math.Round(d)
			blend := max(0, 1-float32(math.Abs(d))/.20)
			cell.lit = .66 * cell.level * blend * blend * (3 - 2*blend)
		}
		f.draw(p, r)
		if moving {
			p.AnimationFrameRate(24)
		}
	})
}
