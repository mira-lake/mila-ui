package badge

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/theme"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// BadgeTone selects a semantic fill from the current Appearance.
type BadgeTone uint8

const (
	BadgeDanger BadgeTone = iota
	BadgeBrand
	BadgeAccent
	BadgeSuccess
	BadgeWarning
	BadgeNeutral
)

// BadgeAnchor selects which corner of the target box BadgeBox overlays.
// Start and End follow the current layout direction (LTR or RTL).
type BadgeAnchor uint8

const (
	BadgeTopEnd BadgeAnchor = iota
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

// BadgeSize selects standard (18 DIP) or compact (15 DIP) pill geometry.
// BadgeSmall fits 14-16 DIP navigation, menu and toolbar icons without crowding.
type BadgeSize uint8

const (
	BadgeMedium BadgeSize = iota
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
	// BadgeDefaultMax caps positive Count values at "99+" when BadgeOptions.Max == 0.
	BadgeDefaultMax = 99
	// BadgeNoMax disables Count overflow capping when assigned to BadgeOptions.Max.
	BadgeNoMax = -1

	badgeCircularInsetPct float32 = 14.64466
)

// BadgeOptions configures a standalone Badge, StatusBadge or corner BadgeBox.
//
// Counts, unread flags and presence states are caller-supplied facts; Badge
// never infers unread totals or polls network/process health on its own.
//
// Visibility rules:
//   - Invisible hides the badge immediately (or scales smoothly to 0 in BadgeBox)
//     while leaving target layout dimensions completely unchanged.
//   - Presence != PresenceNone shows a presence indicator (dot by default unless
//     Text is non-empty or Count > 0).
//   - Dot renders an unadorned circular indicator.
//   - Non-empty Text renders that exact short label ("NEW", "v2").
//   - Otherwise Count > 0 (or Count == 0 && ShowZero) formats Count capped by Max
//     (99 when Max == 0, uncapped when Max < 0). Count <= 0 without ShowZero hides.
//
// When Color is non-zero (Color.A > 0), its opaque RGB fill overrides Tone and
// selects light or dark foreground ink automatically for WCAG contrast.
type BadgeOptions struct {
	Count        int
	Max          int
	ShowZero     bool
	Text         string
	Dot          bool
	Presence     BadgePresence
	Invisible    bool
	Tone         BadgeTone
	Color        ui.Color
	Size         BadgeSize
	Anchor       BadgeAnchor
	AnchorSet    bool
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

// PresenceBadge returns a corner BadgeOptions preconfigured for circular avatars
// or endpoint tiles (bottom-end circular rim dot).
func PresenceBadge(presence BadgePresence) BadgeOptions {
	return BadgeOptions{
		Presence: presence,
		Dot:      true,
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

func badgeIsDot(o BadgeOptions) bool {
	if o.Dot {
		return true
	}
	if o.Presence != PresenceNone && o.Text == "" && o.Count <= 0 && !o.ShowZero {
		return true
	}
	return false
}

// BadgeDisplayText returns the visible text rendered inside a pill badge, or ""
// when o renders as a dot or is currently hidden.
func BadgeDisplayText(o BadgeOptions) string {
	if o.Invisible || badgeIsDot(o) {
		return ""
	}
	if o.Text != "" {
		return o.Text
	}
	if o.Count > 0 || (o.Count == 0 && o.ShowZero) {
		return FormatBadgeCount(max(0, o.Count), o.Max)
	}
	return ""
}

// BadgeVisible reports whether o currently displays a visible indicator.
func BadgeVisible(o BadgeOptions) bool {
	if o.Invisible {
		return false
	}
	if badgeIsDot(o) {
		return true
	}
	return BadgeDisplayText(o) != ""
}

// AccessibleSummary returns the visible badge's accessible description, preferring
// an explicit label, then display text, presence or an unread-dot description.
// Invisible or empty badges return an empty string.
func AccessibleSummary(c *ui.Context, o BadgeOptions) string {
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

func badgeContrastInk(fill ui.Color) ui.Color {
	lum := theme.RelativeLuminance(fill)
	darkInk := ui.Hex("#111110")
	darkLum := theme.RelativeLuminance(darkInk)
	if (lum+.05)/(darkLum+.05) >= 1.05/(lum+.05) {
		return darkInk
	}
	return ui.RGB(255, 255, 255)
}

type badgeResolvedColors struct {
	bg, fg    ui.Color
	innerRing ui.Color
}

func resolveBadgeColors(c *ui.Context, o BadgeOptions) badgeResolvedColors {
	t := c.Theme()
	p := theme.Colors(t.Dark)

	var out badgeResolvedColors
	switch {
	case o.Color.A != 0:
		fill := o.Color.Alpha(1)
		out = badgeResolvedColors{bg: fill, fg: badgeContrastInk(fill)}

	case o.Presence != PresenceNone:
		switch o.Presence {
		case PresenceOnline:
			fill := ui.Hex("#269952")
			if t.Dark {
				fill = ui.Hex("#45c06f")
			}
			out = badgeResolvedColors{bg: fill, fg: badgeContrastInk(fill)}
		case PresenceOffline:
			fill := ui.Hex("#8e8a80")
			ring := ui.Hex("#6d6a62")
			if t.Dark {
				fill = ui.Hex("#78756d")
				ring = ui.Hex("#9c988e")
			}
			out = badgeResolvedColors{bg: fill, fg: ui.Hex("#ffffff"), innerRing: ring}
		case PresenceBusy:
			fill := ui.Hex("#c2780c")
			if t.Dark {
				fill = ui.Hex("#e09f3e")
			}
			out = badgeResolvedColors{bg: fill, fg: badgeContrastInk(fill)}
		case PresenceDegraded:
			fill := p.Brand
			if t.Dark {
				fill = ui.Hex("#d97757")
			}
			out = badgeResolvedColors{bg: fill, fg: badgeContrastInk(fill)}
		case PresenceError:
			fill := ui.Hex("#c23b47")
			if t.Dark {
				fill = ui.Hex("#e5484d")
			}
			out = badgeResolvedColors{bg: fill, fg: ui.Hex("#ffffff")}
		}

	default:
		switch o.Tone {
		case BadgeBrand:
			fill := p.Brand
			if t.Dark {
				fill = ui.Hex("#c45a3b")
			}
			out = badgeResolvedColors{bg: fill, fg: ui.Hex("#ffffff")}
		case BadgeAccent:
			out = badgeResolvedColors{bg: t.Accent, fg: t.AccentText}
		case BadgeSuccess:
			fill := ui.Hex("#2c704b")
			if t.Dark {
				fill = ui.Hex("#2e7d52")
			}
			out = badgeResolvedColors{bg: fill, fg: ui.Hex("#ffffff")}
		case BadgeWarning:
			fill := ui.Hex("#9c5f00")
			if t.Dark {
				fill = ui.Hex("#a66705")
			}
			out = badgeResolvedColors{bg: fill, fg: ui.Hex("#ffffff")}
		case BadgeNeutral:
			fill := ui.Hex("#6f6c64")
			if t.Dark {
				fill = ui.Hex("#5b5953")
			}
			out = badgeResolvedColors{bg: fill, fg: ui.Hex("#ffffff")}
		default: // BadgeDanger
			fill := p.DestructiveFill
			if t.Dark {
				fill = ui.Hex("#d6424e")
			}
			out = badgeResolvedColors{bg: fill, fg: p.OnDestructive}
		}
	}

	if o.Disabled {
		out.bg = theme.ScaleAlpha(out.bg, .48)
		out.fg = theme.ScaleAlpha(out.fg, .65)
		out.innerRing = theme.ScaleAlpha(out.innerRing, .48)
	}
	return out
}

func renderBadgeIndicator(c *ui.Context, o BadgeOptions, text string, isDot bool, cutout ui.Color, ringWidth float32) ui.Element {
	colors := resolveBadgeColors(c, o)

	if isDot {
		dotD := float32(8)
		if o.Size == BadgeSmall {
			dotD = 7
		} else if o.Overlap == BadgeCircular || o.Presence != PresenceNone {
			dotD = 10
		}
		total := dotD + 2*ringWidth
		dot := ui.Box(c).Size(total, total).Shrink(0).Radius(999).Background(colors.bg)
		if ringWidth > 0 && cutout.A != 0 {
			dot.Border(ringWidth, cutout)
		}
		if colors.innerRing.A != 0 {
			inset := ringWidth + 0.5
			innerTone := colors.innerRing
			dot.DrawOver(func(p *ui.Painter, r ui.Rect) {
				if r.W > 2*inset && r.H > 2*inset {
					inner := ui.Rect{X: r.X + inset, Y: r.Y + inset, W: r.W - 2*inset, H: r.H - 2*inset}
					p.Stroke(inner, innerTone.Alpha(.55), 999, 1)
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

	pillH := float32(18)
	fontSize := float32(11)
	padX := float32(5)
	if o.Size == BadgeSmall {
		pillH = 15
		fontSize = 10
		padX = 4
	}
	if utf8.RuneCountInString(text) <= 1 {
		padX = 0
	}
	totalH := pillH + 2*ringWidth
	textWidth, _ := c.MeasureText(0, ui.Span{Text: text, Font: c.Theme().Font, Size: fontSize, Weight: 600})
	// Absolute corner overlays need an explicit intrinsic width, including the cutout ring.
	pill := ui.Row(c).Width(max(totalH, textWidth+2*padX+2*ringWidth)).Height(totalH).Shrink(0).
		Padding(0, padX).Center().
		Radius(999).Background(colors.bg)
	if ringWidth > 0 && cutout.A != 0 {
		pill.Border(ringWidth, cutout)
	}
	if o.Decorative {
		pill.AccessHidden(true)
	} else if o.Label != "" {
		pill.Label(o.Label)
	}
	pill.Children(func() {
		lbl := ui.Text(c, text).FontSize(fontSize).FontWeight(600).LineHeight(1).
			TextColor(colors.fg).SingleLine().Shrink(0)
		if o.Decorative || o.Label != "" {
			lbl.AccessHidden(true)
		}
	})
	return pill
}

// Badge renders a standalone inline count pill, text badge or status dot.
// When BadgeVisible(o) is false, an empty hidden placeholder is returned so
// callers can render Badge unconditionally inside dynamic rows.
func Badge(c *ui.Context, o BadgeOptions) ui.Element {
	if !BadgeVisible(o) {
		return ui.Box(c).Size(0, 0).Shrink(0).AccessHidden(true)
	}
	ring := float32(0)
	if o.CutoutColor.A != 0 && !o.NoCutout {
		ring = 1.5
	}
	return renderBadgeIndicator(c, o, BadgeDisplayText(o), badgeIsDot(o), o.CutoutColor, ring)
}

// StatusBadge renders an inline status dot paired with a text label (for
// example CLI, server, worker or build status rows).
func StatusBadge(c *ui.Context, label string, o BadgeOptions) ui.Element {
	t := c.Theme()
	p := theme.Colors(t.Dark)
	dotOpts := o
	if !badgeIsDot(dotOpts) && dotOpts.Text == "" && dotOpts.Count == 0 {
		dotOpts.Dot = true
	}
	dotOpts.Decorative = true
	dotOpts.NoCutout = true

	row := ui.Row(c).MinWidth(0).Gap(theme.SpaceInline).AlignItems(ui.Center).Disabled(o.Disabled)
	if !o.Decorative {
		acc := label
		if o.Label != "" {
			acc = o.Label
		} else if o.Presence != PresenceNone {
			status := PresenceText(c, o.Presence)
			if status != "" && !strings.Contains(label, status) {
				acc = i18n.Text(c, "presenceAccessible", map[string]any{"name": label, "status": status})
			}
		}
		if acc != "" {
			row.Label(acc)
		}
	}
	fg := t.Text
	if o.Disabled {
		fg = p.Muted
	}
	row.Children(func() {
		if !o.Invisible {
			c.Key("dot")
			renderBadgeIndicator(c, dotOpts, "", true, ui.Color{}, 0)
		}
		ui.Text(c, label).FontSize(theme.FontBody).TextColor(fg).MinWidth(0).SingleLine().Ellipsis("…").AccessHidden(!o.Decorative)
	})
	return row
}

type badgeExitSnapshot struct {
	text  string
	isDot bool
}

// BadgeBox wraps target without changing target's layout dimensions and anchors
// a corner count, dot or presence badge over it. Toggling Invisible (or Count
// dropping to zero without ShowZero) scales the badge smoothly around its
// corner anchor and omits the overlay node once settled at zero.
func BadgeBox(c *ui.Context, o BadgeOptions, target func()) ui.Element {
	wrap := ui.Row(c).Shrink(0).Center().Disabled(o.Disabled)

	visible := BadgeVisible(o)
	last := ui.Local(wrap, "mila-badge-last", func() badgeExitSnapshot { return badgeExitSnapshot{} })
	if visible {
		last.text = BadgeDisplayText(o)
		last.isDot = badgeIsDot(o)
	}

	targetScale := float32(0)
	if visible {
		targetScale = 1
	}
	var scale float32
	if o.ReduceMotion || c.Preferences().ReduceMotion {
		scale = targetScale
	} else {
		anim := ui.Animation{Duration: 140 * time.Millisecond}
		if visible {
			anim = ui.Animation{Spring: ui.SpringOptions{Duration: 220 * time.Millisecond, Bounce: .12}}
		}
		scale = wrap.AnimateTo("mila-badge-scale", targetScale, anim)
	}

	wrap.Children(func() {
		if target != nil {
			c.Key("target")
			target()
		}
		if scale <= .01 {
			return
		}

		renderOpts := o
		renderOpts.Invisible = false
		text := BadgeDisplayText(renderOpts)
		isDot := badgeIsDot(renderOpts)
		if !visible {
			// Preserve the outgoing pill/dot glyph while scaling down to 0.
			text = last.text
			isDot = last.isDot
		}

		cutout := renderOpts.CutoutColor
		if cutout.A == 0 && !renderOpts.NoCutout {
			cutout = c.Theme().Background
		}
		ringWidth := float32(0)
		if !renderOpts.NoCutout && cutout.A != 0 {
			ringWidth = 2
			if renderOpts.Size == BadgeSmall {
				ringWidth = 1.5
			}
		}

		anchor := renderOpts.Anchor
		if renderOpts.Presence != PresenceNone && !renderOpts.AnchorSet && anchor == BadgeTopEnd {
			anchor = BadgeBottomEnd
		}
		insetPct := float32(0)
		if renderOpts.Overlap == BadgeCircular {
			insetPct = badgeCircularInsetPct
		}

		rtl := c.Direction() == ui.RightToLeft
		onRight := (anchor == BadgeTopEnd || anchor == BadgeBottomEnd) != rtl
		onBottom := anchor == BadgeBottomEnd || anchor == BadgeBottomStart

		c.Key("badge")
		ind := renderBadgeIndicator(c, renderOpts, text, isDot, cutout, ringWidth).Absolute().ZIndex(1)
		tx, ty := float32(-50), float32(-50)
		if onRight {
			ind.RightPercent(insetPct)
			tx = 50
		} else {
			ind.LeftPercent(insetPct)
		}
		if onBottom {
			ind.BottomPercent(insetPct)
			ty = 50
		} else {
			ind.TopPercent(insetPct)
		}
		if renderOpts.Offset != ([2]float32{}) {
			ind.Translate(renderOpts.Offset[0], renderOpts.Offset[1])
		}
		if scale < .999 || scale > 1.001 {
			ind.Scale(scale, scale)
		}
		ind.TranslatePercent(tx, ty)
	})
	return wrap
}

func avatarInitials(name string) string {
	for _, r := range name {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return string(unicode.ToUpper(r))
		}
	}
	return "?"
}

// PresenceAvatar renders a circular collaborator avatar or rounded-square
// CLI/server tile with a bottom-end presence badge and surface cutout ring.
func PresenceAvatar(c *ui.Context, o PresenceAvatarOptions) ui.Element {
	t := c.Theme()
	p := theme.Colors(t.Dark)

	size := o.Size
	if size <= 0 {
		size = 36
	}
	radius := size / 2
	overlap := BadgeCircular
	if o.Shape == AvatarTile {
		radius = max(6, min(10, size*0.24))
		overlap = BadgeRectangular
	}

	bg := o.Background
	if bg.A == 0 {
		if t.Dark {
			bg = ui.Hex("#3a3935")
		} else {
			bg = ui.Hex("#dcd8ce")
		}
	}
	fg := o.Foreground
	if fg.A == 0 {
		fg = t.Text
		if o.Background.A != 0 {
			fg = badgeContrastInk(bg)
		}
	}
	if o.Disabled {
		bg = theme.ScaleAlpha(bg, .55)
		fg = p.Muted
	}

	badgeSize := BadgeMedium
	if size < 28 {
		badgeSize = BadgeSmall
	}
	bo := BadgeOptions{
		Presence:     o.Presence,
		Dot:          o.Presence != PresenceNone,
		Invisible:    o.Invisible || o.Presence == PresenceNone,
		Size:         badgeSize,
		Anchor:       BadgeBottomEnd,
		AnchorSet:    true,
		Overlap:      overlap,
		CutoutColor:  o.CutoutColor,
		Decorative:   true,
		Disabled:     o.Disabled,
		ReduceMotion: o.ReduceMotion,
	}

	status := o.StatusLabel
	if status == "" && o.Presence != PresenceNone && !o.Invisible {
		status = PresenceText(c, o.Presence)
	}
	accLabel := o.Name
	if accLabel != "" && status != "" {
		accLabel = i18n.Text(c, "presenceAccessible", map[string]any{"name": o.Name, "status": status})
	} else if accLabel == "" {
		accLabel = status
	}

	box := BadgeBox(c, bo, func() {
		host := ui.Box(c).Size(size, size).Radius(radius).Clip().Shrink(0).Center().Background(bg)
		if o.Shape == AvatarTile {
			host.Border(1, t.Border.Alpha(.75))
		}
		host.AccessHidden(true)
		host.Children(func() {
			switch {
			case o.Image != nil:
				ui.Image(c, o.Image).Fit(ui.Cover).Size(size, size).AccessHidden(true)
			case o.Icon != nil:
				iconSz := max(14, min(22, size*0.48))
				ui.Icon(c, o.Icon).Size(iconSz, iconSz).TextColor(fg).AccessHidden(true)
			default:
				mono := o.Monogram
				if mono == "" {
					mono = avatarInitials(o.Name)
				}
				ui.Text(c, mono).FontSize(max(11, size*0.40)).FontWeight(600).
					TextColor(fg).SingleLine().AccessHidden(true)
			}
		})
	})
	if o.Decorative {
		box.AccessHidden(true)
	} else if accLabel != "" {
		box.Role(ui.RoleImage).Label(accLabel)
	}
	return box
}
