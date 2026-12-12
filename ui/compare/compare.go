package compare

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/comparecore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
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
	localPos         *ui.Signal[float64]
	boundSig         *ui.Signal[float64]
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

	winHidden ui.Reader[bool]
	winActive ui.Reader[bool]
	inView    ui.Reader[bool]
	reduced   ui.Reader[bool]
	rtl       ui.Reader[bool]
	probe     *disabledProbe
	tokReader ui.Reader[*theme.Tokens]

	readPosSig   func() *ui.Signal[float64]
	readMode     func() comparecore.Interaction
	readEdge     func() comparecore.EdgeBehavior
	readRadius   func() float32
	readStep     func() float64
	readNoFlick  func() bool
	readOwnDis   func() bool
	ownDisDyn    bool
	staticOwnDis bool
}

func (st *compareController) activePosSig(bound *ui.Signal[float64]) *ui.Signal[float64] {
	if bound != nil {
		return bound
	}
	return st.localPos
}

func (st *compareController) currentDisabled() bool {
	return ui.Untrack(st.readOwnDis) || st.probe.Peek()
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
		Mode:       ui.Untrack(st.readMode),
		Edge:       ui.Untrack(st.readEdge),
		RTL:        st.rtl.Peek(),
		Disabled:   cut || st.currentDisabled(),
	})
}

func (st *compareController) syncVisual(target float32, reduced, cut bool, mode comparecore.Interaction, edge comparecore.EdgeBehavior, rtl, disabled bool) {
	settled := st.posSettledSig.Peek()
	rawShown := st.posAnim.Peek()
	visual := st.core.FinishVisual(comparecore.VisualFinishInput{
		Target:     target,
		RawShown:   rawShown,
		PosSettled: settled,
		Reduced:    reduced,
		Mode:       mode,
		Edge:       edge,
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
	bound := ui.Untrack(st.readPosSig)
	effSig := st.activePosSig(bound)
	rawPos := effSig.Peek()
	boundChanged := st.boundSig != bound
	if boundChanged {
		oldSig := st.activePosSig(st.boundSig)
		// If an active drag wrote an uncommitted preview to the retiring
		// binding and the host has not overwritten it, roll back oldSig inline
		// before switching bindings (without recursing into reconcile).
		if st.primaryDown || st.core.PressActive() {
			st.cancelRetiringDrag(oldSig)
		}
		st.boundSig = bound
	}

	disabledNow := st.currentDisabled()
	st.lastDisabled = disabledNow
	winHidden := st.winHidden.Peek()
	winActive := st.winActive.Peek()
	inView := st.inView.Peek()
	reduced := st.currentReduced()
	step := ui.Untrack(st.readStep)
	mode := ui.Untrack(st.readMode)
	edge := ui.Untrack(st.readEdge)
	rtl := st.rtl.Peek()

	frame := st.core.BeginFrame(comparecore.FrameInput{
		RawPos:           rawPos,
		BoundChanged:     boundChanged,
		WindowHidden:     winHidden,
		InView:           inView,
		Disabled:         disabledNow,
		Reduced:          reduced,
		ShortcutRepeated: shortcutRepeated,
		Step:             step,
	})
	if frame.RotateControl {
		st.primaryDown = false
		st.hasPreview = false
		st.vel.clear()
	}
	if frame.RestorePos {
		effSig.Set(frame.RestoredPos)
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
	st.syncVisual(motionPlan.Target, frame.Reduced, frame.Cut, mode, edge, rtl, disabledNow)
	st.syncInteractiveAnimations(frame.Cut, st.railHiddenSig.Peek(), winActive, frame.Reduced, frame.Rebound)
	st.core.RecordLastValue(rawPos)
}

func (st *compareController) applyPointerEdit(edit comparecore.Edit, bound *ui.Signal[float64], effSig *ui.Signal[float64]) {
	if !edit.Pending {
		return
	}
	if st.boundSig != bound || st.core.Cut() || st.currentDisabled() || st.winHidden.Peek() {
		return
	}
	st.core.ApplyEdit(edit)
	if edit.WriteValue {
		effSig.Set(edit.NextPos)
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

func (st *compareController) cancelRetiringDrag(oldSig *ui.Signal[float64]) {
	st.primaryDown = false
	st.selfPressHandled = false
	st.vel.clear()
	oldRaw := oldSig.Peek()
	hadPreview := st.hasPreview
	lastPreview := st.lastPreviewPos
	st.hasPreview = false
	hostOverwrote := !hadPreview || !sameFloat64(oldRaw, lastPreview)

	st.core.HandlePointerEvent(comparecore.PointerEvent{
		Kind:     comparecore.PointerUp,
		Button:   0,
		Canceled: true,
	})
	edit := st.core.ResolvePointer(comparecore.PointerStepInput{
		RawPos:         oldRaw,
		Current:        clampPosition(oldRaw),
		Width:          st.layoutWidth(),
		RTL:            st.rtl.Peek(),
		Reduced:        true,
		Interaction:    ui.Untrack(st.readMode),
		DisableFlick:   true,
		SpringDuration: theme.DurationSpring,
		PressCanceled:  true,
	})
	if edit.Pending && !hostOverwrote {
		st.core.ApplyEdit(edit)
		if edit.WriteValue {
			oldSig.Set(edit.NextPos)
		}
	}
}

func (st *compareController) cancelActiveDrag(fireChange bool) {
	if !st.alive || (!st.primaryDown && !st.core.PressActive()) {
		return
	}
	st.primaryDown = false
	st.selfPressHandled = false
	st.vel.clear()
	bound := st.boundSig
	effSig := st.activePosSig(bound)
	rawPos := effSig.Peek()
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
		Interaction:    ui.Untrack(st.readMode),
		DisableFlick:   ui.Untrack(st.readNoFlick),
		SpringDuration: theme.DurationSpring,
		PressCanceled:  true,
	})
	if edit.Pending && !hostOverwrote {
		st.core.ApplyEdit(edit)
		if edit.WriteValue {
			effSig.Set(edit.NextPos)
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
	bound := ui.Untrack(st.readPosSig)
	effSig := st.activePosSig(bound)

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
		if st.boundSig != bound {
			st.reconcile(false)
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
		rawPos := effSig.Peek()
		edit := st.core.ResolvePointer(comparecore.PointerStepInput{
			RawPos:         rawPos,
			Current:        clampPosition(rawPos),
			Width:          st.layoutWidth(),
			RTL:            st.rtl.Peek(),
			Reduced:        st.currentReduced(),
			Interaction:    ui.Untrack(st.readMode),
			DisableFlick:   ui.Untrack(st.readNoFlick),
			SpringDuration: theme.DurationSpring,
			HeldPrimary:    true,
		})
		st.applyPointerEdit(edit, bound, effSig)
		st.reconcile(false)

	case ui.PointerMove:
		if ev.Button != 0 || !st.primaryDown {
			return
		}
		if st.currentDisabled() || st.winHidden.Peek() || st.core.Cut() || st.boundSig != bound {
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
		rawPos := effSig.Peek()
		edit := st.core.ResolvePointer(comparecore.PointerStepInput{
			RawPos:         rawPos,
			Current:        clampPosition(rawPos),
			Width:          st.layoutWidth(),
			RTL:            st.rtl.Peek(),
			Reduced:        st.currentReduced(),
			Interaction:    ui.Untrack(st.readMode),
			DisableFlick:   ui.Untrack(st.readNoFlick),
			SpringDuration: theme.DurationSpring,
			DragDX:         dx,
			HeldPrimary:    true,
		})
		st.applyPointerEdit(edit, bound, effSig)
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
		if st.currentDisabled() || st.winHidden.Peek() || st.core.Cut() || st.boundSig != bound {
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
		rawPos := effSig.Peek()
		edit := st.core.ResolvePointer(comparecore.PointerStepInput{
			RawPos:         rawPos,
			Current:        clampPosition(rawPos),
			Width:          st.layoutWidth(),
			RTL:            st.rtl.Peek(),
			Reduced:        st.currentReduced(),
			Interaction:    ui.Untrack(st.readMode),
			DisableFlick:   ui.Untrack(st.readNoFlick),
			SpringDuration: theme.DurationSpring,
			HeldPrimary:    false,
			DragVX:         vx,
			DragEnded:      wasMoved,
		})
		st.applyPointerEdit(edit, bound, effSig)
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

	bound := ui.Untrack(st.readPosSig)
	if st.boundSig != bound {
		st.reconcile(false)
	}
	effSig := st.activePosSig(bound)
	reduced := st.currentReduced() || ev.Repeat
	next, changed := st.core.ApplyKeyStep(effSig.Peek(), delta, absolute, target, reduced)
	if !changed {
		return true
	}
	effSig.Set(next)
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
// swapping the signal via Options.PositionFunc jumps immediately without
// gliding.
//
// Both before and after may be nil. Non-nil callbacks mount once inside
// absolutely positioned full-size layers so their subtrees retain scroll and
// local state. Because both layers are absolutely positioned, callers must size
// the returned root element explicitly with s.Height, s.Size, s.Fill, or s.Grow.
func Compare(position *ui.Signal[float64], o Options, before, after func()) ui.Element {
	c := ui.Current()
	readPosSig := func() *ui.Signal[float64] {
		if o.PositionFunc != nil {
			return o.PositionFunc()
		}
		return position
	}
	readMode := func() comparecore.Interaction {
		if o.InteractionFunc != nil {
			return toCoreInteraction(o.InteractionFunc())
		}
		return toCoreInteraction(o.Interaction)
	}
	readEdge := func() comparecore.EdgeBehavior {
		if o.EdgeFunc != nil {
			return toCoreEdge(o.EdgeFunc())
		}
		return toCoreEdge(o.Edge)
	}
	readRadius := func() float32 {
		if o.RadiusFunc != nil {
			return comparecore.SanitizeRadius(o.RadiusFunc())
		}
		return comparecore.SanitizeRadius(o.Radius)
	}
	readStep := func() float64 {
		if o.StepFunc != nil {
			return o.StepFunc()
		}
		return o.Step
	}
	readNoFlick := func() bool {
		if o.DisableFlickFunc != nil {
			return o.DisableFlickFunc()
		}
		return o.DisableFlick
	}
	ownDisDyn := o.DisabledFunc != nil
	readOwnDis := func() bool {
		if o.DisabledFunc != nil {
			return o.DisabledFunc()
		}
		return o.Disabled
	}

	root := ui.Box().Style(compareRootBase)
	if o.RadiusFunc != nil {
		root.Style(s.Radius(readRadius))
	} else if r := comparecore.SanitizeRadius(o.Radius); r > 0 {
		root.Style(s.Radius(r))
	}

	st := &compareController{
		c:              c,
		root:           root,
		o:              o,
		core:           comparecore.NewState(),
		localPos:       ui.NewSignal(0.5).OwnedWrite(),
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
		reduced:        mount.LiveReduced(o.ReduceMotion, o.ReduceMotionFunc),
		rtl:            mount.WatchRTL(c, root),
		readPosSig:     readPosSig,
		readMode:       readMode,
		readEdge:       readEdge,
		readRadius:     readRadius,
		readStep:       readStep,
		readNoFlick:    readNoFlick,
		readOwnDis:     readOwnDis,
		ownDisDyn:      ownDisDyn,
		staticOwnDis:   !ownDisDyn && o.Disabled,
	}

	st.probe = attachDisabledProbe(root, nil)
	st.tokReader = st.probe.Tokens()

	// Seed initial state synchronously at mount so Frame 1 settles with zero
	// pending frames.
	initBound := ui.Untrack(readPosSig)
	st.boundSig = initBound
	initEff := st.activePosSig(initBound)
	initRaw := initEff.Peek()
	initFrame := st.core.BeginFrame(comparecore.FrameInput{
		RawPos:       initRaw,
		BoundChanged: true,
		WindowHidden: st.winHidden.Peek(),
		InView:       true,
		Disabled:     st.currentDisabled(),
		Reduced:      st.currentReduced(),
		Step:         ui.Untrack(readStep),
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
		Mode:       ui.Untrack(readMode),
		Edge:       ui.Untrack(readEdge),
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

	readBeforeLabel := func() string {
		if o.BeforeLabelFunc != nil {
			return o.BeforeLabelFunc()
		}
		return o.BeforeLabel
	}
	readAfterLabel := func() string {
		if o.AfterLabelFunc != nil {
			return o.AfterLabelFunc()
		}
		return o.AfterLabel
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

		if ownDisDyn {
			rail.Disabled(readOwnDis)
		} else if st.staticOwnDis {
			rail.Disabled(true)
		}

		if o.LabelFunc != nil {
			rail.Label(func() string {
				if l := o.LabelFunc(); l != "" {
					return l
				}
				return i18n.TextFor(i18n.ResolveLocaleIn(c), "compareLabel", nil)
			})
		} else if o.Label != "" {
			rail.Label(o.Label)
		} else {
			rail.Label(func() string {
				return i18n.TextFor(i18n.ResolveLocaleIn(c), "compareLabel", nil)
			})
		}

		st.rail = rail

		rail.OnPointer(st.handlePointer)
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
		rail.OnKey(st.handleKey)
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
				radius:       ui.Untrack(st.readRadius),
				rtl:          st.rtl.Peek(),
				edge:         ui.Untrack(st.readEdge),
				hoverLevel:   hoverLevel,
				pressLevel:   pressLevel,
				focused:      focused,
				highContrast: tok.HighContrast,
				chevronPath:  &st.chevronPath,
			})
		})

		var readIgnore func() bool
		if o.InteractionFunc != nil {
			readIgnore = func() bool { return readMode() == comparecore.SurfaceDrag }
		}
		renderDualViewport(readShown, st.rtl, readIgnore, o.InteractionFunc == nil && o.Interaction == SurfaceDrag, before, after)
		renderCornerLabels(
			rootSize,
			readShown,
			readRadius,
			st.rtl,
			readBeforeLabel, o.BeforeLabelFunc != nil,
			readAfterLabel, o.AfterLabelFunc != nil,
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
	type railPaintSnap struct {
		shown  float32
		hover  float32
		press  float32
		tok    *theme.Tokens
		focus  bool
		active bool
		rtl    bool
		radius float32
		edge   comparecore.EdgeBehavior
	}
	paintInit := false
	readers.WatchSnapshot(func() railPaintSnap {
		return railPaintSnap{
			shown:  st.posAnim.Get(),
			hover:  st.hoverAnim.Get(),
			press:  st.pressAnim.Get(),
			tok:    st.tokReader.Get(),
			focus:  st.focusVisSig.Get(),
			active: st.winActive.Get(),
			rtl:    st.rtl.Get(),
			radius: readRadius(),
			edge:   readEdge(),
		}
	}, func(_, _ railPaintSnap) {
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
	type stateSnap struct {
		bound      *ui.Signal[float64]
		rawBits    uint64
		winHidden  bool
		winActive  bool
		inView     bool
		ownDis     bool
		probeDis   bool
		reduced    bool
		mode       comparecore.Interaction
		edge       comparecore.EdgeBehavior
		rtl        bool
		stepBits   uint64
		posSettled bool
	}
	watchInit := false
	readers.WatchSnapshot(func() stateSnap {
		b := readPosSig()
		eff := st.activePosSig(b)
		return stateSnap{
			bound:      b,
			rawBits:    math.Float64bits(eff.Get()),
			winHidden:  st.winHidden.Get(),
			winActive:  st.winActive.Get(),
			inView:     st.inView.Get(),
			ownDis:     readOwnDis(),
			probeDis:   st.probe.Get(),
			reduced:    st.reduced.Get(),
			mode:       readMode(),
			edge:       readEdge(),
			rtl:        st.rtl.Get(),
			stepBits:   math.Float64bits(readStep()),
			posSettled: st.posSettledSig.Get(),
		}
	}, func(_, _ stateSnap) {
		if !watchInit {
			watchInit = true
			return
		}
		st.reconcile(false)
	})

	return root
}
