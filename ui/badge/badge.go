package badge

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Tone selects a semantic fill from the current Appearance.
type Tone uint8

const (
	BadgeDanger Tone = iota
	BadgeBrand
	BadgeAccent
	BadgeSuccess
	BadgeWarning
	BadgeNeutral
)

// BadgeAnchor selects which corner of the target box BadgeBox overlays.
// Start and End follow the current layout direction (LTR or RTL).
// Zero (BadgeAnchorAuto) defaults to BadgeBottomEnd for presence badges and
// BadgeTopEnd for count, text, and icon badges.
type BadgeAnchor uint8

const (
	BadgeAnchorAuto BadgeAnchor = iota
	BadgeTopEnd
	BadgeBottomEnd
	BadgeTopStart
	BadgeBottomStart
)

// BadgeOverlap tunes corner placement for rectangular vs circular hosts.
// BadgeCircular insets the corner anchor to the 45-degree rim (~14.64%) so
// presence dots and count pills sit cleanly on circular avatars or round icons.
type BadgeOverlap uint8

const (
	BadgeRectangular BadgeOverlap = iota
	BadgeCircular
)

// Size selects standard (18 DIP) or compact (15 DIP) pill geometry.
// BadgeSmall fits 14-16 DIP navigation, menu and toolbar icons without crowding.
type Size uint8

const (
	BadgeMedium Size = iota
	BadgeSmall
)

// BadgePresence represents live connectivity or availability reported by the
// host for a collaborator, CLI agent runner or server endpoint.
type BadgePresence uint8

const (
	PresenceNone BadgePresence = iota
	PresenceOnline
	PresenceOffline
	PresenceBusy
	PresenceDegraded
	PresenceError
)

// AvatarShape selects circular person/agent avatars or rounded-square service
// tiles for CLI and server endpoints in PresenceAvatar.
type AvatarShape uint8

const (
	AvatarCircle AvatarShape = iota
	AvatarTile
)

const (
	// BadgeDefaultMax caps positive Count values at "99+" when Options.Max == 0.
	BadgeDefaultMax = 99
	// BadgeNoMax disables Count overflow capping when assigned to Options.Max.
	BadgeNoMax = -1

	badgeCircularInsetPct float32 = 14.64466
)

// Options configures a standalone Badge, StatusBadge or corner BadgeBox.
//
// Counts, unread flags and presence states are caller-supplied facts; Badge
// never infers unread totals or polls network/process health on its own.
//
// Visibility rules:
//   - Invisible hides the badge immediately (or scales smoothly to 0 in BadgeBox)
//     while leaving target layout dimensions completely unchanged.
//   - Dot renders an unadorned circular indicator, ahead of Icon, Text, and Count.
//   - Non-empty Text renders that exact short label ("NEW", "v2"), paired with
//     Icon when provided.
//   - Otherwise Count > 0 (or Count == 0 && ShowZero) formats Count capped by Max
//     (99 when Max == 0, uncapped when Max < 0), paired with Icon when provided.
//   - Non-nil Icon without Text or Count renders a circular icon badge, using
//     Label as its accessible name and tooltip.
//   - Presence != PresenceNone supplies a dot when there is no icon, text, or count.
//
// Subtle switches pill badges from solid Fill/OnFill styling to quiet
// Surface/Text/Border tokens from the resolved tone.
// When Color.A > 0, Color seeds a solid tone in place of Tone or Presence,
// with matched foreground ink for pills and a contrast-fitted mark for dots.
// For BadgeBox, a zero CutoutColor uses the enclosing WithCutoutColor value
// or the theme canvas. NoCutout suppresses the ring.
type Options struct {
	Count        int
	Max          int
	ShowZero     bool
	Text         string
	Icon         *ui.SVG
	Subtle       bool
	Dot          bool
	Presence     BadgePresence
	Invisible    bool
	Tone         Tone
	Color        ui.Color
	Size         Size
	Anchor       BadgeAnchor
	Overlap      BadgeOverlap
	Offset       [2]float32
	CutoutColor  ui.Color
	NoCutout     bool
	Label        string
	Decorative   bool
	Disabled     bool
	ReduceMotion bool
}

// PresenceAvatarOptions configures a collaborator avatar or CLI/server node
// tile paired with a corner presence indicator and surface cutout ring.
type PresenceAvatarOptions struct {
	Name         string
	Monogram     string
	Icon         *ui.SVG
	Image        *ui.Bitmap
	Background   ui.Color
	Foreground   ui.Color
	Shape        AvatarShape
	Size         float32
	Presence     BadgePresence
	Invisible    bool
	CutoutColor  ui.Color
	StatusLabel  string
	Decorative   bool
	Disabled     bool
	ReduceMotion bool
}

// PresenceBadge returns a corner Options preconfigured for circular avatars
// or endpoint tiles (bottom-end circular rim dot). PresenceNone hides the indicator.
func PresenceBadge(presence BadgePresence) Options {
	return Options{
		Presence: presence,
		Dot:      presence != PresenceNone,
		Anchor:   BadgeBottomEnd,
		Overlap:  BadgeCircular,
	}
}

// PresenceText returns the localized human-readable label for a BadgePresence.
func PresenceText(c *ui.Context, presence BadgePresence) string {
	switch presence {
	case PresenceOnline:
		return i18n.Text(c, "presenceOnline", nil)
	case PresenceOffline:
		return i18n.Text(c, "presenceOffline", nil)
	case PresenceBusy:
		return i18n.Text(c, "presenceBusy", nil)
	case PresenceDegraded:
		return i18n.Text(c, "presenceDegraded", nil)
	case PresenceError:
		return i18n.Text(c, "presenceError", nil)
	default:
		return ""
	}
}

// FormatBadgeCount formats count with overflow cap maxCap (defaulting to 99 when
// maxCap == 0, or uncapped when maxCap < 0).
func FormatBadgeCount(count, maxCap int) string {
	if maxCap == 0 {
		maxCap = BadgeDefaultMax
	}
	if maxCap > 0 && count > maxCap {
		return strconv.Itoa(maxCap) + "+"
	}
	return strconv.Itoa(count)
}

func badgeHasCount(o Options) bool {
	return o.Count > 0 || (o.Count == 0 && o.ShowZero)
}

// BadgeDisplayText returns the visible text rendered inside a pill badge, or ""
// when o renders as a dot or is currently hidden.
func BadgeDisplayText(o Options) string {
	if o.Invisible || o.Dot {
		return ""
	}
	if o.Text != "" {
		return o.Text
	}
	if badgeHasCount(o) {
		return FormatBadgeCount(o.Count, o.Max)
	}
	return ""
}

// BadgeVisible reports whether o currently displays a visible indicator.
func BadgeVisible(o Options) bool {
	return !o.Invisible && (o.Dot || o.Presence != PresenceNone || o.Icon != nil || o.Text != "" || badgeHasCount(o))
}

// AccessibleSummary returns the visible badge's accessible description, preferring
// an explicit label, then display text, presence or an unread-dot description.
// Invisible or empty badges return an empty string. Decorative suppresses the
// rendered indicator's accessibility node, so a parent can expose this summary.
func AccessibleSummary(c *ui.Context, o Options) string {
	if !BadgeVisible(o) {
		return ""
	}
	if o.Label != "" {
		return o.Label
	}
	if txt := BadgeDisplayText(o); txt != "" {
		return txt
	}
	if o.Presence != PresenceNone {
		return PresenceText(c, o.Presence)
	}
	if o.Dot {
		return i18n.Text(c, "badgeUnread", nil)
	}
	return ""
}

func badgeTone(tok theme.Tokens, accent ui.Color, o Options) theme.Tone {
	if o.Color.A != 0 {
		return tok.ToneFromSeed(o.Color)
	}
	if o.Presence != PresenceNone {
		switch o.Presence {
		case PresenceOnline:
			return tok.Status.Success
		case PresenceOffline:
			return tok.Status.Neutral
		case PresenceBusy:
			return tok.Status.Warning
		case PresenceDegraded:
			return tok.Accent.Brand
		case PresenceError:
			return tok.Status.Danger
		default:
			return theme.Tone{}
		}
	}
	switch o.Tone {
	case BadgeBrand:
		return tok.Accent.Brand
	case BadgeAccent:
		if accent.A != 0 && (tok.Mode == theme.AppearanceLight || accent != theme.DefaultAccent(tok.Mode, tok.Preset, tok.HighContrast)) {
			return tok.ToneFromSeed(accent)
		}
		return tok.Status.Info
	case BadgeSuccess:
		return tok.Status.Success
	case BadgeWarning:
		return tok.Status.Warning
	case BadgeNeutral:
		return tok.Status.Neutral
	default:
		return tok.Status.Danger
	}
}

func renderBadgeIndicator(c *ui.Context, tok theme.Tokens, o Options, text string, cutout ui.Color, ringWidth float32, corner bool) ui.Element {
	tone := badgeTone(tok, tok.AccentSeed(), o)
	if o.Dot || (text == "" && o.Icon == nil) {
		dotD := float32(8)
		if o.Size == BadgeSmall {
			dotD = 7
		} else if o.Overlap == BadgeCircular || o.Presence != PresenceNone {
			dotD = 10
		}
		total := dotD + 2*ringWidth
		bg, innerRing := tone.Mark, ui.Transparent
		if o.Color.A != 0 && !o.Disabled {
			host := cutout
			if host.A == 0 {
				host = o.CutoutColor
			}
			if host.A == 0 {
				host = *scopedCutoutColor(c)
			}
			backdrop := theme.Composite(host, tok.Surface.Canvas)
			bg = paintutil.FitInk(bg, backdrop, theme.ContrastNonText, tok.Text.Primary)
		}
		if o.Presence == PresenceOffline && o.Color.A == 0 {
			if tok.Mode == theme.AppearanceBlack {
				bg = tone.Mark.Mix(tok.Text.Primary, .35)
				innerRing = tone.Text
			} else {
				innerRing = tone.Border
			}
		}
		if o.Disabled {
			bg = tok.Disabled.Border
			if innerRing.A != 0 {
				innerRing = tok.Disabled.Text
			}
		}
		dot := ui.Box(c).Size(total, total).Shrink(0).Radius(theme.RadiusPill).Background(bg)
		if ringWidth > 0 && cutout.A != 0 {
			dot.Border(ringWidth, cutout)
		}
		if innerRing.A != 0 {
			inset := ringWidth + 0.5
			dot.DrawOver(func(p *ui.Painter, r ui.Rect) {
				if r.W > 2*inset && r.H > 2*inset {
					inner := ui.Rect{X: r.X + inset, Y: r.Y + inset, W: r.W - 2*inset, H: r.H - 2*inset}
					p.Stroke(inner, innerRing, theme.RadiusPill, theme.BorderWidthBase)
				}
			})
		}
		if o.Decorative {
			dot.AccessHidden(true)
		} else if summary := AccessibleSummary(c, o); summary != "" {
			dot.Role(ui.RoleStatus).Label(summary)
		} else {
			dot.AccessHidden(true)
		}
		return dot
	}

	bg, fg, edge := tone.Fill, tone.OnFill, ui.Transparent
	if o.Subtle {
		bg, fg, edge = tone.Surface, tone.Text, tone.Border
	}
	if o.Disabled {
		bg, fg = tok.Disabled.Surface, tok.Text.Muted
		if o.Subtle {
			edge = tok.Disabled.Border
		}
	}
	pillH := float32(18)
	fontSize := tok.Typography.Micro
	padX := float32(5)
	iconSize := float32(11)
	iconGap := float32(3)
	if o.Size == BadgeSmall {
		pillH = 15
		fontSize = max(9, tok.Typography.Micro-1)
		padX = 4
		iconSize = 9
		iconGap = 2
	}
	hasIcon := o.Icon != nil
	iconOnly := hasIcon && text == ""
	if iconOnly || (!hasIcon && utf8.RuneCountInString(text) <= 1) {
		padX = 0
	}
	totalH := pillH + 2*ringWidth
	isCount := text != "" && o.Text == "" && badgeHasCount(o)
	hasCutout := ringWidth > 0 && cutout.A != 0
	borderPad := float32(0)
	if edge.A != 0 && !hasCutout {
		borderPad = 2 * theme.BorderWidthBase
	}
	var contentW float32
	if text != "" {
		span := ui.Span{Text: text, Font: tok.Typography.UIFont, Size: fontSize, Weight: 600}
		if isCount {
			span.Features = "tnum"
		}
		textWidth, _ := c.MeasureText(0, span)
		contentW = textWidth
		if hasIcon {
			contentW += iconSize + iconGap
		}
	} else if hasIcon {
		contentW = iconSize
	}
	// Absolute corner overlays need an explicit intrinsic width, including the cutout ring.
	width := max(totalH, contentW+2*padX+2*ringWidth+borderPad)
	pill := ui.Row(c).Width(width).Height(totalH).Shrink(0).
		Padding(0, padX).Center().
		Radius(theme.RadiusPill).Background(bg)
	if hasIcon && text != "" {
		pill.Gap(iconGap)
	}
	if isCount {
		pill.Clip()
		lastWidth := ui.Local(pill, "count-width", func() float32 { return width })
		changing := *lastWidth != width || pill.Transitioning()
		*lastWidth = width
		pillLate := badgeDisabledState(pill)
		still := motion.Reduced(c, o.ReduceMotion) || o.Disabled || *pillLate || c.WindowHidden()
		watchBadgeMotion(c, pill, pillLate, !still && changing)
		if !still {
			pill.Transition(ui.ElementTransition{Position: corner, Width: true, Animation: &overlay.NumericPillTransition})
		}
	}
	if hasCutout {
		pill.Border(ringWidth, cutout)
		if edge.A != 0 {
			inset := ringWidth + theme.BorderWidthBase*0.5
			pill.DrawOver(func(p *ui.Painter, r ui.Rect) {
				if r.W > 2*inset && r.H > 2*inset {
					inner := ui.Rect{X: r.X + inset, Y: r.Y + inset, W: r.W - 2*inset, H: r.H - 2*inset}
					p.Stroke(inner, edge, theme.RadiusPill, theme.BorderWidthBase)
				}
			})
		}
	} else if edge.A != 0 {
		pill.Border(theme.BorderWidthBase, edge)
	}
	if o.Decorative {
		pill.AccessHidden(true)
	} else if o.Label != "" {
		pill.Label(o.Label)
		if iconOnly {
			pill.Tooltip(o.Label)
		}
	}
	pill.Children(func() {
		if hasIcon {
			ui.Icon(c, o.Icon).Size(iconSize, iconSize).TextColor(fg).Shrink(0).AccessHidden(true)
		}
		if text != "" {
			var lbl ui.Element
			if isCount {
				lbl = motion.NumericText(c, text, float64(o.Count), motion.NumericOptions{
					Tempo:        motion.NumericCompact,
					ReduceMotion: o.ReduceMotion || o.Disabled,
				})
			} else {
				lbl = ui.Text(c, text)
			}
			lbl.FontSize(fontSize).FontWeight(600).LineHeight(1).
				TextColor(fg).SingleLine().Shrink(0)
			if o.Decorative || o.Label != "" {
				lbl.AccessHidden(true)
			}
		}
	})
	return pill
}

// Badge renders a standalone inline count pill, text badge or status dot.
// When BadgeVisible(o) is false, an empty hidden placeholder is returned so
// callers can render Badge unconditionally inside dynamic rows.
func Badge(c *ui.Context, o Options) ui.Element {
	if !BadgeVisible(o) {
		return ui.Box(c).Size(0, 0).Shrink(0).AccessHidden(true)
	}
	ring := float32(0)
	if o.CutoutColor.A != 0 && !o.NoCutout {
		ring = 1.5
	}
	return renderBadgeIndicator(c, theme.TokensOf(c), o, BadgeDisplayText(o), o.CutoutColor, ring, false)
}

// StatusBadge renders an inline status dot paired with a text label (for
// example CLI, server, worker or build status rows). Invisible hides the dot
// and its inferred status, leaving the row label. Decorative hides the entire
// row from assistive technology.
func StatusBadge(c *ui.Context, label string, o Options) ui.Element {
	tok := theme.TokensOf(c)
	dotOpts := o
	dotOpts.Dot = true
	dotOpts.Decorative = true

	row := ui.Row(c).MinWidth(0).Gap(theme.SpaceInline).AlignItems(ui.Center).
		Disabled(o.Disabled).AccessHidden(o.Decorative)
	if !o.Decorative {
		acc := label
		if o.Label != "" {
			acc = o.Label
		} else if !o.Invisible && o.Presence != PresenceNone {
			status := PresenceText(c, o.Presence)
			if label == "" {
				acc = status
			} else if status != "" && !strings.Contains(label, status) {
				acc = i18n.Text(c, "presenceAccessible", map[string]any{"name": label, "status": status})
			}
		}
		if acc != "" {
			row.Label(acc)
		}
	}
	fg := tok.Text.Primary
	if o.Disabled {
		fg = tok.Text.Muted
	}
	row.Children(func() {
		if !o.Invisible {
			c.Key("dot")
			renderBadgeIndicator(c, tok, dotOpts, "", ui.Color{}, 0, false)
		}
		ui.Text(c, label).FontSize(tok.Typography.Body).TextColor(fg).MinWidth(0).SingleLine().Ellipsis("…").AccessHidden(true)
	})
	return row
}
