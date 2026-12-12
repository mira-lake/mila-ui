package slider

import (
	"math"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/slidercore"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func constFalse() bool         { return false }
func constTrue() bool          { return true }
func constEmptyString() string { return "" }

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
	if static {
		return constTrue, false
	}
	return constFalse, false
}

func optFloat64(static float64, fn func() float64) (read func() float64, dynamic bool) {
	if fn != nil {
		m := ui.NewMemoFunc(fn, slidercore.SameFloat)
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

func optInt(static int, fn func() int) (read func() int, dynamic bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	return func() int { return static }, false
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

func optMarks(static []SliderMark, fn func() []SliderMark) (read func() []SliderMark, dynamic bool) {
	if fn != nil {
		m := ui.NewMemoFunc(func() []SliderMark {
			return slices.Clone(fn())
		}, slices.Equal)
		return m.Get, true
	}
	cp := slices.Clone(static)
	return func() []SliderMark { return cp }, false
}

func listSource[T any, V ui.ListValue[T]](v V) (read func() []T, dynamic bool, initial []T) {
	switch x := any(v).(type) {
	case []T:
		cp := slices.Clone(x)
		return func() []T { return cp }, false, cp
	case func() []T:
		if x == nil {
			return func() []T { return nil }, false, nil
		}
		m := ui.NewMemoFunc(func() []T { return slices.Clone(x()) }, nil)
		return m.Get, true, ui.Untrack(m.Get)
	case *ui.Signal[[]T]:
		if x == nil {
			return func() []T { return nil }, false, nil
		}
		// Snapshot once per source notification so steady-state paint frames
		// perform zero slice clones while still tracking Notify() after in-place edits.
		m := ui.NewMemoFunc(func() []T { return slices.Clone(x.Get()) }, nil)
		return m.Get, true, ui.Untrack(m.Get)
	case *ui.Memo[[]T]:
		if x == nil {
			return func() []T { return nil }, false, nil
		}
		m := ui.NewMemoFunc(func() []T { return slices.Clone(x.Get()) }, nil)
		return m.Get, true, ui.Untrack(m.Get)
	case *ui.Async[[]T]:
		if x == nil {
			return func() []T { return nil }, false, nil
		}
		m := ui.NewMemoFunc(func() []T { return slices.Clone(x.Get()) }, nil)
		return m.Get, true, ui.Untrack(m.Get)
	default:
		return func() []T { return nil }, false, nil
	}
}

func combineReduce(local bool, fn func() bool) ui.Reader[bool] {
	if fn != nil {
		m := ui.NewMemo(fn)
		return motion.Reduced(m)
	}
	return motion.Reduced(local)
}

func resolveFloatSignal(static *ui.Signal[float64], fn func() *ui.Signal[float64], fallbackVal float64) (read func() *ui.Signal[float64], dynamic bool, fallback *ui.Signal[float64]) {
	fallback = ui.NewSignal(fallbackVal).OwnedWrite()
	if fn != nil {
		// Dynamic source: nil maps to an isolated local fallback signal, never
		// back to static, so A -> nil -> A cleanly retires active gestures and
		// bubbles without mutating A.
		origMemo := ui.NewMemo(fn)
		m := ui.NewMemo(func() *ui.Signal[float64] {
			if sig := origMemo.Get(); sig != nil {
				return sig
			}
			return fallback
		})
		return m.Get, true, fallback
	}
	if static != nil {
		return func() *ui.Signal[float64] { return static }, false, fallback
	}
	return func() *ui.Signal[float64] { return fallback }, false, fallback
}

func resolveStringSignal(static *ui.Signal[string], fn func() *ui.Signal[string]) (read func() *ui.Signal[string], dynamic bool, fallback *ui.Signal[string]) {
	fallback = ui.NewSignal("").OwnedWrite()
	if fn != nil {
		origMemo := ui.NewMemo(fn)
		m := ui.NewMemo(func() *ui.Signal[string] {
			if sig := origMemo.Get(); sig != nil {
				return sig
			}
			return fallback
		})
		return m.Get, true, fallback
	}
	if static != nil {
		return func() *ui.Signal[string] { return static }, false, fallback
	}
	return func() *ui.Signal[string] { return fallback }, false, fallback
}

// applyConditionalDisabled binds Disabled onto el only when the component
// explicitly requests disabled state or a reactive DisabledFunc, never
// overwriting caller-chained Disabled(true) with a static false.
func applyConditionalDisabled(el ui.Element, static bool, fn func() bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		el.Disabled(m)
		return
	}
	if static {
		el.Disabled(true)
	}
}

func bindLabel(el ui.Element, static string, fn func() string) {
	if fn != nil {
		m := ui.NewMemo(fn)
		el.Label(m)
		return
	}
	if static != "" {
		el.Label(static)
	}
}

func resolveColor(t *ui.Theme, c s.Color) s.Color {
	if t != nil && c.Themed() {
		return t.Resolve(c)
	}
	return c
}

func resolvePaintTokens(tok *theme.Tokens, native *ui.Theme) *theme.Tokens {
	if native != nil && (tok == nil || tok.Native == nil || *native != *tok.Native) {
		return theme.TokensPtrFor(native)
	}
	if tok == nil {
		return theme.TokensPtrFor(nil)
	}
	return tok
}

func nativeThemeSpace(tok *theme.Tokens, n float32) float32 {
	if tok != nil && tok.Native != nil {
		return tok.Native.Space(n)
	}
	return n * 4
}

func readElementDirection(c *ui.Context, el ui.Element) ui.Direction {
	dir := c.Direction()
	if el.Valid() {
		el.Children(func() {
			dir = ui.Untrack(c.Direction)
		})
	}
	return dir
}

func watchElementRTL(c *ui.Context, el ui.Element, onChange ...func(bool)) ui.Reader[bool] {
	initRTL := ui.Untrack(func() ui.Direction { return readElementDirection(c, el) }) == ui.RightToLeft
	rtlSig := ui.NewSignal(initRTL).OwnedWrite()
	initialized := false
	ui.Watch(func() ui.Direction {
		return readElementDirection(c, el)
	}, func(next, _ ui.Direction) {
		rtl := next == ui.RightToLeft
		rtlSig.Set(rtl)
		if initialized {
			for _, fn := range onChange {
				if fn != nil {
					fn(rtl)
				}
			}
		}
		initialized = true
	})
	return rtlSig
}

func sameThemePtr(a, b *ui.Theme) bool {
	if a == b {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}

var disabledSentinelStyle = s.Of(
	s.Position(s.Absolute),
	s.Left(0),
	s.Top(0),
	s.Width(0),
	s.Height(0),
	s.Disabled(s.Pose(s.Transform{SkewX: 45, SkewY: 45})),
)

func mountDisabledSentinel(host ui.Element) ui.Element {
	if !host.Valid() {
		return ui.Element{}
	}
	var sentinel ui.Element
	func() {
		defer func() { _ = recover() }()
		host.Children(func() {
			sentinel = ui.Box().
				Style(disabledSentinelStyle).
				PassThrough(true).
				IgnoreInput(true).
				AccessHidden(true).
				DimDisabled(false)
		})
	}()
	return sentinel
}

// sentinelDisabledNow reports whether host or any ancestor currently has native
// Disabled applied synchronously (before the next paint), without moving focus.
func sentinelDisabledNow(host, sentinel ui.Element) bool {
	if !host.Valid() || !sentinel.Valid() {
		return false
	}
	_, _, ok := sentinel.WindowToLocal(0, 0)
	return !ok
}

// paintStateProbe observes effective ancestor/caller disabled state and dynamic
// ui.Themed(signal) subtree themes from passive child nodes without writing
// signals synchronously inside Draw or clobbering caller Draw handlers.
type paintStateProbe struct {
	host        ui.Element
	sentinel    ui.Element
	disabledSig *ui.Signal[bool]
	themeSig    *ui.Signal[*ui.Theme]
	baseTokens  ui.Reader[*theme.Tokens]
	sampledDis  bool
	alive       bool

	pending       bool
	postGen       uint64
	pendingExtDis bool
	pendingTheme  *ui.Theme
	postFn        func(func())
}

type paintProbeOptions struct {
	onDisabled         func(bool)
	shouldPostDisabled func(dis bool) bool
	onDrawSample       func(painter *ui.Painter, disabled bool)
}

func (p *paintStateProbe) sample(painter *ui.Painter, dis bool, nt *ui.Theme, optDisabled func() bool, o paintProbeOptions) {
	if p == nil || !p.alive {
		return
	}
	p.sampledDis = dis
	if o.onDrawSample != nil {
		o.onDrawSample(painter, dis)
	}
	// Track only external (ancestor or caller-chained) disabled state in
	// disabledSig so option-level DisabledFunc never suffers a 1-frame
	// post lag when toggling off.
	optDis := optDisabled != nil && ui.Untrack(optDisabled)
	extDis := dis && !optDis
	disChanged := extDis != p.disabledSig.Peek()
	if disChanged && o.shouldPostDisabled != nil && !o.shouldPostDisabled(dis) {
		disChanged = false
	}

	base := p.baseTokens.Peek()
	var desiredTheme *ui.Theme
	if nt != nil && (base == nil || base.Native == nil || *nt != *base.Native) {
		cp := *nt
		desiredTheme = &cp
	}
	themeChanged := !sameThemePtr(desiredTheme, p.themeSig.Peek())

	if !disChanged && !themeChanged {
		// Sample matches already-committed state: cancel any stale in-flight
		// Post queued by an intermediate sample (A -> B -> A).
		if p.pending {
			p.pending = false
			p.postGen++
		}
		return
	}
	nextExtDis := p.disabledSig.Peek()
	if disChanged {
		nextExtDis = extDis
	}
	nextTheme := p.themeSig.Peek()
	if themeChanged {
		nextTheme = desiredTheme
	}
	if p.pending && p.pendingExtDis == nextExtDis && sameThemePtr(p.pendingTheme, nextTheme) {
		return
	}
	p.postGen++
	gen := p.postGen
	p.pending = true
	p.pendingExtDis = nextExtDis
	p.pendingTheme = nextTheme
	post := p.postFn
	if post == nil {
		return
	}
	post(func() {
		if !p.alive || gen != p.postGen {
			return
		}
		p.pending = false
		if disChanged && nextExtDis != p.disabledSig.Peek() {
			p.disabledSig.Set(nextExtDis)
			if o.onDisabled != nil {
				o.onDisabled(nextExtDis)
			}
		}
		if themeChanged && !sameThemePtr(nextTheme, p.themeSig.Peek()) {
			p.themeSig.Set(nextTheme)
		}
	})
}

func attachPaintStateProbe(c *ui.Context, host ui.Element, optDisabled func() bool, onDisabled func(bool)) *paintStateProbe {
	return attachPaintStateProbeWith(c, host, optDisabled, paintProbeOptions{onDisabled: onDisabled})
}

func attachPaintStateProbeWith(c *ui.Context, host ui.Element, optDisabled func() bool, o paintProbeOptions) *paintStateProbe {
	initDis := false
	if optDisabled != nil {
		initDis = ui.Untrack(optDisabled)
	}
	p := &paintStateProbe{
		host:        host,
		disabledSig: ui.NewSignal(false).OwnedWrite(),
		themeSig:    ui.NewSignalFunc[*ui.Theme](nil, sameThemePtr).OwnedWrite(),
		baseTokens:  theme.TokensOf(),
		sampledDis:  initDis,
		alive:       true,
		postFn:      c.Post,
	}
	if !host.Valid() {
		return p
	}
	p.sentinel = mountDisabledSentinel(host)
	ui.OnCleanup(func() {
		p.alive = false
		p.pending = false
		p.postGen++
	})

	host.Children(func() {
		ui.Box().Style(
			s.Position(s.Absolute),
			s.Top(0), s.Left(0),
			s.Width(1), s.Height(1),
		).PassThrough(true).IgnoreInput(true).AccessHidden(true).DimDisabled(false).
			Draw(func(painter *ui.Painter, _ ui.Rect) {
				p.sample(painter, painter.Disabled(), painter.Theme(), optDisabled, o)
			})
	})

	return p
}

// PaintDisabled returns the disabled flag observed during painting.
func (p *paintStateProbe) PaintDisabled() bool {
	return p.disabledSig.Get()
}

// DisabledNow reports live synchronous inherited disabled state (zero-frame,
// without moving focus) so event handlers reject input immediately after an
// ancestor disables the control before the next paint.
func (p *paintStateProbe) DisabledNow() bool {
	if p == nil {
		return false
	}
	if p.host.Valid() && p.sentinel.Valid() {
		return sentinelDisabledNow(p.host, p.sentinel)
	}
	return p.sampledDis
}

// PeekPaintDisabled reads the painted disabled flag without subscribing.
func (p *paintStateProbe) PeekPaintDisabled() bool {
	return p.DisabledNow()
}

// Tokens returns the effective tokens for this subtree.
func (p *paintStateProbe) Tokens() *theme.Tokens {
	base := p.baseTokens.Get()
	if nt := p.themeSig.Get(); nt != nil {
		return resolvePaintTokens(base, nt)
	}
	return base
}

// PeekTokens reads the effective tokens without subscribing.
func (p *paintStateProbe) PeekTokens() *theme.Tokens {
	base := p.baseTokens.Peek()
	if nt := p.themeSig.Peek(); nt != nil {
		return resolvePaintTokens(base, nt)
	}
	return base
}

// ForPainter resolves the tokens for this paint pass.
func (p *paintStateProbe) ForPainter(painter *ui.Painter) *theme.Tokens {
	base := p.baseTokens.Peek()
	if painter != nil {
		return resolvePaintTokens(base, painter.Theme())
	}
	return base
}

// ambientPacer schedules cancelable paint-only repaints matching a resolved
// motion.FramePace so pausing, hiding, clipping, disabling, or unmounting
// stops scheduled wakeups immediately without residual timers.
type ambientPacer struct {
	c      *ui.Context
	el     ui.Element
	alive  bool
	cancel func()
	dueAt  time.Time
	fire   func()
}

func newAmbientPacer(c *ui.Context, el ui.Element) *ambientPacer {
	ap := &ambientPacer{
		c:     c,
		el:    el,
		alive: true,
	}
	ap.fire = func() {
		ap.cancel = nil
		ap.dueAt = time.Time{}
		if ap.alive && ap.el.Valid() {
			ap.el.Repaint()
		}
	}
	ui.OnCleanup(func() {
		ap.alive = false
		ap.stop()
	})
	return ap
}

func (ap *ambientPacer) stop() {
	if ap.cancel != nil {
		ap.cancel()
		ap.cancel = nil
		ap.dueAt = time.Time{}
	}
}

func (ap *ambientPacer) request(p *ui.Painter, pace motion.FramePace) {
	if !ap.alive || p == nil {
		ap.stop()
		return
	}
	fps := pace.EffectiveFPS(p.Accelerated())
	if fps <= 0 {
		ap.stop()
		p.AnimationFrame()
		return
	}
	delay := motion.BoundedFrameDelay(fps, time.Hour)
	now := p.Now()
	at := now.Add(delay)
	if ap.cancel != nil && !at.Before(ap.dueAt) {
		return
	}
	ap.stop()
	ap.dueAt = at
	ap.cancel = ap.c.After(delay, ap.fire)
}

// pointerLocalPos maps ev.Window into el's layout box via WindowToLocal so
// dragging tracks 1:1 under scaled or transformed ancestors. Non-finite inverse
// results from extreme distant window coordinates saturate cleanly so sliders
// clamp to endpoints without NaN propagation.
func pointerLocalPos(el ui.Element, ev ui.PointerEvent) (lx, ly float32, ok bool) {
	if el.Valid() {
		x, y, valid := el.WindowToLocal(ev.Window.X, ev.Window.Y)
		if valid {
			if slidercore.IsFinite32(x) && slidercore.IsFinite32(y) {
				return x, y, true
			}
			// Extreme window coordinates (e.g., ±MaxFloat32 under a scale < 1)
			// can overflow float32 during inverse transform. Preserve direction.
			lx = sanitizeExtremeCoord(x, ev.Window.X)
			ly = sanitizeExtremeCoord(y, ev.Window.Y)
			return lx, ly, true
		}
	}
	return sanitizeExtremeCoord(ev.X, ev.Window.X), sanitizeExtremeCoord(ev.Y, ev.Window.Y), true
}

func sanitizeExtremeCoord(v, fallback float32) float32 {
	if slidercore.IsFinite32(v) {
		return v
	}
	const big = 1e9
	if math.IsInf(float64(v), 1) || (!math.IsNaN(float64(fallback)) && fallback > 0) {
		return big
	}
	if math.IsInf(float64(v), -1) || (!math.IsNaN(float64(fallback)) && fallback < 0) {
		return -big
	}
	return 0
}

func isSliderKey(k ui.Key, mods ui.Modifiers) bool {
	if mods != 0 {
		return false
	}
	switch k {
	case ui.KeyLeft, ui.KeyRight, ui.KeyUp, ui.KeyDown, ui.KeyPageUp, ui.KeyPageDown, ui.KeyHome, ui.KeyEnd:
		return true
	}
	return false
}

func isSliderStepKey(ev ui.InputEvent) bool {
	return ev.Kind == ui.InputKeyDown && isSliderKey(ev.Key, ev.Mods)
}

func sliderKeyAction(key ui.Key, rtl bool) (slidercore.KeyAction, bool) {
	if rtl {
		switch key {
		case ui.KeyLeft:
			key = ui.KeyRight
		case ui.KeyRight:
			key = ui.KeyLeft
		}
	}
	switch key {
	case ui.KeyLeft, ui.KeyDown:
		return slidercore.KeyStepBack, true
	case ui.KeyRight, ui.KeyUp:
		return slidercore.KeyStepForward, true
	case ui.KeyPageDown:
		return slidercore.KeyPageBack, true
	case ui.KeyPageUp:
		return slidercore.KeyPageForward, true
	case ui.KeyHome:
		return slidercore.KeyHome, true
	case ui.KeyEnd:
		return slidercore.KeyEnd, true
	default:
		return 0, false
	}
}

// singleApplyKey computes the next snapped value for a single-thumb slider
// keyboard action, handling NaN recovery and step quantization cleanly.
func singleApplyKey(cur, minVal, maxVal, step float64, action slidercore.KeyAction) (float64, bool) {
	if !slidercore.IsFinite64(minVal) || !slidercore.IsFinite64(maxVal) || maxVal <= minVal {
		return cur, false
	}
	if math.IsNaN(cur) {
		cur = minVal
	}
	keyStep, pageStep := slidercore.StepSizes(minVal, maxVal, step)
	var target float64
	switch action {
	case slidercore.KeyStepBack:
		target = cur - keyStep
	case slidercore.KeyStepForward:
		target = cur + keyStep
	case slidercore.KeyPageBack:
		target = cur - pageStep
	case slidercore.KeyPageForward:
		target = cur + pageStep
	case slidercore.KeyHome:
		target = minVal
	case slidercore.KeyEnd:
		target = maxVal
	default:
		return cur, false
	}
	next := slidercore.SnapValue(target, minVal, maxVal, step)
	if slidercore.SameFloat(next, cur) {
		return cur, false
	}
	return next, true
}

func valueAtTrackX(localX, width, inset float32, rtl bool, minVal, maxVal, step float64) float64 {
	f := slidercore.RangeRawFraction(localX, width, inset, rtl)
	if f < 0 {
		f = 0
	} else if f > 1 {
		f = 1
	}
	span := maxVal - minVal
	var raw float64
	if math.IsInf(span, 0) {
		half := maxVal*0.5 - minVal*0.5
		raw = minVal + float64(f)*half + float64(f)*half
	} else {
		raw = minVal + float64(f)*span
	}
	return slidercore.SnapValue(raw, minVal, maxVal, step)
}

func accessStepFor(minVal, maxVal, step float64) float64 {
	if step > 0 {
		return step
	}
	keyStep, _ := slidercore.StepSizes(minVal, maxVal, 0)
	return keyStep
}

func sameScale(minA, maxA, stepA, minB, maxB, stepB float64) bool {
	return slidercore.SameFloat(minA, minB) &&
		slidercore.SameFloat(maxA, maxB) &&
		slidercore.SameFloat(stepA, stepB)
}

func toStyleAlign(a slidercore.Align) s.Alignment {
	switch a {
	case slidercore.AlignStart:
		return s.Start
	case slidercore.AlignEnd:
		return s.End
	default:
		return s.Center
	}
}
