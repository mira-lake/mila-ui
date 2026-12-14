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
	c           *ui.Context
	alive       bool
	progress    *ui.Animated
	phase       panelPhase
	phaseVer    *ui.Signal[uint64]
	frame       frameReader
	closing     *ui.Memo[bool]
	disableTick *ui.Signal[int]
	disabledSig *ui.Signal[bool]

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

type frameReader struct{ memo *ui.Memo[*PanelRevealFrame] }

// Get reads the current frame and subscribes the caller to its updates.
func (r frameReader) Get() PanelRevealFrame { return *r.memo.Get() }

// Peek reads the current frame without subscribing.
func (r frameReader) Peek() PanelRevealFrame { return *r.memo.Peek() }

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
	ctrl.active = false
	ctrl.lastOpen = open
	ctrl.progress.Jump(target)
	ctrl.setPhase(panelPhase{open: open, active: false, edge: ctrl.edge})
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
// layer ignores pointer, scroll, and keyboard input, drops keyboard focus,
// and hides descendants from assistive technology without overwriting caller
// Disabled bindings. Opacity and blur update at paint time without layout
// passes.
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
	read, _, initial := readers.Bool(open)
	return newPanelReveal(host, read, initial, panelRevealConfig{step: o, trustInView: readers.True})
}

func newPanelReveal(host ui.Element, readOpen func() bool, initOpen bool, cfg panelRevealConfig) *PanelRevealController {
	c := ui.Current()
	o := cfg.step
	edge := normalizePanelEdge(o.Edge)
	maxBlur := panelBlurSigma(o.Blur, o.DisableBlur)

	reduced := Reduced(false)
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

	hostSuppressedInit := ui.Untrack(func() bool {
		return reduced.Get() || winHidden.Get() || !winActive.Get()
	})

	ctrl := &PanelRevealController{
		c:             c,
		alive:         true,
		progress:      ui.NewAnimated(initTarget, ui.Animation{Duration: openDur, Ease: panelRevealEase}),
		phase:         panelPhase{open: initOpen, active: false, edge: edge},
		phaseVer:      ui.NewSignal[uint64](0).OwnedWrite(),
		disableTick:   ui.NewSignal(0).OwnedWrite(),
		disabledSig:   ui.NewSignal(false).OwnedWrite(),
		lastOpen:      initOpen,
		edge:          edge,
		wasSuppressed: hostSuppressedInit,
		readOpen:      readOpen,
	}

	ctrl.frame.memo = ui.NewMemoFunc(func() *PanelRevealFrame {
		_ = ctrl.phaseVer.Get()
		ph := ctrl.phase
		if !ph.active {
			return new(computePanelFrame(ph, 0, 0))
		}
		return new(computePanelFrame(ph, ctrl.progress.Get(), maxBlur))
	}, func(a, b *PanelRevealFrame) bool { return *a == *b })
	ctrl.closing = ui.NewMemo(func() bool {
		return ctrl.frame.Get().Closing
	})

	ui.OnCleanup(func() {
		ctrl.alive = false
		ctrl.progress.Stop()
	})

	watchInit := false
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
		return (uint64(uint32(ctrl.disableTick.Get())) << 8) | bits
	}, func(next, _ uint64) {
		if !watchInit {
			watchInit = true
			return
		}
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

		trust := cfg.trustInView == nil || cfg.trustInView()
		hostSuppressed := red || hid || !winAct || ctrl.hostDisabled
		suppressed := hostSuppressed || (trust && !iv)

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
				span:         max(dist*0.30, 0.08),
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
	read, _, initial := readers.Bool(open)
	return mountPanelReveal(read, initial, o, body)
}

func mountPanelReveal(open func() bool, initial bool, o PanelRevealOptions, body func()) ui.Element {
	mode := normalizePanelMode(o.Mode)
	edge := normalizePanelEdge(o.Edge)
	stepOpts := PanelRevealStepOptions{
		Edge:          edge,
		OpenDuration:  o.OpenDuration,
		CloseDuration: o.CloseDuration,
		Blur:          o.Blur,
		DisableBlur:   o.DisableBlur,
	}

	if mode == PanelRevealOverlay {
		return buildOverlayPanelReveal(open, initial, o, stepOpts, edge, body)
	}
	return buildPushPanelReveal(open, initial, o, stepOpts, edge, body)
}

func buildOverlayPanelReveal(
	open func() bool, initial bool,
	o PanelRevealOptions,
	stepOpts PanelRevealStepOptions,
	edge PanelRevealEdge,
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

	ctrl := newPanelReveal(host, open, initial, panelRevealConfig{step: stepOpts, trustInView: readers.True})

	visible := ui.NewMemo(func() bool { return ctrl.frame.Get().Visible })
	hidden := ui.NewMemo(func() bool { return !visible.Get() })

	host.Children(func() {
		probe := ui.Box().Style(
			s.Position(s.Absolute), s.Top(0), s.Left(0), s.Width(1), s.Height(1),
		).PassThrough(true).IgnoreInput(true).AccessHidden(true)
		ctrl.WatchDisabled(probe)

		layerAttrs := []s.Attr{s.Position(s.Absolute), s.MinWidth(0), s.MinHeight(0)}
		layerAttrs = appendOverlayAnchorAttrs(layerAttrs, edge, o.Size)

		layer := ui.Box().Style(layerAttrs...).Hidden(hidden.Get)

		ctrl.ApplyOverlayPose(layer)
		ctrl.ApplyContent(layer)

		layer.Children(func() {
			mountContent := func() {
				contentAttrs := []s.Attr{s.MinWidth(0), s.MinHeight(0)}
				horiz := isHorizontalEdge(edge)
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
				ui.Column().Style(contentAttrs...).Children(func() {
					if body != nil {
						body()
					}
				})
			}
			if o.UnmountOnClose {
				ui.Show(visible, mountContent)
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

func buildPushPanelReveal(
	open func() bool, initial bool,
	o PanelRevealOptions,
	stepOpts PanelRevealStepOptions,
	edge PanelRevealEdge,
	body func(),
) ui.Element {
	c := ui.Current()
	slot := ui.Box().Style(s.MinWidth(0), s.MinHeight(0), s.NoShrink(true))
	explicitSize := uimath.FinitePositive(o.Size)

	var (
		measuredW float32
		measuredH float32
		visibleOk bool
	)
	targetFor := func(edge PanelRevealEdge) (target float32, explicit bool) {
		if explicitSize {
			return o.Size, true
		}
		if isHorizontalEdge(edge) {
			return measuredW, false
		}
		return measuredH, false
	}

	ctrl := newPanelReveal(slot, open, initial, panelRevealConfig{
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
	readers.WatchUint64(func() uint64 {
		sz := slotSize.Get()
		return uint64(math.Float32bits(sz.Width))<<32 | uint64(math.Float32bits(sz.Height))
	}, func(packed, _ uint64) {
		if !ctrl.alive || explicitSize {
			return
		}
		f := ctrl.frame.Peek()
		if !f.Open || f.Active {
			return
		}
		w := math.Float32frombits(uint32(packed >> 32))
		h := math.Float32frombits(uint32(packed))
		if isHorizontalEdge(f.Edge) {
			if h > 0 {
				measuredW = w
			}
		} else {
			if w > 0 {
				measuredH = h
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
	pushLayout := ui.NewMemoFunc(func() *pushLayoutState {
		_ = ctrl.phaseVer.Get()
		ph := ctrl.phase
		var target float32
		if explicitSize {
			target = o.Size
		} else if isHorizontalEdge(ph.edge) {
			target = measuredW
		} else {
			target = measuredH
		}
		return &pushLayoutState{
			visible:  ph.open || ph.active,
			active:   ph.active,
			edge:     ph.edge,
			target:   target,
			explicit: explicitSize,
		}
	}, func(a, b *pushLayoutState) bool { return *a == *b })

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
		// Keep the paint probe at the exposed edge even as the slot shrinks.
		probeAnchor := func(edge PanelRevealEdge) s.Attr {
			x, y := s.Left(0), s.Top(0)
			if edge == PanelEdgeRight {
				x = s.Right(0)
			}
			if edge == PanelEdgeBottom {
				y = s.Bottom(0)
			}
			return s.Of(x, y)
		}
		anchor := probeAnchor(edge)
		probe := ui.Box().Style(s.Position(s.Absolute), s.Size(1), anchor).
			PassThrough(true).IgnoreInput(true).AccessHidden(true)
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
				ui.Show(visible, mountContent)
			} else {
				mountContent()
			}
		})
	})

	return slot
}
