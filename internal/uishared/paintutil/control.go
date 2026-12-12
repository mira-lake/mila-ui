package paintutil

import "github.com/egoist/mygo/ui"

// ControlProbe observes the host's inherited state and checks the actual
// interactive child separately. A control can disable its child without
// overwriting a Disabled binding on the host.
type ControlProbe struct {
	*HostProbe
	child, indicator ui.Element
}

// ObserveControl keeps paint subscriptions on host. The child is consulted
// synchronously, including between the last paint and an input event.
func ObserveControl(host, child ui.Element, track bool, ownDisabled func() bool) *ControlProbe {
	p := NewHostProbe(track, ownDisabled, nil)
	probe := &ControlProbe{HostProbe: p, child: child, indicator: DisabledProbe(child)}
	p.attachPaint(host, true)
	return probe
}

// Get tracks inherited changes and ignores a disabled sample after re-enabling.
func (p *ControlProbe) Get() bool {
	if p != nil && p.signal != nil {
		_ = p.signal.Get()
	}
	return p.Peek()
}

// Peek samples without subscribing. The outer host can be enabled even
// when the interactive child is disabled.
func (p *ControlProbe) Peek() bool {
	if p == nil || !p.disabled {
		return false
	}
	return !p.indicator.Valid() || DisabledNow(p.child, p.indicator)
}

// IsDisabledSync checks input eligibility after the current batch. If the
// entire child has a singular transform, fall back to the painted state.
func (p *ControlProbe) IsDisabledSync() bool {
	if p == nil {
		return false
	}
	ui.Flush()
	if !p.indicator.Valid() {
		return p.Peek()
	}
	if !p.child.Valid() {
		return true
	}
	if !DisabledNow(p.child, p.indicator) {
		return false
	}
	_, _, ok := p.child.WindowToLocal(0, 0)
	return ok || p.disabled
}
