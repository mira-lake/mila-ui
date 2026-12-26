package comparecore

import (
	"math"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// Interaction selects which region of a comparison viewport responds to
// pointer dragging.
type Interaction uint8

const (
	// SurfaceDrag lets pointer presses and drags anywhere on the viewport move
	// the divider, and clicks glide it to the clicked position.
	SurfaceDrag Interaction = iota
	// HandleOnly restricts pointer dragging to the divider rail and handle band
	// so interactive controls inside both visible viewports remain clickable.
	HandleOnly
)

// EdgeBehavior controls how a comparison divider presents itself when resting
// at either edge (0 or 1).
type EdgeBehavior uint8

const (
	// EdgePeek collapses the divider into a compact centered edge grab tab at
	// 0 and 1 so hidden viewports can always be pulled back into view.
	EdgePeek EdgeBehavior = iota
	// EdgeHide fades out the divider line and handle when resting at 0 or 1.
	EdgeHide
)

// Pane identifies which viewport slot is active in a curtain-wipe transition.
type Pane uint8

const (
	// Before selects the leading viewport (equivalent to position 1).
	Before Pane = iota
	// After selects the trailing viewport (equivalent to position 0).
	After
)

// MotionKind classifies which spring profile drives a comparison divider motion.
type MotionKind uint8

const (
	// MotionGlide drives pointer clicks, double-click resets, and external updates.
	MotionGlide MotionKind = iota
	// MotionKey drives discrete keyboard steps.
	MotionKey
	// MotionFlick drives release-velocity flick-to-edge inertia.
	MotionFlick
)

const (
	// SpringPrecision is the convergence threshold shared by comparison and
	// curtain-wipe spring animations.
	SpringPrecision float64 = 0.0005
	// LabelInsetDIP is the corner inset in DIPs used to position corner badges
	// and compute nested corner radii.
	LabelInsetDIP float32 = 12
	// CornerLabelMaxWidthDIP caps corner badge layout width so long labels
	// ellipsize cleanly without widening past the viewport corner.
	CornerLabelMaxWidthDIP float32 = 240

	maxCornerLabelRunes = 96

	defaultPosition  float64 = 0.5
	defaultKeyStep   float64 = 0.05
	minCoarseKeyStep float64 = 0.15

	dragThresholdDIP       float32 = 2.5
	clickCancelVerticalDIP float32 = 12
	flickMinSpeedDIP       float32 = 420
	handleHitHalfDIP       float32 = 16
	edgeHitWidthDIP        float32 = 20
	edgeHitHalfHDIP        float32 = 34
	edgeSnapMargin         float32 = 0.03
	wipeFadeMargin         float32 = 0.04
	settledEpsilon         float32 = 0.0005

	labelClearanceDIP float32 = 14
	labelFadeBandDIP  float32 = 28
)

var percentLabels = [101]string{
	"0%", "1%", "2%", "3%", "4%", "5%", "6%", "7%", "8%", "9%",
	"10%", "11%", "12%", "13%", "14%", "15%", "16%", "17%", "18%", "19%",
	"20%", "21%", "22%", "23%", "24%", "25%", "26%", "27%", "28%", "29%",
	"30%", "31%", "32%", "33%", "34%", "35%", "36%", "37%", "38%", "39%",
	"40%", "41%", "42%", "43%", "44%", "45%", "46%", "47%", "48%", "49%",
	"50%", "51%", "52%", "53%", "54%", "55%", "56%", "57%", "58%", "59%",
	"60%", "61%", "62%", "63%", "64%", "65%", "66%", "67%", "68%", "69%",
	"70%", "71%", "72%", "73%", "74%", "75%", "76%", "77%", "78%", "79%",
	"80%", "81%", "82%", "83%", "84%", "85%", "86%", "87%", "88%", "89%",
	"90%", "91%", "92%", "93%", "94%", "95%", "96%", "97%", "98%", "99%",
	"100%",
}

// FormatPercent formats a percentage in [0, 100] as a zero-allocation cached
// string ("0%" through "100%"). Non-finite NaN and negative values clamp to
// "0%"; values >= 100 (including +Inf) clamp to "100%".
func FormatPercent(pct float64) string {
	if math.IsNaN(pct) || pct <= 0 {
		return percentLabels[0]
	}
	if pct >= 100 {
		return percentLabels[100]
	}
	n := int(math.Round(pct))
	if n < 0 {
		n = 0
	} else if n > 100 {
		n = 100
	}
	return percentLabels[n]
}

func isFinite32(v float32) bool {
	return kernelbase.IsFinite32(v)
}

func isFinite64(v float64) bool {
	return kernelbase.IsFinite64(v)
}

func abs32(v float32) float32 {
	return kernelbase.Abs32(v)
}

func clamp01(v float32) float32 {
	return kernelbase.Clamp01(v)
}

// ClampPosition clamps v into [0, 1], mapping NaN to the centered default 0.5.
func ClampPosition(v float64) float64 {
	if math.IsNaN(v) {
		return defaultPosition
	}
	if v <= 0 {
		return 0
	}
	if v >= 1 {
		return 1
	}
	return v
}

func clampPosition(v float64) float64 {
	return ClampPosition(v)
}

func resolveKeyStep(step float64) (fine, coarse float64) {
	fine = defaultKeyStep
	if isFinite64(step) && step > 0 && step <= 1 {
		fine = step
	}
	coarse = min(1.0, max(fine*3, minCoarseKeyStep))
	return fine, coarse
}

// SameFloat reports whether a and b represent the same value, treating two
// NaNs as equal.
func SameFloat(a, b float64) bool {
	return a == b || (math.IsNaN(a) && math.IsNaN(b))
}

func sameFloat(a, b float64) bool {
	return SameFloat(a, b)
}

// ExactEdge reports whether pos lies at or beyond either endpoint (0 or 1)
// after normalizing NaN to the centered default.
func ExactEdge(pos float64) bool {
	c := ClampPosition(pos)
	return c <= 0 || c >= 1
}

func exactEdge(pos float64) bool {
	return ExactEdge(pos)
}

// TruncateCornerLabel bounds excessively long corner badge text in O(1) time
// before text shaping while preserving UTF-8 rune and combining-mark
// boundaries.
func TruncateCornerLabel(text string) string {
	if len(text) <= maxCornerLabelRunes {
		return text
	}
	baseRunes := 0
	totalRunes := 0
	i := 0
	const maxScannedRunes = maxCornerLabelRunes * 2
	for i < len(text) && baseRunes < maxCornerLabelRunes && totalRunes < maxScannedRunes {
		r, sz := utf8.DecodeRuneInString(text[i:])
		if sz == 0 {
			break
		}
		i += sz
		totalRunes++
		if !isClusterContinuation(r) {
			baseRunes++
		}
	}
	if i >= len(text) {
		return text
	}
	// Include trailing combining marks / variation selectors attached to the
	// last kept base rune without unbounded scanning.
	extra := 0
	for i < len(text) && extra < 8 {
		r, sz := utf8.DecodeRuneInString(text[i:])
		if sz == 0 || !isClusterContinuation(r) {
			break
		}
		i += sz
		extra++
	}
	// Trim any dangling ZWJ so we do not emit a broken joiner before ellipsis.
	for i > 0 {
		r, sz := utf8.DecodeLastRuneInString(text[:i])
		if r == '\u200D' {
			i -= sz
			continue
		}
		break
	}
	if i >= len(text) {
		return text
	}
	return text[:i] + "…"
}

func isClusterContinuation(r rune) bool {
	if r == '\u200D' || (r >= 0xFE00 && r <= 0xFE0F) || (r >= 0xE0100 && r <= 0xE01EF) {
		return true
	}
	return unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Mc, r) || unicode.Is(unicode.Me, r)
}

func smoothstep64(edge0, edge1, x float64) float32 {
	return float32(kernelbase.Smoothstep64(edge0, edge1, x))
}

func smoothstep(edge0, edge1, x float32) float32 {
	return kernelbase.Smoothstep32(edge0, edge1, x)
}

func dividerX(shown, width float32, rtl bool) float32 {
	if !isFinite32(width) || width <= 0 {
		return 0
	}
	s := clamp01(shown)
	if rtl {
		return (1 - s) * width
	}
	return s * width
}

func positionFromX(x float64, width float32, rtl bool) float64 {
	if !isFinite32(width) || width <= 0 || !isFinite64(x) {
		return defaultPosition
	}
	frac := x / float64(width)
	if rtl {
		frac = 1 - frac
	}
	return clampPosition(frac)
}

// clampFlickVelocity bounds release velocity below the critically damped
// overshoot threshold (w * dist) so flicking into 0 or 1 preserves wrist
// momentum while settling monotonically without hidden clamping bounce.
func clampFlickVelocity(vPos, dist float32, springDuration time.Duration) float32 {
	if !isFinite32(vPos) || !isFinite32(dist) || dist <= 0 || springDuration <= 0 {
		return 0
	}
	w := 2 * math.Pi / springDuration.Seconds()
	limit := min(12.0, w*float64(dist)*0.92)
	if !isFinite64(limit) || limit <= 0 {
		return 0
	}
	lim := float32(limit)
	if vPos > lim {
		return lim
	}
	if vPos < -lim {
		return -lim
	}
	return vPos
}

func atEdge(shown float32) bool {
	s := clamp01(shown)
	return s <= settledEpsilon || s >= 1-settledEpsilon
}

func edgeProximity(shown float32) float32 {
	s := clamp01(shown)
	d := min(s, 1-s)
	return 1 - smoothstep(0, edgeSnapMargin, d)
}

// stepPosition applies delta to cur in full float64 precision, clamping to
// [0, 1] and snapping residual IEEE-754 endpoint drift without truncating fine
// caller step sizes or existing caller precision.
func stepPosition(cur, delta float64) float64 {
	c := clampPosition(cur)
	if math.IsNaN(delta) {
		return c
	}
	next := clampPosition(c + delta)
	eps := min(1e-12, math.Abs(delta)*1e-3)
	if next <= eps {
		return 0
	}
	if 1-next <= eps {
		return 1
	}
	return next
}
