package settings

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func optString(static string, fn func() string) func() string {
	if fn == nil {
		return func() string { return static }
	}
	m := ui.NewMemo(fn)
	return m.Get
}

func optBool(static bool, fn func() bool) func() bool {
	if fn == nil {
		return func() bool { return static }
	}
	m := ui.NewMemo(fn)
	return m.Get
}

func optInt(static int, fn func() int) func() int {
	if fn == nil {
		return func() int { return static }
	}
	m := ui.NewMemo(fn)
	return m.Get
}

func optFloat32(static float32, fn func() float32) func() float32 {
	if fn == nil {
		return func() float32 { return static }
	}
	m := ui.NewMemo(fn)
	return m.Get
}

func optFloat64(static float64, fn func() float64) func() float64 {
	if fn == nil {
		return func() float64 { return static }
	}
	m := ui.NewMemo(fn)
	return m.Get
}

func optTone(static Tone, fn func() Tone) func() Tone {
	if fn == nil {
		return func() Tone { return static }
	}
	m := ui.NewMemo(fn)
	return m.Get
}

func optSurface(static SectionSurface, fn func() SectionSurface) func() SectionSurface {
	if fn == nil {
		return func() SectionSurface { return static }
	}
	m := ui.NewMemo(fn)
	return m.Get
}

func optOrientation(static SubNavOrientation, fn func() SubNavOrientation) func() SubNavOrientation {
	if fn == nil {
		return func() SubNavOrientation { return static }
	}
	m := ui.NewMemo(fn)
	return m.Get
}

func optSubNavStyle(static SubNavStyle, fn func() SubNavStyle) func() SubNavStyle {
	if fn == nil {
		return func() SubNavStyle { return static }
	}
	m := ui.NewMemo(fn)
	return m.Get
}

func combineReduce(readReduce func() bool) *ui.Memo[bool] {
	red := motion.Reduced(readReduce)
	return ui.NewMemo(red.Get)
}

func subNavItemsReader[V ui.ListValue[SubNavItem]](v V) *ui.Memo[[]SubNavItem] {
	switch src := any(v).(type) {
	case []SubNavItem:
		cloned := slices.Clone(src)
		return ui.NewMemoFunc(func() []SubNavItem { return cloned }, slices.Equal)
	case func() []SubNavItem:
		return ui.NewMemoFunc(func() []SubNavItem {
			if src == nil {
				return nil
			}
			return slices.Clone(src())
		}, slices.Equal)
	case *ui.Signal[[]SubNavItem]:
		return ui.NewMemoFunc(func() []SubNavItem {
			if src == nil {
				return nil
			}
			return slices.Clone(src.Get())
		}, slices.Equal)
	case *ui.Memo[[]SubNavItem]:
		return ui.NewMemoFunc(func() []SubNavItem {
			if src == nil {
				return nil
			}
			return slices.Clone(src.Get())
		}, slices.Equal)
	case *ui.Async[[]SubNavItem]:
		return ui.NewMemoFunc(func() []SubNavItem {
			if src == nil {
				return nil
			}
			return slices.Clone(src.Get())
		}, slices.Equal)
	default:
		return ui.NewMemoFunc(func() []SubNavItem { return nil }, slices.Equal)
	}
}

// hostProbe observes ancestor Disabled, dynamic ui.Themed overrides, and
// subtree Direction on a component root without writing signals during paint.
type hostProbe struct {
	c            *ui.Context
	host         ui.Element
	alive        bool
	tokensBase   ui.Reader[*theme.Tokens]
	overrideSig  *ui.Signal[*ui.Theme]
	disSig       *ui.Signal[bool]
	syncDisProbe ui.Element
	dirMemo      *ui.Memo[ui.Direction]

	disabled      bool
	disabledEdges uint64

	pending     bool
	postGen     uint64
	latestDis   bool
	latestHasOv bool
	latestOv    ui.Theme
}

func attachHostProbe(host ui.Element, _ func() bool) *hostProbe {
	c := ui.Current()
	base := theme.TokensOf()
	initOv := paintutil.InitialThemeOverride(base.Peek())
	p := &hostProbe{
		c:           c,
		host:        host,
		alive:       true,
		tokensBase:  base,
		overrideSig: ui.NewSignal[*ui.Theme](initOv).OwnedWrite(),
		disSig:      ui.NewSignal(false).OwnedWrite(),
	}
	if initOv != nil {
		p.latestHasOv = true
		p.latestOv = *initOv
	}
	ui.OnCleanup(func() {
		p.alive = false
		p.postGen++
	})

	var paintProbe ui.Element
	host.Children(func() {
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
				d := pt.Disabled()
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

	p.dirMemo = ui.NewMemo(func() ui.Direction {
		var dir ui.Direction
		sample := func() { dir = c.Direction() }
		if host.Valid() {
			host.Children(sample)
		} else {
			sample()
		}
		return dir
	})
	return p
}

func (p *hostProbe) recordSample(d bool, hasOv bool, ovVal ui.Theme) {
	if !p.alive {
		return
	}
	if d != p.disabled {
		p.disabledEdges++
	}
	p.disabled = d
	p.latestDis = d
	p.latestHasOv = hasOv
	p.latestOv = ovVal

	curOv := p.overrideSig.Peek()
	ovDiff := (hasOv != (curOv != nil)) || (hasOv && *curOv != ovVal)
	disDiff := d != p.disSig.Peek()
	if (!disDiff && !ovDiff) || p.pending {
		return
	}
	p.pending = true
	gen := p.postGen
	p.c.Post(func() {
		p.pending = false
		if !p.alive || gen != p.postGen {
			return
		}
		if p.disSig.Peek() != p.latestDis {
			p.disSig.Set(p.latestDis)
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

// DisabledEdges returns the generation used to invalidate presses across disabled changes.
func (p *hostProbe) DisabledEdges() uint64 {
	if p == nil {
		return 0
	}
	return p.disabledEdges
}

// AncestorDisabled returns the signal for inherited disabled state.
func (p *hostProbe) AncestorDisabled() *ui.Signal[bool] {
	return p.disSig
}

// Direction returns the layout direction observed by the host.
func (p *hostProbe) Direction() *ui.Memo[ui.Direction] {
	return p.dirMemo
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

// pressReleaseGuard defends interactive controls against zero-frame ancestor
// disable, transient disable/re-enable cycles, secondary/middle-button capture
// transfer onto an unpressed sibling, owner swaps, and focus loss.
type pressReleaseGuard struct {
	c            *ui.Context
	btn          ui.Element
	probe        *hostProbe
	alive        bool
	primaryDown  bool
	pressed      bool
	pressSeq     uint64
	activeTicket uint64
	fromPointer  bool
	observedUp   bool
	hadFocus     bool
	blocked      bool
	pressedEdges uint64
	pressedOwner any
	pressedSig   *ui.Signal[bool]
	readOwner    func() any
	isDisabled   func() bool
}

func (g *pressReleaseGuard) blockNextClick() {
	g.blocked = true
	g.c.Post(func() {
		if g.alive {
			g.blocked = false
		}
	})
}

func attachPressReleaseGuard(btn ui.Element, probe *hostProbe, isDisabled func() bool, readOwner func() any) *pressReleaseGuard {
	c := ui.Current()
	g := &pressReleaseGuard{
		c:          c,
		btn:        btn,
		probe:      probe,
		alive:      true,
		pressedSig: ui.NewSignal(false),
		isDisabled: isDisabled,
		readOwner:  readOwner,
	}
	if !btn.Valid() {
		return g
	}
	ui.OnCleanup(func() { g.alive = false })

	btn.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			if ev.Button == 0 {
				g.primaryDown = true
				g.fromPointer = true
				g.observedUp = false
				g.blocked = false
				if g.readOwner != nil {
					g.pressedOwner = g.readOwner()
				}
			} else {
				g.primaryDown = false
				g.pressed = false
				g.activeTicket = 0
				g.fromPointer = false
				g.observedUp = false
				g.hadFocus = false
				g.pressedOwner = nil
			}
		case ui.InputPointerUp:
			if ev.Button != 0 {
				return
			}
			if !ev.Canceled {
				if !g.primaryDown {
					g.blockNextClick()
				} else {
					g.observedUp = true
				}
			}
		}
	})

	btn.OnPress(func(down bool) {
		g.pressedSig.Set(down)
		if down {
			g.pressSeq++
			g.activeTicket = g.pressSeq
			g.pressed = true
			g.hadFocus = ui.Untrack(btn.Focused)
			g.blocked = false
			if g.probe != nil {
				g.pressedEdges = g.probe.DisabledEdges()
			}
			if g.readOwner != nil {
				g.pressedOwner = g.readOwner()
			}
			return
		}
		edgesOK := g.probe == nil || g.pressedEdges == g.probe.DisabledEdges()
		focusOK := !g.hadFocus || ui.Untrack(btn.Focused)
		disNow := (g.probe != nil && g.probe.SyncDisabled()) || (g.isDisabled != nil && g.isDisabled())
		ownerOK := g.readOwner == nil || g.pressedOwner == g.readOwner()
		obsOK := !g.fromPointer || (g.primaryDown && g.observedUp)
		if !g.pressed || g.activeTicket == 0 || !obsOK || !edgesOK || !focusOK || !ownerOK || disNow {
			g.blockNextClick()
		}
		g.primaryDown = false
		g.pressed = false
		g.activeTicket = 0
		g.fromPointer = false
		g.observedUp = false
		g.hadFocus = false
		g.pressedOwner = nil
	})

	btn.OnKey(func(ui.KeyEvent) bool {
		g.blocked = false
		g.fromPointer = false
		g.pressedOwner = nil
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
	if g.probe != nil && g.probe.SyncDisabled() {
		return false
	}
	if g.isDisabled != nil && g.isDisabled() {
		return false
	}
	return true
}

// Pressed reports whether a press is in progress.
func (g *pressReleaseGuard) Pressed() bool {
	if g == nil || g.pressedSig == nil {
		return false
	}
	return g.pressedSig.Get()
}

func paintTokens(p *ui.Painter, fallback ui.Reader[*theme.Tokens]) *theme.Tokens {
	if pt := p.Theme(); pt != nil {
		return theme.TokensPtrFor(pt)
	}
	if fallback != nil {
		return fallback.Peek()
	}
	return theme.TokensPtrFor(theme.Theme(false))
}

func resolveColor(p *ui.Painter, col s.Color) s.Color {
	if pt := p.Theme(); pt != nil {
		return pt.Resolve(col)
	}
	return col
}
