package paintutil

import (
	"math"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PassiveCanvas adds a decorative child outside hit testing and accessibility.
func PassiveCanvas(host ui.Element, style s.Attr) (ui.Element, bool) {
	return canvas(host, style, true)
}

// PassiveLeaf avoids changing pointer flags while a host is being built.
// Even setting pass-through on an inert child can recompute hover synchronously.
func PassiveLeaf(host ui.Element, style s.Attr) (ui.Element, bool) {
	return canvas(host, style, false)
}

// NoHit is a pass-through hit-test predicate that lets pointer input fall
// through to underlying elements while still allowing interactive children to
// handle hits.
func NoHit(float32, float32, ui.Rect) bool { return false }

func canvas(host ui.Element, style s.Attr, passThrough bool) (el ui.Element, ok bool) {
	if !host.Valid() {
		return ui.Element{}, false
	}
	// A plain Text can be an anchor, but cannot contain the optional layer.
	// MyGo has no public child-capability query. Let other failures propagate.
	defer func() {
		if r := recover(); r != nil {
			if msg, isText := r.(string); !isText || !strings.HasPrefix(msg, "ui: elements go inside a RichText, not a Text:") {
				panic(r)
			}
			el, ok = ui.Element{}, false
		}
	}()
	host.Children(func() {
		el = ui.Box().Style(style)
		if passThrough {
			// Use HitTest rather than PassThrough/IgnoreInput so mounting an
			// inert canvas inside a view build never triggers a synchronous
			// engine rehover into an owned scope.
			el.HitTest(NoHit)
		}
		el.AccessHidden(true).DimDisabled(false)
	})
	return el, el.Valid()
}

// DisabledProbe mounts a zero-size passive child using WatchDisabledStyle so
// synchronous transform queries and layout-width fallbacks share one probe.
func DisabledProbe(host ui.Element) ui.Element {
	el, _ := PassiveLeaf(host, WatchDisabledStyle)
	return el
}

// DisabledNow checks a mounted probe while its host is still live.
func DisabledNow(host, probe ui.Element) bool {
	if !host.Valid() || !probe.Valid() {
		return false
	}
	_, _, ok := probe.WindowToLocal(0, 0)
	return !ok
}

func abs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

// disabledByBasis compares LocalToWindow basis vectors between host and probe
// when host carries a singular non-zero transform (for example Skew(45,45) or
// single-axis scale collapse). Because WatchDisabledStyle applies Skew(45,45)
// only while disabled, the probe basis shifts by the swapped host basis vectors
// synchronously even before layout or while hidden. Adaptive step sizes avoid
// float32 quantization collapse under large translations or tiny scales; any
// strict rank-0 zero matrix or precision overflow returns resolved=false so
// DisabledSync falls back to the laid-out probe width.
func disabledByBasis(host, probe ui.Element) (disabled, resolved bool) {
	hx0, hy0 := host.LocalToWindow(0, 0)
	px0, py0 := probe.LocalToWindow(0, 0)
	if !finite32(hx0) || !finite32(hy0) || !finite32(px0) || !finite32(py0) {
		return false, false
	}
	for _, step := range [...]float32{1, 1024, 1 << 20} {
		hx1, hy1 := host.LocalToWindow(step, 0)
		hx2, hy2 := host.LocalToWindow(0, step)
		px1, py1 := probe.LocalToWindow(step, 0)
		px2, py2 := probe.LocalToWindow(0, step)
		if !finite32(hx1) || !finite32(hy1) || !finite32(hx2) || !finite32(hy2) ||
			!finite32(px1) || !finite32(py1) || !finite32(px2) || !finite32(py2) {
			return false, false
		}
		dhxX, dhxY := hx1-hx0, hy1-hy0
		dhyX, dhyY := hx2-hx0, hy2-hy0
		dpxX, dpxY := px1-px0, py1-py0
		dpyX, dpyY := px2-px0, py2-py0
		if !finite32(dhxX) || !finite32(dhxY) || !finite32(dhyX) || !finite32(dhyY) ||
			!finite32(dpxX) || !finite32(dpxY) || !finite32(dpyX) || !finite32(dpyY) {
			return false, false
		}
		maxCoord := max(
			abs32(hx0), abs32(hy0), abs32(hx1), abs32(hy1), abs32(hx2), abs32(hy2),
			abs32(px0), abs32(py0), abs32(px1), abs32(py1), abs32(px2), abs32(py2),
		)
		ulp := math.Nextafter32(maxCoord, float32(math.Inf(1))) - maxCoord
		if !finite32(ulp) {
			return false, false
		}
		mag := max(abs32(dhxX), abs32(dhxY), abs32(dhyX), abs32(dhyY))
		if mag == 0 || mag < 16*ulp {
			continue
		}
		diff := max(abs32(dpxX-dhxX), abs32(dpxY-dhxY), abs32(dpyX-dhyX), abs32(dpyY-dhyY))
		return diff > max(4*ulp, 0.25*mag), true
	}
	return false, false
}

// DisabledSync checks inherited disablement before the next layout or paint.
// A singular host transform alone does not indicate a disabled control: for
// singular non-zero transforms, basis-vector comparison with the WatchDisabledStyle
// probe resolves disabled state synchronously; strict rank-0 zero transforms
// fall back to the laid-out probe width.
func DisabledSync(host, probe ui.Element) bool {
	if !host.Valid() {
		return true
	}
	if !probe.Valid() || !DisabledNow(host, probe) {
		return false
	}
	if _, _, ok := host.WindowToLocal(0, 0); ok {
		return true
	}
	if disabled, resolved := disabledByBasis(host, probe); resolved {
		return disabled
	}
	return probe.LayoutBounds().W > 0
}

// Snap stops a moving animation at value without waking an idle one.
func Snap(x *ui.Animated, value float32) {
	if x != nil && (x.Peek() != value || !ui.Untrack(x.Settled) || x.Velocity() != 0) {
		x.Jump(value)
		x.Stop()
	}
}
