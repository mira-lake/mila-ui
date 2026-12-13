package diffviewercore

import (
	"math"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

const maxFillerStripes = 65536

// EmptyOldFillerPlan describes the background clear rect, clipped hatch rect,
// and stripe phase origin that align the left filler block with an added file's
// right pane.
type EmptyOldFillerPlan struct {
	HasClear  bool
	ClearRect Rect
	HasFill   bool
	FillRect  Rect
	Corner    [2]float64
}

// PlanEmptyOldSideFiller corrects the 1-line downward shift of hatched filler
// stripes on the empty left pane of a split added-file diff when the native
// layout places the filler block below line 0 instead of aligning it with the
// added hunk on the right pane. Clearing stops at the end of the native filler
// block so any old-side line-0 annotations rendered beneath it remain intact.
func PlanEmptyOldSideFiller(
	r Rect,
	localTop, localBottom float32,
	hunks []Hunk,
	gutterW, oldW, lh float32,
	scrollY float64,
	lineTop func(Side, int) float64,
) EmptyOldFillerPlan {
	if lineTop == nil || len(hunks) == 0 || !kernelbase.IsFinite64(scrollY) ||
		!kernelbase.IsFinite32(r.X) || !kernelbase.IsFinite32(r.Y) || !kernelbase.IsFinite32(localTop) || !kernelbase.IsFinite32(localBottom) ||
		!kernelbase.IsFinite32(gutterW) || !kernelbase.IsFinite32(oldW) || !kernelbase.PosFinite32(lh) ||
		localBottom <= localTop {
		return EmptyOldFillerPlan{}
	}
	bandTop, bandBottom := math.Inf(1), math.Inf(-1)
	for _, h := range hunks {
		if h.NewStart >= 0 && h.NewEnd > h.NewStart {
			t0 := lineTop(SideNew, h.NewStart)
			t1 := lineTop(SideNew, h.NewEnd)
			if kernelbase.IsFinite64(t0) && kernelbase.IsFinite64(t1) {
				bandTop = min(bandTop, t0)
				bandBottom = max(bandBottom, t1)
			}
		}
	}
	if !kernelbase.IsFinite64(bandTop) || !kernelbase.IsFinite64(bandBottom) || !(bandBottom > bandTop) {
		return EmptyOldFillerPlan{}
	}
	oldTop0 := lineTop(SideOld, 0)
	oldBottom := lineTop(SideOld, 1)
	if !kernelbase.IsFinite64(oldTop0) || !kernelbase.IsFinite64(oldBottom) || oldTop0 != 0 || !(oldBottom > bandBottom+0.5) {
		return EmptyOldFillerPlan{}
	}
	gw := kernelbase.NonNegFinite32(gutterW)
	textX := r.X + gw
	textW := max(float32(0), oldW-gw)
	if !kernelbase.PosFinite32(textW) || !kernelbase.IsFinite32(textX) {
		return EmptyOldFillerPlan{}
	}
	// Limit clearing strictly to the shifted native filler extent (line 0 +
	// fillerH) so any old-side DiffAnnotation placed after the filler block is
	// never covered.
	fillerH := bandBottom - bandTop
	clearEnd := min(oldBottom, bandTop+float64(lh)+fillerH)
	clearY0 := max(localTop, float32(bandTop-scrollY))
	clearY1 := min(localBottom, float32(clearEnd-scrollY))
	var plan EmptyOldFillerPlan
	if kernelbase.IsFinite32(clearY0) && kernelbase.IsFinite32(clearY1) && clearY1 > clearY0 {
		plan.HasClear = true
		plan.ClearRect = Rect{X: textX, Y: r.Y + clearY0, W: textW, H: clearY1 - clearY0}
	}
	fillY0 := max(localTop, float32(bandTop-scrollY))
	fillY1 := min(localBottom, float32(bandBottom-scrollY))
	if kernelbase.IsFinite32(fillY0) && kernelbase.IsFinite32(fillY1) && fillY1 > fillY0 {
		plan.HasFill = true
		plan.FillRect = Rect{X: textX, Y: r.Y + fillY0, W: textW, H: fillY1 - fillY0}
		plan.Corner = [2]float64{float64(textX), float64(r.Y) + bandBottom - scrollY}
	}
	return plan
}

// FillerStripes appends 45-degree diagonal filler stripe segment endpoints
// spanning clip aligned to corner into dst[:0], reusing dst's backing array.
func FillerStripes(dst [][2][2]float32, clip Rect, corner [2]float64) [][2][2]float32 {
	dst = dst[:0]
	if !kernelbase.IsFiniteRect(clip) ||
		clip.W <= 0 || clip.H <= 0 || !kernelbase.IsFinite64(corner[0]) || !kernelbase.IsFinite64(corner[1]) {
		return dst
	}
	x0, y0 := float64(clip.X), float64(clip.Y)
	x1, y1 := x0+float64(clip.W), y0+float64(clip.H)
	phase := corner[0] + corner[1]
	lo, hi := x0+y0, x1+y1
	if !kernelbase.IsFinite64(phase) || !kernelbase.IsFinite64(lo) || !kernelbase.IsFinite64(hi) {
		return dst
	}
	start := phase + 8*(math.Floor((lo-phase)/8)+1)
	if !kernelbase.IsFinite64(start) || start >= hi {
		return dst
	}
	for s, count := start, 0; s < hi && count < maxFillerStripes; count++ {
		ax, ay := float32(s-y1), float32(y1)
		bx, by := float32(s-y0), float32(y0)
		if kernelbase.IsFinite32(ax) && kernelbase.IsFinite32(ay) && kernelbase.IsFinite32(bx) && kernelbase.IsFinite32(by) {
			dst = append(dst, [2][2]float32{{ax, ay}, {bx, by}})
		}
		next := s + 8
		if !(next > s) {
			break
		}
		s = next
	}
	return dst
}
