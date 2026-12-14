package floatingpanel

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/floatingpanelcore"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
)

const shrinkGraceMargin float32 = 1e6

// Anchor tracks one mounted element as a floating panel positioning anchor or
// close focus-return target. Its zero value is ready to use; bind a mounted
// element with Bind inside the element's branch so unmount automatically
// detaches it without pinning window contexts. Never copy an Anchor after its
// first use.
type Anchor struct {
	cur          ui.Element
	sig          *ui.Signal[ui.Element]
	effDis       ui.Reader[bool]
	syncProbe    ui.Element
	focus        handlepool.Slot
	inView       ui.Reader[bool]
	inViewMargin ui.Reader[bool]
}

func (a *Anchor) ensureSig() *ui.Signal[ui.Element] {
	if a == nil {
		return nil
	}
	if a.sig == nil {
		a.sig = ui.NewSignal(a.cur)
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
	return (a.effDis != nil && a.effDis.Get()) || a.disabledNow()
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
		a.effDis = paintutil.EffectiveDisabled(el)
		a.syncProbe = paintutil.DisabledProbe(el)
		a.inView = el.InView(ui.InViewOptions{})
		a.inViewMargin = el.InView(ui.InViewOptions{
			Margin: s.Edges{Right: shrinkGraceMargin, Bottom: shrinkGraceMargin},
		})
		a.setEl(c, el, deferWrite)
	}
}

func (a *Anchor) detach(el ui.Element) {
	if a == nil || a.cur != el {
		return
	}
	a.cur = ui.Element{}
	a.effDis = nil
	a.syncProbe = ui.Element{}
	a.inView = nil
	a.inViewMargin = nil
	a.focus.Release()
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
	if a.syncProbe.Valid() {
		return paintutil.DisabledNow(el, a.syncProbe)
	}
	return a.effDis != nil && a.effDis.Peek()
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
