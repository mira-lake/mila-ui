package overlay

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// Availability is one synchronous snapshot. Its zero value blocks both
// actions and animation. An element that has never entered the viewport
// loses the animation grace period after its first layout pass.
type Availability struct {
	BeforeLayout, InView bool
	// Unpainted means a container has yet to report inherited Disabled.
	// A transparent entrance may need animation before its first paint.
	Unpainted             bool
	Disabled, IgnoreInput bool
	Hidden, Inactive      bool
}

// CanAct requires positive visibility. Check it at press and again before
// confirmation, opening or submission, including after a timer fires.
func (a Availability) CanAct() bool {
	return a.InView && !a.BeforeLayout && !a.Unpainted && a.CanAnimate()
}

// CanAnimate also admits the first layout pass for purely visual work.
func (a Availability) CanAnimate() bool {
	return (a.InView || a.BeforeLayout) && !a.Disabled && !a.IgnoreInput && !a.Hidden && !a.Inactive
}

func peekBlocked(r ui.Reader[bool]) bool { return !readers.IsNil(r) && r.Peek() }

// A leaf has no probe and must supply its own effective disabled state.
func (p *anchorProbe) blocks(disabled ui.Reader[bool]) bool {
	if p == nil {
		return readers.IsNil(disabled)
	}
	return p.disabled
}

// Keep the current probe and its cleanup tied to the same element when
// an anchor slot is rebound. A leaf still has a valid element but no probe.
type anchorBinding struct {
	el      ui.Element
	probe   *anchorProbe
	release func()
}

func (b *anchorBinding) clear() {
	if b.release != nil {
		b.release()
	}
	*b = anchorBinding{}
}

func (b *anchorBinding) bind(c *ui.Context, el ui.Element, onPaint func(bool)) {
	b.clear()
	b.el = el
	b.probe = ensureAnchorProbe(c, el)
	if b.probe != nil {
		b.release = b.probe.listen(c, onPaint)
	}
}

// AvailabilityGate provides reactive and synchronous views of one element.
type AvailabilityGate struct {
	anchorBinding
	shown, hidden, active, disabled, ignored ui.Reader[bool]
	rev                                      *ui.Signal[uint64]
	before, painted, blocked                 bool
}

// TrackAvailability mounts a gate with el. Supply the same effective
// ignoreInput reader as the element and its ancestors, since IgnoreInput
// has no paint-time getter. A container observes inherited Disabled at
// paint. Supply disabled for same-event changes and for leaves without a
// paint probe. A press owner must cancel pending work on loss of eligibility.
func TrackAvailability(el ui.Element, disabled, ignoreInput ui.Reader[bool]) *AvailabilityGate {
	c := ui.Current()
	g := &AvailabilityGate{
		shown:  el.InView(ui.InViewOptions{}),
		hidden: c.WindowHidden(), active: c.WindowActive(),
		disabled: disabled, ignored: ignoreInput,
	}
	g.bind(c, el, func(disabled bool) {
		if !g.painted || g.blocked != disabled {
			g.painted, g.blocked = true, disabled
			if g.rev != nil {
				c.Post(func() { g.bump() })
			}
		}
	})
	if p := g.probe; p != nil {
		g.painted, g.blocked = p.painted, p.disabled
	}
	g.before = !g.shown.Peek()
	if g.before {
		afterLayout(c, true, func() {
			g.before = false
			if !g.shown.Peek() {
				g.bump()
			}
		})
	}
	ui.OnCleanup(func() {
		g.clear()
		g.rev = nil
	})
	return g
}

func (g *AvailabilityGate) bump() {
	if g.rev != nil {
		g.rev.Set(g.rev.Peek() + 1)
	}
}

// Get subscribes a Watch or Memo to eligibility, including initial layout,
// first paint and inherited disabled changes.
func (g *AvailabilityGate) Get() Availability {
	if !g.el.Valid() {
		return Availability{}
	}
	if g.rev == nil {
		g.rev = ui.NewSignal[uint64](0)
	}
	_ = g.rev.Get()
	return g.read(true)
}

// Peek samples current eligibility without subscribing. Check Peek().CanAct()
// at input time and again before committing a deferred action.
func (g *AvailabilityGate) Peek() Availability {
	if !g.el.Valid() {
		return Availability{}
	}
	return g.read(false)
}

func (g *AvailabilityGate) read(track bool) Availability {
	read := func(r ui.Reader[bool]) bool {
		if track {
			return readBoolOpt(false, r)
		}
		return peekBlocked(r)
	}
	shown := read(g.shown)
	return Availability{
		BeforeLayout: g.before && !shown,
		InView:       shown,
		Unpainted:    g.probe != nil && !g.probe.painted,
		Disabled:     read(g.disabled) || g.probe.blocks(g.disabled),
		IgnoreInput:  read(g.ignored),
		Hidden:       read(g.hidden),
		Inactive:     !read(g.active),
	}
}
