package timer

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var (
	probeOverlayStyle = s.Of(
		s.Position(s.Absolute),
		s.Insets(0),
		s.MinWidth(1),
		s.MinHeight(1),
	)
	probeDisabledStyle = s.Of(
		s.Position(s.Absolute),
		s.Left(0),
		s.Top(0),
		s.Width(0),
		s.Height(0),
		s.Disabled(s.Translate(1, 0)),
	)
)

func constFalse() bool         { return false }
func constTrue() bool          { return true }
func constEmptyString() string { return "" }

func boolOpt(static bool, fn func() bool) (read func() bool, dynamic bool, initial bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	if static {
		return constTrue, false, true
	}
	return constFalse, false, false
}

func stringOpt(static string, fn func() string) (read func() string, dynamic bool, initial string) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	if static == "" {
		return constEmptyString, false, ""
	}
	return func() string { return static }, false, static
}

func durationOpt(static time.Duration, fn func() time.Duration) (read func() time.Duration, dynamic bool, initial time.Duration) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	return func() time.Duration { return static }, false, static
}

func timeOpt(static time.Time, fn func() time.Time) (read func() time.Time, dynamic bool, initial time.Time) {
	if fn != nil {
		m := ui.NewMemoFunc(fn, func(a, b time.Time) bool {
			return a.Equal(b) && a.Location() == b.Location() && a.IsZero() == b.IsZero()
		})
		return m.Get, true, m.Peek()
	}
	return func() time.Time { return static }, false, static
}

func formatOpt(static Format, fn func() Format) (read func() Format, dynamic bool, initial Format) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	return func() Format { return static }, false, static
}

func statusOpt(static Status, fn func() Status) (read func() Status, dynamic bool, initial Status) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	return func() Status { return static }, false, static
}

func variantOpt(static Variant, fn func() Variant) (read func() Variant, dynamic bool, initial Variant) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	return func() Variant { return static }, false, static
}

func sizeOpt(static Size, fn func() Size) (read func() Size, dynamic bool, initial Size) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	return func() Size { return static }, false, static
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

type boolReaderFunc struct {
	get  func() bool
	peek func() bool
}

// Get reads the boolean value and tracks dependencies.
func (r boolReaderFunc) Get() bool { return r.get() }

// Peek reads the boolean value without subscribing.
func (r boolReaderFunc) Peek() bool { return r.peek() }

func tryMountPassiveCanvas(target ui.Element, styleAttr s.Attr) (canvas ui.Element, ok bool) {
	if !target.Valid() {
		return ui.Element{}, false
	}
	defer func() {
		if recover() != nil {
			canvas = ui.Element{}
			ok = false
		}
	}()
	target.Children(func() {
		// Keep this leaf free of input handlers. Changing input flags here
		// would run hover and tooltip updates inside the owner's build.
		canvas = ui.Box().
			Style(styleAttr).
			AccessHidden(true).
			DimDisabled(false)
	})
	return canvas, canvas.Valid()
}

// hostProbe observes painted ancestor/caller Disabled state and dynamic native
// ui.Themed(signal) overrides via one passive child canvas without clobbering
// host Draw or DrawOver slots. Draw never calls Signal.Set synchronously.
type hostProbe struct {
	c               *ui.Context
	probeBox        ui.Element
	disProbe        ui.Element
	disabled        bool
	lastNotified    bool
	postQueued      bool
	disabledEdges   uint64
	disSig          *ui.Signal[bool]
	baseTokens      ui.Reader[*theme.Tokens]
	overrideTheme   *ui.Signal[*ui.Theme]
	hasPendingTheme bool
	pendingThemeNil bool
	pendingThemeVal ui.Theme
	themePostQueued bool
	ownDisabled     func() bool
	onChange        func(bool)
	alive           bool
}

func newHostProbe(withSignal bool, ownDisabled func() bool, onChange func(bool)) *hostProbe {
	c := ui.Current()
	p := &hostProbe{
		c:             c,
		baseTokens:    theme.TokensOf(),
		overrideTheme: ui.NewSignal[*ui.Theme](nil).OwnedWrite(),
		alive:         true,
	}
	if withSignal {
		p.disSig = ui.NewSignal(false).OwnedWrite()
	}
	ui.OnCleanup(func() { p.alive = false })
	p.ownDisabled = ownDisabled
	p.onChange = onChange
	return p
}

// Attach connects the probe to its host element.
func (p *hostProbe) Attach(host ui.Element) {
	if p == nil || !host.Valid() {
		return
	}
	c := p.c
	probeBox, ok := tryMountPassiveCanvas(host, probeOverlayStyle)
	if !ok {
		return
	}
	p.probeBox = probeBox
	if dp, ok := tryMountPassiveCanvas(probeBox, probeDisabledStyle); ok {
		p.disProbe = dp
	}
	probeBox.Draw(func(painter *ui.Painter, _ ui.Rect) {
		if !p.alive {
			return
		}
		nt := painter.Theme()
		baseTok := p.baseTokens.Peek()
		wantOverride := nt != nil && (baseTok == nil || baseTok.Native == nil || *nt != *baseTok.Native)
		needPost := false
		if wantOverride {
			if p.hasPendingTheme {
				if p.pendingThemeNil || p.pendingThemeVal != *nt {
					p.pendingThemeNil = false
					p.pendingThemeVal = *nt
					needPost = !p.themePostQueued
				}
			} else if prev := p.overrideTheme.Peek(); prev == nil || *prev != *nt {
				p.hasPendingTheme = true
				p.pendingThemeNil = false
				p.pendingThemeVal = *nt
				needPost = !p.themePostQueued
			}
		} else {
			if p.hasPendingTheme {
				if !p.pendingThemeNil {
					p.pendingThemeNil = true
					p.pendingThemeVal = ui.Theme{}
					needPost = !p.themePostQueued
				}
			} else if p.overrideTheme.Peek() != nil {
				p.hasPendingTheme = true
				p.pendingThemeNil = true
				p.pendingThemeVal = ui.Theme{}
				needPost = !p.themePostQueued
			}
		}
		if needPost {
			p.themePostQueued = true
			c.Post(func() {
				p.themePostQueued = false
				if !p.alive || !p.hasPendingTheme {
					return
				}
				p.hasPendingTheme = false
				if p.pendingThemeNil {
					if p.overrideTheme.Peek() != nil {
						p.overrideTheme.Set(nil)
					}
					return
				}
				cp := p.pendingThemeVal
				if prev := p.overrideTheme.Peek(); prev == nil || *prev != cp {
					p.overrideTheme.Set(&cp)
				}
			})
		}

		d := painter.Disabled() && (p.ownDisabled == nil || !ui.Untrack(p.ownDisabled))
		if d && !p.disabled {
			p.disabledEdges++
		}
		if d != p.disabled {
			p.disabled = d
			if !p.postQueued {
				p.postQueued = true
				c.Post(func() {
					p.postQueued = false
					if !p.alive {
						return
					}
					latest := p.disabled
					if p.probeBox.Valid() && p.disProbe.Valid() {
						latest = p.IsDisabledSync() && (p.ownDisabled == nil || !ui.Untrack(p.ownDisabled))
						p.disabled = latest
					}
					if p.disSig != nil && p.disSig.Peek() != latest {
						p.disSig.Set(latest)
					}
					if latest != p.lastNotified {
						p.lastNotified = latest
						if p.onChange != nil {
							p.onChange(latest)
						}
					}
				})
			}
		}
	})
}

func attachHostProbe(host ui.Element, withSignal bool, ownDisabled func() bool, onChange func(bool)) *hostProbe {
	p := newHostProbe(withSignal, ownDisabled, onChange)
	p.Attach(host)
	return p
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

// IsDisabledSync synchronously detects effective self, chained, or ancestor
// Disabled state via the passive s.Disabled pose differential without touching
// keyboard focus or requiring a paint pass.
func (p *hostProbe) IsDisabledSync() bool {
	if p == nil {
		return false
	}
	if p.probeBox.Valid() && p.disProbe.Valid() {
		bx, _, okB := p.probeBox.WindowToLocal(0, 0)
		dx, _, okD := p.disProbe.WindowToLocal(0, 0)
		if !okB || !okD {
			return true
		}
		rb := p.probeBox.LayoutBounds()
		rd := p.disProbe.LayoutBounds()
		if math.Abs(float64((bx+rb.X)-(dx+rd.X))) > 0.5 {
			return true
		}
		return false
	}
	return p.disabled
}

// DisabledEdges returns the generation used to invalidate presses across disabled changes.
func (p *hostProbe) DisabledEdges() uint64 {
	if p == nil {
		return 0
	}
	return p.disabledEdges
}

type pressReleaseGuard struct {
	c            *ui.Context
	btn          ui.Element
	probe        *hostProbe
	alive        bool
	pressed      bool
	pressSeq     uint64
	activeTicket uint64
	observedUp   bool
	hadFocus     bool
	blocked      bool
	pressedGen   uint64
	pressedEdges uint64
	currentGen   func() uint64
	isDisabled   func() bool
}

func attachPressReleaseGuard(btn ui.Element, currentGen func() uint64, probe *hostProbe, isDisabled func() bool) *pressReleaseGuard {
	c := ui.Current()
	g := &pressReleaseGuard{
		c:          c,
		btn:        btn,
		probe:      probe,
		alive:      true,
		currentGen: currentGen,
		isDisabled: isDisabled,
	}
	if !btn.Valid() {
		return g
	}
	ui.OnCleanup(func() { g.alive = false })

	btn.ObserveInput(func(ev ui.InputEvent) {
		if ev.Kind == ui.InputPointerUp && ev.Button == 0 && !ev.Canceled {
			g.observedUp = true
		}
	})

	btn.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				g.pressSeq++
				g.activeTicket = g.pressSeq
				g.pressed = true
				g.observedUp = false
				g.hadFocus = ui.Untrack(btn.Focused)
				g.blocked = false
				if g.currentGen != nil {
					g.pressedGen = g.currentGen()
				}
				if g.probe != nil {
					g.pressedEdges = g.probe.DisabledEdges()
				}
			} else {
				g.pressed = false
				g.activeTicket = 0
				g.observedUp = false
				g.hadFocus = false
			}
		case ui.PointerRelease:
			if ev.Button != 0 {
				return
			}
			genOK := g.currentGen == nil || g.pressedGen == g.currentGen()
			edgesOK := g.probe == nil || g.pressedEdges == g.probe.DisabledEdges()
			focusOK := !g.hadFocus || ui.Untrack(btn.Focused)
			disNow := (g.probe != nil && (g.probe.Peek() || g.probe.IsDisabledSync())) || (g.isDisabled != nil && g.isDisabled())
			if !g.pressed || g.activeTicket == 0 || !g.observedUp || !genOK || !edgesOK || !focusOK || disNow {
				g.blocked = true
				c.Post(func() {
					if g.alive {
						g.blocked = false
					}
				})
			}
			g.pressed = false
			g.activeTicket = 0
			g.observedUp = false
			g.hadFocus = false
		case ui.PointerCancel:
			g.pressed = false
			g.activeTicket = 0
			g.observedUp = false
			g.hadFocus = false
			g.blocked = false
		}
	})

	btn.OnKey(func(ui.KeyEvent) bool {
		g.blocked = false
		return false
	})

	return g
}

// AllowClick checks whether the current activation can still reach the action.
func (g *pressReleaseGuard) AllowClick() bool {
	if g == nil || !g.alive {
		return false
	}
	ui.Flush()
	if g.blocked {
		g.blocked = false
		return false
	}
	if g.probe != nil && (g.probe.Peek() || g.probe.IsDisabledSync()) {
		return false
	}
	if g.isDisabled != nil && g.isDisabled() {
		return false
	}
	return true
}
