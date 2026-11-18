package pagetransition

import (
	"github.com/egoist/mygo/ui"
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
	// coming back. The pages overlap for the length of the motion.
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
	// Effect chooses the motion. Values outside the declared effects use
	// Fade.
	Effect Effect
	// Direction chooses the side for Slide. The zero value is Forward;
	// values outside the declared directions also use Forward.
	Direction Direction
	// ReduceMotion selects the reduced-motion fade for new swaps even when
	// the desktop does not ask for less motion. An in-flight slide can finish.
	// The system preference is always respected.
	ReduceMotion bool
}

type regionState struct {
	page     any
	layerKey bool
}

// Region builds the current page inside a clipped, growing region and
// transitions it replacing the page the region showed in the frame before.
// The caller keeps the current page, its direction, its content and any
// history; page is only the stable identity that tells pages apart. Use a
// comparable value and keep it stable while the page stays. Key the region
// itself when its siblings can change; that key controls the region's
// lifetime, while page controls the page inside it.
//
// Give the region a bounded parent. The page fills the region, and scrolling,
// focus and an opaque page surface remain the page's responsibility. Fade and
// Rise finish the old page before the new one appears; Slide overlaps two
// pages, so a page that does not paint its own background lets the page behind
// show through. The region does not move keyboard focus by itself; keep focus
// on navigation outside the region, or move it into the new page with a host
// handle once the page is visible. In MyGo v0.8.3, the fade-through hold can
// discard a focus request made on a descendant before it appears.
//
// The region owns only presentation: a rebuild that keeps the same page
// identity does not start a transition.
func Region(c *ui.Context, page any, o Options, body func()) ui.Element {
	effect := o.Effect
	if effect > None {
		effect = Fade
	}
	if effect != None && (o.ReduceMotion || c.Preferences().ReduceMotion) {
		effect = Fade
	}
	root := ui.Column(c).Grow(1).MinWidth(0).MinHeight(0).Clip()
	state := ui.Local(root, "page-transition", func() regionState { return regionState{page: page} })
	if effect == None && state.page != page {
		// Exit timing belongs to the old page. Removing its motion parent also
		// drops copies from earlier swaps, even if they were still moving.
		state.layerKey = !state.layerKey
	}
	state.page = page
	motion := transition(effect, slideSign(o.Direction, c.Direction()))
	root.Children(func() {
		layer := ui.Column(c.Key(state.layerKey)).Fill().MinWidth(0).MinHeight(0)
		if motion.Exit != nil {
			// The navigation action supplies the exit direction for this swap.
			layer.ChildExit(*motion.Exit)
		}
		layer.Children(func() {
			view := ui.Column(c.Key(page)).Absolute().Top(0).Left(0).Fill().MinWidth(0).MinHeight(0)
			view.Transition(motion)
			view.Children(body)
		})
	})
	return root
}
