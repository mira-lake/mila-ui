package status

import (
	"reflect"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// currentContextOrNil returns the active MyGo window context when called inside
// a window lifecycle callback, or nil when called outside any window.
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

var (
	probeOverlayStyle = s.Of(
		s.Position(s.Absolute),
		s.Insets(0),
		s.MinWidth(1),
		s.MinHeight(1),
	)
	fullCanvasStyle = s.Of(
		s.Position(s.Absolute),
		s.Insets(0),
	)
)

func constEmptyString() string { return "" }
func constFalse() bool         { return false }
func constTrue() bool          { return true }

func stringSource[S ui.StringValue](v S) (read func() string, dynamic bool, initial string) {
	switch x := any(v).(type) {
	case string:
		if x == "" {
			return constEmptyString, false, ""
		}
		return func() string { return x }, false, x
	case func() string:
		if x == nil {
			return constEmptyString, false, ""
		}
		m := ui.NewMemo(x)
		return m.Get, true, m.Peek()
	case *ui.Signal[string]:
		if x == nil {
			return constEmptyString, false, ""
		}
		return x.Get, true, x.Peek()
	case *ui.Memo[string]:
		if x == nil {
			return constEmptyString, false, ""
		}
		return x.Get, true, x.Peek()
	case *ui.Async[string]:
		if x == nil {
			return constEmptyString, false, ""
		}
		return x.Get, true, x.Peek()
	default:
		val := reflect.ValueOf(v).String()
		if val == "" {
			return constEmptyString, false, ""
		}
		return func() string { return val }, false, val
	}
}

func boolSource[B ui.BoolValue](v B) (read func() bool, dynamic bool, initial bool) {
	switch x := any(v).(type) {
	case bool:
		if x {
			return constTrue, false, true
		}
		return constFalse, false, false
	case func() bool:
		if x == nil {
			return constFalse, false, false
		}
		m := ui.NewMemo(x)
		return m.Get, true, m.Peek()
	case *ui.Signal[bool]:
		if x == nil {
			return constFalse, false, false
		}
		return x.Get, true, x.Peek()
	case *ui.Memo[bool]:
		if x == nil {
			return constFalse, false, false
		}
		return x.Get, true, x.Peek()
	case *ui.Async[bool]:
		if x == nil {
			return constFalse, false, false
		}
		return x.Get, true, x.Peek()
	default:
		if reflect.ValueOf(v).Bool() {
			return constTrue, false, true
		}
		return constFalse, false, false
	}
}

func floatSource[F ui.FloatValue](v F) (read func() float64, dynamic bool, initial float64) {
	switch x := any(v).(type) {
	case float64:
		return func() float64 { return x }, false, x
	case float32:
		val := float64(x)
		return func() float64 { return val }, false, val
	case int:
		val := float64(x)
		return func() float64 { return val }, false, val
	case func() float64:
		if x == nil {
			return func() float64 { return 0 }, false, 0
		}
		m := ui.NewMemo(x)
		return m.Get, true, m.Peek()
	case *ui.Signal[float64]:
		if x == nil {
			return func() float64 { return 0 }, false, 0
		}
		return x.Get, true, x.Peek()
	case *ui.Memo[float64]:
		if x == nil {
			return func() float64 { return 0 }, false, 0
		}
		return x.Get, true, x.Peek()
	case *ui.Async[float64]:
		if x == nil {
			return func() float64 { return 0 }, false, 0
		}
		return x.Get, true, x.Peek()
	default:
		rv := reflect.ValueOf(v)
		switch rv.Kind() {
		case reflect.Float32, reflect.Float64:
			val := rv.Float()
			return func() float64 { return val }, false, val
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			val := float64(rv.Int())
			return func() float64 { return val }, false, val
		default:
			return func() float64 { return 0 }, false, 0
		}
	}
}

func colorSource[C s.ColorValue](v C) (read func() s.Color, dynamic bool, initial s.Color) {
	switch x := any(v).(type) {
	case s.Color:
		return func() s.Color { return x }, false, x
	case func() s.Color:
		if x == nil {
			return func() s.Color { return s.Color{} }, false, s.Color{}
		}
		m := ui.NewMemo(x)
		return m.Get, true, m.Peek()
	case *ui.Signal[s.Color]:
		if x == nil {
			return func() s.Color { return s.Color{} }, false, s.Color{}
		}
		return x.Get, true, x.Peek()
	case *ui.Memo[s.Color]:
		if x == nil {
			return func() s.Color { return s.Color{} }, false, s.Color{}
		}
		return x.Get, true, x.Peek()
	case *ui.Async[s.Color]:
		if x == nil {
			return func() s.Color { return s.Color{} }, false, s.Color{}
		}
		return x.Get, true, x.Peek()
	default:
		return func() s.Color { return s.Color{} }, false, s.Color{}
	}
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
		return m.Get, true, m.Peek()
	case *ui.Signal[[]T]:
		if x == nil {
			return func() []T { return nil }, false, nil
		}
		m := ui.NewMemoFunc(func() []T { return slices.Clone(x.Get()) }, nil)
		return m.Get, true, m.Peek()
	case *ui.Memo[[]T]:
		if x == nil {
			return func() []T { return nil }, false, nil
		}
		m := ui.NewMemoFunc(func() []T { return slices.Clone(x.Get()) }, nil)
		return m.Get, true, m.Peek()
	case *ui.Async[[]T]:
		if x == nil {
			return func() []T { return nil }, false, nil
		}
		m := ui.NewMemoFunc(func() []T { return slices.Clone(x.Get()) }, nil)
		return m.Get, true, m.Peek()
	default:
		return func() []T { return nil }, false, nil
	}
}

func optString(static string, fn func() string) (read func() string, dynamic bool, initial string) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	if static == "" {
		return constEmptyString, false, ""
	}
	return func() string { return static }, false, static
}

func optBool(static bool, fn func() bool) (read func() bool, dynamic bool, initial bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	if static {
		return constTrue, false, true
	}
	return constFalse, false, false
}

func optFloat32(static float32, fn func() float32) (read func() float32, dynamic bool, initial float32) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	return func() float32 { return static }, false, static
}

func optInt(static int, fn func() int) (read func() int, dynamic bool, initial int) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	return func() int { return static }, false, static
}

func optSVG(static *ui.SVG, fn func() *ui.SVG) (read func() *ui.SVG, dynamic bool, initial *ui.SVG) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	return func() *ui.SVG { return static }, false, static
}

func optColor(static s.Color, fn func() s.Color) (read func() s.Color, dynamic bool, initial s.Color) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	return func() s.Color { return static }, false, static
}

func optTint(static theme.Tint, fn func() theme.Tint) (read func() theme.Tint, dynamic bool, initial theme.Tint) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	return func() theme.Tint { return static }, false, static
}

func combineReduce(local bool, fn func() bool) ui.Reader[bool] {
	if fn != nil {
		m := ui.NewMemo(fn)
		return motion.Reduced(m)
	}
	return motion.Reduced(local)
}

func resolveColor(t *ui.Theme, c s.Color) s.Color {
	if t != nil && c.Themed() {
		return t.Resolve(c)
	}
	return c
}

func nativeThemeMatchesTokens(native *ui.Theme, tok *theme.Tokens) bool {
	if native == nil || tok == nil || tok.Native == nil {
		return false
	}
	a, b := *native, *tok.Native
	a.DisableAutoDimming = b.DisableAutoDimming
	if !a.BorderStrong.IsSet() {
		a.BorderStrong = b.BorderStrong
	}
	return a == b
}

func resolvePaintTokens(tok *theme.Tokens, native *ui.Theme) *theme.Tokens {
	if native != nil && !nativeThemeMatchesTokens(native, tok) {
		return theme.TokensPtrFor(native)
	}
	if tok == nil {
		return theme.TokensPtrFor(nil)
	}
	return tok
}

type scopedTokensReader struct {
	base     ui.Reader[*theme.Tokens]
	override *ui.Signal[*ui.Theme]
}

// Get reads the nearest theme tokens and tracks dependencies.
func (r scopedTokensReader) Get() *theme.Tokens {
	if r.override != nil {
		if nt := r.override.Get(); nt != nil {
			return theme.TokensPtrFor(nt)
		}
	}
	return r.base.Get()
}

// Peek reads the nearest theme tokens without subscribing.
func (r scopedTokensReader) Peek() *theme.Tokens {
	if r.override != nil {
		if nt := r.override.Peek(); nt != nil {
			return theme.TokensPtrFor(nt)
		}
	}
	return r.base.Peek()
}

func tryMountPassiveCanvas(target ui.Element, canvasStyle s.Attr) (canvas, syncDis ui.Element, ok bool) {
	if !target.Valid() {
		return ui.Element{}, ui.Element{}, false
	}
	defer func() {
		if r := recover(); r != nil {
			if msg, isStr := r.(string); isStr && strings.Contains(msg, "not a Text") {
				canvas = ui.Element{}
				syncDis = ui.Element{}
				ok = false
				return
			}
			panic(r)
		}
	}()
	target.Children(func() {
		canvas = ui.Box().
			Style(canvasStyle).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)
		// Singular disabled transform probe lets callers query effective
		// own-or-ancestor disabled state synchronously with zero frames and
		// zero focus side effects via syncDis.WindowToLocal(0, 0).
		syncDis = ui.Box().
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
	})
	return canvas, syncDis, canvas.Valid()
}

// hostProbe tracks painted disabled state and dynamic native ui.Themed(signal)
// overrides on a host element through one passive child canvas without touching
// host Draw or DrawOver slots.
type hostProbe struct {
	c             *ui.Context
	probeBox      ui.Element
	syncDisProbe  ui.Element
	mounted       bool
	disabled      bool
	lastNotified  bool
	postQueued    bool
	latestDis     bool
	latestHasOv   bool
	latestOv      ui.Theme
	disSig        *ui.Signal[bool]
	baseTokens    ui.Reader[*theme.Tokens]
	overrideTheme *ui.Signal[*ui.Theme]
	onPaint       func(disabled bool)
	alive         bool
}

func attachHostProbe(host ui.Element, withDisabledSignal bool, ownDisabled func() bool, onChange func(bool)) *hostProbe {
	return attachHostProbeInternal(host, withDisabledSignal, ownDisabled, onChange, nil)
}

func attachHostProbeWith(host ui.Element, overrideTheme *ui.Signal[*ui.Theme]) *hostProbe {
	return attachHostProbeInternal(host, false, nil, nil, overrideTheme)
}

func attachHostProbeInternal(host ui.Element, withDisabledSignal bool, ownDisabled func() bool, onChange func(bool), overrideTheme *ui.Signal[*ui.Theme]) *hostProbe {
	c := ui.Current()
	if overrideTheme == nil {
		overrideTheme = ui.NewSignal[*ui.Theme](nil).OwnedWrite()
	}
	p := &hostProbe{
		c:             c,
		baseTokens:    theme.TokensOf(),
		overrideTheme: overrideTheme,
		alive:         true,
	}
	if withDisabledSignal {
		p.disSig = ui.NewSignal(false).OwnedWrite()
	}
	if !host.Valid() {
		return p
	}
	ui.OnCleanup(func() {
		p.alive = false
		p.probeBox.Remove()
		p.syncDisProbe.Remove()
	})
	probeBox, syncDis, ok := tryMountPassiveCanvas(host, probeOverlayStyle)
	if !ok {
		return p
	}
	p.probeBox = probeBox
	p.syncDisProbe = syncDis
	p.mounted = true
	probeBox.Draw(func(painter *ui.Painter, _ ui.Rect) {
		if !p.alive {
			return
		}
		var nt *ui.Theme
		if probeBox.Valid() {
			probeBox.Children(func() {
				nt = ui.Untrack(c.Theme)
			})
		}
		baseTok := p.baseTokens.Peek()
		hasOv := false
		var ovVal ui.Theme
		if nt != nil && !nativeThemeMatchesTokens(nt, baseTok) {
			hasOv = true
			ovVal = *nt
		}

		d := painter.Disabled() && (ownDisabled == nil || !ui.Untrack(ownDisabled))
		p.recordSample(d, hasOv, ovVal, onChange, c.Post)
		if p.onPaint != nil {
			p.onPaint(d)
		}
	})
	return p
}

// recordSample stores the latest painted disabled/theme sample and ensures at
// most one queued post is in flight so A->B->B->A sequences coalesce cleanly
// without committing stale intermediate state and cancel cleanly on unmount.
func (p *hostProbe) recordSample(d bool, hasOv bool, ovVal ui.Theme, onChange func(bool), enqueue func(func())) {
	if !p.alive {
		return
	}
	p.disabled = d
	p.latestHasOv = hasOv
	p.latestOv = ovVal
	p.latestDis = d

	curOv := p.overrideTheme.Peek()
	ovDiff := (hasOv != (curOv != nil)) || (hasOv && *curOv != ovVal)
	disDiff := (p.disSig != nil && p.disSig.Peek() != d) || (onChange != nil && p.lastNotified != d)

	if (!ovDiff && !disDiff) || p.postQueued {
		return
	}
	p.postQueued = true
	enqueue(func() {
		p.postQueued = false
		if !p.alive {
			return
		}
		committedOv := p.overrideTheme.Peek()
		if p.latestHasOv {
			if committedOv == nil || *committedOv != p.latestOv {
				cp := p.latestOv
				p.overrideTheme.Set(&cp)
			}
		} else if committedOv != nil {
			p.overrideTheme.Set(nil)
		}
		latestDis := p.latestDis
		if p.disSig != nil && p.disSig.Peek() != latestDis {
			p.disSig.Set(latestDis)
		}
		if latestDis != p.lastNotified {
			p.lastNotified = latestDis
			if onChange != nil {
				onChange(latestDis)
			}
		}
	})
}

// Mounted reports whether the host probe is still mounted.
func (p *hostProbe) Mounted() bool {
	return p != nil && p.mounted
}

// SyncDisabled synchronously reports whether the probed element or any ancestor
// is currently disabled without requiring a frame or moving focus.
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

// Tokens returns the token reader for this subtree.
func (p *hostProbe) Tokens() ui.Reader[*theme.Tokens] {
	if p == nil || p.baseTokens == nil {
		return theme.TokensOf()
	}
	return scopedTokensReader{base: p.baseTokens, override: p.overrideTheme}
}

// Get reads the host disabled state and tracks dependencies.
func (p *hostProbe) Get() bool {
	if p == nil {
		return false
	}
	if p.disSig != nil {
		return p.disSig.Get()
	}
	return p.disabled
}

// Peek reads the host disabled state without subscribing.
func (p *hostProbe) Peek() bool {
	if p == nil {
		return false
	}
	return p.disabled
}

// Repaint requests a repaint of the mounted host.
func (p *hostProbe) Repaint() {
	if p != nil && p.probeBox.Valid() {
		p.probeBox.Repaint()
	}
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

func snapAnimated(x *ui.Animated, v float32) {
	if x == nil {
		return
	}
	if x.Peek() != v || !ui.Untrack(x.Settled) || x.Velocity() != 0 {
		x.Jump(v)
		x.Stop()
	}
}
