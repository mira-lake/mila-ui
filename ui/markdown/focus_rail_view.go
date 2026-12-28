package markdown

import (
	"math"
	"sort"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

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

// Reset stops active focus-rail animation loops, clears tracked block markers
// and measured caches, and detaches mount cleanup hooks while keeping the
// state reusable on subsequent mounts. Safe on a nil receiver and idempotent.
func (st *FocusRailState) Reset() {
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
	// Height sets the scroll viewport height in DIPs. At zero, the content
	// determines the height and the rail does not track an outer scroll view.
	Height float32
}

// FocusRailScope registers focusable blocks inside a FocusRail container.
// Siblings built without Track (such as tool-call summaries or status lines)
// remain visible in the flow but are skipped by the margin indicator.
type FocusRailScope struct {
	state    *FocusRailState
	alive    *bool
	onChange func()
	nextOrd  int
	liveKeys map[string]struct{}
	suffixes map[string]railSuffixes
}

type railSuffixes struct{ next, count int }

func (sc *FocusRailScope) allocateTrackKey(key any) (string, func()) {
	base := focusRailBaseKey(key)
	if sc == nil {
		return base, nil
	}
	if sc.liveKeys == nil {
		sc.liveKeys = make(map[string]struct{})
	}
	elemKey := base
	suffix := 0
	if _, used := sc.liveKeys[base]; used {
		if sc.suffixes == nil {
			sc.suffixes = make(map[string]railSuffixes)
		}
		group := sc.suffixes[base]
		for suffix = max(1, group.next); ; suffix++ {
			elemKey = base + "#" + strconv.Itoa(suffix)
			if _, exists := sc.liveKeys[elemKey]; !exists {
				break
			}
		}
		group.next = suffix + 1
		group.count++
		sc.suffixes[base] = group
	}
	sc.liveKeys[elemKey] = struct{}{}
	return elemKey, func() {
		delete(sc.liveKeys, elemKey)
		// The unsuffixed key can leave and return while its siblings live.
		if suffix == 0 {
			return
		}
		group := sc.suffixes[base]
		group.count--
		if group.count == 0 {
			delete(sc.suffixes, base)
		} else {
			group.next = min(group.next, suffix)
			sc.suffixes[base] = group
		}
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
	if sc != nil && sc.state != nil && (sc.alive == nil || *sc.alive) {
		ord := sc.nextOrd
		sc.nextOrd++
		sc.state.rail.registerElement(box, ord, sc.onChange)
	}
	if content != nil {
		box.Children(content)
	}
	return box
}

// Keyed rows can move without resizing or repainting their own children.
// Compare only the viewport and its neighbors when the standalone body paints.
func (f *focusRailState) tracksMoved(root ui.Rect, y, height float32) bool {
	if !f.tracking || f.markersDirty {
		return false
	}
	rows := f.sortedMarkers
	start := sort.Search(len(rows), func(i int) bool { return rows[i].top >= y })
	for _, m := range rows[max(0, start-1):] {
		if math.Abs(float64(m.el.Bounds().Y-root.Y-m.top)) > 0.01 {
			f.markersDirty = true
			return true
		}
		if m.top >= y+height {
			break
		}
	}
	return false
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
	reducedReader := motion.Reduced()
	availability := overlay.TrackAvailability(frame, dis.eff, nil)

	alive := true
	scroll := st.Scroll()
	blockSig := st.blockSignal()
	rangeSig := st.rangeSignal()
	disabledSig := st.disabledSignal()
	winActive := c.WindowActive()

	mount.Bind(st, func(s *FocusRailState) { s.Reset() })
	if st.activeCleanup != nil {
		st.activeCleanup()
		st.rail.retire(nil, nil)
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
		a := availability.Peek()
		if reducedReader.Peek() || c.Instant() || a.Hidden || a.Inactive || dis.peek() {
			return true
		}
		return !a.BeforeLayout && !a.InView
	}

	st.rail.bindLoop(shouldStopPeek, blockSig, rangeSig)

	syncNow := func() {
		if !alive {
			return
		}
		en := !disabledSig.Peek()
		hidden := availability.Peek().Hidden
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

	scope := &FocusRailScope{state: st, alive: &alive, onChange: scheduleSync}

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
			if !alive || !bodyEl.Valid() || disabledSig.Peek() || availability.Peek().Hidden {
				return
			}
			r := bodyEl.Bounds()
			sy, my, vh := normalizeRailScroll(scroll, viewportEl, height)
			moved := st.rail.tracksMoved(r, sy, vh)
			if moved || !hasSnap || r != lastRoot || sy != lastScrollY || my != lastMaxY || math.Abs(float64(vh-lastVpH)) > 0.5 || st.rail.geometryDirty {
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

		st.rail.mountOverlay(&alive, scroll, &viewportEl, height, dirReader, winActive, tokens.Peek)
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
	readers.WatchAny(func() any {
		a := availability.Get()
		if disabledSig.Get() || a.Hidden {
			return railWatchSnap{hidden: a.Hidden}
		}
		iv := a.BeforeLayout || a.InView
		return railWatchSnap{
			enabled:  !disabledSig.Get(),
			hidden:   a.Hidden,
			active:   !a.Inactive,
			inView:   iv,
			disabled: dis.get(),
			reduced:  reducedReader.Get(),
			scrollY:  normFloat32(scroll.Y()),
			maxY:     normFloat32(scroll.MaxY()),
		}
	}, func(nextRaw, _ any) {
		if !alive {
			return
		}
		next := nextRaw.(railWatchSnap)
		if !next.enabled || next.hidden {
			st.rail.disable(blockSig, rangeSig)
			if !next.hidden && next.inView && st.rail.overlayEl.Valid() {
				st.rail.overlayEl.Repaint()
			}
			return
		}
		if next.reduced || !next.active || next.disabled || (!next.inView) {
			st.rail.snapIfStopped(blockSig, rangeSig)
		}
		syncNow()
		if st.rail.overlayEl.Valid() {
			st.rail.overlayEl.Repaint()
		}
	})
	return frame
}

func normFloat32(v float32) float32 {
	if math.IsNaN(float64(v)) || v == 0 {
		return 0
	}
	return v
}

func (f *focusRailState) mountOverlay(alive *bool, scroll *ui.ScrollState, viewport *ui.Element, height float32,
	dirReader ui.Reader[ui.Direction], winActive ui.Reader[bool], tokens func() *theme.Tokens) {
	overlayEl := readerCanvas()
	f.overlayEl = overlayEl
	overlayEl.Draw(func(p *ui.Painter, r ui.Rect) {
		if !*alive || !f.tracking || !f.hasActive || !f.initialized {
			return
		}
		tok := paintutil.WindowTokens(p, tokens(), winActive.Peek())
		col := tok.Text.Primary
		if p.Disabled() {
			col = tok.Disabled.Icon
		}
		rtl := dirReader.Peek() == ui.RightToLeft
		sy, _, _ := normalizeRailScroll(scroll, *viewport, height)
		paintFocusRail(p, r, rtl, sy, float32(f.animTop), float32(f.animBottom), col)
	})
}
