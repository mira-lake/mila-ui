package motion

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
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

func isHorizontalEdge(edge PanelRevealEdge) bool {
	return edge == PanelEdgeLeft || edge == PanelEdgeRight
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
	if uimath.FinitePositive(blur) {
		return min(blur, panelRevealMaxBlurSigma)
	}
	return panelRevealDefaultBlurSigma
}

func panelScaledDuration(base time.Duration, distance float32) time.Duration {
	d := uimath.Clamp01(distance)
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
	p := uimath.Clamp01(progress)
	if opening {
		opacity = uimath.Clamp01(p / panelRevealOpenAlphaFull)
		if maxBlur > 0 && p < panelRevealOpenBlurClear {
			u := 1 - uimath.Clamp01(p/panelRevealOpenBlurClear)
			blur = maxBlur * u * u
		}
		return opacity, blur
	}
	opacity = uimath.Clamp01(p / panelRevealCloseAlphaFade)
	if maxBlur > 0 && p < panelRevealCloseBlurStart {
		u := 1 - uimath.Clamp01(p/panelRevealCloseBlurStart)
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
// Set Size in DIPs whenever the panel body uses Fill or must animate on its
// first cold open from a closed initial state. Leave Size zero only when body
// defines its own intrinsic extent along the reveal axis. In PanelRevealPush
// mode, keep the direct flex parent's Gap at 0 so hiding the slot does not
// introduce a sudden flex gap jump on open.
type PanelRevealOptions struct {
	// Mode selects push layout (default) or persistent edge overlay.
	Mode PanelRevealMode
	// Edge selects the physical container edge (default PanelEdgeRight).
	Edge PanelRevealEdge
	// EdgeFunc optionally supplies a reactive physical edge; when non-nil it
	// takes precedence over Edge.
	EdgeFunc func() PanelRevealEdge
	// Size sets the panel's target width (for left/right edges) or height (for
	// top/bottom edges) in DIPs. Non-positive or non-finite values fall back to
	// measuring the panel body's layout bounds.
	Size float32
	// SizeFunc optionally supplies a reactive target size in DIPs; when non-nil
	// it takes precedence over Size.
	SizeFunc func() float32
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
	// DisableBlurFunc optionally supplies a reactive DisableBlur override; when
	// non-nil it takes precedence over DisableBlur.
	DisableBlurFunc func() bool
	// UnmountOnClose unmounts body once the panel has settled closed instead of
	// retaining the hidden subtree. Leave false (default) to preserve scroll
	// positions, drafts, and native undo history across toggles.
	UnmountOnClose bool
	// ZIndex sets the stacking index of the overlay host in PanelRevealOverlay
	// mode (zero defaults to 2; ignored in PanelRevealPush mode).
	ZIndex int
	// ReduceMotion suppresses animated reveal for this instance, converging with
	// the system ReduceMotion preference.
	ReduceMotion bool
	// ReduceMotionFunc optionally supplies a reactive reduced-motion override.
	ReduceMotionFunc func() bool
}

// PanelRevealStepOptions configures an owner-scoped PanelRevealController
// created by NewPanelReveal.
type PanelRevealStepOptions struct {
	// Edge selects the physical container edge (default PanelEdgeRight).
	Edge PanelRevealEdge
	// EdgeFunc optionally supplies a reactive physical edge; when non-nil it
	// takes precedence over Edge.
	EdgeFunc func() PanelRevealEdge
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
	// DisableBlurFunc optionally supplies a reactive DisableBlur override; when
	// non-nil it takes precedence over DisableBlur.
	DisableBlurFunc func() bool
	// ReduceMotion suppresses animated reveal for this instance, converging with
	// the system ReduceMotion preference.
	ReduceMotion bool
	// ReduceMotionFunc optionally supplies a reactive reduced-motion override.
	ReduceMotionFunc func() bool
}

// PanelRevealFrame holds the immutable reveal pose for the current frame.
// Progress runs from 0 (fully closed) to 1 (fully open). When Active is false,
// Blur is 0 and Opacity is 1 (when Open) or 0 (when closed).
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
}

// SlidePercent returns the signed edge-axis translation percentages in [-100, 100]
// for an overlay panel (dxPercent, dyPercent) suitable for s.Transform XPercent
// and YPercent. Both values are 0 when settled open.
func (f PanelRevealFrame) SlidePercent() (dxPercent, dyPercent float32) {
	if !f.Active && f.Open {
		return 0, 0
	}
	remain := (1 - uimath.Clamp01(f.Progress)) * 100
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

type panelReversal struct {
	active       bool
	startP       float32
	startOpacity float32
	startBlur    float32
	span         float32
}

type panelPhase struct {
	open   bool
	active bool
	edge   PanelRevealEdge
	rev    panelReversal
}

// PanelRevealController retains panel reveal progress and suppression state for
// host-coordinated layouts (such as multi-pane split shells) that compute
// explicit pane widths while sharing the standard panel reveal cadence and
// visual pose. Create it inside a mounted view via NewPanelReveal; it cleans up
// automatically when its owning component unmounts and requires no Close call.
type PanelRevealController struct {
	c           *ui.Context
	alive       bool
	progress    *ui.Animated
	phaseSig    *ui.Signal[panelPhase]
	frame       *ui.Memo[PanelRevealFrame]
	closing     *ui.Memo[bool]
	disableTick *ui.Signal[int]
	disabledSig *ui.Signal[bool]

	hostDisabled  bool
	active        bool
	lastOpen      bool
	lastEdge      PanelRevealEdge
	wasSuppressed bool
	readOpen      func() bool
	readEdge      func() PanelRevealEdge
}

// Frame returns a reactive reader yielding the current PanelRevealFrame.
func (ctrl *PanelRevealController) Frame() ui.Reader[PanelRevealFrame] {
	if ctrl == nil {
		return ui.NewSignal(PanelRevealFrame{})
	}
	return ctrl.frame
}

// Snap settles any active reveal immediately to the current open state without
// animating (for example on container resize, pane switches, or divider drag).
// Unlike window/host suppression, a one-shot Snap does not suppress a toggle on
// the next frame.
func (ctrl *PanelRevealController) Snap() {
	if ctrl == nil || !ctrl.alive {
		return
	}
	open := ui.Untrack(ctrl.readOpen)
	edge := normalizePanelEdge(ui.Untrack(ctrl.readEdge))
	target := float32(0)
	if open {
		target = 1
	}
	ctrl.active = false
	ctrl.lastOpen = open
	ctrl.lastEdge = edge
	ctrl.progress.Jump(target)
	ctrl.phaseSig.Set(panelPhase{open: open, active: false, edge: edge})
}

// WatchDisabled attaches a non-clobbering paint-time disabled observer inside
// probe (an enabled element outside any self-disabled closing panel content).
// Call it once at mount time so ancestor Disabled(true) settles in-flight
// motion and re-enabling clears suppression cleanly without overwriting Draw
// callbacks attached to probe before or after WatchDisabled.
func (ctrl *PanelRevealController) WatchDisabled(probe ui.Element) {
	if ctrl == nil || !probe.Valid() {
		return
	}
	mountDisabledProbe(probe, func(d bool) {
		if !ctrl.alive {
			return
		}
		ctrl.hostDisabled = d
		if d && ctrl.active {
			ctrl.c.Post(func() {
				if !ctrl.alive {
					return
				}
				ctrl.disabledSig.Set(true)
				ctrl.disableTick.Set(ctrl.disableTick.Peek() + 1)
			})
		} else if !d && ctrl.disabledSig.Peek() {
			ctrl.c.Post(func() {
				if !ctrl.alive {
					return
				}
				ctrl.disabledSig.Set(false)
				ctrl.disableTick.Set(ctrl.disableTick.Peek() + 1)
			})
		}
	})
}

// ApplyContent binds reactive reveal opacity, Gaussian blur, and closing
// inertness to layer and returns layer for chaining. While Closing is true,
// layer is marked disabled without dimming, ignores pointer and scroll input,
// drops keyboard focus, and hides descendants from assistive technology.
// Opacity and blur update at paint time without layout passes.
func (ctrl *PanelRevealController) ApplyContent(layer ui.Element) ui.Element {
	if ctrl == nil || !layer.Valid() {
		return layer
	}
	layer.Disabled(ctrl.closing.Get).DimDisabled(false).IgnoreInput(ctrl.closing.Get).AccessHidden(ctrl.closing.Get)
	return layer.Style(
		ui.LiveOpacity(func() float32 {
			return ctrl.frame.Get().Opacity
		}),
		s.Blur(func() float32 {
			return ctrl.frame.Get().Blur
		}),
	)
}

// ApplyOverlayPose binds reactive edge-slide translation (from SlidePercent)
// onto layer at paint time without layout passes, and returns layer for
// chaining.
func (ctrl *PanelRevealController) ApplyOverlayPose(layer ui.Element) ui.Element {
	if ctrl == nil || !layer.Valid() {
		return layer
	}
	return layer.Style(ui.LivePose(func() s.Transform {
		dx, dy := ctrl.frame.Get().SlidePercent()
		if dx == 0 && dy == 0 {
			return s.Transform{}
		}
		return s.Transform{XPercent: dx, YPercent: dy}
	}))
}

func computePanelFrame(ph panelPhase, progress, maxBlur float32) PanelRevealFrame {
	if !ph.active {
		if ph.open {
			return PanelRevealFrame{
				Open:     true,
				Progress: 1,
				Opacity:  1,
				Blur:     0,
				Active:   false,
				Visible:  true,
				Closing:  false,
				Edge:     ph.edge,
			}
		}
		return PanelRevealFrame{
			Open:     false,
			Progress: 0,
			Opacity:  0,
			Blur:     0,
			Active:   false,
			Visible:  false,
			Closing:  false,
			Edge:     ph.edge,
		}
	}

	p := uimath.Clamp01(progress)
	opacity, blur := panelRevealEnvelope(p, ph.open, maxBlur)
	if ph.rev.active {
		blend := uimath.Clamp01(uimath.Abs32(p-ph.rev.startP) / ph.rev.span)
		opacity = ph.rev.startOpacity + (opacity-ph.rev.startOpacity)*blend
		blur = ph.rev.startBlur + (blur-ph.rev.startBlur)*blend
		if ph.open && p >= panelRevealOpenBlurClear {
			blur = 0
		}
		if maxBlur <= 0 {
			blur = 0
		} else if blur > maxBlur {
			blur = maxBlur
		}
	}
	return PanelRevealFrame{
		Open:     ph.open,
		Progress: p,
		Opacity:  opacity,
		Blur:     blur,
		Active:   true,
		Visible:  true,
		Closing:  !ph.open,
		Edge:     ph.edge,
	}
}

type panelRevealConfig struct {
	step        PanelRevealStepOptions
	trustInView func() bool
	coldSnap    func(open bool, edge PanelRevealEdge) bool
}

// NewPanelReveal creates an owner-scoped PanelRevealController tracking open on
// host. host should be a stable container whose visibility reflects route
// visibility. Window visibility, window activity, and ReduceMotion are tracked
// automatically; initial mounts settle quietly at the initial open state with
// zero pending frames.
func NewPanelReveal[V ui.BoolValue](host ui.Element, open V, o PanelRevealStepOptions) *PanelRevealController {
	return newPanelReveal(host, open, panelRevealConfig{
		step:        o,
		trustInView: func() bool { return true },
	})
}

func newPanelReveal[V ui.BoolValue](host ui.Element, open V, cfg panelRevealConfig) *PanelRevealController {
	c := ui.Current()
	o := cfg.step
	readOpen, _, initOpen := boolSource(open)
	readEdge := func() PanelRevealEdge {
		if o.EdgeFunc != nil {
			return normalizePanelEdge(o.EdgeFunc())
		}
		return normalizePanelEdge(o.Edge)
	}
	readDisableBlur := func() bool {
		if o.DisableBlurFunc != nil {
			return o.DisableBlurFunc()
		}
		return o.DisableBlur
	}
	readMaxBlur := func() float32 {
		return panelBlurSigma(o.Blur, readDisableBlur())
	}

	reduced := combineReduceSource(o.ReduceMotion, o.ReduceMotionFunc)
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()

	var inView ui.Reader[bool]
	if host.Valid() {
		inView = host.InView(ui.InViewOptions{})
	} else {
		inView = ui.NewSignal(true)
	}

	initEdge := ui.Untrack(readEdge)
	initTarget := float32(0)
	if initOpen {
		initTarget = 1
	}

	openDur := panelOpenDuration(o.OpenDuration)
	closeDur := panelCloseDuration(o.CloseDuration)

	hostSuppressedInit := ui.Untrack(func() bool {
		return reduced.Get() || winHidden.Get() || !winActive.Get()
	})

	ctrl := &PanelRevealController{
		c:             c,
		alive:         true,
		progress:      ui.NewAnimated(initTarget, ui.Animation{Duration: openDur, Ease: panelRevealEase}),
		phaseSig:      ui.NewSignal(panelPhase{open: initOpen, active: false, edge: initEdge}).OwnedWrite(),
		disableTick:   ui.NewSignal(0).OwnedWrite(),
		disabledSig:   ui.NewSignal(false).OwnedWrite(),
		lastOpen:      initOpen,
		lastEdge:      initEdge,
		wasSuppressed: hostSuppressedInit,
		readOpen:      readOpen,
		readEdge:      readEdge,
	}

	ctrl.frame = ui.NewMemo(func() PanelRevealFrame {
		ph := ctrl.phaseSig.Get()
		if !ph.active {
			return computePanelFrame(ph, 0, 0)
		}
		return computePanelFrame(ph, ctrl.progress.Get(), readMaxBlur())
	})
	ctrl.closing = ui.NewMemo(func() bool {
		return ctrl.frame.Get().Closing
	})

	ui.OnCleanup(func() {
		ctrl.alive = false
		ctrl.progress.Stop()
	})

	type revealInputs struct {
		open      bool
		edge      PanelRevealEdge
		reduced   bool
		winHidden bool
		winActive bool
		inView    bool
		disTick   int
	}

	watchInit := false
	ui.Watch(func() revealInputs {
		return revealInputs{
			open:      readOpen(),
			edge:      readEdge(),
			reduced:   reduced.Get(),
			winHidden: winHidden.Get(),
			winActive: winActive.Get(),
			inView:    inView.Get(),
			disTick:   ctrl.disableTick.Get(),
		}
	}, func(in, _ revealInputs) {
		if !watchInit {
			watchInit = true
			return
		}
		if !ctrl.alive {
			return
		}
		target := float32(0)
		if in.open {
			target = 1
		}

		trust := cfg.trustInView == nil || cfg.trustInView()
		hostSuppressed := in.reduced || in.winHidden || !in.winActive || ctrl.hostDisabled
		suppressed := hostSuppressed || (trust && !in.inView)

		edgeChanged := in.edge != ctrl.lastEdge
		openChanged := in.open != ctrl.lastOpen
		resumedWithChange := ctrl.wasSuppressed && !suppressed && openChanged
		ctrl.wasSuppressed = suppressed

		coldSnap := openChanged && cfg.coldSnap != nil && cfg.coldSnap(in.open, in.edge)

		if suppressed || edgeChanged || resumedWithChange || coldSnap {
			wasActive := ctrl.active
			ctrl.lastOpen = in.open
			ctrl.lastEdge = in.edge
			ctrl.active = false
			if ctrl.progress.Peek() != target || !ui.Untrack(ctrl.progress.Settled) {
				ctrl.progress.Jump(target)
			}
			if wasActive || openChanged || edgeChanged {
				ctrl.phaseSig.Set(panelPhase{open: in.open, active: false, edge: in.edge})
			}
			return
		}

		if !openChanged {
			return
		}

		wasActive := ctrl.active
		curP := uimath.Clamp01(ctrl.progress.Peek())
		dist := uimath.Abs32(target - curP)
		ctrl.lastOpen = in.open
		ctrl.lastEdge = in.edge

		if dist <= 1e-4 {
			ctrl.active = false
			ctrl.progress.Jump(target)
			ctrl.phaseSig.Set(panelPhase{open: in.open, active: false, edge: in.edge})
			return
		}

		var rev panelReversal
		if wasActive {
			prevFrame := computePanelFrame(ctrl.phaseSig.Peek(), curP, ui.Untrack(readMaxBlur))
			rev = panelReversal{
				active:       true,
				startP:       curP,
				startOpacity: prevFrame.Opacity,
				startBlur:    prevFrame.Blur,
				span:         max(dist*0.30, 0.08),
			}
		}

		baseDur := closeDur
		if in.open {
			baseDur = openDur
		}
		dur := panelScaledDuration(baseDur, dist)
		ctrl.active = true
		ctrl.progress.Animate(target, ui.Animation{Duration: dur, Ease: panelRevealEase})
		if ui.Untrack(ctrl.progress.Settled) {
			ctrl.active = false
			ctrl.phaseSig.Set(panelPhase{open: in.open, active: false, edge: in.edge})
			return
		}
		ctrl.phaseSig.Set(panelPhase{
			open:   in.open,
			active: true,
			edge:   in.edge,
			rev:    rev,
		})
	})

	ui.Watch(ctrl.progress.Settled, func(settled, _ bool) {
		if !ctrl.alive || !settled || !ctrl.active {
			return
		}
		ctrl.active = false
		ctrl.phaseSig.Set(panelPhase{
			open:   ctrl.lastOpen,
			active: false,
			edge:   ctrl.lastEdge,
		})
	})

	return ctrl
}

// PanelReveal renders a collapsible edge panel using the shared directional
// slide, subtle cross-blur, and brisk close cadence. Initial mounts settle
// quietly at the requested open state (including open == true) with no entrance
// animation. Passing a nil body is safe.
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
// pass-through overlay host filling its positioned parent that does not shift
// siblings, dim the backdrop, or block pointer and scroll input outside the
// panel bounds. Chain inset or stacking styles (such as s.Top or s.ZIndex) on
// the returned host, and paint the panel's own surface, border, radius, and
// shadow inside body. When Size is <= 0 in overlay mode, the layer sizes to
// body's intrinsic extent (clamped to 100% of the host axis). Overlay reveal
// animation runs purely at paint time without view rebuilds or layout.
//
// By default body remains mounted while closed so scroll positions, drafts, and
// native undo history survive toggles; set UnmountOnClose to unmount body once
// the close glide finishes. Reduced motion, disabled ancestors, hidden routes,
// and hidden or inactive windows settle immediately with zero pending frames.
func PanelReveal[V ui.BoolValue](open V, o PanelRevealOptions, body func()) ui.Element {
	mode := normalizePanelMode(o.Mode)
	readEdge := func() PanelRevealEdge {
		if o.EdgeFunc != nil {
			return normalizePanelEdge(o.EdgeFunc())
		}
		return normalizePanelEdge(o.Edge)
	}
	readSize := func() float32 {
		if o.SizeFunc != nil {
			return o.SizeFunc()
		}
		return o.Size
	}

	stepOpts := PanelRevealStepOptions{
		Edge:             o.Edge,
		EdgeFunc:         o.EdgeFunc,
		OpenDuration:     o.OpenDuration,
		CloseDuration:    o.CloseDuration,
		Blur:             o.Blur,
		DisableBlur:      o.DisableBlur,
		DisableBlurFunc:  o.DisableBlurFunc,
		ReduceMotion:     o.ReduceMotion,
		ReduceMotionFunc: o.ReduceMotionFunc,
	}

	if mode == PanelRevealOverlay {
		return buildOverlayPanelReveal(open, o, stepOpts, readEdge, readSize, body)
	}
	return buildPushPanelReveal(open, o, stepOpts, readEdge, readSize, body)
}

func buildOverlayPanelReveal[V ui.BoolValue](
	open V,
	o PanelRevealOptions,
	stepOpts PanelRevealStepOptions,
	readEdge func() PanelRevealEdge,
	readSize func() float32,
	body func(),
) ui.Element {
	z := o.ZIndex
	if z == 0 {
		z = panelRevealDefaultOverlayZ
	}
	host := ui.Box().Style(
		s.Position(s.Absolute),
		s.Top(0), s.Bottom(0), s.Left(0), s.Right(0),
		s.Overflow(s.Clip),
		s.ZIndex(z),
	).PassThrough(true)

	ctrl := NewPanelReveal(host, open, stepOpts)

	visible := ui.NewMemo(func() bool { return ctrl.frame.Get().Visible })
	hidden := ui.NewMemo(func() bool { return !visible.Get() })

	host.Children(func() {
		probe := ui.Box().Style(
			s.Position(s.Absolute), s.Top(0), s.Left(0), s.Width(1), s.Height(1),
		).PassThrough(true).IgnoreInput(true).AccessHidden(true)
		ctrl.WatchDisabled(probe)

		layerAttrs := []s.Attr{s.Position(s.Absolute), s.MinWidth(0), s.MinHeight(0)}
		if o.EdgeFunc == nil && o.SizeFunc == nil {
			edge := normalizePanelEdge(o.Edge)
			layerAttrs = appendOverlayAnchorAttrs(layerAttrs, edge, o.Size)
		} else {
			type overlaySpec struct {
				edge PanelRevealEdge
				size float32
			}
			spec := ui.NewMemo(func() overlaySpec {
				// Subscribe to phaseSig so constant EdgeFunc/SizeFunc closures
				// still depend on a live signal.
				_ = ctrl.phaseSig.Get()
				return overlaySpec{edge: readEdge(), size: readSize()}
			})
			layerAttrs = append(layerAttrs,
				s.Top(func() s.Length {
					if spec.Get().edge == PanelEdgeBottom {
						return 0
					}
					return s.Px(0)
				}),
				s.Bottom(func() s.Length {
					if spec.Get().edge == PanelEdgeTop {
						return 0
					}
					return s.Px(0)
				}),
				s.Left(func() s.Length {
					if spec.Get().edge == PanelEdgeRight {
						return 0
					}
					return s.Px(0)
				}),
				s.Right(func() s.Length {
					if spec.Get().edge == PanelEdgeLeft {
						return 0
					}
					return s.Px(0)
				}),
				s.MaxWidth(func() s.Length {
					if isHorizontalEdge(spec.Get().edge) {
						return s.Percent(100)
					}
					return 0
				}),
				s.MaxHeight(func() s.Length {
					if !isHorizontalEdge(spec.Get().edge) {
						return s.Percent(100)
					}
					return 0
				}),
				s.Width(func() s.Length {
					sp := spec.Get()
					if isHorizontalEdge(sp.edge) && uimath.FinitePositive(sp.size) {
						return s.Px(sp.size)
					}
					return 0
				}),
				s.Height(func() s.Length {
					sp := spec.Get()
					if !isHorizontalEdge(sp.edge) && uimath.FinitePositive(sp.size) {
						return s.Px(sp.size)
					}
					return 0
				}),
			)
		}

		layer := ui.Box().Style(layerAttrs...).Hidden(hidden.Get)

		ctrl.ApplyOverlayPose(layer)
		ctrl.ApplyContent(layer)

		layer.Children(func() {
			mountContent := func() {
				contentAttrs := []s.Attr{s.MinWidth(0), s.MinHeight(0)}
				if o.EdgeFunc == nil && o.SizeFunc == nil {
					horiz := isHorizontalEdge(normalizePanelEdge(o.Edge))
					hasSize := uimath.FinitePositive(o.Size)
					if !horiz || hasSize {
						contentAttrs = append(contentAttrs, s.Width(s.Fill))
					} else {
						contentAttrs = append(contentAttrs, s.Width(s.Auto))
					}
					if horiz || hasSize {
						contentAttrs = append(contentAttrs, s.Height(s.Fill))
					} else {
						contentAttrs = append(contentAttrs, s.Height(s.Auto))
					}
				} else {
					contentAttrs = append(contentAttrs,
						s.Width(func() s.Length {
							_ = ctrl.phaseSig.Get()
							if !isHorizontalEdge(readEdge()) || uimath.FinitePositive(readSize()) {
								return s.Fill
							}
							return s.Auto
						}),
						s.Height(func() s.Length {
							_ = ctrl.phaseSig.Get()
							if isHorizontalEdge(readEdge()) || uimath.FinitePositive(readSize()) {
								return s.Fill
							}
							return s.Auto
						}),
					)
				}
				ui.Column().Style(contentAttrs...).Children(func() {
					if body != nil {
						body()
					}
				})
			}
			if o.UnmountOnClose {
				ui.Show(visible.Get, mountContent)
			} else {
				mountContent()
			}
		})
	})

	return host
}

func appendOverlayAnchorAttrs(attrs []s.Attr, edge PanelRevealEdge, size float32) []s.Attr {
	switch edge {
	case PanelEdgeLeft:
		attrs = append(attrs, s.Top(0), s.Bottom(0), s.Left(0), s.MaxWidth(s.Percent(100)))
	case PanelEdgeTop:
		attrs = append(attrs, s.Top(0), s.Left(0), s.Right(0), s.MaxHeight(s.Percent(100)))
	case PanelEdgeBottom:
		attrs = append(attrs, s.Bottom(0), s.Left(0), s.Right(0), s.MaxHeight(s.Percent(100)))
	default: // PanelEdgeRight
		attrs = append(attrs, s.Top(0), s.Bottom(0), s.Right(0), s.MaxWidth(s.Percent(100)))
	}
	if uimath.FinitePositive(size) {
		if isHorizontalEdge(edge) {
			attrs = append(attrs, s.Width(size))
		} else {
			attrs = append(attrs, s.Height(size))
		}
	}
	return attrs
}

func buildPushPanelReveal[V ui.BoolValue](
	open V,
	o PanelRevealOptions,
	stepOpts PanelRevealStepOptions,
	readEdge func() PanelRevealEdge,
	readSize func() float32,
	body func(),
) ui.Element {
	c := ui.Current()
	slot := ui.Box().Style(s.MinWidth(0), s.MinHeight(0), s.NoShrink(true))

	var (
		measuredW float32
		measuredH float32
		visibleOk bool
	)
	targetFor := func(edge PanelRevealEdge) (target float32, explicit bool) {
		sz := ui.Untrack(readSize)
		if uimath.FinitePositive(sz) {
			return sz, true
		}
		if isHorizontalEdge(edge) {
			return measuredW, false
		}
		return measuredH, false
	}

	ctrl := newPanelReveal(slot, open, panelRevealConfig{
		step: stepOpts,
		trustInView: func() bool {
			return visibleOk
		},
		coldSnap: func(opening bool, edge PanelRevealEdge) bool {
			if !opening {
				return false
			}
			target, explicit := targetFor(edge)
			return !explicit && target <= 0
		},
	})
	visibleOk = ctrl.lastOpen

	inView := slot.InView(ui.InViewOptions{})
	slotSize := slot.Size()

	// Record natural layout measurements only while settled open without an
	// explicit Size so animated or explicitly sized frames never clobber the
	// measured intrinsic extent.
	ui.Watch(slotSize.Get, func(sz ui.Size, _ ui.Size) {
		if !ctrl.alive {
			return
		}
		f := ui.Untrack(ctrl.frame.Get)
		if !f.Open || f.Active {
			return
		}
		if uimath.FinitePositive(ui.Untrack(readSize)) {
			return
		}
		if isHorizontalEdge(f.Edge) {
			if sz.Height > 0 {
				measuredW = sz.Width
			}
		} else {
			if sz.Width > 0 {
				measuredH = sz.Height
			}
		}
	})

	// Track whether the slot has reached a visible >=1 DIP box; once it does,
	// verify after that frame commits whether a hidden ancestor kept InView false.
	hasVisibleBox := ui.NewMemo(func() bool {
		f := ctrl.frame.Get()
		if !f.Visible {
			return false
		}
		if !f.Active {
			return true
		}
		target, _ := targetFor(f.Edge)
		return target > 0 && target*f.Progress >= 1
	})
	visWatchInit := false
	ui.Watch(hasVisibleBox.Get, func(vis, _ bool) {
		if !visWatchInit {
			visWatchInit = true
			return
		}
		if !ctrl.alive {
			return
		}
		visibleOk = vis
		if !vis {
			return
		}
		c.Post(func() {
			if !ctrl.alive {
				return
			}
			if !inView.Peek() && ctrl.active {
				ctrl.Snap()
			}
		})
	})

	visible := ui.NewMemo(func() bool { return ctrl.frame.Get().Visible })
	slotHidden := ui.NewMemo(func() bool {
		return !visible.Get() && !ctrl.disabledSig.Get()
	})
	layerHidden := ui.NewMemo(func() bool { return !visible.Get() })

	type pushLayoutState struct {
		visible  bool
		active   bool
		edge     PanelRevealEdge
		target   float32
		explicit bool
	}
	pushLayout := ui.NewMemo(func() pushLayoutState {
		ph := ctrl.phaseSig.Get()
		sz := readSize()
		var target float32
		explicit := uimath.FinitePositive(sz)
		if explicit {
			target = sz
		} else if isHorizontalEdge(ph.edge) {
			target = measuredW
		} else {
			target = measuredH
		}
		return pushLayoutState{
			visible:  ph.open || ph.active,
			active:   ph.active,
			edge:     ph.edge,
			target:   target,
			explicit: explicit,
		}
	})

	slot.Style(
		s.Width(func() s.Length {
			st := pushLayout.Get()
			if !isHorizontalEdge(st.edge) {
				return s.Fill
			}
			if !st.visible {
				return s.Px(0)
			}
			if st.active && st.target > 0 {
				return s.Px(st.target * ctrl.frame.Get().Progress)
			}
			if st.explicit {
				return s.Px(st.target)
			}
			return s.Auto
		}),
		s.Height(func() s.Length {
			st := pushLayout.Get()
			if isHorizontalEdge(st.edge) {
				return s.Fill
			}
			if !st.visible {
				return s.Px(0)
			}
			if st.active && st.target > 0 {
				return s.Px(st.target * ctrl.frame.Get().Progress)
			}
			if st.explicit {
				return s.Px(st.target)
			}
			return s.Auto
		}),
		s.Overflow(func() s.OverflowMode {
			st := pushLayout.Get()
			if st.visible && st.active && st.target > 0 {
				return s.Clip
			}
			return s.Visible
		}),
	).Hidden(slotHidden.Get)

	slot.Children(func() {
		probeAttrs := []s.Attr{s.Position(s.Absolute), s.Width(1), s.Height(1)}
		if o.EdgeFunc == nil {
			edge := normalizePanelEdge(o.Edge)
			if edge == PanelEdgeBottom {
				probeAttrs = append(probeAttrs, s.Bottom(0))
			} else {
				probeAttrs = append(probeAttrs, s.Top(0))
			}
			if edge == PanelEdgeRight {
				probeAttrs = append(probeAttrs, s.Right(0))
			} else {
				probeAttrs = append(probeAttrs, s.Left(0))
			}
		} else {
			probeAttrs = append(probeAttrs,
				s.Top(func() s.Length {
					if pushLayout.Get().edge == PanelEdgeBottom {
						return 0
					}
					return s.Px(0)
				}),
				s.Bottom(func() s.Length {
					if pushLayout.Get().edge == PanelEdgeBottom {
						return s.Px(0)
					}
					return 0
				}),
				s.Left(func() s.Length {
					if pushLayout.Get().edge == PanelEdgeRight {
						return 0
					}
					return s.Px(0)
				}),
				s.Right(func() s.Length {
					if pushLayout.Get().edge == PanelEdgeRight {
						return s.Px(0)
					}
					return 0
				}),
			)
		}
		probe := ui.Box().Style(probeAttrs...).PassThrough(true).IgnoreInput(true).AccessHidden(true)
		ctrl.WatchDisabled(probe)

		layer := ui.Box().Style(
			s.MinWidth(0), s.MinHeight(0),
			s.Position(func() s.PositionMode {
				st := pushLayout.Get()
				if st.visible && st.active && st.target > 0 {
					return s.Absolute
				}
				return s.Relative
			}),
			s.Top(func() s.Length {
				st := pushLayout.Get()
				if st.visible && st.active && st.target > 0 && st.edge != PanelEdgeTop {
					return s.Px(0)
				}
				return 0
			}),
			s.Bottom(func() s.Length {
				st := pushLayout.Get()
				if st.visible && st.active && st.target > 0 && st.edge != PanelEdgeBottom {
					return s.Px(0)
				}
				return 0
			}),
			s.Left(func() s.Length {
				st := pushLayout.Get()
				if st.visible && st.active && st.target > 0 && st.edge != PanelEdgeLeft {
					return s.Px(0)
				}
				return 0
			}),
			s.Right(func() s.Length {
				st := pushLayout.Get()
				if st.visible && st.active && st.target > 0 && st.edge != PanelEdgeRight {
					return s.Px(0)
				}
				return 0
			}),
			s.Width(func() s.Length {
				st := pushLayout.Get()
				if st.visible && st.active && st.target > 0 {
					if isHorizontalEdge(st.edge) {
						return s.Px(st.target)
					}
					return 0
				}
				if st.explicit || !isHorizontalEdge(st.edge) {
					return s.Fill
				}
				return s.Auto
			}),
			s.Height(func() s.Length {
				st := pushLayout.Get()
				if st.visible && st.active && st.target > 0 {
					if !isHorizontalEdge(st.edge) {
						return s.Px(st.target)
					}
					return 0
				}
				if st.explicit || isHorizontalEdge(st.edge) {
					return s.Fill
				}
				return s.Auto
			}),
		).Hidden(layerHidden.Get)

		ctrl.ApplyContent(layer)

		layer.Children(func() {
			mountContent := func() {
				ui.Column().Style(
					s.MinWidth(0), s.MinHeight(0),
					s.Width(func() s.Length {
						st := pushLayout.Get()
						if st.explicit || (st.active && st.target > 0) || !isHorizontalEdge(st.edge) {
							return s.Fill
						}
						return s.Auto
					}),
					s.Height(func() s.Length {
						st := pushLayout.Get()
						if st.explicit || (st.active && st.target > 0) || isHorizontalEdge(st.edge) {
							return s.Fill
						}
						return s.Auto
					}),
				).Children(func() {
					if body != nil {
						body()
					}
				})
			}
			if o.UnmountOnClose {
				ui.Show(visible.Get, mountContent)
			} else {
				mountContent()
			}
		})
	})

	return slot
}
