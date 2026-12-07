package markdown

import (
	"fmt"
	"hash/fnv"
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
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

func focusRailTrackKey(key any) any {
	raw, ok := key.(string)
	if !ok {
		return key
	}
	clean := len(raw) > 0 && len(raw) <= 48 && !strings.ContainsAny(raw, "\x00\r\n{}")
	if clean {
		for i := range len(raw) {
			if raw[i] < 0x20 || raw[i] == 0x7f {
				clean = false
				break
			}
		}
	}
	if clean {
		return "md-fr-k-" + raw
	}
	h := fnv.New64a()
	_, _ = h.Write([]byte(raw))
	return fmt.Sprintf("md-fr-h-%016x", h.Sum64())
}

// FocusBlock describes the active top-level block tracked by FocusRail in
// the reader's content coordinates.
type FocusBlock struct {
	Index  int
	Top    float32
	Bottom float32
}

type focusBlockMarker struct {
	start      int
	kind       parser.Kind
	extensions parser.Extensions
	handle     ui.Handle
}

type focusRailState struct {
	source        string
	markers       []focusBlockMarker
	cursor        int
	measured      []FocusBlock
	signature     ui.Rect
	lastVpH       float32
	active        FocusBlock
	hasActive     bool
	animTop       float64
	animBottom    float64
	initialized   bool
	animating     bool
	stamp         time.Time
	ready         bool
	sourceChanged bool
	tracking      bool
}

func isFiniteFloat32(v float32) bool {
	return v >= -math.MaxFloat32 && v <= math.MaxFloat32
}

func finiteNonNegative(v float32) float32 {
	if !(v > 0 && v <= math.MaxFloat32) {
		return 0
	}
	return v
}

func isFiniteRect(r ui.Rect) bool {
	return isFiniteFloat32(r.X) && isFiniteFloat32(r.Y) && isFiniteFloat32(r.W) && isFiniteFloat32(r.H)
}

func (f *focusRailState) resetAnimation() {
	f.hasActive = false
	f.initialized = false
	f.animating = false
	f.stamp = time.Time{}
}

func (f *focusRailState) disable() {
	f.tracking = false
	f.ready = false
	f.source = ""
	f.signature = ui.Rect{}
	f.lastVpH = 0
	f.resetAnimation()
	if cap(f.measured) > 64 {
		f.measured = nil
	} else {
		f.measured = f.measured[:0]
	}
}

func (f *focusRailState) retire() {
	f.tracking = false
	f.source = ""
	f.resetAnimation()
	if cap(f.measured) > 64 {
		f.measured = nil
	} else {
		f.measured = f.measured[:0]
	}
}

func (f *focusRailState) beginSource(c *ui.Context, source string, active bool) {
	f.tracking = active
	if !active {
		f.resetAnimation()
	}
	f.sourceChanged = f.source != source
	if f.sourceChanged {
		f.source = source
		f.ready = false
		f.resetAnimation()
		f.measured = f.measured[:0]
		f.signature = ui.Rect{}
		if active {
			c.AnimationFrame()
		}
	}
	f.cursor = 0
}

func (f *focusRailState) trackBlock(c *ui.Context, d *parser.Document, i int) {
	b := d.Block(i)
	if b.Parent != 0 || b.Kind == parser.ThematicBreak || b.Kind == parser.FootnoteDefinition {
		return
	}
	n := f.cursor
	f.cursor++
	newSlot := n == len(f.markers)
	if newSlot {
		// Retain marker handles in ordinal slots up to the largest document
		// built by this reader so window handle IDs never grow without bound.
		if n == cap(f.markers) {
			f.markers = append(f.markers, focusBlockMarker{})
		} else {
			f.markers = f.markers[:n+1]
		}
	}
	m := &f.markers[n]
	if newSlot || f.sourceChanged || m.start != b.Start || m.kind != b.Kind || m.extensions != d.Extensions() {
		*m = focusBlockMarker{
			start:      b.Start,
			kind:       b.Kind,
			extensions: d.Extensions(),
			handle:     m.handle,
		}
		f.ready = false
	}
	ui.Box(c.Key("md-focus-marker")).Absolute().Top(0).Bottom(0).Width(0).PassThrough().AccessHidden(true).Bind(&m.handle)
}

func (f *focusRailState) finishMarkers() {
	if f.cursor < len(f.markers) {
		for i := f.cursor; i < len(f.markers); i++ {
			m := &f.markers[i]
			*m = focusBlockMarker{handle: m.handle}
		}
		f.markers = f.markers[:f.cursor]
		f.ready = false
	}
}

func (f *focusRailState) measure(c *ui.Context, root ui.Rect) bool {
	f.measured = f.measured[:0]
	if !f.tracking || !f.ready || f.sourceChanged || !isFiniteRect(root) || root.H <= 0 || len(f.markers) == 0 {
		return false
	}
	for _, m := range f.markers {
		mb := m.handle.Bounds(c)
		if !isFiniteRect(mb) || mb.H <= 0 {
			continue
		}
		top := mb.Y - root.Y
		bottom := top + mb.H
		if !isFiniteFloat32(top) || !isFiniteFloat32(bottom) || bottom <= top {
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

// geometryDrifted checks whether committed marker bounds relative to root
// changed since the last measured snapshot (including same-total-height reflows).
func (f *focusRailState) geometryDrifted(c *ui.Context, root ui.Rect) bool {
	if !f.tracking || !isFiniteRect(root) || root.H <= 0 {
		return false
	}
	if !f.ready || root.W != f.signature.W || root.H != f.signature.H {
		return true
	}
	idx := 0
	for _, m := range f.markers {
		mb := m.handle.Bounds(c)
		if !isFiniteRect(mb) || mb.H <= 0 {
			continue
		}
		top := mb.Y - root.Y
		bottom := top + mb.H
		if !isFiniteFloat32(top) || !isFiniteFloat32(bottom) || bottom <= top {
			continue
		}
		if idx >= len(f.measured) || f.measured[idx].Top != top || f.measured[idx].Bottom != bottom {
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

func (f *focusRailState) update(c *ui.Context, root ui.Rect, scrollY, maxY, vpH float32, instant bool) {
	if !f.measure(c, root) {
		f.resetAnimation()
		return
	}
	f.lastVpH = vpH
	idx := f.selectBlock(scrollY, maxY, vpH)
	target := f.measured[idx]
	f.active = target
	f.hasActive = true

	now := c.Now()
	goalTop, goalBottom := float64(target.Top), float64(target.Bottom)
	if !f.initialized || instant {
		f.animTop = goalTop
		f.animBottom = goalBottom
		f.initialized = true
		f.animating = false
		f.stamp = now
		return
	}
	if f.animTop == goalTop && f.animBottom == goalBottom {
		f.animating = false
		f.stamp = now
		return
	}
	if !f.animating {
		f.animating = true
		f.stamp = now
		c.AnimationFrame()
		return
	}
	elapsed := now.Sub(f.stamp)
	f.stamp = now
	if elapsed < 0 || elapsed >= time.Second {
		f.animTop = goalTop
		f.animBottom = goalBottom
		f.animating = false
		return
	}
	if elapsed > 0 {
		alpha := -math.Expm1(-focusRailDecayRate * elapsed.Seconds())
		f.animTop += (goalTop - f.animTop) * alpha
		f.animBottom += (goalBottom - f.animBottom) * alpha
	}
	if math.Abs(goalTop-f.animTop) < focusRailSnapEpsilon && math.Abs(goalBottom-f.animBottom) < focusRailSnapEpsilon {
		f.animTop = goalTop
		f.animBottom = goalBottom
		f.animating = false
	} else {
		c.AnimationFrame()
	}
}

func normalizeRailScroll(c *ui.Context, scroll *ui.ScrollState, boundedHeight float32) (scrollY, maxY, vpH float32) {
	if !(boundedHeight > 0) {
		return 0, 0, 0
	}
	maxY = finiteNonNegative(scroll.MaxY)
	scrollY = min(finiteNonNegative(scroll.Y), maxY)
	vpH = finiteNonNegative(scroll.Bounds(c).H)
	if vpH <= 0 {
		vpH = boundedHeight
	}
	return scrollY, maxY, vpH
}

func (f *focusRailState) renderOverlay(c *ui.Context, rootHandle *ui.Handle, scroll *ui.ScrollState, boundedHeight float32, active, visible, windowHidden, reduced, paused bool) {
	f.finishMarkers()
	scrollY, maxY, vpH := normalizeRailScroll(c, scroll, boundedHeight)
	instantRail := reduced || c.Instant() || windowHidden || !active || !visible || paused
	f.update(c, rootHandle.Bounds(c), scrollY, maxY, vpH, instantRail)
	if !f.tracking || !f.hasActive || !f.initialized {
		return
	}
	tok := theme.TokensOf(c)
	activeColor := tok.Text.Primary
	if !active {
		activeColor = tok.Disabled.Icon
	}
	rtl := c.Direction() == ui.RightToLeft
	animTop, animBottom := float32(f.animTop), float32(f.animBottom)
	services := c.Services()
	ui.Box(c.Key("focus-rail")).Absolute().Top(0).Bottom(0).Left(0).Right(0).PassThrough().AccessHidden(true).Draw(func(p *ui.Painter, r ui.Rect) {
		if !HeadingTrackingAvailable() {
			// On official builds without AfterLayout, detect post-layout block
			// or viewport geometry drift during paint and schedule one refresh.
			rootRect := rootHandle.Bounds(c)
			vpH := finiteNonNegative(scroll.Bounds(c).H)
			vpDrift := boundedHeight > 0 && vpH > 0 && math.Abs(float64(vpH-f.lastVpH)) > 0.5
			if f.geometryDrifted(c, rootRect) || vpDrift {
				f.signature = rootRect
				if vpDrift {
					f.lastVpH = vpH
				}
				services.Invalidate()
			}
		}
		paintFocusRail(p, r, rtl, scrollY, animTop, animBottom, activeColor)
	})
}

func (f *focusRailState) activeBlock() (FocusBlock, bool) {
	if !f.tracking || !f.hasActive {
		return FocusBlock{}, false
	}
	return f.active, true
}

func (f *focusRailState) renderedRange() (top, height float32, ok bool) {
	if !f.tracking || !f.hasActive || !f.initialized {
		return 0, 0, false
	}
	top = float32(f.animTop)
	height = float32(f.animBottom - f.animTop)
	if !(height > 0 && isFiniteFloat32(top) && isFiniteFloat32(height)) {
		return 0, 0, false
	}
	return top, height, true
}

func paintFocusRail(p *ui.Painter, box ui.Rect, rtl bool, scrollY float32, animTop, animBottom float32, activeColor ui.Color) {
	if !isFiniteRect(box) || !paintutil.VisibleOverlap(box, p.Visible()) {
		return
	}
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
		p.Fill(ui.Rect{X: railX, Y: drawTop, W: focusRailWidth, H: drawBottom - drawTop}, activeColor, focusRailWidth*0.5)
	}
}

// FocusRailBlock returns the active top-level block tracked by FocusRail and
// whether committed block geometry is available for the current source.
func (s *State) FocusRailBlock() (FocusBlock, bool) {
	return s.focusRail.activeBlock()
}

// FocusRailRange returns the currently rendered focus rail indicator span
// (top and height) in content coordinates and whether an indicator is active.
func (s *State) FocusRailRange() (top, height float32, ok bool) {
	return s.focusRail.renderedRange()
}

// FocusRailState retains scroll state, committed block geometry, and indicator
// animation state for a standalone FocusRail container across frames. Do not
// copy this state after first use. Share one container across replies to track
// their vertical order. The official SDK reads committed bounds on a later frame.
type FocusRailState struct {
	Scroll ui.ScrollState
	root   ui.Handle
	rail   focusRailState
}

// FocusRailOptions configures a standalone FocusRail container.
type FocusRailOptions struct {
	// Height bounds the scrollable viewport height in DIPs. Zero flows inside
	// the parent without an internal scroll container.
	Height float32
	// Enabled activates block tracking and draws the leading margin rail.
	Enabled bool
	// ReduceMotion disables animated transitions, converging with the system
	// ReduceMotion preference.
	ReduceMotion bool
}

// FocusRailScope registers focusable blocks inside a FocusRail container.
// It is valid only during the current FocusRail build callback and expects
// tracked blocks to be registered in vertical flow order. Siblings built
// without Track (such as tool-call summaries or status lines) remain visible
// in the flow but are skipped by the margin indicator.
type FocusRailScope struct {
	state   *FocusRailState
	enabled bool
}

// Track wraps a focusable block inside FocusRail so the leading margin rail
// measures its vertical span and tracks it while scrolling. Supply a stable
// sibling key for each tracked block across replies.
func (sc *FocusRailScope) Track(c *ui.Context, key any, content func()) ui.Element {
	box := ui.Column(c.Key(focusRailTrackKey(key))).FillWidth().MinWidth(0)
	if sc != nil && sc.enabled && sc.state != nil {
		f := &sc.state.rail
		n := f.cursor
		f.cursor++
		if n == len(f.markers) {
			if n == cap(f.markers) {
				f.markers = append(f.markers, focusBlockMarker{})
			} else {
				f.markers = f.markers[:n+1]
			}
			f.ready = false
		}
		box.Bind(&f.markers[n].handle)
	}
	if content != nil {
		box.Children(content)
	}
	return box
}

// FocusRail renders a container with an optional leading margin rail that
// smoothly glides and resizes to frame the active tracked block while skipping
// untracked rows. The caller owns the outer key via c.Key(...) when placing
// multiple FocusRail containers under the same parent.
func FocusRail(c *ui.Context, s *FocusRailState, o FocusRailOptions, content func(sc *FocusRailScope)) ui.Element {
	if s == nil {
		return ui.Element{}
	}
	o.Height = finiteNonNegative(o.Height)
	windowHidden := c.WindowHidden()
	reduced := motion.Reduced(c, o.ReduceMotion)
	frame := ui.Column(c).FillWidth().MinWidth(0)
	mount.Bind(c, frame, "focus-rail-state", s, (*FocusRailState).retire)
	active := !windowHidden && !frame.IsDisabled()
	visible := frame.Bounds().H > 0

	if o.Enabled {
		s.rail.tracking = !windowHidden
		if windowHidden {
			s.rail.resetAnimation()
		}
		s.rail.sourceChanged = false
		s.rail.cursor = 0
	} else {
		s.rail.disable()
	}

	scope := &FocusRailScope{state: s, enabled: o.Enabled}
	buildBody := func() {
		body := ui.Column(c.Key("focus-rail-body")).FillWidth().MinWidth(0)
		if o.Enabled {
			body.PaddingStart(focusRailGutter)
			body.Bind(&s.root)
			r := body.Bounds()
			if isFiniteRect(r) && (r.W != s.rail.signature.W || r.H != s.rail.signature.H) {
				s.rail.signature = r
				c.AnimationFrame()
			}
		}
		if content != nil {
			body.Children(func() { content(scope) })
		}
	}

	frame.Children(func() {
		if o.Height > 0 {
			scroll := ui.Scroll(c.Key("viewport")).TrackScroll(&s.Scroll).FillWidth().MinWidth(0).Height(o.Height)
			if s.Scroll.MaxY > 0.5 || s.Scroll.MaxX > 0.5 {
				scroll.KeepScrollbars(true)
			}
			scroll.Children(buildBody)
		} else {
			ui.Column(c.Key("viewport")).FillWidth().MinWidth(0).Children(buildBody)
		}
		if o.Enabled {
			s.rail.renderOverlay(c, &s.root, &s.Scroll, o.Height, active, visible, windowHidden, reduced, false)
		}
	})
	if o.Enabled {
		afterFocusRailLayout(c, s)
	}
	return frame
}

func (s *FocusRailState) retire() {
	s.rail.retire()
}

// ActiveBlock returns the active tracked block and whether committed geometry
// is available.
func (s *FocusRailState) ActiveBlock() (FocusBlock, bool) {
	return s.rail.activeBlock()
}

// Range returns the currently rendered indicator span (top and height) in
// content coordinates and whether an indicator is active.
func (s *FocusRailState) Range() (top, height float32, ok bool) {
	return s.rail.renderedRange()
}
