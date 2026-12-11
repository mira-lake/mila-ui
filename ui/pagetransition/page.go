package pagetransition

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
)

// Effect selects the motion used when one page replaces another.
type Effect uint8

const (
	// Fade fades the old page out and the new page in, one after the other.
	// It is the default and the peer-to-peer switch: tabs, settings sections
	// and other views on the same level. Pages do not overlap.
	Fade Effect = iota
	// Slide moves the new page in from the side the navigation came from
	// while the old page leaves the other way, for drilling into a detail or
	// coming back. The pages overlap without fading.
	Slide
	// Rise lifts the new page into place while the old page fades out, for a
	// top-level navigation change. Pages do not overlap.
	Rise
	// None replaces the pages at once.
	None
)

// Direction describes where the incoming page comes from. It only changes
// Slide; Fade, Rise and None ignore it.
type Direction uint8

const (
	// Forward is navigation into a deeper page: the new page comes from the
	// trailing edge, to the right in a left-to-right layout.
	Forward Direction = iota
	// Back is navigation to the previous level: the new page comes from the
	// leading edge.
	Back
	// Across is a peer-to-peer change. A Slide has no peer side, so it moves
	// like Forward; choose Fade for level changes.
	Across
)

// Options configures a page region. The zero value is a peer-to-peer Fade.
// Keep the effect and direction in host state beside the current page.
type Options struct {
	// Effect chooses the motion. Values outside the declared effects use Fade.
	Effect Effect
	// EffectFunc optionally supplies a reactive Effect reader (for example
	// sig.Get). When non-nil, it takes precedence over Effect.
	EffectFunc func() Effect
	// Direction chooses the side for Slide. The zero value is Forward; values
	// outside the declared directions also use Forward.
	Direction Direction
	// DirectionFunc optionally supplies a reactive Direction reader. When
	// non-nil, it takes precedence over Direction.
	DirectionFunc func() Direction
	// ReduceMotion selects the reduced-motion fade for new swaps even when
	// the desktop does not ask for less motion. An in-flight slide can finish.
	// The system preference is always respected.
	ReduceMotion bool
	// ReduceMotionFunc optionally supplies a reactive per-instance
	// reduced-motion predicate. When non-nil, true suppresses sliding/rising.
	ReduceMotionFunc func() bool
}

type pageEntry[K comparable] struct {
	seq  uint64
	key  K
	kind motionKind
}

type regionSnap[K comparable] struct {
	page      K
	effect    Effect
	direction Direction
	reduced   bool
	layout    ui.Direction
	visible   bool
}

func combineReduce(local bool, fn func() bool) ui.Reader[bool] {
	if local {
		return motion.Reduced(true)
	}
	if fn != nil {
		return motion.Reduced(fn)
	}
	return motion.Reduced(false)
}

func normalizeEffect(e Effect, reduced bool) Effect {
	if e > None {
		e = Fade
	}
	if e != None && reduced {
		return Fade
	}
	return e
}

// Region builds the current page inside a clipped, growing region and
// transitions it whenever page returns a new identity. The caller owns page
// state, navigation direction, content, and history; Region owns only the
// presentation.
//
// Give the region a bounded parent. The page fills the region, and scrolling,
// focus, and an opaque page surface remain the page's responsibility. Fade and
// Rise finish the outgoing page before mounting the incoming one so input and
// assistive technology skip both pages during the exit; Slide overlaps two
// opaque pages so a page without its own background lets the outgoing page show
// through. Region does not move keyboard focus by itself. Hidden or offscreen
// regions swap immediately without scheduling delayed exit timers.
func Region[K comparable](page func() K, o Options, body func(K)) ui.Element {
	c := ui.Current()
	root := ui.Column().Style(
		s.Grow(1),
		s.MinWidth(0),
		s.MinHeight(0),
		s.Overflow(s.Clip),
	)
	if page == nil {
		return root
	}

	reduced := combineReduce(o.ReduceMotion, o.ReduceMotionFunc)
	inView := root.InView(ui.InViewOptions{})
	winHidden := c.WindowHidden()

	readEffect := func() Effect {
		if o.EffectFunc != nil {
			return o.EffectFunc()
		}
		return o.Effect
	}
	readDirection := func() Direction {
		if o.DirectionFunc != nil {
			return o.DirectionFunc()
		}
		return o.Direction
	}
	readLayoutDir := func() ui.Direction {
		dir := c.Direction()
		if root.Valid() {
			root.Children(func() { dir = ui.Untrack(c.Direction) })
		}
		return dir
	}

	initPage := ui.Untrack(page)
	initReduced := reduced.Peek()
	initEffect := normalizeEffect(ui.Untrack(readEffect), initReduced)
	initDir := ui.Untrack(readDirection)
	initLayout := ui.Untrack(readLayoutDir)
	initSpec := resolveMotion(initEffect, initDir, initLayout)

	var seq uint64 = 1
	firstEntry := pageEntry[K]{seq: seq, key: initPage, kind: initSpec.kind}

	exitAttr := initSpec.exitAttr
	initialEntries := []pageEntry[K]{firstEntry}
	var layerEntries *ui.Signal[[]pageEntry[K]]
	layerEpoch := ui.NewSignal(0).OwnedWrite()

	var (
		alive        = true
		currentPage  = initPage
		activeExit   = initSpec.exitDur
		hasPending   = false
		pendingEntry pageEntry[K]
		cancelTimer  func()
		timerGen     uint64
	)

	stopTimer := func() {
		timerGen++
		if cancelTimer != nil {
			cancelTimer()
			cancelTimer = nil
		}
		hasPending = false
	}

	ui.OnCleanup(func() {
		alive = false
		stopTimer()
	})

	root.Children(func() {
		ui.DynamicOn(layerEpoch.Get, func(int) {
			localEntries := ui.NewSignalFunc(initialEntries, slices.Equal).OwnedWrite()
			layerEntries = localEntries

			layer := ui.Column().Style(
				s.Width(s.Fill),
				s.Height(s.Fill),
				s.MinWidth(0),
				s.MinHeight(0),
			).ChildExit(s.Dynamic(func() s.Attr {
				return exitAttr
			}))
			layer.Children(func() {
				ui.For(localEntries, func(it pageEntry[K]) uint64 { return it.seq }, func(it pageEntry[K]) {
					spec := specForKind(it.kind)
					attrs := []s.Attr{
						s.Position(s.Absolute),
						s.Top(0),
						s.Right(0),
						s.Bottom(0),
						s.Left(0),
						s.MinWidth(0),
						s.MinHeight(0),
					}
					if spec.trans != nil {
						attrs = append(attrs,
							ui.Animate(spec.trans),
							s.Enter(spec.enterAttr),
							s.Exit(spec.exitAttr),
						)
					}
					view := ui.Column().Style(attrs...)
					if body != nil {
						view.Children(func() { body(it.key) })
					}
				})
			})
		})
	})

	initialized := false
	ui.Watch(func() regionSnap[K] {
		red := reduced.Get()
		return regionSnap[K]{
			page:      page(),
			effect:    normalizeEffect(readEffect(), red),
			direction: readDirection(),
			reduced:   red,
			layout:    readLayoutDir(),
			visible:   inView.Get() && !winHidden.Get(),
		}
	}, func(in, _ regionSnap[K]) {
		if !alive {
			return
		}
		spec := resolveMotion(in.effect, in.direction, in.layout)
		exitAttr = spec.exitAttr

		if !initialized {
			initialized = true
			return
		}

		// If the region became invisible while waiting for a sequential exit,
		// cancel the timer and mount the pending page immediately.
		if !in.visible && hasPending && in.page == currentPage {
			entry := pendingEntry
			stopTimer()
			activeExit = specForKind(entry.kind).exitDur
			initialEntries = []pageEntry[K]{entry}
			layerEpoch.Set(layerEpoch.Peek() + 1)
			return
		}

		if in.page == currentPage {
			return
		}
		currentPage = in.page
		seq++
		next := pageEntry[K]{seq: seq, key: in.page, kind: spec.kind}

		if in.effect == None || !in.visible {
			stopTimer()
			activeExit = spec.exitDur
			if in.effect == None {
				activeExit = 0
			}
			initialEntries = []pageEntry[K]{next}
			layerEpoch.Set(layerEpoch.Peek() + 1)
			return
		}

		if spec.sequential {
			if hasPending {
				// Outgoing page is already exiting; retarget what mounts next.
				pendingEntry = next
				return
			}
			wait := activeExit
			activeExit = spec.exitDur
			if wait <= 0 || c.Instant() {
				if layerEntries != nil {
					layerEntries.Set([]pageEntry[K]{next})
				}
				return
			}
			pendingEntry = next
			hasPending = true
			if layerEntries != nil {
				layerEntries.Set(nil)
			}
			timerGen++
			gen := timerGen
			cancelTimer = c.After(wait, func() {
				if !alive || !hasPending || gen != timerGen {
					return
				}
				cancelTimer = nil
				hasPending = false
				if layerEntries != nil {
					layerEntries.Set([]pageEntry[K]{pendingEntry})
				}
			})
			return
		}

		// Slide overlaps opaque pages immediately.
		stopTimer()
		activeExit = spec.exitDur
		if layerEntries != nil {
			layerEntries.Set([]pageEntry[K]{next})
		}
	})

	return root
}
