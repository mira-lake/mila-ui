package keybindings

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// DataSource supplies caller-owned keybinding groups, scopes, and items.
type DataSource interface {
	Data | func() Data | *ui.Signal[Data] | *ui.Memo[Data] | *ui.Async[Data]
}

func cloneData(d Data) Data {
	out := Data{}
	if len(d.Groups) > 0 {
		out.Groups = make([]Group, len(d.Groups))
		for i, g := range d.Groups {
			g.SearchTerms = slices.Clone(g.SearchTerms)
			out.Groups[i] = g
		}
	}
	if len(d.Scopes) > 0 {
		out.Scopes = slices.Clone(d.Scopes)
	}
	if len(d.Items) > 0 {
		out.Items = make([]Item, len(d.Items))
		for i, it := range d.Items {
			it.SearchTerms = slices.Clone(it.SearchTerms)
			out.Items[i] = it
		}
	}
	return out
}

func dataReader[V DataSource](v V) *ui.Memo[Data] {
	switch src := any(v).(type) {
	case Data:
		cloned := cloneData(src)
		return ui.NewMemoFunc(func() Data { return cloned }, nil)
	case func() Data:
		return ui.NewMemoFunc(func() Data {
			if src == nil {
				return Data{}
			}
			return cloneData(src())
		}, nil)
	case *ui.Signal[Data]:
		return ui.NewMemoFunc(func() Data {
			if src == nil {
				return Data{}
			}
			return cloneData(src.Get())
		}, nil)
	case *ui.Memo[Data]:
		return ui.NewMemoFunc(func() Data {
			if src == nil {
				return Data{}
			}
			return cloneData(src.Get())
		}, nil)
	case *ui.Async[Data]:
		return ui.NewMemoFunc(func() Data {
			if src == nil {
				return Data{}
			}
			return cloneData(src.Get())
		}, nil)
	default:
		return ui.NewMemoFunc(func() Data { return Data{} }, nil)
	}
}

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

func optFloat32(static float32, fn func() float32) func() float32 {
	if fn == nil {
		return func() float32 { return static }
	}
	m := ui.NewMemo(fn)
	return m.Get
}

func optPlatform(static shortcut.Platform, fn func() shortcut.Platform) func() shortcut.Platform {
	if fn == nil {
		return func() shortcut.Platform { return static }
	}
	m := ui.NewMemo(fn)
	return m.Get
}

func combineReduce(readReduce func() bool) *ui.Memo[bool] {
	red := motion.Reduced(readReduce)
	return ui.NewMemo(red.Get)
}

// hostProbe observes ancestor Disabled and dynamic ui.Themed overrides on a
// component root without writing signals during paint or layout.
type hostProbe struct {
	c            *ui.Context
	alive        bool
	tokensBase   ui.Reader[*theme.Tokens]
	overrideSig  *ui.Signal[*ui.Theme]
	disSig       *ui.Signal[bool]
	syncDisProbe ui.Element

	disabled      bool
	disabledEdges uint64

	pending     bool
	postGen     uint64
	latestDis   bool
	latestHasOv bool
	latestOv    ui.Theme
}

func newHostProbe(c *ui.Context, host ui.Element, _ func() bool) *hostProbe {
	base := theme.TokensOf()
	initOv := paintutil.InitialThemeOverride(base.Peek())
	p := &hostProbe{
		c:           c,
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

// pressReleaseGuard defends action buttons against zero-frame ancestor disable,
// transient disable/re-enable cycles, secondary/middle-button capture transfer
// onto an unpressed sibling, owner swaps, and focus loss.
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
