package markdown

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	focusRailGutter      float32 = 20
	focusRailInset       float32 = 2
	focusRailWidth       float32 = 2
	focusRailAnchorRatio float32 = 0.24
	focusRailDecayRate   float64 = 18
	focusRailSnapEpsilon float64 = 0.25
)

func focusRailBaseKey(key any) string {
	switch k := key.(type) {
	case nil:
		return "md-fr-nil"
	case string:
		return keyutil.SafeKey("md-fr-s-", k)
	case int:
		return "md-fr-i-" + strconv.Itoa(k)
	case int64:
		return "md-fr-i64-" + strconv.FormatInt(k, 10)
	case int32:
		return "md-fr-i32-" + strconv.FormatInt(int64(k), 10)
	case uint:
		return "md-fr-u-" + strconv.FormatUint(uint64(k), 10)
	case uint64:
		return "md-fr-u64-" + strconv.FormatUint(k, 16)
	case uint32:
		return "md-fr-u32-" + strconv.FormatUint(uint64(k), 16)
	default:
		// Format Go type and Go-syntax representation so distinct structs,
		// pointers, slices, maps, and custom types stay distinguishable
		// without panicking on uncomparable values.
		return keyutil.SafeKey("md-fr-v-", fmt.Sprintf("%T:%#v", key, key))
	}
}

// FocusBlock describes the active top-level block tracked by FocusRail in
// the reader's content coordinates.
type FocusBlock struct {
	Index  int
	Top    float32
	Bottom float32
}

type focusBlockMarker struct {
	id       uint64
	order    int
	start    int
	hasStart bool
	el       ui.Element
}

type focusRailState struct {
	markers       map[uint64]*focusBlockMarker
	sortedMarkers []*focusBlockMarker
	markersDirty  bool
	allHasStart   bool
	nextMarkerID  uint64
	measured      []FocusBlock
	active        FocusBlock
	hasActive     bool
	animTop       float64
	animBottom    float64
	goalTop       float64
	goalBottom    float64
	initialized   bool
	animating     bool
	stamp         time.Time
	tracking      bool

	loop      *ui.FrameLoop
	overlayEl ui.Element
	dirtyPost bool
	postGen   uint64
}

func isFiniteRect(r ui.Rect) bool {
	return uimath.IsFinite(r.X) && uimath.IsFinite(r.Y) && uimath.IsFinite(r.W) && uimath.IsFinite(r.H)
}

func (f *focusRailState) stopLoop() {
	if f.loop != nil {
		f.loop.Stop()
		f.loop = nil
	}
	f.animating = false
}

func (f *focusRailState) resetAnimation(blockSig *ui.Signal[focusBlockSnap], rangeSig *ui.Signal[focusRangeSnap]) {
	f.stopLoop()
	f.hasActive = false
	f.initialized = false
	f.stamp = time.Time{}
	f.publishSignals(blockSig, rangeSig)
}

func (f *focusRailState) disable(blockSig *ui.Signal[focusBlockSnap], rangeSig *ui.Signal[focusRangeSnap]) {
	f.tracking = false
	f.postGen++
	f.dirtyPost = false
	f.resetAnimation(blockSig, rangeSig)
	if cap(f.measured) > 64 {
		f.measured = nil
	} else {
		f.measured = f.measured[:0]
	}
}

func (f *focusRailState) retire(blockSig *ui.Signal[focusBlockSnap], rangeSig *ui.Signal[focusRangeSnap]) {
	f.tracking = false
	f.postGen++
	f.dirtyPost = false
	f.markers = nil
	f.sortedMarkers = nil
	f.markersDirty = false
	f.allHasStart = false
	f.overlayEl = ui.Element{}
	f.resetAnimation(blockSig, rangeSig)
	if cap(f.measured) > 64 {
		f.measured = nil
	} else {
		f.measured = f.measured[:0]
	}
}

func (f *focusRailState) publishSignals(blockSig *ui.Signal[focusBlockSnap], rangeSig *ui.Signal[focusRangeSnap]) {
	if blockSig != nil {
		want := focusBlockSnap{block: f.active, ok: f.tracking && f.hasActive}
		if blockSig.Peek() != want {
			blockSig.Set(want)
		}
	}
	if rangeSig != nil {
		var want focusRangeSnap
		if f.tracking && f.hasActive && f.initialized {
			top := float32(f.animTop)
			h := float32(f.animBottom - f.animTop)
			if h > 0 && uimath.IsFinite(top) && uimath.IsFinite(h) {
				want = focusRangeSnap{top: top, height: h, ok: true}
			}
		}
		if rangeSig.Peek() != want {
			rangeSig.Set(want)
		}
	}
}

func (f *focusRailState) registerMarkdownBlock(d *parser.Document, i int, onChange func()) {
	b := d.Block(i)
	if b.Parent != 0 || b.Kind == parser.ThematicBreak || b.Kind == parser.FootnoteDefinition {
		return
	}
	markerEl := ui.Box().Style(
		s.Position(s.Absolute),
		s.Top(0),
		s.Bottom(0),
		s.Width(0),
	).PassThrough(true).IgnoreInput(true).AccessHidden(true)
	f.nextMarkerID++
	id := f.nextMarkerID
	m := &focusBlockMarker{
		id:       id,
		order:    i,
		start:    b.Start,
		hasStart: true,
		el:       markerEl,
	}
	if f.markers == nil {
		f.markers = make(map[uint64]*focusBlockMarker)
	}
	f.markers[id] = m
	f.markersDirty = true
	if onChange != nil {
		onChange()
	}
	ui.OnCleanup(func() {
		if _, ok := f.markers[id]; ok {
			delete(f.markers, id)
			f.markersDirty = true
			if onChange != nil {
				onChange()
			}
		}
	})
}

func (f *focusRailState) registerElement(el ui.Element, order int, onChange func()) {
	f.nextMarkerID++
	id := f.nextMarkerID
	m := &focusBlockMarker{
		id:    id,
		order: order,
		el:    el,
	}
	if f.markers == nil {
		f.markers = make(map[uint64]*focusBlockMarker)
	}
	f.markers[id] = m
	f.markersDirty = true
	if onChange != nil {
		onChange()
	}
	ui.OnCleanup(func() {
		if _, ok := f.markers[id]; ok {
			delete(f.markers, id)
			f.markersDirty = true
			if onChange != nil {
				onChange()
			}
		}
	})
}

func (f *focusRailState) ensureSortedMarkers() []*focusBlockMarker {
	if !f.markersDirty && f.allHasStart {
		return f.sortedMarkers
	}
	if !f.markersDirty && !f.allHasStart {
		// Standalone FocusRail elements may move vertically without mounting/unmounting.
		// Verify monotonic Y order in O(N) before paying for a sort.
		inOrder := true
		prevY := float32(-math.MaxFloat32)
		for _, m := range f.sortedMarkers {
			if m == nil || !m.el.Valid() {
				inOrder = false
				break
			}
			y := m.el.Bounds().Y
			if y < prevY {
				inOrder = false
				break
			}
			prevY = y
		}
		if inOrder {
			return f.sortedMarkers
		}
	}
	if cap(f.sortedMarkers) < len(f.markers) {
		f.sortedMarkers = make([]*focusBlockMarker, 0, len(f.markers))
	} else {
		f.sortedMarkers = f.sortedMarkers[:0]
	}
	allStart := true
	for _, m := range f.markers {
		if m != nil && m.el.Valid() {
			if !m.hasStart {
				allStart = false
			}
			f.sortedMarkers = append(f.sortedMarkers, m)
		}
	}
	slices.SortFunc(f.sortedMarkers, func(a, b *focusBlockMarker) int {
		if a.hasStart && b.hasStart {
			if c := cmp.Compare(a.start, b.start); c != 0 {
				return c
			}
		} else {
			ab, bb := a.el.Bounds(), b.el.Bounds()
			if ab.Y != bb.Y {
				return cmp.Compare(ab.Y, bb.Y)
			}
		}
		if c := cmp.Compare(a.order, b.order); c != 0 {
			return c
		}
		return cmp.Compare(a.id, b.id)
	})
	f.allHasStart = allStart
	f.markersDirty = false
	return f.sortedMarkers
}

func (f *focusRailState) measure(root ui.Rect) bool {
	f.measured = f.measured[:0]
	if !f.tracking || !isFiniteRect(root) || root.H <= 0 || len(f.markers) == 0 {
		return false
	}
	sorted := f.ensureSortedMarkers()
	for _, m := range sorted {
		if !m.el.Valid() {
			continue
		}
		mb := m.el.Bounds()
		if !isFiniteRect(mb) || mb.H <= 0 {
			continue
		}
		top := mb.Y - root.Y
		bottom := top + mb.H
		if !uimath.IsFinite(top) || !uimath.IsFinite(bottom) || bottom <= top {
			continue
		}
		f.measured = append(f.measured, FocusBlock{
			Index:  len(f.measured),
			Top:    top,
			Bottom: bottom,
		})
	}
	return len(f.measured) > 0
}

func (f *focusRailState) geometryDrifted(root ui.Rect) bool {
	if !f.tracking || !isFiniteRect(root) || root.H <= 0 {
		return false
	}
	sorted := f.ensureSortedMarkers()
	idx := 0
	for _, m := range sorted {
		if !m.el.Valid() {
			continue
		}
		mb := m.el.Bounds()
		if !isFiniteRect(mb) || mb.H <= 0 {
			continue
		}
		top := mb.Y - root.Y
		bottom := top + mb.H
		if !uimath.IsFinite(top) || !uimath.IsFinite(bottom) || bottom <= top {
			continue
		}
		if idx >= len(f.measured) ||
			math.Abs(float64(f.measured[idx].Top-top)) > 0.5 ||
			math.Abs(float64(f.measured[idx].Bottom-bottom)) > 0.5 {
			return true
		}
		idx++
	}
	return idx != len(f.measured)
}

func (f *focusRailState) selectBlock(scrollY, maxY, vpH float32) int {
	blocks := f.measured
	n := len(blocks)
	if n <= 1 || !(vpH > 0) || !(maxY > 1) || !(scrollY > 1) {
		return 0
	}
	if scrollY >= maxY-1 {
		return n - 1
	}
	anchor := scrollY + vpH*focusRailAnchorRatio
	if anchor <= blocks[0].Top {
		return 0
	}
	if anchor >= blocks[n-1].Bottom {
		return n - 1
	}
	for i, b := range blocks {
		if anchor >= b.Top && anchor <= b.Bottom {
			return i
		}
		if anchor < b.Top {
			prev := i - 1
			// Keep the active block when the anchor rests in the vertical
			// margin between two neighboring blocks to prevent boundary jitter.
			if f.hasActive && (f.active.Index == prev || f.active.Index == i) {
				return f.active.Index
			}
			if anchor-blocks[prev].Bottom < b.Top-anchor {
				return prev
			}
			return i
		}
	}
	return n - 1
}

// syncGeometry measures blocks, picks the active target, and either snaps
// immediately or starts the pure-paint animation loop.
func (f *focusRailState) syncGeometry(
	c *ui.Context,
	root ui.Rect,
	scrollY, maxY, vpH float32,
	instant bool,
	shouldStop func() bool,
	blockSig *ui.Signal[focusBlockSnap],
	rangeSig *ui.Signal[focusRangeSnap],
) {
	if !f.measure(root) {
		f.resetAnimation(blockSig, rangeSig)
		return
	}
	idx := f.selectBlock(scrollY, maxY, vpH)
	target := f.measured[idx]
	f.active = target
	f.hasActive = true

	goalTop, goalBottom := float64(target.Top), float64(target.Bottom)
	f.goalTop = goalTop
	f.goalBottom = goalBottom
	now := c.Now()

	if !f.initialized || instant || (shouldStop != nil && shouldStop()) {
		f.stopLoop()
		f.animTop = goalTop
		f.animBottom = goalBottom
		f.initialized = true
		f.stamp = now
		f.publishSignals(blockSig, rangeSig)
		if f.overlayEl.Valid() {
			f.overlayEl.Repaint()
		}
		return
	}
	if f.animTop == goalTop && f.animBottom == goalBottom {
		f.stopLoop()
		f.stamp = now
		f.publishSignals(blockSig, rangeSig)
		return
	}
	// Publish updated active block immediately; keep animation frames pure-paint.
	if blockSig != nil {
		want := focusBlockSnap{block: f.active, ok: true}
		if blockSig.Peek() != want {
			blockSig.Set(want)
		}
	}
	if f.loop != nil {
		return
	}
	f.animating = true
	f.stamp = now
	var loop *ui.FrameLoop
	loop = ui.OnFrame(func(fr ui.Frame) bool {
		if f.loop != loop {
			return false
		}
		if !f.tracking || !f.hasActive || !f.initialized {
			f.loop = nil
			f.animating = false
			return false
		}
		if shouldStop != nil && shouldStop() {
			f.loop = nil
			f.animating = false
			f.animTop = f.goalTop
			f.animBottom = f.goalBottom
			f.stamp = fr.Now
			if f.overlayEl.Valid() {
				f.overlayEl.Repaint()
			}
			f.publishSignals(blockSig, rangeSig)
			return false
		}
		elapsed := fr.Now.Sub(f.stamp)
		f.stamp = fr.Now
		if elapsed < 0 || elapsed >= time.Second {
			f.animTop = f.goalTop
			f.animBottom = f.goalBottom
			f.loop = nil
			f.animating = false
			if f.overlayEl.Valid() {
				f.overlayEl.Repaint()
			}
			f.publishSignals(blockSig, rangeSig)
			return false
		}
		if elapsed > 0 {
			alpha := -math.Expm1(-focusRailDecayRate * elapsed.Seconds())
			f.animTop += (f.goalTop - f.animTop) * alpha
			f.animBottom += (f.goalBottom - f.animBottom) * alpha
		}
		if math.Abs(f.goalTop-f.animTop) < focusRailSnapEpsilon && math.Abs(f.goalBottom-f.animBottom) < focusRailSnapEpsilon {
			f.animTop = f.goalTop
			f.animBottom = f.goalBottom
			f.loop = nil
			f.animating = false
			if f.overlayEl.Valid() {
				f.overlayEl.Repaint()
			}
			f.publishSignals(blockSig, rangeSig)
			return false
		}
		if f.overlayEl.Valid() {
			f.overlayEl.Repaint()
		}
		return true
	})
	f.loop = loop
}

func (f *focusRailState) snapIfStopped(blockSig *ui.Signal[focusBlockSnap], rangeSig *ui.Signal[focusRangeSnap]) {
	if f.loop != nil {
		f.stopLoop()
		if f.initialized && f.hasActive {
			f.animTop = f.goalTop
			f.animBottom = f.goalBottom
			if f.overlayEl.Valid() {
				f.overlayEl.Repaint()
			}
		}
		f.publishSignals(blockSig, rangeSig)
	}
}

func normalizeRailScroll(scroll *ui.ScrollState, viewport ui.Element, boundedHeight float32) (scrollY, maxY, vpH float32) {
	if !(boundedHeight > 0) || scroll == nil {
		return 0, 0, 0
	}
	maxY = uimath.FiniteNonNegative(ui.Untrack(scroll.MaxY))
	scrollY = min(uimath.FiniteNonNegative(ui.Untrack(scroll.Y)), maxY)
	if viewport.Valid() {
		vpH = uimath.FiniteNonNegative(viewport.Bounds().H)
	}
	if vpH <= 0 {
		vpH = boundedHeight
	}
	return scrollY, maxY, vpH
}

func (f *focusRailState) activeBlock(blockSig *ui.Signal[focusBlockSnap]) (FocusBlock, bool) {
	if blockSig != nil {
		snap := blockSig.Get()
		return snap.block, snap.ok
	}
	if !f.tracking || !f.hasActive {
		return FocusBlock{}, false
	}
	return f.active, true
}

func (f *focusRailState) renderedRange(rangeSig *ui.Signal[focusRangeSnap]) (top, height float32, ok bool) {
	if rangeSig != nil {
		_ = rangeSig.Get()
	}
	if !f.tracking || !f.hasActive || !f.initialized {
		return 0, 0, false
	}
	top = float32(f.animTop)
	height = float32(f.animBottom - f.animTop)
	if !(height > 0 && uimath.IsFinite(top) && uimath.IsFinite(height)) {
		return 0, 0, false
	}
	return top, height, true
}

func paintFocusRail(p *ui.Painter, box ui.Rect, rtl bool, scrollY float32, animTop, animBottom float32, activeColor s.Color) {
	if !isFiniteRect(box) || !paintutil.VisibleOverlap(box, p.Visible()) {
		return
	}
	col := resolvePaintColor(p, activeColor)
	railX := box.X + focusRailInset
	if rtl {
		railX = box.X + box.W - focusRailInset - focusRailWidth
	}
	originY := box.Y - scrollY
	clipTop := box.Y
	clipBottom := box.Y + box.H

	drawTop := max(clipTop, originY+animTop)
	drawBottom := min(clipBottom, originY+animBottom)
	if drawBottom > drawTop {
		p.Fill(ui.Rect{X: railX, Y: drawTop, W: focusRailWidth, H: drawBottom - drawTop}, col, focusRailWidth*0.5)
	}
}

// FocusRailBlock returns the active top-level block tracked by FocusRail and
// whether committed block geometry is available for the current source.
// Reading FocusRailBlock inside a reactive binding subscribes to updates.
func (st *State) FocusRailBlock() (FocusBlock, bool) {
	if st == nil {
		return FocusBlock{}, false
	}
	return st.focusRail.activeBlock(st.focusBlockSignal())
}

// FocusRailRange returns the currently rendered focus rail indicator span
// (top and height) in content coordinates and whether an indicator is active.
// Reading FocusRailRange inside a reactive binding subscribes to updates.
func (st *State) FocusRailRange() (top, height float32, ok bool) {
	if st == nil {
		return 0, 0, false
	}
	return st.focusRail.renderedRange(st.focusRangeSignal())
}

// FocusRailState retains scroll state, committed block geometry, and indicator
// animation state for a standalone FocusRail container across frames. Its zero
// value is ready to use and safe to inspect outside a window. Do not copy
// FocusRailState after first use.
type FocusRailState struct {
	scroll        *ui.ScrollState
	rail          focusRailState
	blockSig      *ui.Signal[focusBlockSnap]
	rangeSig      *ui.Signal[focusRangeSnap]
	activeCleanup func()
}

// Scroll returns the standalone FocusRail's lazily allocated native scroll
// state. Returns nil on a nil receiver.
func (st *FocusRailState) Scroll() *ui.ScrollState {
	if st == nil {
		return nil
	}
	if st.scroll == nil {
		st.scroll = ui.NewScrollState()
	}
	return st.scroll
}

func (st *FocusRailState) blockSignal() *ui.Signal[focusBlockSnap] {
	if st.blockSig == nil {
		st.blockSig = ui.NewSignal(focusBlockSnap{})
	}
	return st.blockSig
}

func (st *FocusRailState) rangeSignal() *ui.Signal[focusRangeSnap] {
	if st.rangeSig == nil {
		st.rangeSig = ui.NewSignal(focusRangeSnap{})
	}
	return st.rangeSig
}

// Close releases retained focus-rail timers and markers. Nil-safe and idempotent.
func (st *FocusRailState) Close() {
	if st == nil {
		return
	}
	if fn := st.activeCleanup; fn != nil {
		st.activeCleanup = nil
		fn()
	}
	st.rail.retire(st.blockSig, st.rangeSig)
}

// ActiveBlock returns the active tracked block and whether committed geometry
// is available. Reading ActiveBlock inside a reactive binding subscribes to
// updates.
func (st *FocusRailState) ActiveBlock() (FocusBlock, bool) {
	if st == nil {
		return FocusBlock{}, false
	}
	return st.rail.activeBlock(st.blockSignal())
}

// Range returns the currently rendered indicator span (top and height) in
// content coordinates and whether an indicator is active. Reading Range inside
// a reactive binding subscribes to updates.
func (st *FocusRailState) Range() (top, height float32, ok bool) {
	if st == nil {
		return 0, 0, false
	}
	return st.rail.renderedRange(st.rangeSignal())
}

// FocusRailOptions configures a standalone FocusRail container.
// Optional *Func fields reactively override their static counterparts when
// non-nil. When StateFunc returns nil, an independent local FocusRailState is
// allocated instead of falling back to the static state parameter.
type FocusRailOptions struct {
	StateFunc        func() *FocusRailState
	Height           float32
	HeightFunc       func() float32
	Enabled          bool
	EnabledFunc      func() bool
	ReduceMotion     bool
	ReduceMotionFunc func() bool
	Disabled         bool
	DisabledFunc     func() bool
}

// FocusRailScope registers focusable blocks inside a FocusRail container.
// Siblings built without Track (such as tool-call summaries or status lines)
// remain visible in the flow but are skipped by the margin indicator.
type FocusRailScope struct {
	state    *FocusRailState
	onChange func()
	nextOrd  int
	liveKeys map[string]struct{}
}

func (sc *FocusRailScope) allocateTrackKey(key any) (string, func()) {
	base := focusRailBaseKey(key)
	if sc == nil {
		return base, nil
	}
	if sc.liveKeys == nil {
		sc.liveKeys = make(map[string]struct{})
	}
	elemKey := base
	for suffix := 1; ; suffix++ {
		if _, exists := sc.liveKeys[elemKey]; !exists {
			break
		}
		elemKey = base + "#" + strconv.Itoa(suffix)
	}
	sc.liveKeys[elemKey] = struct{}{}
	return elemKey, func() {
		delete(sc.liveKeys, elemKey)
	}
}

// Track wraps a focusable block inside FocusRail so the leading margin rail
// measures its vertical span and tracks it while scrolling. Supply a stable
// sibling key for each tracked block across replies. Distinct Go types,
// uncomparable values, and duplicate keys are disambiguated without colliding
// in accessibility keys.
func (sc *FocusRailScope) Track(key any, content func()) ui.Element {
	elemKey, releaseKey := sc.allocateTrackKey(key)
	if releaseKey != nil {
		ui.OnCleanup(releaseKey)
	}
	box := ui.Column().Key(elemKey).Style(s.Width(s.Fill), s.MinWidth(0))
	if sc != nil && sc.state != nil {
		ord := sc.nextOrd
		sc.nextOrd++
		sc.state.rail.registerElement(box, ord, sc.onChange)
	}
	if content != nil {
		box.Children(content)
	}
	return box
}

type focusRailOwnerSlot struct {
	st  *FocusRailState
	gen uint64
}

// FocusRail renders a container with an optional leading margin rail that
// smoothly glides and resizes to frame the active tracked block while skipping
// untracked rows. Passing a nil state (with nil StateFunc) uses an element-local
// fallback state.
func FocusRail(state *FocusRailState, o FocusRailOptions, content func(sc *FocusRailScope)) ui.Element {
	c := ui.Current()
	readHeight := readers.Live(o.Height, o.HeightFunc)
	readEnabled := readers.Live(o.Enabled, o.EnabledFunc)
	readOwnReduce := readers.Live(o.ReduceMotion, o.ReduceMotionFunc)
	readOwnDis := readers.Live(o.Disabled, o.DisabledFunc)

	// Keep outer frame free of internal Disabled(...) so caller-chained
	// .Disabled(true) is never overwritten.
	frame := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0))
	probe := attachHostProbe(c, frame)
	tokens := probe.palette.WithPreferences(c)
	dirReader := mount.WatchDirection(c, frame)
	reducedReader := motion.Reduced(readOwnReduce)
	effectiveDisabled := ui.NewMemo(func() bool {
		probeDis := probe.disSig.Get()
		return readOwnDis() || probeDis
	})
	inView := frame.InView(ui.InViewOptions{})

	mountBody := func(st *FocusRailState, ownerGen uint64) {
		mountFocusRailBody(c, st, ownerGen, tokens, dirReader, reducedReader, effectiveDisabled, inView,
			readHeight, o.HeightFunc != nil, o.Height,
			readEnabled, o.Disabled, o.DisabledFunc, content)
	}

	if o.StateFunc != nil {
		var (
			curSlot     focusRailOwnerSlot
			hasSlot     bool
			wasNilState bool
		)
		ownerMemo := ui.NewMemo(func() focusRailOwnerSlot {
			next := o.StateFunc()
			if next == nil {
				if !hasSlot || !wasNilState {
					curSlot = focusRailOwnerSlot{st: &FocusRailState{}, gen: curSlot.gen + 1}
					hasSlot = true
					wasNilState = true
				}
				return curSlot
			}
			wasNilState = false
			if !hasSlot || curSlot.st != next {
				curSlot = focusRailOwnerSlot{st: next, gen: curSlot.gen + 1}
				hasSlot = true
			}
			return curSlot
		})
		ownerList := ui.NewMemoFunc(func() []focusRailOwnerSlot {
			return []focusRailOwnerSlot{ownerMemo.Get()}
		}, slices.Equal)
		frame.Children(func() {
			ui.For(ownerList, func(slot focusRailOwnerSlot) uint64 { return slot.gen }, func(slot focusRailOwnerSlot) {
				mountBody(slot.st, slot.gen)
			})
		})
	} else {
		st := state
		if st == nil {
			st = &FocusRailState{}
		}
		frame.Children(func() {
			mountBody(st, 1)
		})
	}
	return frame
}

func mountFocusRailBody(
	c *ui.Context,
	st *FocusRailState,
	ownerGen uint64,
	tokens ui.Reader[*theme.Tokens],
	dirReader ui.Reader[ui.Direction],
	reducedReader ui.Reader[bool],
	effectiveDisabled *ui.Memo[bool],
	inView ui.Reader[bool],
	readHeight func() float32,
	heightDyn bool,
	staticHeight float32,
	readEnabled func() bool,
	staticDisabled bool,
	disabledFunc func() bool,
	content func(sc *FocusRailScope),
) {
	alive := true
	scroll := st.Scroll()
	blockSig := st.blockSignal()
	rangeSig := st.rangeSignal()
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()
	seenInView := false

	mount.Bind(st, (*FocusRailState).Close)
	if st.activeCleanup != nil {
		st.rail.postGen++
		st.rail.dirtyPost = false
	}

	inner := ui.Column().
		Key("fr-owner-"+strconv.FormatUint(ownerGen, 16)).
		Style(s.Width(s.Fill), s.MinWidth(0))
	if disabledFunc != nil {
		inner.Disabled(disabledFunc)
	} else if staticDisabled {
		inner.Disabled(true)
	}

	var (
		bodyEl      ui.Element
		viewportEl  ui.Element
		lastRoot    ui.Rect
		lastScrollY float32
		lastMaxY    float32
		lastVpH     float32
		hasSnap     bool
	)

	shouldStopPeek := func() bool {
		if !alive || !ui.Untrack(readEnabled) {
			return true
		}
		if ui.Untrack(reducedReader.Get) || c.Instant() || winHidden.Peek() || !winActive.Peek() || effectiveDisabled.Peek() {
			return true
		}
		if seenInView && !inView.Peek() {
			return true
		}
		return false
	}

	syncNow := func() {
		if !alive {
			return
		}
		en := ui.Untrack(readEnabled)
		hidden := winHidden.Peek()
		if !en || hidden {
			st.rail.disable(blockSig, rangeSig)
			hasSnap = false
			return
		}
		st.rail.tracking = true
		if !bodyEl.Valid() {
			return
		}
		rootRect := bodyEl.Bounds()
		h := uimath.FiniteNonNegative(ui.Untrack(readHeight))
		scrollY, maxY, vpH := normalizeRailScroll(scroll, viewportEl, h)
		lastRoot = rootRect
		lastScrollY, lastMaxY, lastVpH = scrollY, maxY, vpH
		hasSnap = true
		instant := shouldStopPeek()
		st.rail.syncGeometry(c, rootRect, scrollY, maxY, vpH, instant, shouldStopPeek, blockSig, rangeSig)
	}

	scheduleSync := func() {
		if !alive || st.rail.dirtyPost {
			return
		}
		st.rail.postGen++
		gen := st.rail.postGen
		st.rail.dirtyPost = true
		c.Post(func() {
			if !alive || gen != st.rail.postGen {
				return
			}
			st.rail.dirtyPost = false
			syncNow()
		})
	}

	// The last binding owns the rail. Superseded trees only stop their callbacks.
	detach := func() { alive = false }
	st.activeCleanup = detach
	ui.OnCleanup(detach)

	scope := &FocusRailScope{state: st, onChange: scheduleSync}

	buildBody := func() {
		bodyEl = ui.Column().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Dynamic(func() s.Attr {
				dir := dirReader.Get()
				if !readEnabled() {
					return s.Padding(0)
				}
				if dir == ui.RightToLeft {
					return s.Padding(0, focusRailGutter, 0, 0)
				}
				return s.Padding(0, 0, 0, focusRailGutter)
			}),
		)
		bodyEl.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
			if !alive || !bodyEl.Valid() || !ui.Untrack(readEnabled) || winHidden.Peek() {
				return
			}
			r := bodyEl.Bounds()
			h := uimath.FiniteNonNegative(ui.Untrack(readHeight))
			sy, my, vh := normalizeRailScroll(scroll, viewportEl, h)
			if !hasSnap || r != lastRoot || sy != lastScrollY || my != lastMaxY || math.Abs(float64(vh-lastVpH)) > 0.5 || st.rail.geometryDrifted(r) {
				scheduleSync()
			}
		})
		if content != nil {
			bodyEl.Children(func() { content(scope) })
		}
	}

	mountViewport := func(bounded bool) {
		if bounded {
			vp := ui.ScrollView().
				TrackScroll(scroll).
				Style(s.Width(s.Fill), s.MinWidth(0))
			ui.Watch(func() bool {
				return scroll.MaxY() > 0.5 || scroll.MaxX() > 0.5
			}, func(overflow, _ bool) {
				if vp.Valid() {
					vp.KeepScrollbars(overflow)
				}
			})
			if heightDyn {
				vp.Style(s.Dynamic(func() s.Attr {
					return s.Height(uimath.FiniteNonNegative(readHeight()))
				}))
			} else {
				vp.Style(s.Height(uimath.FiniteNonNegative(staticHeight)))
			}
			viewportEl = vp
			vp.Children(buildBody)
		} else {
			viewportEl = ui.Element{}
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Children(buildBody)
		}
	}

	inner.Children(func() {
		if heightDyn {
			ui.DynamicOn(func() bool {
				return uimath.FiniteNonNegative(readHeight()) > 0
			}, mountViewport)
		} else {
			mountViewport(uimath.FiniteNonNegative(staticHeight) > 0)
		}

		overlayEl := ui.Box().
			Style(paintutil.CanvasStyle).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true)
		st.rail.overlayEl = overlayEl
		overlayEl.Draw(func(p *ui.Painter, r ui.Rect) {
			if !alive || !st.rail.tracking || !st.rail.hasActive || !st.rail.initialized {
				return
			}
			tok := paintutil.WindowTokens(p, tokens.Peek(), winActive.Peek())
			col := tok.Text.Primary
			if effectiveDisabled.Peek() || p.Disabled() {
				col = tok.Disabled.Icon
			}
			rtl := dirReader.Peek() == ui.RightToLeft
			h := uimath.FiniteNonNegative(ui.Untrack(readHeight))
			sy, _, _ := normalizeRailScroll(scroll, viewportEl, h)
			paintFocusRail(p, r, rtl, sy, float32(st.rail.animTop), float32(st.rail.animBottom), col)
		})
	})

	type railWatchSnap struct {
		enabled  bool
		hidden   bool
		active   bool
		inView   bool
		disabled bool
		reduced  bool
		height   float32
		scrollY  float32
		maxY     float32
	}
	readers.WatchSnapshot(func() railWatchSnap {
		iv := inView.Get()
		if iv {
			seenInView = true
		}
		return railWatchSnap{
			enabled:  readEnabled(),
			hidden:   winHidden.Get(),
			active:   winActive.Get(),
			inView:   iv,
			disabled: effectiveDisabled.Get(),
			reduced:  reducedReader.Get(),
			height:   uimath.FiniteNonNegative(readHeight()),
			scrollY:  scroll.Y(),
			maxY:     scroll.MaxY(),
		}
	}, func(next, _ railWatchSnap) {
		if !alive {
			return
		}
		if !next.enabled || next.hidden {
			st.rail.disable(blockSig, rangeSig)
			if !next.hidden && !(seenInView && !next.inView) && st.rail.overlayEl.Valid() {
				st.rail.overlayEl.Repaint()
			}
			return
		}
		if next.reduced || !next.active || next.disabled || (seenInView && !next.inView) {
			st.rail.snapIfStopped(blockSig, rangeSig)
		}
		syncNow()
		if st.rail.overlayEl.Valid() {
			st.rail.overlayEl.Repaint()
		}
	})
}
