package scrollprogress

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
)

// Position selects which container edge Bar attaches to.
type Position uint8

const (
	// Top attaches Bar horizontally along the container's top inner edge (default).
	Top Position = iota
	// Bottom attaches Bar horizontally along the container's bottom inner edge.
	Bottom
	// Right attaches Bar vertically along the container's right inner edge.
	Right
	// Left attaches Bar vertically along the container's left inner edge.
	Left
)

func (p Position) vertical() bool {
	return p == Right || p == Left
}

const (
	// DefaultBarThickness is the default resting Bar thickness in DIPs.
	DefaultBarThickness float32 = 2
	// DefaultRingSize is the default Ring outer diameter in DIPs.
	DefaultRingSize float32 = 22
	// DefaultRingStroke is the default Ring stroke width in DIPs.
	DefaultRingStroke float32 = 1.75
)

const (
	minBarThickness     float32 = 1
	maxBarThickness     float32 = 8
	barScrubHitSize     float32 = 10
	barScrubMinExpanded float32 = 4
	minRingSize         float32 = 14
	maxRingSize         float32 = 64
	minRingStroke       float32 = 1
	defaultRingInset    float32 = 14
	minRingInset        float32 = 4
	maxRingInset        float32 = 64
)

// BarOptions configures an edge-attached scroll progress hairline.
//
// When HasProgress is true, or when Scroll is nil, Progress supplies the
// fraction directly (non-finite values map to 0; values clamp to [0, 1]).
// Otherwise Scroll.Y / Scroll.MaxY is read and clamped to [0, 1], with
// non-scrollable states (MaxY <= 0 or non-finite) resolving immediately to 0.
//
// Zero values attach a passive 2 DIP monochrome hairline to the Top edge using
// the active theme's primary ink (tok.Text.Primary) with critically damped
// spring smoothing enabled. Position accepts Top, Bottom, Right, or Left;
// Right and Left render vertical hairlines filling from top to bottom.
// Thickness defaults to DefaultBarThickness (2 DIP) and clamps to [1, 8] DIP.
// TrackColor is only painted while a scrub-enabled bar is hovered, actively
// scrubbed, or finishing its hover fade-out transition; passive and settled
// resting bars never paint a track. Empty Label falls back to a localized
// accessible name.
//
// Set Scrub to enable a subtle 10 DIP edge hit target that expands smoothly on
// hover and lets primary pointer clicks or drags seek without stealing keyboard
// focus. When HasProgress is false and both Scroll and OnSeek are non-nil,
// scrubbing updates Scroll.Y directly and also invokes OnSeek(fraction). When
// HasProgress is true, Scrub requires a non-nil OnSeek (with HasProgress true
// and OnSeek nil, Scrub has no seek target and stays passive). Set NoSpring to
// snap directly to the current scroll ratio without spring damping.
type BarOptions struct {
	Scroll       *ui.ScrollState
	Progress     float32
	HasProgress  bool
	Position     Position
	Thickness    float32
	Color        ui.Color
	TrackColor   ui.Color
	Label        string
	Scrub        bool
	OnSeek       func(float32)
	Disabled     bool
	NoSpring     bool
	ReduceMotion bool
}

// RingOptions configures a compact hollow circular scroll progress indicator.
//
// Data source rules match BarOptions: HasProgress or a nil Scroll reads
// Progress directly; otherwise Scroll.Y / Scroll.MaxY is read and clamped to
// [0, 1].
//
// Zero values render a 22 DIP hollow circle with a 1.75 DIP stroke (Size clamps
// to [14, 64] DIP; StrokeWidth clamps to [1, Size*0.25] DIP). Empty Label falls
// back to a localized accessible name. When OnClick is nil, Ring renders as a
// passive, non-focusable, pointer pass-through indicator (ui.RoleProgress) and
// Tooltip is ignored. When OnClick is non-nil, Ring renders as a native
// focusable circular button (ui.RoleButton) supporting pointer clicks, keyboard
// activation (Enter/Space), and optional Tooltip while keeping the same minimal
// hollow appearance at rest.
type RingOptions struct {
	Scroll       *ui.ScrollState
	Progress     float32
	HasProgress  bool
	Size         float32
	StrokeWidth  float32
	Color        ui.Color
	TrackColor   ui.Color
	Label        string
	Tooltip      string
	OnClick      func()
	Disabled     bool
	NoSpring     bool
	ReduceMotion bool
}

// ScrollOptions configures the composable Scroll container wrapper.
//
// Zero values render a clipped scrollable container bound to the supplied
// *ui.ScrollState with MyGo's native vertical scrollbar intact and a default
// Top Bar. Set HideScrollbar to hide MyGo's native vertical scrollbar while
// keeping wheel, trackpad, keyboard, and programmatic scrolling active.
//
// Set NoBar to omit Bar, or ShowRing to mount a compact Ring inset inside the
// top-trailing corner (top-right in LTR, top-left in RTL). RingInset defaults
// to 14 DIP when non-positive or non-finite (keeping the default corner Ring
// clear of a 10 DIP Scrub edge strip) and clamps to [4, 64] DIP; smaller
// custom insets (4..9 DIP) can overlap a Scrub strip. Bar and Ring inherit
// scroll unless overridden via their own Scroll or HasProgress fields; setting
// NoSpring or ReduceMotion on ScrollOptions applies to both indicators (logical
// OR with each child's flag).
type ScrollOptions struct {
	HideScrollbar bool
	NoBar         bool
	Bar           BarOptions
	ShowRing      bool
	Ring          RingOptions
	RingInset     float32
	NoSpring      bool
	ReduceMotion  bool
}

func resolveSource(scroll *ui.ScrollState, progress float32, hasProgress bool) (fraction float32, scrollable bool) {
	if hasProgress || scroll == nil {
		return clamp01(progress), true
	}
	y := float64(scroll.Y)
	maxY := float64(scroll.MaxY)
	if math.IsNaN(y) || math.IsInf(y, 0) || math.IsNaN(maxY) || math.IsInf(maxY, 0) || maxY <= 0 {
		return 0, false
	}
	if y <= 0 {
		return 0, true
	}
	if y >= maxY {
		return 1, true
	}
	return clamp01(float32(y / maxY)), true
}

func clamp01(v float32) float32 {
	if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) || v <= 0 {
		return 0
	}
	if v >= 1 {
		return 1
	}
	return v
}

func finiteClamped(v, fallback, lo, hi float32) float32 {
	if v <= 0 || math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
		v = fallback
	}
	return min(max(v, lo), hi)
}

func resolveLabel(c *ui.Context, explicit string) string {
	if explicit != "" {
		return explicit
	}
	return i18n.Text(c, "scrollProgressLabel", nil)
}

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

func formatPercent(v float32) string {
	pct := int(math.Round(float64(clamp01(v)) * 100))
	return percentLabels[pct]
}
