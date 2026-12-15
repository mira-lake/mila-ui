package pixelbutton

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// RetryField paints a continuous neutral pixel wave on an existing control.
// Attach it while a retry is pending. On container targets it mounts an
// internal passive child canvas preserving host Draw, input, and layout; on
// leaf ui.Text targets (which cannot host children) it falls back to
// target.Draw directly while keeping text content intact. It holds still when
// scoped reduced motion is active or the window is inactive.
func RetryField(target ui.Element) {
	if !target.Valid() {
		return
	}
	const lap = 4 * time.Second
	c := ui.Current()
	tokens := theme.TokensOf()
	reduced := motion.Reduced()
	pace := motion.PaceOf(motion.CadenceAmbient)
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()
	f := &pixelField{}

	canvas, attachedChild := paintutil.PassiveLeaf(target, paintutil.UnderlayStyle)
	paintTarget := canvas
	if !attachedChild {
		paintTarget = target
	}
	paintutil.RepaintOnWindowState(paintTarget)

	var (
		initialized  bool
		lastTokStamp uint64
		lastReduced  bool
		rev          uint64
	)
	readers.WatchUint64(func() uint64 {
		tokStamp := paintutil.TokenStamp(tokens.Get())
		red := reduced.Get()
		if !initialized || tokStamp != lastTokStamp || red != lastReduced {
			lastTokStamp, lastReduced = tokStamp, red
			rev++
		}
		return rev
	}, func(_, _ uint64) {
		if !initialized {
			initialized = true
			return
		}
		if paintTarget.Valid() {
			paintTarget.Repaint()
		}
	})

	paintTarget.Draw(func(p *ui.Painter, r ui.Rect) {
		if !paintutil.VisibleOverlap(r, p.Visible()) {
			return
		}
		f.ensureSize(r)
		if f.w <= 0 || len(f.cells) == 0 {
			return
		}
		tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
		f.base = paintutil.Color(p.Theme(), tok.Text.Tertiary)
		f.lit = f.base
		f.radius = tok.Radius.Control
		moving := !reduced.Peek() && !winHidden.Peek() && winActive.Peek() && !p.Disabled()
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
			motion.RequestFrame(p, pace.Peek().Cap(24))
		}
	})
}
