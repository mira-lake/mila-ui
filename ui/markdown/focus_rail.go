package markdown

import (
	"fmt"
	"math"
	"sort"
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
	// Index is the zero-based visible block ordinal.
	Index int
	// Top is the block's top offset in content DIPs.
	Top float32
	// Bottom is the block's bottom offset in content DIPs.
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

// bindLoop creates one mount-scoped animation loop (initially stopped) so
// syncGeometry only starts or stops the existing loop without allocating
// ui.OnFrame loops from watch callbacks.
func (f *focusRailState) bindLoop(
	shouldStop func() bool,
	blockSig *ui.Signal[*focusBlockSnap],
	rangeSig *ui.Signal[*focusRangeSnap],
) {
	if f.loop != nil {
		f.loop.Stop()
	}
	var loop *ui.FrameLoop
	loop = ui.OnFrame(func(fr ui.Frame) bool {
		if f.loop != loop || !f.animating {
			return false
		}
		if !f.tracking || !f.hasActive || !f.initialized {
			f.animating = false
			return false
		}
		if shouldStop != nil && shouldStop() {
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
	loop.Stop()
	f.loop = loop
	ui.OnCleanup(func() {
		loop.Stop()
		if f.loop == loop {
			f.loop = nil
			f.animating = false
		}
	})
}

func (f *focusRailState) stopLoop() {
	if f.loop != nil {
		f.loop.Stop()
	}
	f.animating = false
}

func (f *focusRailState) resetAnimation(blockSig *ui.Signal[*focusBlockSnap], rangeSig *ui.Signal[*focusRangeSnap]) {
	f.stopLoop()
	f.hasActive = false
	f.initialized = false
	f.stamp = time.Time{}
	f.publishSignals(blockSig, rangeSig)
}

func (f *focusRailState) disable(blockSig *ui.Signal[*focusBlockSnap], rangeSig *ui.Signal[*focusRangeSnap]) {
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

func (f *focusRailState) retire(blockSig *ui.Signal[*focusBlockSnap], rangeSig *ui.Signal[*focusRangeSnap]) {
	f.tracking = false
	f.postGen++
	f.dirtyPost = false
	f.markers = nil
	f.sortedMarkers = nil
	f.markersDirty = false
	f.allHasStart = false
	f.overlayEl = ui.Element{}
	if f.loop != nil {
		f.loop.Stop()
		f.loop = nil
	}
	f.resetAnimation(blockSig, rangeSig)
	if cap(f.measured) > 64 {
		f.measured = nil
	} else {
		f.measured = f.measured[:0]
	}
}

func (f *focusRailState) publishBlock(sig *ui.Signal[*focusBlockSnap], ok bool) {
	if sig != nil {
		if prev := sig.Peek(); prev.ok != ok || prev.block != f.active {
			sig.Set(&focusBlockSnap{block: f.active, ok: ok})
		}
	}
}

func (f *focusRailState) publishSignals(blockSig *ui.Signal[*focusBlockSnap], rangeSig *ui.Signal[*focusRangeSnap]) {
	f.publishBlock(blockSig, f.tracking && f.hasActive)
	if rangeSig != nil {
		var want focusRangeSnap
		if f.tracking && f.hasActive && f.initialized {
			top := float32(f.animTop)
			h := float32(f.animBottom - f.animTop)
			if h > 0 && uimath.IsFinite(top) && uimath.IsFinite(h) {
				want = focusRangeSnap{top: top, height: h, ok: true}
			}
		}
		if *rangeSig.Peek() != want {
			next := want
			rangeSig.Set(&next)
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
	sort.Slice(f.sortedMarkers, func(i, j int) bool {
		a, b := f.sortedMarkers[i], f.sortedMarkers[j]
		if a.hasStart && b.hasStart {
			if a.start != b.start {
				return a.start < b.start
			}
		} else {
			ab, bb := a.el.Bounds(), b.el.Bounds()
			if ab.Y != bb.Y {
				return ab.Y < bb.Y
			}
		}
		if a.order != b.order {
			return a.order < b.order
		}
		return a.id < b.id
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
// immediately or starts the mount-scoped pure-paint animation loop.
func (f *focusRailState) syncGeometry(
	c *ui.Context,
	root ui.Rect,
	scrollY, maxY, vpH float32,
	instant bool,
	shouldStop func() bool,
	blockSig *ui.Signal[*focusBlockSnap],
	rangeSig *ui.Signal[*focusRangeSnap],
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

	if !f.initialized || instant || (shouldStop != nil && shouldStop()) || f.loop == nil {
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
	f.publishBlock(blockSig, true)
	if f.animating {
		return
	}
	f.animating = true
	f.stamp = now
	f.loop.Start()
}

func (f *focusRailState) snapIfStopped(blockSig *ui.Signal[*focusBlockSnap], rangeSig *ui.Signal[*focusRangeSnap]) {
	if f.animating {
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

func (f *focusRailState) activeBlock(blockSig *ui.Signal[*focusBlockSnap]) (FocusBlock, bool) {
	if blockSig != nil {
		snap := blockSig.Get()
		return snap.block, snap.ok
	}
	if !f.tracking || !f.hasActive {
		return FocusBlock{}, false
	}
	return f.active, true
}

func (f *focusRailState) renderedRange(rangeSig *ui.Signal[*focusRangeSnap]) (top, height float32, ok bool) {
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
	col := paintutil.PainterColor(p, nil, activeColor)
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

// FocusRailState retains scroll state, committed block geometry, enabled state,
// and indicator animation state for a standalone FocusRail container across
// frames. Its zero value is enabled and ready to use, and safe to inspect
// outside a window. Do not copy FocusRailState after first use.
type FocusRailState struct {
	scroll        *ui.ScrollState
	rail          focusRailState
	disabled      bool
	disabledSig   *ui.Signal[bool]
	blockSig      *ui.Signal[*focusBlockSnap]
	rangeSig      *ui.Signal[*focusRangeSnap]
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

func (st *FocusRailState) disabledSignal() *ui.Signal[bool] {
	if st.disabledSig == nil {
		st.disabledSig = ui.NewSignal(st.disabled)
	}
	return st.disabledSig
}

// Enabled reports whether the standalone FocusRail indicator is active.
// Zero-value FocusRailState starts enabled; nil receivers return false.
// Reading Enabled inside a reactive binding subscribes to changes.
func (st *FocusRailState) Enabled() bool {
	if st == nil {
		return false
	}
	return !st.disabledSignal().Get()
}

// SetEnabled enables or disables the standalone FocusRail indicator without
// remounting its content or losing scroll position.
func (st *FocusRailState) SetEnabled(enabled bool) {
	if st == nil {
		return
	}
	st.disabled = !enabled
	sig := st.disabledSignal()
	if sig.Peek() != st.disabled {
		sig.Set(st.disabled)
	}
}

func (st *FocusRailState) blockSignal() *ui.Signal[*focusBlockSnap] {
	if st.blockSig == nil {
		st.blockSig = ui.NewSignal(&focusBlockSnap{})
	}
	return st.blockSig
}

func (st *FocusRailState) rangeSignal() *ui.Signal[*focusRangeSnap] {
	if st.rangeSig == nil {
		st.rangeSig = ui.NewSignal(&focusRangeSnap{})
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
// Toggle tracking live via FocusRailState.SetEnabled, disable the widget with
// native .Disabled(...) on the returned ui.Element, and configure reduced
// motion via ui/motion.
type FocusRailOptions struct {
	// Height sets a fixed bounded scroll viewport height in DIPs. Zero flows with content.
	Height float32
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

// FocusRail renders a container with an optional leading margin rail that
// smoothly glides and resizes to frame the active tracked block while skipping
// untracked rows. Passing a nil state uses an element-local fallback state.
func FocusRail(state *FocusRailState, o FocusRailOptions, content func(sc *FocusRailScope)) ui.Element {
	c := ui.Current()
	st := state
	if st == nil {
		st = &FocusRailState{}
	}
	height := uimath.FiniteNonNegative(o.Height)

	frame := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0))
	tokens := paintutil.ObserveTheme(frame)
	dis := watchDisabled(frame)
	dirReader := mount.WatchDirection(c, frame)
	reducedReader := motion.Reduced(false)
	inView := frame.InView(ui.InViewOptions{})

	alive := true
	scroll := st.Scroll()
	blockSig := st.blockSignal()
	rangeSig := st.rangeSignal()
	disabledSig := st.disabledSignal()
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()
	seenInView := false

	mount.Bind(st, func(s *FocusRailState) { s.Close() })
	if st.activeCleanup != nil {
		st.rail.postGen++
		st.rail.dirtyPost = false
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
		if !alive || disabledSig.Peek() {
			return true
		}
		if reducedReader.Peek() || c.Instant() || winHidden.Peek() || !winActive.Peek() || dis.peek() {
			return true
		}
		if seenInView && !inView.Peek() {
			return true
		}
		return false
	}

	st.rail.bindLoop(shouldStopPeek, blockSig, rangeSig)

	syncNow := func() {
		if !alive {
			return
		}
		en := !disabledSig.Peek()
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
		scrollY, maxY, vpH := normalizeRailScroll(scroll, viewportEl, height)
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

	detach := func() {
		alive = false
		bodyEl = ui.Element{}
		viewportEl = ui.Element{}
	}
	st.activeCleanup = detach
	ui.OnCleanup(detach)

	scope := &FocusRailScope{state: st, onChange: scheduleSync}

	buildBody := func() {
		bodyEl = ui.Column().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Dynamic(func() s.Attr {
				dir := dirReader.Get()
				if disabledSig.Get() {
					return s.Padding(0)
				}
				if dir == ui.RightToLeft {
					return s.Padding(0, focusRailGutter, 0, 0)
				}
				return s.Padding(0, 0, 0, focusRailGutter)
			}),
		)
		bodyEl.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
			if !alive || !bodyEl.Valid() || disabledSig.Peek() || winHidden.Peek() {
				return
			}
			r := bodyEl.Bounds()
			sy, my, vh := normalizeRailScroll(scroll, viewportEl, height)
			if !hasSnap || r != lastRoot || sy != lastScrollY || my != lastMaxY || math.Abs(float64(vh-lastVpH)) > 0.5 || st.rail.geometryDrifted(r) {
				scheduleSync()
			}
		})
		if content != nil {
			bodyEl.Children(func() { content(scope) })
		}
	}

	frame.Children(func() {
		if height > 0 {
			vp := ui.ScrollView().
				TrackScroll(scroll).
				Style(s.Width(s.Fill), s.MinWidth(0), s.Height(height))
			ui.Watch(scrollOverflow(scroll), func(overflow, _ bool) {
				if vp.Valid() {
					vp.KeepScrollbars(overflow)
				}
			})
			viewportEl = vp
			vp.Children(buildBody)
		} else {
			viewportEl = ui.Element{}
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Children(buildBody)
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
			if dis.peek() || p.Disabled() {
				col = tok.Disabled.Icon
			}
			rtl := dirReader.Peek() == ui.RightToLeft
			sy, _, _ := normalizeRailScroll(scroll, viewportEl, height)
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
		scrollY  float32
		maxY     float32
	}
	var (
		lastSnap railWatchSnap
		snapGen  uint64
		hasPrev  bool
	)
	readers.WatchUint64(func() uint64 {
		iv := inView.Get()
		if iv {
			seenInView = true
		}
		cur := railWatchSnap{
			enabled:  !disabledSig.Get(),
			hidden:   winHidden.Get(),
			active:   winActive.Get(),
			inView:   iv,
			disabled: dis.get(),
			reduced:  reducedReader.Get(),
			scrollY:  scroll.Y(),
			maxY:     scroll.MaxY(),
		}
		if !hasPrev || cur != lastSnap {
			lastSnap = cur
			hasPrev = true
			snapGen++
		}
		return snapGen
	}, func(_, _ uint64) {
		if !alive {
			return
		}
		next := lastSnap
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
	return frame
}
