// Package hold provides deliberate hold-to-confirm gesture handling, damped
// retract tracking, and progress fill painting.
package hold

import (
	"math"
	"runtime"
	"slices"
	"sync"
	"time"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"

	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	// DefaultRetractBase is the minimum duration of a damped hold retract animation.
	DefaultRetractBase = 210 * time.Millisecond
	// DefaultRetractExtra is the additional retract duration scaled by reached progress.
	DefaultRetractExtra = 90 * time.Millisecond
)

func scaledRetractDuration(from float32, base, extra time.Duration) time.Duration {
	f := kernelbase.Clamp01(from)
	return base + time.Duration(float32(extra)*f)
}

// RetractSample evaluates the damped retract progress, fill opacity, and
// leading-edge opacity at normalized elapsed time t in [0, 1].
func RetractSample(from, t float32) (fraction, fillFade, edgeFade float32) {
	u := kernelbase.Clamp01(t)
	rem := 1 - u
	fraction = kernelbase.Clamp01(from) * rem * rem * (0.45 + 0.55*rem)
	fillFade = 1 - u*u
	edgeFade = rem * rem
	return fraction, fillFade, edgeFade
}

// RetractTracker manages the active -> damped retract -> idle lifecycle shared
// by HoldButton, Menu hold items, and UndoButton cancel drain.
type RetractTracker struct {
	active       bool
	start        time.Time
	duration     time.Duration
	retractStart time.Time
	retractDur   time.Duration
	retractFrom  float32
}

// TrackActive records an active progression window and cancels any prior retract.
func (r *RetractTracker) TrackActive(start time.Time, duration time.Duration) {
	r.active = true
	r.start = start
	r.duration = duration
	r.retractStart = time.Time{}
}

// Clear resets both active and retracting state immediately.
func (r *RetractTracker) Clear() {
	r.active = false
	r.retractStart = time.Time{}
}

// Sync transitions a previously active progression into a proportional damped
// retract when allow is true and cancelImmediate is false, or clears active
// retracting state once it completes or is disallowed. It returns true while a
// retract animation should continue painting.
func (r *RetractTracker) Sync(now time.Time, allow, cancelImmediate bool, baseDur, extraDur time.Duration) bool {
	if cancelImmediate || !allow {
		r.Clear()
		return false
	}
	if r.active {
		r.active = false
		if r.duration > 0 {
			if reached := kernelbase.Clamp01(float32(now.Sub(r.start)) / float32(r.duration)); reached > 0.01 {
				if dur := scaledRetractDuration(reached, baseDur, extraDur); dur > 0 {
					r.retractStart = now
					r.retractFrom = reached
					r.retractDur = dur
				} else {
					r.retractDur = 0
					r.retractFrom = 0
				}
			}
		}
	} else if !r.retractStart.IsZero() && now.Sub(r.retractStart) >= r.retractDur {
		r.retractStart = time.Time{}
	}
	return !r.retractStart.IsZero()
}

// RetractTiming returns the current retract window snapshot for paint closures.
func (r *RetractTracker) RetractTiming() (start time.Time, dur time.Duration, from float32) {
	return r.retractStart, r.retractDur, r.retractFrom
}

// Smoothstep evaluates the C1 cubic smoothstep polynomial on [0, 1].
func Smoothstep(u float32) float32 {
	x := kernelbase.Clamp01(u)
	return x * x * (3 - 2*x)
}

// FillCache keeps the feather stops for one progressing hold.
type FillCache struct {
	stops *[4]ui.GradientStop
}

func (cache *FillCache) featherStops(span float32, fill s.Color) []ui.GradientStop {
	if cache != nil && cache.stops != nil && cache.stops[0].At == 1-span && cache.stops[0].Color == fill {
		return cache.stops[:]
	}
	stops := &[4]ui.GradientStop{
		{At: 1 - span, Color: fill},
		{At: 1 - (2.0/3.0)*span, Color: scaleAlpha(fill, Smoothstep(2.0/3.0))},
		{At: 1 - (1.0/3.0)*span, Color: scaleAlpha(fill, Smoothstep(1.0/3.0))},
		{At: 1, Color: scaleAlpha(fill, 0)},
	}
	if cache != nil {
		cache.stops = stops
	}
	return stops[:]
}

// PaintFill paints a continuous subpixel left-to-right hold fill inside bounds
// clipped to radius. When feathered is true and ReduceMotion is off:
//   - with an explicit leading edge, the edge fades smoothly into and out of
//     the row boundaries and carries a tight 2-stop optical trailing sheen
//     directly behind it;
//   - without a leading edge, the wash advances with a 4-stop C1 smoothstep
//     feathered wave front in a single gradient op.
//
// An optional cache reuses stops for a progressing hold.
func PaintFill(p *ui.Painter, bounds ui.Rect, radius, fraction float32, fill, edge, edgeBack s.Color, showEdge, feathered bool, caches ...*FillCache) {
	if p == nil || !kernelbase.PosFinite32(fraction) ||
		!kernelbase.IsFinite32(bounds.X) || !kernelbase.IsFinite32(bounds.Y) ||
		!kernelbase.PosFinite32(bounds.W) || !kernelbase.PosFinite32(bounds.H) {
		return
	}
	radius = kernelbase.NonNegFinite32(radius)
	if p.ReduceMotion() {
		feathered = false
	}
	f := kernelbase.Clamp01(fraction)
	p.Clip(bounds, radius, func() {
		if f >= 1 && !showEdge {
			if fill.A > 0 {
				p.Fill(bounds, fill, 0)
			}
			return
		}
		if (!showEdge || edge.A == 0) && feathered && fill.A > 0 && f < 1 {
			feather := min(max(bounds.W*0.09, 6), 14)
			totalW := bounds.W + feather
			dx := -totalW * (1 - f)
			var cache *FillCache
			if len(caches) > 0 {
				cache = caches[0]
			}
			stops := cache.featherStops(feather/totalW, fill)
			p.Transform(ui.Translation(dx, 0), func() {
				p.FillGradient(
					ui.Rect{X: bounds.X, Y: bounds.Y, W: totalW, H: bounds.H},
					ui.LinearGradient{Angle: 90, Stops: stops},
					0,
				)
			})
			return
		}

		const edgeWidth = float32(2)
		edgeEnv := float32(1)
		if feathered && showEdge {
			edgeEnv = Smoothstep(f/0.04) * Smoothstep((1-f)/0.06)
		}
		paintedEdge := scaleAlpha(edge, edgeEnv)
		paintedBack := scaleAlpha(edgeBack, edgeEnv)

		dx := -bounds.W * (1 - f)
		// A fractional translation blurs the opaque progress edge after
		// the painter snaps the fill rectangles to device pixels.
		if showEdge && paintedEdge.A == 255 {
			if scale := p.Scale(); kernelbase.PosFinite32(scale) {
				dx = float32(math.Round(float64(dx*scale))) / scale
			}
		}
		p.Transform(ui.Translation(dx, 0), func() {
			if fill.A > 0 {
				fillRect := bounds
				if showEdge && paintedEdge.A == 255 && fillRect.W > 1 {
					fillRect.W -= 1
				}
				p.Fill(fillRect, fill, 0)
			}
			if showEdge && paintedEdge.A > 0 {
				edgeX := bounds.X + bounds.W - edgeWidth
				if feathered && fill.A > 0 && edgeBack.A == 0 {
					if sheenW := min(bounds.W*0.035, 8); sheenW >= 3 {
						sheenEnv := edgeEnv * min(f/0.10, 1)
						if sheenEnv > 0 {
							overlap := float32(0)
							if paintedEdge.A == 255 {
								overlap = 0.5
							}
							p.FillGradient(
								ui.Rect{X: edgeX - sheenW, Y: bounds.Y, W: sheenW + overlap, H: bounds.H},
								ui.LinearGradient{
									From:  scaleAlpha(edge, 0),
									To:    scaleAlpha(edge, 0.16*sheenEnv),
									Angle: 90,
								},
								0,
							)
						}
					}
				}
				if paintedBack.A > 0 {
					p.Fill(ui.Rect{X: edgeX - edgeWidth, Y: bounds.Y, W: edgeWidth, H: bounds.H}, paintedBack, 0)
				}
				p.Fill(ui.Rect{X: edgeX, Y: bounds.Y, W: edgeWidth, H: bounds.H}, paintedEdge, 0)
			}
		})
	})
}

func scaleAlpha(c s.Color, factor float32) s.Color {
	if factor <= 0 || c.A == 0 {
		return theme.WithAlpha8(c, 0)
	}
	if factor >= 1 {
		return c
	}
	a := uint8(min(max(math.Round(float64(c.A)*float64(factor)), 0), 255))
	return theme.WithAlpha8(c, a)
}

// Options configures a mounted hold-to-confirm gesture binding.
type Options struct {
	// PressGuard is a non-interactive leaf outside the hit path of every press.
	PressGuard ui.Element
	// KeyboardTarget optionally specifies the element that owns keyboard focus
	// while the hold item is active (for example, a menu panel). When zero,
	// keyboard input binds to the target element itself.
	KeyboardTarget ui.Element
	// Active optionally reports whether the hold target is currently eligible
	// (for example, item highlighted and menu panel focused). When nil,
	// eligibility tracks KeyboardTarget.Focused().
	Active func() bool
	// Duration returns the required continuous hold duration. Non-positive
	// values cancel any active hold and prevent confirmation.
	Duration func() time.Duration
	// Disabled optionally reports whether the target is explicitly disabled.
	// Ancestor disabled states are also tracked automatically at paint time.
	Disabled ui.Reader[bool]
	// CanAct checks eligibility at press and confirmation. Supply together
	// with TrackHold, which mounts a continuation predicate for each hold.
	CanAct    func() bool
	TrackHold func() func() bool
	// OnConfirm runs once when a continuous hold reaches Duration.
	OnConfirm func()
}

type timeCell struct {
	val time.Time
	rev *ui.Signal[uint64]
}

func newTimeCell() *timeCell {
	return &timeCell{rev: ui.NewSignal[uint64](0)}
}

func (c *timeCell) Get() time.Time {
	_ = c.rev.Get()
	return c.val
}

func (c *timeCell) Peek() time.Time {
	return c.val
}

func (c *timeCell) Set(v time.Time) {
	if c.val == v {
		return
	}
	c.val = v
	c.rev.Set(c.rev.Peek() + 1)
}

// Binding owns the mounted hold-to-confirm gesture state, deadline timer, and
// reactive Start reader for one element.
type Binding struct {
	startSig         *timeCell
	c                *ui.Context
	hubs             *ctxHubs
	b                ui.Element
	kb               ui.Element
	menuKeys         bool
	activeFn         func() bool
	durationFn       func() time.Duration
	canAct           func() bool
	disabled         ui.Reader[bool]
	onConfirm        func()
	duration         time.Duration
	key              ui.Key
	pointer          bool
	requireFocus     bool
	inPressDown      bool
	sawFocusThisTick bool
	pressLostFocus   bool
	pointerDown      bool
	blocked          *ui.Signal[bool]
	interrupted      bool

	unmounted bool

	pointerAt   ui.Point
	cancelTimer func()
	attempt     uint64
}

// Start returns a reactive reader of the active hold start timestamp, or zero
// while idle.
func (h *Binding) Start() ui.Reader[time.Time] {
	return h.startSig
}

// Duration returns the duration captured for the active hold, or zero when idle.
func (h *Binding) Duration() time.Duration {
	if h.startSig.Peek().IsZero() {
		return 0
	}
	return h.duration
}

// Cancel discards any in-flight hold, cancels its deadline timer, and requires
// a fresh press after release before another hold can begin.
func (h *Binding) Cancel() {
	if h == nil || h.unmounted {
		return
	}
	h.interrupt()
}

func (h *Binding) stopTimer() {
	if h.cancelTimer != nil {
		h.cancelTimer()
		h.cancelTimer = nil
	}
}

func (h *Binding) cancelHold() {
	h.attempt++
	h.stopTimer()
	h.duration = 0
	if !h.startSig.Peek().IsZero() {
		h.startSig.Set(time.Time{})
	}
}

func (h *Binding) interrupt() {
	h.cancelHold()
	h.blocked.Set(true)
	h.interrupted = true
	h.rearmIfReleased()
}

func (h *Binding) rearmIfReleased() {
	if !h.blocked.Peek() {
		return
	}
	// The idle and pointer-only paths do not subscribe to key changes.
	keys := ui.Untrack(h.c.KeysDown)
	if h.pointerDown || (h.key != ui.KeyUnknown && slices.Contains(keys, h.key)) {
		return
	}
	if h.interrupted && (slices.Contains(keys, ui.KeySpace) || slices.Contains(keys, ui.KeyEnter)) {
		return
	}
	h.blocked.Set(false)
	h.interrupted = false
	h.key = ui.KeyUnknown
}

func (h *Binding) isDisabledNow() bool {
	return !h.canAct() || h.disabled != nil && h.disabled.Peek()
}

func (h *Binding) isActiveNow() bool {
	if h.activeFn != nil {
		return h.activeFn()
	}
	return h.kb.Focused()
}

func (h *Binding) isPointerActiveNow() bool {
	if h.activeFn != nil {
		return h.activeFn()
	}
	if h.menuKeys {
		return ui.Untrack(h.kb.Focused)
	}
	return true
}

func (h *Binding) isHoldActiveNow() bool {
	if h.activeFn != nil {
		return h.activeFn()
	}
	if h.pointer && !h.menuKeys && !h.requireFocus {
		return true
	}
	return ui.Untrack(h.kb.Focused)
}

func (h *Binding) readDurationNow() time.Duration {
	if h.durationFn != nil {
		return h.durationFn()
	}
	return 0
}

func (h *Binding) begin(attempt uint64, key ui.Key) {
	dur := h.readDurationNow()
	if dur <= 0 || attempt != h.attempt || h.unmounted {
		return
	}
	h.stopTimer()
	h.attempt++
	myAttempt := h.attempt
	h.duration = dur
	h.key = key
	h.pointer = key == ui.KeyUnknown
	h.requireFocus = !h.pointer || h.menuKeys || h.activeFn != nil || ui.Untrack(h.b.Focused)
	h.interrupted = false
	h.startSig.Set(h.c.Now())
	h.cancelTimer = h.c.After(dur, func() {
		h.cancelTimer = nil
		if h.unmounted || myAttempt != h.attempt || h.startSig.Peek().IsZero() {
			return
		}
		// Eligibility callbacks can cancel this hold or start another one.
		eligible := !h.isDisabledNow() && h.isHoldActiveNow() && (!h.pointer || h.pointerInside()) && h.readDurationNow() == dur
		if myAttempt != h.attempt {
			return
		}
		if !eligible {
			h.interrupt()
			return
		}
		h.duration = 0
		h.startSig.Set(time.Time{})
		h.blocked.Set(true)
		h.interrupted = false
		h.rearmIfReleased()
		if h.onConfirm != nil {
			h.onConfirm()
		}
	})
}

type ctxHubs struct {
	cleanup runtime.Cleanup
	byID    map[uint64]*panelHub
	// Only targets still alive a frame after their last binding was removed.
	empty map[ui.Element]struct{}
}

type panelHub struct {
	owner   *ctxHubs
	entries []*Binding
}

type ctxHubsCleanupTarget struct {
	wp weak.Pointer[ui.Context]
	wt weak.Pointer[ctxHubs]
}

var (
	hubsMu sync.Mutex
	// Weak-keyed and weak-valued so dropping an unclosed window never pins
	// *ui.Context. Active panelHub OnKey callbacks and bindings retain *ctxHubs.
	contextHubs = map[weak.Pointer[ui.Context]]weak.Pointer[ctxHubs]{}
)

func deleteCtxHubs(target ctxHubsCleanupTarget) {
	hubsMu.Lock()
	if cur, ok := contextHubs[target.wp]; ok && cur == target.wt {
		delete(contextHubs, target.wp)
	}
	hubsMu.Unlock()
}

func lookupCtxHubsLocked(wp weak.Pointer[ui.Context]) *ctxHubs {
	wt, ok := contextHubs[wp]
	if !ok {
		return nil
	}
	ch := wt.Value()
	if ch == nil {
		delete(contextHubs, wp)
		return nil
	}
	return ch
}

func getOrCreateCtxHubsLocked(c *ui.Context, wp weak.Pointer[ui.Context]) *ctxHubs {
	if ch := lookupCtxHubsLocked(wp); ch != nil {
		return ch
	}
	ch := &ctxHubs{byID: map[uint64]*panelHub{}}
	wt := weak.Make(ch)
	ch.cleanup = runtime.AddCleanup(c, deleteCtxHubs, ctxHubsCleanupTarget{wp: wp, wt: wt})
	contextHubs[wp] = wt
	return ch
}

// A panel may outlive its last item by arbitrarily many frames. Sweep only
// empty panels when growing or pruning the registry, without an idle timer.
func sweepEmptyHubsLocked(ch *ctxHubs) {
	for target := range ch.empty {
		if !target.Valid() {
			delete(ch.empty, target)
			id := target.ID()
			ch.byID[id].owner = nil
			delete(ch.byID, id)
		}
	}
}

func pruneCtxHubsLocked(wp weak.Pointer[ui.Context], ch *ctxHubs) runtime.Cleanup {
	sweepEmptyHubsLocked(ch)
	if len(ch.byID) != 0 {
		return runtime.Cleanup{}
	}
	if cur, ok := contextHubs[wp]; ok && cur.Value() == ch {
		delete(contextHubs, wp)
	}
	cleanup := ch.cleanup
	ch.cleanup = runtime.Cleanup{}
	return cleanup
}

func (hub *panelHub) onKey(ev ui.KeyEvent) bool {
	if len(hub.entries) == 0 {
		return false
	}
	var buf [8]*Binding
	entries := append(buf[:0], hub.entries...)
	for _, h := range entries {
		if h.handleKey(ev) {
			return true
		}
	}
	return false
}

func registerHub(c *ui.Context, kb ui.Element, h *Binding) {
	if c == nil {
		return
	}
	wp := weak.Make(c)
	id := kb.ID()
	var installKey bool
	var hub *panelHub

	hubsMu.Lock()
	ch := getOrCreateCtxHubsLocked(c, wp)
	sweepEmptyHubsLocked(ch)
	delete(ch.empty, kb)
	hub = ch.byID[id]
	if hub == nil {
		hub = &panelHub{owner: ch}
		ch.byID[id] = hub
		installKey = true
	}
	hub.entries = append(hub.entries, h)
	h.hubs = ch
	hubsMu.Unlock()

	if installKey {
		kb.OnKey(func(ev ui.KeyEvent) bool { return hub.onKey(ev) })
	}
	mount.ObserveInput(kb, func(ev ui.InputEvent) { h.handleObserve(ev) })
}

func unregisterHub(c *ui.Context, kb ui.Element, h *Binding) {
	h.hubs = nil
	if c == nil {
		return
	}
	wp := weak.Make(c)
	id := kb.ID()
	var ch *ctxHubs
	var hub *panelHub
	var needPost bool
	var cleanup runtime.Cleanup

	hubsMu.Lock()
	ch = lookupCtxHubsLocked(wp)
	if ch != nil {
		hub = ch.byID[id]
	}
	if hub != nil {
		for i, cur := range hub.entries {
			if cur == h {
				copy(hub.entries[i:], hub.entries[i+1:])
				hub.entries[len(hub.entries)-1] = nil
				hub.entries = hub.entries[:len(hub.entries)-1]
				break
			}
		}
		if len(hub.entries) == 0 {
			hub.entries = nil
			if !kb.Valid() {
				hub.owner = nil
				delete(ch.byID, id)
				cleanup = pruneCtxHubsLocked(wp, ch)
			} else {
				needPost = true
			}
		}
	}
	hubsMu.Unlock()
	cleanup.Stop()

	if needPost {
		// Most targets retire with the binding. Keep the installed handler
		// available for refills when only a panel's children retired.
		c.Post(func() {
			var postCleanup runtime.Cleanup
			hubsMu.Lock()
			if cur := lookupCtxHubsLocked(wp); cur == ch && ch.byID[id] == hub && len(hub.entries) == 0 {
				if !kb.Valid() {
					hub.owner = nil
					delete(ch.byID, id)
					postCleanup = pruneCtxHubsLocked(wp, ch)
				} else {
					if ch.empty == nil {
						ch.empty = make(map[ui.Element]struct{})
					}
					ch.empty[kb] = struct{}{}
				}
			}
			hubsMu.Unlock()
			postCleanup.Stop()
		})
	}
}

func (h *Binding) pointerInside() bool {
	x, y, ok := h.b.WindowToLocal(h.pointerAt.X, h.pointerAt.Y)
	r := h.b.LayoutBounds()
	return ok && (ui.Rect{W: r.W, H: r.H}).Contains(ui.Point{X: x, Y: y})
}

func (h *Binding) canStart() bool {
	return !h.blocked.Peek() && h.startSig.Peek().IsZero()
}

func (h *Binding) handleKey(ev ui.KeyEvent) bool {
	if h.unmounted {
		return false
	}
	// A caller can replace the native input observer.
	if !h.menuKeys && ev.Key == ui.KeyEscape && !h.startSig.Peek().IsZero() {
		h.interrupt()
	}
	if ev.Mods != 0 || (ev.Key != ui.KeySpace && ev.Key != ui.KeyEnter) {
		return false
	}
	attempt := h.attempt
	if h.isDisabledNow() {
		return false
	}
	active := h.isActiveNow()
	if h.menuKeys && !active {
		return false
	}
	if active && !ev.Repeat && h.canStart() {
		h.begin(attempt, ev.Key)
	}
	return true
}

func (h *Binding) handleObserve(ev ui.InputEvent) {
	if h.unmounted {
		return
	}
	if h.menuKeys {
		switch ev.Kind {
		case ui.InputKeyDown:
			if (h.isActiveNow() || !h.startSig.Peek().IsZero()) && !h.isDisabledNow() {
				if ev.Mods != 0 || (ev.Key != ui.KeySpace && ev.Key != ui.KeyEnter) {
					h.interrupt()
				}
			}
		case ui.InputKeyUp:
			if !h.pointer && h.key != ui.KeyUnknown && ev.Key == h.key {
				h.cancelHold()
				h.rearmIfReleased()
			}
		}
		return
	}
	switch ev.Kind {
	case ui.InputKeyDown:
		if ev.Key == ui.KeyEscape && !h.startSig.Peek().IsZero() {
			h.interrupt()
		}
	case ui.InputKeyUp:
		if !h.pointer && h.key != ui.KeyUnknown && ev.Key == h.key {
			h.cancelHold()
			h.rearmIfReleased()
		}
	}
}

// Bind attaches pointer and keyboard hold-to-confirm gesture handling to b.
// Release, interruption, and unmount cancel the timer. Idle bindings never
// request frames.
func Bind(b ui.Element, opts Options) *Binding {
	startSig := newTimeCell()
	if !b.Valid() {
		return &Binding{startSig: startSig, unmounted: true}
	}
	if mount.OptionalGetter(opts.Disabled) == nil {
		opts.Disabled = nil
	}
	c := ui.Current()
	// The window tracks keys only after the first read.
	ui.Untrack(c.KeysDown)
	kb := opts.KeyboardTarget
	if !kb.Valid() {
		kb = b
	}
	canAct, trackHold := opts.CanAct, opts.TrackHold
	if canAct == nil || trackHold == nil {
		dis, disabledNow := mount.ObserveHostDisabled(b)
		shown, hidden := b.InView(ui.InViewOptions{}), c.WindowHidden()
		canAct = func() bool {
			return b.Valid() && shown.Peek() && !hidden.Peek() && c.WindowActive().Peek() && !disabledNow()
		}
		trackHold = func() func() bool { return func() bool { return shown.Get() && !hidden.Get() && !dis.Get() } }
	}
	h := &Binding{
		startSig:   startSig,
		blocked:    ui.NewSignal(false),
		c:          c,
		b:          b,
		kb:         kb,
		menuKeys:   kb != b,
		activeFn:   opts.Active,
		durationFn: opts.Duration,
		canAct:     canAct,
		disabled:   opts.Disabled,
		onConfirm:  opts.OnConfirm,
	}

	ui.OnCleanup(func() {
		h.unmounted = true
		h.cancelHold()
		unregisterHub(c, kb, h)
	})

	const (
		envActive = 1 << iota
		envDisabled
		envSpaceDown
		envEnterDown
		envEscapeDown
		envDurBad
		envHolding
		envBlocked
	)
	ui.Watch(func() int {
		holding := !h.startSig.Get().IsZero()
		blocked := h.blocked.Get()
		var keys []ui.Key
		if (holding && !h.pointer) || blocked {
			keys = c.KeysDown()
		}
		escDown := holding && h.pointer && !h.requireFocus && c.KeyDown(ui.KeyEscape)
		active := true
		if opts.Active != nil {
			active = opts.Active()
		} else if h.menuKeys || !holding || !h.pointer || h.requireFocus {
			active = kb.Focused()
		}
		var dur time.Duration
		if opts.Duration != nil {
			dur = opts.Duration()
		}
		dis := opts.Disabled != nil && opts.Disabled.Get()
		var mask int
		if active {
			mask |= envActive
		}
		if dis {
			mask |= envDisabled
		}
		if slices.Contains(keys, ui.KeySpace) {
			mask |= envSpaceDown
		}
		if slices.Contains(keys, ui.KeyEnter) {
			mask |= envEnterDown
		}
		if escDown {
			mask |= envEscapeDown
		}
		if dur <= 0 || (holding && dur != h.duration) {
			mask |= envDurBad
		}
		if holding {
			mask |= envHolding
		}
		if blocked {
			mask |= envBlocked
		}
		return mask
	}, func(next, prev int) {
		if !h.startSig.Peek().IsZero() {
			if prev&envHolding != 0 && next&envEscapeDown != 0 && prev&envEscapeDown == 0 {
				h.interrupt()
				return
			}
			keyHeld := h.key != ui.KeyUnknown && ((h.key == ui.KeySpace && next&envSpaceDown != 0) || (h.key == ui.KeyEnter && next&envEnterDown != 0))
			if !h.pointer && !keyHeld {
				h.cancelHold()
				h.rearmIfReleased()
				return
			}
			if next&envDisabled != 0 || next&envActive == 0 || next&envDurBad != 0 {
				h.interrupt()
				return
			}
			return
		}
		h.rearmIfReleased()
	})

	if !h.menuKeys && opts.Active == nil {
		// Observe pointer press on a private passive child leaf so caller
		// ObserveInput overrides on b never disable synchronous focus-loss detection.
		mount.ObserveRelease(b, func(ev ui.InputEvent) {
			if !h.unmounted && ev.Kind == ui.InputPointerDown && ev.Button == 0 {
				h.inPressDown = true
				h.sawFocusThisTick = false
				h.pressLostFocus = false
				h.c.Post(func() {
					h.inPressDown = false
					h.sawFocusThisTick = false
					h.pressLostFocus = false
				})
			}
		})
		b.OnFocus(func(focused bool) {
			if focused {
				h.sawFocusThisTick = true
				h.c.Post(func() {
					h.sawFocusThisTick = false
					h.pressLostFocus = false
				})
				if !ui.Untrack(b.Focused) {
					h.pressLostFocus = true
				}
			} else if h.inPressDown || h.sawFocusThisTick {
				h.pressLostFocus = true
				h.c.Post(func() {
					h.sawFocusThisTick = false
					h.pressLostFocus = false
				})
			}
			if !focused && !h.unmounted && !h.startSig.Peek().IsZero() && (!h.pointer || h.requireFocus) {
				h.interrupt()
			}
		})
	}
	cancelPointer := func() {
		if !h.unmounted && (h.pointerDown || (h.pointer && !h.startSig.Peek().IsZero())) {
			h.pointerDown = false
			h.interrupt()
		}
	}
	b.OnPressOutside(cancelPointer)
	// A competing press can take capture even after cancellation, while
	// release is still required to rearm the next gesture.
	if opts.PressGuard.Valid() {
		ui.Watch(func() bool { return !startSig.Get().IsZero() || h.blocked.Get() }, func(pending, _ bool) {
			if pending && h.pointerDown {
				opts.PressGuard.OnPressOutside(cancelPointer)
			}
		})
	}
	// Keep the reactive paint listener scoped to an actual gesture. A
	// disabled transition after release must not wake an idle button.
	ui.Watch(func() bool { return !startSig.Get().IsZero() }, func(holding, _ bool) {
		if !holding {
			return
		}
		ui.Watch(trackHold(), func(ok, _ bool) {
			if !ok && !h.startSig.Peek().IsZero() {
				h.interrupt()
			}
		})
	})
	registerHub(c, kb, h)
	// Layout can move the target away from a stationary pointer.
	ui.AfterFrame(func() {
		if !h.unmounted && h.pointer && !h.startSig.Peek().IsZero() && !h.pointerInside() {
			h.interrupt()
		}
	})

	b.OnPointer(func(ev ui.PointerEvent) {
		if h.unmounted {
			return
		}
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button != 0 {
				h.inPressDown, h.sawFocusThisTick, h.pressLostFocus = false, false, false
				cancelPointer()
				return
			}
			lostFocus := h.pressLostFocus
			h.inPressDown, h.sawFocusThisTick, h.pressLostFocus = false, false, false
			h.pointerDown = true
			h.pointerAt = ev.Window
			attempt := h.attempt
			if !lostFocus && h.canStart() && !h.isDisabledNow() && h.isPointerActiveNow() && h.pointerInside() {
				h.begin(attempt, ui.KeyUnknown)
			}
		case ui.PointerMove:
			if h.pointerDown && h.pointer && !h.startSig.Peek().IsZero() {
				h.pointerAt = ev.Window
				if !h.pointerInside() {
					h.interrupt()
				}
			}
		case ui.PointerRelease, ui.PointerCancel:
			// Any button release clears SDK pointer capture; always cancel an
			// active pointer hold so cross-button releases cannot leave the
			// destructive timer running after the user lets go.
			h.pointerDown = false
			if h.pointer && !h.startSig.Peek().IsZero() {
				if ev.Kind == ui.PointerCancel || ev.Button != 0 {
					h.interrupt()
				} else {
					h.cancelHold()
				}
			}
			h.rearmIfReleased()
		}
	})

	return h
}
