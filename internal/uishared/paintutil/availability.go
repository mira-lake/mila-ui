package paintutil

import (
	"github.com/egoist/mygo/ui"
)

type constBoolReader bool

func (r constBoolReader) Get() bool  { return bool(r) }
func (r constBoolReader) Peek() bool { return bool(r) }

const alwaysDisabled constBoolReader = true

type effectiveDisabledReader struct {
	c         *ui.Context
	target    ui.Element
	probe     ui.Element
	sig       *ui.Signal[bool]
	alive     bool
	latest    bool
	published bool
	pending   bool
}

// Get subscribes to the element's effective disabled state (true = disabled).
func (r *effectiveDisabledReader) Get() bool {
	v := r.sig.Get()
	if !r.alive || !r.target.Valid() {
		return true
	}
	return v
}

// Peek returns the latest sampled disabled state without subscribing. Disposed
// or invalid targets are treated as disabled (true).
func (r *effectiveDisabledReader) Peek() bool {
	if !r.alive || !r.target.Valid() {
		return true
	}
	return r.latest
}

// EffectiveDisabled mounts a passive, zero-layout paint child on el that
// mirrors el's effective disabled state (including inherited ancestor state)
// as a reactive reader. Polarity: true means effectively disabled (matching
// Painter.Disabled() and direct sibling Element.Disabled bindings).
//
// EffectiveDisabled never modifies el's own Draw, OnHover, OnKey, focus, hit
// order, or Disabled property. Never write the returned reader back onto el or
// any ancestor of el (that would self-lock). For invalid or unsupported leaf
// elements, EffectiveDisabled returns a constant true reader without panicking.
func EffectiveDisabled(el ui.Element) ui.Reader[bool] {
	if !el.Valid() {
		return alwaysDisabled
	}
	probe, ok := PassiveLeaf(el, ProbeStyle)
	if !ok {
		return alwaysDisabled
	}
	c := ui.Current()
	r := &effectiveDisabledReader{
		c:      c,
		target: el,
		probe:  probe,
		sig:    ui.NewSignal(false).OwnedWrite(),
		alive:  true,
	}
	flush := func() {
		r.pending = false
		if !r.alive {
			return
		}
		if !r.target.Valid() {
			r.latest = true
			r.published = true
			r.sig.Set(true)
			return
		}
		next := r.latest
		if next != r.published {
			r.published = next
			r.sig.Set(next)
		}
	}
	probe.Draw(func(p *ui.Painter, _ ui.Rect) {
		if !r.alive {
			return
		}
		d := p.Disabled()
		r.latest = d
		if !r.pending && d != r.published {
			r.pending = true
			r.c.Post(flush)
		}
	})
	// Direct removal can leave the enclosing scope alive with no more
	// probe draws. AfterFrame observes removal without requesting frames.
	ui.AfterFrame(func() {
		if r.alive && !r.published && !r.target.Valid() {
			flush()
		}
	})
	ui.OnCleanup(func() {
		r.alive = false
		r.latest = true
		r.published = true
		if r.probe.Valid() {
			r.probe.Remove()
		}
		r.sig.Set(true)
	})
	return r
}
