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

// TrackAvailability mounts once with el and returns a non-subscribing
// sampler. Supply the same effective ignoreInput reader as the element and
// its ancestors, since IgnoreInput has no paint-time getter. A container
// observes inherited Disabled at paint. Supply disabled for same-event
// changes and always for leaves that cannot host a paint probe.
// A press owner must cancel its own pending press on loss of eligibility.
func TrackAvailability(el ui.Element, disabled, ignoreInput ui.Reader[bool]) func() Availability {
	c := ui.Current()
	shown, hidden, active := el.InView(ui.InViewOptions{}), c.WindowHidden(), c.WindowActive()
	probe := ensureAnchorProbe(c, el)
	if probe != nil {
		ui.OnCleanup(probe.listen(c, nil))
	}
	before, alive := !shown.Peek(), true
	if before {
		afterLayout(c, true, func() { before = false })
	}
	ui.OnCleanup(func() { alive = false })
	return func() Availability {
		if !alive || !el.Valid() {
			return Availability{}
		}
		inView := shown.Peek()
		return Availability{
			BeforeLayout: before && !inView,
			InView:       inView,
			Unpainted:    probe != nil && !probe.painted,
			Disabled:     peekBlocked(disabled) || probe.blocks(disabled),
			IgnoreInput:  peekBlocked(ignoreInput),
			Hidden:       hidden.Peek(),
			Inactive:     !active.Peek(),
		}
	}
}
