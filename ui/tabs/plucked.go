package tabs

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/tabscore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	// Plucked string reveal and pointer velocity sampling windows.
	pluckedOpenDuration  = 138 * time.Millisecond
	pluckedCloseDuration = 108 * time.Millisecond
	pluckedVelWindow     = 90 * time.Millisecond
)

var pluckedTimings = tabscore.PluckedTimings{
	OpenDuration:  pluckedOpenDuration,
	CloseDuration: pluckedCloseDuration,
	TouchGuard:    theme.DurationFast,
	VelWindow:     pluckedVelWindow,
}

func pluckedSeamColor(compact bool, tok *theme.Tokens) s.Color {
	return themerecipe.PluckedTabSeam(tok, compact)
}

type tabsPluckedHost struct {
	core                   tabscore.PluckedState
	path                   ui.Path
	stripHovered           bool
	stepCancel             func()
	stepAt                 time.Time
	lastUpAt               time.Time
	lastUpX                float32
	lastUpY                float32
	upPendingTouchCheck    bool
	lastPaintedDisabled    bool
	reEnableAt             time.Time
	pendingReEnableRehover bool
}

func toPointerDevice(pt ui.PointerType) tabscore.PointerDevice {
	switch pt {
	case ui.PointerTouch:
		return tabscore.PointerTouch
	case ui.PointerPen:
		return tabscore.PointerPen
	default:
		return tabscore.PointerMouse
	}
}

func (p *tabsPluckedHost) cancelStep() {
	if p.stepCancel != nil {
		p.stepCancel()
		p.stepCancel = nil
		p.stepAt = time.Time{}
	}
}

func (p *tabsPluckedHost) dispose() {
	p.cancelStep()
	p.core.Reset()
	p.stripHovered = false
	p.upPendingTouchCheck = false
	p.lastUpAt = time.Time{}
	p.lastPaintedDisabled = false
	p.reEnableAt = time.Time{}
	p.pendingReEnableRehover = false
}

func (p *tabsPluckedHost) markDirty(st *tabsState) {
	if st == nil || !st.alive || st.variant != Plucked {
		return
	}
	if st.pluckedCanvas.Valid() {
		st.pluckedCanvas.Repaint()
	}
}

func (p *tabsPluckedHost) handleCutoff(st *tabsState, hide, disabled bool) {
	hadStep := p.stepCancel != nil
	p.cancelStep()
	if st == nil || !st.alive || st.variant != Plucked {
		return
	}
	if hide {
		items := st.peekSnapshot().list
		selIdx := st.selectedIndexPeek()
		p.core.BeginHiddenFrame()
		for i, it := range items {
			p.core.SnapItemHidden(it.ID, selIdx >= 0 && selIdx == i)
		}
		p.core.Prune(len(items))
	} else if disabled && p.lastPaintedDisabled && !hadStep {
		return
	}
	if st.pluckedCanvas.Valid() {
		st.pluckedCanvas.Repaint()
	}
}

func (p *tabsPluckedHost) scheduleStep(st *tabsState, now time.Time, pace motion.FramePace, accelerated bool) {
	if st == nil || !st.alive || !st.pluckedCanvas.Valid() {
		return
	}
	fps := pace.EffectiveFPS(accelerated)
	var delay time.Duration
	if fps <= 0 || fps == motion.FPS60 {
		delay = motion.FrameDelayOrDefault(0)
	} else {
		delay = motion.BoundedFrameDelay(fps, time.Second)
	}
	at := now.Add(delay)
	if p.stepCancel != nil && !at.Before(p.stepAt) {
		return
	}
	p.cancelStep()
	p.stepAt = at
	p.stepCancel = st.c.After(delay, func() {
		p.stepCancel = nil
		p.stepAt = time.Time{}
		if st.alive && st.pluckedCanvas.Valid() {
			st.pluckedCanvas.Repaint()
		}
	})
}

func (p *tabsPluckedHost) onStripPointerMove(st *tabsState, x, y float32) {
	if st == nil || !st.alive {
		p.upPendingTouchCheck = false
		return
	}
	if !st.c.Now().Equal(p.lastUpAt) {
		p.upPendingTouchCheck = false
	}
	if st.variant != Plucked || st.reduced.Peek() || st.isDisabledPeek() || st.c.WindowHidden().Peek() {
		return
	}
	p.pendingReEnableRehover = false
	p.reEnableAt = time.Time{}
	if p.core.OnPointerMove(x, y, st.c.Now(), pluckedVelWindow) {
		p.markDirty(st)
	}
}

func (p *tabsPluckedHost) onTabHover(st *tabsState, h bool) {
	if h && !p.reEnableAt.IsZero() && st != nil && st.alive && st.c.Now().Equal(p.reEnableAt) {
		// MyGo runs rehover after paint at the end of the re-enable frame.
		// Record this synthetic hover so a stationary pointer parked over a tab
		// while disabled seeds hover without plucking, while a real PointerMove
		// clears pendingReEnableRehover before the next paint.
		p.reEnableAt = time.Time{}
		p.pendingReEnableRehover = true
	}
	p.markDirty(st)
}

func (p *tabsPluckedHost) onStripHover(st *tabsState, h bool) {
	p.stripHovered = h
	if !h && p.upPendingTouchCheck && st != nil && st.alive && st.c.Now().Equal(p.lastUpAt) {
		// MyGo clears hover synchronously at the end of a touch PointerUp,
		// whereas mouse releases retain hover.
		p.upPendingTouchCheck = false
		p.core.OnPointerDown(p.lastUpX, p.lastUpY, tabscore.PointerTouch)
		p.core.OnPointerUp(p.lastUpX, p.lastUpY, p.lastUpAt)
		p.markDirty(st)
	}
}

func (p *tabsPluckedHost) onStripObserveInput(st *tabsState, ev ui.InputEvent) {
	if st == nil || !st.alive || st.variant != Plucked {
		return
	}
	switch ev.Kind {
	case ui.InputPointerDown:
		p.upPendingTouchCheck = false
		p.core.OnPointerDown(ev.X, ev.Y, toPointerDevice(ev.Pointer))
	case ui.InputPointerUp:
		now := st.c.Now()
		p.core.OnPointerUp(ev.X, ev.Y, now)
		if ev.Pointer == ui.PointerMouse {
			p.lastUpAt = now
			p.lastUpX, p.lastUpY = ev.X, ev.Y
			p.upPendingTouchCheck = true
		} else {
			p.upPendingTouchCheck = false
		}
	}
}

type pluckedColors struct {
	selectedStroke   s.Color
	selectedWidth    float32
	hoverStroke      s.Color
	pressedStroke    s.Color
	inactiveWidth    float32
	disabledSelected s.Color
}

func resolvePluckedColors(t *ui.Theme, accent s.Color, tok *theme.Tokens, mark s.Color) pluckedColors {
	resolvedAccent := paintutil.Color(t, accent)
	resolvedMark := paintutil.Color(t, mark)
	selW, inactW := themerecipe.PluckedTabWidths(tok)
	c := pluckedColors{
		selectedStroke:   resolvedMark,
		selectedWidth:    selW,
		hoverStroke:      paintutil.Color(t, tok.Text.Muted),
		pressedStroke:    paintutil.Color(t, tok.Text.Primary),
		inactiveWidth:    inactW,
		disabledSelected: paintutil.Color(t, tok.Disabled.Icon),
	}
	if resolvedAccent.A != 0 {
		tone := tok.ToneFromSeed(resolvedAccent)
		canvas := paintutil.Color(t, tok.Surface.Canvas)
		c.hoverStroke = paintutil.FitInk(paintutil.Color(t, tone.Border), canvas, theme.ContrastNonText, paintutil.Color(t, tone.Mark))
		c.pressedStroke = paintutil.Color(t, tone.Mark)
	}
	return c
}

type pluckedDrawSpec struct {
	el        ui.Element
	st        *tabscore.PluckedString
	offsetX   float32
	on        bool
	closable  bool
	strokeCol s.Color
	strokeW   float32
}

func attachPluckedCanvas(st *tabsState, list ui.Element) ui.Element {
	if st.variant != Plucked {
		return ui.Element{}
	}
	canvas, ok := paintutil.PassiveCanvas(list, s.Of(s.Position(s.Absolute), s.Insets(0), s.ZIndex(5)))
	if !ok {
		return ui.Element{}
	}
	paintutil.RepaintOnWindowState(canvas)
	var animTimer *paintutil.RepaintTimer
	if st.onReorder != nil {
		animTimer = paintutil.NewRepaintTimer(canvas)
	}

	canvas.Draw(func(painter *ui.Painter, listRect ui.Rect) {
		p := &st.plucked
		if !st.alive || !list.Valid() {
			p.cancelStep()
			return
		}
		items := st.peekSnapshot().list
		if len(items) == 0 {
			p.cancelStep()
			if p.core.HasState() {
				p.core.Reset()
			}
			return
		}

		lb := list.LayoutBounds()
		if lb.W <= 0 || lb.H <= 0 {
			p.cancelStep()
			return
		}

		now := painter.Now()
		swingRoom := tabscore.PluckedSwingRoom(st.compact)
		rtl := st.dirReader.Peek() == ui.RightToLeft
		selIdx := st.selectedIndexPeek()
		tok := paintutil.PaintTokens(st.tokens.Peek(), painter.Theme())
		mark := tabMarkColor(tok, paintutil.Color(painter.Theme(), st.accent))
		colors := resolvePluckedColors(painter.Theme(), st.accent, tok, mark)

		if st.c.WindowHidden().Peek() {
			p.cancelStep()
			p.core.BeginHiddenFrame()
			for i, item := range items {
				p.core.SnapItemHidden(item.ID, selIdx >= 0 && selIdx == i)
			}
			p.core.Prune(len(items))
			return
		}

		disabled := painter.Disabled()
		reduced := st.reduced.Peek() || painter.ReduceMotion()
		inView := st.stripInView == nil || st.stripInView.Peek()
		vis := painter.Visible()

		var specsBuf [4]pluckedDrawSpec
		specs := specsBuf[:0]

		if disabled {
			p.cancelStep()
			p.lastPaintedDisabled = true
			p.reEnableAt = time.Time{}
			p.pendingReEnableRehover = false
			p.core.BeginDisabledFrame()
			for i, item := range items {
				row := st.rowByID(item.ID)
				hovered := row != nil && row.tabHovered
				on := selIdx >= 0 && selIdx == i
				stStr := p.core.SnapItemDisabled(item.ID, on, hovered)
				if on && row != nil && row.tab.Valid() {
					var offX float32
					if row.animX != nil {
						offX = row.animX.Peek()
					}
					specs = append(specs, pluckedDrawSpec{
						el:        row.tab,
						st:        stStr,
						offsetX:   offX,
						on:        true,
						closable:  item.Closable,
						strokeCol: colors.disabledSelected,
						strokeW:   colors.selectedWidth,
					})
				}
			}
			p.core.Prune(len(items))
			p.paintSpecs(st, painter, listRect, lb, vis, specs, swingRoom, rtl, true, false)
			return
		}
		if p.lastPaintedDisabled {
			p.lastPaintedDisabled = false
			p.reEnableAt = now
		} else {
			p.reEnableAt = time.Time{}
		}
		if p.pendingReEnableRehover {
			p.pendingReEnableRehover = false
			p.core.BeginDisabledFrame()
		}

		dragFrom := -1
		if st.drag.core.IsLifted() {
			dragFrom = tabscore.IndexByID(tabItemList(items), st.drag.core.PressID())
		}
		dragging := dragFrom >= 0

		scrollX := ui.Untrack(st.scrollState.X)
		if st.scrollEl.Valid() {
			vp := st.scrollEl.Bounds()
			lbNow := list.Bounds()
			if rtl {
				scrollX = (lbNow.X + lbNow.W) - (vp.X + vp.W)
			} else {
				scrollX = vp.X - lbNow.X
			}
		}
		fc := p.core.BeginFrame(now, scrollX, rtl, reduced, pluckedTimings)

		var stripBox tabscore.Rect
		stripMeasured := false
		anyArmed := false
		animMoving := false
		for i, item := range items {
			row := st.rowByID(item.ID)
			if row == nil || !row.tab.Valid() {
				continue
			}
			on := selIdx >= 0 && selIdx == i
			stStr := p.core.PrepareItem(item.ID, on)

			if item.Disabled {
				p.core.SnapItemDisabledUnselected(stStr)
				continue
			}

			focused := ui.Untrack(row.tab.FocusVisible)
			focusVis := focused && !row.suppressFocusVis
			if !focused {
				row.suppressFocusVis = false
			}
			if dragging {
				if p.core.StepDraggingItem(stStr, i == dragFrom, on, focusVis) {
					continue
				}
			} else {
				hovered := row.tabHovered
				pressed := row.pressed
				pressCanceled := row.pressCanceled
				row.pressCanceled = false
				var tabBox tabscore.Rect
				hasBounds := false
				if p.core.NeedsInputSample(stStr, hovered, pressed, focusVis, on, &fc) {
					tabBox = toCoreRect(row.tab.LayoutBounds())
					if !stripMeasured && st.stripRow.Valid() {
						stripBox = toCoreRect(st.stripRow.LayoutBounds())
						stripMeasured = true
					}
					hasBounds = true
				}
				if p.core.UpdateItem(stStr, item.Closable, hovered, pressed, focusVis, pressCanceled, on, tabBox, stripBox, hasBounds, theme.SpaceControl, &fc) {
					anyArmed = true
				}
			}

			if !stStr.VisibleAt(now, on, reduced) {
				continue
			}
			strokeCol, strokeW := colors.hoverStroke, colors.inactiveWidth
			if on {
				strokeCol, strokeW = colors.selectedStroke, colors.selectedWidth
			} else if stStr.WasPressed() {
				strokeCol = colors.pressedStroke
			}
			var offX float32
			if row.animX != nil {
				offX = row.animX.Peek()
				if offX != row.animX.Target() || row.animX.Velocity() != 0 {
					animMoving = true
				}
			}
			specs = append(specs, pluckedDrawSpec{
				el:        row.tab,
				st:        stStr,
				offsetX:   offX,
				on:        on,
				closable:  item.Closable,
				strokeCol: strokeCol,
				strokeW:   strokeW,
			})
		}
		p.core.EndFrame(len(items), anyArmed, p.stripHovered)

		stringNeedFrame := p.paintSpecs(st, painter, listRect, lb, vis, specs, swingRoom, rtl, reduced, inView)
		canStep := !reduced && inView && st.c.WindowActive().Peek() && !st.c.WindowHidden().Peek()
		switch {
		case animMoving && canStep && animTimer != nil:
			p.cancelStep()
			animTimer.Request(painter, 0)
		case stringNeedFrame && canStep:
			p.scheduleStep(st, now, st.pace.Peek(), painter.Accelerated())
		default:
			p.cancelStep()
		}
	})

	return canvas
}

func (p *tabsPluckedHost) paintSpecs(
	st *tabsState,
	painter *ui.Painter,
	listRect, lb, vis ui.Rect,
	specs []pluckedDrawSpec,
	swingRoom float32,
	rtl, reduced, inView bool,
) bool {
	if len(specs) == 0 {
		return false
	}
	t := painter.Now()
	needFrame := false
	for _, sp := range specs {
		if !sp.el.Valid() {
			continue
		}
		tb := sp.el.LayoutBounds()
		if tb.W <= 0 || tb.H <= 0 {
			continue
		}
		r := ui.Rect{
			X: listRect.X + (tb.X - lb.X) + sp.offsetX,
			Y: listRect.Y + (tb.Y - lb.Y),
			W: tb.W,
			H: tb.H,
		}
		paintBox := ui.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H + swingRoom}
		if !paintutil.VisibleOverlap(paintBox, vis) {
			continue
		}
		stroke := tabscore.EvalPluckedStroke(toCoreRect(r), theme.SpaceControl, sp.closable, rtl, sp.st, t, sp.on, reduced)
		if stroke.Draw {
			p.path.Reset().Cap(ui.RoundCap).MoveTo(stroke.X0, stroke.RestY)
			if stroke.Flat {
				p.path.LineTo(stroke.X1, stroke.RestY)
			} else {
				p.path.QuadTo(stroke.CtrlX, stroke.CtrlY, stroke.X1, stroke.RestY)
			}
			if stroke.Trim {
				p.path.Trim(stroke.TrimFrom, stroke.TrimTo)
			}
			painter.StrokePath(&p.path, sp.strokeW, sp.strokeCol)
		}
		if stroke.NeedFrame && inView && paintutil.PaintActive(st.c, paintBox, vis) {
			needFrame = true
		}
	}
	return needFrame
}
