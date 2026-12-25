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
	// the watch stays dormant; on retirement Open is set to false before
	// Discard runs. When Open is nil, the watch stays active for the enclosing
	// reactive owner's lifetime (for example inside ui.Show).
	Open *ui.Signal[bool]
	// Disabled optionally supplies a synchronous effective-disabled reader in
	// addition to automatic paint-time ancestor disabled detection. Required
	// when observing leaf anchors (such as ui.Text) that cannot host an inert
	// child probe; without it, leaf anchors fail closed. Also recommended on
	// container anchors when deferred actions need synchronous same-event
	// ancestor-disable protection before the next paint pass.
	Disabled ui.Reader[bool]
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

type watchAnchorEnv struct {
	el            ui.Element
	valid         bool
	open          bool
	hidden        bool
	inView        bool
	disabled      bool
	lifeAlive     bool
	probeVerified bool
}

// WatchAnchorWith tracks anchor availability with full WatchAnchorOptions and
// returns a live availability guard for deferred actions. Checking the guard
// re-validates anchor state synchronously and retires immediately if anchor
// became unavailable. Leaf anchors that cannot host a child probe fail closed
// unless opts.Disabled is supplied.
func WatchAnchorWith(anchor ui.Element, opts WatchAnchorOptions) func() bool {
	c := ui.Current()
	hidden := c.WindowHidden()
	hasSource := !readers.IsNil(opts.Source)

	alive := true
	retired := false
	seenValid := false
	seenInView := false
	var checkLoop *ui.FrameLoop
	var checkStep int
	var checkRunning bool
	stopCheck := func() {
		checkRunning = false
		if checkLoop != nil {
			checkLoop.Stop()
		}
	}

	var curEl ui.Element
	var curProbe *anchorProbe
	var unlistenProbe func()
	paintDisSig := ui.NewSignal(false)
	probeOKSig := ui.NewSignal(false)

	detachProbe := func() {
		if unlistenProbe != nil {
			unlistenProbe()
			unlistenProbe = nil
		}
		curProbe = nil
	}

	attachProbe := func(el ui.Element) {
		if curEl == el {
			return
		}
		detachProbe()
		curEl = el
		seenInView = false
		if !el.Valid() {
			paintDisSig.Set(false)
			probeOKSig.Set(false)
			return
		}
		probe := ensureAnchorProbe(c, el)
		curProbe = probe
		if probe == nil {
			paintDisSig.Set(false)
			probeOKSig.Set(false)
			return
		}
		probeOKSig.Set(true)
		paintDisSig.Set(probe.disabled)
		unlistenProbe = probe.listen(c, func(d bool) {
			if !alive || curEl != el {
				return
			}
			if d != paintDisSig.Peek() {
				c.Post(func() {
					if alive && curEl == el {
						paintDisSig.Set(d)
					}
				})
			}
		})
	}

	isOpenNow := func() bool {
		if !alive || retired {
			return false
		}
		if opts.Open != nil {
			return opts.Open.Peek()
		}
		return true
	}

	retire := func() {
		if !isOpenNow() {
			return
		}
		retired = true
		stopCheck()
		if opts.Open != nil {
			opts.Open.Set(false)
		}
		if opts.Discard != nil {
			opts.Discard()
		}
	}

	// Fast static-invalid path when no reactive Source reader is supplied.
	if !hasSource && !anchor.Valid() {
		ui.Watch(func() bool {
			_ = hidden.Get()
			if opts.Open != nil {
				return opts.Open.Get()
			}
			return true
		}, func(openNow, _ bool) {
			if !alive {
				return
			}
			if opts.Open != nil && !openNow {
				retired = false
				return
			}
			retire()
		})
		ui.OnCleanup(func() { alive = false })
		return func() bool { return false }
	}

	// Mount initial probe synchronously when static anchor is already valid
	// (avoiding OwnedWrites by seeding signals before Watch mounts).
	if !hasSource && anchor.Valid() {
		curEl = anchor
		seenValid = true
		curProbe = ensureAnchorProbe(c, anchor)
		if curProbe != nil {
			paintDisSig = ui.NewSignal(curProbe.disabled)
			probeOKSig = ui.NewSignal(true)
			unlistenProbe = curProbe.listen(c, func(d bool) {
				if !alive || curEl != anchor {
					return
				}
				if d != paintDisSig.Peek() {
					c.Post(func() {
						if alive && curEl == anchor {
							paintDisSig.Set(d)
						}
					})
				}
			})
		}
	}

	checkLoop = ui.OnFrame(func(_ ui.Frame) bool {
		if !alive || !isOpenNow() {
			checkRunning = false
			return false
		}
		if checkStep == 0 {
			checkStep = 1
			// Wait until this frame's layout, paint, and afterFrame InView pass complete.
			return true
		}
		checkRunning = false
		el := curEl
		if hasSource {
			el = opts.Source.Peek()
		}
		explicitDis := !readers.IsNil(opts.Disabled) && opts.Disabled.Peek()
		probeDis := curProbe != nil && curProbe.disabled
		canVerifyDis := curProbe != nil || !readers.IsNil(opts.Disabled)
		iv := el.Valid() && el.InView(ui.InViewOptions{}).Peek()
		lifeOK := true
		if life := lookupAnchorLifecycle(c, el); life != nil {
			lifeOK = life.Peek()
		}
		if !el.Valid() || !lifeOK || hidden.Peek() || explicitDis || probeDis || !canVerifyDis || !iv {
			retire()
		}
		return false
	})
	checkLoop.Stop()

	ui.OnCleanup(func() {
		// If the anchor itself died while this watch still held an open overlay,
		// retire before marking dead; owner replacement while anchor stays valid
		// does not fire a stale discard.
		if isOpenNow() && curEl != (ui.Element{}) && !curEl.Valid() {
			retire()
		}
		alive = false
		stopCheck()
		detachProbe()
	})

	startFirstFrameCheck := func() {
		if !alive || checkRunning {
			return
		}
		checkStep = 0
		checkRunning = true
		checkLoop.Start()
	}

	var nextEnv, prevEnv watchAnchorEnv
	readers.Watch(func() bool {
		hid := hidden.Get()
		pDis := paintDisSig.Get()
		pOK := probeOKSig.Get()
		eDis := readBoolOpt(false, opts.Disabled)
		op := true
		if opts.Open != nil {
			op = opts.Open.Get()
		}
		el := anchor
		if hasSource {
			el = opts.Source.Get()
		}
		valid := el.Valid()
		iv := false
		lifeAlive := true
		if valid {
			iv = el.InView(ui.InViewOptions{}).Get()
			if life := lookupAnchorLifecycle(c, el); life != nil {
				lifeAlive = life.Get()
			}
		}
		nextEnv = watchAnchorEnv{
			el:            el,
			valid:         valid,
			open:          op,
			hidden:        hid,
			inView:        iv,
			disabled:      eDis || pDis,
			lifeAlive:     lifeAlive,
			probeVerified: pOK || !readers.IsNil(opts.Disabled),
		}
		return nextEnv == prevEnv
	}, func() {
		next, prev := nextEnv, prevEnv
		prevEnv = nextEnv
		if !alive {
			return
		}
		if hasSource && next.el != curEl {
			stopCheck()
			attachProbe(next.el)
			if curProbe != nil {
				next.probeVerified = true
				next.disabled = next.disabled || curProbe.disabled
			}
		}
		if next.valid {
			seenValid = true
		}
		if next.inView {
			seenInView = true
			stopCheck()
		}
		if opts.Open != nil && !next.open {
			retired = false
			stopCheck()
			return
		}
		if opts.Open != nil && next.open && !prev.open {
			retired = false
		}
		if !isOpenNow() {
			stopCheck()
			return
		}
		if !next.valid {
			if seenValid || !hasSource {
				retire()
				return
			}
			// Source may bind later in the same initial build via AnchorSlot.
			startFirstFrameCheck()
			return
		}
		probeDis := curProbe != nil && curProbe.disabled
		canVerifyDis := next.probeVerified || curProbe != nil || !readers.IsNil(opts.Disabled)
		if !next.lifeAlive || next.hidden || next.disabled || probeDis || !canVerifyDis {
			retire()
			return
		}
		if next.inView {
			return
		}
		if seenInView {
			retire()
			return
		}
		startFirstFrameCheck()
	})

	return func() bool {
		if !isOpenNow() {
			return false
		}
		el := curEl
		if hasSource {
			el = opts.Source.Peek()
		}
		explicitDis := !readers.IsNil(opts.Disabled) && opts.Disabled.Peek()
		probeDis := curProbe != nil && curProbe.disabled
		canVerifyDis := curProbe != nil || !readers.IsNil(opts.Disabled)
		lifeOK := true
		if life := lookupAnchorLifecycle(c, el); life != nil {
			lifeOK = life.Peek()
		}
		if !el.Valid() || !lifeOK || hidden.Peek() || explicitDis || probeDis || !canVerifyDis || (seenInView && !el.InView(ui.InViewOptions{}).Peek()) {
			retire()
			return false
		}
		return true
	}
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

type layoutSourceSnap struct {
	el            ui.Element
	valid         bool
	lifeAlive     bool
	size          ui.Size
	inView        bool
	dis           bool
	probeVerified bool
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
	paintDisSig := ui.NewSignal(false)
	probeOKSig := ui.NewSignal(false)
	var curEl ui.Element
	var curProbe *anchorProbe
	var unlistenProbe func()
	detachProbe := func() {
		if unlistenProbe != nil {
			unlistenProbe()
			unlistenProbe = nil
		}
		curProbe = nil
	}
	ui.OnCleanup(func() {
		alive = false
		detachProbe()
	})

	attachProbe := func(el ui.Element) {
		if curEl == el {
			return
		}
		detachProbe()
		curEl = el
		if !el.Valid() {
			paintDisSig.Set(false)
			probeOKSig.Set(false)
			return
		}
		probe := ensureAnchorProbe(c, el)
		curProbe = probe
		if probe == nil {
			paintDisSig.Set(false)
			probeOKSig.Set(false)
			return
		}
		probeOKSig.Set(true)
		paintDisSig.Set(probe.disabled)
		unlistenProbe = probe.listen(c, func(d bool) {
			if !alive || curEl != el {
				return
			}
			if d != paintDisSig.Peek() || !d && el.Bounds() != boundsSig.Peek() {
				c.Post(func() {
					if !alive || curEl != el {
						return
					}
					paintDisSig.Set(d)
					if !d && el.Valid() && (readers.IsNil(disabled) || !disabled.Peek()) {
						boundsSig.Set(el.Bounds())
					}
				})
			}
		})
	}

	var nextSnap, prevSnap layoutSourceSnap
	readers.Watch(func() bool {
		el := source.Get()
		pDis := paintDisSig.Get()
		pOK := probeOKSig.Get()
		eDis := readBoolOpt(false, disabled)
		if !el.Valid() {
			nextSnap = layoutSourceSnap{dis: pDis || eDis, probeVerified: pOK || !readers.IsNil(disabled)}
		} else {
			lifeAlive := true
			if life := lookupAnchorLifecycle(c, el); life != nil {
				lifeAlive = life.Get()
			}
			sz := el.Size().Get()
			iv := el.InView(ui.InViewOptions{}).Get()
			nextSnap = layoutSourceSnap{
				el:            el,
				valid:         true,
				lifeAlive:     lifeAlive,
				size:          sz,
				inView:        iv,
				dis:           pDis || eDis,
				probeVerified: pOK || !readers.IsNil(disabled),
			}
		}
		return nextSnap == prevSnap
	}, func() {
		next := nextSnap
		prevSnap = nextSnap
		if !alive {
			return
		}
		attachProbe(next.el)
		if !next.valid || !next.el.Valid() || !next.lifeAlive {
			readySig.Set(false)
			boundsSig.Set(ui.Rect{})
			return
		}
		canVerifyDis := next.probeVerified || curProbe != nil || !readers.IsNil(disabled)
		if !canVerifyDis {
			readySig.Set(false)
			boundsSig.Set(ui.Rect{})
			return
		}
		layout := next.el.LayoutBounds()
		hasLayout := next.size.Width > 0 || next.size.Height > 0 || layout.W > 0 || layout.H > 0
		dis := next.dis || paintDisSig.Peek() || (curProbe != nil && curProbe.disabled)
		ready := hasLayout && !dis
		readySig.Set(ready)
		if ready {
			boundsSig.Set(next.el.Bounds())
		} else {
			boundsSig.Set(ui.Rect{})
		}
	})

	return &AnchorLayout{ready: readySig, bounds: boundsSig}
}
