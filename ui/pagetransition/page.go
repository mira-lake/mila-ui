package pagetransition

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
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
// Keep the direction in host state beside the current page. Reduced motion is
// inherited from the active theme scope, window motion policy, and system
// preferences; under reduced motion, Slide and Rise fall back to Fade while
// None remains instant.
type Options struct {
	// Effect chooses the transition motion. Values outside the declared effects
	// use Fade.
	Effect Effect
	// Direction optionally supplies a reactive navigation direction for Slide.
	// A nil reader or value outside the declared directions uses Forward.
	Direction func() Direction
}

type pageEntry struct {
	seq  int
	key  any
	kind motionKind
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
	return mountRegion(o, bindPage(page, body))
}

type pageBinding struct {
	read  func() any
	build func(any)
}

func bindPage[K comparable](page func() K, body func(K)) pageBinding {
	var binding pageBinding
	if page != nil {
		binding.read = func() any { return page() }
	}
	if body != nil {
		binding.build = func(key any) {
			k, _ := key.(K) // A nil interface key is the zero value of K.
			body(k)
		}
	}
	return binding
}

func mountRegion(o Options, binding pageBinding) ui.Element {
	page, body := binding.read, binding.build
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

	reduced := motion.Reduced(false)
	inView := root.InView(ui.InViewOptions{})
	winHidden := c.WindowHidden()

	readDirection := func() Direction {
		if o.Direction != nil {
			return o.Direction()
		}
		return Forward
	}

	var initPage any
	readers.Untrack(func() { initPage = page() })
	seq := 1
	initialEntry := &pageEntry{seq: seq, key: initPage}
	var layerEntry *ui.Signal[*pageEntry]
	layerEpoch := ui.NewSignal(0).OwnedWrite()
	mounted := make(map[ui.Element]motionKind)

	var (
		alive        = true
		currentPage  = initPage
		currentView  ui.Element
		hasPending   = false
		pendingEntry pageEntry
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
			entry := ui.NewSignal(initialEntry).OwnedWrite()
			layerEntry = entry

			layer := ui.Column().Style(
				s.Width(s.Fill),
				s.Height(s.Fill),
				s.MinWidth(0),
				s.MinHeight(0),
			)
			layer.Children(func() {
				ui.For[int, int](func() []int {
					if it := entry.Get(); it != nil {
						return []int{it.seq}
					}
					return nil
				}, func(seq int) int { return seq }, func(int) {
					it := entry.Peek()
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
						)
					}
					view := ui.Column().Style(attrs...).Ref(&currentView)
					mounted[view] = it.kind
					ui.OnCleanup(func() { delete(mounted, view) })
					if body != nil {
						view.Children(func() { body(it.key) })
					}
				})
			})
		})
	})

	type regionKey struct {
		page      any
		effect    Effect
		direction Direction
		reduced   bool
		layout    ui.Direction
		visible   bool
	}

	initialized := false
	readers.WatchAny(func() any {
		red := reduced.Get()
		return regionKey{
			page:      page(),
			effect:    normalizeEffect(o.Effect, red),
			direction: readDirection(),
			reduced:   red,
			layout:    mount.Direction(c, root),
			visible:   inView.Get() && !winHidden.Get(),
		}
	}, func(raw, _ any) {
		if !alive {
			return
		}
		if !initialized {
			initialized = true
			return
		}
		in := raw.(regionKey)

		// If the region became invisible while waiting for a sequential exit,
		// cancel the timer and mount the pending page immediately.
		if !in.visible && hasPending && in.page == currentPage {
			entry := pendingEntry
			stopTimer()
			initialEntry = &entry
			layerEpoch.Set(layerEpoch.Peek() + 1)
			return
		}

		if in.page == currentPage {
			return
		}
		currentPage = in.page
		seq++
		spec := resolveMotion(in.effect, in.direction, in.layout)
		next := pageEntry{seq: seq, key: in.page, kind: spec.kind}

		if in.effect == None || !in.visible || c.Instant() {
			stopTimer()
			initialEntry = &next
			layerEpoch.Set(layerEpoch.Peek() + 1)
			return
		}

		if !hasPending {
			spec.prepareExit(currentView, mounted, in.reduced)
		}
		if spec.sequential {
			if hasPending {
				// Outgoing page is already exiting; retarget what mounts next.
				pendingEntry = next
				return
			}
			pendingEntry = next
			hasPending = true
			if layerEntry != nil {
				layerEntry.Set(nil)
			}
			timerGen++
			gen := timerGen
			cancelTimer = c.After(spec.trans.ExitDuration, func() {
				if !alive || !hasPending || gen != timerGen {
					return
				}
				cancelTimer = nil
				hasPending = false
				if layerEntry != nil {
					entry := pendingEntry
					layerEntry.Set(&entry)
				}
			})
			return
		}

		// Slide overlaps opaque pages immediately.
		stopTimer()
		if layerEntry != nil {
			layerEntry.Set(&next)
		}
	})

	return root
}
