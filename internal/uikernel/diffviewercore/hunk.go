package diffviewercore

import (
	"math"
	"strconv"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// HunkNav holds resolved hunk navigation targets, disabled states, and counter
// values for the diff viewer toolbar.
type HunkNav struct {
	Current         int
	Previous        int
	Next            int
	DisplayCurrent  int
	Count           int
	DisablePrevious bool
	DisableNext     bool
}

// ComputeHunkNav resolves previous/next hunk indices, button eligibility, and
// the 1-based display counter from the current attachment and cursor position.
func ComputeHunkNav(attached, comparing bool, count, current int, inside bool) HunkNav {
	count = max(0, count)
	if !attached || comparing || count == 0 {
		current = -1
		inside = false
	} else {
		if current < -1 {
			current = -1
			inside = false
		} else if current >= count {
			current = count - 1
		}
	}
	previous, next := current, current+1
	if inside {
		previous--
	}
	return HunkNav{
		Current:         current,
		Previous:        previous,
		Next:            next,
		DisplayCurrent:  min(max(current+1, 0), count),
		Count:           count,
		DisablePrevious: comparing || previous < 0,
		DisableNext:     comparing || next >= count,
	}
}

// FormatHunkCounter formats the toolbar hunk position counter as "current / count".
func FormatHunkCounter(displayCurrent, count int) string {
	var buf [48]byte
	b := strconv.AppendInt(buf[:0], int64(displayCurrent), 10)
	b = append(b, " / "...)
	b = strconv.AppendInt(b, int64(count), 10)
	return string(b)
}

// HunkSideBand projects a connector hunk in one pane. An empty range
// anchors actions at the insertion point on that side.
func HunkSideBand(side Side, h Hunk, lineTop func(Side, int) float64) (top, bottom float64, ok bool) {
	start, end := h.lines(side)
	if lineTop == nil || start < 0 || end < start {
		return 0, 0, false
	}
	top, bottom = lineTop(side, start), lineTop(side, end)
	return top, bottom, kernelbase.IsFinite64(top) && kernelbase.IsFinite64(bottom) && bottom >= top
}

// HunkVerticalBand returns the vertical extent of h in content DIPs across
// split and unified layouts, covering deletions, insertions and modifications.
func HunkVerticalBand(layout Layout, h Hunk, lineTop func(Side, int) float64) (top, bottom float64, ok bool) {
	if lineTop == nil {
		return 0, 0, false
	}
	hasOld := h.OldStart >= 0 && h.OldEnd > h.OldStart
	hasNew := h.NewStart >= 0 && h.NewEnd > h.NewStart
	if layout == LayoutUnified {
		if !hasOld && !hasNew {
			return 0, 0, false
		}
		if hasOld {
			top = lineTop(SideOld, h.OldStart)
		} else {
			top = lineTop(SideNew, h.NewStart)
		}
		if hasNew {
			bottom = lineTop(SideNew, h.NewEnd)
		} else {
			bottom = lineTop(SideNew, max(0, h.NewStart))
		}
		if !kernelbase.IsFinite64(top) || !kernelbase.IsFinite64(bottom) {
			return 0, 0, false
		}
		if bottom < top {
			bottom = top
		}
		return top, bottom, true
	}
	top, bottom = math.Inf(1), math.Inf(-1)
	if hasOld {
		t0 := lineTop(SideOld, h.OldStart)
		t1 := lineTop(SideOld, h.OldEnd)
		if kernelbase.IsFinite64(t0) && kernelbase.IsFinite64(t1) {
			top = min(top, t0)
			bottom = max(bottom, t1)
		}
	}
	if hasNew {
		t0 := lineTop(SideNew, h.NewStart)
		t1 := lineTop(SideNew, h.NewEnd)
		if kernelbase.IsFinite64(t0) && kernelbase.IsFinite64(t1) {
			top = min(top, t0)
			bottom = max(bottom, t1)
		}
	}
	if !kernelbase.IsFinite64(top) || !kernelbase.IsFinite64(bottom) {
		return 0, 0, false
	}
	if bottom < top {
		bottom = top
	}
	return top, bottom, true
}

// HunkBarSyncResult summarizes the state transition produced by
// HunkBarState.Sync for the current build frame.
type HunkBarSyncResult struct {
	Keep       bool
	ResetGrace bool
	Cleared    bool
}

// HunkBarState retains the sticky floating hunk action bar target and
// invalidation metadata across frames.
type HunkBarState struct {
	Index        int
	Hunk         Hunk
	Active       bool
	OldVer       uint64
	NewVer       uint64
	Layout       Layout
	Editable     bool
	ClearPending bool
}

// Clear resets the sticky hunk action bar target and pending dismissal state.
func (s *HunkBarState) Clear() {
	s.Index = -1
	s.Hunk = Hunk{}
	s.Active = false
	s.ClearPending = false
}

// Sync transitions the sticky hunk bar state for the current frame according
// to feature enablement, document version/layout/editability stability, and
// whether a native hunk action slot was observed this build.
func (s *HunkBarState) Sync(
	enabled, suppressed, hasRender bool,
	oldVer, newVer uint64,
	layout Layout,
	editable bool,
	observedValid bool,
	observedIndex int,
	observedHunk Hunk,
) HunkBarSyncResult {
	if !enabled || suppressed || !hasRender {
		s.Clear()
		return HunkBarSyncResult{Cleared: true}
	}
	var res HunkBarSyncResult
	if s.Active && (s.OldVer != oldVer || s.NewVer != newVer || s.Layout != layout || s.Editable != editable) {
		s.Clear()
		res.Cleared = true
	}
	if observedValid {
		s.Index = observedIndex
		s.Hunk = observedHunk
		s.Active = true
		s.OldVer = oldVer
		s.NewVer = newVer
		s.Layout = layout
		s.Editable = editable
		s.ClearPending = false
		res.ResetGrace = true
	}
	if !s.Active {
		return res
	}
	if !observedValid && s.ClearPending {
		s.Clear()
		res.Cleared = true
		return res
	}
	res.Keep = true
	return res
}

// HunkBarGeometry describes the floating hunk action bar's positioned offset
// and visibility within the diff viewport.
type HunkBarGeometry struct {
	Y          float32
	RightInset float32
	Visible    bool
}

// ComputeHunkBarGeometry computes the top offset, trailing inset, and viewport
// visibility of the sticky hunk action bar for a hunk band.
func ComputeHunkBarGeometry(
	top, bottom, scrollY float64,
	viewportH, fallbackH float32,
	fitContent, noScrollbars bool,
) HunkBarGeometry {
	if !kernelbase.IsFinite64(top) || !kernelbase.IsFinite64(bottom) || !kernelbase.IsFinite64(scrollY) {
		return HunkBarGeometry{}
	}
	y := float32(top - scrollY)
	if bottom-top >= 24 {
		y += 2
	}
	if !kernelbase.IsFinite32(y) {
		return HunkBarGeometry{}
	}
	viewH := viewportH
	if !kernelbase.PosFinite32(viewH) && !fitContent {
		viewH = fallbackH
	}
	viewH = kernelbase.FiniteOrZero32(viewH)
	if y+20 <= 0 || (viewH > 0 && y >= viewH) {
		return HunkBarGeometry{}
	}
	rightInset := float32(6)
	if !fitContent && !noScrollbars {
		rightInset = 20
	}
	return HunkBarGeometry{
		Y:          y,
		RightInset: rightInset,
		Visible:    true,
	}
}

// ActiveHunkHighlight describes the top/bottom hairline edges and side focus
// rail drawn over the stage for the active navigated hunk.
type ActiveHunkHighlight struct {
	ShowTopEdge    bool
	TopEdgeY       float32
	ShowBottomEdge bool
	BottomEdgeY    float32
	Rail           Rect
}

// ComputeActiveHunkHighlight projects a hunk's content band onto stage
// coordinates, returning false when the band lies outside the visible stage.
func ComputeActiveHunkHighlight(top, bottom, scrollY float64, stage Rect, rtl bool) (ActiveHunkHighlight, bool) {
	if !kernelbase.IsFinite64(top) || !kernelbase.IsFinite64(bottom) || !kernelbase.IsFinite64(scrollY) ||
		!kernelbase.IsFiniteRect(stage) ||
		stage.W <= 0 || stage.H <= 0 {
		return ActiveHunkHighlight{}, false
	}
	y0 := float32(top - scrollY)
	y1 := float32(bottom - scrollY)
	if !kernelbase.IsFinite32(y0) || !kernelbase.IsFinite32(y1) {
		return ActiveHunkHighlight{}, false
	}
	if y1 <= y0 {
		y1 = y0 + 2
	}
	if y1 <= 0 || y0 >= stage.H {
		return ActiveHunkHighlight{}, false
	}
	cy0 := max(float32(0), y0)
	cy1 := min(stage.H, y1)
	if cy1 <= cy0 {
		return ActiveHunkHighlight{}, false
	}
	railX := stage.X
	if rtl {
		railX = stage.X + stage.W - 3
	}
	if !kernelbase.IsFinite32(railX) || !kernelbase.IsFinite32(stage.Y+cy0) || !kernelbase.IsFinite32(stage.Y+y0) || !kernelbase.IsFinite32(stage.Y+y1) {
		return ActiveHunkHighlight{}, false
	}
	return ActiveHunkHighlight{
		ShowTopEdge:    y0 >= 0 && y0 < stage.H,
		TopEdgeY:       stage.Y + y0,
		ShowBottomEdge: y1 > 0 && y1 <= stage.H,
		BottomEdgeY:    stage.Y + y1 - 1,
		Rail:           Rect{X: railX, Y: stage.Y + cy0, W: 3, H: cy1 - cy0},
	}, true
}
