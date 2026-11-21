// Package handlepool reuses native handles within their owning window.
package handlepool

import "github.com/egoist/mygo/ui"

type poolKey struct{}

// Pool keeps returned handles available for reuse on the UI thread.
type Pool struct {
	free    []ui.Handle
	pending []ui.Handle
}

// For returns the current window's pool and makes safe returns available.
func For(c *ui.Context) *Pool {
	p := ui.Local(c.Root(), poolKey{}, func() Pool { return Pool{} })
	pending := p.pending[:0]
	for _, h := range p.pending {
		// A snapshot can return a handle after Bind in the same build pass.
		if c.Resolve(h).Valid() {
			pending = append(pending, h)
		} else {
			p.free = append(p.free, h)
		}
	}
	clear(p.pending[len(pending):])
	p.pending = pending
	return p
}

// Take returns an available handle or a zero handle ready for its first Bind.
func (p *Pool) Take() ui.Handle {
	last := len(p.free) - 1
	if last < 0 {
		return ui.Handle{}
	}
	h := p.free[last]
	p.free[last] = ui.Handle{}
	p.free = p.free[:last]
	return h
}

// Put cancels pending focus and returns h. The caller relinquishes every use
// of h, including any subsequent Bind.
func (p *Pool) Put(h ui.Handle) {
	if h == (ui.Handle{}) {
		return
	}
	h.CancelFocus()
	p.pending = append(p.pending, h)
}

type lease struct {
	handle ui.Handle
	pool   *Pool
}

func (l *lease) Close() error {
	l.pool.Put(l.handle)
	l.handle = ui.Handle{}
	return nil
}

// Local lends an element a window handle for its mounted lifetime. Retained
// pointers to the handle are cleared when the element's local state closes.
func Local(c *ui.Context, e ui.Element, key any) *ui.Handle {
	l := ui.Local(e, key, func() lease {
		p := For(c)
		return lease{handle: p.Take(), pool: p}
	})
	return &l.handle
}
