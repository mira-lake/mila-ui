package motion

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
)

const (
	panelRevealDefaultOpenDuration  = 220 * time.Millisecond
	panelRevealDefaultCloseDuration = 150 * time.Millisecond
	panelRevealMinReversalDuration  = 40 * time.Millisecond
	panelRevealDefaultBlurSigma     = float32(3.5)
	panelRevealMaxBlurSigma         = float32(24)
	panelRevealCloseBlurFactor      = float32(0.55)
	panelRevealOpenBlurClear        = float32(0.72)
	panelRevealCloseBlurStart       = float32(0.85)
	panelRevealOpenAlphaFull        = float32(0.65)
	panelRevealCloseAlphaFade       = float32(0.75)
	panelRevealDefaultOverlayZ      = 2
)

var panelRevealEase = ui.CubicBezier(.22, 1, .36, 1)

// PanelRevealMode selects whether a revealed panel claims layout room beside
// its siblings or floats persistently over them from a container edge.
type PanelRevealMode uint8

const (
	// PanelRevealPush animates the panel's layout extent along its reveal axis
	// so adjacent workspace siblings yield and reclaim space smoothly while the
	// inner panel keeps its full target size inside a clipped slot.
	PanelRevealPush PanelRevealMode = iota
	// PanelRevealOverlay slides the panel from its anchored edge over the host
	// container without altering sibling layout, dimming the backdrop, or
	// blocking pointer and scroll input outside the panel bounds.
	PanelRevealOverlay
)

// PanelRevealEdge selects the physical container edge a panel reveals from.
type PanelRevealEdge uint8

const (
	// PanelEdgeRight reveals a panel anchored to the right edge, sliding inward
	// to the left. It is the zero-value default for right-side inspectors and
	// auxiliary panels.
	PanelEdgeRight PanelRevealEdge = iota
	// PanelEdgeLeft reveals a panel anchored to the left edge, sliding inward
	// to the right.
	PanelEdgeLeft
	// PanelEdgeTop reveals a panel anchored to the top edge, sliding downward.
	PanelEdgeTop
	// PanelEdgeBottom reveals a panel anchored to the bottom edge, sliding upward.
	PanelEdgeBottom
)

func normalizePanelEdge(edge PanelRevealEdge) PanelRevealEdge {
	if edge > PanelEdgeBottom {
		return PanelEdgeRight
	}
	return edge
}

func normalizePanelMode(mode PanelRevealMode) PanelRevealMode {
	if mode > PanelRevealOverlay {
		return PanelRevealPush
	}
	return mode
}

func panelOpenDuration(d time.Duration) time.Duration {
	if d > 0 {
		return d
	}
	return panelRevealDefaultOpenDuration
}

func panelCloseDuration(d time.Duration) time.Duration {
	if d > 0 {
		return d
	}
	return panelRevealDefaultCloseDuration
}

func panelBlurSigma(blur float32, disabled bool) float32 {
	if disabled {
		return 0
	}
	if finitePositive(blur) {
		return min(blur, panelRevealMaxBlurSigma)
	}
	return panelRevealDefaultBlurSigma
}

func panelScaledDuration(base time.Duration, distance float32) time.Duration {
	d := clamp01(distance)
	if d >= 0.999 {
		return base
	}
	scaled := time.Duration(float64(base) * math.Sqrt(float64(d)))
	if scaled < panelRevealMinReversalDuration {
		if base < panelRevealMinReversalDuration {
			return base
		}
		return panelRevealMinReversalDuration
	}
	return scaled
}

func panelRevealEnvelope(progress float32, opening bool, maxBlur float32) (opacity, blur float32) {
	p := clamp01(progress)
	if opening {
		opacity = clamp01(p / panelRevealOpenAlphaFull)
		if maxBlur > 0 && p < panelRevealOpenBlurClear {
			u := 1 - clamp01(p/panelRevealOpenBlurClear)
			blur = maxBlur * u * u
		}
		return opacity, blur
	}
	opacity = clamp01(p / panelRevealCloseAlphaFade)
	if maxBlur > 0 && p < panelRevealCloseBlurStart {
		u := 1 - clamp01(p/panelRevealCloseBlurStart)
		blur = maxBlur * panelRevealCloseBlurFactor * u * u
	}
	return opacity, blur
}

// PanelRevealOptions configures PanelReveal. Its zero value is safe: right-edge
// push reveal, 220 ms ease-out open, 150 ms brisk ease-out close, subtle 3.5 DIP
// initial Gaussian blur that clears ahead of open settlement, retained panel
// subtree state while closed, and immediate settling under ReduceMotion,
// disabled ancestors, or hidden/inactive windows.
//
// Set Size in DIPs whenever the panel body uses Fill/FillWidth/FillHeight or
// must animate on its first cold open from a closed initial state. Leave Size
// zero only when body defines its own intrinsic extent along the reveal axis.
// In PanelRevealPush mode, keep the direct flex parent's Gap at 0 so hiding the
// slot does not introduce a sudden flex gap jump on open.
type PanelRevealOptions struct {
	// Mode selects push layout (default) or persistent edge overlay.
	Mode PanelRevealMode
	// Edge selects the physical container edge (default PanelEdgeRight).
	Edge PanelRevealEdge
	// Size sets the panel's target width (for left/right edges) or height (for
	// top/bottom edges) in DIPs. Non-positive or non-finite values fall back to
	// measuring the panel body's layout bounds.
	Size float32
	// OpenDuration overrides the opening duration (non-positive values default to
	// 220ms).
	OpenDuration time.Duration
	// CloseDuration overrides the closing duration (non-positive values default
	// to 150ms).
	CloseDuration time.Duration
	// Blur overrides the peak Gaussian blur sigma in DIPs during reveal.
	// Non-positive or non-finite values default to 3.5; positive values are
	// clamped to 24. Ignored when DisableBlur is true.
	Blur float32
	// DisableBlur suppresses Gaussian blur (forcing sigma 0) while keeping slide
	// and fade motion.
	DisableBlur bool
	// UnmountOnClose skips building body once the panel has settled closed
	// instead of retaining the hidden subtree. Leave false (default) to preserve
	// scroll positions, drafts and native undo history across toggles.
	UnmountOnClose bool
	// ZIndex sets the stacking index of the overlay host in PanelRevealOverlay
	// mode (zero defaults to 2; ignored in PanelRevealPush mode).
	ZIndex int
	// ReduceMotion suppresses animated reveal for this instance, converging with
	// the system ReduceMotion preference.
	ReduceMotion bool
}

// PanelRevealStepOptions configures one owner-scoped PanelRevealState.Step call.
type PanelRevealStepOptions struct {
	// Edge selects the physical container edge (default PanelEdgeRight).
	Edge PanelRevealEdge
	// OpenDuration overrides the opening duration (non-positive values default to
	// 220ms).
	OpenDuration time.Duration
	// CloseDuration overrides the closing duration (non-positive values default
	// to 150ms).
	CloseDuration time.Duration
	// Blur overrides the peak Gaussian blur sigma in DIPs (non-positive or
	// non-finite values default to 3.5; positive values clamp to 24). Ignored
	// when DisableBlur is true.
	Blur float32
	// DisableBlur suppresses Gaussian blur (forcing sigma 0) while keeping slide
	// and fade motion.
	DisableBlur bool
	// Snap settles the reveal immediately to open on this frame without
	// animating (for example on container resize, pane switches, or divider drag).
	Snap bool
	// ReduceMotion suppresses animated reveal for this instance, converging with
	// the system ReduceMotion preference.
	ReduceMotion bool
}

// PanelRevealFrame holds the per-frame reveal pose returned by
// PanelRevealState.Step together with a generation-scoped token for
// acknowledging offscreen layer flush after closing. Progress runs from 0
// (fully closed) to 1 (fully open). When Active is false, Blur is 0 and
// Opacity is 1 (when Open) or 0 (when closed).
type PanelRevealFrame struct {
	// Open reports the logical open state requested for this frame.
	Open bool
	// Progress is the eased layout openness in [0, 1].
	Progress float32
	// Opacity is the content opacity in [0, 1] for this frame.
	Opacity float32
	// Blur is the Gaussian blur sigma in DIPs for this frame. It clears ahead of
	// open settlement and is always 0 when settled.
	Blur float32
	// Active reports whether the reveal transition is currently animating.
	Active bool
	// Visible reports whether the panel surface should remain painted (true while
	// Open or gliding closed).
	Visible bool
	// Closing reports whether the panel is logically closed while finishing its
	// inert exit glide.
	Closing bool
	// Edge is the normalized physical edge for this frame.
	Edge PanelRevealEdge

	state    *PanelRevealState
	flushGen uint64
}

// SlidePercent returns the signed edge-axis translation percentages in [-100, 100]
// for an overlay panel (dxPercent, dyPercent) suitable for Element.TranslatePercent.
// Both values are 0 when settled open.
func (f PanelRevealFrame) SlidePercent() (dxPercent, dyPercent float32) {
	if !f.Active && f.Open {
		return 0, 0
	}
	remain := (1 - clamp01(f.Progress)) * 100
	switch f.Edge {
	case PanelEdgeLeft:
		return -remain, 0
	case PanelEdgeTop:
		return 0, -remain
	case PanelEdgeBottom:
		return 0, remain
	default: // PanelEdgeRight
		return remain, 0
	}
}

// ApplyContent applies this frame's visual reveal properties (Opacity, Blur, and
// closing inertness) to content and returns content for chaining. It attaches no
// Draw callbacks and is a zero-overhead no-op when settled open.
//
// While Closing is true, ApplyContent marks content disabled without dimming,
// ignores new pointer/scroll input, drops keyboard focus, and hides descendants
// from assistive technology. Already-held native scrollbar thumb captures on a
// retained subtree are not retired until release or unmount.
func (f PanelRevealFrame) ApplyContent(content ui.Element) ui.Element {
	if f.Closing {
		content.Disabled(true).DimDisabled(false).IgnoreInput(true).AccessHidden(true)
	}
	if !f.Active {
		return content
	}
	if f.Opacity < 1 {
		content.Opacity(f.Opacity)
	}
	if f.Blur > 0 {
		content.Blur(f.Blur)
	}
	return content
}

// NeedsLayerFlush reports whether a retained closed layer previously painted
// through an offscreen blur or opacity group and needs one unblurred, opaque
// empty paint pass so MyGo releases its retained effect bitmap immediately.
func (f PanelRevealFrame) NeedsLayerFlush() bool {
	return !f.Visible && f.flushGen != 0 && f.state != nil && f.state.hasEffectLayer && f.state.effectGen == f.flushGen
}

// MarkLayerFlushed records that the retained layer painted effect-free and
// released its offscreen bitmap for this reveal generation. Calling it on a
// zero, visible, or stale frame from an earlier reveal cycle is a safe no-op.
func (f PanelRevealFrame) MarkLayerFlushed() {
	if f.flushGen != 0 && f.state != nil && f.state.effectGen == f.flushGen {
		f.state.hasEffectLayer = false
	}
}

// NeedsDisabledWatch reports whether a host-owned disabled probe should observe
// late ancestor Disabled(true) changes during or after this reveal frame.
func (f PanelRevealFrame) NeedsDisabledWatch() bool {
	return f.state != nil && (f.Active || f.state.lateDisabled)
}

// PanelRevealState retains panel reveal progress and suppression state for
// host-coordinated layouts (such as multi-pane split shells) that compute
// explicit pane widths while sharing the standard panel reveal cadence and
// visual pose. Store it via ui.Local on a stable visible host element; it holds
// no external resources and requires no Close call.
//
// Per-build integration order:
//  1. Call Step(c, host, key, open, o) to obtain the PanelRevealFrame.
//  2. When frame.NeedsDisabledWatch() is true, mount a tiny pass-through probe
//     outside the closing subtree and call WatchDisabled(c, probe).
//  3. Branch the single keyed panel layer into three states:
//     a. frame.Visible is true: size or translate the layer from frame.Progress
//     or frame.SlidePercent() and call frame.ApplyContent(layer).
//     b. !frame.Visible && frame.NeedsLayerFlush(): keep the same keyed layer
//     mounted as a paintable, effect-free 1x1 pass-through/inert box with
//     its body content Hidden(true), and call frame.MarkLayerFlushed()
//     inside layer's Draw callback so an actual effect-free paint releases
//     MyGo's retained offscreen bitmap.
//     c. All other closed frames (!frame.Visible && !frame.NeedsLayerFlush()):
//     mark the layer Hidden(true).
type PanelRevealState struct {
	initialized    bool
	lastOpen       bool
	lastEdge       PanelRevealEdge
	lastProgress   float32
	lastOpacity    float32
	lastBlur       float32
	animDur        time.Duration
	active         bool
	wasUnavailable bool
	lateDisabled   bool
	hasEffectLayer bool
	effectGen      uint64

	reversing       bool
	revCaptureP     bool
	revStartP       float32
	revStartOpacity float32
	revStartBlur    float32
	revSpan         float32
}

// WatchDisabled attaches a paint-time late-disabled observer to probe (an
// enabled element outside any self-disabled closing panel content). Call on
// every build while frame.NeedsDisabledWatch() is true so late Disabled(true)
// applied after Children settles in-flight motion and re-enabling clears the
// suppression flag cleanly.
func (st *PanelRevealState) WatchDisabled(c *ui.Context, probe ui.Element) {
	if st == nil || !probe.Valid() {
		return
	}
	watch := paintutil.BindDisabledWatch(c, probe)
	probe.Draw(func(_ *ui.Painter, _ ui.Rect) {
		if disabled, changed := watch.Sample(c, &st.lateDisabled); changed && disabled {
			st.active = false
			st.reversing = false
		}
	})
}

// Step advances an owner-scoped panel reveal on host under channel key and
// returns the current PanelRevealFrame. host must be a stable visible container
// that remains mounted while the panel is closed so host.InView() reflects route
// visibility. Window visibility and activity are read unconditionally on every
// build to keep MyGo's hide/show subscriptions active.
func (st *PanelRevealState) Step(c *ui.Context, host ui.Element, key any, open bool, o PanelRevealStepOptions) PanelRevealFrame {
	return st.stepInternal(c, host, key, open, o, host.InView(), true)
}

func (st *PanelRevealState) stepInternal(c *ui.Context, owner ui.Element, key any, open bool, o PanelRevealStepOptions, inView, trustInView bool) PanelRevealFrame {
	// Always read window visibility and activity even on idle builds so MyGo
	// subscribes the view to hide/show and focus-change rebuilds.
	windowHidden := c.WindowHidden()
	windowActive := c.WindowActive()
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion
	disabledNow := owner.IsDisabled()

	edge := normalizePanelEdge(o.Edge)
	maxBlur := panelBlurSigma(o.Blur, o.DisableBlur)
	target := float32(0)
	if open {
		target = 1
	}

	hostSuppressed := reduced || windowHidden || !windowActive || disabledNow || st.lateDisabled
	suppressed := hostSuppressed || (trustInView && !inView)
	unavailable := o.Snap || suppressed

	if !st.initialized {
		st.initialized = true
		st.lastOpen = open
		st.lastEdge = edge
		st.lastProgress = target
		st.lastOpacity = target
		st.lastBlur = 0
		st.active = false
		st.reversing = false
		// On frame 1, owner.InView() is always false prior to the first layout
		// commit, and one-shot Snap is a layout settle rather than off-window
		// suppression. Record only host/window suppression so an immediate
		// toggle on the next build still animates.
		st.wasUnavailable = hostSuppressed
		owner.Jump(key, target)
		return st.settledFrame(open, edge)
	}

	edgeChanged := edge != st.lastEdge
	openChanged := open != st.lastOpen
	if openChanged {
		st.effectGen++
	}
	resumedWithChange := st.wasUnavailable && !suppressed && openChanged
	st.wasUnavailable = suppressed

	if unavailable || edgeChanged || resumedWithChange {
		st.lastOpen = open
		st.lastEdge = edge
		st.lastProgress = target
		st.lastOpacity = target
		st.lastBlur = 0
		st.active = false
		st.reversing = false
		owner.Jump(key, target)
		if open && !windowHidden && (!trustInView || inView) {
			st.hasEffectLayer = false
		}
		return st.settledFrame(open, edge)
	}

	if openChanged {
		wasActive := st.active
		curP := st.lastProgress
		dist := abs32(target - curP)
		st.lastOpen = open
		if dist <= 1e-4 {
			st.lastProgress = target
			st.lastOpacity = target
			st.lastBlur = 0
			st.active = false
			st.reversing = false
			owner.Jump(key, target)
			if open {
				st.hasEffectLayer = false
			}
			return st.settledFrame(open, edge)
		}
		baseDur := panelCloseDuration(o.CloseDuration)
		if open {
			baseDur = panelOpenDuration(o.OpenDuration)
		}
		st.animDur = panelScaledDuration(baseDur, dist)
		st.active = true
		if wasActive {
			st.reversing = true
			st.revCaptureP = true
			st.revStartOpacity = st.lastOpacity
			st.revStartBlur = st.lastBlur
		} else {
			st.reversing = false
			st.revCaptureP = false
		}
	}

	if !st.active {
		st.lastProgress = target
		st.lastOpacity = target
		st.lastBlur = 0
		if open {
			st.hasEffectLayer = false
		}
		return st.settledFrame(open, edge)
	}

	dur := st.animDur
	if dur <= 0 {
		if open {
			dur = panelOpenDuration(o.OpenDuration)
		} else {
			dur = panelCloseDuration(o.CloseDuration)
		}
	}
	progress := clamp01(owner.AnimateTo(key, target, ui.Animation{
		Duration: dur,
		Ease:     panelRevealEase,
	}))
	if owner.Settled(key) {
		st.active = false
		st.reversing = false
		st.revCaptureP = false
		st.lastProgress = target
		st.lastOpacity = target
		st.lastBlur = 0
		if open {
			st.hasEffectLayer = false
		}
		return st.settledFrame(open, edge)
	}

	opacity, blur := panelRevealEnvelope(progress, open, maxBlur)
	if st.reversing {
		if st.revCaptureP {
			st.revStartP = progress
			st.revSpan = max(abs32(target-progress)*0.30, 0.08)
			st.revCaptureP = false
		}
		blend := clamp01(abs32(progress-st.revStartP) / st.revSpan)
		opacity = st.revStartOpacity + (opacity-st.revStartOpacity)*blend
		blur = st.revStartBlur + (blur-st.revStartBlur)*blend
		if open && progress >= panelRevealOpenBlurClear {
			blur = 0
		}
		if maxBlur <= 0 {
			blur = 0
		} else if blur > maxBlur {
			blur = maxBlur
		}
		if blend >= 1 {
			st.reversing = false
		}
	}

	if blur > 0 || opacity < 1 {
		if !st.hasEffectLayer {
			st.effectGen++
			st.hasEffectLayer = true
		}
	} else if open {
		st.hasEffectLayer = false
	}

	st.lastProgress = progress
	st.lastOpacity = opacity
	st.lastBlur = blur

	return PanelRevealFrame{
		Open:     open,
		Progress: progress,
		Opacity:  opacity,
		Blur:     blur,
		Active:   true,
		Visible:  true,
		Closing:  !open,
		Edge:     edge,
		state:    st,
	}
}

func (st *PanelRevealState) settledFrame(open bool, edge PanelRevealEdge) PanelRevealFrame {
	if open {
		return PanelRevealFrame{
			Open:     true,
			Progress: 1,
			Opacity:  1,
			Blur:     0,
			Active:   false,
			Visible:  true,
			Closing:  false,
			Edge:     edge,
			state:    st,
		}
	}
	var flushGen uint64
	if st.hasEffectLayer {
		if st.effectGen == 0 {
			st.effectGen = 1
		}
		flushGen = st.effectGen
	}
	return PanelRevealFrame{
		Open:     false,
		Progress: 0,
		Opacity:  0,
		Blur:     0,
		Active:   false,
		Visible:  false,
		Closing:  false,
		Edge:     edge,
		state:    st,
		flushGen: flushGen,
	}
}

type panelRevealLocalKey struct{}

const panelRevealChannel = "panel-reveal"

type panelRevealLocalState struct {
	reveal          PanelRevealState
	lastMode        PanelRevealMode
	hasMode         bool
	lastMeasuredW   float32
	lastMeasuredH   float32
	builtVisibleBox bool
}

// PanelReveal renders a collapsible edge panel using the shared directional
// slide, subtle cross-blur, and brisk close cadence. Key independent instances
// before calling. Initial mounts settle quietly at the requested open state
// (including open == true) with no entrance animation. Passing a nil body is
// safe.
//
// In PanelRevealPush mode (default), PanelReveal returns a flex slot element
// sized along the reveal axis (full height for left/right edges inside a
// horizontal ui.Row; full width for top/bottom edges inside a vertical
// ui.Column) that smoothly pushes and releases sibling workspace panes while
// keeping body laid out at its full target extent inside a clipped slot. When
// Size is <= 0 in push mode, the first cold open from closed settles in normal
// flow to measure body's intrinsic bounds and subsequent toggles animate using
// that measured extent.
//
// In PanelRevealOverlay mode, PanelReveal returns an absolute, pre-clipped
// (.Clip()) pass-through overlay host filling its positioned parent that does
// not shift siblings, dim the backdrop, or block pointer and scroll input
// outside the panel bounds. Chain inset or stacking modifiers (such as Top or
// ZIndex) on the returned host, and paint the panel's own surface, border,
// radius and shadow inside body. When Size is <= 0 in overlay mode, the layer
// sizes to body's intrinsic extent (clamped to 100% of the host axis).
//
// By default body remains mounted while closed so scroll positions, drafts and
// native undo history survive toggles; set UnmountOnClose to unmount body once
// the close glide finishes. Reduced motion, disabled ancestors, hidden routes
// and hidden or inactive windows settle immediately with zero pending frames.
func PanelReveal(c *ui.Context, open bool, o PanelRevealOptions, body func()) ui.Element {
	mode := normalizePanelMode(o.Mode)
	edge := normalizePanelEdge(o.Edge)
	horizontal := edge == PanelEdgeLeft || edge == PanelEdgeRight

	var root ui.Element
	if mode == PanelRevealOverlay {
		z := o.ZIndex
		if z == 0 {
			z = panelRevealDefaultOverlayZ
		}
		root = ui.Box(c).Absolute().Top(0).Bottom(0).Left(0).Right(0).PassThrough().Clip().ZIndex(z)
	} else {
		root = ui.Box(c).MinWidth(0).MinHeight(0).Shrink(0)
		if horizontal {
			root.FillHeight()
		} else {
			root.FillWidth()
		}
	}

	st := ui.Local(root, panelRevealLocalKey{}, func() panelRevealLocalState { return panelRevealLocalState{} })
	modeChanged := st.hasMode && st.lastMode != mode
	st.lastMode, st.hasMode = mode, true

	explicitSize := finitePositive(o.Size)
	// Before stepping an auto-sized push reveal, harvest the previous frame's
	// committed natural layout extent along the axis it was open on so dynamic
	// content updates and immediate closes use the latest live measurement.
	if mode == PanelRevealPush && !explicitSize && st.reveal.initialized && st.reveal.lastOpen && !st.reveal.active && !modeChanged {
		b := root.LayoutBounds()
		prevHorizontal := st.reveal.lastEdge == PanelEdgeLeft || st.reveal.lastEdge == PanelEdgeRight
		if prevHorizontal && b.W > 0 {
			st.lastMeasuredW = b.W
		} else if !prevHorizontal && b.H > 0 {
			st.lastMeasuredH = b.H
		}
	}

	targetSize := float32(0)
	if explicitSize {
		targetSize = o.Size
	} else if mode == PanelRevealPush {
		if horizontal {
			targetSize = st.lastMeasuredW
		} else {
			targetSize = st.lastMeasuredH
		}
	}

	// In push mode without an explicit Size or prior same-axis measurement,
	// settle the first cold open in normal flow to measure the body's intrinsic
	// size without flashing a zero-width box or bouncing adjacent siblings.
	coldAutoPush := mode == PanelRevealPush && !explicitSize && targetSize <= 0 && open && !st.reveal.lastOpen
	snap := modeChanged || coldAutoPush

	trustInView := mode == PanelRevealOverlay || st.builtVisibleBox
	rootInView := false
	if trustInView {
		rootInView = root.InView()
	}
	frame := st.reveal.stepInternal(c, root, panelRevealChannel, open, PanelRevealStepOptions{
		Edge:          edge,
		OpenDuration:  o.OpenDuration,
		CloseDuration: o.CloseDuration,
		Blur:          o.Blur,
		DisableBlur:   o.DisableBlur,
		Snap:          snap,
		ReduceMotion:  o.ReduceMotion,
	}, rootInView, trustInView)

	if mode == PanelRevealOverlay {
		st.builtVisibleBox = false
		renderOverlayPanelReveal(c, root, st, frame, edge, targetSize, o, body)
		return root
	}
	renderPushPanelReveal(c, root, st, frame, edge, horizontal, explicitSize, targetSize, o, body)
	return root
}

func renderOverlayPanelReveal(c *ui.Context, host ui.Element, st *panelRevealLocalState, frame PanelRevealFrame, edge PanelRevealEdge, size float32, o PanelRevealOptions, body func()) {
	horizontal := edge == PanelEdgeLeft || edge == PanelEdgeRight
	flushing := frame.NeedsLayerFlush()
	mountBody := !o.UnmountOnClose || frame.Visible

	host.Children(func() {
		if frame.NeedsDisabledWatch() {
			c.Key("panel-disabled-watch")
			probe := ui.Box(c).Absolute().Top(0).Left(0).Size(1, 1).PassThrough().IgnoreInput(true).AccessHidden(true)
			st.reveal.WatchDisabled(c, probe)
		}

		c.Key("panel-layer")
		layer := ui.Box(c).Absolute().MinWidth(0).MinHeight(0)
		switch {
		case !frame.Visible && flushing:
			anchorEdgeFlushBox(layer, edge).PassThrough().IgnoreInput(true).Disabled(true).DimDisabled(false).AccessHidden(true)
			layer.Draw(func(_ *ui.Painter, _ ui.Rect) {
				frame.MarkLayerFlushed()
			})
		case !frame.Visible:
			anchorOverlayEdge(layer, edge, horizontal, size).Hidden(true).Disabled(true).DimDisabled(false).IgnoreInput(true).AccessHidden(true)
		default:
			anchorOverlayEdge(layer, edge, horizontal, size)
			if frame.Active {
				dx, dy := frame.SlidePercent()
				if dx != 0 || dy != 0 {
					layer.TranslatePercent(dx, dy)
				}
			}
			frame.ApplyContent(layer)
		}

		layer.Children(func() {
			if !mountBody {
				return
			}
			c.Key("panel-content")
			content := ui.Column(c).MinWidth(0).MinHeight(0)
			if horizontal {
				content.FillHeight()
				if size > 0 {
					content.FillWidth()
				}
			} else {
				content.FillWidth()
				if size > 0 {
					content.FillHeight()
				}
			}
			if !frame.Visible {
				content.Hidden(true)
			}
			content.Children(func() {
				if body != nil {
					body()
				}
			})
		})
	})
}

func renderPushPanelReveal(c *ui.Context, slot ui.Element, st *panelRevealLocalState, frame PanelRevealFrame, edge PanelRevealEdge, horizontal, explicitSize bool, targetSize float32, o PanelRevealOptions, body func()) {
	flushing := frame.NeedsLayerFlush()
	watchingDisabled := frame.NeedsDisabledWatch()
	mountBody := !o.UnmountOnClose || frame.Visible

	animSize := float32(0)
	switch {
	case !frame.Visible && (flushing || watchingDisabled):
		// Keep a zero-extent unclipped slot while closed only when a 1x1
		// transparent flush box or late-disabled probe must paint so MyGo
		// drops retained effect bitmaps and detects ancestor re-enabling.
		if horizontal {
			slot.Width(0)
		} else {
			slot.Height(0)
		}
		st.builtVisibleBox = false
	case !frame.Visible:
		slot.Hidden(true)
		st.builtVisibleBox = false
	case frame.Active && targetSize > 0:
		animSize = targetSize * frame.Progress
		if horizontal {
			slot.Width(animSize).Clip()
		} else {
			slot.Height(animSize).Clip()
		}
		st.builtVisibleBox = animSize >= 1
	default:
		// Only lock the settled open slot when Size was explicitly specified;
		// auto-sized panels stay in natural flow so dynamic content updates
		// re-measure cleanly on every build.
		if explicitSize {
			if horizontal {
				slot.Width(targetSize)
			} else {
				slot.Height(targetSize)
			}
		}
		st.builtVisibleBox = true
	}

	var measuredEl ui.Element
	slot.Children(func() {
		if watchingDisabled && (!frame.Visible || !frame.Active || animSize >= 1) {
			c.Key("panel-disabled-watch")
			probe := anchorEdgeFlushBox(ui.Box(c).Absolute(), edge).PassThrough().IgnoreInput(true).AccessHidden(true)
			st.reveal.WatchDisabled(c, probe)
		}

		c.Key("panel-layer")
		layer := ui.Box(c).MinWidth(0).MinHeight(0)
		switch {
		case !frame.Visible && flushing:
			anchorEdgeFlushBox(layer.Absolute(), edge).PassThrough().IgnoreInput(true).Disabled(true).DimDisabled(false).AccessHidden(true)
			layer.Draw(func(_ *ui.Painter, _ ui.Rect) {
				frame.MarkLayerFlushed()
			})
		case !frame.Visible:
			layer.Hidden(true).Fill().Disabled(true).DimDisabled(false).IgnoreInput(true).AccessHidden(true)
		case frame.Active && targetSize > 0:
			anchorPushLayer(layer.Absolute(), edge, targetSize)
			frame.ApplyContent(layer)
		default:
			if explicitSize {
				layer.Fill()
			} else if horizontal {
				layer.FillHeight()
			} else {
				layer.FillWidth()
			}
			frame.ApplyContent(layer)
		}

		layer.Children(func() {
			if !mountBody {
				return
			}
			c.Key("panel-content")
			content := ui.Column(c).MinWidth(0).MinHeight(0)
			if explicitSize || (frame.Active && targetSize > 0) {
				content.Fill()
			} else if horizontal {
				content.FillHeight()
			} else {
				content.FillWidth()
			}
			if !frame.Visible {
				content.Hidden(true)
			}
			content.Children(func() {
				if body != nil {
					body()
				}
			})
			measuredEl = content
		})
	})

	if !explicitSize && frame.Open && !frame.Active && measuredEl.Valid() {
		b := measuredEl.LayoutBounds()
		if horizontal && b.W > 0 {
			st.lastMeasuredW = b.W
		} else if !horizontal && b.H > 0 {
			st.lastMeasuredH = b.H
		}
	}
}

func anchorOverlayEdge(el ui.Element, edge PanelRevealEdge, horizontal bool, size float32) ui.Element {
	switch edge {
	case PanelEdgeLeft:
		el.Top(0).Bottom(0).Left(0).MaxWidthPercent(100)
	case PanelEdgeTop:
		el.Top(0).Left(0).Right(0).MaxHeightPercent(100)
	case PanelEdgeBottom:
		el.Bottom(0).Left(0).Right(0).MaxHeightPercent(100)
	default: // PanelEdgeRight
		el.Top(0).Bottom(0).Right(0).MaxWidthPercent(100)
	}
	if size > 0 {
		if horizontal {
			el.Width(size)
		} else {
			el.Height(size)
		}
	}
	return el
}

func anchorPushLayer(el ui.Element, edge PanelRevealEdge, size float32) ui.Element {
	switch edge {
	case PanelEdgeLeft:
		return el.Top(0).Bottom(0).Right(0).Width(size)
	case PanelEdgeTop:
		return el.Left(0).Right(0).Bottom(0).Height(size)
	case PanelEdgeBottom:
		return el.Left(0).Right(0).Top(0).Height(size)
	default: // PanelEdgeRight
		return el.Top(0).Bottom(0).Left(0).Width(size)
	}
}

func anchorEdgeFlushBox(el ui.Element, edge PanelRevealEdge) ui.Element {
	switch edge {
	case PanelEdgeRight:
		return el.Top(0).Right(0).Size(1, 1)
	case PanelEdgeBottom:
		return el.Left(0).Bottom(0).Size(1, 1)
	default:
		return el.Top(0).Left(0).Size(1, 1)
	}
}
