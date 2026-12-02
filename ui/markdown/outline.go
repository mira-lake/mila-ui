package markdown

import (
	"crypto/sha256"
	"encoding/hex"
	"github.com/mira-lake/mila-ui/ui/motion"
	"math"
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"
)

// Heading identifies a visible heading in one exact source revision. ID is a
// source revision digest plus byte offset, not a slug: duplicate and Unicode
// labels stay distinct.
// Position is in the reader's content coordinates, measured from native layout.
type Heading struct {
	ID, Label string
	Level     int
	Position  float32
}

type headingMarker struct {
	start      int
	extensions parser.Extensions
	heading    Heading
	handle     ui.Handle
}
type outlineState struct {
	source        string
	revision      string
	markers       []headingMarker
	cursor        int
	root          ui.Handle
	signature     ui.Rect
	pinned        string
	target        float32
	ready         bool
	sourceChanged bool
	tracking      bool
	reduceMotion  bool
}

func (o *outlineState) trackHeading(c *ui.Context, d *parser.Document, i int) {
	b := d.Block(i)
	if b.Kind != parser.Heading {
		return
	}
	n := o.cursor
	o.cursor++
	newSlot := n == len(o.markers)
	if newSlot {
		// Keep handles in ordinal slots up to the largest outline built by
		// this reader. Each slot binds at most once per build.
		if n == cap(o.markers) {
			o.markers = append(o.markers, headingMarker{})
		} else {
			o.markers = o.markers[:n+1]
		}
	}
	// A host renderer can replace a container and omit its nested headings
	// while leaving the source unchanged. The ordinal alone is not an identity.
	m := &o.markers[n]
	if newSlot || o.sourceChanged || m.start != b.Start || m.extensions != d.Extensions() {
		*m = headingMarker{
			start:      b.Start,
			extensions: d.Extensions(),
			heading:    Heading{ID: o.revision + ":" + strconv.Itoa(b.Start), Label: parser.PlainText(d.Inlines(i)), Level: b.Level},
			handle:     m.handle,
		}
		o.ready = false
	}
	ui.Box(c.Key("heading-position")).Size(0, 0).Bind(&o.markers[n].handle).AccessHidden(true)
}

func (s *State) finishHeadingMarkers() {
	o := &s.outline
	if o.cursor < len(o.markers) {
		for i := o.cursor; i < len(o.markers); i++ {
			m := &o.markers[i]
			*m = headingMarker{handle: m.handle}
		}
		o.markers = o.markers[:o.cursor]
		o.ready = false
	}
	if !o.ready && o.pinned != "" {
		for _, marker := range o.markers {
			if marker.heading.ID == o.pinned {
				return
			}
		}
		s.stopHeadingJump()
	}
}

func (s *State) releaseOutline() {
	s.stopHeadingJump()
	o := &s.outline
	o.cursor = 0
	s.finishHeadingMarkers()
	*o = outlineState{root: o.root, markers: o.markers}
}

func (o *outlineState) committedRoot(c *ui.Context) (ui.Rect, bool) {
	if !o.tracking || o.sourceChanged || (HeadingTrackingAvailable() && !o.ready) {
		return ui.Rect{}, false
	}
	r := o.root.Bounds(c)
	return r, r.H > 0
}

// Headings returns a detached snapshot from the last committed native layout.
// Call after a reader with TrackHeadings. Source changes invalidate the previous
// snapshot. The host owns layout invalidation and must allow a committed frame
// before consuming a new layout. The official SDK requests a later view to
// read committed marker bounds. No Element or Context is retained.
func (s *State) Headings(c *ui.Context) []Heading {
	o := &s.outline
	r, ok := o.committedRoot(c)
	if !ok {
		return nil
	}
	result := make([]Heading, len(o.markers))
	for i, m := range o.markers {
		result[i] = m.heading
		result[i].Position = m.handle.Bounds(c).Y - r.Y
	}
	return result
}

// ScrollToHeading smoothly reveals a measured heading in the bounded reader viewport.
// Reduced motion and instant frames position it before returning. Manual input
// cancels a glide. Unknown identities return false. Offset is shared with the
// consuming scroll spy, in DIPs below the viewport top. Negative offsets clamp to zero. Focus remains with the navigation control.
func (s *State) ScrollToHeading(c *ui.Context, id string, offset float32) bool {
	if s.Scroll.Bounds(c).H <= 0 || math.IsNaN(float64(offset)) {
		return false
	}
	o := &s.outline
	r, ok := o.committedRoot(c)
	if !ok {
		return false
	}
	offset = max(0, offset)
	for i := range o.markers {
		m := &o.markers[i]
		if m.heading.ID == id {
			o.pinned = m.heading.ID
			o.target = max(0, min(s.Scroll.MaxY, m.handle.Bounds(c).Y-r.Y-offset))
			if motion.Reduced(c, o.reduceMotion) || c.Instant() {
				s.setScrollPosition(0, o.target)
			} else {
				s.Scroll.ScrollTo(0, o.target, ui.Smooth)
			}
			return true
		}
	}
	return false
}

// Replacing the scroll state discards a glide while retaining the viewport binding and range.
func (s *State) setScrollPosition(x, y float32) {
	scroll := &s.Scroll
	*scroll = ui.ScrollState{Handle: scroll.Handle, X: x, Y: y, MaxX: scroll.MaxX, MaxY: scroll.MaxY}
}

func (s *State) stopHeadingJump() {
	if s.outline.pinned != "" && s.Scroll.Scrolling() {
		s.setScrollPosition(s.Scroll.X, s.Scroll.Y)
	}
	s.outline.pinned = ""
}

// NavigationHeading returns the last clicked heading after its glide settles.
// Manual article input clears it, so an unreachable short section can remain
// current at the bottom until the reader resumes scrolling.
func (s *State) NavigationHeading() string {
	if s.Scroll.Scrolling() {
		return ""
	}
	if s.Scroll.Y != s.outline.target {
		s.outline.pinned = ""
	}
	return s.outline.pinned
}
func (s *State) outlineInput(ev ui.InputEvent) {
	if ev.Kind == ui.InputScroll || ev.Kind == ui.InputPointerDown || ev.Kind == ui.InputKeyDown {
		s.stopHeadingJump()
	}
}

func outlineRevision(source string) string {
	sum := sha256.Sum256([]byte(source))
	return hex.EncodeToString(sum[:16])
}
