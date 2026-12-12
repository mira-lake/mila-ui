package meter

import (
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ContextSnapshotSource accepts a static ContextSnapshot or a reactive source
// returning one.
type ContextSnapshotSource interface {
	ContextSnapshot | func() ContextSnapshot | *ui.Signal[ContextSnapshot] | *ui.Memo[ContextSnapshot] | *ui.Async[ContextSnapshot]
}

func cloneContextSnapshot(v ContextSnapshot) ContextSnapshot {
	v.Categories = slices.Clone(v.Categories)
	return v
}

func snapshotSource[V ContextSnapshotSource](v V) (read func() ContextSnapshot, dynamic bool) {
	switch x := any(v).(type) {
	case ContextSnapshot:
		snap := cloneContextSnapshot(x)
		return func() ContextSnapshot { return snap }, false
	case func() ContextSnapshot:
		if x == nil {
			return func() ContextSnapshot { return ContextSnapshot{} }, false
		}
		m := ui.NewMemoFunc(func() ContextSnapshot { return cloneContextSnapshot(x()) }, nil)
		return m.Get, true
	case *ui.Signal[ContextSnapshot]:
		if x == nil {
			return func() ContextSnapshot { return ContextSnapshot{} }, false
		}
		m := ui.NewMemoFunc(func() ContextSnapshot { return cloneContextSnapshot(x.Get()) }, nil)
		return m.Get, true
	case *ui.Memo[ContextSnapshot]:
		if x == nil {
			return func() ContextSnapshot { return ContextSnapshot{} }, false
		}
		m := ui.NewMemoFunc(func() ContextSnapshot { return cloneContextSnapshot(x.Get()) }, nil)
		return m.Get, true
	case *ui.Async[ContextSnapshot]:
		if x == nil {
			return func() ContextSnapshot { return ContextSnapshot{} }, false
		}
		m := ui.NewMemoFunc(func() ContextSnapshot { return cloneContextSnapshot(x.Get()) }, nil)
		return m.Get, true
	default:
		return func() ContextSnapshot { return ContextSnapshot{} }, false
	}
}

func currentContextOrNil() (c *ui.Context) {
	defer func() {
		if r := recover(); r != nil {
			if msg, ok := r.(string); ok && strings.Contains(msg, "outside a window") {
				c = nil
				return
			}
			panic(r)
		}
	}()
	return ui.Current()
}

type boolReaderFunc struct {
	get  func() bool
	peek func() bool
}

// Get reads the boolean value and tracks dependencies.
func (f boolReaderFunc) Get() bool { return f.get() }

// Peek reads the boolean value without subscribing.
func (f boolReaderFunc) Peek() bool { return f.peek() }

func optString(static string, fn func() string) (read func() string, dynamic bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	return func() string { return static }, false
}

func optBool(static bool, fn func() bool) (read func() bool, dynamic bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	return func() bool { return static }, false
}

func optFloat64(static float64, fn func() float64) (read func() float64, dynamic bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	return func() float64 { return static }, false
}

func optFloat32(static float32, fn func() float32) (read func() float32, dynamic bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	return func() float32 { return static }, false
}

func optColor(static s.Color, fn func() s.Color) (read func() s.Color, dynamic bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	return func() s.Color { return static }, false
}

func optSVG(static *ui.SVG, fn func() *ui.SVG) (read func() *ui.SVG, dynamic bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	return func() *ui.SVG { return static }, false
}

func optCapacityBarSize(static CapacityBarSize, fn func() CapacityBarSize) (read func() CapacityBarSize, dynamic bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	return func() CapacityBarSize { return static }, false
}

func optPlacement(static surface.Placement, fn func() surface.Placement) (read func() surface.Placement, dynamic bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	return func() surface.Placement { return static }, false
}

func optFloat64Ptr(static *float64, fn func() *float64) (read func() (float64, bool), dynamic bool) {
	if fn != nil {
		type res struct {
			v  float64
			ok bool
		}
		m := ui.NewMemo(func() res {
			p := fn()
			if p == nil {
				return res{}
			}
			return res{v: *p, ok: true}
		})
		return func() (float64, bool) {
			r := m.Get()
			return r.v, r.ok
		}, true
	}
	if static == nil {
		return func() (float64, bool) { return 0, false }, false
	}
	v := *static
	return func() (float64, bool) { return v, true }, false
}

func optContextAmountPtr(static *ContextAmount, fn func() *ContextAmount) (read func() *ContextAmount, dynamic bool) {
	if fn != nil {
		m := ui.NewMemoFunc(func() *ContextAmount {
			p := fn()
			if p == nil {
				return nil
			}
			cp := *p
			return &cp
		}, nil)
		return m.Get, true
	}
	if static == nil {
		return func() *ContextAmount { return nil }, false
	}
	cp := *static
	return func() *ContextAmount { return &cp }, false
}

func optUsageSegments(static []UsageSegment, fn func() []UsageSegment) (read func() []UsageSegment, dynamic bool) {
	if fn != nil {
		m := ui.NewMemoFunc(func() []UsageSegment { return slices.Clone(fn()) }, nil)
		return m.Get, true
	}
	snap := slices.Clone(static)
	return func() []UsageSegment { return snap }, false
}

func optCompaction(static ContextCompaction, fn func() ContextCompaction) (read func() ContextCompaction, dynamic bool) {
	if fn != nil {
		m := ui.NewMemoFunc(func() ContextCompaction {
			c := fn()
			c.Targets = slices.Clone(c.Targets)
			return c
		}, nil)
		return m.Get, true
	}
	snap := static
	snap.Targets = slices.Clone(snap.Targets)
	return func() ContextCompaction { return snap }, false
}

func optCallback(static func(), fn func() func()) (read func() func(), dynamic bool) {
	if fn != nil {
		m := ui.NewMemoFunc(fn, nil)
		return m.Get, true
	}
	return func() func() { return static }, false
}

func optReadCallback(static func(ContextRead), fn func() func(ContextRead)) (read func() func(ContextRead), dynamic bool) {
	if fn != nil {
		m := ui.NewMemoFunc(fn, nil)
		return m.Get, true
	}
	return func() func(ContextRead) { return static }, false
}

func combineReduce(static bool, fn func() bool) ui.Reader[bool] {
	sys := motion.Reduced(false)
	if fn != nil {
		m := ui.NewMemo(fn)
		return ui.NewMemo(func() bool { return sys.Get() || m.Get() })
	}
	if static {
		return ui.NewSignal(true)
	}
	return sys
}

func resolvePaintTokens(pt *ui.Theme, tok *theme.Tokens) *theme.Tokens {
	if pt != nil && (tok == nil || !paintutil.MatchesNativeTheme(pt, tok)) {
		return theme.TokensPtrFor(pt)
	}
	if tok != nil {
		return tok
	}
	return theme.TokensPtrFor(pt)
}

func resolveColor(tok *theme.Tokens, col s.Color) s.Color {
	if col.Themed() && tok != nil && tok.Native != nil {
		return tok.Native.Resolve(col)
	}
	return col
}

func resolvePainterColor(p *ui.Painter, tok *theme.Tokens, col s.Color) s.Color {
	if col.Themed() {
		if p != nil && p.Theme() != nil {
			return p.Theme().Resolve(col)
		}
		return resolveColor(tok, col)
	}
	return col
}

type hostProbe struct {
	c             *ui.Context
	tokensBase    ui.Reader[*theme.Tokens]
	overrideSig   *ui.Signal[*ui.Theme]
	disPulse      *ui.Signal[uint64]
	ownDisabled   func() bool
	syncDisProbe  ui.Element
	disabled      bool
	wasDisabled   bool
	needsReenWake bool
	alive         bool
	postGen       uint64
	pending       bool
	pendingReen   bool
	latestHasOv   bool
	latestOv      ui.Theme
}

func attachHostProbe(el ui.Element, ownDisabled func() bool) *hostProbe {
	c := ui.Current()
	base := theme.TokensOf()
	initOv := paintutil.InitialThemeOverride(base.Peek())
	p := &hostProbe{
		c:           c,
		tokensBase:  base,
		overrideSig: ui.NewSignal[*ui.Theme](initOv).OwnedWrite(),
		disPulse:    ui.NewSignal[uint64](0).OwnedWrite(),
		ownDisabled: ownDisabled,
		alive:       true,
	}
	if initOv != nil {
		p.latestHasOv = true
		p.latestOv = *initOv
	}
	var paintProbe ui.Element
	ui.OnCleanup(func() {
		p.alive = false
		p.postGen++
		p.syncDisProbe.Remove()
		paintProbe.Remove()
	})
	if !el.Valid() {
		return p
	}
	el.Children(func() {
		p.syncDisProbe = ui.Box().
			Style(
				s.Position(s.Absolute),
				s.Width(1),
				s.Height(1),
				s.Disabled(s.Skew(45, 45)),
			).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)

		paintProbe = ui.Box().
			Style(s.Position(s.Absolute), s.Insets(0), s.MinWidth(1), s.MinHeight(1)).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false).
			Draw(func(pt *ui.Painter, _ ui.Rect) {
				if !p.alive {
					return
				}
				d := pt.Disabled() && (p.ownDisabled == nil || !ui.Untrack(p.ownDisabled))
				var nt *ui.Theme
				if paintProbe.Valid() {
					paintProbe.Children(func() {
						nt = ui.Untrack(c.Theme)
					})
				}
				if nt == nil {
					nt = pt.Theme()
				}
				hasOv := false
				var ovVal ui.Theme
				if nt != nil {
					if curBase := p.tokensBase.Peek(); !paintutil.MatchesNativeTheme(nt, curBase) {
						hasOv = true
						ovVal = *nt
					}
				}
				p.recordSample(d, hasOv, ovVal)
			})
	})
	return p
}

func (p *hostProbe) recordSample(d bool, hasOv bool, ovVal ui.Theme) {
	if !p.alive {
		return
	}
	p.disabled = d
	p.latestHasOv = hasOv
	p.latestOv = ovVal

	// Only notify via Post on true->false re-enable when a running animation
	// needs to wake up after a disable transition (never on false->true or idle).
	if !d && p.wasDisabled {
		p.wasDisabled = false
		if p.needsReenWake {
			p.pendingReen = true
		}
	}

	curOv := p.overrideSig.Peek()
	ovDiff := (hasOv != (curOv != nil)) || (hasOv && *curOv != ovVal)
	if (!ovDiff && !p.pendingReen) || p.pending {
		return
	}
	p.pending = true
	gen := p.postGen
	p.c.Post(func() {
		p.pending = false
		if !p.alive || gen != p.postGen {
			return
		}
		if p.pendingReen {
			p.pendingReen = false
			p.disPulse.Set(p.disPulse.Peek() + 1)
		}
		committedOv := p.overrideSig.Peek()
		if p.latestHasOv {
			if committedOv == nil || *committedOv != p.latestOv {
				cp := p.latestOv
				p.overrideSig.Set(&cp)
			}
		} else if committedOv != nil {
			p.overrideSig.Set(nil)
		}
	})
}

// SyncDisabled checks the current disabled state of the host and its ancestors.
func (p *hostProbe) SyncDisabled() bool {
	if p == nil {
		return false
	}
	if p.syncDisProbe.Valid() {
		_, _, ok := p.syncDisProbe.WindowToLocal(0, 0)
		return !ok
	}
	return p.disabled
}

// SetNeedsReenableWake controls whether re-enabling the host wakes the drawing.
func (p *hostProbe) SetNeedsReenableWake(on bool) {
	if p != nil {
		p.needsReenWake = on
		if !on {
			p.pendingReen = false
		}
	}
}

func (p *hostProbe) notifyDisabledSync() {
	if p == nil || !p.alive {
		return
	}
	p.wasDisabled = true
	p.pendingReen = false
	p.disPulse.Set(p.disPulse.Peek() + 1)
}

// Disabled returns the disabled state observed by the host.
func (p *hostProbe) Disabled() ui.Reader[bool] {
	return boolReaderFunc{
		get: func() bool {
			_ = p.disPulse.Get()
			return p.SyncDisabled()
		},
		peek: func() bool {
			return p.SyncDisabled()
		},
	}
}

// syncDisableWatcher lazily runs a pre-paint FrameLoop only while a component
// has active motion or timers, settling them synchronously inside e.loops
// before e.motion.tick and e.paint when an ancestor becomes Disabled.
type syncDisableWatcher struct {
	probe      *hostProbe
	alive      *bool
	stillAlive func() bool
	onDisable  func()
	loop       *ui.FrameLoop
}

func newSyncDisableWatcher(probe *hostProbe, alive *bool, stillAlive func() bool, onDisable func()) *syncDisableWatcher {
	w := &syncDisableWatcher{
		probe:      probe,
		alive:      alive,
		stillAlive: stillAlive,
		onDisable:  onDisable,
	}
	ui.OnCleanup(func() {
		if w.loop != nil {
			w.loop.Stop()
			w.loop = nil
		}
	})
	return w
}

// Start starts checking for changes in inherited availability.
func (w *syncDisableWatcher) Start() {
	if w == nil || !*w.alive {
		return
	}
	if w.probe != nil && w.probe.SyncDisabled() {
		w.probe.notifyDisabledSync()
		if w.onDisable != nil {
			w.onDisable()
		}
		w.Stop()
		return
	}
	if w.loop != nil {
		w.loop.Start()
		if w.loop.Running() {
			return
		}
		w.loop = nil
	}
	w.loop = ui.OnFrame(func(ui.Frame) bool {
		if !*w.alive {
			return false
		}
		if w.probe != nil && w.probe.SyncDisabled() {
			w.probe.notifyDisabledSync()
			if w.onDisable != nil {
				w.onDisable()
			}
			return false
		}
		if w.stillAlive != nil && !w.stillAlive() {
			return false
		}
		return true
	})
}

// Stop stops checking for changes in inherited availability.
func (w *syncDisableWatcher) Stop() {
	if w != nil && w.loop != nil {
		w.loop.Stop()
	}
}

// Tokens returns the token reader for this subtree.
func (p *hostProbe) Tokens() ui.Reader[*theme.Tokens] {
	return ui.NewMemo(func() *theme.Tokens {
		base := p.tokensBase.Get()
		if ov := p.overrideSig.Get(); ov != nil {
			return theme.TokensPtrFor(ov)
		}
		return base
	})
}

// framePacer schedules pure paint-time animation frames using a cancelable
// c.After timer so stopping an animation cancels timers immediately.
type framePacer struct {
	c      *ui.Context
	target ui.Element
	alive  bool
	cancel func()
	dueAt  time.Time
}

func newFramePacer(c *ui.Context, target ui.Element) *framePacer {
	fp := &framePacer{
		c:      c,
		target: target,
		alive:  true,
	}
	ui.OnCleanup(func() {
		fp.alive = false
		fp.Cancel()
	})
	return fp
}

// Cancel cancels any pending repaint.
func (fp *framePacer) Cancel() {
	if fp == nil {
		return
	}
	if fp.cancel != nil {
		fp.cancel()
		fp.cancel = nil
		fp.dueAt = time.Time{}
	}
}

// Request requests the next paint at the effective frame rate.
func (fp *framePacer) Request(p *ui.Painter, pace motion.FramePace) {
	if fp == nil || !fp.alive || p == nil {
		return
	}
	fps := pace.EffectiveFPS(p.Accelerated())
	if fps <= 0 {
		fp.Cancel()
		p.AnimationFrame()
		return
	}
	delay := motion.FrameTimerDelay(float64(fps))
	at := p.Now().Add(delay)
	if fp.cancel != nil && !at.Before(fp.dueAt) {
		return
	}
	fp.Cancel()
	fp.dueAt = at
	fp.cancel = fp.c.After(delay, func() {
		fp.cancel = nil
		fp.dueAt = time.Time{}
		if fp.alive && fp.target.Valid() {
			fp.target.Repaint()
		}
	})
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

// versionedOwner pairs a comparable owner identity with a monotonic invalidation
// revision so even same-event A -> nil -> A writes on a direct reactive source
// invalidate in-flight pointer presses before flush.
type versionedOwner[T comparable] struct {
	val T
	rev uint64
}

func newVersionedOwner[T comparable](rawRead func() T) *ui.Memo[versionedOwner[T]] {
	var rev uint64
	return ui.NewMemoFunc(func() versionedOwner[T] {
		rev++
		return versionedOwner[T]{val: rawRead(), rev: rev}
	}, nil)
}

func staticVersionedOwner[T comparable](v T) ui.Reader[versionedOwner[T]] {
	return ui.NewSignal(versionedOwner[T]{val: v, rev: 1})
}

func bindGuardedClick[T comparable](
	c *ui.Context,
	el ui.Element,
	alive *bool,
	ownerReader ui.Reader[versionedOwner[T]],
	validOwner func(T) bool,
	syncUnavailable func() bool,
	onActivate func(T),
) {
	bindGuardedClickWithStale(c, el, alive, ownerReader, validOwner, syncUnavailable, onActivate, nil, nil)
}

func bindGuardedClickWithStale[T comparable](
	c *ui.Context,
	el ui.Element,
	alive *bool,
	ownerReader ui.Reader[versionedOwner[T]],
	validOwner func(T) bool,
	syncUnavailable func() bool,
	onActivate func(T),
	onStale func(),
	onVisualPressed func(bool),
) {
	var (
		primaryDown    bool
		pressSnap      versionedOwner[T]
		fromPointer    bool
		commitSnap     versionedOwner[T]
		releaseBlocked bool
	)
	setVisual := func(on bool) {
		if onVisualPressed != nil {
			onVisualPressed(on)
		}
	}

	el.OnKey(func(ui.KeyEvent) bool {
		releaseBlocked = false
		fromPointer = false
		var zero versionedOwner[T]
		commitSnap = zero
		return false
	})

	el.OnPointer(func(ev ui.PointerEvent) {
		if !*alive {
			return
		}
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				snapNow := ui.Untrack(ownerReader.Get)
				if !validOwner(snapNow.val) || syncUnavailable() {
					primaryDown = false
					var zero versionedOwner[T]
					pressSnap = zero
					setVisual(false)
					return
				}
				primaryDown = true
				pressSnap = snapNow
				releaseBlocked = false
				setVisual(true)
			} else {
				primaryDown = false
				var zero versionedOwner[T]
				pressSnap = zero
				setVisual(false)
			}
		case ui.PointerRelease:
			setVisual(false)
			if ev.Button == 0 {
				liveSnap := ui.Untrack(ownerReader.Get)
				stale := !primaryDown || !validOwner(pressSnap.val) || liveSnap != pressSnap || syncUnavailable()
				if stale {
					wasPrimary := primaryDown
					fromPointer = false
					var zero versionedOwner[T]
					commitSnap = zero
					releaseBlocked = true
					c.Post(func() {
						if *alive {
							releaseBlocked = false
						}
					})
					if wasPrimary && onStale != nil {
						onStale()
					}
				} else {
					fromPointer = true
					commitSnap = pressSnap
				}
				primaryDown = false
				var zero versionedOwner[T]
				pressSnap = zero
			}
		case ui.PointerCancel:
			setVisual(false)
			primaryDown = false
			fromPointer = false
			releaseBlocked = false
			var zero versionedOwner[T]
			pressSnap = zero
			commitSnap = zero
		}
	})

	el.OnClick(func() {
		setVisual(false)
		if !*alive {
			return
		}
		if releaseBlocked {
			releaseBlocked = false
			return
		}
		if syncUnavailable() {
			return
		}
		cur := ui.Untrack(ownerReader.Get)
		if fromPointer {
			fromPointer = false
			expSnap := commitSnap
			var zero versionedOwner[T]
			commitSnap = zero
			if !validOwner(expSnap.val) || cur != expSnap {
				return
			}
		}
		if !validOwner(cur.val) {
			if onStale != nil {
				onStale()
			}
			return
		}
		onActivate(cur.val)
	})
}

// inspectionController wraps metercore.InspectionState with reactive hover,
// focus, and pin signals for fine-grained track, legend, and grid highlights.
type inspectionController struct {
	core       metercore.InspectionState
	pinnedGen  *ui.Signal[uint64]
	hoveredKey *ui.Signal[metercore.ItemKey]
	hasHovered *ui.Signal[bool]
	focusedKey *ui.Signal[metercore.ItemKey]
	hasFocused *ui.Signal[bool]
}

func newInspectionController() *inspectionController {
	return &inspectionController{
		pinnedGen:  ui.NewSignal[uint64](0).OwnedWrite(),
		hoveredKey: ui.NewSignal(metercore.ItemKey{}).OwnedWrite(),
		hasHovered: ui.NewSignal(false).OwnedWrite(),
		focusedKey: ui.NewSignal(metercore.ItemKey{}).OwnedWrite(),
		hasFocused: ui.NewSignal(false).OwnedWrite(),
	}
}

// SetHovered updates pointer inspection for the given item.
func (ic *inspectionController) SetHovered(key metercore.ItemKey, over bool) {
	if over {
		if !ic.hasHovered.Peek() || ic.hoveredKey.Peek() != key {
			ic.hoveredKey.Set(key)
			ic.hasHovered.Set(true)
		}
		return
	}
	if ic.hasHovered.Peek() && ic.hoveredKey.Peek() == key {
		ic.hasHovered.Set(false)
	}
}

// ClearHover clears the hovered item.
func (ic *inspectionController) ClearHover() {
	if ic.hasHovered.Peek() {
		ic.hasHovered.Set(false)
	}
}

// SetFocused updates keyboard inspection for the given item.
func (ic *inspectionController) SetFocused(key metercore.ItemKey, focused bool) {
	if focused {
		if !ic.hasFocused.Peek() || ic.focusedKey.Peek() != key {
			ic.focusedKey.Set(key)
			ic.hasFocused.Set(true)
		}
		return
	}
	if ic.hasFocused.Peek() && ic.focusedKey.Peek() == key {
		ic.hasFocused.Set(false)
	}
}

// Toggle pins or unpins the selected item for inspection.
func (ic *inspectionController) Toggle(key metercore.ItemKey) {
	ic.core.Toggle(key)
	ic.pinnedGen.Set(ic.pinnedGen.Peek() + 1)
}

// ClearPinned releases the pinned item.
func (ic *inspectionController) ClearPinned() {
	ic.core.ClearPinned()
	ic.pinnedGen.Set(ic.pinnedGen.Peek() + 1)
}

// Reset clears the current inspection state.
func (ic *inspectionController) Reset() {
	had := ic.core.HasPinned() || ic.hasHovered.Peek() || ic.hasFocused.Peek()
	ic.core.Reset()
	if ic.hasHovered.Peek() {
		ic.hasHovered.Set(false)
	}
	if ic.hasFocused.Peek() {
		ic.hasFocused.Set(false)
	}
	if had {
		ic.pinnedGen.Set(ic.pinnedGen.Peek() + 1)
	}
}

// Reconcile clears inspection targets missing from the current items.
func (ic *inspectionController) Reconcile(items []metercore.TrackItem) {
	beforeKey, beforePin := ic.core.Pinned()
	ic.core.Reconcile(items)
	afterKey, afterPin := ic.core.Pinned()
	if beforePin != afterPin || beforeKey != afterKey {
		ic.pinnedGen.Set(ic.pinnedGen.Peek() + 1)
	}
}

// HasPinned reports whether an item is pinned for inspection.
func (ic *inspectionController) HasPinned() bool {
	_ = ic.pinnedGen.Get()
	return ic.core.HasPinned()
}

// IsPinned reports whether the specified item is pinned.
func (ic *inspectionController) IsPinned(key metercore.ItemKey) bool {
	_ = ic.pinnedGen.Get()
	return ic.core.IsPinned(key)
}

// ActiveIndex resolves the inspected item in the current track order.
func (ic *inspectionController) ActiveIndex(items []metercore.TrackItem, disabled bool) int {
	_ = ic.pinnedGen.Get()
	hasH := ic.hasHovered.Get()
	hKey := ic.hoveredKey.Get()
	hasF := ic.hasFocused.Get()
	fKey := ic.focusedKey.Get()
	if disabled {
		return ic.core.Active(items, -1, -1)
	}
	hovered, focused := -1, -1
	for i, it := range items {
		if hasH && it.Key == hKey {
			hovered = i
		}
		if hasF && it.Key == fKey {
			focused = i
		}
	}
	return ic.core.Active(items, hovered, focused)
}
