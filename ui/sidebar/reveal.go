package sidebar

import (
	"github.com/mira-lake/mila-ui/ui/motion"
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	revealEdgeGuard     float32 = 8
	revealComfortMargin float32 = 56
	revealMaxRetries    uint8   = 2
)

var revealScrollAnimation = ui.Animation{
	Duration: theme.DurationNormal,
	Ease:     ui.EaseOut,
}

// sidebarReveal keeps the selected navigation row inside the sidebar's own
// scroll pane without disturbing ancestor scroll containers or manual scrolls.
type sidebarReveal struct {
	pool          *handlepool.Pool
	rowHandle     ui.Handle
	ownScroll     ui.ScrollState
	hasOwnScroll  bool
	lastScroll    *ui.ScrollState
	glideOwner    *ui.ScrollState
	glideTargetY  float32
	initialized   bool
	lastSelected  string
	lastEpoch     uint64
	pendingID     string
	waitCommit    bool
	instant       bool
	armedScrollY  float32
	armedOwnGlide bool
	retries       uint8
}

// Close returns pooled handles when the sidebar unmounts.
func (r *sidebarReveal) Close() error {
	r.glideOwner = nil
	r.lastScroll = nil
	if r.pool != nil {
		if r.rowHandle != (ui.Handle{}) {
			r.pool.Put(r.rowHandle)
			r.rowHandle = ui.Handle{}
		}
		if r.hasOwnScroll && r.ownScroll.Handle != (ui.Handle{}) {
			r.pool.Put(r.ownScroll.Handle)
			r.ownScroll.Handle = ui.Handle{}
		}
	}
	r.hasOwnScroll = false
	return nil
}

func (r *sidebarReveal) scroller(host *ui.ScrollState) *ui.ScrollState {
	if host != nil {
		return host
	}
	if !r.hasOwnScroll {
		r.ownScroll.Handle = r.pool.Take()
		r.hasOwnScroll = true
	}
	return &r.ownScroll
}

func (r *sidebarReveal) targetHandle() *ui.Handle {
	if r.rowHandle == (ui.Handle{}) {
		r.rowHandle = r.pool.Take()
	}
	return &r.rowHandle
}

func (r *sidebarReveal) ownsGlide(scroll *ui.ScrollState) bool {
	return scroll != nil && r.glideOwner == scroll && scroll.Scrolling()
}

func (r *sidebarReveal) haltOwnGlide(scroll *ui.ScrollState, atY float32) {
	if r.ownsGlide(scroll) {
		scroll.ScrollTo(scroll.X, atY, ui.Animation{Duration: 1})
		r.glideTargetY = atY
	}
	if r.glideOwner == scroll {
		r.glideOwner = nil
	}
}

func (r *sidebarReveal) prepare(c *ui.Context, selectedID string, epoch uint64, scroll *ui.ScrollState, committedScrollY float32) {
	if scroll == nil || (r.glideOwner == scroll && !scroll.Scrolling()) {
		r.glideOwner = nil
	}
	// If system ReduceMotion turned on while our own smooth glide is running,
	// retarget to the same destination so MyGo snaps immediately.
	if r.ownsGlide(scroll) && motion.Reduced(c, false) {
		scroll.ScrollTo(scroll.X, r.glideTargetY, revealScrollAnimation)
		r.glideOwner = nil
	}

	if !r.initialized {
		r.initialized = true
		r.lastScroll = scroll
		r.lastSelected = selectedID
		r.lastEpoch = epoch
		if scroll != nil && scroll.Scrolling() {
			// Cancel any inherited glide left on a shared ScrollState from a
			// prior mount (such as closing a drawer mid-glide) without overriding
			// the host's current scroll.Y.
			scroll.ScrollTo(scroll.X, committedScrollY, ui.Animation{Duration: 1})
			r.glideOwner = scroll
			r.glideTargetY = committedScrollY
		}
		if selectedID != "" {
			r.arm(selectedID, true, scroll, committedScrollY)
		}
		return
	}

	// Switching to a different ScrollState drops ownership of the prior scroll's
	// glide (never interfering with the new scroll's own state) and re-reveals.
	if scroll != r.lastScroll {
		r.lastScroll = scroll
		r.glideOwner = nil
		r.lastSelected = selectedID
		r.lastEpoch = epoch
		if selectedID != "" {
			r.arm(selectedID, true, scroll, committedScrollY)
		} else {
			r.clearPending()
		}
		return
	}

	if selectedID == r.lastSelected && epoch == r.lastEpoch {
		return
	}
	r.lastSelected = selectedID
	r.lastEpoch = epoch
	if selectedID == "" {
		r.haltOwnGlide(scroll, committedScrollY)
		r.clearPending()
		return
	}
	r.arm(selectedID, false, scroll, committedScrollY)
}

func (r *sidebarReveal) arm(selectedID string, instant bool, scroll *ui.ScrollState, committedScrollY float32) {
	r.pendingID = selectedID
	r.waitCommit = true
	r.instant = instant
	r.armedScrollY = committedScrollY
	r.armedOwnGlide = r.ownsGlide(scroll)
	r.retries = 0
}

func (r *sidebarReveal) finish(c *ui.Context, selectedID string, rendered bool, scroll *ui.ScrollState, committedScrollY float32) {
	if r.pendingID == "" || r.pendingID != selectedID || scroll == nil {
		return
	}
	if !rendered {
		// Stop any earlier reveal glide heading for a previous destination and wait
		// quietly while the selected destination is inside a folded branch.
		r.haltOwnGlide(scroll, committedScrollY)
		r.waitCommit = true
		r.retries = 0
		return
	}
	if r.waitCommit {
		// Let the current build commit the new tree height and row bounds first.
		r.waitCommit = false
		c.Invalidate()
		return
	}
	if r.instant && r.ownsGlide(scroll) {
		// Wait one commit for any inherited glide cancellation on remount to settle
		// before measuring committed bounds.
		if r.retries < revealMaxRetries {
			r.retries++
			c.Invalidate()
			return
		}
	}
	// If the user scrolled manually during the commit-wait frame (not merely a
	// downward clamp from the tree shrinking), honor that manual scroll.
	if !r.instant && !r.armedOwnGlide && math.Abs(float64(committedScrollY-r.armedScrollY)) > 0.5 {
		clampedByShrink := committedScrollY < r.armedScrollY && committedScrollY >= scroll.MaxY-0.5
		if !clampedByShrink {
			r.clearPending()
			return
		}
	}
	viewport := scroll.Bounds(c)
	row := r.rowHandle.Bounds(c)
	if viewport.H <= 0 || row.H <= 0 {
		if r.retries < revealMaxRetries {
			r.retries++
			c.Invalidate()
			return
		}
		r.haltOwnGlide(scroll, committedScrollY)
		r.clearPending()
		return
	}
	if nextY, move := revealTargetY(viewport, row, committedScrollY, scroll.MaxY); move {
		switch {
		case (motion.Reduced(c, r.instant)) && !scroll.Scrolling():
			scroll.Y = nextY
			if r.glideOwner == scroll {
				r.glideOwner = nil
			}
		case motion.Reduced(c, false):
			scroll.ScrollTo(scroll.X, nextY, revealScrollAnimation)
			if r.glideOwner == scroll {
				r.glideOwner = nil
			}
		case r.instant:
			// Replace any inherited glide with a minimal finite curve that settles immediately.
			scroll.ScrollTo(scroll.X, nextY, ui.Animation{Duration: 1})
			r.glideOwner = scroll
			r.glideTargetY = nextY
		default:
			scroll.ScrollTo(scroll.X, nextY, revealScrollAnimation)
			r.glideOwner = scroll
			r.glideTargetY = nextY
		}
	} else {
		// Destination is already comfortably visible; halt any earlier reveal glide
		// so it cannot keep dragging this row out of view.
		r.haltOwnGlide(scroll, committedScrollY)
	}
	r.clearPending()
}

func (r *sidebarReveal) clearPending() {
	r.pendingID = ""
	r.waitCommit = false
	r.instant = false
	r.armedOwnGlide = false
	r.retries = 0
}

// revealTargetY computes a vertical scroll offset that brings row comfortably
// into viewport while leaving already-visible rows untouched.
func revealTargetY(viewport, row ui.Rect, scrollY, maxY float32) (float32, bool) {
	if viewport.H <= 0 || row.H <= 0 || maxY <= 0 {
		return scrollY, false
	}
	var delta float32
	if row.H >= viewport.H {
		delta = row.Y - viewport.Y
	} else {
		edgeGuard := min(revealEdgeGuard, max(0, (viewport.H-row.H)/4))
		topSafe := viewport.Y + edgeGuard
		bottomSafe := viewport.Y + viewport.H - edgeGuard
		atTop := scrollY <= 0.5 && row.Y >= viewport.Y-0.5
		atBottom := scrollY >= maxY-0.5 && row.Y+row.H <= viewport.Y+viewport.H+0.5
		if (row.Y >= topSafe || atTop) && (row.Y+row.H <= bottomSafe || atBottom) {
			return scrollY, false
		}
		if row.Y+row.H <= viewport.Y || row.Y >= viewport.Y+viewport.H {
			// Far off-screen jump: center the row to preserve surrounding context.
			delta = (row.Y + row.H/2) - (viewport.Y + viewport.H/2)
		} else {
			// Partially clipped or near an edge: pull in with breathing room.
			comfort := min(revealComfortMargin, max(0, (viewport.H-row.H)/3))
			if row.Y < topSafe {
				delta = row.Y - (viewport.Y + comfort)
			} else {
				delta = (row.Y + row.H) - (viewport.Y + viewport.H - comfort)
			}
		}
	}
	next := max(0, min(maxY, scrollY+delta))
	if math.Abs(float64(next-scrollY)) < 0.5 {
		return scrollY, false
	}
	return next, true
}
