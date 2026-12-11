package scrollprogress

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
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
// When HasProgress (or HasProgressFunc) is true, or when the active Scroll
// state is nil, Progress (or ProgressFunc) supplies the fraction directly
// (non-finite values map to 0; values clamp to [0, 1]). Otherwise
// Scroll.Y() / Scroll.MaxY() is read reactively and clamped to [0, 1], with
// non-scrollable states (MaxY() <= 0 or non-finite) resolving immediately to 0.
// Any non-nil *ui.ScrollState must be constructed with ui.NewScrollState().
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
// Set Scrub (or ScrubFunc) to enable a subtle 10 DIP edge hit target that
// expands smoothly on hover and lets primary pointer clicks or drags seek
// without stealing keyboard focus. When HasProgress is false and both Scroll
// and OnSeek are non-nil, scrubbing invokes Scroll.ScrollTo immediately and
// also invokes OnSeek(fraction). When HasProgress is true, Scrub requires a
// non-nil OnSeek (with HasProgress true and OnSeek nil, Scrub has no seek
// target and stays passive). Set NoSpring (or NoSpringFunc) to snap directly
// to the current scroll ratio without spring damping.
type BarOptions struct {
	Scroll           *ui.ScrollState
	ScrollFunc       func() *ui.ScrollState
	Progress         float32
	ProgressFunc     func() float32
	HasProgress      bool
	HasProgressFunc  func() bool
	Position         Position
	PositionFunc     func() Position
	Thickness        float32
	Color            s.Color
	ColorFunc        func() s.Color
	TrackColor       s.Color
	TrackColorFunc   func() s.Color
	Label            string
	LabelFunc        func() string
	Scrub            bool
	ScrubFunc        func() bool
	OnSeek           func(float32)
	Disabled         bool
	DisabledFunc     func() bool
	NoSpring         bool
	NoSpringFunc     func() bool
	ReduceMotion     bool
	ReduceMotionFunc func() bool
}

// RingOptions configures a compact hollow circular scroll progress indicator.
//
// Data source rules match BarOptions: HasProgress (or HasProgressFunc) or a
// nil active Scroll reads Progress (or ProgressFunc) directly; otherwise
// Scroll.Y() / Scroll.MaxY() is read reactively and clamped to [0, 1]. Any
// non-nil *ui.ScrollState must be constructed with ui.NewScrollState().
//
// Zero values render a 22 DIP hollow circle with a 1.75 DIP stroke (Size clamps
// to [14, 64] DIP; StrokeWidth clamps to [1, Size*0.25] DIP). Empty Label falls
// back to a localized accessible name. When OnClick (and OnClickFunc) produces
// nil, Ring renders as a passive, non-focusable, pointer pass-through indicator
// (ui.RoleProgress) and Tooltip is ignored. When non-nil, Ring renders as a
// native focusable circular button (ui.RoleButton) supporting pointer clicks,
// keyboard activation (Enter/Space), and optional Tooltip while keeping the
// same minimal hollow appearance at rest.
type RingOptions struct {
	Scroll           *ui.ScrollState
	ScrollFunc       func() *ui.ScrollState
	Progress         float32
	ProgressFunc     func() float32
	HasProgress      bool
	HasProgressFunc  func() bool
	Size             float32
	StrokeWidth      float32
	Color            s.Color
	ColorFunc        func() s.Color
	TrackColor       s.Color
	TrackColorFunc   func() s.Color
	Label            string
	LabelFunc        func() string
	Tooltip          string
	TooltipFunc      func() string
	OnClick          func()
	OnClickFunc      func() func()
	Disabled         bool
	DisabledFunc     func() bool
	NoSpring         bool
	NoSpringFunc     func() bool
	ReduceMotion     bool
	ReduceMotionFunc func() bool
}

// ScrollOptions configures the composable Scroll container wrapper.
//
// Zero values render a clipped scrollable container bound to the supplied
// *ui.ScrollState with MyGo's native vertical scrollbar intact and a default
// Top Bar. Set HideScrollbar (or HideScrollbarFunc) to hide MyGo's native
// vertical scrollbar while keeping wheel, trackpad, keyboard, and programmatic
// scrolling active.
//
// Set NoBar to omit Bar, or ShowRing to mount a compact Ring inset inside the
// top-trailing corner (top-right in LTR, top-left in RTL). RingInset defaults
// to 14 DIP when non-positive or non-finite (keeping the default corner Ring
// clear of a 10 DIP Scrub edge strip) and clamps to [4, 64] DIP; smaller
// custom insets (4..9 DIP) can overlap a Scrub strip. Bar and Ring inherit
// scroll unless overridden via their own Scroll, ScrollFunc, HasProgress, or
// HasProgressFunc fields; setting NoSpring / NoSpringFunc or ReduceMotion /
// ReduceMotionFunc on ScrollOptions applies to both indicators (logical OR
// with each child's flag).
type ScrollOptions struct {
	HideScrollbar     bool
	HideScrollbarFunc func() bool
	NoBar             bool
	Bar               BarOptions
	ShowRing          bool
	Ring              RingOptions
	RingInset         float32
	NoSpring          bool
	NoSpringFunc      func() bool
	ReduceMotion      bool
	ReduceMotionFunc  func() bool
}

func resolveSource(scroll *ui.ScrollState, progress float32, hasProgress bool) (fraction float32, scrollable bool) {
	if hasProgress || scroll == nil {
		return uimath.Clamp01Finite(progress), true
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

func combineReduceSource(local bool, localFn func() bool) ui.Reader[bool] {
	if local {
		return motion.Reduced(true)
	}
	if localFn != nil {
		return motion.Reduced(localFn)
	}
	return motion.Reduced(false)
}

func combineBoolFuncs(staticA bool, fnA func() bool, staticB bool, fnB func() bool) (bool, func() bool) {
	if staticA || staticB {
		return true, nil
	}
	if fnA == nil && fnB == nil {
		return false, nil
	}
	if fnA != nil && fnB == nil {
		return false, fnA
	}
	if fnA == nil && fnB != nil {
		return false, fnB
	}
	return false, func() bool { return fnA() || fnB() }
}

func hasVisibleColor(c s.Color) bool {
	return c.IsSet() && c.A != 0
}

func resolvePaintColor(t *ui.Theme, c s.Color) s.Color {
	if t != nil && c.Themed() {
		return t.Resolve(c)
	}
	return c
}

func sameNativeTheme(refNative, paintTheme *ui.Theme, winActive bool) bool {
	if refNative == paintTheme {
		return true
	}
	if refNative == nil || paintTheme == nil {
		return false
	}
	if *refNative == *paintTheme {
		return true
	}
	ca, cb := *refNative, *paintTheme
	var unset s.Color
	// Tokens.Native sets DisableAutoDimming = true and fills unset BorderStrong.
	ca.DisableAutoDimming, cb.DisableAutoDimming = false, false
	if !cb.BorderStrong.IsSet() {
		ca.BorderStrong = unset
	}
	if !ca.BorderStrong.IsSet() {
		cb.BorderStrong = unset
	}
	// Inactive windows dim Accent/AccentHover/AccentPressed/Selection on paintTheme.
	if !winActive && (ca.InactiveAccent.IsSet() || cb.InactiveAccent.IsSet()) {
		ca.Accent, ca.AccentHover, ca.AccentPressed, ca.Selection = unset, unset, unset, unset
		cb.Accent, cb.AccentHover, cb.AccentPressed, cb.Selection = unset, unset, unset, unset
	}
	return ca == cb
}

func nativeTokensFor(t *ui.Theme, prefs ui.Preferences) *theme.Tokens {
	if t == nil {
		return theme.ResolveOptions(theme.AppearanceOptions{
			Mode:         theme.AppearanceLight,
			HighContrast: prefs.HighContrast,
		}, prefs.ReduceTransparency)
	}
	tok := theme.TokensPtrFor(t)
	if prefs.HighContrast && !tok.HighContrast {
		hc := *t
		if hc.FocusRingWidth < 3 {
			hc.FocusRingWidth = 3
		}
		hc.Scrollbar = hc.TextMuted
		return theme.TokensPtrFor(&hc)
	}
	return tok
}

func resolveLiveTokens(p *ui.Painter, tok *theme.Tokens, overrideRaw *ui.Theme, winActive bool) (*theme.Tokens, bool) {
	pt := p.Theme()
	var ref *ui.Theme
	if overrideRaw != nil {
		ref = overrideRaw
	} else if tok != nil {
		ref = tok.Native
	}
	if tok != nil && sameNativeTheme(ref, pt, winActive) {
		return tok, false
	}
	return nativeTokensFor(pt, p.Preferences()), true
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
