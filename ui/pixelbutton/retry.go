package pixelbutton

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/buttonface"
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
	alive := mount.Alive()
	f := &pixelField{}

	canvas, attachedChild := paintutil.PassiveLeaf(target, paintutil.UnderlayStyle)
	paintTarget := canvas
	if attachedChild {
		ui.OnCleanup(func() {
			if canvas.Valid() {
				canvas.Remove()
			}
		})
	} else {
		paintTarget = target
	}
	paintutil.RepaintOnWindowState(paintTarget)

	var leafDisabled bool
	var effDis ui.Reader[bool]
	if attachedChild {
		effDis = buttonface.ObserveDisabled(target)
	} else {
		effDis = readers.Pair[bool]{
			Read:   func() bool { return leafDisabled },
			Sample: func() bool { return leafDisabled },
		}
	}
	inView := target.InView(ui.InViewOptions{})
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()

	pacer := mount.NewFrameWake(c, func() {
		if *alive && paintTarget.Valid() && inView.Peek() && winActive.Peek() && !winHidden.Peek() && !effDis.Peek() {
			paintTarget.Repaint()
		}
	})

	type retryEnv struct {
		tokStamp uint64
		reduced  bool
		canAnim  bool
	}
	var curEnv, nextEnv retryEnv
	hasPrev := false
	readers.Watch(func() bool {
		canAnim := inView.Get() && winActive.Get() && !winHidden.Get() && !effDis.Get()
		nextEnv = retryEnv{
			tokStamp: paintutil.TokenStamp(tokens.Get()),
			reduced:  reduced.Get(),
			canAnim:  canAnim,
		}
		return hasPrev && nextEnv == curEnv
	}, func() {
		next := nextEnv
		curEnv = next
		if !*alive {
			return
		}
		if !next.canAnim || next.reduced {
			pacer.Cancel()
		}
		if hasPrev && paintTarget.Valid() && next.canAnim {
			paintTarget.Repaint()
		}
		hasPrev = true
	})

	type retryDrawState struct {
		f         *pixelField
		tokens    ui.Reader[*theme.Tokens]
		reduced   ui.Reader[bool]
		pace      ui.Reader[motion.FramePace]
		winHidden ui.Reader[bool]
		winActive ui.Reader[bool]
		pacer     *mount.FramePacer
	}
	drawState := &retryDrawState{
		f: f, tokens: tokens, reduced: reduced, pace: pace, winHidden: winHidden, winActive: winActive, pacer: pacer,
	}
	ui.OnCleanup(func() {
		drawState = nil
		if !attachedChild && paintTarget.Valid() {
			paintTarget.Repaint()
		}
	})

	paintTarget.Draw(func(p *ui.Painter, r ui.Rect) {
		st := drawState
		if st == nil || !*alive {
			return
		}
		if !paintutil.VisibleOverlap(r, p.Visible()) {
			st.pacer.Cancel()
			return
		}
		st.f.ensureSize(r)
		if st.f.w <= 0 || len(st.f.cells) == 0 {
			st.pacer.Cancel()
			return
		}
		col0, col1, row0, row1 := st.f.visibleRange(r, p.Visible())
		if col0 >= col1 || row0 >= row1 {
			st.pacer.Cancel()
			return
		}
		tok := paintutil.PaintTokens(st.tokens.Peek(), p.Theme())
		st.f.base = paintutil.Color(p.Theme(), tok.Text.Tertiary)
		st.f.lit = st.f.base
		st.f.radius = tok.Radius.Control
		dis := p.Disabled()
		if !attachedChild {
			leafDisabled = dis
		}
		moving := !st.reduced.Peek() && !dis && !st.winHidden.Peek() && st.winActive.Peek()
		phase := float32(.35)
		if moving {
			phase = float32(paintutil.CyclePhase(p.Now(), lap))
		}
		// A single tilted crest wraps at the edge. Each square retains its
		// own brightness across frames, so the soft wave never flickers.
		for row := row0; row < row1; row++ {
			baseIdx := row * st.f.cols
			for col := col0; col < col1; col++ {
				cell := &st.f.cells[baseIdx+col]
				d := float64((cell.x+.85*(cell.y-st.f.h/2))/st.f.w - phase)
				d -= math.Round(d)
				blend := max(0, 1-float32(math.Abs(d))/.20)
				cell.lit = .66 * cell.level * blend * blend * (3 - 2*blend)
			}
		}
		st.f.draw(p, r, col0, col1, row0, row1)
		if moving {
			st.pacer.Request(p, st.pace.Peek().Cap(24))
		} else {
			st.pacer.Cancel()
		}
	})
}
