package badge

import (
	"math"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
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

var badgePillTransition = ui.Animation{Spring: ui.SpringOptions{Duration: 240 * time.Millisecond, Bounce: .14}}

// Options configures a standalone Badge, StatusBadge or corner BadgeBox.
//
// Counts, unread flags and presence states are caller-supplied facts; Badge
// never infers unread totals or polls network/process health on its own.
//
// Visibility rules:
//   - Invisible hides the badge immediately (or scales smoothly to 0 in BadgeBox)
//     while leaving target layout dimensions completely unchanged.
//   - Dot renders an unadorned circular indicator, ahead of Text and Count.
//   - Non-empty Text renders that exact short label ("NEW", "v2").
//   - Otherwise Count > 0 (or Count == 0 && ShowZero) formats Count capped by Max
//     (99 when Max == 0, uncapped when Max < 0).
//   - Presence != PresenceNone supplies a dot when there is no text or count.
//
// When Color.A > 0, Color seeds a solid tone in place of Tone or Presence,
// with automatically matched foreground ink for WCAG contrast.
// For BadgeBox, a zero CutoutColor uses the enclosing WithCutoutColor value
// or the theme canvas. NoCutout suppresses the ring.
type Options struct {
	Count        int
	Max          int
	ShowZero     bool
	Text         string
	Dot          bool
	Presence     BadgePresence
	Invisible    bool
	Tone         Tone
	Color        ui.Color
	Size         Size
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
	return !o.Invisible && (o.Dot || o.Presence != PresenceNone || o.Text != "" || badgeHasCount(o))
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
		return theme.ToneFromSeed(o.Color, tok.Mode, tok.HighContrast)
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
		if accent.A != 0 {
			return theme.ToneFromSeed(accent, tok.Mode, tok.HighContrast)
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
	tone := badgeTone(tok, c.Theme().Accent, o)
	if text == "" {
		dotD := float32(8)
		if o.Size == BadgeSmall {
			dotD = 7
		} else if o.Overlap == BadgeCircular || o.Presence != PresenceNone {
			dotD = 10
		}
		total := dotD + 2*ringWidth
		bg, innerRing := tone.Mark, ui.Transparent
		if o.Color.A != 0 {
			bg = tone.Fill
		}
		if o.Presence == PresenceOffline && o.Color.A == 0 {
			innerRing = tone.Border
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

	bg, fg := tone.Fill, tone.OnFill
	if o.Disabled {
		bg, fg = tok.Disabled.Surface, tok.Text.Muted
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
	isCount := o.Text == "" && badgeHasCount(o)
	span := ui.Span{Text: text, Font: c.Theme().Font, Size: fontSize, Weight: 600}
	if isCount {
		span.Features = "tnum"
	}
	textWidth, _ := c.MeasureText(0, span)
	// Absolute corner overlays need an explicit intrinsic width, including the cutout ring.
	pill := ui.Row(c).Width(max(totalH, textWidth+2*padX+2*ringWidth)).Height(totalH).Shrink(0).
		Padding(0, padX).Center().
		Radius(theme.RadiusPill).Background(bg)
	if isCount {
		pill.Clip()
		pillLate := watchLateDisable(c, pill, pillWidthChanged(c, pill, max(totalH, textWidth+2*padX+2*ringWidth)))
		still := o.ReduceMotion || c.Preferences().ReduceMotion || o.Disabled || pill.IsDisabled() || pillLate || c.WindowHidden()
		if !still {
			pill.Transition(ui.ElementTransition{Position: corner, Width: true, Animation: &badgePillTransition})
		}
	}
	if ringWidth > 0 && cutout.A != 0 {
		pill.Border(ringWidth, cutout)
	}
	if o.Decorative {
		pill.AccessHidden(true)
	} else if o.Label != "" {
		pill.Label(o.Label)
	}
	pill.Children(func() {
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
	return renderBadgeIndicator(c, theme.TokensFor(c.Theme()), o, BadgeDisplayText(o), o.CutoutColor, ring, false)
}

// StatusBadge renders an inline status dot paired with a text label (for
// example CLI, server, worker or build status rows). Invisible hides the dot
// and its inferred status, leaving the row label. Decorative hides the entire
// row from assistive technology.
func StatusBadge(c *ui.Context, label string, o Options) ui.Element {
	tok := theme.TokensFor(c.Theme())
	dotOpts := o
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
		ui.Text(c, label).FontSize(theme.FontBody).TextColor(fg).MinWidth(0).SingleLine().Ellipsis("…").AccessHidden(true)
	})
	return row
}

type badgeExitSnapshot struct {
	opts Options
	text string
}

type badgeLateDisableKey struct{}
type badgeLateHandleKey struct{}
type badgePillWidthKey struct{}

type badgePillWidthState struct {
	hasWidth  bool
	width     float32
	animUntil time.Time
}

func pillWidthChanged(c *ui.Context, pill ui.Element, w float32) bool {
	st := ui.Local(pill, badgePillWidthKey{}, func() badgePillWidthState { return badgePillWidthState{} })
	now := c.Now()
	if st.hasWidth && st.width != w {
		st.animUntil = now.Add(600 * time.Millisecond)
	}
	st.width = w
	st.hasWidth = true
	return !st.animUntil.IsZero() && now.Before(st.animUntil)
}

func watchLateDisable(c *ui.Context, el ui.Element, active bool) bool {
	late := ui.Local(el, badgeLateDisableKey{}, func() bool { return false })
	disabledNow := el.IsDisabled()
	if disabledNow {
		*late = true
	}
	if active || (*late && !disabledNow) {
		ref := handlepool.Local(c, el, badgeLateHandleKey{})
		el.Bind(ref)
		services := c.Services()
		el.Draw(func(_ *ui.Painter, _ ui.Rect) {
			target := c.Resolve(*ref)
			if !target.Valid() {
				return
			}
			d := target.IsDisabled()
			if d != *late {
				*late = d
				services.Invalidate()
			}
		})
	}
	return *late
}

// The target can create its own keyed children in the same scope.
type badgeBoxKey string

type cutoutScopeKey struct{}

func scopedCutoutColor(c *ui.Context) *ui.Color {
	return ui.Local(c.Root(), cutoutScopeKey{}, func() ui.Color { return ui.Color{} })
}

// WithCutoutColor supplies the painted backdrop for corner badges built
// synchronously inside build. Use it inside a card or panel's Children callback.
// A nested scope can supply a different backdrop. A zero color restores the
// theme canvas fallback. Explicit badge colors and NoCutout still take precedence.
func WithCutoutColor(c *ui.Context, color ui.Color, build func()) {
	current := scopedCutoutColor(c)
	previous := *current
	*current = color
	defer func() { *current = previous }()
	build()
}

// BadgeBox wraps target without changing target's layout dimensions and anchors
// a corner count, dot or presence badge over it. Toggling Invisible (or Count
// dropping to zero without ShowZero) scales the badge smoothly around its
// corner anchor and omits the overlay node once settled at zero. The overlay
// leaves pointer input to the target.
func BadgeBox(c *ui.Context, o Options, target func()) ui.Element {
	wrap := ui.Row(c).Shrink(0).Center().Disabled(o.Disabled)

	visible := BadgeVisible(o)
	last := ui.Local(wrap, "mila-badge-last", func() badgeExitSnapshot { return badgeExitSnapshot{} })

	targetScale := float32(0)
	if visible {
		targetScale = 1
	}
	wrapLate := watchLateDisable(c, wrap, !visible && last.text != "")
	var scale float32
	const scaleKey = "mila-badge-scale"
	reduceMotion := o.ReduceMotion || c.Preferences().ReduceMotion || wrap.IsDisabled() || wrapLate || c.WindowHidden() ||
		!wrap.InView()
	if reduceMotion {
		scale = wrap.Jump(scaleKey, targetScale)
	} else {
		anim := ui.Animation{Duration: 140 * time.Millisecond}
		if visible {
			anim = ui.Animation{Spring: ui.SpringOptions{Duration: 220 * time.Millisecond, Bounce: .12}}
		}
		scale = wrap.AnimateTo(scaleKey, targetScale, anim)
	}
	if !reduceMotion && scale > .01 && scale < .999 {
		watchLateDisable(c, wrap, true)
	}

	wrap.Children(func() {
		if target != nil {
			target()
		}
		if scale <= .01 {
			if !visible {
				*last = badgeExitSnapshot{}
			}
			return
		}

		if visible {
			*last = badgeExitSnapshot{opts: o, text: BadgeDisplayText(o)}
		}
		renderOpts := last.opts
		// The outgoing glyph is paint-only while it scales away.
		renderOpts.Decorative = renderOpts.Decorative || !visible

		tok := theme.TokensFor(c.Theme())
		cutout := renderOpts.CutoutColor
		if !renderOpts.NoCutout && cutout.A == 0 {
			cutout = *scopedCutoutColor(c)
			if cutout.A == 0 {
				cutout = tok.Surface.Canvas
			}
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

		c.Key(badgeBoxKey("indicator"))
		ind := renderBadgeIndicator(c, tok, renderOpts, last.text, cutout, ringWidth, true).Absolute().ZIndex(1).IgnoreInput(true)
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
		if scale < .999 || scale > 1.001 {
			ind.Scale(scale, scale)
		}
		x, y := badgeOffset(renderOpts.Offset[0]), badgeOffset(renderOpts.Offset[1])
		if x != 0 || y != 0 {
			ind.Translate(x, y)
		}
		ind.TranslatePercent(tx, ty)
	})
	return wrap
}

func badgeOffset(v float32) float32 {
	if v >= -math.MaxFloat32 && v <= math.MaxFloat32 {
		return v
	}
	return 0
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
// Invisible hides the presence indicator and its status from the accessible
// name while keeping the avatar visible.
func PresenceAvatar(c *ui.Context, o PresenceAvatarOptions) ui.Element {
	tok := theme.TokensFor(c.Theme())

	size := o.Size
	if !(size > 0 && size <= math.MaxFloat32) {
		size = 36
	}
	radius := size / 2
	overlap := BadgeCircular
	if o.Shape == AvatarTile {
		radius = max(6, min(10, size*0.24))
		overlap = BadgeRectangular
	}

	bg, fg := o.Background, o.Foreground
	if bg.A == 0 {
		bg = tok.Surface.Base
	}
	if fg.A == 0 {
		fg = tok.Text.Primary
		if o.Background.A != 0 {
			face := theme.Composite(bg, tok.Surface.Canvas)
			fg = theme.ToneFromSeed(face, tok.Mode, tok.HighContrast).OnFill
			// The supplied avatar background stays intact even if the recipe
			// had to darken its solid fill near the contrast crossover.
			if theme.ContrastRatio(fg, face) < theme.ContrastNormalText {
				fg = theme.ToneFromSeed(fg, tok.Mode, tok.HighContrast).OnFill
			}
		}
	}
	if o.Disabled {
		bg, fg = tok.Disabled.Surface, tok.Text.Muted
	}

	badgeSize := BadgeMedium
	if size < 28 {
		badgeSize = BadgeSmall
	}
	bo := Options{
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

	box := BadgeBox(c, bo, func() {
		host := ui.Box(c).Size(size, size).Radius(radius).Clip().Shrink(0).Center().Background(bg)
		if o.Shape == AvatarTile || (tok.Mode == theme.AppearanceBlack && o.Background.A == 0) {
			host.Border(theme.BorderWidthBase, tok.Border.Base)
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
		return box.AccessHidden(true)
	}
	accLabel := o.Name
	if !o.Invisible {
		status := o.StatusLabel
		if status == "" && o.Presence != PresenceNone {
			status = PresenceText(c, o.Presence)
		}
		if accLabel == "" {
			accLabel = status
		} else if status != "" {
			accLabel = i18n.Text(c, "presenceAccessible", map[string]any{"name": o.Name, "status": status})
		}
	}
	if accLabel != "" {
		box.Role(ui.RoleImage).Label(accLabel)
	}
	return box
}
