package overlay

import (
	"reflect"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
)

const (
	// defaultTooltipDelay is the native 600 ms cold dwell when TooltipDelay is unset.
	defaultTooltipDelay = 3 * time.Second / 5

	// HoverOpenFloor keeps scaled pointer-enterable overlays above half their default dwell.
	HoverOpenFloor = HoverOpenDelay / 2

	// HoverPreviewFloor allows lightweight previews to open twice as fast as pointer-enterable overlays.
	HoverPreviewFloor = HoverOpenFloor / 2

	// HoverSlowOpenFloor keeps scaled heavy intelligence hover cards above their 180ms anti-flicker dwell floor.
	HoverSlowOpenFloor = HoverOpenDelay + HoverPreviewFloor/2

	// HoverOpenDelay is the cold-hover dwell before opening a pointer-enterable
	// hover overlay (HoverCard, QuotaPool rail popover, hover-triggered Menu).
	HoverOpenDelay = 160 * time.Millisecond

	// HoverSlowOpenDelay is the deliberate cold-hover dwell before opening a
	// heavy intelligence hover card (such as dense navigation session or
	// worktree detail cards) so rapid pointer sweeps never trigger accidental
	// overlays.
	HoverSlowOpenDelay = 380 * time.Millisecond

	// HoverSlowWarmDelay is the calm warm-handoff debounce when moving across
	// sibling triggers after a heavy intelligence hover card is already open.
	HoverSlowWarmDelay = 80 * time.Millisecond

	// HoverWarmWindow is how long sibling triggers stay warm after a hover
	// overlay closes so subsequent hovers switch without repeating cold dwell.
	HoverWarmWindow = 320 * time.Millisecond

	// HoverWarmEnterDuration is the entrance fade duration when opening a
	// hover overlay inside an active warm window.
	HoverWarmEnterDuration = 110 * time.Millisecond

	// HoverSwapDuration is the rapid cross-handoff duration when switching
	// directly between two active sibling hover overlays.
	HoverSwapDuration = 85 * time.Millisecond

	// HoverPanelCloseDelay is the pointer-leave grace for hover overlays whose
	// floating panel can receive the pointer across a trigger-to-panel gap
	// (HoverCard, QuotaPool DetailCard, hover-triggered Menu).
	HoverPanelCloseDelay = 150 * time.Millisecond

	// HoverPreviewCloseDelay is the pointer-leave grace for read-only,
	// pass-through hover previews (MessageNavigation rail preview, Composer
	// orchestration preview lens, ActivityHeatmap cell readout). It bridges
	// narrow gaps between adjacent triggers and brief edge jitter while
	// dismissing crisply once the pointer leaves.
	HoverPreviewCloseDelay = 80 * time.Millisecond

	// ExitDuration is the shared dismissal transition duration for floating
	// overlays (HoverCard, QuotaPool, MessageNavigation, Composer preview,
	// FloatingPanel, Filter, ColorPicker, ActivityHeatmap readout, Notification).
	ExitDuration = 110 * time.Millisecond

	// ActionRevealDuration is the calm opacity transition for hover/focus-revealed
	// row and header actions (ExpandableCard, List Row, TaskMonitor, NotificationCenter).
	// Matches theme.DurationFast.
	ActionRevealDuration = 120 * time.Millisecond

	// HoldConfirmDuration is the standard continuous press duration for
	// destructive hold-to-confirm menu and action items (600 ms).
	HoldConfirmDuration = 600 * time.Millisecond
)

// EnterEase is the shared deceleration curve for floating overlay and toast
// entrances (HoverCard, Notification). It starts responsive on the first frame
// and settles calmly without overshoot.
var EnterEase = ui.CubicBezier(0.22, 1, 0.36, 1)

// NumericPillTransition animates the width and position of compact numeric badges.
var NumericPillTransition = ui.Animation{Spring: ui.SpringOptions{Duration: 240 * time.Millisecond, Bounce: .14}}

// HoverDwellOptions configures anchor verification for HoverDwell.StartOnWith
// and HoverDwell.ConfirmAnchorWith.
type HoverDwellOptions struct {
	// Disabled optionally provides a synchronous effective-disabled reader.
	// Required for leaf anchors (such as ui.Text) that cannot host an inert
	// child paint probe; without it, leaf anchors fail closed. Also recommended
	// on container anchors so same-event ancestor disable cancels synchronously.
	Disabled ui.Reader[bool]
}

type dwellWatchState struct {
	anchor   ui.Element
	disabled ui.Reader[bool]
	gen      uint64
}

// HoverDwell tracks a bounded cold-open pointer dwell countdown so hover
// overlays share one deadline scheduling, cancellation, and anchor-confirmation
// rule while keeping warm-window, dismissal, and keyboard-claim policy in each
// caller. The zero value is inactive and ready to use; NewHoverDwell also
// binds automatic Reset and reactive offscreen/hide/disable cancellation to the
// active reactive owner's lifetime.
type HoverDwell struct {
	since         time.Time
	gen           uint64
	confirming    bool
	suppressed    bool
	seenInView    bool
	cancelTimer   func()
	confirmLoop   *ui.FrameLoop
	unlistenProbe func()
	watchSig      *ui.Signal[dwellWatchState]
}

// NewHoverDwell constructs a HoverDwell whose active timers, frame confirmation
// loops, and probes are canceled automatically on unmount or when the observed
// anchor becomes hidden, offscreen, disabled, or unmounted before deadline.
func NewHoverDwell() *HoverDwell {
	c := ui.Current()
	hidden := c.WindowHidden()
	d := &HoverDwell{
		watchSig: ui.NewSignalFunc(dwellWatchState{}, func(a, b dwellWatchState) bool {
			return a.gen == b.gen && a.anchor == b.anchor
		}),
	}
	ui.Watch(func() bool {
		st := d.watchSig.Get()
		hid := hidden.Get()
		if st.gen == 0 {
			return true
		}
		if hid || !st.anchor.Valid() {
			return false
		}
		if !isNilReader(st.disabled) && st.disabled.Get() {
			return false
		}
		if life := lookupAnchorLifecycle(c, st.anchor); life != nil && !life.Get() {
			return false
		}
		iv := st.anchor.InView(ui.InViewOptions{}).Get()
		if iv {
			d.seenInView = true
		}
		if d.seenInView && !iv {
			return false
		}
		return true
	}, func(ok, _ bool) {
		if !ok && d.watchSig.Peek().gen != 0 && d.Active() {
			d.cancelAsSuppressed()
		}
	})
	ui.OnCleanup(d.Reset)
	return d
}

// Active reports whether a hover-open dwell countdown or committed-anchor
// confirmation is currently running.
func (d *HoverDwell) Active() bool {
	return d != nil && (!d.since.IsZero() || d.confirming || d.cancelTimer != nil || d.confirmLoop != nil)
}

func (d *HoverDwell) stopTimers() {
	if d.cancelTimer != nil {
		d.cancelTimer()
		d.cancelTimer = nil
	}
	if d.confirmLoop != nil {
		d.confirmLoop.Stop()
		d.confirmLoop = nil
	}
	if d.unlistenProbe != nil {
		d.unlistenProbe()
		d.unlistenProbe = nil
	}
	if d.watchSig != nil && d.watchSig.Peek().gen != 0 {
		d.watchSig.Set(dwellWatchState{})
	}
	d.seenInView = false
}

func (d *HoverDwell) cancelAsSuppressed() {
	d.gen++
	d.stopTimers()
	d.since = time.Time{}
	d.confirming = false
	d.suppressed = true
}

// Reset cancels any pending hover-open dwell countdown, timer, frame
// confirmation, and probe, and clears any suppression latch.
func (d *HoverDwell) Reset() {
	if d == nil {
		return
	}
	d.gen++
	d.stopTimers()
	d.since = time.Time{}
	d.confirming = false
	d.suppressed = false
}

// Close cancels any active dwell timer, frame confirmation, or probe.
func (d *HoverDwell) Close() {
	d.Reset()
}

// Ready synchronously advances a pure time-based dwell countdown of duration
// delay at now without scheduling window timers. It returns true once delay has
// elapsed (or delay <= 0), resetting the countdown so the caller can open
// cleanly.
func (d *HoverDwell) Ready(now time.Time, delay time.Duration) bool {
	if d == nil {
		return true
	}
	if d.suppressed {
		return false
	}
	if delay <= 0 {
		d.since = time.Time{}
		return true
	}
	if d.since.IsZero() {
		d.since = now
	}
	if now.Sub(d.since) < delay {
		return false
	}
	d.since = time.Time{}
	return true
}

// Start begins a timer-driven dwell countdown of duration delay and invokes
// onReady once delay elapses. If delay <= 0, onReady runs immediately and Start
// returns true. While a countdown is already active, Start preserves its
// existing deadline and returns false. Calling Reset cancels the timer cleanly
// with zero spurious wakeups. Interactive hover dwell is never collapsed to
// zero by ReduceMotion.
func (d *HoverDwell) Start(delay time.Duration, onReady func()) bool {
	if d == nil {
		if onReady != nil {
			onReady()
		}
		return true
	}
	if d.suppressed {
		return false
	}
	if delay <= 0 {
		d.gen++
		d.stopTimers()
		d.since = time.Time{}
		d.confirming = false
		if onReady != nil {
			onReady()
		}
		return true
	}
	if d.Active() {
		return false
	}
	c := ui.Current()
	d.gen++
	myGen := d.gen
	d.since = c.Now()
	d.cancelTimer = c.After(delay, func() {
		if d.gen != myGen || d.suppressed {
			return
		}
		d.cancelTimer = nil
		d.since = time.Time{}
		if onReady != nil {
			onReady()
		}
	})
	return false
}

// StartOn begins a dwell countdown of duration delay and confirms via a
// completed paint frame that anchor remains mounted, visible, and enabled
// before invoking onReady. Container anchors automatically probe ancestor
// Disabled state; leaf anchors (such as ui.Text) require StartOnWith and an
// explicit Disabled reader and otherwise fail closed.
func (d *HoverDwell) StartOn(anchor ui.Element, delay time.Duration, onReady func()) bool {
	return d.StartOnWith(anchor, delay, HoverDwellOptions{}, onReady)
}

// StartOnWith begins a dwell countdown of duration delay with explicit
// HoverDwellOptions and cancels pending timers immediately if anchor hides,
// scrolls offscreen, unmounts, or becomes disabled before the deadline.
func (d *HoverDwell) StartOnWith(anchor ui.Element, delay time.Duration, opts HoverDwellOptions, onReady func()) bool {
	if d == nil {
		if onReady != nil {
			onReady()
		}
		return true
	}
	if d.suppressed {
		return false
	}
	if !anchor.Valid() {
		d.Reset()
		return false
	}
	c := ui.Current()
	if c.WindowHidden().Peek() {
		d.Reset()
		return false
	}
	if !isNilReader(opts.Disabled) && opts.Disabled.Peek() {
		d.cancelAsSuppressed()
		return false
	}
	if life := lookupAnchorLifecycle(c, anchor); life != nil && !life.Peek() {
		d.cancelAsSuppressed()
		return false
	}
	if d.Active() {
		return false
	}

	probe := ensureAnchorProbe(c, anchor)
	// Fail closed on leaf anchors that cannot host a child probe unless an
	// explicit effective Disabled reader was supplied.
	if probe == nil && isNilReader(opts.Disabled) {
		d.cancelAsSuppressed()
		return false
	}
	if probe != nil && probe.painted && probe.disabled {
		d.cancelAsSuppressed()
		return false
	}

	if delay <= 0 {
		return d.ConfirmAnchorWith(anchor, opts, onReady)
	}

	d.gen++
	myGen := d.gen
	d.since = c.Now()
	d.seenInView = anchor.InView(ui.InViewOptions{}).Peek()

	if probe != nil {
		d.unlistenProbe = probe.listen(c, func(disabled bool) {
			if d.gen != myGen || d.confirming {
				return
			}
			if disabled {
				c.Post(func() {
					if d.gen == myGen && !d.confirming {
						d.cancelAsSuppressed()
					}
				})
			}
		})
	}
	if d.watchSig != nil {
		st := dwellWatchState{
			anchor:   anchor,
			disabled: opts.Disabled,
			gen:      myGen,
		}
		c.Post(func() {
			if d.gen != myGen || d.suppressed || d.confirming {
				return
			}
			d.watchSig.Set(st)
		})
	}

	d.cancelTimer = c.After(delay, func() {
		if d.gen != myGen || d.suppressed {
			return
		}
		d.cancelTimer = nil
		d.since = time.Time{}
		d.ConfirmAnchorWith(anchor, opts, onReady)
	})
	return false
}

// ConfirmAnchor verifies via a completed display frame that anchor remains
// mounted, enabled (including ancestors), and painted in view before invoking
// onReady. Container anchors sample ancestor Disabled via an inert paint probe;
// leaf anchors without a probe require ConfirmAnchorWith and a non-nil Disabled
// reader and otherwise fail closed.
func (d *HoverDwell) ConfirmAnchor(anchor ui.Element, onReady func()) bool {
	return d.ConfirmAnchorWith(anchor, HoverDwellOptions{}, onReady)
}

// ConfirmAnchorWith performs frame-gated anchor confirmation with opts.
// Confirmation waits for the next layout/paint frame to complete rather than
// racing against a wall-clock timeout, so 60 Hz display refresh intervals never
// falsely suppress visible anchors.
func (d *HoverDwell) ConfirmAnchorWith(anchor ui.Element, opts HoverDwellOptions, onReady func()) bool {
	if d == nil {
		if onReady != nil {
			onReady()
		}
		return true
	}
	if d.suppressed {
		return false
	}
	if !anchor.Valid() {
		d.Reset()
		return false
	}
	c := ui.Current()
	if c.WindowHidden().Peek() {
		d.Reset()
		return false
	}
	if !isNilReader(opts.Disabled) && opts.Disabled.Peek() {
		d.cancelAsSuppressed()
		return false
	}
	if life := lookupAnchorLifecycle(c, anchor); life != nil && !life.Peek() {
		d.cancelAsSuppressed()
		return false
	}
	if d.confirming {
		return false
	}

	d.stopTimers()
	d.since = time.Time{}
	d.confirming = true
	d.gen++
	myGen := d.gen

	probe := ensureAnchorProbe(c, anchor)
	if probe == nil {
		// Leaf anchor: fail closed unless the caller supplies an effective
		// Disabled reader so disabled containers cannot open hover previews.
		if isNilReader(opts.Disabled) {
			d.cancelAsSuppressed()
			return false
		}
		inView := anchor.InView(ui.InViewOptions{})
		// Mark anchor dirty so the next frame does not short-circuit before
		// afterFrame updates InView on a freshly created watcher.
		anchor.Repaint()
		step := 0
		var loop *ui.FrameLoop
		loop = ui.OnFrame(func(_ ui.Frame) bool {
			if d.gen != myGen || !d.confirming {
				if d.confirmLoop == loop {
					d.confirmLoop = nil
				}
				return false
			}
			if step == 0 {
				step = 1
				// Wait for one full layout/paint/checkInView pass to finish.
				return true
			}
			if d.confirmLoop == loop {
				d.confirmLoop = nil
			}
			d.stopTimers()
			d.confirming = false
			if anchor.Valid() && !c.WindowHidden().Peek() && !opts.Disabled.Peek() && inView.Peek() {
				if life := lookupAnchorLifecycle(c, anchor); life == nil || life.Peek() {
					if onReady != nil {
						onReady()
					}
					return false
				}
			}
			d.suppressed = true
			return false
		})
		d.confirmLoop = loop
		return false
	}

	d.unlistenProbe = probe.listen(c, func(disabled bool) {
		if d.gen != myGen || !d.confirming {
			return
		}
		d.stopTimers()
		d.confirming = false
		if disabled || !anchor.Valid() || c.WindowHidden().Peek() || (!isNilReader(opts.Disabled) && opts.Disabled.Peek()) {
			d.suppressed = true
			return
		}
		if life := lookupAnchorLifecycle(c, anchor); life != nil && !life.Peek() {
			d.suppressed = true
			return
		}
		c.Post(func() {
			if d.gen != myGen || d.suppressed {
				return
			}
			if !anchor.Valid() || c.WindowHidden().Peek() || probe.disabled || (!isNilReader(opts.Disabled) && opts.Disabled.Peek()) {
				d.suppressed = true
				return
			}
			if life := lookupAnchorLifecycle(c, anchor); life != nil && !life.Peek() {
				d.suppressed = true
				return
			}
			if onReady != nil {
				onReady()
			}
		})
	})

	probe.repaint()
	step := 0
	var loop *ui.FrameLoop
	loop = ui.OnFrame(func(_ ui.Frame) bool {
		if d.gen != myGen || !d.confirming {
			if d.confirmLoop == loop {
				d.confirmLoop = nil
			}
			return false
		}
		if step == 0 {
			step = 1
			// Ensure the probe paints during this frame; if it is visible and
			// enabled, probe.listen fires during paint and stops this loop.
			probe.repaint()
			return true
		}
		// Reaching the next frame without probe.Draw running means anchor did
		// not paint (hidden, clipped, offscreen, or removed).
		if d.confirmLoop == loop {
			d.confirmLoop = nil
		}
		d.cancelAsSuppressed()
		return false
	})
	d.confirmLoop = loop
	return false
}

// ActionRevealOptions configures calm opacity-based reveal of a retained action
// slot on host hover or keyboard focus without shifting layout geometry.
type ActionRevealOptions struct {
	// Revealed forces the action slot visible (for example, when a roving
	// parent list highlights the row for keyboard access).
	Revealed bool
	// RevealedReader optionally overrides Revealed reactively.
	RevealedReader ui.Reader[bool]
	// HoverHub optionally supplies shared host hover events from a non-clobbering
	// HoverHub (mounted via hub.Wrap or explicitly wired to host.OnHover).
	HoverHub *HoverHub
	// HoveredReader optionally supplies host hover state directly without
	// touching host.OnHover; takes precedence over HoverHub when non-nil.
	HoveredReader ui.Reader[bool]
	// Disabled suppresses reveal explicitly. Ancestor disabled states on host
	// and actions are also observed automatically.
	Disabled bool
	// DisabledReader optionally overrides Disabled reactively.
	DisabledReader ui.Reader[bool]
	// IgnoreInputWhenHidden makes concealed actions inert to pointer and Tab
	// input until revealed (used when an enclosing roving list owns keyboard
	// entry and reveals only the active row's actions). Leave false when the
	// actions themselves must remain directly reachable via Tab/Shift+Tab;
	// concealed slots still block direct unhovered pointer presses via a
	// non-focusable pointer shield.
	IgnoreInputWhenHidden bool
	// ReduceMotion disables the opacity fade in addition to window and system
	// ReduceMotion preferences.
	ReduceMotion bool
	// ReduceMotionReader optionally overrides ReduceMotion reactively.
	ReduceMotionReader ui.Reader[bool]
}

type actionRevealEnv struct {
	visible bool
	snap    bool
}

// ApplyActionReveal reveals actions with a calm paint-only opacity fade while
// host is hovered (via opts.HoverHub or opts.HoveredReader), has keyboard focus
// within, or Revealed is true. It never overwrites host.OnHover, preserves the
// action slot's layout geometry across hidden and revealed states, suppresses
// hover reveal under disabled ancestors, blocks direct unhovered pointer
// presses on concealed actions while retaining native Tab/Shift+Tab keyboard
// entry (unless opts.IgnoreInputWhenHidden is set), and snaps immediately when
// ReduceMotion, Disabled, WindowHidden, or offscreen (!actions.InView) applies.
// Returns a reactive reader of the current revealed state.
func ApplyActionReveal(host, actions ui.Element, opts ActionRevealOptions) ui.Reader[bool] {
	if !actions.Valid() {
		return ui.NewSignal(false)
	}
	c := ui.Current()
	hidden := c.WindowHidden()
	actionsInView := actions.InView(ui.InViewOptions{})
	reduced := reduceBoolReader(opts.ReduceMotion, opts.ReduceMotionReader)
	alive := true
	ui.OnCleanup(func() { alive = false })

	hostPaintDis := ui.NewSignal(false)
	actionsPaintDis := ui.NewSignal(false)

	var hostProbe, actionsProbe *anchorProbe
	if host.Valid() {
		hostProbe = ensureAnchorProbe(c, host)
		if hostProbe != nil {
			unlisten := hostProbe.listen(c, func(d bool) {
				if !alive || d == hostPaintDis.Peek() {
					return
				}
				c.Post(func() {
					if alive {
						hostPaintDis.Set(d)
					}
				})
			})
			ui.OnCleanup(unlisten)
		}
	}
	actionsProbe = ensureAnchorProbe(c, actions)
	if actionsProbe != nil {
		unlisten := actionsProbe.listen(c, func(d bool) {
			if !alive || d == actionsPaintDis.Peek() {
				return
			}
			c.Post(func() {
				if alive {
					actionsPaintDis.Set(d)
				}
			})
		})
		ui.OnCleanup(unlisten)
	}

	var hoveredReader ui.Reader[bool]
	if !isNilReader(opts.HoveredReader) {
		hoveredReader = opts.HoveredReader
	} else if opts.HoverHub != nil {
		var hoveredSig *ui.Signal[bool]
		initHovered, _ := opts.HoverHub.Subscribe(func(in bool) {
			if !alive {
				return
			}
			// Sync paint-sampled disabled state before publishing hover so a
			// disabled ancestor never flashes revealed on pointer enter.
			if hostProbe != nil && hostProbe.disabled != hostPaintDis.Peek() {
				hostPaintDis.Set(hostProbe.disabled)
			}
			if actionsProbe != nil && actionsProbe.disabled != actionsPaintDis.Peek() {
				actionsPaintDis.Set(actionsProbe.disabled)
			}
			hoveredSig.Set(in)
		})
		hoveredSig = ui.NewSignal(initHovered)
		hoveredReader = hoveredSig
	}

	visible := ui.NewMemo(func() bool {
		hDis := hostPaintDis.Get()
		aDis := actionsPaintDis.Get()
		optDis := readBoolOpt(opts.Disabled, opts.DisabledReader)
		rev := readBoolOpt(opts.Revealed, opts.RevealedReader)
		hov := false
		if hoveredReader != nil {
			hov = hoveredReader.Get()
		}
		foc := actions.FocusWithin()
		if host.Valid() {
			if host.FocusWithin() {
				foc = true
			}
		}
		dis := optDis || hDis || aDis
		return !dis && (rev || hov || foc)
	})

	initVisible := visible.Peek()
	initTarget := float32(0)
	if initVisible {
		initTarget = 1
	}
	opacityAnim := ui.NewAnimated(initTarget, ui.Animation{
		Duration: ActionRevealDuration,
		Ease:     ui.EaseOut,
	})
	actions.Style(ui.LiveOpacity(opacityAnim))

	var shieldHidden *ui.Signal[bool]
	if !opts.IgnoreInputWhenHidden {
		shieldHidden = ui.NewSignal(initVisible)
	}

	initialized := false
	ui.Watch(func() actionRevealEnv {
		vis := visible.Get()
		hid := hidden.Get()
		iv := actionsInView.Get()
		red := reduced.Get()
		hDis := hostPaintDis.Get()
		aDis := actionsPaintDis.Get()
		optDis := readBoolOpt(opts.Disabled, opts.DisabledReader)
		dis := optDis || hDis || aDis
		return actionRevealEnv{
			visible: vis,
			snap:    red || dis || hid || !iv,
		}
	}, func(next, _ actionRevealEnv) {
		target := float32(0)
		if next.visible {
			target = 1
		}
		if !initialized {
			initialized = true
			snapAnimated(opacityAnim, target)
			return
		}
		if shieldHidden != nil {
			if next.visible {
				// Defer dropping the pointer shield until the next event turn
				// so a same-turn unhovered pointer press cannot activate an
				// action before it has revealed, while hover-then-click works
				// normally once the host is hovered.
				c.Post(func() {
					if alive && visible.Peek() {
						shieldHidden.Set(true)
					}
				})
			} else {
				shieldHidden.Set(false)
			}
		}
		if next.snap {
			snapAnimated(opacityAnim, target)
			return
		}
		if opacityAnim.Target() != target || (ui.Untrack(opacityAnim.Settled) && opacityAnim.Peek() != target) {
			opacityAnim.Animate(target, ui.Animation{
				Duration: ActionRevealDuration,
				Ease:     ui.EaseOut,
			})
		}
	})

	if opts.IgnoreInputWhenHidden {
		actions.IgnoreInput(func() bool { return !visible.Get() })
	} else {
		actions.Children(func() {
			// Block direct unhovered pointer presses on the concealed slot
			// without excluding action controls from native Tab/Shift+Tab
			// focus traversal or interrupting hover propagation to host.
			ui.Box().
				Style(s.Position(s.Absolute), s.Insets(0), s.ZIndex(1)).
				OnPointer(func(ui.PointerEvent) {}).
				AccessHidden(true).
				Hidden(shieldHidden)
		})
	}
	return visible
}

func snapAnimated(x *ui.Animated, v float32) {
	if x == nil {
		return
	}
	if x.Peek() != v || !ui.Untrack(x.Settled) || x.Velocity() != 0 {
		x.Jump(v)
		x.Stop()
	}
}

// LeaveGrace tracks a bounded pointer-leave grace period so floating hover
// overlays share one deadline scheduling and expiration rule. The zero value
// is inactive and ready to use; NewLeaveGrace also registers automatic Reset
// on the active reactive owner's cleanup.
type LeaveGrace struct {
	since       time.Time
	gen         uint64
	cancelTimer func()
}

// NewLeaveGrace constructs a LeaveGrace whose active timer is automatically
// canceled when the current reactive owner unmounts.
func NewLeaveGrace() *LeaveGrace {
	g := &LeaveGrace{}
	ui.OnCleanup(g.Reset)
	return g
}

// Active reports whether a leave-grace countdown is currently running.
func (g *LeaveGrace) Active() bool {
	return g != nil && (!g.since.IsZero() || g.cancelTimer != nil)
}

// Reset cancels any pending leave-grace countdown and timer.
func (g *LeaveGrace) Reset() {
	if g == nil {
		return
	}
	g.gen++
	if g.cancelTimer != nil {
		g.cancelTimer()
		g.cancelTimer = nil
	}
	g.since = time.Time{}
}

// Close cancels any pending leave-grace countdown.
func (g *LeaveGrace) Close() {
	g.Reset()
}

// Start begins a timer-driven leave-grace countdown of duration delay and
// invokes onExpire once delay elapses. It returns true while the overlay should
// remain open and false if delay <= 0 (calling onExpire immediately). Calling
// Reset before expiry cancels the timer with zero spurious wakeups.
func (g *LeaveGrace) Start(delay time.Duration, onExpire func()) bool {
	if g == nil || delay <= 0 {
		g.Reset()
		if onExpire != nil {
			onExpire()
		}
		return false
	}
	if g.Active() {
		return true
	}
	c := ui.Current()
	g.gen++
	myGen := g.gen
	g.since = c.Now()
	g.cancelTimer = c.After(delay, func() {
		if g.gen != myGen {
			return
		}
		g.cancelTimer = nil
		g.since = time.Time{}
		if onExpire != nil {
			onExpire()
		}
	})
	return true
}

// Hold synchronously starts or advances a pure time-based grace countdown of
// duration delay at now without scheduling window timers. It returns true while
// the overlay should remain open, or resets and returns false once delay has
// elapsed (or delay <= 0).
func (g *LeaveGrace) Hold(now time.Time, delay time.Duration) bool {
	if g == nil || delay <= 0 {
		g.Reset()
		return false
	}
	if g.since.IsZero() {
		g.since = now
	}
	if now.Sub(g.since) < delay {
		return true
	}
	g.since = time.Time{}
	return false
}

// Expired reports whether an already-started grace countdown has reached or
// passed delay at now, without starting a new countdown or scheduling a timer.
func (g *LeaveGrace) Expired(now time.Time, delay time.Duration) bool {
	if g == nil || g.since.IsZero() {
		return false
	}
	if delay <= 0 {
		return true
	}
	return now.Sub(g.since) >= delay
}

// HoverDelay scales a default pointer dwell against the active window theme's
// native TooltipDelay.
func HoverDelay(base, floor time.Duration) time.Duration {
	return HoverDelayIn(ui.Current(), base, floor)
}

// HoverDelayIn reads the owning window even during overlay cleanup, when
// the caller may no longer have a current window.
func HoverDelayIn(c *ui.Context, base, floor time.Duration) time.Duration {
	return HoverDelayFor(c.Theme().TooltipDelay, base, floor)
}

// HoverDelayFor scales a default pointer dwell against a native tooltip delay
// without accessing a window context.
func HoverDelayFor(nativeDelay, base, floor time.Duration) time.Duration {
	if nativeDelay == 0 {
		return base
	}
	if nativeDelay < 0 {
		return floor
	}
	scale := min(2, max(.4, float64(nativeDelay)/float64(defaultTooltipDelay)))
	return max(floor, time.Duration(float64(base)*scale))
}

func isNilReader[T any](r ui.Reader[T]) bool {
	if r == nil {
		return true
	}
	switch x := any(r).(type) {
	case *ui.Signal[T]:
		return x == nil
	case *ui.Memo[T]:
		return x == nil
	case *ui.Async[T]:
		return x == nil
	}
	v := reflect.ValueOf(r)
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan:
		return v.IsNil()
	default:
		return false
	}
}

func readBoolOpt(fallback bool, r ui.Reader[bool]) bool {
	if !isNilReader(r) {
		return r.Get()
	}
	return fallback
}

func reduceBoolReader(static bool, r ui.Reader[bool]) ui.Reader[bool] {
	if static {
		return motion.Reduced(true)
	}
	if !isNilReader(r) {
		return motion.Reduced(r.Get)
	}
	return motion.Reduced(false)
}
