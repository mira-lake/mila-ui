package overlay

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// WatchAnchorOptions configures reactive anchor availability tracking for an
// open overlay.
type WatchAnchorOptions struct {
	// Source optionally supplies a reactive anchor element reader (such as an
	// *AnchorSlot bound inside the anchor's ui.Show branch). When non-nil,
	// Source takes precedence over the static anchor argument and automatically
	// retires the overlay whenever the anchor branch unmounts.
	Source ui.Reader[ui.Element]
	// Open optionally binds to the overlay's open signal. While Open is false
	// the probe and visibility stay warm but action checks are suspended.
	// On retirement Open is set to false before Discard runs.
	// When Open is nil, the watch stays active for the enclosing
	// reactive owner's lifetime (for example inside ui.Show).
	Open *ui.Signal[bool]
	// Disabled optionally supplies a synchronous effective-disabled reader in
	// addition to automatic paint-time ancestor disabled detection. Required
	// when observing leaf anchors (such as ui.Text) that cannot host an inert
	// child probe; without it, leaf anchors fail closed. Also recommended on
	// container anchors when deferred actions need synchronous same-event
	// ancestor-disable protection before the next paint pass.
	Disabled ui.Reader[bool]
	// IgnoreInput must mirror effective IgnoreInput bindings on the anchor
	// and its ancestors. The painter exposes inherited Disabled only.
	IgnoreInput ui.Reader[bool]
	// Discard is optional and runs once per retirement after Open is cleared.
	Discard func()
}

// WatchAnchor tracks the availability of one open overlay anchored to anchor
// and returns a live guard for deferred actions. Whenever anchor becomes
// invalid, unmounts (when bound via BindAnchorLifecycle or AnchorSlot),
// becomes disabled (directly or via any ancestor), hides/scrolls offscreen, or
// the window hides while open is true, WatchAnchor clears open (if supplied)
// and runs discard once.
func WatchAnchor(anchor ui.Element, open *ui.Signal[bool], discard func()) func() bool {
	return WatchAnchorWith(anchor, WatchAnchorOptions{
		Open:    open,
		Discard: discard,
	})
}

// WatchAnchorWith keeps the probe and viewport reading bound to the same
// source. Its guard rejects actions while the initial layout or a source
// change is pending. A missing leaf probe requires an explicit Disabled reader.
func WatchAnchorWith(anchor ui.Element, opts WatchAnchorOptions) func() bool {
	c := ui.Current()
	w := &anchorWatch{
		c: c, opts: opts, dynamic: !readers.IsNil(opts.Source),
		gate: AvailabilityGate{
			hidden: c.WindowHidden(), active: c.WindowActive(),
			disabled: opts.Disabled, ignored: opts.IgnoreInput,
		},
	}
	w.loop = ui.OnFrame(func(ui.Frame) bool {
		if w.waiting && !w.stepped {
			w.stepped = true
			return true
		}
		w.waiting = false
		w.check(true)
		return false
	})
	w.loop.Stop()
	// A slot can clear before its watch unmounts. Only a live replacement
	// owns the open signal after the original anchor disappears.
	lostAnchor := func() bool {
		return !w.dynamic || (!w.opts.Source.Peek().Valid() && !w.hasPendingReplacement())
	}
	ui.OnCleanup(func() {
		if el := w.gate.el; el != (ui.Element{}) && !el.Valid() && lostAnchor() {
			w.retire()
		}
		w.disposed = true
		w.stop()
		w.gate.clear()
	})

	// Direct removal does not publish InView or dispose the owner.
	afterLayout(c, false, func() {
		el := w.gate.el
		if el != (ui.Element{}) && !el.Valid() {
			w.gate.clear()
			if lostAnchor() {
				w.retire()
			}
		}
	})

	// Recheck the current binding outside paint. A late notification must
	// never dismiss a replacement using the previous probe.
	afterPaint := func() { w.check(false) }
	onPaint := func(disabled bool) {
		if disabled && w.isOpen() {
			c.Post(afterPaint)
		}
	}
	readers.Watch(func() bool {
		w.next = anchor
		if w.dynamic {
			w.next = w.opts.Source.Get()
		}
		w.open = w.opts.Open == nil || w.opts.Open.Get()
		w.blocked = w.gate.hidden.Get()
		w.nextShown = nil
		if w.next.Valid() {
			w.nextShown = w.next.InView(ui.InViewOptions{})
		}
		w.inView = w.nextShown != nil && w.nextShown.Get()
		if w.open {
			w.blocked = w.blocked || readBoolOpt(false, w.opts.Disabled) || readBoolOpt(false, w.opts.IgnoreInput)
			if life := lookupAnchorLifecycle(c, w.next); life != nil {
				w.blocked = w.blocked || !life.Get()
			}
		}
		return false
	}, func() {
		if w.disposed {
			return
		}
		g := &w.gate
		if g.el != w.next {
			w.reopened = false
			w.stop()
			w.seenInView = false
			g.shown = w.nextShown
			g.bind(c, w.next, onPaint)
		}
		w.seenValid = w.seenValid || g.el.Valid()
		if !w.open {
			w.reopened = false
			w.seenInView = false
			w.stop()
			return
		}
		w.seenInView = w.seenInView || w.inView
		if w.retired && w.opts.Open == nil {
			return
		}
		if !g.el.Valid() {
			// A slot may bind later in the same initial build or hold a live
			// synchronous replacement pending post publication.
			if !w.hasPendingReplacement() && (w.seenValid || !w.dynamic) {
				w.retire()
				return
			}
		} else if w.blocked || g.probe.blocks(w.opts.Disabled) || w.seenInView && !w.inView {
			w.retire()
			return
		}
		if w.inView {
			w.reopened = false
			w.stop()
			return
		}
		if !w.waiting {
			w.waiting = true
			w.stepped = false
			w.loop.Start()
		}
	})
	return func() bool { return w.check(false) }
}

// A dynamic source keeps the same watch across bindings. Only the probe
// and viewport reader follow the current element.
type anchorWatch struct {
	c                                   *ui.Context
	opts                                WatchAnchorOptions
	gate                                AvailabilityGate
	next                                ui.Element
	nextShown                           ui.Reader[bool]
	loop                                *ui.FrameLoop
	dynamic, open, inView, blocked      bool
	waiting, stepped, retired, disposed bool
	seenValid, seenInView, reopened     bool
}

func (w *anchorWatch) hasPendingReplacement() bool {
	slot, ok := w.opts.Source.(*AnchorSlot)
	return ok && slot.hasPendingValid()
}

func (w *anchorWatch) isOpen() bool {
	return !w.disposed && !w.retired && (w.opts.Open == nil || w.opts.Open.Peek())
}

func (w *anchorWatch) stop() {
	if w.waiting {
		w.waiting = false
		w.loop.Stop()
	}
}

func (w *anchorWatch) retire() {
	// Discard may flush a reopen before it returns. The watch still
	// enforces availability, but must not notify the host recursively.
	if w.retired && w.opts.Open != nil {
		w.opts.Open.Set(false)
		return
	}
	if !w.isOpen() {
		return
	}
	w.retired = true
	w.stop()
	if w.opts.Open != nil {
		w.opts.Open.Set(false)
	}
	// Mark the notification before calling out: a nested flush may
	// already observe a valid replacement and clear the mark.
	if !w.reopened && w.opts.Discard != nil {
		w.reopened = w.opts.Open != nil
		w.opts.Discard()
		if w.opts.Open != nil && !w.opts.Open.Peek() {
			w.reopened = false
		}
	}
	// A bound signal can reopen in the same batch. Only an unbound watch
	// retires for good.
	w.retired = w.opts.Open == nil
}

func (w *anchorWatch) check(deadline bool) bool {
	el := w.gate.el
	if !w.isOpen() || w.dynamic && w.opts.Source.Peek() != el {
		return false
	}
	if !el.Valid() {
		if !w.hasPendingReplacement() && (deadline || w.seenValid || !w.dynamic) {
			w.retire()
		}
		return false
	}
	if life := lookupAnchorLifecycle(w.c, el); life != nil && !life.Peek() {
		w.retire()
		return false
	}
	state := w.gate.Peek()
	if state.Hidden || state.Disabled || state.IgnoreInput || !state.InView && (deadline || w.seenInView) {
		w.retire()
		return false
	}
	return state.CanAct()
}

// AnchorLayout exposes reactive layout-readiness and visual-bounds readers for
// an observed source element.
type AnchorLayout struct {
	ready  ui.Reader[bool]
	bounds ui.Reader[ui.Rect]
}

// Ready reports whether the source element is currently mounted, has positive
// committed layout dimensions, and is verified enabled (including ancestors).
func (l *AnchorLayout) Ready() ui.Reader[bool] {
	if l == nil || l.ready == nil {
		return ui.NewSignal(false)
	}
	return l.ready
}

type staticElementReader struct{ el ui.Element }

func (r staticElementReader) Get() ui.Element  { return r.el }
func (r staticElementReader) Peek() ui.Element { return r.el }

type staticRectReader struct{}

func (staticRectReader) Get() ui.Rect  { return ui.Rect{} }
func (staticRectReader) Peek() ui.Rect { return ui.Rect{} }

type rectCell struct {
	val ui.Rect
	rev *ui.Signal[uint64]
}

func newRectCell() *rectCell {
	return &rectCell{rev: ui.NewSignal[uint64](0)}
}

func (r *rectCell) Get() ui.Rect {
	_ = r.rev.Get()
	return r.val
}

func (r *rectCell) Peek() ui.Rect {
	return r.val
}

func (r *rectCell) Set(v ui.Rect) {
	if r.val == v {
		return
	}
	r.val = v
	r.rev.Set(r.rev.Peek() + 1)
}

// Bounds returns the source element's latest committed visual window bounds.
func (l *AnchorLayout) Bounds() ui.Reader[ui.Rect] {
	if l == nil || l.bounds == nil {
		return staticRectReader{}
	}
	return l.bounds
}

// WatchAnchorLayout tracks whether source has committed positive layout and is
// enabled, along with its live visual bounds. It attaches no callbacks to
// source's Draw or DrawOver slots. When source is mounted inside a conditional
// branch, bind it via BindAnchorLifecycle or AnchorSlot so longer-lived layout
// watchers clear Ready and Bounds immediately upon unmount.
func WatchAnchorLayout(source ui.Element) *AnchorLayout {
	return WatchAnchorLayoutWith(staticElementReader{el: source}, nil)
}

// WatchAnchorLayoutWith tracks layout readiness and visual bounds for source
// with an optional synchronous disabled reader. Leaf anchors that cannot host
// an inert child probe fail closed (Ready stays false) unless disabled is
// non-nil.
func WatchAnchorLayoutWith(source ui.Reader[ui.Element], disabled ui.Reader[bool]) *AnchorLayout {
	readySig := ui.NewSignal(false)
	boundsSig := newRectCell()
	if readers.IsNil(source) {
		return &AnchorLayout{ready: readySig, bounds: boundsSig}
	}

	c := ui.Current()
	var b struct {
		anchorBinding
		disProbe                     ui.Element
		next                         ui.Element
		blocked, permitted, disposed bool
	}
	clearDisProbe := func() {
		if b.disProbe.Valid() {
			b.disProbe.Remove()
		}
		b.disProbe = ui.Element{}
	}
	ui.OnCleanup(func() {
		b.disposed = true
		clearDisProbe()
		b.clear()
	})

	verifiedEnabled := func() bool {
		if b.probe == nil {
			return true
		}
		if b.disProbe.Valid() {
			if _, _, ok := b.el.WindowToLocal(0, 0); ok {
				return !mount.DisabledSync(b.el, b.disProbe)
			}
		}
		return b.probe.painted && !b.probe.disabled
	}

	publish := func() {
		var box ui.Rect
		if b.permitted && b.el.Valid() && verifiedEnabled() {
			r := b.el.LayoutBounds()
			if r.W > 0 && r.H > 0 {
				if bounds := b.el.Bounds(); bounds.W > 0 && bounds.H > 0 {
					box = bounds
				}
			}
		}
		boundsSig.Set(box)
		readySig.Set(box.W > 0 && box.H > 0)
	}

	readers.Watch(func() bool {
		b.next = source.Get()
		b.blocked = readBoolOpt(false, disabled)
		if b.next.Valid() {
			_ = b.next.Size().Get()
			// Arm visibility before Ready is published. A reader created by a
			// Ready consumer would miss the first committed frame.
			_ = b.next.InView(ui.InViewOptions{}).Get()
			if l := lookupAnchorLifecycle(c, b.next); l != nil {
				b.blocked = !l.Get() || b.blocked
			}
		}
		return false
	}, func() {
		if b.disposed {
			return
		}
		if b.el != b.next {
			clearDisProbe()
			b.bind(c, b.next, nil)
			// An already-laid-out anchor bound to a fresh paint probe has not
			// painted that probe yet. Mount a zero-size disabled sentinel so
			// enabled anchors publish Ready immediately while disabled or
			// singular-transform anchors still fail closed.
			if b.probe != nil && !b.probe.painted {
				if r := b.el.LayoutBounds(); r.W > 0 && r.H > 0 {
					b.disProbe = paintutil.DisabledProbe(b.el)
				}
			}
		}
		b.permitted = !b.blocked && (b.probe != nil || !readers.IsNil(disabled))
		publish()
	})
	// Size and InView stay unchanged during pure translations. Sampling
	// committed geometry does not request another frame.
	afterLayout(c, false, publish)
	return &AnchorLayout{ready: readySig, bounds: boundsSig}
}
