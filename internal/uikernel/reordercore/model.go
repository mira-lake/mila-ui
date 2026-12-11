package reordercore

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

// Layout and interaction defaults shared by vertical reorderable lists.
const (
	// TrayPad is the default card-surface container padding in DIP.
	TrayPad float32 = 6
	// RowGap is the default card-surface vertical gap between rows in DIP.
	RowGap float32 = 8
	// RowMinHeight is the default resting row height in DIP.
	RowMinHeight float32 = 56
	// CompactRowMinHeight is the compact single-line row height in DIP.
	CompactRowMinHeight float32 = 40
	// GroupHeaderMinHeight is the fallback group header height in DIP.
	GroupHeaderMinHeight float32 = 34
	// GripSize is the default leading drag-grip target size in DIP.
	GripSize float32 = 40
	// NarrowGripSize is the drag-grip target size in narrow containers in DIP.
	NarrowGripSize float32 = 36
	// CompactGripSize is the drag-grip target size in compact lists in DIP.
	CompactGripSize float32 = 32
	// DragThreshold is the vertical pointer travel in DIP required to lift a row.
	DragThreshold float32 = 4
	// MaxReleaseVelocity caps release velocity in DIP/s for spring settlement.
	MaxReleaseVelocity float32 = 1800

	// NarrowEnterWidth is the container width threshold in DIP below which narrow
	// row layout activates.
	NarrowEnterWidth float32 = 440
	// NarrowExitWidth is the container width threshold in DIP above which narrow
	// row layout deactivates, providing hysteresis against width oscillation.
	NarrowExitWidth float32 = 468
)

// SurfaceKind identifies the visual framing mode used to resolve vertical
// container padding and inter-row gap metrics.
type SurfaceKind uint8

// SurfaceKind values.
const (
	SurfaceCards SurfaceKind = iota
	SurfaceInset
	SurfaceFlush
)

// KeyMoveDir identifies a keyboard reorder command issued from a focused grip.
type KeyMoveDir uint8

// KeyMoveDir values.
const (
	KeyMoveNone KeyMoveDir = iota
	KeyMoveUp
	KeyMoveDown
	KeyMoveHome
	KeyMoveEnd
)

// Rect is a plain scalar rectangle in logical DIP coordinates.
type Rect struct {
	X float32
	Y float32
	W float32
	H float32
}

// ItemMeta describes the engine-independent identity and lock state of one row.
type ItemMeta struct {
	ID       string
	Disabled bool
}

// ItemList provides read-only indexed access to a sequence of items without
// copying host slices.
type ItemList interface {
	Len() int
	ItemMeta(i int) ItemMeta
}

// GroupMeta describes the engine-independent identity and policy metadata of
// one group in a grouped reorderable list.
type GroupMeta struct {
	ID             string
	Title          string
	ItemCount      int
	RejectIncoming bool
	Collapsed      bool
}

// GroupList provides read-only indexed access to host-owned groups and their
// items without copying host slices.
type GroupList interface {
	GroupCount() int
	GroupMeta(groupIdx int) GroupMeta
	GroupItemMeta(groupIdx, itemIdx int) ItemMeta
}

// Move describes a validated or candidate single-item index move within a flat
// row sequence.
type Move struct {
	ID   string
	From int
	To   int
}

// GroupMove describes a validated or candidate single-item transfer within or
// across groups.
type GroupMove struct {
	ID        string
	FromGroup string
	ToGroup   string
	From      int
	To        int
}

// RowSlot records the logical resting geometry and optional pre-move ordinal
// for one visible row during a drag or keyboard move.
type RowSlot struct {
	ID      string
	X       float32
	Y       float32
	W       float32
	H       float32
	Ordinal int
}

// SettlePose tracks the multi-frame FLIP residual and spring state for one
// settling row.
type SettlePose struct {
	Residual  float32
	Velocity  float32
	FromOrd   int
	Primary   bool
	Declined  bool
	NeedBreak bool
	Seeded    bool
}

// SourceSample captures one frame's pointer drag and press state for a single
// grip or row body surface.
type SourceSample struct {
	DX          float32
	DY          float32
	EndVelY     float32
	Dragging    bool
	Pressed     bool
	SysCanceled bool
	Ended       bool
	Clicked     bool
}

// Held reports whether the pointer source is currently pressed or dragging.
func (s SourceSample) Held() bool {
	return s.Dragging || s.Pressed
}

// RowSample bundles the polled grip and optional row-surface input samples for
// one row in the current frame.
type RowSample struct {
	Grip    SourceSample
	Surface SourceSample
}

// NarrowLayout tracks narrow-container hysteresis across frames so width
// jitter near the breakpoint does not flap row layout.
type NarrowLayout struct {
	Measured bool
	Narrow   bool
}

// Update advances narrow-layout hysteresis using measured container width
// layoutWidth and fallback viewport width fallbackWidth. It returns the active
// narrow state and whether the caller should request a follow-up layout frame
// because layoutWidth was not yet measured.
func (n *NarrowLayout) Update(layoutWidth, fallbackWidth float32) (narrow, needLayoutFrame bool) {
	if n == nil {
		return false, false
	}
	availW := layoutWidth
	if !isFinite32(availW) || availW <= 0 {
		availW = 0
		if isFinite32(fallbackWidth) && fallbackWidth > 32 {
			availW = fallbackWidth - 32
		}
		if !n.Measured {
			n.Measured = true
			needLayoutFrame = true
		}
	} else {
		n.Measured = true
	}
	if availW > 0 {
		if n.Narrow {
			if availW > NarrowExitWidth {
				n.Narrow = false
			}
		} else if availW < NarrowEnterWidth {
			n.Narrow = true
		}
	}
	return n.Narrow, needLayoutFrame
}

// MoveSlice returns a shallow copy of items with the element at from removed
// and inserted at to. Out-of-range or equal indices return a shallow copy
// unchanged.
func MoveSlice[T any](items []T, from, to int) []T {
	out := slices.Clone(items)
	if from < 0 || from >= len(out) || to < 0 || to >= len(out) || from == to {
		return out
	}
	moved := out[from]
	if from < to {
		copy(out[from:to], out[from+1:to+1])
	} else {
		copy(out[to+1:from+1], out[to:from])
	}
	out[to] = moved
	return out
}

// SurfaceMetrics returns the vertical top padding and inter-row gap in DIP for
// surface.
func SurfaceMetrics(surface SurfaceKind) (topPad, gap float32) {
	if surface == SurfaceInset || surface == SurfaceFlush {
		return 0, 0
	}
	return TrayPad, RowGap
}

// FallbackRowHeight returns the estimated row height in DIP used when measured
// layout bounds are unavailable.
func FallbackRowHeight(compact, header bool) float32 {
	if header {
		return GroupHeaderMinHeight
	}
	if compact {
		return CompactRowMinHeight
	}
	return RowMinHeight
}

// RowSizing returns the minimum row height and grip target size in DIP for the
// given compact and narrow flags.
func RowSizing(compact, narrow bool) (minRowHeight, gripSize float32) {
	minRowHeight = RowMinHeight
	if compact {
		minRowHeight = CompactRowMinHeight
	}
	gripSize = GripSize
	if narrow {
		gripSize = NarrowGripSize
	}
	if compact {
		gripSize = CompactGripSize
	}
	return minRowHeight, gripSize
}

var ordinals = func() (table [100]string) {
	for i := 1; i < len(table); i++ {
		table[i] = fmt.Sprintf("%02d", i)
	}
	return table
}()

// FormatOrdinal formats a 1-based row position as a zero-padded two-digit
// label up to 99 and a decimal integer thereafter. Non-positive positions clamp
// to "01".
func FormatOrdinal(pos int) string {
	if pos < 100 {
		return ordinals[max(1, pos)]
	}
	return strconv.Itoa(pos)
}

// SanitizeRowKey escapes percent and NUL bytes in s so arbitrary host IDs can
// be safely embedded into keyed UI paths without collisions.
func SanitizeRowKey(s string) string {
	if !strings.ContainsRune(s, 0) && !strings.ContainsRune(s, '%') {
		return s
	}
	s = strings.ReplaceAll(s, "%", "%25")
	return strings.ReplaceAll(s, "\x00", "%00")
}

// ClampVelocity limits drag release velocity v to [-maxAbs, maxAbs]. NaN
// normalizes to 0; ±Inf clamps to ±maxAbs when maxAbs is finite and positive.
// A non-positive or NaN bound returns 0, and a +Inf bound preserves finite v.
func ClampVelocity(v, maxAbs float32) float32 {
	if math.IsNaN(float64(v)) || math.IsNaN(float64(maxAbs)) || maxAbs <= 0 {
		return 0
	}
	if v > maxAbs {
		return maxAbs
	}
	if v < -maxAbs {
		return -maxAbs
	}
	return v
}

// FinitePositive reports whether v is finite and strictly greater than zero.
func FinitePositive(v float32) bool {
	return v > 0 && isFinite32(v)
}

func abs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func isFinite32(v float32) bool {
	f := float64(v)
	return !math.IsNaN(f) && !math.IsInf(f, 0)
}

func isFiniteRect(r Rect) bool {
	return isFinite32(r.X) && isFinite32(r.Y) && isFinite32(r.W) && isFinite32(r.H)
}

func finiteOrZero(v float32) float32 {
	if !isFinite32(v) {
		return 0
	}
	return v
}
