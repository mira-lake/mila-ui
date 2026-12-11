package floatingpanel

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/floatingpanelcore"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const shrinkGraceMargin float32 = 1e6

var (
	probeOverlayStyle = s.Of(
		s.Position(s.Absolute),
		s.Insets(0),
		s.MinWidth(1),
		s.MinHeight(1),
	)
	disabledSentinelStyle = s.Of(
		s.Position(s.Absolute),
		s.Width(0),
		s.Height(0),
		s.Disabled(s.Pose(s.Transform{SkewX: 45, SkewY: 45})),
	)
)

// mountDisabledSentinel attaches an inert zero-size child box whose transform
// becomes singular under inherited Disabled, allowing zero-frame synchronous
// disabled checks without calling Focus(). Leaf elements that cannot host
// children recover safely and return a zero ui.Element.
func mountDisabledSentinel(host ui.Element) (sentinel ui.Element) {
	if !host.Valid() {
		return ui.Element{}
	}
	defer func() {
		if recover() != nil {
			sentinel = ui.Element{}
		}
	}()
	host.Children(func() {
		sentinel = ui.Box().
			Style(disabledSentinelStyle).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)
	})
	return sentinel
}

func sentinelDisabledNow(host, sentinel ui.Element) bool {
	if !host.Valid() || !sentinel.Valid() {
		return false
	}
	_, _, ok := sentinel.WindowToLocal(0, 0)
	return !ok
}

// Anchor tracks one mounted element as a floating panel positioning anchor or
// close focus-return target. Its zero value is ready to use; bind a mounted
// element with Bind inside the element's branch so unmount automatically
// detaches it without pinning window contexts. Never copy an Anchor after its
// first use.
type Anchor struct {
	cur          ui.Element
	bindGen      uint64
	sig          *ui.Signal[ui.Element]
	disSig       *ui.Signal[bool]
	focus        handlepool.Slot
	inView       ui.Reader[bool]
	inViewMargin ui.Reader[bool]
	sentinel     ui.Element
	disPostGen   uint64
	disPending   bool
	disPendingV  bool
}

func (a *Anchor) ensureSig() *ui.Signal[ui.Element] {
	if a == nil {
		return nil
	}
	if a.sig == nil {
		a.sig = ui.NewSignal(a.cur)
	}
	if a.disSig == nil {
		a.disSig = ui.NewSignal(a.disabledNow())
	}
	return a.sig
}

func (a *Anchor) elementGet() ui.Element {
	if a == nil {
		return ui.Element{}
	}
	if a.sig != nil {
		_ = a.sig.Get()
	}
	return a.Element()
}

func (a *Anchor) disabledGet() bool {
	if a == nil {
		return false
	}
	var tracked bool
	if a.disSig != nil {
		tracked = a.disSig.Get()
	}
	return tracked || a.disabledNow()
}

func (a *Anchor) setEl(c *ui.Context, el ui.Element, deferWrite bool) {
	a.cur = el
	if a.sig == nil || a.sig.Peek() == el {
		return
	}
	if deferWrite && c != nil {
		c.Post(func() {
			if a.cur == el && a.sig != nil && a.sig.Peek() != el {
				a.sig.Set(el)
			}
		})
		return
	}
	a.sig.Set(el)
}

func (a *Anchor) sampleDisabled(c *ui.Context, el ui.Element, disabled bool) {
	if a == nil || a.cur != el || a.disSig == nil {
		return
	}
	if disabled == a.disSig.Peek() {
		if a.disPending {
			a.disPending = false
			a.disPostGen++
		}
		return
	}
	if a.disPending && a.disPendingV == disabled {
		return
	}
	a.disPostGen++
	gen := a.disPostGen
	a.disPending = true
	a.disPendingV = disabled
	c.Post(func() {
		if a.cur != el || gen != a.disPostGen || a.disSig == nil {
			return
		}
		a.disPending = false
		if a.disSig.Peek() != disabled {
			a.disSig.Set(disabled)
		}
	})
}

func (a *Anchor) attachDisabledProbe(c *ui.Context, el ui.Element) {
	if a == nil || c == nil || !el.Valid() {
		return
	}
	defer func() { _ = recover() }()
	var box ui.Element
	el.Children(func() {
		box = ui.Box().
			Style(probeOverlayStyle).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)
	})
	if box.Valid() {
		box.Draw(func(painter *ui.Painter, _ ui.Rect) {
			a.sampleDisabled(c, el, painter.Disabled())
		})
	}
}

// Bind associates el with a for the active reactive owner's lifetime and
// returns el. Unmounting el detaches it automatically if el is still the bound
// element. Passing a nil receiver or invalid element returns el unchanged.
func (a *Anchor) Bind(el ui.Element) ui.Element {
	if a == nil || !el.Valid() {
		return el
	}
	overlay.BindAnchorLifecycle(el)
	c := ui.Current()
	a.attach(c, el, true)
	ui.OnCleanup(func() {
		a.detach(el)
	})
	return el
}

func (a *Anchor) attach(c *ui.Context, el ui.Element, deferWrite bool) {
	if a == nil || !el.Valid() {
		return
	}
	a.ensureSig()
	a.focus.Bind(el)
	if a.cur != el {
		a.bindGen++
		a.disPending = false
		a.disPostGen++
		a.inView = el.InView(ui.InViewOptions{})
		a.inViewMargin = el.InView(ui.InViewOptions{
			Margin: s.Edges{Right: shrinkGraceMargin, Bottom: shrinkGraceMargin},
		})
		a.sentinel = mountDisabledSentinel(el)
		a.setEl(c, el, deferWrite)
		a.attachDisabledProbe(c, el)
		curDis := a.disabledNow()
		if a.disSig != nil && a.disSig.Peek() != curDis {
			if deferWrite && c != nil {
				c.Post(func() {
					if a.cur == el && a.disSig != nil && a.disSig.Peek() != curDis {
						a.disSig.Set(curDis)
					}
				})
			} else {
				a.disSig.Set(curDis)
			}
		}
	}
}

func (a *Anchor) detach(el ui.Element) {
	if a == nil || a.cur != el {
		return
	}
	a.bindGen++
	a.cur = ui.Element{}
	a.inView = nil
	a.inViewMargin = nil
	a.sentinel = ui.Element{}
	a.disPending = false
	a.disPostGen++
	a.focus.Release()
	if a.disSig != nil && a.disSig.Peek() {
		a.disSig.Set(false)
	}
	if a.sig != nil && a.sig.Peek() != (ui.Element{}) {
		a.sig.Set(ui.Element{})
	}
}

// Element returns the currently mounted element bound to a, or the zero
// ui.Element when unbound or unmounted.
func (a *Anchor) Element() ui.Element {
	if a == nil {
		return ui.Element{}
	}
	if a.cur.Valid() {
		return a.cur
	}
	return ui.Element{}
}

// Valid reports whether a currently holds a mounted element.
func (a *Anchor) Valid() bool {
	return a.Element().Valid()
}

// Bounds returns the committed visual window bounds of the bound element, or
// the zero rectangle when unbound.
func (a *Anchor) Bounds() ui.Rect {
	return a.Element().Bounds()
}

// Focus focuses the bound element immediately if mounted and enabled.
func (a *Anchor) Focus(opts ...ui.FocusOptions) bool {
	if a == nil {
		return false
	}
	return a.focus.Focus(opts...)
}

func (a *Anchor) cancelFocus() {
	if a == nil {
		return
	}
	a.focus.CancelFocus()
}

func (a *Anchor) disabledNow() bool {
	if a == nil {
		return false
	}
	el := a.Element()
	if !el.Valid() {
		return false
	}
	return sentinelDisabledNow(el, a.sentinel)
}

func (a *Anchor) inViewNow() bool {
	if a == nil || a.inView == nil {
		return false
	}
	return a.inView.Peek()
}

func (a *Anchor) inViewMarginNow() bool {
	if a == nil || a.inViewMargin == nil {
		return false
	}
	return a.inViewMargin.Peek()
}

func toCoreRect(r ui.Rect) floatingpanelcore.Rect {
	return floatingpanelcore.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H}
}

func evalAnchorElement(
	winSize ui.Size,
	target ui.Element,
	disabled bool,
	inView bool,
	inViewMargin bool,
	allowUnbound bool,
	last floatingpanelcore.AnchorSnapshot,
) (floatingpanelcore.AnchorSnapshot, bool) {
	if !target.Valid() {
		res := floatingpanelcore.EvaluateAnchor(false, false, false, allowUnbound, floatingpanelcore.AnchorSnapshot{}, last)
		return res.Snapshot, res.Status == floatingpanelcore.AnchorVisible
	}
	now := floatingpanelcore.AnchorSnapshot{
		Bounds:  toCoreRect(target.Bounds()),
		WindowW: winSize.Width,
		WindowH: winSize.Height,
	}
	res := floatingpanelcore.EvaluateAnchor(true, disabled, inView, allowUnbound, now, last)
	switch res.Status {
	case floatingpanelcore.AnchorVisible:
		return res.Snapshot, true
	case floatingpanelcore.AnchorNeedsMarginCheck:
		return res.Snapshot, inViewMargin
	default:
		return res.Snapshot, false
	}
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

type hostProbe struct {
	c             *ui.Context
	baseTokens    ui.Reader[*theme.Tokens]
	overrideTheme *ui.Signal[*ui.Theme]
	disSig        *ui.Signal[bool]
	alive         bool

	pending      bool
	postGen      uint64
	pendingDis   bool
	pendingTheme *ui.Theme
}

func attachHostProbe(c *ui.Context, host ui.Element) *hostProbe {
	p := &hostProbe{
		c:             c,
		baseTokens:    theme.TokensOf(),
		overrideTheme: ui.NewSignalFunc[*ui.Theme](nil, sameThemePtr),
		disSig:        ui.NewSignal(false),
		alive:         true,
	}
	ui.OnCleanup(func() {
		p.alive = false
		p.pending = false
		p.postGen++
	})
	if !host.Valid() {
		return p
	}
	var box ui.Element
	host.Children(func() {
		box = ui.Box().
			Style(probeOverlayStyle).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)
	})
	if !box.Valid() {
		return p
	}
	box.Draw(func(painter *ui.Painter, _ ui.Rect) {
		p.sample(painter.Theme(), painter.Disabled())
	})
	return p
}

func (p *hostProbe) sample(nt *ui.Theme, paintDisabled bool) {
	if p == nil || !p.alive {
		return
	}
	baseTok := p.baseTokens.Peek()
	var desiredTheme *ui.Theme
	if nt != nil && (baseTok == nil || baseTok.Native == nil || *nt != *baseTok.Native) {
		cp := *nt
		desiredTheme = &cp
	}
	themeChanged := !sameThemePtr(desiredTheme, p.overrideTheme.Peek())
	disChanged := paintDisabled != p.disSig.Peek()
	if !themeChanged && !disChanged {
		if p.pending {
			p.pending = false
			p.postGen++
		}
		return
	}
	if p.pending && p.pendingDis == paintDisabled && sameThemePtr(p.pendingTheme, desiredTheme) {
		return
	}
	p.postGen++
	gen := p.postGen
	p.pending = true
	p.pendingDis = paintDisabled
	p.pendingTheme = desiredTheme
	p.c.Post(func() {
		if !p.alive || gen != p.postGen {
			return
		}
		p.pending = false
		if p.disSig.Peek() != paintDisabled {
			p.disSig.Set(paintDisabled)
		}
		if !sameThemePtr(p.overrideTheme.Peek(), desiredTheme) {
			p.overrideTheme.Set(desiredTheme)
		}
	})
}

func (p *hostProbe) tokens(c *ui.Context) ui.Reader[*theme.Tokens] {
	return ui.NewMemo(func() *theme.Tokens {
		base := p.baseTokens.Get()
		if nt := p.overrideTheme.Get(); nt != nil {
			prefs := c.Preferences()
			tok := theme.TokensFor(nt)
			if prefs.HighContrast && !tok.HighContrast {
				cp := *nt
				hc := theme.NewAppearance(theme.AppearanceOptions{Mode: tok.Mode, HighContrast: true}).Theme
				cp.Border = hc.Border
				cp.Focus = hc.Focus
				tok = theme.TokensFor(&cp)
			}
			if prefs.ReduceTransparency {
				tok.ReduceTransparency = true
			}
			return &tok
		}
		return base
	})
}

func validFiniteRect(r ui.Rect) bool {
	return r.W > 0 && r.H > 0 &&
		!math.IsNaN(float64(r.X)) && !math.IsInf(float64(r.X), 0) &&
		!math.IsNaN(float64(r.Y)) && !math.IsInf(float64(r.Y), 0) &&
		!math.IsNaN(float64(r.W)) && !math.IsInf(float64(r.W), 0) &&
		!math.IsNaN(float64(r.H)) && !math.IsInf(float64(r.H), 0)
}
