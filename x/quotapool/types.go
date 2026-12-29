package quotapool

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/ui/prop"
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
	// DefaultRailWidth matches the 52-DIP navigation rail width of x/shell.Layout.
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
// internal keys. Non-positive or non-finite thresholds inherit the corresponding
// Pool value. The Pool normalization rules then apply, so a finite value
// above 100 uses the default without inheriting.
type Window struct {
	// ID uniquely identifies the window within its group to preserve transitions across reorders.
	ID string
	// Label is the display name of the quota window.
	Label string
	// Remaining is the remaining quota percentage on a 0..100 scale.
	Remaining float64
	// Unknown marks the remaining quota observation as missing rather than depleted.
	Unknown bool
	// ValueText is optional host-formatted primary value text overriding the default percentage formatting.
	ValueText string
	// ValueLabel is an optional muted qualifier displayed alongside ValueText.
	ValueLabel string
	// Elapsed optionally supplies a 0..100 cycle elapsed percentage rendered as a reference mark; nil omits it.
	Elapsed *float64
	// ResetsAt is the absolute reset time. A zero value means no record.
	// The countdown never changes Remaining or requests a refresh.
	ResetsAt time.Time
	// Detail is an optional inline note following the window label.
	Detail string
	// Meta is an optional trailing inline note following Detail.
	Meta string
	// Color optionally overrides the healthy fill tint; a transparent color uses the pool's semantic tone.
	Color s.Color
	// WarnAt sets the remaining percentage threshold at or below which warning tone applies (see Window).
	WarnAt float64
	// DangerAt sets the remaining percentage threshold at or below which danger tone applies (see Window).
	DangerAt float64
}

// Group groups related quota windows inside the detail card, such as a primary
// subscription pool alongside a secondary model bucket. When only one untitled
// group exists, its heading is omitted. Provide unique, stable IDs when reordering groups;
// empty or duplicate IDs degrade safely to distinct internal keys.
type Group struct {
	// ID uniquely identifies the group within its pool to keep row state stable across reorders.
	ID string
	// Title is the optional section heading displayed above Windows.
	Title string
	// Subtitle is optional secondary caption text displayed alongside Title.
	Subtitle string
	// Windows lists the quota windows rendered within this group.
	Windows []Window
}

// Pool describes one subscription quota pool item rendered as a compact water
// pool and inspected through its detail card. Primary is the remaining
// percentage (0..100) of the most immediate usable window; Secondary is the
// optional remaining percentage (0..100) of the next longer cycle window when
// HasSecondary is true. Zero Color uses the quiet neutral smoked-glass palette
// above WarnAt, warm amber at or below WarnAt, and coral red at or below
// DangerAt; a non-transparent Color overrides the healthy fill tint. WarnAt and
// DangerAt accept finite values in (0, 100]. Other values use DefaultWarnAt
// (25) and DefaultDangerAt (10), respectively. The final danger threshold
// is capped at the warning threshold.
//
// Provide a unique, stable ID for every Pool in a Rail so programmatic
// selection ([RailState.Open]) and animation state stay attached across updates
// and reorders; empty or duplicate IDs degrade safely without panicking.
//
// Set Refreshing while the host is fetching fresh quota telemetry for this
// pool; DetailCard displays a spinner and subtle top sweep while true and
// stops animating immediately once cleared. While Refreshing is true,
// further refresh requests for this pool are suppressed.
type Pool struct {
	// ID uniquely identifies the pool across rail updates and programmatic selection.
	ID string
	// Label is the primary display name for the pool and its detail card header.
	Label string
	// Account is an optional account or plan subtitle shown in the detail card header.
	Account string
	// Updated is an optional caller-formatted last-updated caption shown in the detail card.
	Updated string
	// Icon supplies the brand or service SVG rendered inside the pool indicator and card header.
	Icon *ui.SVG
	// Badge supplies short badge text shown on indicators in both VariantSubmergedLogo and VariantCornerBadge layouts, as well as the DetailCard header and accessible label.
	Badge string
	// Primary is the remaining percentage (0..100) for the primary liquid level.
	Primary float64
	// PrimaryUnknown marks Primary as unavailable rather than zero.
	PrimaryUnknown bool
	// HasSecondary reports whether the pool includes a secondary outer cycle ring reading.
	HasSecondary bool
	// Secondary is the remaining percentage (0..100) for the outer cycle ring when HasSecondary is true.
	Secondary float64
	// SecondaryUnknown marks Secondary as unavailable when HasSecondary is true.
	SecondaryUnknown bool
	// WarnAt sets the remaining percentage threshold for warning tone (see Pool).
	WarnAt float64
	// DangerAt sets the remaining percentage threshold for danger tone (see Pool).
	DangerAt float64
	// Color optionally overrides the healthy primary liquid fill tint; transparent uses the neutral palette.
	Color s.Color
	// SecondaryColor optionally overrides the healthy outer cycle ring tint; transparent uses the neutral palette.
	SecondaryColor s.Color
	// Active highlights the pool as currently active or in use.
	Active bool
	// Refreshing indicates host quota telemetry is actively refreshing and drives the card's refresh animation.
	Refreshing bool
	// Disabled disables interaction and animations for this individual pool item.
	Disabled bool
	// Groups lists the grouped quota windows displayed in DetailCard.
	Groups []Group
}

// IndicatorOptions configures a standalone [Indicator] pool widget.
// Chain native [ui.Element.Disabled] on the returned element to disable the
// widget and wrap subtrees with [theme.WithReducedMotion] to scope reduced
// motion.
type IndicatorOptions struct {
	// Variant selects the indicator visual layout (submerged logo or corner badge).
	Variant Variant
	// Size sets the square indicator diameter in DIP; non-positive or non-finite values default to DefaultSize, clamped to [24, 96].
	Size float32
	// HidePercent hides the numeric percentage label inside the pool indicator.
	HidePercent bool
	// Selected controls the active selected visual state of the indicator.
	Selected prop.Bool
	// Interactive renders the indicator as a focusable clickable control even when OnClick is nil.
	Interactive bool
	// Label optionally overrides the accessible name derived from Pool.Label.
	Label prop.Text
	// OnClick is invoked when an interactive indicator is activated.
	OnClick func()
}

// DetailCardOptions configures a standalone or popover-hosted [DetailCard].
// DisplayMode defaults to [DisplayUsed] when nil; set OnDisplayModeChange to
// render the interactive mode tag in the card header. DetailCard does not store
// the active mode internally: hosts should persist the next mode delivered to
// OnDisplayModeChange locally (alongside any pool visibility preferences) and
// feed it back through DisplayMode across reopens.
type DetailCardOptions struct {
	// Width sets the card width in DIP; non-positive values use the default card width.
	Width float32
	// MaxHeight caps a standalone card's height in DIP with vertical scrolling when positive; zero or negative values leave the card height uncapped.
	MaxHeight float32
	// ShowClose displays a close button in the card header.
	ShowClose bool
	// DisplayMode returns whether bars show used or remaining semantics; nil defaults to DisplayUsed.
	DisplayMode func() DisplayMode
	// OnDisplayModeChange is invoked when the user toggles the header display mode tag; nil hides the toggle.
	OnDisplayModeChange func(DisplayMode)
	// OnClose is invoked when the user activates the header close button.
	OnClose func()
	// OnRefresh is invoked when the user activates the header refresh action; nil hides the refresh control.
	OnRefresh func()
	// RenderFooter builds once per pool ID. Bind display values with pool.Get
	// and read pool.Peek in event handlers. Each read returns an independent
	// snapshot. The reader returns a zero Pool after unmount.
	RenderFooter func(pool ui.Reader[Pool])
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
// the user's preference. Chain native [ui.Element.Disabled] on the returned
// rail element to disable the rail and wrap subtrees with
// [theme.WithReducedMotion] to scope reduced motion.
type RailOptions struct {
	// Horizontal lays out a row, using Width as the rail thickness and
	// AlignBottom to align items to the logical end.
	Horizontal bool
	// Variant selects the indicator visual layout used by every pool in the rail.
	Variant Variant
	// HidePercent hides numeric percentage labels inside rail pool indicators.
	HidePercent bool
	// Width sets the rail width in DIP (or rail height when Horizontal is true); non-positive values use the default.
	Width float32
	// PoolSize sets the resting diameter of each pool indicator in DIP; non-positive values default to DefaultSize.
	PoolSize float32
	// Gap sets spacing between adjacent pool indicators in DIP; zero, negative, or non-finite values fall back to 10.
	Gap float32
	// AlignBottom aligns pool items to the bottom of a vertical rail or the logical end of a horizontal rail.
	AlignBottom bool
	// OpenOnHover opens the detail popover on pointer hover even when no pool card is already open.
	OpenOnHover bool
	// CardWidth sets the anchored DetailCard width in DIP; non-positive values use the default.
	CardWidth float32
	// CardMaxHeight sets the anchored DetailCard max height in DIP; non-positive values use the default.
	CardMaxHeight float32
	// DisplayMode supplies the current bar display mode forwarded to DetailCard; nil defaults to DisplayUsed.
	DisplayMode func() DisplayMode
	// Label optionally overrides the accessible label of the rail container.
	Label prop.Text
	// OnDisplayModeChange forwards display mode toggle events from the anchored DetailCard.
	OnDisplayModeChange func(DisplayMode)
	// OnOpenChange is invoked when interactive open, switch, or dismiss changes the open pool ID or pinned state; programmatic RailState.Open, SetOpen, and Dismiss calls do not guarantee a notification.
	OnOpenChange func(id string, pinned bool)
	// OnRefresh is invoked on interactive open, direct click switch, hover-switch settle, or card refresh click.
	// An immediate refresh uses the clicked snapshot unless OnOpenChange
	// removes or disables the pool, changes its account, or starts refreshing it.
	OnRefresh func(pool Pool)
	// RenderCardFooter follows [DetailCardOptions.RenderFooter]. Use pool.Get
	// in bindings and pool.Peek in event handlers for the current selection.
	// Each read returns an independent snapshot for the mounted footer.
	RenderCardFooter func(pool ui.Reader[Pool])
}

func toCoreRect(r ui.Rect) metercore.Rect {
	return metercore.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H}
}

func fromCoreRect(r metercore.Rect) ui.Rect {
	return ui.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H}
}
