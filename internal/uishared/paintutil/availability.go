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

type observedDisabledReader struct {
	root     ui.Element
	probe    ui.Element
	reactive ui.Reader[bool]
	disposed *ui.Signal[bool]
}

func (r *observedDisabledReader) Get() bool {
	if r.disposed.Get() || !r.root.Valid() || !r.probe.Valid() {
		return true
	}
	return r.reactive.Get()
}

func (r *observedDisabledReader) Peek() bool {
	if r.disposed.Peek() || !r.root.Valid() || !r.probe.Valid() {
		return true
	}
	return r.reactive.Peek()
}

// ObserveDisabled mounts a single passive layout-and-transform probe on root
// without touching root's own Disabled binding. The returned reader updates
// during layout before paint and fails closed (true) on unmount or direct
// removal, while the synchronous check resolves inherited disabled state
// immediately inside input handlers before layout runs.
func ObserveDisabled(root ui.Element) (ui.Reader[bool], func() bool) {
	if !root.Valid() {
		return alwaysDisabled, func() bool { return true }
	}
	probe, ok := PassiveLeaf(root, WatchDisabledStyle)
	if !ok {
		return constBoolReader(false), func() bool { return !root.Valid() }
	}
	sz := probe.Size()
	reactive := ui.NewMemo(func() bool {
		return sz.Get().Width > 0
	})
	disposed := ui.NewSignal(false).OwnedWrite()
	reader := &observedDisabledReader{
		root:     root,
		probe:    probe,
		reactive: reactive,
		disposed: disposed,
	}
	// Direct root.Remove() leaves the enclosing owner alive without changing
	// probe width. AfterFrame publishes the invalidation once to Get() readers
	// without requesting additional frames.
	ui.AfterFrame(func() {
		if !disposed.Peek() && (!root.Valid() || !probe.Valid()) {
			disposed.Set(true)
		}
	})
	syncCheck := func() bool {
		if disposed.Peek() || !root.Valid() || !probe.Valid() {
			return true
		}
		return DisabledSync(root, probe)
	}
	ui.OnCleanup(func() {
		disposed.Set(true)
		if probe.Valid() {
			probe.Remove()
		}
		root = ui.Element{}
		probe = ui.Element{}
		reader.root = ui.Element{}
		reader.probe = ui.Element{}
	})
	return reader, syncCheck
}
