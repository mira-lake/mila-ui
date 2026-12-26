package badge

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Tone selects a semantic fill from the current Appearance.
type Tone uint8

const (
	// Danger selects the danger status tone.
	Danger Tone = iota
	// Brand selects the brand accent tone.
	Brand
	// Accent selects the active window accent or dark info tone.
	Accent
	// Success selects the success status tone.
	Success
	// Warning selects the warning status tone.
	Warning
	// Neutral selects the neutral status tone.
	Neutral
)

// BadgeAnchor selects which corner of the target box Box overlays.
// Start and End follow the current layout direction (LTR or RTL).
// Zero (AnchorAuto) defaults to BottomEnd for presence dots and
// TopEnd for count, text, icon, and plain unread dot badges.
type BadgeAnchor uint8

const (
	// AnchorAuto selects BottomEnd for presence dots and TopEnd otherwise.
	AnchorAuto BadgeAnchor = iota
	// TopEnd places the badge at the top inline-end corner.
	TopEnd
	// BottomEnd places the badge at the bottom inline-end corner.
	BottomEnd
	// TopStart places the badge at the top inline-start corner.
	TopStart
	// BottomStart places the badge at the bottom inline-start corner.
	BottomStart
)

// BadgeOverlap tunes corner placement for rectangular vs circular hosts.
// Circular insets the corner anchor to the 45-degree rim (~14.64%) so
// presence dots and count pills sit cleanly on circular avatars or round icons.
type BadgeOverlap uint8

const (
	// Rectangular anchors to the outer rectangular corner.
	Rectangular BadgeOverlap = iota
	// Circular insets the corner anchor onto the 45-degree circular rim.
	Circular
)

// Size selects standard (18 DIP) or compact (15 DIP) pill geometry.
// Small fits 14-16 DIP navigation, menu and toolbar icons without crowding.
type Size uint8

const (
	// Medium selects standard 18-DIP pills and 8-10-DIP dots.
	Medium Size = iota
	// Small selects compact 15-DIP pills and 7-DIP dots.
	Small
)

// BadgePresence represents live connectivity or availability reported by the
// host for a collaborator, CLI agent runner or server endpoint.
type BadgePresence uint8

const (
	// PresenceNone indicates no presence indicator.
	PresenceNone BadgePresence = iota
	// PresenceOnline indicates an online or healthy endpoint.
	PresenceOnline
	// PresenceOffline indicates an offline endpoint.
	PresenceOffline
	// PresenceBusy indicates a busy or active endpoint.
	PresenceBusy
	// PresenceDegraded indicates a degraded endpoint.
	PresenceDegraded
	// PresenceError indicates an error endpoint.
	PresenceError
)

// AvatarShape selects circular person/agent avatars or rounded-square service
// tiles for CLI and server endpoints in PresenceAvatar.
type AvatarShape uint8

const (
	// AvatarCircle renders a circular avatar.
	AvatarCircle AvatarShape = iota
	// AvatarTile renders a rounded-square service tile.
	AvatarTile
)

const (
	// DefaultMax caps positive Count values at "99+" when Options.Max == 0.
	DefaultMax = 99
	// NoMax disables Count overflow capping when assigned to Options.Max.
	NoMax = -1

	badgeCircularInsetPct float32 = 14.64466
)

// Item is a resolved, comparable badge specification used by visibility and
// accessibility helpers as well as list-driven hosts.
type Item struct {
	// Count is the numeric badge value formatted when positive (or zero with ShowZero).
	Count int
	// Max caps positive Count formatting (0 defaults to DefaultMax; negative values disable capping).
	Max int
	// ShowZero keeps a zero Count visible instead of hiding the badge.
	ShowZero bool
	// Text renders a short explicit badge label ahead of Count.
	Text string
	// Icon renders a decorative SVG glyph inside the badge.
	Icon *ui.SVG
	// Subtle switches pill badges from solid fill to quiet tinted surface tokens.
	Subtle bool
	// Dot renders an unadorned circular indicator ahead of Icon, Text, and Count.
	Dot bool
	// Presence selects a live connectivity status dot when no Icon, Text, or Count is set.
	Presence BadgePresence
	// Invisible hides the badge without altering the wrapped target's layout size.
	Invisible bool
	// Tone selects the semantic theme color family when Color and Presence are unset.
	Tone Tone
	// Color optionally seeds a custom solid tone when resolved alpha is nonzero.
	Color s.Color
	// Size selects standard Medium or compact Small badge geometry.
	Size Size
	// Anchor selects which corner of the wrapped host Box overlays.
	Anchor BadgeAnchor
	// Overlap tunes corner anchoring for Rectangular or Circular hosts.
	Overlap BadgeOverlap
	// Offset shifts the anchored corner overlay by (dx, dy) in DIPs.
	Offset [2]float32
	// CutoutColor overrides the backdrop cutout ring color for corner overlays.
	CutoutColor s.Color
	// NoCutout suppresses the surrounding cutout ring on corner overlays.
	NoCutout bool
	// Label overrides the accessible name and standalone inline icon-only tooltip text.
	Label string
	// Decorative hides the badge from the accessibility tree when enclosing copy describes it.
	Decorative bool
}

// AvatarItem is a resolved, comparable presence avatar specification for
// list-driven hosts.
type AvatarItem struct {
	// Name identifies the collaborator or service and supplies the fallback initial and accessible name.
	Name string
	// Monogram overrides the single-character fallback text when Image and Icon are absent.
	Monogram string
	// Icon renders a decorative glyph inside the avatar when Image is nil.
	Icon *ui.SVG
	// Image renders a caller-owned bitmap inside the avatar ahead of Icon and Monogram.
	Image *ui.Bitmap
	// Background overrides the avatar fill color when resolved alpha is nonzero.
	Background s.Color
	// Foreground overrides the monogram or icon ink color when resolved alpha is nonzero.
	Foreground s.Color
	// Shape selects a circular person avatar or a rounded-square service tile.
	Shape AvatarShape
	// Size sets the avatar width and height in DIPs (defaults to 36 DIP when non-positive).
	Size float32
	// Presence selects the corner presence indicator state.
	Presence BadgePresence
	// Invisible hides the corner presence dot while keeping the avatar visible.
	Invisible bool
	// CutoutColor overrides the presence dot cutout ring color.
	CutoutColor s.Color
	// StatusLabel overrides the localized presence phrase in the accessible description
	// when Presence is not PresenceNone and the indicator is visible.
	StatusLabel string
	// Decorative hides the avatar and its presence dot from the accessibility tree.
	Decorative bool
}

// Options configures a standalone Badge, Count, Text, StatusBadge or corner
// Box.
//
// Counts, unread flags and presence states are caller-supplied facts; Badge
// never infers unread totals or polls network/process health on its own.
//
// Visibility rules:
//   - Invisible hides the badge immediately (or scales smoothly to 0 in Box)
//     while leaving target layout dimensions completely unchanged.
//   - Dot renders an unadorned circular indicator, ahead of Icon, Text, and Count.
//   - Non-empty Text renders that exact short label ("NEW", "v2"), normalized to
//     a single line and paired with Icon when provided.
//   - Otherwise Count > 0 (or Count == 0 && ShowZero) formats Count capped by Max
//     (99 when Max == 0, uncapped when Max < 0), paired with Icon when provided.
//   - Non-nil Icon without Text or Count renders a circular icon badge, using
//     Label as its accessible name and as a hover tooltip on standalone inline
//     badges. Corner overlays in Box ignore pointer input so tooltips belong on
//     the wrapped target.
//   - Presence != PresenceNone supplies a dot when there is no icon, text, or count.
//
// Subtle switches pill badges from solid Fill/OnFill styling to quiet
// Surface/Text/Border tokens from the resolved tone.
// When Color evaluates to a color with A > 0, it seeds a solid tone in place of
// Tone or Presence, with matched foreground ink for pills and a contrast-fitted
// mark for dots. For Box, a zero CutoutColor uses the enclosing
// WithCutoutColor value or the theme canvas. NoCutout suppresses the ring.
type Options struct {
	// Max caps positive Count formatting (0 defaults to DefaultMax; negative values disable capping).
	Max int
	// ShowZero keeps a zero Count visible instead of hiding the badge.
	ShowZero bool
	// Text renders a short explicit badge label ahead of Count.
	Text prop.Text
	// Icon returns a decorative SVG glyph rendered inside the badge.
	Icon func() *ui.SVG
	// Subtle switches pill badges from solid fill to quiet tinted surface tokens.
	Subtle bool
	// Dot renders an unadorned circular indicator ahead of Icon, Text, and Count.
	Dot bool
	// Presence returns a live connectivity status rendered as a dot when no Icon, Text, or Count is set.
	Presence func() BadgePresence
	// Invisible hides the badge without altering the wrapped target's layout size.
	Invisible prop.Bool
	// Tone returns the semantic theme color family used when Color and Presence are unset.
	Tone func() Tone
	// Color returns an optional custom seed color that overrides Tone and Presence when alpha is nonzero.
	Color func() s.Color
	// Size selects standard Medium or compact Small badge geometry.
	Size Size
	// Anchor selects which corner of the wrapped host Box overlays.
	Anchor BadgeAnchor
	// Overlap tunes corner anchoring for Rectangular or Circular hosts.
	Overlap BadgeOverlap
	// Offset shifts the anchored corner overlay by (dx, dy) in DIPs.
	Offset [2]float32
	// CutoutColor overrides the backdrop cutout ring color for corner overlays.
	CutoutColor func() s.Color
	// NoCutout suppresses the surrounding cutout ring on corner overlays.
	NoCutout bool
	// Label overrides the accessible name and standalone inline icon-only tooltip text.
	Label prop.Text
	// Decorative hides the badge from the accessibility tree when enclosing copy describes it.
	Decorative bool
}

// PresenceAvatarOptions configures a collaborator avatar or CLI/server node
// tile paired with a corner presence indicator and surface cutout ring.
type PresenceAvatarOptions struct {
	// Monogram overrides the fallback initial shown when Image and Icon are absent.
	Monogram prop.Text
	// Icon returns a decorative glyph rendered inside the avatar when Image is nil.
	Icon func() *ui.SVG
	// Image returns a caller-owned bitmap rendered inside the avatar ahead of Icon and Monogram.
	Image func() *ui.Bitmap
	// Background returns an optional avatar fill color when resolved alpha is nonzero.
	Background func() s.Color
	// Foreground returns an optional monogram or icon ink color when resolved alpha is nonzero.
	Foreground func() s.Color
	// Shape selects a circular person avatar or a rounded-square service tile.
	Shape AvatarShape
	// TileTint pairs an AvatarTile icon or monogram with a tinted surface
	// and matching ink. When set it takes precedence over Background and
	// Foreground on enabled tiles without an image.
	TileTint func() s.Color
	// Size sets the avatar width and height in DIPs (defaults to 36 DIP when non-positive).
	Size float32
	// Presence returns the corner presence indicator state.
	Presence func() BadgePresence
	// Invisible hides the corner presence dot while keeping the avatar visible.
	Invisible prop.Bool
	// CutoutColor overrides the presence dot cutout ring color.
	CutoutColor func() s.Color
	// StatusLabel overrides the localized presence phrase in the accessible description
	// when Presence is not PresenceNone and the indicator is visible.
	StatusLabel prop.Text
	// Decorative hides the avatar and its presence dot from the accessibility tree.
	Decorative bool
}

func noCount() int { return -1 }

func normalizeInt[N prop.IntValue](n N) (func() int, bool) {
	switch x := any(n).(type) {
	case int:
		return func() int { return x }, false
	case func() int:
		if x == nil {
			return noCount, false
		}
		return x, true
	default:
		return noCount, false
	}
}

func optionsDynamic(countLive, textLive bool, o Options) bool {
	return countLive || textLive ||
		o.Text != nil || o.Icon != nil || o.Presence != nil ||
		o.Invisible != nil || o.Tone != nil || o.Color != nil ||
		o.CutoutColor != nil || o.Label != nil
}

func overflowCapLabel(maxCap int) string {
	if maxCap == 0 {
		maxCap = DefaultMax
	}
	if maxCap <= 0 {
		return ""
	}
	switch maxCap {
	case DefaultMax:
		return "99+"
	case 999:
		return "999+"
	default:
		return strconv.Itoa(maxCap) + "+"
	}
}

func resolveCountDisplay(count, maxCap int, overflowText string) (text string, clamped int) {
	if maxCap == 0 {
		maxCap = DefaultMax
	}
	if maxCap > 0 && count > maxCap {
		return overflowText, maxCap + 1
	}
	return strconv.Itoa(count), count
}

func isLineBreakRune(r rune) bool {
	switch r {
	case '\n', '\r', '\v', '\f', '\u0085', '\u2028', '\u2029':
		return true
	default:
		return false
	}
}

func normalizeBadgeText(text string) string {
	needsNorm := false
	for i := 0; i < len(text); i++ {
		b := text[i]
		if b >= utf8.RuneSelf {
			for _, r := range text[i:] {
				if isLineBreakRune(r) {
					needsNorm = true
					break
				}
			}
			break
		}
		if b == '\n' || b == '\r' || b == '\v' || b == '\f' {
			needsNorm = true
			break
		}
	}
	if !needsNorm {
		return text
	}
	var b strings.Builder
	b.Grow(len(text))
	for i := 0; i < len(text); {
		r, sz := utf8.DecodeRuneInString(text[i:])
		i += sz
		if r == '\r' && i < len(text) && text[i] == '\n' {
			i++
			b.WriteByte(' ')
			continue
		}
		if isLineBreakRune(r) {
			b.WriteByte(' ')
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// PresenceBadge returns a corner Options preconfigured for circular avatars
// or endpoint tiles (bottom-end circular rim dot). PresenceNone hides the indicator.
func PresenceBadge(presence BadgePresence) Options {
	if presence == PresenceNone {
		return Options{
			Anchor:  BottomEnd,
			Overlap: Circular,
		}
	}
	return Options{
		Presence: func() BadgePresence { return presence },
		Dot:      true,
		Anchor:   BottomEnd,
		Overlap:  Circular,
	}
}

// PresenceText returns the localized human-readable label for a BadgePresence
// using the active window's locale (or the library default outside a window).
func PresenceText(presence BadgePresence) string {
	return presenceTextIn(mount.CurrentOrNil(), presence)
}

func presenceTextIn(c *ui.Context, presence BadgePresence) string {
	return i18n.BadgePresenceTextIn(c, uint8(presence))
}

// FormatBadgeCount formats count with overflow cap maxCap (defaulting to 99 when
// maxCap == 0, or uncapped when maxCap < 0).
func FormatBadgeCount(count, maxCap int) string {
	if maxCap == 0 {
		maxCap = DefaultMax
	}
	if maxCap > 0 && count > maxCap {
		return overflowCapLabel(maxCap)
	}
	return strconv.Itoa(count)
}

func itemHasCount(v Item) bool {
	return v.Count > 0 || (v.Count == 0 && v.ShowZero)
}

// DisplayText returns the visible single-line text rendered inside a pill
// badge, or "" when v renders as a dot or is currently hidden.
func DisplayText(v Item) string {
	if v.Invisible || v.Dot {
		return ""
	}
	if v.Text != "" {
		return normalizeBadgeText(v.Text)
	}
	if itemHasCount(v) {
		return FormatBadgeCount(v.Count, v.Max)
	}
	return ""
}

// Visible reports whether v currently displays a visible indicator.
func Visible(v Item) bool {
	return !v.Invisible && (v.Dot || v.Presence != PresenceNone || v.Icon != nil || v.Text != "" || itemHasCount(v))
}

// AccessibleSummary returns the visible badge's accessible description, preferring
// an explicit label, then display text, presence or an unread-dot description,
// localized for the active window's locale (or the library default outside a
// window). Invisible or empty badges return an empty string. Decorative
// suppresses the rendered indicator's accessibility node, so a parent can expose
// this summary.
func AccessibleSummary(v Item) string {
	return accessibleSummaryIn(mount.CurrentOrNil(), v)
}

func accessibleSummaryIn(c *ui.Context, v Item) string {
	return i18n.BadgeAccessibleSummaryIn(c, Visible(v), v.Label, DisplayText(v), uint8(v.Presence), v.Dot)
}

// Count renders a standalone inline count pill (with optional o.Text override
// falling back to formatted n). When n is non-positive without ShowZero and no
// other indicator is configured, an empty hidden placeholder is returned.
func Count[N prop.IntValue](n N, o Options) ui.Element {
	readCount, countLive := normalizeInt(n)
	return mountBadge(readCount, countLive, nil, false, o)
}

// Text renders a standalone inline text badge. The positional text argument is
// authoritative and overrides o.Text.
func Text[S ui.StringValue](text S, o Options) ui.Element {
	o.Text = nil
	readText, textLive, _ := readers.String(text)
	return mountBadge(noCount, false, readText, textLive, o)
}

// Badge renders a standalone count-free inline badge (dot, presence dot, icon,
// or o.Text pill). When invisible, an empty hidden placeholder is returned so
// callers can render Badge unconditionally inside dynamic rows.
func Badge(o Options) ui.Element {
	return mountBadge(noCount, false, nil, false, o)
}

func mountBadge(readCount func() int, countLive bool, readText func() string, textLive bool, o Options) ui.Element {
	c := ui.Current()
	dyn := optionsDynamic(countLive, textLive, o)
	overflowText := overflowCapLabel(o.Max)
	resolveVisual := func() indicatorVisual {
		v, _ := resolveIndicatorVisual(readCount, readText, o, overflowText, true)
		return v
	}
	if !dyn {
		initVisual := readers.UntrackValue(resolveVisual)
		src := indicatorSource{
			visual:     func() indicatorVisual { return initVisual },
			decorative: readers.Fixed(o.Decorative),
		}
		return renderIndicator(c, nil, nil, src, false, captureCutoutColor(c), false)
	}
	visualMemo := ui.NewMemo(resolveVisual)
	src := indicatorSource{
		visual:     visualMemo.Get,
		icon:       o.Icon,
		label:      o.Label,
		decorative: readers.Fixed(o.Decorative),
	}
	return renderIndicator(c, nil, nil, src, true, captureCutoutColor(c), false)
}

func statusLabelIncludesPresence(label, status string) bool {
	label = strings.TrimSpace(label)
	status = strings.TrimSpace(status)
	if status == "" {
		return true
	}
	if strings.EqualFold(label, status) {
		return true
	}
	if len(label) <= len(status) || !strings.HasSuffix(label, status) {
		return false
	}
	prefix := strings.TrimRightFunc(label[:len(label)-len(status)], unicode.IsSpace)
	if prefix == "" {
		return true
	}
	r, _ := utf8.DecodeLastRuneInString(prefix)
	switch r {
	case '·', '•', ',', '，', ':', '：', '-', '–', '—', '/', '|':
		return true
	default:
		return false
	}
}

// StatusBadge renders an inline status dot paired with a text label (for
// example CLI, server, worker or build status rows). Invisible hides the dot
// and its inferred status, leaving the row label. Decorative hides the entire
// row from assistive technology.
func StatusBadge[S ui.StringValue](label S, o Options) ui.Element {
	readLabel, labelDyn, initLabel := readers.String(label)
	return mountStatusBadge(readLabel, labelDyn, initLabel, o)
}

func mountStatusBadge(readLabel func() string, labelDyn bool, initLabel string, o Options) ui.Element {
	c := ui.Current()
	cutoutScope := captureCutoutColor(c)

	row := ui.Row().Style(
		s.Direction(s.Horizontal),
		s.MinWidth(0),
		s.Gap(theme.SpaceInline),
		s.Align(s.Center),
	)
	if o.Decorative {
		row.AccessHidden(true)
	}
	tokens := paintutil.ObserveTheme(row)
	disabled := paintutil.EffectiveDisabled(row)

	computeAccLabel := func() string {
		if o.Decorative {
			return ""
		}
		if explicit := prop.ReadText(o.Label); explicit != "" {
			return explicit
		}
		lbl := readLabel()
		if !prop.ReadBool(o.Invisible) && o.Presence != nil {
			if pres := o.Presence(); pres != PresenceNone {
				status := presenceTextIn(c, pres)
				if lbl == "" {
					return status
				}
				if status != "" && !statusLabelIncludesPresence(lbl, status) {
					return i18n.TextFor(i18n.ResolveLocaleIn(c), "presenceAccessible", map[string]any{"name": lbl, "status": status})
				}
			}
		}
		return lbl
	}
	if !o.Decorative {
		if labelDyn || o.Label != nil || o.Presence != nil || o.Invisible != nil {
			row.Label(computeAccLabel)
		} else if initLabel != "" {
			row.Label(initLabel)
		}
	}

	dotOpts := Options{
		Dot:        true,
		Presence:   o.Presence,
		Tone:       o.Tone,
		Color:      o.Color,
		Size:       o.Size,
		NoCutout:   true,
		Decorative: true,
	}
	dotDyn := dotOpts.Presence != nil || dotOpts.Tone != nil || dotOpts.Color != nil
	mountDot := func() {
		resolveDot := func() indicatorVisual {
			v, _ := resolveIndicatorVisual(nil, nil, dotOpts, "", false)
			return v
		}
		if !dotDyn {
			initVisual := readers.UntrackValue(resolveDot)
			src := indicatorSource{
				visual:     func() indicatorVisual { return initVisual },
				decorative: readers.Fixed(true),
			}
			renderIndicator(c, tokens, disabled, src, false, cutoutScope, false)
			return
		}
		dotMemo := ui.NewMemo(resolveDot)
		src := indicatorSource{
			visual:     dotMemo.Get,
			decorative: readers.Fixed(true),
		}
		renderIndicator(c, tokens, disabled, src, true, cutoutScope, false)
	}

	row.Children(func() {
		if o.Invisible != nil {
			ui.Show(func() bool { return !prop.ReadBool(o.Invisible) }, mountDot)
		} else {
			mountDot()
		}

		var txt ui.Element
		if labelDyn {
			txt = ui.Text(readLabel)
		} else {
			txt = ui.Text(initLabel)
		}
		txt.AccessHidden(true).Style(
			s.MinWidth(0),
			s.SingleLine(true),
			s.Ellipsis("…"),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				fg := tok.Text.Primary
				if disabled.Get() {
					fg = tok.Text.Muted
				}
				return s.Of(s.FontSize(tok.Typography.Body), s.TextColor(fg))
			}),
		)
	})
	return row
}
