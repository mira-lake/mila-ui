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
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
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
	lastDragW        float32
	lastDragRTL      bool
	vel              pointerVelocity
	chevronPath      ui.Path
	lastAnimTgt      float32
	animatingPos     bool
	lastDisabled     bool
	hovered          bool
	focusVis         bool
	hasPreview       bool
	lastPreviewPos   float64

	posAnim       *ui.Animated
	hoverAnim     *ui.Animated
	pressAnim     *ui.Animated
	posSettledSig *ui.Signal[bool]
	railHiddenSig *ui.Signal[bool]
	draggingSig   *ui.Signal[bool]
	currentSig    *ui.Signal[float64]
	cutSig        *ui.Signal[bool]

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
	fineStep     float64
	coarseStep   float64
	disableFlick bool
}

func (st *compareController) currentDisabled() bool {
	return probeDisabledNow(st.root, st.disSentinel, st.disabled)
}

func (st *compareController) currentReduced() bool {
	return st.reduced.Peek() || st.c.Instant()
}

func (st *compareController) projectLocalXY(ev ui.PointerEvent) (float32, float32) {
	if st.root.Valid() {
		if lx, ly, ok := st.root.WindowToLocal(ev.Window.X, ev.Window.Y); ok &&
			!math.IsNaN(float64(lx)) && !math.IsInf(float64(lx), 0) &&
			!math.IsNaN(float64(ly)) && !math.IsInf(float64(ly), 0) {
			return lx, ly
		}
	}
	return ev.X, ev.Y
}

func (st *compareController) layoutSize() (float32, float32) {
	if !st.root.Valid() {
		return 0, 0
	}
	b := st.root.LayoutBounds()
	return b.W, b.H
}

func (st *compareController) pointerStepInput(rawPos float64, reduced bool) comparecore.PointerStepInput {
	w, h := st.layoutSize()
	return comparecore.PointerStepInput{
		RawPos:         rawPos,
		Current:        comparecore.ClampPosition(rawPos),
		Width:          w,
		Height:         h,
		RTL:            st.rtl.Peek(),
		Reduced:        reduced,
		Interaction:    st.mode,
		DisableFlick:   st.disableFlick,
		SpringDuration: theme.DurationSpring,
	}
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
	cur := st.currentSig.Peek()
	return st.core.FinishVisual(comparecore.VisualFinishInput{
		Target:        float32(cur),
		LogicalPos:    cur,
		HasLogicalPos: true,
		RawShown:      st.posAnim.Peek(),
		PosSettled:    st.posSettledSig.Peek(),
		Reduced:       reduced,
		Mode:          st.mode,
		Edge:          st.edge,
		RTL:           st.rtl.Peek(),
		Disabled:      cut || st.currentDisabled(),
	})
}

func (st *compareController) syncVisual(target float32, logicalPos float64, reduced, cut bool, rtl, disabled bool) {
	settled := st.posSettledSig.Peek()
	rawShown := st.posAnim.Peek()
	visual := st.core.FinishVisual(comparecore.VisualFinishInput{
		Target:        target,
		LogicalPos:    logicalPos,
		HasLogicalPos: true,
		RawShown:      rawShown,
		PosSettled:    settled,
		Reduced:       reduced,
		Mode:          st.mode,
		Edge:          st.edge,
		RTL:           rtl,
		Disabled:      cut || disabled,
	})
	prevHidden := st.railHiddenSig.Peek()
	prevCut := st.cutSig.Peek()
	st.railHiddenSig.Set(visual.RailHidden)
	st.draggingSig.Set(st.core.Dragging())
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
	winActive := st.winActive.Peek()
	if !winActive && (st.primaryDown || st.core.PressActive()) {
		st.cancelActiveDrag()
		return
	}

	rawPos := st.effSig.Peek()
	disabledNow := st.currentDisabled()
	st.lastDisabled = disabledNow
	winHidden := st.winHidden.Peek()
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
	restored := false
	if frame.RestorePos {
		prevRaw := rawPos
		st.effSig.Set(frame.RestoredPos)
		rawPos = frame.RestoredPos
		st.hasPreview = false
		restored = !comparecore.SameFloat(prevRaw, frame.RestoredPos)
	}

	st.currentSig.Set(frame.Current)

	motionPlan := st.core.PlanMotion(frame.Current, frame.Reduced)
	st.drivePosMotion(motionPlan, motionPlan.Jump || frame.Cut || frame.Reduced)
	st.syncVisual(motionPlan.Target, frame.Current, frame.Reduced, frame.Cut, rtl, disabledNow)
	st.syncInteractiveAnimations(frame.Cut, st.railHiddenSig.Peek(), winActive, frame.Reduced, frame.Rebound)
	st.core.RecordLastValue(rawPos)

	if restored && st.o.OnChange != nil {
		st.o.OnChange()
		if st.alive && !comparecore.SameFloat(st.effSig.Peek(), rawPos) {
			st.reconcile(false)
		}
	}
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
	if edit.FireCommit && st.o.OnCommit != nil && st.alive {
		if !comparecore.SameFloat(st.effSig.Peek(), edit.Origin) {
			st.o.OnCommit()
		}
	}
}

func (st *compareController) cancelActiveDrag() {
	st.rollbackDrag(st.o.OnChange)
}

func (st *compareController) rollbackDrag(onChange func()) {
	if !st.alive || (!st.primaryDown && !st.core.PressActive()) {
		return
	}
	st.primaryDown = false
	st.selfPressHandled = false
	st.vel.clear()
	rawPos := st.effSig.Peek()
	hadPreview := st.hasPreview
	lastPreview := st.lastPreviewPos
	st.hasPreview = false
	hostOverwrote := !hadPreview || !comparecore.SameFloat(rawPos, lastPreview)

	st.core.HandlePointerEvent(comparecore.PointerEvent{
		Kind:     comparecore.PointerUp,
		Button:   0,
		Canceled: true,
	})
	stepIn := st.pointerStepInput(rawPos, st.currentReduced() || st.core.Cut())
	stepIn.PressCanceled = true
	edit := st.core.ResolvePointer(stepIn)
	if edit.Pending && !hostOverwrote {
		st.core.ApplyEdit(edit)
		if edit.WriteValue {
			st.effSig.Set(edit.NextPos)
		}
		if edit.FireChange && onChange != nil {
			onChange()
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
				st.cancelActiveDrag()
			}
			return
		}
		if st.currentDisabled() || st.winHidden.Peek() || st.core.Cut() || st.railHiddenSig.Peek() {
			return
		}
		st.syncHitSnapshot()
		lx, ly := st.projectLocalXY(ev)
		w, _ := st.layoutSize()
		st.primaryDown = true
		st.selfPressHandled = true
		st.lastPtrX = lx
		st.lastDragW = w
		st.lastDragRTL = st.rtl.Peek()
		st.vel.reset(st.c.Now(), ev.Time, lx)

		st.core.HandlePointerEvent(comparecore.PointerEvent{
			Kind:   comparecore.PointerDown,
			Button: 0,
			X:      lx,
			Y:      ly,
			Clicks: ev.Clicks,
		})
		stepIn := st.pointerStepInput(st.effSig.Peek(), st.currentReduced())
		stepIn.HeldPrimary = true
		edit := st.core.ResolvePointer(stepIn)
		st.applyPointerEdit(edit)
		st.reconcile(false)

	case ui.PointerMove:
		if ev.Button != 0 || !st.primaryDown {
			return
		}
		if st.currentDisabled() || st.winHidden.Peek() || st.core.Cut() {
			st.cancelActiveDrag()
			return
		}
		lx, ly := st.projectLocalXY(ev)
		dx := lx - st.lastPtrX
		st.lastPtrX = lx
		w, _ := st.layoutSize()
		rtl := st.rtl.Peek()
		if w != st.lastDragW || rtl != st.lastDragRTL {
			st.lastDragW = w
			st.lastDragRTL = rtl
			st.vel.reset(st.c.Now(), ev.Time, lx)
		} else {
			st.vel.sample(st.c.Now(), ev.Time, lx)
		}

		st.core.HandlePointerEvent(comparecore.PointerEvent{
			Kind:   comparecore.PointerMove,
			Button: 0,
			X:      lx,
			Y:      ly,
		})
		stepIn := st.pointerStepInput(st.effSig.Peek(), st.currentReduced())
		stepIn.DragDX = dx
		stepIn.HeldPrimary = true
		edit := st.core.ResolvePointer(stepIn)
		st.applyPointerEdit(edit)
		st.reconcile(false)

	case ui.PointerRelease:
		// MyGo clears native single-button pointer capture on any button
		// release; abort an active primary drag if another button releases.
		if ev.Button != 0 {
			if st.primaryDown {
				st.cancelActiveDrag()
			}
			return
		}
		if !st.primaryDown {
			return
		}
		if st.currentDisabled() || st.winHidden.Peek() || st.core.Cut() {
			st.cancelActiveDrag()
			return
		}
		st.primaryDown = false
		st.hasPreview = false
		lx, ly := st.projectLocalXY(ev)
		wasMoved := st.core.Dragging()
		now := st.c.Now()
		st.vel.sample(now, ev.Time, lx)
		vx := st.vel.velocity(now, ev.Time)
		st.vel.clear()

		st.core.HandlePointerEvent(comparecore.PointerEvent{
			Kind:   comparecore.PointerUp,
			Button: 0,
			X:      lx,
			Y:      ly,
			Clicks: ev.Clicks,
		})
		stepIn := st.pointerStepInput(st.effSig.Peek(), st.currentReduced())
		stepIn.DragVX = vx
		stepIn.DragEnded = wasMoved
		edit := st.core.ResolvePointer(stepIn)
		st.applyPointerEdit(edit)
		st.reconcile(false)

	case ui.PointerCancel:
		st.cancelActiveDrag()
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

	var delta float64
	var absolute bool
	var target float64

	switch {
	case ev.Mods == 0 && (ev.Key == incKey || ev.Key == ui.KeyUp):
		delta = st.fineStep
	case ev.Mods == 0 && (ev.Key == decKey || ev.Key == ui.KeyDown):
		delta = -st.fineStep
	case ev.Mods == ui.Shift && (ev.Key == incKey || ev.Key == ui.KeyUp):
		delta = st.coarseStep
	case ev.Mods == 0 && ev.Key == ui.KeyPageUp:
		delta = st.coarseStep
	case ev.Mods == ui.Shift && (ev.Key == decKey || ev.Key == ui.KeyDown):
		delta = -st.coarseStep
	case ev.Mods == 0 && ev.Key == ui.KeyPageDown:
		delta = -st.coarseStep
	case ev.Mods == 0 && ev.Key == ui.KeyHome:
		absolute, target = true, 0
	case ev.Mods == 0 && ev.Key == ui.KeyEnd:
		absolute, target = true, 1
	default:
		return false
	}

	reduced := st.currentReduced() || ev.Repeat
	origin := st.effSig.Peek()
	next, changed := st.core.ApplyKeyStep(origin, delta, absolute, target, reduced)
	if !changed {
		return true
	}
	st.effSig.Set(next)
	if st.o.OnChange != nil {
		st.o.OnChange()
	}
	if st.o.OnCommit != nil && st.alive && !comparecore.SameFloat(st.effSig.Peek(), origin) {
		st.o.OnCommit()
	}
	st.reconcile(ev.Repeat)
	return true
}

// Compare renders a horizontal before/after comparison container with two
// aligned full-size viewports clipped along a draggable divider.
//
// Callers retain position (*ui.Signal[float64] in [0, 1], where 0 reveals only
// after and 1 reveals only before). Values outside [0, 1] clamp to the nearest
// edge and NaN renders as 0.5 without mutating position until user interaction.
// A nil position falls back to local component state initialized at 0.5 and
// still fires OnChange and OnCommit on user edits; pass a caller-owned signal
// when callbacks need to read the updated value. Modifying position externally
// supersedes any active drag and glides smoothly to the new target; callers
// swap position signals via ui.DynamicOn.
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
		c:             c,
		root:          root,
		o:             o,
		core:          comparecore.NewState(),
		effSig:        effSig,
		alive:         true,
		posSettledSig: ui.NewSignal(true).OwnedWrite(),
		railHiddenSig: ui.NewSignal(false).OwnedWrite(),
		draggingSig:   ui.NewSignal(false).OwnedWrite(),
		currentSig:    ui.NewSignal(0.5).OwnedWrite(),
		cutSig:        ui.NewSignal(false).OwnedWrite(),
		winHidden:     c.WindowHidden(),
		winActive:     c.WindowActive(),
		inView:        root.InView(ui.InViewOptions{}),
		reduced:       motion.Reduced(),
		rtl:           mount.WatchRTL(c, root),
		disabled:      paintutil.EffectiveDisabled(root),
		disSentinel:   paintutil.DisabledProbe(root),
		tokReader:     paintutil.ObserveTheme(root),
		mode:          mode,
		edge:          edge,
		radius:        radius,
		step:          o.Step,
		disableFlick:  o.DisableFlick,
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
	st.fineStep = initFrame.FineStep
	st.coarseStep = initFrame.CoarseStep
	initMotion := st.core.PlanMotion(initFrame.Current, initFrame.Reduced)
	st.posAnim = ui.NewAnimated(initMotion.Target, compareGlideSpring)
	st.hoverAnim = ui.NewAnimated(0, compareHoverAnim)
	st.pressAnim = ui.NewAnimated(0, comparePressAnim)
	st.lastAnimTgt = initMotion.Target
	st.currentSig.Set(initFrame.Current)
	st.cutSig.Set(initFrame.Cut)
	initVisual := st.core.FinishVisual(comparecore.VisualFinishInput{
		Target:        initMotion.Target,
		LogicalPos:    initFrame.Current,
		HasLogicalPos: true,
		RawShown:      initMotion.Target,
		PosSettled:    true,
		Reduced:       initFrame.Reduced,
		Mode:          st.mode,
		Edge:          st.edge,
		RTL:           st.rtl.Peek(),
		Disabled:      initFrame.Cut || st.currentDisabled(),
	})
	st.railHiddenSig.Set(initVisual.RailHidden)
	st.core.RecordLastValue(initRaw)

	ui.OnCleanup(func() {
		if st.hasPreview && st.core.Uncommitted() {
			rawPos := st.effSig.Peek()
			if comparecore.SameFloat(rawPos, st.lastPreviewPos) {
				orig := st.core.RawDragOrigin()
				if !comparecore.SameFloat(rawPos, orig) {
					st.effSig.Set(orig)
				}
			}
		}
		st.alive = false
		st.primaryDown = false
		st.hasPreview = false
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
	transferFocusToRail := func() {
		if st.alive && st.rail.Valid() && !st.railHiddenSig.Peek() && !st.core.Cut() && !st.currentDisabled() {
			st.rail.Focus(ui.FocusOptions{PreventScroll: true, FocusVisible: true})
		}
	}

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
			Step(st.fineStep * 100).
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
				st.cancelActiveDrag()
			}
		})
		rail.OnPressInside(func() {
			if st.selfPressHandled {
				st.selfPressHandled = false
				return
			}
			if st.primaryDown || st.core.PressActive() {
				st.cancelActiveDrag()
			}
		})
		rail.OnKey(func(ev ui.KeyEvent) bool { return st.handleKey(ev) })
		rail.OnHover(func(in bool) {
			st.hovered = in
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
				// Departure blurs the rail before cleanup. Restore immediately,
				// then notify only if this binding survived and still owns the value.
				st.rollbackDrag(func() {
					if st.o.OnChange == nil {
						return
					}
					restored := st.effSig.Peek()
					st.c.Post(func() {
						if st.alive && comparecore.SameFloat(st.effSig.Peek(), restored) {
							st.o.OnChange()
						}
					})
				})
			}
		})

		rail.Draw(func(p *ui.Painter, r ui.Rect) {
			if st.winHidden.Peek() || !paintutil.VisibleOverlap(r, p.Visible()) {
				return
			}
			tok := paintutil.PaintTokens(st.tokReader.Peek(), p.Theme())
			paintDis := p.Disabled()
			cutOrDis := st.core.Cut() || st.lastDisabled || paintDis
			pal := themerecipe.CompareDivider(tok, cutOrDis)
			hoverLevel := st.hoverAnim.Peek()
			pressLevel := st.pressAnim.Peek()
			focused := !cutOrDis && !st.railHiddenSig.Peek() && st.winActive.Peek() && st.focusVis
			if cutOrDis {
				hoverLevel, pressLevel, focused = 0, 0, false
			}
			paintCompareDivider(p, r, pal, dividerPaintParams{
				shown:       st.posAnim.Peek(),
				railHidden:  st.railHiddenSig.Peek(),
				handleOnly:  st.mode == comparecore.HandleOnly,
				radius:      st.radius,
				rtl:         st.rtl.Peek(),
				edge:        st.edge,
				hoverLevel:  hoverLevel,
				pressLevel:  pressLevel,
				focused:     focused,
				chevronPath: &st.chevronPath,
			})
		})

		renderDualViewport(dualViewportConfig{
			readShown:       readShown,
			rtl:             st.rtl,
			staticIgnore:    o.Interaction == SurfaceDrag,
			onFocusTransfer: transferFocusToRail,
		}, before, after)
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
		fv := st.rail.Valid() && st.rail.FocusVisible()
		st.focusVis = fv
		h := fnvOffset64
		h = mixHash64(h, uint64(math.Float32bits(st.posAnim.Get())))
		h = mixHash64(h, uint64(math.Float32bits(st.hoverAnim.Get())))
		h = mixHash64(h, uint64(math.Float32bits(st.pressAnim.Get())))
		h = mixHash64(h, paintutil.TokenStamp(st.tokReader.Get()))
		h = mixBool64(h, fv)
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
