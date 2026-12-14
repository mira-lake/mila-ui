package badge

import (
	"strconv"
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Tone selects a semantic fill from the current Appearance.
type Tone uint8

const (
	// BadgeDanger selects the danger status tone.
	BadgeDanger Tone = iota
	// BadgeBrand selects the brand accent tone.
	BadgeBrand
	// BadgeAccent selects the active window accent or dark info tone.
	BadgeAccent
	// BadgeSuccess selects the success status tone.
	BadgeSuccess
	// BadgeWarning selects the warning status tone.
	BadgeWarning
	// BadgeNeutral selects the neutral status tone.
	BadgeNeutral
)

// BadgeAnchor selects which corner of the target box BadgeBox overlays.
// Start and End follow the current layout direction (LTR or RTL).
// Zero (BadgeAnchorAuto) defaults to BadgeBottomEnd for presence badges and
// BadgeTopEnd for count, text, and icon badges.
type BadgeAnchor uint8

const (
	// BadgeAnchorAuto selects BadgeBottomEnd for presence badges and BadgeTopEnd otherwise.
	BadgeAnchorAuto BadgeAnchor = iota
	// BadgeTopEnd places the badge at the top inline-end corner.
	BadgeTopEnd
	// BadgeBottomEnd places the badge at the bottom inline-end corner.
	BadgeBottomEnd
	// BadgeTopStart places the badge at the top inline-start corner.
	BadgeTopStart
	// BadgeBottomStart places the badge at the bottom inline-start corner.
	BadgeBottomStart
)

// BadgeOverlap tunes corner placement for rectangular vs circular hosts.
// BadgeCircular insets the corner anchor to the 45-degree rim (~14.64%) so
// presence dots and count pills sit cleanly on circular avatars or round icons.
type BadgeOverlap uint8

const (
	// BadgeRectangular anchors to the outer rectangular corner.
	BadgeRectangular BadgeOverlap = iota
	// BadgeCircular insets the corner anchor onto the 45-degree circular rim.
	BadgeCircular
)

// Size selects standard (18 DIP) or compact (15 DIP) pill geometry.
// BadgeSmall fits 14-16 DIP navigation, menu and toolbar icons without crowding.
type Size uint8

const (
	// BadgeMedium selects standard 18-DIP pills and 8-10-DIP dots.
	BadgeMedium Size = iota
	// BadgeSmall selects compact 15-DIP pills and 7-DIP dots.
	BadgeSmall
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
	// BadgeDefaultMax caps positive Count values at "99+" when Options.Max == 0.
	BadgeDefaultMax = 99
	// BadgeNoMax disables Count overflow capping when assigned to Options.Max.
	BadgeNoMax = -1

	badgeCircularInsetPct float32 = 14.64466
)

// Item is a resolved, comparable badge specification used by visibility and
// accessibility helpers as well as list-driven hosts.
type Item struct {
	Count       int
	Max         int
	ShowZero    bool
	Text        string
	Icon        *ui.SVG
	Subtle      bool
	Dot         bool
	Presence    BadgePresence
	Invisible   bool
	Tone        Tone
	Color       s.Color
	Size        Size
	Anchor      BadgeAnchor
	Overlap     BadgeOverlap
	Offset      [2]float32
	CutoutColor s.Color
	NoCutout    bool
	Label       string
	Decorative  bool
}

// AvatarItem is a resolved, comparable presence avatar specification for
// list-driven hosts.
type AvatarItem struct {
	Name        string
	Monogram    string
	Icon        *ui.SVG
	Image       *ui.Bitmap
	Background  s.Color
	Foreground  s.Color
	Shape       AvatarShape
	Size        float32
	Presence    BadgePresence
	Invisible   bool
	CutoutColor s.Color
	StatusLabel string
	Decorative  bool
}

// Options configures a standalone Badge, Count, Text, StatusBadge or corner
// BadgeBox.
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
// When Color evaluates to a color with A > 0, it seeds a solid tone in place of
// Tone or Presence, with matched foreground ink for pills and a contrast-fitted
// mark for dots. For BadgeBox, a zero CutoutColor uses the enclosing
// WithCutoutColor value or the theme canvas. NoCutout suppresses the ring.
type Options struct {
	Max         int
	ShowZero    bool
	Text        prop.Text
	Icon        func() *ui.SVG
	Subtle      bool
	Dot         bool
	Presence    func() BadgePresence
	Invisible   prop.Bool
	Tone        func() Tone
	Color       func() s.Color
	Size        Size
	Anchor      BadgeAnchor
	Overlap     BadgeOverlap
	Offset      [2]float32
	CutoutColor func() s.Color
	NoCutout    bool
	Label       prop.Text
	Decorative  bool
}

// PresenceAvatarOptions configures a collaborator avatar or CLI/server node
// tile paired with a corner presence indicator and surface cutout ring.
type PresenceAvatarOptions struct {
	Monogram    prop.Text
	Icon        func() *ui.SVG
	Image       func() *ui.Bitmap
	Background  func() s.Color
	Foreground  func() s.Color
	Shape       AvatarShape
	Size        float32
	Presence    func() BadgePresence
	Invisible   prop.Bool
	CutoutColor func() s.Color
	StatusLabel prop.Text
	Decorative  bool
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

func resolveItem(count int, textOverride func() string, o Options) Item {
	text := prop.ReadText(o.Text)
	if textOverride != nil {
		text = textOverride()
	}
	var icon *ui.SVG
	if o.Icon != nil {
		icon = o.Icon()
	}
	var presence BadgePresence
	if o.Presence != nil {
		presence = o.Presence()
	}
	var tone Tone
	if o.Tone != nil {
		tone = o.Tone()
	}
	var col s.Color
	if o.Color != nil {
		col = o.Color()
	}
	var cutout s.Color
	if o.CutoutColor != nil {
		cutout = o.CutoutColor()
	}
	return Item{
		Count:       count,
		Max:         o.Max,
		ShowZero:    o.ShowZero,
		Text:        text,
		Icon:        icon,
		Subtle:      o.Subtle,
		Dot:         o.Dot,
		Presence:    presence,
		Invisible:   prop.ReadBool(o.Invisible),
		Tone:        tone,
		Color:       col,
		Size:        o.Size,
		Anchor:      o.Anchor,
		Overlap:     o.Overlap,
		Offset:      o.Offset,
		CutoutColor: cutout,
		NoCutout:    o.NoCutout,
		Label:       prop.ReadText(o.Label),
		Decorative:  o.Decorative,
	}
}

// PresenceBadge returns a corner Options preconfigured for circular avatars
// or endpoint tiles (bottom-end circular rim dot). PresenceNone hides the indicator.
func PresenceBadge(presence BadgePresence) Options {
	if presence == PresenceNone {
		return Options{
			Anchor:  BadgeBottomEnd,
			Overlap: BadgeCircular,
		}
	}
	return Options{
		Presence: func() BadgePresence { return presence },
		Dot:      true,
		Anchor:   BadgeBottomEnd,
		Overlap:  BadgeCircular,
	}
}

// PresenceText returns the localized human-readable label for a BadgePresence.
// Call PresenceTextIn with a captured *ui.Context when evaluating inside a
// reactive binding that may flush outside a window turn.
func PresenceText(presence BadgePresence) string {
	if presence == PresenceNone {
		return ""
	}
	return PresenceTextIn(ui.Current(), presence)
}

// PresenceTextIn returns the localized human-readable label for presence using
// locale from c (or the library default locale when c is nil).
func PresenceTextIn(c *ui.Context, presence BadgePresence) string {
	loc := i18n.ResolveLocaleIn(c)
	switch presence {
	case PresenceOnline:
		return i18n.TextFor(loc, "presenceOnline", nil)
	case PresenceOffline:
		return i18n.TextFor(loc, "presenceOffline", nil)
	case PresenceBusy:
		return i18n.TextFor(loc, "presenceBusy", nil)
	case PresenceDegraded:
		return i18n.TextFor(loc, "presenceDegraded", nil)
	case PresenceError:
		return i18n.TextFor(loc, "presenceError", nil)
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

func itemHasCount(v Item) bool {
	return v.Count > 0 || (v.Count == 0 && v.ShowZero)
}

// BadgeDisplayText returns the visible text rendered inside a pill badge, or ""
// when v renders as a dot or is currently hidden.
func BadgeDisplayText(v Item) string {
	if v.Invisible || v.Dot {
		return ""
	}
	if v.Text != "" {
		return v.Text
	}
	if itemHasCount(v) {
		return FormatBadgeCount(v.Count, v.Max)
	}
	return ""
}

// BadgeVisible reports whether v currently displays a visible indicator.
func BadgeVisible(v Item) bool {
	return !v.Invisible && (v.Dot || v.Presence != PresenceNone || v.Icon != nil || v.Text != "" || itemHasCount(v))
}

// AccessibleSummary returns the visible badge's accessible description, preferring
// an explicit label, then display text, presence or an unread-dot description.
// Invisible or empty badges return an empty string. Decorative suppresses the
// rendered indicator's accessibility node, so a parent can expose this summary.
// Call AccessibleSummaryIn with a captured *ui.Context when evaluating inside a
// reactive binding that may flush outside a window turn.
func AccessibleSummary(v Item) string {
	if !BadgeVisible(v) {
		return ""
	}
	if v.Label != "" {
		return v.Label
	}
	if txt := BadgeDisplayText(v); txt != "" {
		return txt
	}
	return AccessibleSummaryIn(ui.Current(), v)
}

// AccessibleSummaryIn returns the visible badge's accessible description using
// locale from c (or the library default locale when c is nil).
func AccessibleSummaryIn(c *ui.Context, v Item) string {
	if !BadgeVisible(v) {
		return ""
	}
	if v.Label != "" {
		return v.Label
	}
	if txt := BadgeDisplayText(v); txt != "" {
		return txt
	}
	if v.Presence != PresenceNone {
		return PresenceTextIn(c, v.Presence)
	}
	if v.Dot {
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "badgeUnread", nil)
	}
	return ""
}

func badgeTone(tok *theme.Tokens, accent s.Color, v Item) theme.Tone {
	seed := paintutil.TokenColor(tok, v.Color)
	if seed.A != 0 {
		return tok.ToneFromSeed(seed)
	}
	if v.Presence != PresenceNone {
		switch v.Presence {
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
	switch v.Tone {
	case BadgeBrand:
		return tok.Accent.Brand
	case BadgeAccent:
		accent = paintutil.TokenColor(tok, accent)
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

const (
	shapeVisible int = 1 << iota
	shapeDot
	shapeCount
	shapeIcon
	shapeText
	shapeIconOnly
	shapeLabel
	shapeDecor
)

func classifyIndicator(v Item, text string) int {
	if !BadgeVisible(v) && text == "" {
		return 0
	}
	isDot := v.Dot || (text == "" && v.Icon == nil)
	if isDot {
		k := shapeVisible | shapeDot
		if v.Decorative {
			k |= shapeDecor
		}
		return k
	}
	hasIcon := v.Icon != nil
	hasText := text != ""
	isCount := hasText && v.Text == "" && itemHasCount(v)
	k := shapeVisible
	if isCount {
		k |= shapeCount
	}
	if hasIcon {
		k |= shapeIcon
	}
	if hasText {
		k |= shapeText
	}
	if hasIcon && !hasText {
		k |= shapeIconOnly
	}
	if v.Label != "" {
		k |= shapeLabel
	}
	if v.Decorative {
		k |= shapeDecor
	}
	return k
}

type indicatorEnv struct {
	item      Item
	text      string
	cutout    s.Color
	ringWidth float32
}

func renderIndicator(
	c *ui.Context,
	tokens ui.Reader[*theme.Tokens],
	disabled ui.Reader[bool],
	readEnv func() indicatorEnv,
	envDyn bool,
	cutoutScope func() s.Color,
	corner bool,
) ui.Element {
	if !envDyn {
		initEnv := readers.UntrackValue(readEnv)
		initKey := classifyIndicator(initEnv.item, initEnv.text)
		if initKey&shapeVisible == 0 {
			return ui.Box().Style(s.Width(0), s.Height(0), s.NoShrink(true)).AccessHidden(true)
		}
		return buildIndicatorNode(c, tokens, disabled, readEnv, false, initKey, cutoutScope, corner)
	}

	row := ui.Row().Style(s.Direction(s.Horizontal), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center))
	if tokens == nil {
		tokens = paintutil.ObserveTheme(row)
	}
	if disabled == nil {
		disabled = paintutil.EffectiveDisabled(row)
	}
	return row.Children(func() {
		mount.KeyedInt(func() int {
			env := readEnv()
			return classifyIndicator(env.item, env.text)
		}, func(k int) {
			if k&shapeVisible == 0 {
				ui.Box().Style(s.Width(0), s.Height(0), s.NoShrink(true)).AccessHidden(true)
				return
			}
			buildIndicatorNode(c, tokens, disabled, readEnv, true, k, cutoutScope, corner)
		})
	})
}

func outsideRing(float32, float32, ui.Rect) bool { return false }

func indicatorInk(tok *theme.Tokens, v Item, isDisabled bool) s.Color {
	if isDisabled {
		return tok.Text.Muted
	}
	tone := badgeTone(tok, tok.AccentSeed(), v)
	if v.Subtle {
		return tone.Text
	}
	return tone.OnFill
}

func buildIndicatorNode(
	c *ui.Context,
	tokens ui.Reader[*theme.Tokens],
	disabled ui.Reader[bool],
	readEnv func() indicatorEnv,
	envDyn bool,
	key int,
	cutoutScope func() s.Color,
	corner bool,
) ui.Element {
	alive := true
	ui.OnCleanup(func() { alive = false })

	var innerRingColor s.Color
	var innerRingInset float32
	var ringOverlay ui.Element

	mountRing := func() {
		ui.Box().Style(paintutil.CanvasStyle).HitTest(outsideRing).AccessHidden(true).DimDisabled(false).Ref(&ringOverlay).DrawOver(func(p *ui.Painter, r ui.Rect) {
			if innerRingColor.A == 0 {
				return
			}
			inset := innerRingInset
			if r.W > 2*inset && r.H > 2*inset {
				inner := ui.Rect{X: r.X + inset, Y: r.Y + inset, W: r.W - 2*inset, H: r.H - 2*inset}
				p.Border(inner, innerRingColor, theme.BorderWidthBase, theme.RadiusPill)
			}
		})
	}

	if key&shapeDot != 0 {
		dot := ui.Box()
		if tokens == nil {
			tokens = paintutil.ObserveTheme(dot)
		}
		if disabled == nil {
			disabled = paintutil.EffectiveDisabled(dot)
		}
		dot.Style(
			s.NoShrink(true),
			s.Radius(theme.RadiusPill),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				isDis := disabled.Get()
				env := readEnv()
				v := env.item
				tone := badgeTone(tok, tok.AccentSeed(), v)
				dotD := float32(8)
				if v.Size == BadgeSmall {
					dotD = 7
				} else if v.Overlap == BadgeCircular || v.Presence != PresenceNone {
					dotD = 10
				}
				total := dotD + 2*env.ringWidth
				bg, innerRing := tone.Mark, s.Transparent
				seed := paintutil.TokenColor(tok, v.Color)
				if seed.A != 0 && !isDis {
					hostCol := paintutil.TokenColor(tok, env.cutout)
					if hostCol.A == 0 {
						hostCol = paintutil.TokenColor(tok, v.CutoutColor)
					}
					if hostCol.A == 0 && cutoutScope != nil {
						hostCol = paintutil.TokenColor(tok, cutoutScope())
					}
					backdrop := theme.Composite(hostCol, tok.Surface.Canvas)
					bg = paintutil.FitInk(bg, backdrop, theme.ContrastNonText, tok.Text.Primary)
				}
				if v.Presence == PresenceOffline && seed.A == 0 {
					if tok.Traits.FlatRestingSurfaces {
						bg = tone.Mark.Mix(tok.Text.Primary, .35)
						innerRing = tone.Text
					} else {
						innerRing = tone.Border
					}
				}
				if isDis {
					bg = tok.Disabled.Border
					if innerRing.A != 0 {
						innerRing = tok.Disabled.Text
					}
				}
				innerRingColor = innerRing
				innerRingInset = env.ringWidth + 0.5
				if alive && ringOverlay.Valid() {
					ringOverlay.Repaint()
				}

				attrs := make([]s.Attr, 0, 5)
				attrs = append(attrs, s.Width(total), s.Height(total), s.Background(bg))
				cut := paintutil.TokenColor(tok, env.cutout)
				if env.ringWidth > 0 && cut.A != 0 {
					attrs = append(attrs, s.BorderWidth(env.ringWidth), s.BorderColor(cut))
				} else {
					attrs = append(attrs, s.BorderWidth(0), s.BorderColor(s.Transparent))
				}
				return s.Of(attrs...)
			}),
		)
		dot.Children(mountRing)

		if key&shapeDecor != 0 {
			dot.AccessHidden(true)
		} else if envDyn {
			dot.Role(ui.RoleStatus).Label(func() string {
				return AccessibleSummaryIn(c, readEnv().item)
			})
		} else {
			initV := readers.UntrackValue(readEnv).item
			if initV.Label != "" {
				dot.Role(ui.RoleStatus).Label(initV.Label)
			} else if summary := ui.Untrack(func() string { return AccessibleSummaryIn(c, initV) }); summary != "" {
				dot.Role(ui.RoleStatus).Label(func() string {
					return AccessibleSummaryIn(c, initV)
				})
			} else {
				dot.AccessHidden(true)
			}
		}
		return dot
	}

	var meas textmeasure.Single
	pill := ui.Row()
	if tokens == nil {
		tokens = paintutil.ObserveTheme(pill)
	}
	if disabled == nil {
		disabled = paintutil.EffectiveDisabled(pill)
	}
	inView := pill.InView(ui.InViewOptions{})
	baseReduced := motion.Reduced(false)
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()
	still := func() bool {
		red, isDis, hidden, active := baseReduced.Get(), disabled.Get(), winHidden.Get(), winActive.Get()
		return red || isDis || hidden || !active
	}

	widthTrans := &ui.Transition{
		Size:      true,
		Position:  corner,
		Animation: overlay.NumericPillTransition,
	}

	pill.Style(
		s.Direction(s.Horizontal),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Radius(theme.RadiusPill),
		s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			isDis := disabled.Get()
			env := readEnv()
			v := env.item
			text := env.text
			tone := badgeTone(tok, tok.AccentSeed(), v)
			bg, edge := tone.Fill, s.Transparent
			if v.Subtle {
				bg, edge = tone.Surface, tone.Border
			}
			if isDis {
				bg = tok.Disabled.Surface
				if v.Subtle {
					edge = tok.Disabled.Border
				}
			}

			pillH := float32(18)
			fontSize := tok.Typography.Micro
			padX := float32(5)
			iconSize := float32(11)
			iconGap := float32(3)
			if v.Size == BadgeSmall {
				pillH = 15
				fontSize = max(9, tok.Typography.Micro-1)
				padX = 4
				iconSize = 9
				iconGap = 2
			}
			hasIcon := v.Icon != nil
			iconOnly := hasIcon && text == ""
			if iconOnly || (!hasIcon && utf8.RuneCountInString(text) <= 1) {
				padX = 0
			}
			totalH := pillH + 2*env.ringWidth
			cut := paintutil.TokenColor(tok, env.cutout)
			hasCutout := env.ringWidth > 0 && cut.A != 0
			borderPad := float32(0)
			if edge.A != 0 && !hasCutout {
				borderPad = 2 * theme.BorderWidthBase
			}
			var contentW float32
			if text != "" {
				feat := ""
				if key&shapeCount != 0 {
					feat = "tnum"
				}
				contentW = meas.MeasureIn(c, textmeasure.Key{
					Text:     text,
					Font:     tok.Typography.UIFont,
					Size:     fontSize,
					Weight:   s.Semibold,
					Features: feat,
				})
				if hasIcon {
					contentW += iconSize + iconGap
				}
			} else if hasIcon {
				contentW = iconSize
			}
			width := max(totalH, contentW+2*padX+2*env.ringWidth+borderPad)

			attrs := make([]s.Attr, 0, 10)
			attrs = append(attrs,
				s.Width(width),
				s.Height(totalH),
				s.PaddingX(padX),
				s.Background(bg),
			)
			if hasIcon && text != "" {
				attrs = append(attrs, s.Gap(iconGap))
			}
			if key&shapeCount != 0 {
				attrs = append(attrs, s.Overflow(s.Clip))
				// Initial visibility settlement alone must not trigger layout.
				if !still() && inView.Peek() {
					attrs = append(attrs, ui.Animate(widthTrans))
				}
			}
			if hasCutout {
				attrs = append(attrs, s.BorderWidth(env.ringWidth), s.BorderColor(cut))
				innerRingColor = edge
				innerRingInset = env.ringWidth + theme.BorderWidthBase*0.5
			} else if edge.A != 0 {
				attrs = append(attrs, s.BorderWidth(theme.BorderWidthBase), s.BorderColor(edge))
				innerRingColor = s.Transparent
			} else {
				attrs = append(attrs, s.BorderWidth(0), s.BorderColor(s.Transparent))
				innerRingColor = s.Transparent
			}
			if alive && ringOverlay.Valid() {
				ringOverlay.Repaint()
			}
			return s.Of(attrs...)
		}),
	)

	if key&shapeDecor != 0 {
		pill.AccessHidden(true)
	} else if key&shapeLabel != 0 {
		if envDyn {
			label := func() string { return readEnv().item.Label }
			pill.Label(label)
			if key&shapeIconOnly != 0 {
				pill.Tooltip(label)
			}
		} else {
			lbl := readers.UntrackValue(readEnv).item.Label
			pill.Label(lbl)
			if key&shapeIconOnly != 0 {
				pill.Tooltip(lbl)
			}
		}
	}

	pill.Children(func() {
		mountRing()

		if key&shapeIcon != 0 {
			var ic ui.Element
			if envDyn {
				ic = ui.Icon(func() *ui.SVG { return readEnv().item.Icon })
			} else {
				ic = ui.Icon(readers.UntrackValue(readEnv).item.Icon)
			}
			ic.AccessHidden(true).Style(
				s.NoShrink(true),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					v := readEnv().item
					fg := indicatorInk(tok, v, disabled.Get())
					iconSize := float32(11)
					if v.Size == BadgeSmall {
						iconSize = 9
					}
					return s.Of(s.Width(iconSize), s.Height(iconSize), s.TextColor(fg))
				}),
			)
		}

		if key&shapeText != 0 {
			var lbl ui.Element
			if !envDyn {
				lbl = ui.Text(readers.UntrackValue(readEnv).text)
				if key&shapeCount != 0 {
					lbl.Style(s.FontFeatures("tnum"))
				}
			} else {
				text := func() string { return readEnv().text }
				if key&shapeCount != 0 {
					lbl = motion.NumericText(text, func() float64 { return float64(readEnv().item.Count) }, motion.NumericOptions{
						Tempo: motion.NumericCompact,
					})
				} else {
					lbl = ui.Text(text)
				}
			}
			lbl.Style(
				s.FontWeight(s.Semibold),
				s.LineHeight(1),
				s.SingleLine(true),
				s.NoShrink(true),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					v := readEnv().item
					fg := indicatorInk(tok, v, disabled.Get())
					fontSize := tok.Typography.Micro
					if v.Size == BadgeSmall {
						fontSize = max(9, tok.Typography.Micro-1)
					}
					return s.Of(s.FontSize(fontSize), s.TextColor(fg))
				}),
			)
			if key&(shapeDecor|shapeLabel) != 0 {
				lbl.AccessHidden(true)
			}
		}
	})

	return pill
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
	readEnv := func() indicatorEnv {
		item := resolveItem(readCount(), readText, o)
		ring := float32(0)
		cut := item.CutoutColor
		if cut.A != 0 && !item.NoCutout {
			ring = 1.5
		}
		return indicatorEnv{
			item:      item,
			text:      BadgeDisplayText(item),
			cutout:    cut,
			ringWidth: ring,
		}
	}
	return renderIndicator(c, nil, nil, readEnv, dyn, captureCutoutColor(c), false)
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
	optsDyn := optionsDynamic(false, false, o)
	initItem := ui.Untrack(func() Item { return resolveItem(-1, nil, o) })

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
		item := resolveItem(-1, nil, o)
		lbl := readLabel()
		acc := lbl
		if item.Label != "" {
			acc = item.Label
		} else if !item.Invisible && item.Presence != PresenceNone {
			status := PresenceTextIn(c, item.Presence)
			if lbl == "" {
				acc = status
			} else if status != "" && !strings.Contains(lbl, status) {
				acc = i18n.TextFor(i18n.ResolveLocaleIn(c), "presenceAccessible", map[string]any{"name": lbl, "status": status})
			}
		}
		return acc
	}
	if !o.Decorative {
		if optsDyn || labelDyn || (!initItem.Invisible && initItem.Presence != PresenceNone && initItem.Label == "") {
			row.Label(computeAccLabel)
		} else if acc := ui.Untrack(computeAccLabel); acc != "" {
			row.Label(acc)
		}
	}

	row.Children(func() {
		dotReadEnv := func() indicatorEnv {
			item := resolveItem(-1, nil, o)
			item.Dot = true
			item.Decorative = true
			return indicatorEnv{item: item}
		}
		if o.Invisible != nil {
			ui.Show(func() bool { return !prop.ReadBool(o.Invisible) }, func() {
				renderIndicator(c, tokens, disabled, dotReadEnv, optsDyn, cutoutScope, false)
			})
		} else {
			renderIndicator(c, tokens, disabled, dotReadEnv, optsDyn, cutoutScope, false)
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
