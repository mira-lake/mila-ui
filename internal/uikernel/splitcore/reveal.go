package splitcore

import "github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"

// RevealPrepareInput captures the per-frame layout inputs needed to decide
// whether A/C panel reveals should snap immediately or animate.
type RevealPrepareInput struct {
	Width              float32
	Pane               WorkbenchPane
	NavBindingChanged  bool
	ToolBindingChanged bool
	NavFitted          float32
	ToolFitted         float32
	ShowA, ShowC       bool
	ReduceMotion       bool
	ForceSnap          bool
	Target             WorkbenchAlloc
}

// RevealPlan carries the snap decision and pre-step snapshot from
// RevealState.Prepare into RevealState.Finish.
type RevealPlan struct {
	GlobalSnap bool

	width      float32
	pane       WorkbenchPane
	navFitted  float32
	toolFitted float32
	showA      bool
	showC      bool
	toggledA   bool
	toggledC   bool
	prevShown  WorkbenchAlloc
	prevNavP   float32
	prevToolP  float32
	target     WorkbenchAlloc
}

// RevealFinishInput supplies the sampled reveal progress values produced by the
// host's panel reveal motion timers.
type RevealFinishInput struct {
	NavActive    bool
	NavProgress  float32
	ToolActive   bool
	ToolProgress float32
}

// RevealStep holds the interpolated A/B/C allocation, visual divider hiding
// flags, and latched body widths for the current frame.
type RevealStep struct {
	Cur            WorkbenchAlloc
	HideNavVisual  bool
	HideToolVisual bool
	ABodyW         float32
	CBodyW         float32
}

// RevealState tracks previous workbench allocations and independent A/C
// interpolation endpoints across smooth panel reveal transitions.
type RevealState struct {
	initialized bool

	lastWidth      float32
	lastPane       WorkbenchPane
	lastNavFitted  float32
	lastToolFitted float32
	lastShowA      bool
	lastShowC      bool
	lastNavP       float32
	lastToolP      float32

	fromAlloc             WorkbenchAlloc
	toAlloc               WorkbenchAlloc
	shown                 WorkbenchAlloc
	lerpFromA             float32
	lerpToA               float32
	lerpFromC             float32
	lerpToC               float32
	dualAnim              bool
	navActive, toolActive bool
	aBodyW                float32
	cBodyW                float32
}

func lerpWorkbenchAlloc(from, to WorkbenchAlloc, t float32) WorkbenchAlloc {
	aw := lerpFloat32(from.AW, to.AW, t)
	aGap := lerpFloat32(from.AGap, to.AGap, t)
	cGap := lerpFloat32(from.CGap, to.CGap, t)
	cw := lerpFloat32(from.CW, to.CW, t)
	bw := lerpFloat32(from.BW, to.BW, t)
	return WorkbenchAlloc{
		AW:        max(0, aw),
		AGap:      max(0, aGap),
		BW:        max(0, bw),
		CGap:      max(0, cGap),
		CW:        max(0, cw),
		Draggable: to.Draggable,
		ShowA:     to.ShowA,
		ShowC:     to.ShowC,
	}
}

func sanitizeAlloc(a WorkbenchAlloc) WorkbenchAlloc {
	a.AW = kernelbase.NonNegFinite32(a.AW)
	a.AGap = kernelbase.NonNegFinite32(a.AGap)
	a.BW = kernelbase.NonNegFinite32(a.BW)
	a.CGap = kernelbase.NonNegFinite32(a.CGap)
	a.CW = kernelbase.NonNegFinite32(a.CW)
	return a
}

// Prepare computes whether the current frame must snap immediately (first
// frame, container resize, single-pane switch, live divider edit, binding swap,
// keyboard rail focus, or ReduceMotion) and captures pre-step transition state.
func (st *RevealState) Prepare(in RevealPrepareInput) RevealPlan {
	width := kernelbase.ClampNonNeg32(in.Width)
	navFitted := kernelbase.NonNegFinite32(in.NavFitted)
	toolFitted := kernelbase.NonNegFinite32(in.ToolFitted)
	target := sanitizeAlloc(in.Target)

	globalSnap := !st.initialized ||
		width != st.lastWidth ||
		in.Pane != st.lastPane ||
		in.ReduceMotion ||
		in.ForceSnap
	navEdited := in.NavBindingChanged || (st.initialized && navFitted != st.lastNavFitted)
	toolEdited := in.ToolBindingChanged || (st.initialized && toolFitted != st.lastToolFitted)
	// A constraint change can alter compression without changing either
	// independently fitted width. A toggle, in contrast, retargets the reveal.
	if navEdited || toolEdited || (in.ShowA == st.lastShowA && in.ShowC == st.lastShowC && target != st.toAlloc) {
		globalSnap = true
	}

	return RevealPlan{
		GlobalSnap: globalSnap,
		width:      width,
		pane:       in.Pane,
		navFitted:  navFitted,
		toolFitted: toolFitted,
		showA:      in.ShowA,
		showC:      in.ShowC,
		toggledA:   st.initialized && in.ShowA != st.lastShowA,
		toggledC:   st.initialized && in.ShowC != st.lastShowC,
		prevShown:  st.shown,
		prevNavP:   st.lastNavP,
		prevToolP:  st.lastToolP,
		target:     target,
	}
}

func revealProgress(active, open bool, progress float32) float32 {
	if active && kernelbase.IsFinite32(progress) {
		return clampFloat32(progress, 0, 1)
	}
	if open {
		return 1
	}
	return 0
}

// Finish completes the reveal frame using sampled A/C progress values, updating
// interpolation state and returning the active layout allocation and body widths.
func (st *RevealState) Finish(plan RevealPlan, in RevealFinishInput) RevealStep {
	// A controller may still report active samples after a snap. Only a
	// new toggle can start interpolation again on that side.
	st.navActive = !plan.GlobalSnap && in.NavActive && (plan.toggledA || st.navActive)
	st.toolActive = !plan.GlobalSnap && in.ToolActive && (plan.toggledC || st.toolActive)
	navP := revealProgress(st.navActive, plan.showA, in.NavProgress)
	toolP := revealProgress(st.toolActive, plan.showC, in.ToolProgress)

	cur := plan.target
	anyAnim := st.navActive || st.toolActive
	if !anyAnim {
		st.fromAlloc = plan.target
		st.toAlloc = plan.target
		st.shown = plan.target
		st.dualAnim = false
		st.aBodyW = plan.target.AW
		st.cBodyW = plan.target.CW
	} else {
		if plan.toggledA || plan.toggledC {
			// A second toggle can compress a still-revealing pane. Keep
			// enough content to cover both endpoints until motion settles.
			st.aBodyW = max(st.aBodyW, plan.target.AW)
			st.cBodyW = max(st.cBodyW, plan.target.CW)
			st.fromAlloc = plan.prevShown
			st.toAlloc = plan.target
			st.lerpFromA = plan.prevNavP
			if plan.showA {
				st.lerpToA = 1
			} else {
				st.lerpToA = 0
			}
			st.lerpFromC = plan.prevToolP
			if plan.showC {
				st.lerpToC = 1
			} else {
				st.lerpToC = 0
			}
			st.dualAnim = (plan.toggledA && plan.toggledC) || (plan.toggledA && st.toolActive) || (plan.toggledC && st.navActive)
		}

		if st.dualAnim {
			// Keep A and C on independent progress fractions until both sides
			// settle so a shorter close (150ms) stays at zero while the other
			// side finishes a longer open (220ms).
			uA := revealFraction(navP, st.lerpFromA, st.lerpToA)
			uC := revealFraction(toolP, st.lerpFromC, st.lerpToC)
			aw := max(0, lerpFloat32(st.fromAlloc.AW, st.toAlloc.AW, uA))
			aGap := max(0, lerpFloat32(st.fromAlloc.AGap, st.toAlloc.AGap, uA))
			cw := max(0, lerpFloat32(st.fromAlloc.CW, st.toAlloc.CW, uC))
			cGap := max(0, lerpFloat32(st.fromAlloc.CGap, st.toAlloc.CGap, uC))
			sum64 := float64(aw) + float64(aGap) + float64(cw) + float64(cGap)
			if sum64 > float64(plan.width) && sum64 > 0 {
				scale := float64(plan.width) / sum64
				aw = float32(float64(aw) * scale)
				aGap = float32(float64(aGap) * scale)
				cw = float32(float64(cw) * scale)
				cGap = float32(float64(cGap) * scale)
			}
			bw64 := float64(plan.width) - float64(aw) - float64(aGap) - float64(cw) - float64(cGap)
			cur = WorkbenchAlloc{
				AW:        aw,
				AGap:      aGap,
				BW:        float32(max(0, bw64)),
				CGap:      cGap,
				CW:        cw,
				Draggable: st.toAlloc.Draggable,
				ShowA:     st.toAlloc.ShowA,
				ShowC:     st.toAlloc.ShowC,
			}
		} else if st.navActive {
			u := revealFraction(navP, st.lerpFromA, st.lerpToA)
			cur = lerpWorkbenchAlloc(st.fromAlloc, st.toAlloc, u)
		} else {
			u := revealFraction(toolP, st.lerpFromC, st.lerpToC)
			cur = lerpWorkbenchAlloc(st.fromAlloc, st.toAlloc, u)
		}
		st.shown = cur
	}

	st.initialized = true
	st.lastWidth = plan.width
	st.lastPane = plan.pane
	st.lastNavFitted = plan.navFitted
	st.lastToolFitted = plan.toolFitted
	st.lastShowA = plan.showA
	st.lastShowC = plan.showC
	st.lastNavP = navP
	st.lastToolP = toolP

	hideNavVisual := st.navActive || (anyAnim && (cur.AGap != plan.target.AGap || cur.AW != plan.target.AW))
	hideToolVisual := st.toolActive || (anyAnim && (cur.CGap != plan.target.CGap || cur.CW != plan.target.CW))

	return RevealStep{
		Cur:            cur,
		HideNavVisual:  hideNavVisual,
		HideToolVisual: hideToolVisual,
		ABodyW:         st.aBodyW,
		CBodyW:         st.cBodyW,
	}
}

// SidePaneMode selects how a workbench A or C side-pane slot and its reveal
// layer are mounted on the current frame.
type SidePaneMode uint8

const (
	// SidePaneSingle fills the container in explicit single-pane presentation.
	SidePaneSingle SidePaneMode = iota
	// SidePaneLayerFlush mounts a zero-width unclipped slot with a 1x1 hidden
	// layer so the host drops its offscreen effect layer without occupying flow.
	SidePaneLayerFlush
	// SidePaneHidden keeps the keyed subtree mounted while hidden.
	SidePaneHidden
	// SidePaneRevealing slides a fixed-width body inside the animated slot width.
	SidePaneRevealing
	// SidePaneSettled renders a steady-state multi-pane side column.
	SidePaneSettled
)

// SidePaneInput supplies the visibility, reveal, and collapse-arming state for
// a workbench side pane.
type SidePaneInput struct {
	SinglePane      bool
	All             bool
	FrameVisible    bool
	FrameActive     bool
	NeedsLayerFlush bool
	SlotWidth       float32
	BodyWidth       float32
	IsLeft          bool
	CollapseArmed   bool
}

// SidePanePlan describes the resolved presentation mode, layer anchor edge,
// and overlay flags for a workbench side pane.
type SidePanePlan struct {
	Mode          SidePaneMode
	SlotWidth     float32
	BodyWidth     float32
	AnchorEnd     bool
	HideContent   bool
	ShowArmedTint bool
}

// PlanSidePane resolves the slot/layer presentation matrix for a workbench A or
// C side pane, including offscreen layer flush cleanup and reveal anchoring.
func PlanSidePane(in SidePaneInput) SidePanePlan {
	slotW := kernelbase.NonNegFinite32(in.SlotWidth)
	bodyW := kernelbase.NonNegFinite32(in.BodyWidth)
	flushing := !in.SinglePane && in.NeedsLayerFlush
	visible := in.SinglePane || (in.All && in.FrameVisible)

	switch {
	case in.SinglePane:
		return SidePanePlan{
			Mode:          SidePaneSingle,
			SlotWidth:     slotW,
			BodyWidth:     bodyW,
			ShowArmedTint: in.CollapseArmed,
		}
	case !visible && flushing:
		// Zero-width unclipped slot allows the 1x1 transparent layer to run
		// group-layer cleanup on this paint pass without allocating flow space.
		return SidePanePlan{
			Mode:        SidePaneLayerFlush,
			AnchorEnd:   !in.IsLeft,
			HideContent: true,
		}
	case !visible:
		return SidePanePlan{
			Mode: SidePaneHidden,
		}
	case in.FrameActive && bodyW > 0:
		return SidePanePlan{
			Mode:          SidePaneRevealing,
			SlotWidth:     slotW,
			BodyWidth:     bodyW,
			AnchorEnd:     in.IsLeft,
			ShowArmedTint: in.CollapseArmed,
		}
	default:
		return SidePanePlan{
			Mode:          SidePaneSettled,
			SlotWidth:     slotW,
			BodyWidth:     bodyW,
			ShowArmedTint: in.CollapseArmed,
		}
	}
}
