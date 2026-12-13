package button

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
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
// motion is reduced or the window is inactive.
func RetryField(target ui.Element) {
	RetryFieldWithMotion(target, false)
}

// RetryFieldWithMotion paints the same field as RetryField and also honors an
// instance-level reduced-motion preference.
func RetryFieldWithMotion[R ui.BoolValue](target ui.Element, reduceMotion R) {
	if target.Valid() {
		mountRetryFieldWithMotion(target, pixelFlag(reduceMotion))
	}
}

func mountRetryFieldWithMotion(target ui.Element, reduceMotion fieldFlag) {
	const lap = 4 * time.Second
	c := ui.Current()
	tokens := theme.TokensOf()
	reduced := mount.LiveReduced(reduceMotion.value, reduceMotion.read)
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

	type retryWatchSnap struct {
		tok     *theme.Tokens
		reduced bool
	}
	initWatch := false
	readers.WatchSnapshot(func() retryWatchSnap {
		return retryWatchSnap{
			tok:     tokens.Get(),
			reduced: reduced.Get(),
		}
	}, func(_, _ retryWatchSnap) {
		if initWatch && paintTarget.Valid() {
			paintTarget.Repaint()
		}
		initWatch = true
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
