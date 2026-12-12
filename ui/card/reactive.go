package card

import (
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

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

func optFloat32(static float32, fn func() float32) (read func() float32, dynamic bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	return func() float32 { return static }, false
}

func optSVG(static *ui.SVG, fn func() *ui.SVG) (read func() *ui.SVG, dynamic bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	return func() *ui.SVG { return static }, false
}

func optColor(static s.Color, fn func() s.Color) (read func() s.Color, dynamic bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	return func() s.Color { return static }, false
}

func optOverviewStyle(static OverviewStyle, fn func() OverviewStyle) (read func() OverviewStyle, dynamic bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	return func() OverviewStyle { return static }, false
}

func optToolCallStyle(static ToolCallStyle, fn func() ToolCallStyle) (read func() ToolCallStyle, dynamic bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	return func() ToolCallStyle { return static }, false
}

func optToolIconTone(static ToolIconTone, fn func() ToolIconTone) (read func() ToolIconTone, dynamic bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	return func() ToolIconTone { return static }, false
}

func optTint(static theme.Tint, fn func() theme.Tint) (read func() theme.Tint, dynamic bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	return func() theme.Tint { return static }, false
}

func optToolGroupStyle(static ToolGroupStyle, fn func() ToolGroupStyle) (read func() ToolGroupStyle, dynamic bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	return func() ToolGroupStyle { return static }, false
}

func optCallback(static func(), fn func() func()) (read func() func(), dynamic bool) {
	if fn != nil {
		m := ui.NewMemoFunc(fn, nil)
		return m.Get, true
	}
	return func() func() { return static }, false
}

type versionedSlot struct {
	fn  func()
	ver uint64
}

// optSlotFunc tracks a slot builder closure using a monotonic content-delivery
// version counter rather than closure code pointers, so same-factory closures
// refresh cleanly while static slots mount once without rebuilding.
func optSlotFunc(static func(), fn func() func()) (read func() versionedSlot, dynamic bool) {
	if fn != nil {
		var ver uint64
		m := ui.NewMemoFunc(func() versionedSlot {
			f := fn()
			if f == nil {
				return versionedSlot{}
			}
			ver++
			return versionedSlot{fn: f, ver: ver}
		}, nil)
		return m.Get, true
	}
	if static == nil {
		return func() versionedSlot { return versionedSlot{} }, false
	}
	snap := versionedSlot{fn: static, ver: 1}
	return func() versionedSlot { return snap }, false
}

func optDiffStats(static *ToolCallDiffStats, fn func() *ToolCallDiffStats) (read func() (ToolCallDiffStats, bool), dynamic bool) {
	if fn != nil {
		type res struct {
			v  ToolCallDiffStats
			ok bool
		}
		m := ui.NewMemo(func() res {
			d := fn()
			if d == nil {
				return res{}
			}
			return res{v: *d, ok: true}
		})
		return func() (ToolCallDiffStats, bool) {
			r := m.Get()
			return r.v, r.ok
		}, true
	}
	if static == nil {
		return func() (ToolCallDiffStats, bool) { return ToolCallDiffStats{}, false }, false
	}
	cp := *static
	return func() (ToolCallDiffStats, bool) { return cp, true }, false
}

func optTrailingAction(static *ToolCallAction, fn func() *ToolCallAction) (read func() *ToolCallAction, dynamic bool) {
	if fn != nil {
		m := ui.NewMemoFunc(func() *ToolCallAction {
			a := fn()
			if a == nil {
				return nil
			}
			cp := *a
			return &cp
		}, nil)
		return m.Get, true
	}
	if static == nil {
		return func() *ToolCallAction { return nil }, false
	}
	cp := *static
	return func() *ToolCallAction { return &cp }, false
}

func optStringSlice(static []string, fn func() []string) (read func() []string, dynamic bool) {
	if fn != nil {
		m := ui.NewMemoFunc(func() []string { return slices.Clone(fn()) }, nil)
		return m.Get, true
	}
	snap := slices.Clone(static)
	return func() []string { return snap }, false
}

func optFilters(static []ToolGroupFilter, fn func() []ToolGroupFilter) (read func() []ToolGroupFilter, dynamic bool) {
	if fn != nil {
		m := ui.NewMemoFunc(func() []ToolGroupFilter { return slices.Clone(fn()) }, nil)
		return m.Get, true
	}
	snap := slices.Clone(static)
	return func() []ToolGroupFilter { return snap }, false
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
	c            *ui.Context
	tokensBase   ui.Reader[*theme.Tokens]
	overrideSig  *ui.Signal[*ui.Theme]
	syncDisProbe ui.Element
	alive        bool
	postGen      uint64
	pending      bool
	latestHasOv  bool
	latestOv     ui.Theme
}

func attachHostProbe(el ui.Element, _ func() bool) *hostProbe {
	c := ui.Current()
	base := theme.TokensOf()
	initOv := paintutil.InitialThemeOverride(base.Peek())
	p := &hostProbe{
		c:           c,
		tokensBase:  base,
		overrideSig: ui.NewSignal[*ui.Theme](initOv).OwnedWrite(),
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
		// Singular-transform probe checks own-or-ancestor disabled synchronously
		// with zero frames and without touching keyboard focus.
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
				p.recordThemeSample(hasOv, ovVal)
			})
	})
	return p
}

func (p *hostProbe) recordThemeSample(hasOv bool, ovVal ui.Theme) {
	if !p.alive {
		return
	}
	p.latestHasOv = hasOv
	p.latestOv = ovVal

	curOv := p.overrideSig.Peek()
	ovDiff := (hasOv != (curOv != nil)) || (hasOv && *curOv != ovVal)
	if !ovDiff || p.pending {
		return
	}
	p.pending = true
	gen := p.postGen
	p.c.Post(func() {
		p.pending = false
		if !p.alive || gen != p.postGen {
			return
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
	return false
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

// syncDisableWatcher lazily starts a FrameLoop ONLY while a transition is
// active, keeping mount and idle frames completely free of frame-loop wakes.
// When active, it runs before layout and paint; if syncDisabled() becomes true,
// it synchronously invokes onDisabled so active transitions settle on that
// exact frame with zero trailing frame requests or timers, then stops itself.
type syncDisableWatcher struct {
	alive        *bool
	isActive     func() bool
	syncDisabled func() bool
	onDisabled   func()
	loop         *ui.FrameLoop
}

func newSyncDisableWatcher(alive *bool, isActive func() bool, syncDisabled func() bool, onDisabled func()) *syncDisableWatcher {
	w := &syncDisableWatcher{
		alive:        alive,
		isActive:     isActive,
		syncDisabled: syncDisabled,
		onDisabled:   onDisabled,
	}
	ui.OnCleanup(w.dispose)
	return w
}

func (w *syncDisableWatcher) dispose() {
	if w.loop != nil {
		w.loop.Stop()
		w.loop = nil
	}
}

// Start starts checking for changes in inherited availability.
func (w *syncDisableWatcher) Start() {
	if w == nil || !*w.alive {
		return
	}
	if w.loop != nil {
		w.loop.Start()
		if w.loop.Running() {
			return
		}
	}
	w.loop = ui.OnFrame(func(_ ui.Frame) bool {
		if !*w.alive || !w.isActive() {
			return false
		}
		if w.syncDisabled() {
			w.onDisabled()
			return false
		}
		return true
	})
}

func readElementDir(c *ui.Context, el ui.Element) ui.Direction {
	dir := c.Direction()
	if el.Valid() {
		el.Children(func() {
			dir = ui.Untrack(c.Direction)
		})
	}
	return dir
}

func watchElementDir(c *ui.Context, el ui.Element) ui.Reader[ui.Direction] {
	initDir := ui.Untrack(func() ui.Direction { return readElementDir(c, el) })
	dirSig := ui.NewSignal(initDir).OwnedWrite()
	alive := true
	ui.OnCleanup(func() { alive = false })
	ui.Watch(func() ui.Direction {
		return readElementDir(c, el)
	}, func(next, _ ui.Direction) {
		if alive && dirSig.Peek() != next {
			dirSig.Set(next)
		}
	})
	return dirSig
}

// framePacer schedules pure paint-time animation frames with a cancelable
// c.After timer so stopping an animation cancels its timer immediately without
// leaving tail frames behind.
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

// ScheduleAfter schedules a wakeup relative to the supplied frame time.
func (fp *framePacer) ScheduleAfter(now time.Time, delay time.Duration) {
	if fp == nil || !fp.alive {
		return
	}
	at := now.Add(delay)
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
	fp.ScheduleAfter(p.Now(), motion.FrameTimerDelay(float64(fps)))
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

// bindGuardedClick protects el's activation against zero-frame ancestor
// disabling, secondary/middle-button capture stealing, and same-dispatch owner
// swaps. Keyboard activation passes through cleanly while checking live state.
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

// bindGuardedClick protects a clickable control against zero-frame ancestor
// disabling, sibling secondary/middle-button capture steals, and same-dispatch
// or same-event A -> nil -> A owner swaps while separating visual pressed state
// from commit authorization.
func bindGuardedClick[T comparable](
	c *ui.Context,
	el ui.Element,
	alive *bool,
	ownerReader ui.Reader[versionedOwner[T]],
	validOwner func(T) bool,
	syncUnavailable func() bool,
	onActivate func(T),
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
					fromPointer = false
					var zero versionedOwner[T]
					commitSnap = zero
					releaseBlocked = true
					c.Post(func() {
						if *alive {
							releaseBlocked = false
						}
					})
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
			return
		}
		onActivate(cur.val)
	})
}

func measureText(c *ui.Context, mt *textmeasure.Table, text, font string, size float32, weight s.Weight, features string) float32 {
	if text == "" {
		return 0
	}
	key := textmeasure.Key{
		Text:     text,
		Font:     font,
		Size:     size,
		Weight:   weight,
		Features: features,
	}
	if mt != nil {
		return mt.MeasureIn(c, key)
	}
	var single textmeasure.Single
	return single.MeasureIn(c, key)
}

func applyTopHairline(owner ui.Element, tokens ui.Reader[*theme.Tokens], enabled func() bool) {
	if !owner.Valid() {
		return
	}
	owner.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if enabled != nil && !ui.Untrack(enabled) {
			return
		}
		tok := resolvePaintTokens(p.Theme(), tokens.Peek())
		col := resolvePainterColor(p, tok, tok.Border.Subtle)
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: 1}, col, 0)
	})
}
