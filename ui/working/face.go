package working

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type workingFaceTransition struct {
	ready, hidden bool
	mode          theme.AppearanceMode
	from, target  workingFacePalette
	started       time.Time
}

// The native border, surface and marker all read the same color sample during
// build. Only a visible paint of the completed tree asks for the next sample.
func (f *workingFaceTransition) sample(now time.Time, mode theme.AppearanceMode, target workingFacePalette, animate bool) workingFacePalette {
	if !animate || !f.ready || f.mode != mode {
		f.ready, f.mode = true, mode
		f.from, f.target = target, target
		return target
	}
	displayed := f.target
	if f.from != f.target {
		const duration = 300 * time.Millisecond
		if elapsed := now.Sub(f.started); elapsed >= 0 && elapsed < duration {
			displayed = f.from.mix(f.target, ui.EaseOut(float32(float64(elapsed)/float64(duration))))
		} else {
			f.from = f.target
		}
	}
	if f.target != target {
		f.from, f.target, f.started = displayed, target, now
	}
	return displayed
}

func (f *workingFaceTransition) paint(c *ui.Context, root ui.Element, tok theme.Tokens, strength float32) {
	sheen := ui.Transparent
	if tok.Mode == theme.AppearanceDark {
		sheen = tok.Border.Hairline.Alpha(strength)
	}
	if f.from == f.target && sheen.A == 0 {
		return
	}
	windowHidden := c.WindowHidden()
	services := c.Services()
	builtAt := c.Now()
	pace := motion.PaceOf(c, motion.CadenceInteractive)
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		if windowHidden || !paintutil.VisibleOverlap(r, p.Visible()) {
			return
		}
		if f.from != f.target && root.Valid() {
			if root.IsDisabled() {
				// Apply the final native colors once when disabled after build.
				f.from = f.target
				services.Invalidate()
			} else if p.Now().After(builtAt) {
				// Rebuild once when a paint-only animation frame advances the clock.
				services.Invalidate()
			} else {
				motion.RequestFrame(p, pace)
			}
		}
		if sheen.A != 0 && r.W > 20 {
			p.Fill(ui.Rect{X: r.X + 8, Y: r.Y + 1, W: r.W - 16, H: 1}, sheen, 0)
		}
	})
}
