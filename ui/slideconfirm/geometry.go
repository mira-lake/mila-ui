package slideconfirm

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	slideDefaultWidth     float32 = 336
	slideHeightSmall      float32 = 48
	slideHeightMedium     float32 = 56
	slideHeightLarge      float32 = 64
	slideTrackPad         float32 = 4
	slideArcRadius        float32 = 12
	slideDefaultThreshold float32 = 0.88
	slideMinThreshold     float32 = 0.55
	slideMaxThreshold     float32 = 0.98
	slideKeyboardStep     float32 = 0.25
	slideDragSlop         float32 = 4
)

func slideGripRadius(w, h float32) float32 {
	return min(w, h)/2 - 5
}

func slideHeight(size theme.ControlSize) float32 {
	switch size {
	case theme.ControlSmall, theme.ControlCompact, theme.ControlMini:
		return slideHeightSmall
	case theme.ControlLarge:
		return slideHeightLarge
	default:
		return slideHeightMedium
	}
}

func resolveSlideThreshold(v float32) float32 {
	if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) || v <= 0 {
		return slideDefaultThreshold
	}
	return min(max(v, slideMinThreshold), slideMaxThreshold)
}

func slideThumbMetrics(trackW, trackH float32) (pad, thumbW, span float32) {
	pad = slideTrackPad
	if trackH < 24 {
		pad = 2
	}
	thumbH := max(0, trackH-2*pad)
	thumbW = thumbH + 10
	if trackW > 0 {
		maxW := max(thumbH, trackW*0.42)
		if thumbW > maxW {
			thumbW = maxW
		}
		if thumbW > trackW-2*pad {
			thumbW = max(0, trackW-2*pad)
		}
	}
	span = max(0, trackW-2*pad-thumbW)
	return pad, thumbW, span
}

// Only a keyboard step or a released partial drag moves the grab zone.
// A host reset must never turn a tap on the far cap into confirmation.
func (st *slideState) grabPosition() float32 {
	if st.keyModeSig.Get() || st.returnProgress.Get() > 0 {
		return min(max(st.visualAnim.Get(), 0), 1)
	}
	return 0
}

func slideGripHit(w, h, x, y, position float32) bool {
	pad, thumbW, span := slideThumbMetrics(w, h)
	const apron = float32(10)
	start := span * position
	return span*slideMinThreshold >= slideDragSlop && y >= 0 && y < h && x >= start && x < w && x <= start+pad+thumbW+apron
}

func resolveSlideRestIcon(override *ui.SVG, rtl bool) *ui.SVG {
	if override != nil {
		return override
	}
	if rtl {
		return icons.ChevronsLeft()
	}
	return icons.ChevronsRight()
}

func resolveSlideIcon(override, fallback *ui.SVG) *ui.SVG {
	if override != nil {
		return override
	}
	return fallback
}

// Keep the circular grip centered in the same hit box used for drag travel.
func slideRail(r ui.Rect, rtl bool) (start, dir, span float32) {
	_, _, span = slideThumbMetrics(r.W, r.H)
	start = r.X + (r.W-span)/2
	dir = 1
	if rtl {
		start += span
		dir = -1
	}
	return start, dir, span
}
