package motion

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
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
	// UnmountOnClose unmounts body once the panel has settled closed instead of
	// retaining the hidden subtree. Leave false (default) to preserve scroll
	// positions, drafts, and native undo history across toggles.
	UnmountOnClose bool
	// ZIndex sets the stacking index of the overlay host in PanelRevealOverlay
	// mode (zero defaults to 2; ignored in PanelRevealPush mode).
	ZIndex int
}

// PanelRevealStepOptions configures an owner-scoped PanelRevealController
// created by NewPanelReveal.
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
	c             *ui.Context
	alive         bool
	progress      *ui.Animated
	phase         panelPhase
	phaseVer      *ui.Signal[uint64]
	frame         *ui.Memo[PanelRevealFrame]
	closing       *ui.Memo[bool]
	reconcileTick *ui.Signal[int]
	disabledSig   *ui.Signal[bool]

	hostDisabled  bool
	active        bool
	lastOpen      bool
	edge          PanelRevealEdge
	wasSuppressed bool
	readOpen      func() bool
}

func (ctrl *PanelRevealController) setPhase(ph panelPhase) {
	ctrl.phase = ph
	ctrl.phaseVer.Set(ctrl.phaseVer.Peek() + 1)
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
	var open bool
	readers.Untrack(func() { open = ctrl.readOpen() })
	target := float32(0)
	if open {
		target = 1
	}
	changed := ctrl.lastOpen != open
	ctrl.active = false
	ctrl.lastOpen = open
	ctrl.progress.Jump(target)
	ctrl.setPhase(panelPhase{open: open, edge: ctrl.edge})
	if changed && ctrl.alive {
		// The host can restore the previous input in this same event.
		ctrl.reconcileTick.Set(ctrl.reconcileTick.Peek() + 1)
	}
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
	var pending, bumpTick bool
	flush := func() {
		pending = false
		tick := bumpTick
		bumpTick = false
		if !ctrl.alive {
			return
		}
		d := ctrl.hostDisabled
		changed := ctrl.disabledSig.Peek() != d
		if changed {
			ctrl.disabledSig.Set(d)
		}
		if tick || (!d && changed) {
			ctrl.reconcileTick.Set(ctrl.reconcileTick.Peek() + 1)
		}
	}
	mountDisabledProbe(probe, func(d bool) {
		if !ctrl.alive {
			return
		}
		ctrl.hostDisabled = d
		if d && ctrl.active {
			bumpTick = true
		}
		if d != ctrl.disabledSig.Peek() || bumpTick {
			if !pending {
				pending = true
				ctrl.c.Post(flush)
			}
		}
	})
}

// ApplyContent binds reactive reveal opacity, Gaussian blur, and closing
// inertness to layer and returns layer for chaining. While Closing is true,
// layer ignores pointer, scroll, and keyboard input, drops keyboard focus,
// and hides descendants from assistive technology without overwriting caller
// Disabled bindings. Bind Hidden to !Frame().Get().Visible when the layer
// should stay inert after closing. For press cancellation, use a dedicated
// wrapper outside the disabled probe's ancestry:
//
//	ctrl.ApplyContent(layer).
//		Hidden(func() bool { return !ctrl.Frame().Get().Visible }).
//		Disabled(func() bool { return !ctrl.Frame().Get().Open }).
//		DimDisabled(false)
func (ctrl *PanelRevealController) ApplyContent(layer ui.Element) ui.Element {
	if ctrl == nil || !layer.Valid() {
		return layer
	}
	layer.IgnoreInput(ctrl.closing.Get).AccessHidden(ctrl.closing.Get)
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
	read, _, initial := readers.Bool(open)
	return newPanelReveal(host, read, initial, panelRevealConfig{step: o, trustInView: readers.True})
}

func newPanelReveal(host ui.Element, readOpen func() bool, initOpen bool, cfg panelRevealConfig) *PanelRevealController {
	c := ui.Current()
	o := cfg.step
	edge := normalizePanelEdge(o.Edge)
	maxBlur := panelBlurSigma(o.Blur, o.DisableBlur)

	reduced := Reduced()
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()

	var inView ui.Reader[bool]
	if host.Valid() {
		inView = host.InView(ui.InViewOptions{})
	} else {
		inView = ui.NewSignal(true)
	}

	initTarget := float32(0)
	if initOpen {
		initTarget = 1
	}

	openDur := panelOpenDuration(o.OpenDuration)
	closeDur := panelCloseDuration(o.CloseDuration)

	ctrl := &PanelRevealController{
		c:             c,
		alive:         true,
		progress:      ui.NewAnimated(initTarget, ui.Animation{Duration: openDur, Ease: panelRevealEase}),
		phase:         panelPhase{open: initOpen, active: false, edge: edge},
		phaseVer:      ui.NewSignal[uint64](0).OwnedWrite(),
		reconcileTick: ui.NewSignal(0).OwnedWrite(),
		disabledSig:   ui.NewSignal(false).OwnedWrite(),
		lastOpen:      initOpen,
		edge:          edge,
		readOpen:      readOpen,
	}

	var lastProgress float32
	ctrl.frame = ui.NewMemo(func() PanelRevealFrame {
		_ = ctrl.phaseVer.Get()
		ph := ctrl.phase
		if !ph.active {
			return computePanelFrame(ph, 0, 0)
		}
		// Jump publishes its value before stopping the animation. Keep the
		// last frame until Snap publishes its phase so observers can restart it.
		if ctrl.active {
			lastProgress = ctrl.progress.Get()
		}
		return computePanelFrame(ph, lastProgress, maxBlur)
	})
	ctrl.closing = ui.NewMemo(func() bool {
		return ctrl.frame.Get().Closing
	})

	ui.OnCleanup(func() {
		ctrl.alive = false
		ctrl.progress.Stop()
	})

	mounted, watchInit := false, false
	readers.WatchUint64(func() uint64 {
		var bits uint64
		if readOpen() {
			bits |= 1 << 0
		}
		if reduced.Get() {
			bits |= 1 << 1
		}
		if winHidden.Get() {
			bits |= 1 << 2
		}
		if winActive.Get() {
			bits |= 1 << 3
		}
		if inView.Get() {
			bits |= 1 << 4
		}
		return (uint64(uint32(ctrl.reconcileTick.Get())) << 8) | bits
	}, func(next, _ uint64) {
		if !ctrl.alive {
			return
		}
		openNow := next&(1<<0) != 0
		red := next&(1<<1) != 0
		hid := next&(1<<2) != 0
		winAct := next&(1<<3) != 0
		iv := next&(1<<4) != 0

		target := float32(0)
		if openNow {
			target = 1
		}

		// InView is provisional during registration. A suspended first sample
		// can arrive after layout and must establish the current suppression.
		trust := mounted && (cfg.trustInView == nil || cfg.trustInView())
		suppressed := red || hid || !winAct || ctrl.hostDisabled || (trust && !iv)
		if !watchInit {
			watchInit = true
			ctrl.wasSuppressed = suppressed
			if openNow != ctrl.lastOpen {
				ctrl.lastOpen = openNow
				ctrl.progress.Jump(target)
				ctrl.setPhase(panelPhase{open: openNow, edge: edge})
			}
			return
		}

		openChanged := openNow != ctrl.lastOpen
		resumedWithChange := ctrl.wasSuppressed && !suppressed && openChanged
		ctrl.wasSuppressed = suppressed

		coldSnap := openChanged && cfg.coldSnap != nil && cfg.coldSnap(openNow, edge)

		if suppressed || resumedWithChange || coldSnap {
			wasActive := ctrl.active
			ctrl.lastOpen = openNow
			ctrl.active = false
			if ctrl.progress.Peek() != target || !ui.Untrack(ctrl.progress.Settled) {
				ctrl.progress.Jump(target)
			}
			if wasActive || openChanged {
				ctrl.setPhase(panelPhase{open: openNow, active: false, edge: edge})
			}
			return
		}

		if !openChanged {
			return
		}

		wasActive := ctrl.active
		curP := uimath.Clamp01(ctrl.progress.Peek())
		dist := uimath.Abs32(target - curP)
		ctrl.lastOpen = openNow

		if dist <= 1e-4 {
			ctrl.active = false
			ctrl.progress.Jump(target)
			ctrl.setPhase(panelPhase{open: openNow, active: false, edge: edge})
			return
		}

		var rev panelReversal
		if wasActive {
			prevFrame := computePanelFrame(ctrl.phase, curP, maxBlur)
			rev = panelReversal{
				active:       true,
				startP:       curP,
				startOpacity: prevFrame.Opacity,
				startBlur:    prevFrame.Blur,
				span:         min(dist, max(dist*0.30, 0.08)),
			}
		}

		baseDur := closeDur
		if openNow {
			baseDur = openDur
		}
		dur := panelScaledDuration(baseDur, dist)
		ctrl.active = true
		ctrl.progress.Animate(target, ui.Animation{Duration: dur, Ease: panelRevealEase})
		if ui.Untrack(ctrl.progress.Settled) {
			ctrl.active = false
			ctrl.setPhase(panelPhase{open: openNow, active: false, edge: edge})
			return
		}
		ctrl.setPhase(panelPhase{
			open:   openNow,
			active: true,
			edge:   edge,
			rev:    rev,
		})
	})
	mounted = true

	ui.Watch(ctrl.progress.Settled, func(settled, _ bool) {
		if !ctrl.alive || !settled || !ctrl.active {
			return
		}
		ctrl.active = false
		ctrl.setPhase(panelPhase{
			open:   ctrl.lastOpen,
			active: false,
			edge:   edge,
		})
	})

	return ctrl
}
