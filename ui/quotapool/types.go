package quotapool

import (
	"math"

	"github.com/egoist/mygo/ui"
)

// Variant selects the visual presentation of a compact quota pool indicator.
type Variant uint8

const (
	// VariantSubmergedLogo (default) centers the provider mark inside a full
	// 360-degree ring and splits the mark into dual-tone wet/dry colors along
	// the live liquid wave contour.
	VariantSubmergedLogo Variant = iota
	// VariantCornerBadge places the provider mark in an upper-right badge carved
	// out of the outer ring arc and optionally renders the primary remaining
	// percentage in the pool center (disable with HidePercent).
	VariantCornerBadge
)

// DisplayMode selects whether [DetailCard] window rows plot consumed quota or
// remaining quota. The zero value and any unrecognized value default to
// [DisplayUsed], showing consumed percentage and bar length while compact pool
// indicators always represent remaining water. Hosts should persist the user's
// chosen mode locally after [DetailCardOptions.OnDisplayModeChange] or
// [RailOptions.OnDisplayModeChange] fires so the preference survives popover
// reopen and restart.
type DisplayMode uint8

const (
	// DisplayUsed (default) renders each detail window as consumed percentage
	// (100 - Remaining), with the cycle elapsed marker positioned at Elapsed.
	DisplayUsed DisplayMode = iota
	// DisplayRemaining renders each detail window as remaining percentage
	// (Remaining), with the cycle elapsed marker positioned at 100 - Elapsed so
	// a bar shorter than the marker indicates faster-than-pace consumption.
	DisplayRemaining
)

const (
	// DefaultSize is the standard 36-DIP pool indicator diameter sized for a
	// 52-DIP workbench navigation rail.
	DefaultSize float32 = 36
	// DefaultRailWidth matches the 52-DIP navigation rail width of ShellLayout.
	DefaultRailWidth float32 = 52
	// DefaultWarnAt is the default remaining percentage threshold (25%) at or
	// below which a pool or ring switches to amber warning tone.
	DefaultWarnAt float64 = 25
	// DefaultDangerAt is the default remaining percentage threshold (10%) at or
	// below which a pool or ring switches to alert red tone.
	DefaultDangerAt float64 = 10
)

// Window describes a single quota window rendered inside the anchored detail
// card using compact ReadingRow-04 capacity bars. Remaining is expressed on a
// 0..100 remaining-capacity scale. When Elapsed is non-nil (0..100), a cycle
// elapsed reference marker is painted on the capacity track.
//
// Provide unique, stable IDs for windows within a group so native transitions
// stay bound across reorders; empty or duplicate IDs degrade safely to distinct
// internal keys. WarnAt and DangerAt default to the owning Pool thresholds
// (or DefaultWarnAt / DefaultDangerAt) when <= 0 or non-finite.
type Window struct {
	ID         string
	Label      string
	Remaining  float64
	Unknown    bool
	ValueText  string
	ValueLabel string
	Elapsed    *float64
	Detail     string
	Meta       string
	Color      ui.Color
	WarnAt     float64
	DangerAt   float64
}

// Group groups related quota windows inside the detail card, such as a primary
// subscription pool alongside a secondary model bucket. When only one untitled
// group exists, its heading is omitted. Provide unique, stable IDs when reordering groups;
// empty or duplicate IDs degrade safely to distinct internal keys.
type Group struct {
	ID       string
	Title    string
	Subtitle string
	Windows  []Window
}

// Pool describes one subscription quota pool item rendered as a compact water
// pool and inspected through its detail card. Primary is the remaining
// percentage (0..100) of the most immediate usable window; Secondary is the
// optional remaining percentage (0..100) of the next longer cycle window when
// HasSecondary is true. Zero Color uses the quiet neutral smoked-glass palette
// above WarnAt, warm amber at or below WarnAt, and coral red at or below
// DangerAt; a non-transparent Color overrides the healthy fill tint. WarnAt and
// DangerAt default to DefaultWarnAt (25) and DefaultDangerAt (10) when <= 0 or
// non-finite.
//
// Provide a unique, stable ID for every Pool in a Rail so programmatic
// selection ([RailState.Open]) and animation state stay attached across updates
// and reorders; empty or duplicate IDs degrade safely without panicking.
//
// Set Refreshing while the host is fetching fresh quota telemetry for this
// pool; DetailCard displays a spinner and subtle top sweep while true and
// stops animating immediately once cleared.
type Pool struct {
	ID               string
	Label            string
	Account          string
	Updated          string
	Icon             *ui.SVG
	Badge            string
	Primary          float64
	PrimaryUnknown   bool
	HasSecondary     bool
	Secondary        float64
	SecondaryUnknown bool
	WarnAt           float64
	DangerAt         float64
	Color            ui.Color
	SecondaryColor   ui.Color
	Active           bool
	Refreshing       bool
	Disabled         bool
	Groups           []Group
}

// IndicatorOptions configures a standalone [Indicator] pool widget.
type IndicatorOptions struct {
	Variant      Variant
	Size         float32
	HidePercent  bool
	Selected     bool
	Interactive  bool
	ReduceMotion bool
	Label        string
	OnClick      func()
}

// DetailCardOptions configures a standalone or popover-hosted [DetailCard].
// DisplayMode defaults to [DisplayUsed]; set OnDisplayModeChange to render the
// interactive mode tag in the card header. DetailCard does not store the active
// mode internally: hosts should persist the next mode delivered to
// OnDisplayModeChange locally (alongside any pool visibility preferences) and
// pass it back through DisplayMode across reopens rather than resetting it.
type DetailCardOptions struct {
	Width               float32
	MaxHeight           float32
	ShowClose           bool
	ReduceMotion        bool
	DisplayMode         DisplayMode
	OnDisplayModeChange func(DisplayMode)
	OnClose             func()
	OnRefresh           func()
	RenderFooter        func(c *ui.Context, pool Pool)
}

// RailOptions configures a vertical [Rail] of subscription quota pools and its
// anchored detail popover. Click to open a card, then hover over another pool
// to switch immediately. OpenOnHover also allows the first card to open on hover.
// OnRefresh fires when a card first opens interactively, on a direct click
// switch, or when the user activates the card's refresh control. A hover
// switch refreshes only after the card stays open for a short delay.
// DisplayMode and OnDisplayModeChange forward to the anchored [DetailCard].
// Hosts should persist the selected DisplayMode (and any optional pool
// visibility or bucket-splitting switches) locally so reopening a popover keeps
// the user's preference.
type RailOptions struct {
	Variant             Variant
	HidePercent         bool
	Width               float32
	PoolSize            float32
	Gap                 float32
	AlignBottom         bool
	OpenOnHover         bool
	CardWidth           float32
	CardMaxHeight       float32
	DisplayMode         DisplayMode
	Disabled            bool
	ReduceMotion        bool
	Label               string
	OnDisplayModeChange func(DisplayMode)
	OnOpenChange        func(id string, pinned bool)
	OnRefresh           func(pool Pool)
	RenderCardFooter    func(c *ui.Context, pool Pool)
}

func isFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func clampPercent(v float64) float64 {
	if !isFinite(v) || v <= 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}

func resolveThresholds(warnAt, dangerAt float64) (float64, float64) {
	warn := DefaultWarnAt
	if isFinite(warnAt) && warnAt > 0 && warnAt <= 100 {
		warn = warnAt
	}
	danger := DefaultDangerAt
	if isFinite(dangerAt) && dangerAt > 0 && dangerAt <= 100 {
		danger = dangerAt
	}
	if danger > warn {
		danger = warn
	}
	return warn, danger
}

func clampSize(size float32) float32 {
	if size <= 0 || math.IsNaN(float64(size)) || math.IsInf(float64(size), 0) {
		return DefaultSize
	}
	return min(max(size, 24), 96)
}
