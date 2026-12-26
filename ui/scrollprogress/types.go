package scrollprogress

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/prop"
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

func normalizePosition(pos Position) Position {
	switch pos {
	case Bottom, Right, Left:
		return pos
	default:
		return Top
	}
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
// When Progress is non-nil, it supplies the progress fraction directly
// (non-finite values map to 0; values clamp to [0, 1]) and takes precedence
// over Scroll. Otherwise Scroll.Y() / Scroll.MaxY() is read reactively and
// clamped to [0, 1], with non-scrollable or nil Scroll states resolving
// immediately to 0. Any non-nil *ui.ScrollState must be constructed with
// ui.NewScrollState().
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
// focus. When Progress is nil and both Scroll and OnSeek are non-nil, scrubbing
// invokes Scroll.ScrollTo immediately and also invokes OnSeek(fraction). When
// Progress is non-nil, Scrub requires a non-nil OnSeek (otherwise Scrub has no
// seek target and stays passive). When reusing a single virtual-list Bar across
// distinct documents, key or remount the Bar by document ID (for example with
// ui.DynamicOn) or validate the active target inside OnSeek so an in-flight
// scrub started on one document does not seek the next. Set NoSpring to snap
// directly to the current scroll ratio without spring damping. Chain
// Element.Disabled on the returned element or an ancestor to disable scrubbing,
// and scope reduced motion via theme.WithReducedMotion or motion.Adopt.
type BarOptions struct {
	// Scroll supplies a *ui.ScrollState whose Y/MaxY drives progress when Progress is nil.
	Scroll *ui.ScrollState
	// Progress directly supplies a [0, 1] progress fraction, taking precedence over Scroll when non-nil.
	Progress prop.Float32
	// Position selects which container edge (Top, Bottom, Right, or Left) Bar attaches to.
	Position Position
	// Thickness sets the resting hairline thickness in DIPs; defaults to DefaultBarThickness and clamps to [1, 8].
	Thickness float32
	// Color overrides the progress fill ink; zero uses tok.Text.Primary.
	Color s.Color
	// TrackColor overrides the hover/scrub track ink; zero uses tok.Border.Quiet.
	TrackColor s.Color
	// Label overrides the accessible progress name; empty uses a localized default.
	Label prop.Text
	// Scrub enables a 10-DIP edge hit target for pointer click and drag seeking when true.
	Scrub bool
	// OnSeek is invoked with the sought [0, 1] fraction during scrubbing.
	OnSeek func(float32)
	// NoSpring disables spring smoothing and snaps directly to the live ratio when true.
	NoSpring bool
}

// RingOptions configures a compact hollow circular scroll progress indicator.
//
// Data source rules match BarOptions: a non-nil Progress supplies the fraction
// directly; otherwise Scroll.Y() / Scroll.MaxY() is read reactively and clamped
// to [0, 1]. Any non-nil *ui.ScrollState must be constructed with
// ui.NewScrollState().
//
// Zero values render a 22 DIP hollow circle with a 1.75 DIP stroke (Size clamps
// to [14, 64] DIP; StrokeWidth clamps to [1, Size*0.25] DIP). Empty Label falls
// back to a localized accessible name. When OnClick is nil, Ring renders as a
// passive, non-focusable, pointer pass-through indicator (ui.RoleProgress).
// When OnClick is non-nil, Ring renders as a native focusable circular button
// (ui.RoleButton) supporting pointer clicks and keyboard activation
// (Enter/Space) while keeping the same minimal hollow appearance at rest;
// chain Element.Tooltip or Element.Disabled directly on the returned element.
type RingOptions struct {
	// Scroll supplies a *ui.ScrollState whose Y/MaxY drives progress when Progress is nil.
	Scroll *ui.ScrollState
	// Progress directly supplies a [0, 1] progress fraction, taking precedence over Scroll when non-nil.
	Progress prop.Float32
	// Size sets the outer ring diameter in DIPs; defaults to DefaultRingSize (22) and clamps to [14, 64].
	Size float32
	// StrokeWidth sets the ring stroke width in DIPs; defaults to DefaultRingStroke (1.75) and clamps to [1, Size*0.25].
	StrokeWidth float32
	// Color overrides the progress arc ink; zero uses tok.Text.Primary.
	Color s.Color
	// TrackColor overrides the background ring ink; zero uses tok.Border.Quiet.
	TrackColor s.Color
	// Label overrides the accessible name; empty uses a localized default.
	Label prop.Text
	// OnClick upgrades Ring to a focusable circular button invoked on click, Enter, or Space when non-nil.
	OnClick func()
	// NoSpring disables spring smoothing and snaps directly to the live ratio when true.
	NoSpring bool
}

// ScrollOptions configures the composable Scroll container wrapper.
//
// Zero values render a clipped scrollable container bound to the supplied
// *ui.ScrollState with MyGo's native vertical scrollbar intact and a default
// Top Bar. Set HideScrollbar to hide MyGo's native vertical scrollbar while
// keeping wheel, trackpad, keyboard, and programmatic scrolling active. When
// HideScrollbar is false and an interactive Scrub Bar shares an edge with the
// native scrollbar, Scroll applies ScrollbarInsets for the 10 DIP scrub strip
// so both remain independently draggable; hiding the native scrollbar or
// placing Bar on another edge avoids sharing the edge altogether.
//
// Set NoBar to omit Bar, or ShowRing to mount a compact Ring inset inside the
// top-trailing corner (top-right in LTR, top-left in RTL). RingInset defaults
// to 14 DIP when non-positive or non-finite (keeping the default corner Ring
// clear of a 10 DIP Scrub edge strip) and clamps to [4, 64] DIP; smaller
// custom insets (4..9 DIP) can overlap a Scrub strip. Bar and Ring inherit
// scroll unless overridden via their own Scroll or Progress fields; setting
// NoSpring on ScrollOptions applies to both indicators.
type ScrollOptions struct {
	// HideScrollbar hides the native vertical scrollbar while keeping scrolling interactions active when true.
	HideScrollbar bool
	// NoBar omits the default edge-attached Bar indicator when true.
	NoBar bool
	// Bar configures the embedded Bar indicator when NoBar is false.
	Bar BarOptions
	// ShowRing mounts a compact Ring indicator in the top-trailing corner when true.
	ShowRing bool
	// Ring configures the embedded corner Ring indicator when ShowRing is true.
	Ring RingOptions
	// RingInset sets the corner Ring margin in DIPs; defaults to 14 DIP and clamps to [4, 64].
	RingInset float32
	// NoSpring disables spring smoothing on both embedded Bar and Ring indicators when true.
	NoSpring bool
}

func resolveSource(scroll *ui.ScrollState, progress func() float32) (fraction float32, scrollable bool) {
	if progress != nil {
		return uimath.Clamp01Finite(progress()), true
	}
	if scroll == nil {
		return 0, false
	}
	y := float64(scroll.Y())
	maxY := float64(scroll.MaxY())
	if math.IsNaN(y) || math.IsInf(y, 0) || math.IsNaN(maxY) || math.IsInf(maxY, 0) || maxY <= 0 {
		return 0, false
	}
	if y <= 0 {
		return 0, true
	}
	if y >= maxY {
		return 1, true
	}
	return uimath.Clamp01Finite(float32(y / maxY)), true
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
	return i18n.TextFor(i18n.ResolveLocaleIn(c), "scrollProgressLabel", nil)
}

func hasVisibleColor(c s.Color) bool {
	return c.IsSet() && c.A != 0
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
	pct := int(math.Round(float64(uimath.Clamp01Finite(v)) * 100))
	return percentLabels[pct]
}
