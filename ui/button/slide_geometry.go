package button

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
)

const (
	slideDefaultWidth     float32 = 336
	slideHeightSmall      float32 = 48
	slideHeightMedium     float32 = 56
	slideHeightLarge      float32 = 64
	slideTrackPad         float32 = 4
	slideDefaultThreshold float32 = 0.88
	slideMinThreshold     float32 = 0.55
	slideMaxThreshold     float32 = 0.98
	slideKeyboardStep     float32 = 0.25
)

func slideHeight(size Size) float32 {
	switch size {
	case Small, Compact, Mini:
		return slideHeightSmall
	case Large:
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

func slideThumbMetrics(trackW, trackH float32) (pad, thumbW, thumbH, span float32) {
	pad = slideTrackPad
	if trackH < 24 {
		pad = 2
	}
	thumbH = max(0, trackH-2*pad)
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
	return pad, thumbW, thumbH, span
}

func slideThumbX(trackX, trackW, pad, thumbW, span, progress float32, rtl bool) float32 {
	p := min(max(progress, 0), 1)
	if rtl {
		return trackX + trackW - pad - thumbW - span*p
	}
	return trackX + pad + span*p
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
