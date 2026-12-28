package markdown

import (
	"fmt"
	"math"
	"reflect"
	"sort"
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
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
		// Maps and slices can refer to themselves through interfaces.
		// Use identity for references and avoid recursively formatting
		// containers. The scope disambiguates repeated encodings.
		var id string
		switch reflect.TypeOf(key).Kind() {
		case reflect.Pointer, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan, reflect.UnsafePointer:
			id = fmt.Sprintf("%T:%p", key, key)
		case reflect.Struct, reflect.Array:
			// Preserve value keys for small comparable records. A record
			// containing a map or slice is never comparable.
			v := reflect.ValueOf(key)
			if v.Type().Size() <= 256 && v.Comparable() {
				id = fmt.Sprintf("%T:%#v", key, key)
			} else {
				id = fmt.Sprintf("%T", key)
			}
		default:
			id = fmt.Sprintf("%T:%#v", key, key)
		}
		return keyutil.HashKey("md-fr-v-", id)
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
	top      float32
	el       ui.Element
}

type focusRailState struct {
	markers                              map[uint64]*focusBlockMarker
	sortedMarkers                        []*focusBlockMarker
	markersDirty, geometryDirty, overlap bool
	measuredW, measuredH                 float32
	nextMarkerID                         uint64
	measured                             []FocusBlock
	active                               FocusBlock
	hasActive                            bool
	animTop                              float64
	animBottom                           float64
	goalTop                              float64
	goalBottom                           float64
	initialized                          bool
	animating                            bool
	stamp                                time.Time
	tracking                             bool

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
		f.publishSignals(blockSig, rangeSig)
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
	f.addMarker(m, onChange)
}

func (f *focusRailState) registerElement(el ui.Element, order int, onChange func()) {
	f.nextMarkerID++
	id := f.nextMarkerID
	m := &focusBlockMarker{
		id:    id,
		order: order,
		el:    el,
	}
	f.addMarker(m, onChange)
}

func (f *focusRailState) addMarker(m *focusBlockMarker, onChange func()) {
	id := m.id
	if f.markers == nil {
		f.markers = make(map[uint64]*focusBlockMarker)
	}
	f.markers[id] = m
	size := m.el.Size()
	ui.Watch(size.Get, func(next, prev ui.Size) {
		if prev != (ui.Size{}) && next != prev && f.markers[id] == m {
			f.geometryDirty = true
			f.markersDirty = true
			if onChange != nil {
				onChange()
			}
		}
	})
	f.markersDirty = true
	if onChange != nil {
		onChange()
	}
	ui.OnCleanup(func() {
		if _, ok := f.markers[id]; ok {
			delete(f.markers, id)
			clear(f.sortedMarkers)
			f.sortedMarkers = f.sortedMarkers[:0]
			f.markersDirty = true
			if onChange != nil {
				onChange()
			}
		}
	})
}

func (f *focusRailState) ensureSortedMarkers() []*focusBlockMarker {
	if !f.markersDirty {
		return f.sortedMarkers
	}
	if cap(f.sortedMarkers) < len(f.markers) {
		f.sortedMarkers = make([]*focusBlockMarker, 0, len(f.markers))
	} else {
		clear(f.sortedMarkers)
		f.sortedMarkers = f.sortedMarkers[:0]
	}
	for _, m := range f.markers {
		if m != nil && m.el.Valid() {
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
	f.markersDirty = false
	return f.sortedMarkers
}

func (f *focusRailState) measure(root ui.Rect) bool {
	if !f.geometryDirty && !f.markersDirty && len(f.measured) > 0 && root.W == f.measuredW && root.H == f.measuredH {
		return true
	}
	f.measuredW, f.measuredH = root.W, root.H
	f.geometryDirty, f.overlap = false, false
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
		if !isFiniteRect(mb) {
			continue
		}
		top := mb.Y - root.Y
		m.top = top
		bottom := top + mb.H
		if !uimath.IsFinite(top) || !uimath.IsFinite(bottom) || bottom <= top {
			continue
		}
		if n := len(f.measured); n > 0 && f.measured[n-1].Bottom > top {
			f.overlap = true
		}
		f.measured = append(f.measured, FocusBlock{
			Index:  len(f.measured),
			Top:    top,
			Bottom: bottom,
		})
	}
	return len(f.measured) > 0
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
	first := 0
	if !f.overlap {
		first = sort.Search(n, func(i int) bool { return blocks[i].Bottom >= anchor })
	}
	for i := first; i < n; i++ {
		b := blocks[i]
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
