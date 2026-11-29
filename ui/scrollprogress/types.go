package scrollprogress

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
)

// Position selects which container edge Bar attaches to.
type Position uint8

const (
	// Top attaches Bar flush along the container's top inner edge (default).
	Top Position = iota
	// Bottom attaches Bar flush along the container's bottom inner edge.
	Bottom
)

const (
	// DefaultBarThickness is the default Bar line height in DIPs.
	DefaultBarThickness float32 = 2
	// DefaultRingSize is the default Ring outer diameter in DIPs.
	DefaultRingSize float32 = 30
	// DefaultRingStroke is the default Ring stroke width in DIPs.
	DefaultRingStroke float32 = 2
)

const (
	minBarThickness float32 = 1
	maxBarThickness float32 = 8
	minRingSize     float32 = 16
	maxRingSize     float32 = 64
	minRingStroke   float32 = 1
)

// BarOptions configures an edge-attached scroll progress hairline.
//
// When HasProgress is true, or when Scroll is nil, Progress supplies the
// fraction directly (non-finite values map to 0; values clamp to [0, 1]).
// Otherwise Scroll.Y / Scroll.MaxY is read and clamped to [0, 1], with
// non-scrollable states (MaxY <= 0 or non-finite) resolving immediately to 0.
//
// Zero values attach a 2 DIP monochrome hairline to the Top edge using the
// active theme's primary ink (tok.Text.Primary) with critically damped spring
// smoothing enabled. Set NoSpring to snap directly to the current scroll ratio
// without spring damping.
type BarOptions struct {
	Scroll       *ui.ScrollState
	Progress     float32
	HasProgress  bool
	Position     Position
	Thickness    float32
	Color        ui.Color
	Label        string
	NoSpring     bool
	ReduceMotion bool
}

// RingOptions configures a compact hollow circular scroll progress indicator.
//
// Data source rules match BarOptions: HasProgress or a nil Scroll reads
// Progress directly; otherwise Scroll.Y / Scroll.MaxY is read and clamped to
// [0, 1].
//
// When OnClick is nil, Ring renders as a passive, non-focusable, pointer
// pass-through indicator (ui.RoleProgress). When OnClick is non-nil, Ring
// renders as a native focusable circular button (ui.RoleButton) supporting
// pointer clicks and keyboard activation (Enter/Space) while keeping the same
// minimal hollow appearance at rest.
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

func resolveSource(scroll *ui.ScrollState, progress float32, hasProgress bool) (fraction float32, scrollable bool) {
	if hasProgress || scroll == nil {
		return clamp01(progress), true
	}
	y := float64(scroll.Y)
	maxY := float64(scroll.MaxY)
	if math.IsNaN(y) || math.IsInf(y, 0) || math.IsNaN(maxY) || math.IsInf(maxY, 0) || maxY <= 0 {
		return 0, false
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

func formatPercent(v float32) string {
	pct := int(math.Round(float64(clamp01(v)) * 100))
	return fmt.Sprintf("%d%%", pct)
}
