package actioncluster

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/clustercore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
)

const itemSettledShowEpsilon = 0.015

func (tr *clusterTransition) mountCanvas(ctrl *clusterControl, look *clusterAppearance, layout *clusterLayout) {
	c := ui.Current()
	st := &ctrl.st
	canvas := ui.Box().
		Style(paintutil.CanvasStyle).
		IgnoreInput(true).
		AccessHidden(true)
	tr.canvas = canvas
	paintutil.RepaintOnWindowState(canvas)
	ui.OnCleanup(func() {
		if tr.canvas == canvas {
			tr.canvas = ui.Element{}
		}
	})

	// The full-window canvas stays put when the action circles move.
	ui.Effect(func() {
		look.palette.Get()
		_ = look.readIcon()
		_ = look.readCloseIcon()
		ctrl.items.Get()
		layout.snap.Get()
		tr.animating.Get()
		if ctrl.alive && canvas.Valid() {
			canvas.Repaint()
		}
	})

	syncSettledState := func() {
		if !ctrl.alive || st.motion.Animating() {
			return
		}
		tr.animating.Set(false)
		if !ctrl.open.Peek() && !st.motion.Active() {
			tr.active.Set(false)
		}
	}

	canvas.Draw(func(p *ui.Painter, r ui.Rect) {
		clip := p.Visible()
		if !paintutil.VisibleOverlap(r, clip) {
			return
		}
		lay := layout.snap.Peek()
		pal := *look.palette.Peek()
		snapshot := ctrl.items.Peek()
		items, itemIDs := snapshot.items, snapshot.ids
		reduced := tr.reduced.Peek()
		disabledNow := ctrl.paintDisabled() || p.Disabled()
		wasAnimating := st.motion.Animating()

		visibleIDs := itemIDs[:min(lay.placedCount(), len(itemIDs))]
		if disabledNow || reduced || !paintutil.PaintActive(c, r, clip) {
			if wasAnimating {
				st.motion.SnapIDs(st.motion.Open, visibleIDs)
				c.Post(syncSettledState)
			}
		} else if wasAnimating {
			if st.stepTo(p.Now()) {
				motion.RequestFrame(p, tr.interactive.Peek())
			} else {
				c.Post(syncSettledState)
			}
		}

		// Keep foreground glyphs painted on the landing frame where
		// st.stepTo finishes before settled ButtonBase faces mount.
		paintInFlight := wasAnimating || tr.animating.Peek() || !ctrl.open.Peek()
		trigger := st.liquidGeometry(*lay)
		st.paintGen, st.paintRev = st.openGen, snapshot.sourceRev
		paintLiquidCluster(p, pal, trigger, st.paintCircles, st.paintProgress, st.paintBridges,
			items, st.motion.Trigger.Value, lay.iconSize, look.peekIcon(), look.peekCloseIcon(), paintInFlight)
	})
}

// Buttons stay at their destinations for keyboard and accessibility input.
// During expansion only accept a press where this item's glyph has appeared
// and its painted circle overlaps the button. The SDK owns the press until up.
func (ctrl *clusterControl) hitMovingItem(key string, x, y float32) bool {
	st := &ctrl.st
	snapshot := ctrl.items.Peek()
	i, ok := snapshot.index[key]
	if !ok || st.paintGen != st.openGen || st.paintRev != snapshot.sourceRev || i >= len(st.paintCircles) {
		return false
	}
	if float32(clustercore.ItemReveal(st.paintProgress[i])) <= itemRevealThreshold {
		return false
	}
	circle := st.paintCircles[i]
	dx, dy := float64(x)-circle.CX, float64(y)-circle.CY
	return circle.R > 0 && dx*dx+dy*dy <= circle.R*circle.R
}

func (st *clusterState) liquidGeometry(lay clusterLayoutSnap) clustercore.Circle {
	n := lay.placedCount()
	offsets := lay.resolved.Offsets[:n]
	curCircles := ensureCircles(st.paintCircles, n)
	curProg := ensureFloats(st.paintProgress, n)

	trigCircle := lay.settledTrigger
	for i, off := range offsets {
		prog := 0.0
		if i < len(st.motion.Items) {
			prog = st.motion.Items[i].Value
		}
		curProg[i] = prog
		if prog <= itemSettledShowEpsilon {
			curCircles[i] = clustercore.Circle{CX: lay.anchorCenter.X, CY: lay.anchorCenter.Y, R: 0}
			continue
		}
		radScale := 0.72 + 0.28*min(1.0, prog*1.25)
		curCircles[i] = clustercore.Circle{
			CX: lay.anchorCenter.X + off.X*prog,
			CY: lay.anchorCenter.Y + off.Y*prog,
			R:  lay.itemR * radScale,
		}
	}
	bridges := clustercore.BridgePairsInto(
		st.paintBridges,
		trigCircle,
		curCircles,
		lay.settledTrigger,
		lay.settledItems,
		lay.isLine,
		lay.maxBridgeDist,
	)
	st.paintCircles = curCircles
	st.paintProgress = curProg
	st.paintBridges = bridges

	return trigCircle
}

func ensureCircles(buf []clustercore.Circle, n int) []clustercore.Circle {
	if cap(buf) < n {
		return make([]clustercore.Circle, n)
	}
	return buf[:n]
}

func ensureFloats(buf []float64, n int) []float64 {
	if cap(buf) < n {
		return make([]float64, n)
	}
	return buf[:n]
}
