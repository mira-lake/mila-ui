package markdown

import (
	"crypto/sha256"
	"encoding/hex"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"
)

// Heading identifies a visible heading in one exact source revision. ID is a
// source revision digest plus display-source byte offset, not a slug: duplicate and Unicode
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

// The native heading list describes top-level source headings. The reader also needs
// nested headings, host-renderer visibility and measured content offsets.
type headingMarker struct {
	id           uint64
	doc          *parser.Document
	blockIdx     int
	el           ui.Element
	start, level int
	label        string
}

type outlineState struct {
	source         string
	revision       string
	markers        map[uint64]headingMarker
	nextMarkerID   uint64
	committed      []Heading
	viewportEl     ui.Element
	boundedH       float32
	pinned         string
	target, offset float32
	instantPending bool
	jumpPending    bool
	stopGen        uint64
	tracking       bool
	instantPeek    func() bool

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

func (t *readerGeometryTracker) registerHeading(d *parser.Document, i int) {
	b := d.Block(i)
	if b.Kind != parser.Heading {
		return
	}
	o := &t.st.outline
	if o.markers == nil {
		o.markers = make(map[uint64]headingMarker)
	}
	o.nextMarkerID++
	id := o.nextMarkerID
	o.markers[id] = headingMarker{
		id:       id,
		doc:      d,
		blockIdx: i,
		el:       ui.Box().Style(s.Width(0), s.Height(0), s.NoShrink(true)).AccessHidden(true),
		start:    b.Start,
		level:    b.Level,
	}
	t.scheduleOutlineSync()
	ui.OnCleanup(func() {
		if _, ok := o.markers[id]; ok {
			delete(o.markers, id)
			t.scheduleOutlineSync()
		}
	})
}

// Native inline links share their paragraph's focus. Leaving it on the
// source after a jump would let Tab activate another link off screen.
// Match the native top-level anchors in document order, including repeated
// titles. Custom and nested targets still use native anchor resolution.
func (m *readerBodyMount) followHeading(dest string) bool {
	st := m.d.st
	v := st.viewSignal().Peek()
	o := &st.outline
	if v == nil || !o.viewportEl.Valid() || len(o.markers) == 0 {
		return false
	}
	name := strings.ToLower(strings.TrimPrefix(dest, "#"))
	heads := v.Headings()
	index := -1
	for i, h := range heads {
		if h.Anchor == name {
			index = i
			break
		}
	}
	if index < 0 {
		return false
	}
	var targets []headingMarker
	for _, marker := range o.markers {
		if marker.el.Valid() && marker.blockIdx < marker.doc.Len() && marker.doc.Block(marker.blockIdx).Parent == 0 {
			targets = append(targets, marker)
		}
	}
	if len(targets) != len(heads) {
		return false
	}
	sort.Slice(targets, func(i, j int) bool { return targets[i].blockIdx < targets[j].blockIdx })
	el := targets[index].el
	st.stopHeadingJump()
	st.clearPendingAnchor()
	readerFocusTarget(el).Focus(ui.FocusOptions{PreventScroll: true})
	el.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.Start, NearestContainer: true})
	return true
}

func (o *outlineState) snapshotHeadings(root ui.Rect) []Heading {
	var notesDoc *parser.Document
	var numbers map[string]int
	live := make([]headingMarker, 0, len(o.markers))
	for _, m := range o.markers {
		if !m.el.Valid() {
			continue
		}
		// Stream edits can retain a row while changing its source range.
		if i := m.blockIdx; i > 0 && i < m.doc.Len() {
			if b := m.doc.Block(i); b.Kind == parser.Heading {
				m.start, m.level = b.Start, b.Level
				if notesDoc != m.doc {
					notesDoc = m.doc
					numbers, _ = computeFootnoteNumbers(m.doc)
				}
				m.label, _, _ = inlineContent(m.doc, i, nil, b.Level, numbers, false, false)
			}
		}
		live = append(live, m)
	}
	sort.Slice(live, func(i, j int) bool {
		if live[i].start != live[j].start {
			return live[i].start < live[j].start
		}
		return live[i].id < live[j].id
	})
	out := make([]Heading, 0, len(live))
	for _, m := range live {
		bounds := m.el.Bounds()
		pos := bounds.Y - root.Y
		if !isFiniteRect(bounds) || math.IsNaN(float64(pos)) || math.IsInf(float64(pos), 0) {
			continue
		}
		out = append(out, Heading{
			ID:       o.revision + ":" + strconv.Itoa(m.start),
			Label:    m.label,
			Level:    m.level,
			Position: pos,
		})
	}
	return out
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
	v := st.viewSignal().Peek()
	if !o.tracking || v == nil || !v.Element.Valid() {
		o.committed = nil
		st.publishHeadings(nil)
		return
	}
	root := v.Element.Bounds()
	if !isFiniteRect(root) || root.H <= 0 {
		return
	}
	heads := o.snapshotHeadings(root)
	o.committed = heads
	if o.pinned != "" {
		if h := o.heading(o.pinned); h != nil {
			st.positionHeading(h, o.offset, true)
		} else {
			st.stopHeadingJump()
		}
	}
	st.publishHeadings(heads)
}

func (st *State) scheduleOutlineSync(c *ui.Context) {
	o := &st.outline
	if c == nil || !o.tracking || o.dirtyPost {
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

func (st *State) clearOutlineSignals() {
	st.publishHeadings(nil)
	st.publishNavigationHeading("")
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
// Host requests position it immediately when the reader is disabled or
// paused, during instant frames, or with reduced motion. Otherwise it glides
// smoothly until it arrives or manual input cancels the glide. Unknown
// identities return false. Offset is in DIPs below the viewport top and
// clamps to zero for negative values. Focus stays on the caller's control.
func (st *State) ScrollToHeading(id string, offset float32) bool {
	if st == nil || id == "" || math.IsNaN(float64(offset)) {
		return false
	}
	return st.positionHeading(st.outline.heading(id), max(0, offset), false)
}

func (o *outlineState) heading(id string) *Heading {
	for i := range o.committed {
		if o.committed[i].ID == id {
			return &o.committed[i]
		}
	}
	return nil
}

func (st *State) positionHeading(h *Heading, offset float32, reflow bool) bool {
	o := &st.outline
	if h == nil || !o.tracking || o.boundedH <= 0 || !o.viewportEl.Valid() || o.viewportEl.Bounds().H <= 0 {
		return false
	}
	scroll := st.Scroll()
	target := max(0, min(ui.Untrack(scroll.MaxY), h.Position-offset))
	if reflow && math.Abs(float64(target-o.target)) <= 0.5 {
		return true
	}
	st.clearPendingAnchor()
	o.pinned = h.ID
	o.target = target
	o.offset = offset
	o.jumpPending = true
	o.stopGen++
	o.instantPending = o.instantPeek != nil && o.instantPeek()
	curX := ui.Untrack(scroll.X)
	if o.instantPending {
		scroll.ScrollTo(curX, target)
		st.publishNavigationHeading(h.ID)
	} else {
		scroll.ScrollTo(curX, target, ui.Smooth)
		st.publishNavigationHeading("")
	}
	return true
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
	st.publishNavigationHeading("")
}

func (st *State) stopHeadingJump() {
	if st == nil {
		return
	}
	st.stopHeadingScroll()
	st.clearHeadingPin()
}

func (st *State) holdScrollPosition() {
	st.scroll.ScrollTo(ui.Untrack(st.scroll.X), ui.Untrack(st.scroll.Y))
}

func (st *State) stopHeadingScroll() {
	o := &st.outline
	wasPending := o.jumpPending
	if (o.pinned != "" || wasPending) && st.scroll != nil && (wasPending || ui.Untrack(st.scroll.Scrolling)) {
		st.holdScrollPosition()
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
	gen := o.stopGen
	c.Post(func() {
		if o.stopGen != gen || st.scroll == nil {
			return
		}
		st.holdScrollPosition()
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
		st.publishNavigationHeading("")
		return
	}
	if ui.Untrack(st.scroll.Scrolling) {
		o.instantPending = false
		o.jumpPending = false
		st.publishNavigationHeading("")
		return
	}
	curY := ui.Untrack(st.scroll.Y)
	if math.Abs(float64(curY-o.target)) > 0.5 {
		if o.instantPending || o.jumpPending {
			return
		}
		o.pinned = ""
		st.publishNavigationHeading("")
		return
	}
	o.instantPending = false
	o.jumpPending = false
	st.publishNavigationHeading(o.pinned)
}

func (st *State) publishNavigationHeading(id string) {
	if sig := st.navHeadingSig; sig != nil && sig.Peek() != id {
		sig.Set(id)
	}
}

// NavigationHeading returns the heading reached by ScrollToHeading.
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
