package quotapool

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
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
// card using compact capacity bars. Remaining is expressed on a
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
	Color      s.Color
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
	Color            s.Color
	SecondaryColor   s.Color
	Active           bool
	Refreshing       bool
	Disabled         bool
	Groups           []Group
}

// IndicatorOptions configures a standalone [Indicator] pool widget.
// Non-nil Func fields override the corresponding static options.
type IndicatorOptions struct {
	Variant          Variant
	VariantFunc      func() Variant
	Size             float32
	SizeFunc         func() float32
	HidePercent      bool
	HidePercentFunc  func() bool
	Selected         bool
	SelectedFunc     func() bool
	Interactive      bool
	InteractiveFunc  func() bool
	Disabled         bool
	DisabledFunc     func() bool
	ReduceMotion     bool
	ReduceMotionFunc func() bool
	Label            string
	LabelFunc        func() string
	OnClick          func()
	OnClickFunc      func() func()
}

// DetailCardOptions configures a standalone or popover-hosted [DetailCard].
// DisplayMode defaults to [DisplayUsed]; set OnDisplayModeChange to render the
// interactive mode tag in the card header. DetailCard does not store the active
// mode internally: hosts should persist the next mode delivered to
// OnDisplayModeChange locally (alongside any pool visibility preferences) and
// pass it back through DisplayMode across reopens.
// Non-nil Func fields override the corresponding static options.
type DetailCardOptions struct {
	Width                   float32
	WidthFunc               func() float32
	MaxHeight               float32
	MaxHeightFunc           func() float32
	ShowClose               bool
	ShowCloseFunc           func() bool
	ReduceMotion            bool
	ReduceMotionFunc        func() bool
	DisplayMode             DisplayMode
	DisplayModeFunc         func() DisplayMode
	OnDisplayModeChange     func(DisplayMode)
	OnDisplayModeChangeFunc func() func(DisplayMode)
	OnClose                 func()
	OnCloseFunc             func() func()
	OnRefresh               func()
	OnRefreshFunc           func() func()
	// RenderFooter builds once per pool ID and builder. Bind display values
	// with pool.Get and read pool.Peek in event handlers. Each read returns
	// an independent snapshot. The reader returns a zero Pool after unmount.
	RenderFooter func(pool ui.Reader[Pool])
	// RenderFooterFunc supplies the builder reactively. Each new delivery
	// replaces the footer, including when the builder becomes nil. Read
	// changing quota values inside bindings in the returned builder.
	RenderFooterFunc func() func(pool ui.Reader[Pool])
}

// RailOptions configures a scrollable [Rail] of subscription quota pools and its
// anchored detail popover. Click to open a card, then hover over another pool
// to switch immediately. OpenOnHover also allows the first card to open on hover.
// OnRefresh fires when a card first opens interactively, on a direct click
// switch, or when the user activates the card's refresh control. A hover
// switch refreshes only after the card stays open for a short delay.
// DisplayMode and OnDisplayModeChange forward to the anchored [DetailCard].
// Hosts should persist the selected DisplayMode (and any optional pool
// visibility or bucket-splitting switches) locally so reopening a popover keeps
// the user's preference.
// Non-nil Func fields override the corresponding static options.
type RailOptions struct {
	// StateFunc overrides the state argument. A nil result uses local state.
	StateFunc func() *RailState
	// Horizontal lays out a row, using Width as the rail thickness and
	// AlignBottom to align items to the logical end.
	Horizontal              bool
	HorizontalFunc          func() bool
	Variant                 Variant
	VariantFunc             func() Variant
	HidePercent             bool
	HidePercentFunc         func() bool
	Width                   float32
	WidthFunc               func() float32
	PoolSize                float32
	PoolSizeFunc            func() float32
	Gap                     float32
	GapFunc                 func() float32
	AlignBottom             bool
	AlignBottomFunc         func() bool
	OpenOnHover             bool
	OpenOnHoverFunc         func() bool
	CardWidth               float32
	CardWidthFunc           func() float32
	CardMaxHeight           float32
	CardMaxHeightFunc       func() float32
	DisplayMode             DisplayMode
	DisplayModeFunc         func() DisplayMode
	Disabled                bool
	DisabledFunc            func() bool
	ReduceMotion            bool
	ReduceMotionFunc        func() bool
	Label                   string
	LabelFunc               func() string
	OnDisplayModeChange     func(DisplayMode)
	OnDisplayModeChangeFunc func() func(DisplayMode)
	OnOpenChange            func(id string, pinned bool)
	OnOpenChangeFunc        func() func(id string, pinned bool)
	OnRefresh               func(pool Pool)
	OnRefreshFunc           func() func(pool Pool)
	// RenderCardFooter follows [DetailCardOptions.RenderFooter]. Use pool.Get
	// in bindings and pool.Peek in event handlers for the current selection.
	// Each read returns an independent snapshot for the mounted footer.
	RenderCardFooter func(pool ui.Reader[Pool])
	// RenderCardFooterFunc supplies a replacement builder or nil to remove
	// the footer, as in [DetailCardOptions.RenderFooterFunc].
	RenderCardFooterFunc func() func(pool ui.Reader[Pool])
}

func toCoreRect(r ui.Rect) metercore.Rect {
	return metercore.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H}
}

func fromCoreRect(r metercore.Rect) ui.Rect {
	return ui.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H}
}
