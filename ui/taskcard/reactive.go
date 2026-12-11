package taskcard

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func currentContextOrNil() (c *ui.Context) {
	defer func() {
		if recover() != nil {
			c = nil
		}
	}()
	return ui.Current()
}

func optBool(static bool, fn func() bool) (read func() bool, dynamic bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	return func() bool { return static }, false
}

func optString(static string, fn func() string) (read func() string, dynamic bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	return func() string { return static }, false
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

func optSide(static Side, fn func() Side) (read func() Side, dynamic bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	return func() Side { return static }, false
}

func optToolCallStyle(static card.ToolCallStyle, fn func() card.ToolCallStyle) (read func() card.ToolCallStyle, dynamic bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	return func() card.ToolCallStyle { return static }, false
}

func optAttempt(static Attempt, fn func() Attempt) (read func() Attempt, dynamic bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	return func() Attempt { return static }, false
}

func optObservation(static Observation, fn func() Observation) (read func() Observation, dynamic bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	return func() Observation { return static }, false
}

func optLabels(static Labels, fn func() Labels) (read func() Labels, dynamic bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	return func() Labels { return static }, false
}

func optActions(static Actions, fn func() Actions) (read func() Actions, dynamic bool) {
	if fn != nil {
		m := ui.NewMemoFunc(fn, nil)
		return m.Get, true
	}
	return func() Actions { return static }, false
}

func optStatePtr(static *State, fn func() *State) (read func() *State, dynamic bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	return func() *State { return static }, false
}

type versionedSlot struct {
	fn  func()
	ver uint64
}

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
		}, func(a, b versionedSlot) bool {
			return a.fn == nil && b.fn == nil
		})
		return m.Get, true
	}
	if static == nil {
		return func() versionedSlot { return versionedSlot{} }, false
	}
	return func() versionedSlot { return versionedSlot{fn: static, ver: 1} }, false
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

func nativeThemeMatchesTokens(pt *ui.Theme, tok *theme.Tokens) bool {
	if pt == nil || tok == nil || tok.Native == nil {
		return false
	}
	a, b := *pt, *tok.Native
	a.DisableAutoDimming = b.DisableAutoDimming
	if !a.BorderStrong.IsSet() {
		a.BorderStrong = b.BorderStrong
	}
	return a == b
}

func resolvePaintTokens(pt *ui.Theme, tok *theme.Tokens) *theme.Tokens {
	if pt != nil && (tok == nil || !nativeThemeMatchesTokens(pt, tok)) {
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

// hostProbe observes effective ancestor/host disabled state and dynamic
// ui.Themed subtree overrides without mutating signals during paint.
type hostProbe struct {
	c            *ui.Context
	alive        bool
	tokensBase   ui.Reader[*theme.Tokens]
	disPulse     *ui.Signal[uint64]
	overrideSig  *ui.Signal[*ui.Theme]
	syncDisProbe ui.Element

	pending     bool
	postGen     uint64
	latestDis   bool
	wasDisabled bool
	latestHasOv bool
	latestOv    ui.Theme
}

type boolReaderFunc struct {
	get  func() bool
	peek func() bool
}

func (r boolReaderFunc) Get() bool  { return r.get() }
func (r boolReaderFunc) Peek() bool { return r.peek() }

func attachHostProbe(c *ui.Context, host ui.Element, readOwnDisabled func() bool) *hostProbe {
	tokensBase := theme.TokensOf()
	var initOv *ui.Theme
	if nt := ui.Untrack(c.Theme); nt != nil {
		if base := tokensBase.Peek(); !nativeThemeMatchesTokens(nt, base) {
			cp := *nt
			initOv = &cp
		}
	}
	overrideSig := ui.NewSignal[*ui.Theme](initOv).OwnedWrite()
	return attachHostProbeWithOverride(c, host, readOwnDisabled, tokensBase, overrideSig)
}

func attachHostProbeWithOverride(
	c *ui.Context,
	host ui.Element,
	readOwnDisabled func() bool,
	tokensBase ui.Reader[*theme.Tokens],
	overrideSig *ui.Signal[*ui.Theme],
) *hostProbe {
	initDis := false
	if readOwnDisabled != nil {
		initDis = ui.Untrack(readOwnDisabled)
	}
	p := &hostProbe{
		c:           c,
		alive:       true,
		tokensBase:  tokensBase,
		disPulse:    ui.NewSignal[uint64](0).OwnedWrite(),
		overrideSig: overrideSig,
		latestDis:   initDis,
		wasDisabled: initDis,
	}
	if curOv := overrideSig.Peek(); curOv != nil {
		p.latestHasOv = true
		p.latestOv = *curOv
	}
	ui.OnCleanup(func() {
		p.alive = false
		p.postGen++
	})

	host.Children(func() {
		probe := ui.Box().Style(
			s.Position(s.Absolute),
			s.Left(0),
			s.Top(0),
			s.Width(1),
			s.Height(1),
			s.Disabled(s.Skew(45, 45)),
		).IgnoreInput(true).AccessHidden(true)
		p.syncDisProbe = probe
		probe.Draw(func(pt *ui.Painter, _ ui.Rect) {
			dis := pt.Disabled()
			var pth *ui.Theme
			if probe.Valid() {
				probe.Children(func() {
					pth = ui.Untrack(c.Theme)
				})
			}
			if pth == nil {
				pth = pt.Theme()
			}
			var hasOv bool
			var ov ui.Theme
			if pth != nil {
				base := tokensBase.Peek()
				if !nativeThemeMatchesTokens(pth, base) {
					hasOv = true
					ov = *pth
				}
			}
			p.recordSample(dis, hasOv, ov)
		})
	})

	if readOwnDisabled != nil {
		// readOwnDisabled must be backed by a reactive Memo/Signal when passed.
		ui.Watch(readOwnDisabled, func(own, _ bool) {
			if p.alive && own != p.latestDis {
				p.latestDis = own
				p.disPulse.Set(p.disPulse.Peek() + 1)
			}
		})
	}
	return p
}

func (p *hostProbe) recordSample(dis bool, hasOv bool, ov ui.Theme) {
	if !p.alive {
		return
	}
	p.latestDis = dis
	p.latestHasOv = hasOv
	if hasOv {
		p.latestOv = ov
	} else {
		p.latestOv = ui.Theme{}
	}

	committedOv := p.overrideSig.Peek()
	ovMatches := (!hasOv && committedOv == nil) || (hasOv && committedOv != nil && *committedOv == ov)
	// Never wake a post-paint frame solely on false->true ancestor disable:
	// paint-time p.Disabled() and zero-frame SyncDisabled() already reflect it.
	// Wake on theme override changes or true->false re-enable after a committed disable.
	needsReenableWake := p.wasDisabled && !dis
	if ovMatches && !needsReenableWake {
		if dis {
			p.wasDisabled = true
		}
		if p.pending {
			p.pending = false
			p.postGen++
		}
		return
	}
	if p.pending {
		return
	}
	p.pending = true
	p.postGen++
	gen := p.postGen
	p.c.Post(func() {
		if !p.alive || gen != p.postGen {
			return
		}
		p.pending = false
		if p.latestDis {
			p.wasDisabled = true
		} else if p.wasDisabled {
			p.wasDisabled = false
			p.disPulse.Set(p.disPulse.Peek() + 1)
		}
		curOv := p.overrideSig.Peek()
		if p.latestHasOv {
			if curOv == nil || *curOv != p.latestOv {
				cp := p.latestOv
				p.overrideSig.Set(&cp)
			}
		} else if curOv != nil {
			p.overrideSig.Set(nil)
		}
	})
}

func (p *hostProbe) SyncDisabled() bool {
	if p == nil {
		return false
	}
	if p.syncDisProbe.Valid() {
		_, _, ok := p.syncDisProbe.WindowToLocal(0, 0)
		return !ok
	}
	return p.latestDis
}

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

func (p *hostProbe) Tokens() ui.Reader[*theme.Tokens] {
	return ui.NewMemo(func() *theme.Tokens {
		base := p.tokensBase.Get()
		if ov := p.overrideSig.Get(); ov != nil {
			return theme.TokensPtrFor(ov)
		}
		return base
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
// c.After timer so stopping an animation cancels its timer immediately.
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

func paceInterval(pace motion.FramePace, accelerated bool) time.Duration {
	fps := pace.EffectiveFPS(accelerated)
	if fps <= 0 {
		fps = 60
	}
	d := time.Duration(float64(time.Second) / float64(fps))
	if d < time.Millisecond {
		d = time.Millisecond
	}
	return d
}

func (fp *framePacer) Schedule(pace motion.FramePace, accelerated bool, capDelay time.Duration) {
	if !fp.alive || !fp.target.Valid() {
		return
	}
	d := paceInterval(pace, accelerated)
	if capDelay > 0 && capDelay < d {
		d = capDelay
	}
	now := fp.c.Now()
	targetDue := now.Add(d)
	if fp.cancel != nil && !fp.dueAt.After(targetDue) {
		return
	}
	fp.Cancel()
	fp.dueAt = targetDue
	fp.cancel = fp.c.After(d, func() {
		fp.cancel = nil
		fp.dueAt = time.Time{}
		if fp.alive && fp.target.Valid() {
			fp.target.Repaint()
		}
	})
}

func (fp *framePacer) Cancel() {
	if fp.cancel != nil {
		fp.cancel()
		fp.cancel = nil
	}
	fp.dueAt = time.Time{}
}

// versionedOwner pairs a comparable owner key with a monotonic invalidation
// revision so even same-event A -> nil -> A writes on a direct reactive source
// invalidate in-flight pointer presses before flush.
type versionedOwner[K comparable] struct {
	val K
	rev uint64
}

func newVersionedOwner[K comparable](rawRead func() K) *ui.Memo[versionedOwner[K]] {
	var rev uint64
	return ui.NewMemoFunc(func() versionedOwner[K] {
		rev++
		return versionedOwner[K]{val: rawRead(), rev: rev}
	}, nil)
}

// bindGuardedClick protects click activation against zero-frame disabled
// states, cross-button secondary/middle capture steals, and same-dispatch or
// same-event A -> nil -> A owner swaps while separating visual pressed state
// from commit authorization.
func bindGuardedClick[K comparable](
	c *ui.Context,
	el ui.Element,
	alive *bool,
	ownerReader ui.Reader[versionedOwner[K]],
	canActivate func(K) bool,
	syncUnavailable func() bool,
	onActivate func(K),
	onVisualPressed func(bool),
) {
	var (
		primaryDown    bool
		pressSnap      versionedOwner[K]
		fromPointer    bool
		commitSnap     versionedOwner[K]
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
		var zero versionedOwner[K]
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
				if (canActivate != nil && !canActivate(snapNow.val)) || (syncUnavailable != nil && syncUnavailable()) {
					primaryDown = false
					var zero versionedOwner[K]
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
				var zero versionedOwner[K]
				pressSnap = zero
				setVisual(false)
			}
		case ui.PointerRelease:
			setVisual(false)
			if ev.Button == 0 {
				liveSnap := ui.Untrack(ownerReader.Get)
				stale := !primaryDown ||
					(canActivate != nil && !canActivate(pressSnap.val)) ||
					liveSnap != pressSnap ||
					(syncUnavailable != nil && syncUnavailable())
				if stale {
					fromPointer = false
					var zero versionedOwner[K]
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
				var zero versionedOwner[K]
				pressSnap = zero
			}
		case ui.PointerCancel:
			setVisual(false)
			primaryDown = false
			fromPointer = false
			releaseBlocked = false
			var zero versionedOwner[K]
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
		if syncUnavailable != nil && syncUnavailable() {
			return
		}
		cur := ui.Untrack(ownerReader.Get)
		if fromPointer {
			fromPointer = false
			if cur != commitSnap {
				var zero versionedOwner[K]
				commitSnap = zero
				return
			}
			var zero versionedOwner[K]
			commitSnap = zero
		}
		if canActivate != nil && !canActivate(cur.val) {
			return
		}
		onActivate(cur.val)
	})
}

func sanitizePositive(v, fallback float32) float32 {
	if v <= 0 || math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
		return fallback
	}
	return v
}
