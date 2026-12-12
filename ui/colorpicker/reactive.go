package colorpicker

import (
	"math"
	"slices"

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

func intOpt(static int, fn func() int) (read func() int, dynamic bool, initial int) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	return func() int { return static }, false, static
}

func colorOpt(static s.Color, fn func() s.Color) (read func() s.Color, dynamic bool, initial s.Color) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	return func() s.Color { return static }, false, static
}

func swatchesOpt(static []s.Color, fn func() []s.Color) (read func() []s.Color, dynamic bool) {
	if fn != nil {
		m := ui.NewMemoFunc(func() []s.Color {
			return slices.Clone(fn())
		}, slices.Equal)
		return m.Get, true
	}
	cloned := slices.Clone(static)
	return func() []s.Color { return cloned }, false
}

func statePtrOpt(static *State, fn func() *State) (read func() *State, dynamic bool, initial *State) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	return func() *State { return static }, false, static
}

func colorSigOpt(static *ui.Signal[s.Color], fn func() *ui.Signal[s.Color]) (read func() *ui.Signal[s.Color], dynamic bool, initial *ui.Signal[s.Color]) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	return func() *ui.Signal[s.Color] { return static }, false, static
}

func onChangeOpt(static func(s.Color), fn func() func(s.Color)) func() func(s.Color) {
	if fn != nil {
		m := ui.NewMemoFunc(fn, nil)
		return m.Get
	}
	return func() func(s.Color) { return static }
}

func onOpenChangeOpt(static func(bool), fn func() func(bool)) func() func(bool) {
	if fn != nil {
		m := ui.NewMemoFunc(fn, nil)
		return m.Get
	}
	return func() func(bool) { return static }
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

func resolveColor(t *ui.Theme, c s.Color) s.Color {
	if t != nil && c.Themed() {
		return t.Resolve(c)
	}
	return c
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
		canvas = ui.Box().
			Style(styleAttr).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)
	})
	return canvas, canvas.Valid()
}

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
	shouldRetire    func() bool
	onRetire        func()
	retirePending   bool
	alive           bool
}

func newHostProbe(withSignal bool, ownDisabled func() bool, onChange func(bool)) *hostProbe {
	c := ui.Current()
	p := &hostProbe{
		c:             c,
		baseTokens:    theme.TokensOf(),
		overrideTheme: ui.NewSignal[*ui.Theme](nil).OwnedWrite(),
		ownDisabled:   ownDisabled,
		onChange:      onChange,
		alive:         true,
	}
	if withSignal {
		p.disSig = ui.NewSignal(false).OwnedWrite()
	}
	ui.OnCleanup(func() { p.alive = false })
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
		if d && p.shouldRetire != nil && p.shouldRetire() {
			p.retirePending = true
		} else if !d {
			p.retirePending = false
		}
		if d != p.disabled || p.retirePending {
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
					retireNow := p.retirePending && latest
					p.retirePending = false
					if retireNow && p.onRetire != nil {
						p.onRetire()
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
// Disabled state via the passive s.Disabled pose differential without moving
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
		return math.Abs(float64((bx+rb.X)-(dx+rd.X))) > 0.5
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

func watchElementDirection(c *ui.Context, el ui.Element) ui.Reader[ui.Direction] {
	initDir := ui.Untrack(func() ui.Direction { return readElementDirection(c, el) })
	dirSig := ui.NewSignal(initDir).OwnedWrite()
	ui.Watch(func() ui.Direction {
		return readElementDirection(c, el)
	}, func(next, _ ui.Direction) {
		dirSig.Set(next)
	})
	return dirSig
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
	pressedEdges uint64
	pressedGen   uint64
	isDisabled   func() bool
	currentGen   func() uint64
}

func attachPressReleaseGuard(btn ui.Element, probe *hostProbe, isDisabled func() bool, currentGen func() uint64) *pressReleaseGuard {
	c := ui.Current()
	g := &pressReleaseGuard{
		c:          c,
		btn:        btn,
		probe:      probe,
		alive:      true,
		isDisabled: isDisabled,
		currentGen: currentGen,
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
				ui.Flush()
				g.pressSeq++
				g.activeTicket = g.pressSeq
				g.pressed = true
				g.observedUp = false
				g.hadFocus = ui.Untrack(btn.Focused)
				g.blocked = false
				if g.probe != nil {
					g.pressedEdges = g.probe.DisabledEdges()
				}
				if g.currentGen != nil {
					g.pressedGen = g.currentGen()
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
			ui.Flush()
			edgesOK := g.probe == nil || g.pressedEdges == g.probe.DisabledEdges()
			focusOK := !g.hadFocus || ui.Untrack(btn.Focused)
			genOK := g.currentGen == nil || g.pressedGen == g.currentGen()
			disNow := (g.probe != nil && g.probe.IsDisabledSync()) || (g.isDisabled != nil && g.isDisabled())
			if !g.pressed || g.activeTicket == 0 || !g.observedUp || !edgesOK || !focusOK || !genOK || disNow {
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

// ClearBlocked drops the rejection recorded for the last press.
func (g *pressReleaseGuard) ClearBlocked() {
	if g != nil {
		g.blocked = false
	}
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
	if g.probe != nil && g.probe.IsDisabledSync() {
		return false
	}
	if g.isDisabled != nil && g.isDisabled() {
		return false
	}
	return true
}
