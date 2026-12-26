package motion

import (
	"math"
	"sync"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	// FPSAuto follows the native display refresh rate on accelerated surfaces.
	FPSAuto float32 = 0
	// FPS30 requests up to thirty paint frames per second.
	FPS30 float32 = 30
	// FPS60 requests up to sixty paint frames per second.
	FPS60 float32 = 60
	// FPS120 requests up to one hundred twenty paint frames per second.
	FPS120 float32 = 120

	defaultColorTransitionDuration = 120 * time.Millisecond
)

var (
	// EaseOutExpo is the shared calm ease-out curve cubic-bezier(0.22, 1, 0.36, 1)
	// used for blur-and-rise entrances and edge-panel reveals.
	EaseOutExpo = ui.CubicBezier(0.22, 1, 0.36, 1)

	// SpringRow is the shared finite position spring for collection row movement.
	SpringRow = ui.Animation{Spring: ui.SpringOptions{Duration: 320 * time.Millisecond, Bounce: 0.06}}

	// SpringNumericDefault is the balanced spring for inline numeric readouts.
	SpringNumericDefault = ui.Animation{Spring: ui.SpringOptions{Duration: 260 * time.Millisecond, Bounce: 0.06}}

	// SpringNumericCompact is the brisker spring for compact count badges and pills.
	SpringNumericCompact = ui.Animation{Spring: ui.SpringOptions{Duration: 240 * time.Millisecond, Bounce: 0.14}}

	// SpringNumericMetric is the deliberate zero-bounce spring for large KPI metrics.
	SpringNumericMetric = ui.Animation{Spring: ui.SpringOptions{Duration: 320 * time.Millisecond}}
)

// Cadence selects the automatic software-rendering budget.
type Cadence uint8

const (
	// CadenceInteractive allows sixty software frames per second for responsive motion.
	CadenceInteractive Cadence = iota
	// CadenceAmbient allows thirty software frames per second for continuous effects.
	CadenceAmbient
)

// Policy configures paint pacing and reduced motion for a window.
type Policy struct {
	// MaxFPS selects a foreground rate. Nonpositive and nonfinite values select FPSAuto.
	MaxFPS float32
	// NoBackgroundThrottle disables the additional thirty FPS cap for inactive windows.
	NoBackgroundThrottle bool
	// ReduceMotion requests reduced motion throughout the window.
	ReduceMotion bool
}

// PolicySource is what Adopt accepts: a static Policy, a function returning
// one, or a signal or memo holding one.
type PolicySource interface {
	Policy | func() Policy | *ui.Signal[Policy] | *ui.Memo[Policy]
}

// FramePace contains resolved paint rates for capture or Peek by a Draw callback.
type FramePace struct {
	// FPS is the accelerated rate. Nonpositive or nonfinite values follow the display.
	FPS float32
	// SoftwareFPS further limits the software rate. Nonpositive or nonfinite values use FPS.
	SoftwareFPS float32
}

func (p FramePace) normalized() FramePace {
	if !uimath.FinitePositive(p.FPS) {
		p.FPS = FPSAuto
	}
	if !uimath.FinitePositive(p.SoftwareFPS) {
		p.SoftwareFPS = 0
	}
	return p
}

// Cap limits both rates to a finite positive content frame rate.
func (p FramePace) Cap(fps float32) FramePace {
	p = p.normalized()
	if uimath.FinitePositive(fps) {
		if p.FPS == 0 || p.FPS > fps {
			p.FPS = fps
		}
		if p.SoftwareFPS > fps {
			p.SoftwareFPS = fps
		}
	}
	return p
}

// EffectiveFPS returns the paint rate for the current renderer.
func (p FramePace) EffectiveFPS(accelerated bool) float32 {
	p = p.normalized()
	if accelerated || p.SoftwareFPS <= 0 {
		return p.FPS
	}
	if p.FPS > 0 && p.FPS < p.SoftwareFPS {
		return p.FPS
	}
	return p.SoftwareFPS
}

func normalizePolicy(p Policy) Policy {
	if !uimath.FinitePositive(p.MaxFPS) {
		p.MaxFPS = FPSAuto
	}
	return p
}

// PaceFor computes the resolved paint rates from policy, cadence, and window
// activity without accessing a window context.
func PaceFor(policy Policy, cadence Cadence, windowActive bool) FramePace {
	policy = normalizePolicy(policy)
	pace := FramePace{FPS: policy.MaxFPS, SoftwareFPS: policy.MaxFPS}
	if policy.MaxFPS == FPSAuto {
		pace.SoftwareFPS = FPS60
		if cadence == CadenceAmbient {
			pace.SoftwareFPS = FPS30
		}
	}
	if !policy.NoBackgroundThrottle && !windowActive {
		return pace.Cap(FPS30)
	}
	return pace
}

// ColorTransition returns a short paint-only color transition separated from
// spring pose transitions so reduced-motion overrides and interactive color
// feedback stay independent. Nonpositive durations default to 120ms.
func ColorTransition(dur time.Duration) *ui.Transition {
	if dur <= 0 {
		dur = defaultColorTransitionDuration
	}
	return &ui.Transition{
		Animation: ui.Animation{Duration: dur, Ease: ui.EaseOut},
		Colors:    true,
	}
}

// PoseTransition returns a pose-only transition using anim so spring poses stay
// decoupled from color transitions on elements that animate both.
func PoseTransition(anim ui.Animation) *ui.Transition {
	return &ui.Transition{
		Animation: anim,
		Pose:      true,
	}
}

// Animate returns a reactive style attribute applying tr while reduced motion
// is inactive and clearing it immediately when local, window, or system reduced
// motion holds. A nil tr returns an empty attribute.
func Animate[V ui.BoolValue](tr *ui.Transition, reduce V) s.Attr {
	if tr == nil {
		return s.Attr{}
	}
	return animate(tr, reducedReader(readers.Bool(reduce)))
}

func animate(tr *ui.Transition, reduced ui.Reader[bool]) s.Attr {
	attr := ui.Animate(tr)
	return s.Dynamic(func() s.Attr {
		if reduced.Get() {
			return s.Attr{}
		}
		return attr
	})
}

type policyScope struct {
	gen           uint64
	providers     int
	readers       int
	sig           *ui.Signal[Policy]
	genSig        *ui.Signal[uint64]
	reduced       windowReducedReader
	interactive   windowPaceReader
	ambient       windowPaceReader
	releaseReader func()
}

type constBoolReader bool

// Get reads the fixed flag.
func (r *constBoolReader) Get() bool { return bool(*r) }

// Peek reads the fixed flag without subscribing.
func (r *constBoolReader) Peek() bool { return bool(*r) }

var alwaysReduced constBoolReader = true

type windowReducedReader struct {
	c  *ui.Context
	sc *policyScope
}

// Get reads the window motion preference and tracks dependencies.
func (r *windowReducedReader) Get() bool {
	if r.sc.sig.Get().ReduceMotion {
		return true
	}
	return r.c.Preferences().ReduceMotion
}

// Peek reads the window motion preference without subscribing.
func (r *windowReducedReader) Peek() bool {
	if r.sc.sig.Peek().ReduceMotion {
		return true
	}
	return ui.Untrack(func() bool { return r.c.Preferences().ReduceMotion })
}

type scopedReducedReader struct {
	window ui.Reader[bool]
	tokens ui.Reader[*theme.Tokens]
}

// Get reads the combined window and scoped-theme motion preference and tracks dependencies.
func (r *scopedReducedReader) Get() bool {
	if r.window.Get() {
		return true
	}
	tok := r.tokens.Get()
	return tok != nil && tok.ReduceMotion
}

// Peek reads the combined window and scoped-theme motion preference without subscribing.
func (r *scopedReducedReader) Peek() bool {
	if r.window.Peek() {
		return true
	}
	tok := r.tokens.Peek()
	return tok != nil && tok.ReduceMotion
}

type localReducedReader struct {
	base ui.Reader[bool]
	read func() bool
}

// Get reads the effective motion preference and tracks dependencies.
func (r *localReducedReader) Get() bool {
	return r.read() || r.base.Get()
}

// Peek reads the effective motion preference without subscribing.
func (r *localReducedReader) Peek() bool {
	return ui.Untrack(r.read) || r.base.Peek()
}

type windowPaceReader struct {
	c       *ui.Context
	sc      *policyScope
	cadence Cadence
}

// Get reads the window frame policy and tracks dependencies.
func (r *windowPaceReader) Get() FramePace {
	policy := r.sc.sig.Get()
	active := true
	if !policy.NoBackgroundThrottle {
		active = r.c.WindowActive().Get()
	}
	return PaceFor(policy, r.cadence, active)
}

// Peek reads the window frame policy without subscribing.
func (r *windowPaceReader) Peek() FramePace {
	policy := r.sc.sig.Peek()
	active := true
	if !policy.NoBackgroundThrottle {
		active = r.c.WindowActive().Peek()
	}
	return PaceFor(policy, r.cadence, active)
}

var (
	scopesMu sync.Mutex
	scopes   = map[*ui.Context]*policyScope{}
)

// ActiveScopeCount returns the number of windows currently holding an active
// motion policy scope (from Adopt or live policy/reduced/pace readers).
func ActiveScopeCount() int {
	scopesMu.Lock()
	n := len(scopes)
	scopesMu.Unlock()
	return n
}

func getOrCreateScopeLocked(c *ui.Context) *policyScope {
	sc := scopes[c]
	if sc == nil {
		sc = &policyScope{
			sig:    ui.NewSignal(Policy{}).OwnedWrite(),
			genSig: ui.NewSignal(uint64(0)).OwnedWrite(),
		}
		sc.reduced = windowReducedReader{c: c, sc: sc}
		sc.interactive = windowPaceReader{c: c, sc: sc, cadence: CadenceInteractive}
		sc.ambient = windowPaceReader{c: c, sc: sc, cadence: CadenceAmbient}
		sc.releaseReader = func() {
			scopesMu.Lock()
			if sc.readers > 0 {
				sc.readers--
			}
			if sc.providers == 0 && sc.readers == 0 && scopes[c] == sc {
				delete(scopes, c)
			}
			scopesMu.Unlock()
		}
		scopes[c] = sc
	}
	return sc
}

func retainReaderScope(c *ui.Context) *policyScope {
	scopesMu.Lock()
	sc := getOrCreateScopeLocked(c)
	sc.readers++
	scopesMu.Unlock()
	ui.OnCleanup(sc.releaseReader)
	return sc
}

func policySourceReader(src any) (read func() Policy, dynamic bool, initial Policy) {
	switch x := src.(type) {
	case Policy:
		norm := normalizePolicy(x)
		return func() Policy { return norm }, false, norm
	case func() Policy:
		if x == nil {
			return func() Policy { return Policy{} }, false, Policy{}
		}
		fn := func() Policy { return normalizePolicy(x()) }
		readers.Untrack(func() { initial = fn() })
		return fn, true, initial
	case *ui.Signal[Policy]:
		if x == nil {
			return func() Policy { return Policy{} }, false, Policy{}
		}
		return func() Policy { return normalizePolicy(x.Get()) }, true, normalizePolicy(x.Peek())
	case *ui.Memo[Policy]:
		if x == nil {
			return func() Policy { return Policy{} }, false, Policy{}
		}
		return func() Policy { return normalizePolicy(x.Get()) }, true, normalizePolicy(x.Peek())
	default:
		return func() Policy { return Policy{} }, false, Policy{}
	}
}

// Adopt installs a static or reactive motion policy for the current window and
// restores the zero policy when the adopting owner disposes. Repeated Adopt
// calls supersede earlier registrations cleanly while keeping existing readers
// connected across late adoption and provider remounts. For frequent updates,
// adopt one reactive source and update its value.
func Adopt[V PolicySource](policy V) {
	adoptPolicy(policy)
}

func packPolicy(p Policy) uint64 {
	bits := uint64(math.Float32bits(p.MaxFPS)) << 2
	if p.NoBackgroundThrottle {
		bits |= 1 << 0
	}
	if p.ReduceMotion {
		bits |= 1 << 1
	}
	return bits
}

func unpackPolicy(bits uint64) Policy {
	return Policy{
		MaxFPS:               math.Float32frombits(uint32(bits >> 2)),
		NoBackgroundThrottle: bits&(1<<0) != 0,
		ReduceMotion:         bits&(1<<1) != 0,
	}
}

func adoptPolicy(policy any) {
	c := ui.Current()
	read, dynamic, initial := policySourceReader(policy)

	scopesMu.Lock()
	sc := getOrCreateScopeLocked(c)
	sc.providers++
	sc.gen++
	gen := sc.gen
	scopesMu.Unlock()

	sc.genSig.Set(gen)
	sc.sig.Set(initial)

	if dynamic {
		const inactivePolicySentinel = uint64(1) << 63
		readers.WatchUint64(func() uint64 {
			// Retired providers release their source and stop tracking generations.
			if sc.genSig.Peek() != gen {
				read = nil
				return inactivePolicySentinel
			}
			_ = sc.genSig.Get()
			return packPolicy(read())
		}, func(bits, _ uint64) {
			if bits == inactivePolicySentinel {
				return
			}
			scopesMu.Lock()
			active := sc.gen == gen
			scopesMu.Unlock()
			if active {
				sc.sig.Set(unpackPolicy(bits))
			}
		})
	}

	ui.OnCleanup(func() {
		scopesMu.Lock()
		if sc.providers > 0 {
			sc.providers--
		}
		active := sc.gen == gen
		var nextGen uint64
		if active {
			sc.gen++
			nextGen = sc.gen
		}
		if sc.providers == 0 && sc.readers == 0 && scopes[c] == sc {
			delete(scopes, c)
		}
		scopesMu.Unlock()
		if active {
			sc.genSig.Set(nextGen)
			sc.sig.Set(Policy{})
		}
	})
}

// PolicyOf returns a stable reactive reader for the current window's motion
// policy. Call it once in a component body; it observes late Adopt calls and
// provider remounts without remounting the reading component.
func PolicyOf() ui.Reader[Policy] {
	return retainReaderScope(ui.Current()).sig
}

// Reduced returns a reactive reader combining scoped theme, window policy, and
// system reduced-motion preferences. Call it once in a component body, read Get
// inside reactive bindings or effects, and Peek inside Draw callbacks or
// handlers.
func Reduced() ui.Reader[bool] {
	return scopedReduced()
}

func scopedReduced() ui.Reader[bool] {
	var base ui.Reader[bool] = &retainReaderScope(ui.Current()).reduced
	if theme.HasScope() {
		base = &scopedReducedReader{
			window: base,
			tokens: theme.TokensOf(),
		}
	}
	return base
}

func reducedReader(read func() bool, dynamic, initial bool) ui.Reader[bool] {
	if !dynamic && initial {
		return &alwaysReduced
	}
	base := scopedReduced()
	if !dynamic {
		return base
	}
	return &localReducedReader{base: base, read: read}
}

// PaceOf returns a reactive reader resolving the window's paint rates for
// cadence. Call it once in a component body, read Get inside reactive bindings
// or effects, and Peek inside Draw callbacks when calling RequestFrame.
func PaceOf(cadence Cadence) ui.Reader[FramePace] {
	sc := retainReaderScope(ui.Current())
	if cadence == CadenceAmbient {
		return &sc.ambient
	}
	return &sc.interactive
}

// RequestFrame requests another paint on p at the resolved rate.
func RequestFrame(p *ui.Painter, pace FramePace) {
	if p == nil {
		return
	}
	if fps := pace.EffectiveFPS(p.Accelerated()); fps > 0 {
		p.AnimationFrameRate(fps)
	} else {
		p.AnimationFrame()
	}
}
