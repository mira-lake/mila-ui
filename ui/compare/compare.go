package compare

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/comparecore"
	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var (
	compareRootBase = s.Of(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.MinHeight(0),
		s.Overflow(s.Clip),
	)
	compareRailBase = s.Of(
		s.Position(s.Absolute),
		s.Insets(0),
		s.ZIndex(2),
	)
)

type compareController struct {
	c    *ui.Context
	root ui.Element
	rail ui.Element
	o    Options

	core             comparecore.State
	effSig           *ui.Signal[float64]
	alive            bool
	primaryDown      bool
	selfPressHandled bool
	lastPtrX         float32
	vel              dragVelocityTracker
	chevronPath      ui.Path
	lastAnimTgt      float32
	animatingPos     bool
	lastFineStep     float64
	lastDisabled     bool
	hovered          bool
	focusVis         bool
	hasPreview       bool
	lastPreviewPos   float64

	posAnim        *ui.Animated
	hoverAnim      *ui.Animated
	pressAnim      *ui.Animated
	posSettledSig  *ui.Signal[bool]
	railHiddenSig  *ui.Signal[bool]
	draggingSig    *ui.Signal[bool]
	pressActiveSig *ui.Signal[bool]
	hoverSig       *ui.Signal[bool]
	focusVisSig    *ui.Signal[bool]
	currentSig     *ui.Signal[float64]
	fineStepSig    *ui.Signal[float64]
	cutSig         *ui.Signal[bool]

	winHidden   ui.Reader[bool]
	winActive   ui.Reader[bool]
	inView      ui.Reader[bool]
	reduced     ui.Reader[bool]
	rtl         ui.Reader[bool]
	disabled    ui.Reader[bool]
	disSentinel ui.Element
	tokReader   ui.Reader[*theme.Tokens]

	mode         comparecore.Interaction
	edge         comparecore.EdgeBehavior
	radius       float32
	step         float64
	disableFlick bool
}

func (st *compareController) currentDisabled() bool {
	if !st.disSentinel.Valid() || !st.root.Valid() {
		return st.disabled.Peek()
	}
	if !paintutil.DisabledNow(st.root, st.disSentinel) {
		return false
	}
	_, _, ok := st.root.WindowToLocal(0, 0)
	return ok || st.disabled.Peek()
}

func (st *compareController) currentReduced() bool {
	return st.reduced.Peek() || st.c.Instant()
}

func (st *compareController) projectLocalX(ev ui.PointerEvent) float32 {
	if st.root.Valid() {
		if lx, _, ok := st.root.WindowToLocal(ev.Window.X, ev.Window.Y); ok && !math.IsNaN(float64(lx)) && !math.IsInf(float64(lx), 0) {
			return lx
		}
	}
	return ev.X
}

func (st *compareController) layoutWidth() float32 {
	if !st.root.Valid() {
		return 0
	}
	return st.root.LayoutBounds().W
}

func (st *compareController) drivePosMotion(plan comparecore.MotionPlan, settleImmediately bool) {
	if plan.Jump || settleImmediately {
		st.animatingPos = false
		st.lastAnimTgt = plan.Target
		if st.posAnim.Peek() != plan.Target || !ui.Untrack(st.posAnim.Settled) {
			st.posAnim.Jump(plan.Target)
			st.posAnim.Stop()
		}
		st.posSettledSig.Set(true)
		return
	}
	// Preserve an in-flight spring already heading toward the exact same target
	// unless a new flick velocity is explicitly handed off.
	if st.animatingPos && st.lastAnimTgt == plan.Target && !plan.UseFlickVel {
		return
	}
	anim := compareGlideSpring
	switch plan.Kind {
	case comparecore.MotionKey:
		anim = compareKeySpring
	case comparecore.MotionFlick:
		if plan.UseFlickVel {
			anim = flickSpring(plan.FlickVel)
		}
	}
	// Clear any synthetic Jump velocity left over from a preceding drag when
	// launching a non-flick glide or keyboard step.
	if !plan.UseFlickVel && !st.animatingPos {
		st.posAnim.Stop()
	}
	st.lastAnimTgt = plan.Target
	st.animatingPos = true
	st.posAnim.Animate(plan.Target, anim)
	settled := ui.Untrack(st.posAnim.Settled)
	if settled {
		st.animatingPos = false
	}
	st.posSettledSig.Set(settled)
}

func (st *compareController) syncHitSnapshot() comparecore.VisualResult {
	cut := st.core.Cut()
	reduced := st.currentReduced() || cut
	return st.core.FinishVisual(comparecore.VisualFinishInput{
		Target:     float32(st.currentSig.Peek()),
		RawShown:   st.posAnim.Peek(),
		PosSettled: st.posSettledSig.Peek(),
		Reduced:    reduced,
		Mode:       st.mode,
		Edge:       st.edge,
		RTL:        st.rtl.Peek(),
		Disabled:   cut || st.currentDisabled(),
	})
}

func (st *compareController) syncVisual(target float32, reduced, cut bool, rtl, disabled bool) {
	settled := st.posSettledSig.Peek()
	rawShown := st.posAnim.Peek()
	visual := st.core.FinishVisual(comparecore.VisualFinishInput{
		Target:     target,
		RawShown:   rawShown,
		PosSettled: settled,
		Reduced:    reduced,
		Mode:       st.mode,
		Edge:       st.edge,
		RTL:        rtl,
		Disabled:   cut || disabled,
	})
	prevHidden := st.railHiddenSig.Peek()
	prevCut := st.cutSig.Peek()
	st.railHiddenSig.Set(visual.RailHidden)
	st.draggingSig.Set(st.core.Dragging())
	st.pressActiveSig.Set(st.core.PressActive())
	st.cutSig.Set(cut)
	if st.rail.Valid() && (visual.RailHidden != prevHidden || cut != prevCut) {
		st.rail.Repaint()
	}
}

func (st *compareController) syncInteractiveAnimations(cut, railHidden, winActive, reduced, rebound bool) {
	hovered := !cut && !railHidden && winActive && st.hovered
	pressed := !cut && !railHidden && winActive && st.core.PressActive()
	hoverTarget := float32(0)
	if hovered || pressed {
		hoverTarget = 1
	}
	pressTarget := float32(0)
	if pressed {
		pressTarget = 1
	}
	if reduced || rebound {
		if st.hoverAnim.Peek() != hoverTarget || !ui.Untrack(st.hoverAnim.Settled) {
			st.hoverAnim.Jump(hoverTarget)
			st.hoverAnim.Stop()
		}
		if st.pressAnim.Peek() != pressTarget || !ui.Untrack(st.pressAnim.Settled) {
			st.pressAnim.Jump(pressTarget)
			st.pressAnim.Stop()
		}
		return
	}
	st.hoverAnim.Animate(hoverTarget, compareHoverAnim)
	st.pressAnim.Animate(pressTarget, comparePressAnim)
}

func (st *compareController) reconcile(shortcutRepeated bool) {
	if !st.alive {
		return
	}
	rawPos := st.effSig.Peek()
	disabledNow := st.currentDisabled()
	st.lastDisabled = disabledNow
	winHidden := st.winHidden.Peek()
	winActive := st.winActive.Peek()
	inView := st.inView.Peek()
	reduced := st.currentReduced()
	rtl := st.rtl.Peek()

	frame := st.core.BeginFrame(comparecore.FrameInput{
		RawPos:           rawPos,
		WindowHidden:     winHidden,
		InView:           inView,
		Disabled:         disabledNow,
		Reduced:          reduced,
		ShortcutRepeated: shortcutRepeated,
		Step:             st.step,
	})
	if frame.RotateControl {
		st.primaryDown = false
		st.hasPreview = false
		st.vel.clear()
	}
	if frame.RestorePos {
		st.effSig.Set(frame.RestoredPos)
		rawPos = frame.RestoredPos
		st.hasPreview = false
	}

	st.currentSig.Set(frame.Current)
	st.fineStepSig.Set(frame.FineStep)
	if st.rail.Valid() && frame.FineStep != st.lastFineStep {
		st.lastFineStep = frame.FineStep
		st.rail.Step(frame.FineStep * 100)
	}

	motionPlan := st.core.PlanMotion(frame.Current, frame.Reduced)
	st.drivePosMotion(motionPlan, motionPlan.Jump || frame.Cut || frame.Reduced)
	st.syncVisual(motionPlan.Target, frame.Reduced, frame.Cut, rtl, disabledNow)
	st.syncInteractiveAnimations(frame.Cut, st.railHiddenSig.Peek(), winActive, frame.Reduced, frame.Rebound)
	st.core.RecordLastValue(rawPos)
}

func (st *compareController) applyPointerEdit(edit comparecore.Edit) {
	if !edit.Pending {
		return
	}
	if st.core.Cut() || st.currentDisabled() || st.winHidden.Peek() {
		return
	}
	st.core.ApplyEdit(edit)
	if edit.WriteValue {
		st.effSig.Set(edit.NextPos)
		if st.primaryDown && !edit.FireCommit {
			st.hasPreview = true
			st.lastPreviewPos = edit.NextPos
		} else {
			st.hasPreview = false
		}
	} else if edit.FireCommit {
		st.hasPreview = false
	}
	if edit.FireChange && st.o.OnChange != nil {
		st.o.OnChange()
	}
	if edit.FireCommit && st.o.OnCommit != nil {
		st.o.OnCommit()
	}
}

func (st *compareController) cancelActiveDrag(fireChange bool) {
	if !st.alive || (!st.primaryDown && !st.core.PressActive()) {
		return
	}
	st.primaryDown = false
	st.selfPressHandled = false
	st.vel.clear()
	rawPos := st.effSig.Peek()
	cur := clampPosition(rawPos)
	hadPreview := st.hasPreview
	lastPreview := st.lastPreviewPos
	st.hasPreview = false
	hostOverwrote := !hadPreview || !sameFloat64(rawPos, lastPreview)

	st.core.HandlePointerEvent(comparecore.PointerEvent{
		Kind:     comparecore.PointerUp,
		Button:   0,
		Canceled: true,
	})
	edit := st.core.ResolvePointer(comparecore.PointerStepInput{
		RawPos:         rawPos,
		Current:        cur,
		Width:          st.layoutWidth(),
		RTL:            st.rtl.Peek(),
		Reduced:        st.currentReduced() || st.core.Cut(),
		Interaction:    st.mode,
		DisableFlick:   st.disableFlick,
		SpringDuration: theme.DurationSpring,
		PressCanceled:  true,
	})
	if edit.Pending && !hostOverwrote {
		st.core.ApplyEdit(edit)
		if edit.WriteValue {
			st.effSig.Set(edit.NextPos)
		}
		if fireChange && edit.FireChange && st.o.OnChange != nil {
			st.o.OnChange()
		}
	}
	st.reconcile(false)
}

func (st *compareController) handlePointer(ev ui.PointerEvent) {
	if !st.alive {
		return
	}

	switch ev.Kind {
	case ui.PointerPress:
		if ev.Button != 0 {
			if st.primaryDown || st.core.PressActive() {
				st.cancelActiveDrag(true)
			}
			return
		}
		if st.currentDisabled() || st.winHidden.Peek() || st.core.Cut() || st.railHiddenSig.Peek() {
			return
		}
		st.syncHitSnapshot()
		lx := st.projectLocalX(ev)
		st.primaryDown = true
		st.selfPressHandled = true
		st.lastPtrX = lx
		st.vel.reset(st.c.Now(), lx)

		st.core.HandlePointerEvent(comparecore.PointerEvent{
			Kind:   comparecore.PointerDown,
			Button: 0,
			X:      lx,
			Clicks: ev.Clicks,
		})
		rawPos := st.effSig.Peek()
		edit := st.core.ResolvePointer(comparecore.PointerStepInput{
			RawPos:         rawPos,
			Current:        clampPosition(rawPos),
			Width:          st.layoutWidth(),
			RTL:            st.rtl.Peek(),
			Reduced:        st.currentReduced(),
			Interaction:    st.mode,
			DisableFlick:   st.disableFlick,
			SpringDuration: theme.DurationSpring,
			HeldPrimary:    true,
		})
		st.applyPointerEdit(edit)
		st.reconcile(false)

	case ui.PointerMove:
		if ev.Button != 0 || !st.primaryDown {
			return
		}
		if st.currentDisabled() || st.winHidden.Peek() || st.core.Cut() {
			st.cancelActiveDrag(false)
			return
		}
		lx := st.projectLocalX(ev)
		dx := lx - st.lastPtrX
		st.lastPtrX = lx
		st.vel.sample(st.c.Now(), lx)

		st.core.HandlePointerEvent(comparecore.PointerEvent{
			Kind:   comparecore.PointerMove,
			Button: 0,
			X:      lx,
		})
		rawPos := st.effSig.Peek()
		edit := st.core.ResolvePointer(comparecore.PointerStepInput{
			RawPos:         rawPos,
			Current:        clampPosition(rawPos),
			Width:          st.layoutWidth(),
			RTL:            st.rtl.Peek(),
			Reduced:        st.currentReduced(),
			Interaction:    st.mode,
			DisableFlick:   st.disableFlick,
			SpringDuration: theme.DurationSpring,
			DragDX:         dx,
			HeldPrimary:    true,
		})
		st.applyPointerEdit(edit)
		st.reconcile(false)

	case ui.PointerRelease:
		// MyGo clears native single-button pointer capture on any button
		// release; abort an active primary drag if another button releases.
		if ev.Button != 0 {
			if st.primaryDown {
				st.cancelActiveDrag(true)
			}
			return
		}
		if !st.primaryDown {
			return
		}
		if st.currentDisabled() || st.winHidden.Peek() || st.core.Cut() {
			st.cancelActiveDrag(false)
			return
		}
		st.primaryDown = false
		st.hasPreview = false
		lx := st.projectLocalX(ev)
		wasMoved := st.core.Dragging()
		st.vel.sample(st.c.Now(), lx)
		vx := st.vel.velocity(st.c.Now())
		st.vel.clear()

		st.core.HandlePointerEvent(comparecore.PointerEvent{
			Kind:   comparecore.PointerUp,
			Button: 0,
			X:      lx,
			Clicks: ev.Clicks,
		})
		rawPos := st.effSig.Peek()
		edit := st.core.ResolvePointer(comparecore.PointerStepInput{
			RawPos:         rawPos,
			Current:        clampPosition(rawPos),
			Width:          st.layoutWidth(),
			RTL:            st.rtl.Peek(),
			Reduced:        st.currentReduced(),
			Interaction:    st.mode,
			DisableFlick:   st.disableFlick,
			SpringDuration: theme.DurationSpring,
			HeldPrimary:    false,
			DragVX:         vx,
			DragEnded:      wasMoved,
		})
		st.applyPointerEdit(edit)
		st.reconcile(false)

	case ui.PointerCancel:
		st.cancelActiveDrag(true)
	}
}

func (st *compareController) handleKey(ev ui.KeyEvent) bool {
	if !st.alive || st.currentDisabled() || st.winHidden.Peek() || st.core.Cut() || st.core.PressActive() || st.railHiddenSig.Peek() {
		return false
	}
	if ev.Mods != 0 && ev.Mods != ui.Shift {
		return false
	}
	rtl := st.rtl.Peek()
	incKey, decKey := ui.KeyRight, ui.KeyLeft
	if rtl {
		incKey, decKey = ui.KeyLeft, ui.KeyRight
	}

	fine := st.fineStepSig.Peek()
	coarse := min(1.0, max(fine*3, 0.15))
	var delta float64
	var absolute bool
	var target float64

	switch {
	case ev.Mods == 0 && (ev.Key == incKey || ev.Key == ui.KeyUp):
		delta = fine
	case ev.Mods == 0 && (ev.Key == decKey || ev.Key == ui.KeyDown):
		delta = -fine
	case ev.Mods == ui.Shift && (ev.Key == incKey || ev.Key == ui.KeyUp):
		delta = coarse
	case ev.Mods == 0 && ev.Key == ui.KeyPageUp:
		delta = coarse
	case ev.Mods == ui.Shift && (ev.Key == decKey || ev.Key == ui.KeyDown):
		delta = -coarse
	case ev.Mods == 0 && ev.Key == ui.KeyPageDown:
		delta = -coarse
	case ev.Mods == 0 && ev.Key == ui.KeyHome:
		absolute, target = true, 0
	case ev.Mods == 0 && ev.Key == ui.KeyEnd:
		absolute, target = true, 1
	default:
		return false
	}

	reduced := st.currentReduced() || ev.Repeat
	next, changed := st.core.ApplyKeyStep(st.effSig.Peek(), delta, absolute, target, reduced)
	if !changed {
		return true
	}
	st.effSig.Set(next)
	if st.o.OnChange != nil {
		st.o.OnChange()
	}
	if st.o.OnCommit != nil {
		st.o.OnCommit()
	}
	st.reconcile(ev.Repeat)
	return true
}

func sameFloat64(a, b float64) bool {
	return (math.IsNaN(a) && math.IsNaN(b)) || a == b
}

func clampPosition(v float64) float64 {
	if math.IsNaN(v) {
		return 0.5
	}
	if v <= 0 {
		return 0
	}
	if v >= 1 {
		return 1
	}
	return v
}

// Compare renders a horizontal before/after comparison container with two
// aligned full-size viewports clipped along a draggable divider.
//
// Callers retain position (*ui.Signal[float64] in [0, 1], where 0 reveals only
// after and 1 reveals only before). Values outside [0, 1] clamp to the nearest
// edge and NaN renders as 0.5 without mutating position until user interaction.
// A nil position falls back to local component state initialized at 0.5 and
// still fires OnChange and OnCommit on user edits. Modifying position
// externally supersedes any active drag and glides smoothly to the new target;
// callers swap position signals via ui.DynamicOn.
//
// Both before and after may be nil. Non-nil callbacks mount once inside
// absolutely positioned full-size layers so their subtrees retain scroll and
// local state. Because both layers are absolutely positioned, callers must size
// the returned root element explicitly with s.Height, s.Size, s.Fill, or s.Grow.
func Compare(position *ui.Signal[float64], o Options, before, after func()) ui.Element {
	c := ui.Current()
	mode := toCoreInteraction(o.Interaction)
	edge := toCoreEdge(o.Edge)
	radius := kernelbase.ClampNonNeg32(o.Radius)

	root := ui.Box().Style(compareRootBase)
	if radius > 0 {
		root.Style(s.Radius(radius))
	}

	effSig := position
	if effSig == nil {
		effSig = ui.NewSignal(0.5).OwnedWrite()
	}

	st := &compareController{
		c:              c,
		root:           root,
		o:              o,
		core:           comparecore.NewState(),
		effSig:         effSig,
		alive:          true,
		posSettledSig:  ui.NewSignal(true).OwnedWrite(),
		railHiddenSig:  ui.NewSignal(false).OwnedWrite(),
		draggingSig:    ui.NewSignal(false).OwnedWrite(),
		pressActiveSig: ui.NewSignal(false).OwnedWrite(),
		hoverSig:       ui.NewSignal(false).OwnedWrite(),
		focusVisSig:    ui.NewSignal(false).OwnedWrite(),
		currentSig:     ui.NewSignal(0.5).OwnedWrite(),
		fineStepSig:    ui.NewSignal(0.05).OwnedWrite(),
		cutSig:         ui.NewSignal(false).OwnedWrite(),
		winHidden:      c.WindowHidden(),
		winActive:      c.WindowActive(),
		inView:         root.InView(ui.InViewOptions{}),
		reduced:        motion.Reduced(),
		rtl:            mount.WatchRTL(c, root),
		disabled:       paintutil.EffectiveDisabled(root),
		disSentinel:    paintutil.DisabledProbe(root),
		tokReader:      paintutil.ObserveTheme(root),
		mode:           mode,
		edge:           edge,
		radius:         radius,
		step:           o.Step,
		disableFlick:   o.DisableFlick,
	}

	// Seed initial state synchronously at mount so Frame 1 settles with zero
	// pending frames.
	initRaw := st.effSig.Peek()
	initFrame := st.core.BeginFrame(comparecore.FrameInput{
		RawPos:       initRaw,
		BoundChanged: true,
		WindowHidden: st.winHidden.Peek(),
		InView:       true,
		Disabled:     st.currentDisabled(),
		Reduced:      st.currentReduced(),
		Step:         st.step,
	})
	initMotion := st.core.PlanMotion(initFrame.Current, initFrame.Reduced)
	st.posAnim = ui.NewAnimated(initMotion.Target, compareGlideSpring)
	st.hoverAnim = ui.NewAnimated(0, compareHoverAnim)
	st.pressAnim = ui.NewAnimated(0, comparePressAnim)
	st.lastAnimTgt = initMotion.Target
	st.lastFineStep = initFrame.FineStep
	st.currentSig.Set(initFrame.Current)
	st.fineStepSig.Set(initFrame.FineStep)
	st.cutSig.Set(initFrame.Cut)
	initVisual := st.core.FinishVisual(comparecore.VisualFinishInput{
		Target:     initMotion.Target,
		RawShown:   initMotion.Target,
		PosSettled: true,
		Reduced:    initFrame.Reduced,
		Mode:       st.mode,
		Edge:       st.edge,
		RTL:        st.rtl.Peek(),
		Disabled:   initFrame.Cut || st.currentDisabled(),
	})
	st.railHiddenSig.Set(initVisual.RailHidden)
	st.core.RecordLastValue(initRaw)

	ui.OnCleanup(func() {
		st.alive = false
		st.primaryDown = false
		st.vel.clear()
		st.posAnim.Stop()
		st.hoverAnim.Stop()
		st.pressAnim.Stop()
	})

	readShown := func() float32 {
		v := st.posAnim.Get()
		if v <= 0 {
			return 0
		}
		if v >= 1 {
			return 1
		}
		return v
	}

	rootSize := root.Size()

	root.Children(func() {
		rail := ui.Box().Key("compare-rail").
			Style(
				compareRailBase,
				s.Cursor(func() s.CursorShape {
					if st.cutSig.Get() || st.railHiddenSig.Get() {
						return s.CursorDefault
					}
					if st.draggingSig.Get() {
						return s.CursorGrabbing
					}
					return s.CursorResizeEW
				}),
			).
			Focusable().
			FocusRing(false).
			DimDisabled(false).
			Role(ui.RoleSlider).
			Orientation(ui.Horizontal).
			IgnoreInput(st.railHiddenSig).
			AccessHidden(st.railHiddenSig).
			Range(0, 100, func() float64 { return st.currentSig.Get() * 100 }).
			Step(initFrame.FineStep * 100).
			Value(func() string { return comparecore.FormatPercent(st.currentSig.Get() * 100) }).
			HitTest(func(x, y float32, r ui.Rect) bool {
				st.syncHitSnapshot()
				return st.core.HitTest(x, y, fromUIRect(r))
			})

		if o.Label != nil {
			rail.Label(func() string {
				if l := o.Label(); l != "" {
					return l
				}
				return i18n.TextFor(i18n.ResolveLocaleIn(c), "compareLabel", nil)
			})
		} else {
			rail.Label(func() string {
				return i18n.TextFor(i18n.ResolveLocaleIn(c), "compareLabel", nil)
			})
		}

		st.rail = rail

		rail.OnPointer(func(ev ui.PointerEvent) { st.handlePointer(ev) })
		rail.OnPressOutside(func() {
			st.selfPressHandled = false
			if st.primaryDown || st.core.PressActive() {
				st.cancelActiveDrag(true)
			}
		})
		rail.OnPressInside(func() {
			if st.selfPressHandled {
				st.selfPressHandled = false
				return
			}
			if st.primaryDown || st.core.PressActive() {
				st.cancelActiveDrag(true)
			}
		})
		rail.OnKey(func(ev ui.KeyEvent) bool { return st.handleKey(ev) })
		rail.OnHover(func(in bool) {
			st.hovered = in
			st.hoverSig.Set(in)
			st.syncInteractiveAnimations(
				st.core.Cut(),
				st.railHiddenSig.Peek(),
				st.winActive.Peek(),
				st.currentReduced() || st.core.Cut(),
				false,
			)
		})
		rail.OnFocus(func(in bool) {
			if !in && (st.primaryDown || st.core.PressActive()) {
				// Focus loss during a drag (including synchronous ancestor
				// disable before the next paint) rolls back uncommitted edits
				// without firing OnCommit or clobbering concurrent host writes.
				st.cancelActiveDrag(false)
			}
		})

		ui.Effect(func() {
			fv := rail.FocusVisible()
			st.focusVis = fv
			st.focusVisSig.Set(fv)
			rail.Repaint()
		})

		rail.Draw(func(p *ui.Painter, r ui.Rect) {
			if st.winHidden.Peek() || !paintutil.VisibleOverlap(r, p.Visible()) {
				return
			}
			tok := paintutil.PaintTokens(st.tokReader.Peek(), p.Theme())
			paintDis := p.Disabled()
			cutOrDis := st.core.Cut() || st.lastDisabled || paintDis
			pal := resolveComparePalette(tok, cutOrDis)
			hoverLevel := st.hoverAnim.Peek()
			pressLevel := st.pressAnim.Peek()
			focused := !cutOrDis && !st.railHiddenSig.Peek() && st.winActive.Peek() && st.focusVis
			if cutOrDis {
				hoverLevel, pressLevel, focused = 0, 0, false
			}
			paintCompareDivider(p, r, pal, dividerPaintParams{
				shown:        st.posAnim.Peek(),
				radius:       st.radius,
				rtl:          st.rtl.Peek(),
				edge:         st.edge,
				hoverLevel:   hoverLevel,
				pressLevel:   pressLevel,
				focused:      focused,
				highContrast: tok.HighContrast,
				chevronPath:  &st.chevronPath,
			})
		})

		renderDualViewport(readShown, st.rtl, o.Interaction == SurfaceDrag, before, after)
		renderCornerLabels(
			rootSize,
			readShown,
			st.radius,
			st.rtl,
			o.BeforeLabel,
			o.AfterLabel,
			st.tokReader,
		)
	})

	// Mirror posAnim.Settled() via Watch (never inside Draw).
	ui.Watch(st.posAnim.Settled, func(settled, _ bool) {
		if !st.alive {
			return
		}
		if settled {
			st.animatingPos = false
		}
		st.posSettledSig.Set(settled)
	})

	// Repaint the divider rail on pure paint-time animation ticks, theme
	// changes, or focus changes without recreating or measuring any nodes.
	paintInit := false
	readers.WatchUint64(func() uint64 {
		h := fnvOffset64
		h = mixHash64(h, uint64(math.Float32bits(st.posAnim.Get())))
		h = mixHash64(h, uint64(math.Float32bits(st.hoverAnim.Get())))
		h = mixHash64(h, uint64(math.Float32bits(st.pressAnim.Get())))
		h = mixHash64(h, paintutil.TokenStamp(st.tokReader.Get()))
		h = mixBool64(h, st.focusVisSig.Get())
		h = mixBool64(h, st.winActive.Get())
		h = mixBool64(h, st.rtl.Get())
		return h | 1
	}, func(_, _ uint64) {
		if !st.alive {
			return
		}
		if !paintInit {
			paintInit = true
			return
		}
		visual := st.syncHitSnapshot()
		if visual.RailHidden != st.railHiddenSig.Peek() {
			st.railHiddenSig.Set(visual.RailHidden)
		}
		if st.rail.Valid() {
			st.rail.Repaint()
		}
	})

	// Reconcile state machine whenever reactive host inputs change.
	watchInit := false
	readers.WatchUint64(func() uint64 {
		h := fnvOffset64
		h = mixHash64(h, math.Float64bits(st.effSig.Get()))
		h = mixBool64(h, st.winHidden.Get())
		h = mixBool64(h, st.winActive.Get())
		h = mixBool64(h, st.inView.Get())
		h = mixBool64(h, st.disabled.Get())
		h = mixBool64(h, st.reduced.Get())
		h = mixBool64(h, st.rtl.Get())
		h = mixBool64(h, st.posSettledSig.Get())
		return h | 1
	}, func(_, _ uint64) {
		if !watchInit {
			watchInit = true
			return
		}
		st.reconcile(false)
	})

	return root
}
