package overlay

import (
	"github.com/egoist/mygo/ui"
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
	hidden, active := c.WindowHidden(), c.WindowActive()
	dynamic := !readers.IsNil(opts.Source)
	var el ui.Element
	var probe *anchorProbe
	var release func()
	var loop *ui.FrameLoop
	var waiting, stepped, retired, seenValid, seenInView bool
	alive := true

	isOpen := func() bool {
		return alive && !retired && (opts.Open == nil || opts.Open.Peek())
	}
	stop := func() {
		if waiting {
			waiting = false
			loop.Stop()
		}
	}
	retire := func() {
		if !isOpen() {
			return
		}
		retired = true
		stop()
		if opts.Open != nil {
			opts.Open.Set(false)
		}
		if opts.Discard != nil {
			opts.Discard()
		}
		// A bound signal can reopen in this same batch, before its watcher
		// observes the closed value. Only an unbound watch retires for good.
		retired = opts.Open == nil
	}

	// Use one live check for deferred actions and the initial visibility
	// deadline. Never retire a replacement using the previous probe.
	check := func(deadline bool) bool {
		if !isOpen() || dynamic && opts.Source.Peek() != el {
			return false
		}
		if !el.Valid() {
			if deadline || seenValid || !dynamic {
				retire()
			}
			return false
		}
		if life := lookupAnchorLifecycle(c, el); life != nil && !life.Peek() {
			retire()
			return false
		}
		state := Availability{
			Unpainted:   probe != nil && !probe.painted,
			InView:      el.InView(ui.InViewOptions{}).Peek(),
			Disabled:    peekBlocked(opts.Disabled) || probe.blocks(opts.Disabled),
			IgnoreInput: peekBlocked(opts.IgnoreInput),
			Hidden:      hidden.Peek(),
			Inactive:    !active.Peek(),
		}
		if state.Hidden || state.Disabled || state.IgnoreInput || !state.InView && (deadline || seenInView) {
			retire()
			return false
		}
		return state.CanAct()
	}
	loop = ui.OnFrame(func(ui.Frame) bool {
		if waiting && !stepped {
			stepped = true
			return true
		}
		waiting = false
		check(true)
		return false
	})
	loop.Stop()
	ui.OnCleanup(func() {
		if el != (ui.Element{}) && !el.Valid() {
			retire()
		}
		alive = false
		stop()
		if release != nil {
			release()
		}
	})

	// Disabled changes arrive during drawing. Recheck the current binding
	// outside paint so a late notification cannot dismiss a new anchor.
	afterPaint := func() { check(false) }
	onPaint := func(disabled bool) {
		if disabled && isOpen() {
			c.Post(afterPaint)
		}
	}
	var next ui.Element
	var open, inView, blocked bool
	readers.Watch(func() bool {
		next = anchor
		if dynamic {
			next = opts.Source.Get()
		}
		open = opts.Open == nil || opts.Open.Get()
		blocked = hidden.Get()
		inView = next.Valid() && next.InView(ui.InViewOptions{}).Get()
		if open {
			blocked = blocked || readBoolOpt(false, opts.Disabled) || readBoolOpt(false, opts.IgnoreInput)
			if life := lookupAnchorLifecycle(c, next); life != nil {
				blocked = blocked || !life.Get()
			}
		}
		return false
	}, func() {
		if !alive {
			return
		}
		if el != next {
			stop()
			if release != nil {
				release()
				release = nil
			}
			el = next
			seenInView = false
			probe = ensureAnchorProbe(c, el)
			if probe != nil {
				release = probe.listen(c, onPaint)
			}
		}
		seenValid = seenValid || el.Valid()
		seenInView = seenInView || inView
		if !open {
			stop()
			return
		}
		if retired {
			return
		}
		if !el.Valid() {
			// A slot may bind later in the same initial build.
			if seenValid || !dynamic {
				retire()
				return
			}
		} else if blocked || probe.blocks(opts.Disabled) || seenInView && !inView {
			retire()
			return
		}
		if inView {
			stop()
			return
		}
		if !waiting {
			waiting = true
			stepped = false
			loop.Start()
		}
	})
	return func() bool { return check(false) }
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
	alive := true
	var el ui.Element
	var probe *anchorProbe
	var unlisten func()
	var permitted bool
	ui.OnCleanup(func() {
		alive = false
		if unlisten != nil {
			unlisten()
		}
	})

	publish := func() {
		var box ui.Rect
		if permitted && el.Valid() && (probe == nil || !probe.disabled) {
			r := el.LayoutBounds()
			if r.W > 0 && r.H > 0 {
				if bounds := el.Bounds(); bounds.W > 0 && bounds.H > 0 {
					box = bounds
				}
			}
		}
		boundsSig.Set(box)
		readySig.Set(box.W > 0 && box.H > 0)
	}

	var next ui.Element
	var blocked bool
	readers.Watch(func() bool {
		next = source.Get()
		blocked = readBoolOpt(false, disabled)
		if next.Valid() {
			_ = next.Size().Get()
			// Arm visibility before Ready is published. A reader created by a
			// Ready consumer would miss the first committed frame.
			_ = next.InView(ui.InViewOptions{}).Get()
			if l := lookupAnchorLifecycle(c, next); l != nil {
				blocked = !l.Get() || blocked
			}
		}
		return false
	}, func() {
		if !alive {
			return
		}
		if el != next {
			if unlisten != nil {
				unlisten()
				unlisten = nil
			}
			el = next
			probe = ensureAnchorProbe(c, el)
			if probe != nil {
				unlisten = probe.listen(c, nil)
			}
		}
		permitted = !blocked && (probe != nil || !readers.IsNil(disabled))
		publish()
	})
	// Size and InView stay unchanged during pure translations. Sampling
	// committed geometry does not request another frame.
	afterLayout(c, false, publish)
	return &AnchorLayout{ready: readySig, bounds: boundsSig}
}
