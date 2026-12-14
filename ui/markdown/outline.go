package markdown

import (
	"crypto/sha256"
	"encoding/hex"
	"math"
	"slices"
	"sort"
	"strconv"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"
)

// Heading identifies a visible heading in one exact source revision. ID is a
// source revision digest plus byte offset, not a slug: duplicate and Unicode
// labels stay distinct.
// Position is in the reader's content coordinates, measured from native layout.
type Heading struct {
	// ID uniquely identifies this heading within one exact source revision.
	ID string
	// Label is the plain visible text of the heading.
	Label string
	// Level is the heading depth (1 through 6).
	Level int
	// Position is the heading's vertical offset in reader content coordinates.
	Position float32
}

type headingMarker struct {
	id         uint64
	doc        *parser.Document
	start      int
	blockIdx   int
	extensions parser.Extensions
	label      string
	level      int
	el         ui.Element
}

type outlineState struct {
	ctx            weak.Pointer[ui.Context]
	source         string
	revision       string
	markers        map[uint64]*headingMarker
	nextMarkerID   uint64
	committed      []Heading
	viewEl         ui.Element
	viewportEl     ui.Element
	boundedH       float32
	pinned         string
	target         float32
	instantPending bool
	jumpPending    bool
	stopGen        uint64
	tracking       bool
	reduceMotion   bool
	reducedPeek    func() bool

	dirtyPost bool
	postGen   uint64
}

func outlineRevision(source string) string {
	sum := sha256.Sum256([]byte(source))
	return hex.EncodeToString(sum[:16])
}

// resetOutlineMount separates the two sets of markers while a previous
// reader exits. Keep IDs monotonic so its cleanup cannot remove new entries.
func (st *State) resetOutlineMount() {
	st.stopHeadingScroll()
	o := &st.outline
	*o = outlineState{nextMarkerID: o.nextMarkerID, postGen: o.postGen + 1, stopGen: o.stopGen + 1}
}

func (st *State) resetOutlineSource(source string) {
	o := &st.outline
	if o.source == source {
		return
	}
	if o.pinned != "" || o.jumpPending {
		st.stopHeadingJump()
	}
	o.source = source
	o.revision = outlineRevision(source)
	o.committed = nil
	o.target = 0
}

func (o *outlineState) registerHeading(d *parser.Document, i int, onChange func()) {
	b := d.Block(i)
	if b.Kind != parser.Heading {
		return
	}
	markerEl := ui.Box().Style(s.Width(0), s.Height(0), s.NoShrink(true)).AccessHidden(true)
	o.nextMarkerID++
	id := o.nextMarkerID
	m := &headingMarker{
		id:         id,
		doc:        d,
		start:      b.Start,
		blockIdx:   i,
		extensions: d.Extensions(),
		label:      parser.PlainText(d.Inlines(i)),
		level:      b.Level,
		el:         markerEl,
	}
	if o.markers == nil {
		o.markers = make(map[uint64]*headingMarker)
	}
	o.markers[id] = m
	if onChange != nil {
		onChange()
	}
	ui.OnCleanup(func() {
		if _, ok := o.markers[id]; ok {
			delete(o.markers, id)
			if onChange != nil {
				onChange()
			}
		}
	})
}

func (o *outlineState) snapshotHeadings(root ui.Rect) ([]Heading, bool) {
	if !o.tracking || !isFiniteRect(root) || root.H <= 0 {
		return nil, false
	}
	if len(o.markers) == 0 {
		return nil, true
	}
	type liveMarker struct {
		m     *headingMarker
		start int
		level int
		label string
	}
	sorted := make([]liveMarker, 0, len(o.markers))
	for _, m := range o.markers {
		if m == nil || !m.el.Valid() {
			continue
		}
		start, level, label := m.start, m.level, m.label
		if m.doc != nil && m.blockIdx > 0 && m.blockIdx < m.doc.Len() {
			b := m.doc.Block(m.blockIdx)
			if b.Kind == parser.Heading {
				start = b.Start
				level = b.Level
				label = parser.PlainText(m.doc.Inlines(m.blockIdx))
			}
		}
		sorted = append(sorted, liveMarker{m: m, start: start, level: level, label: label})
	}
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].start != sorted[j].start {
			return sorted[i].start < sorted[j].start
		}
		return sorted[i].m.id < sorted[j].m.id
	})
	out := make([]Heading, 0, len(sorted))
	for _, lm := range sorted {
		mb := lm.m.el.Bounds()
		if !isFiniteRect(mb) {
			continue
		}
		pos := mb.Y - root.Y
		if math.IsNaN(float64(pos)) || math.IsInf(float64(pos), 0) {
			continue
		}
		out = append(out, Heading{
			ID:       o.revision + ":" + strconv.Itoa(lm.start),
			Label:    lm.label,
			Level:    lm.level,
			Position: pos,
		})
	}
	return out, true
}

func (st *State) publishHeadings(heads []Heading) {
	if len(heads) == 0 {
		if st.headingsSig != nil {
			st.headingsSig.Set(nil)
		}
		return
	}
	sig := st.headingsSignal()
	if prev := sig.Peek(); prev == nil || !slices.Equal(*prev, heads) {
		sig.Set(&heads)
	}
}

func (st *State) syncOutlineCommitted() {
	o := &st.outline
	if !o.tracking || !o.viewEl.Valid() {
		if len(o.committed) > 0 {
			o.committed = nil
		}
		st.publishHeadings(nil)
		return
	}
	root := o.viewEl.Bounds()
	heads, ok := o.snapshotHeadings(root)
	if !ok {
		return
	}
	if !slices.Equal(o.committed, heads) {
		o.committed = heads
		if o.pinned != "" {
			found := false
			for i := range heads {
				if heads[i].ID == o.pinned {
					found = true
					break
				}
			}
			if !found {
				st.stopHeadingJump()
			}
		}
		st.publishHeadings(heads)
	}
}

func (st *State) scheduleOutlineSync(c *ui.Context) {
	o := &st.outline
	if c == nil {
		return
	}
	if o.dirtyPost {
		return
	}
	o.postGen++
	gen := o.postGen
	o.dirtyPost = true
	c.Post(func() {
		if gen != o.postGen {
			return
		}
		o.dirtyPost = false
		st.syncOutlineCommitted()
	})
}

func (st *State) pauseOutline() {
	st.stopHeadingJump()
	o := &st.outline
	o.postGen++
	o.dirtyPost = false
	o.tracking = false
	o.committed = nil
	st.clearOutlineSignals()
}

func (st *State) clearOutlineSignals() {
	st.publishHeadings(nil)
	if st.navHeadingSig != nil && st.navHeadingSig.Peek() != "" {
		st.navHeadingSig.Set("")
	}
}

func (st *State) releaseOutline() {
	st.resetOutlineMount()
	st.clearOutlineSignals()
}

// Headings returns a detached snapshot from the last committed native layout.
// Reading Headings inside a reactive binding subscribes to layout and source
// updates. Safe to call outside a window; returns nil on a nil receiver or
// when TrackHeadings is inactive.
func (st *State) Headings() []Heading {
	if st == nil {
		return nil
	}
	cur := st.headingsSignal().Get()
	if cur == nil {
		return nil
	}
	return slices.Clone(*cur)
}

// ScrollToHeading reveals a measured heading in the bounded reader viewport.
// Reduced motion and instant frames position it immediately; otherwise it
// glides smoothly. Manual input cancels a glide. Unknown identities return
// false. Offset is shared with the consuming scroll spy, in DIPs below the
// viewport top; negative offsets clamp to zero. Focus stays on the caller's
// navigation control.
func (st *State) ScrollToHeading(id string, offset float32) bool {
	if st == nil || id == "" || math.IsNaN(float64(offset)) {
		return false
	}
	o := &st.outline
	if !o.tracking || o.boundedH <= 0 || !o.viewportEl.Valid() {
		return false
	}
	vpH := o.viewportEl.Bounds().H
	if vpH <= 0 {
		return false
	}
	if offset < 0 {
		offset = 0
	}
	heads := o.committed
	for i := range heads {
		if heads[i].ID != id {
			continue
		}
		st.clearPendingAnchor()
		scroll := st.Scroll()
		maxY := ui.Untrack(scroll.MaxY)
		curX := ui.Untrack(scroll.X)
		target := max(0, min(maxY, heads[i].Position-offset))
		o.pinned = id
		o.target = target
		o.jumpPending = true
		o.stopGen++
		c := o.ctx.Value()
		instant := o.reduceMotion || (c != nil && c.Instant()) || (o.reducedPeek != nil && o.reducedPeek())
		o.instantPending = instant
		if instant {
			scroll.ScrollTo(curX, target)
			if st.navHeadingSig != nil {
				if st.navHeadingSig.Peek() != id {
					st.navHeadingSig.Set(id)
				}
			}
		} else {
			scroll.ScrollTo(curX, target, ui.Smooth)
			if st.navHeadingSig != nil && st.navHeadingSig.Peek() != "" {
				st.navHeadingSig.Set("")
			}
		}
		return true
	}
	return false
}

func (st *State) clearHeadingPin() {
	if st == nil {
		return
	}
	o := &st.outline
	if o.pinned != "" || o.jumpPending {
		o.stopGen++
	}
	o.pinned = ""
	o.instantPending = false
	o.jumpPending = false
	if st.navHeadingSig != nil && st.navHeadingSig.Peek() != "" {
		st.navHeadingSig.Set("")
	}
}

func (st *State) stopHeadingJump() {
	if st == nil {
		return
	}
	st.stopHeadingScroll()
	st.clearHeadingPin()
}

func (st *State) stopHeadingScroll() {
	o := &st.outline
	wasPending := o.jumpPending
	if (o.pinned != "" || wasPending) && st.scroll != nil && (wasPending || ui.Untrack(st.scroll.Scrolling)) {
		st.scroll.ScrollTo(ui.Untrack(st.scroll.X), ui.Untrack(st.scroll.Y))
	}
}

func (st *State) stopHeadingJumpDeferred(c *ui.Context) {
	if st == nil {
		return
	}
	o := &st.outline
	if o.pinned == "" && !o.jumpPending {
		return
	}
	wasPending := o.jumpPending
	st.clearHeadingPin()
	if st.scroll == nil || (!wasPending && !ui.Untrack(st.scroll.Scrolling)) {
		return
	}
	if c == nil {
		st.scroll.ScrollTo(ui.Untrack(st.scroll.X), ui.Untrack(st.scroll.Y))
		return
	}
	gen := o.stopGen
	c.Post(func() {
		if o.stopGen != gen || st.scroll == nil {
			return
		}
		st.scroll.ScrollTo(ui.Untrack(st.scroll.X), ui.Untrack(st.scroll.Y))
	})
}

func (st *State) handleViewportScroll(ev ui.ScrollEvent) bool {
	if st == nil {
		return false
	}
	st.clearPendingAnchor()
	o := &st.outline
	if o.jumpPending && st.scroll != nil {
		curX := ui.Untrack(st.scroll.X)
		curY := ui.Untrack(st.scroll.Y)
		maxX := ui.Untrack(st.scroll.MaxX)
		maxY := ui.Untrack(st.scroll.MaxY)
		wantX := max(0, min(maxX, curX+ev.DX))
		wantY := max(0, min(maxY, curY+ev.DY))
		st.clearHeadingPin()
		st.scroll.ScrollTo(wantX, wantY)
		return true
	}
	st.clearHeadingPin()
	return false
}

func (st *State) syncNavigationHeading() {
	if st == nil {
		return
	}
	o := &st.outline
	if o.pinned == "" || st.scroll == nil {
		o.instantPending = false
		if st.navHeadingSig != nil && st.navHeadingSig.Peek() != "" {
			st.navHeadingSig.Set("")
		}
		return
	}
	if ui.Untrack(st.scroll.Scrolling) {
		o.instantPending = false
		o.jumpPending = false
		if st.navHeadingSig != nil && st.navHeadingSig.Peek() != "" {
			st.navHeadingSig.Set("")
		}
		return
	}
	curY := ui.Untrack(st.scroll.Y)
	if math.Abs(float64(curY-o.target)) > 0.5 {
		if o.instantPending || o.jumpPending {
			return
		}
		o.pinned = ""
		if st.navHeadingSig != nil && st.navHeadingSig.Peek() != "" {
			st.navHeadingSig.Set("")
		}
		return
	}
	o.instantPending = false
	o.jumpPending = false
	sig := st.navHeadingSignal()
	if sig.Peek() != o.pinned {
		sig.Set(o.pinned)
	}
}

// NavigationHeading returns the last clicked heading after its glide settles.
// Manual article input clears it, so an unreachable short section can remain
// current at the bottom until the reader resumes scrolling.
// Reading NavigationHeading inside a reactive binding subscribes to changes.
func (st *State) NavigationHeading() string {
	if st == nil {
		return ""
	}
	sig := st.navHeadingSignal()
	_ = sig.Get()
	if st.scroll == nil {
		return ""
	}
	if st.scroll.Scrolling() {
		return ""
	}
	curY := st.scroll.Y()
	o := &st.outline
	if o.pinned == "" {
		return ""
	}
	if math.Abs(float64(curY-o.target)) > 0.5 {
		if o.instantPending {
			return o.pinned
		}
		if o.jumpPending {
			return ""
		}
		o.pinned = ""
		return ""
	}
	o.instantPending = false
	o.jumpPending = false
	return o.pinned
}

func (st *State) outlineInput(ev ui.InputEvent) {
	if ev.Kind == ui.InputPointerDown || ev.Kind == ui.InputKeyDown {
		st.clearPendingAnchor()
		st.stopHeadingJump()
	}
}
