package badge

import (
	"reflect"
	"strconv"
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/motion"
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
	Color        s.Color
	Size         Size
	Anchor       BadgeAnchor
	Overlap      BadgeOverlap
	Offset       [2]float32
	CutoutColor  s.Color
	NoCutout     bool
	Label        string
	Decorative   bool
	Disabled     bool
	ReduceMotion bool
}

// OptionsValue is what Badge, BadgeBox, and StatusBadge accept: a static
// Options value, or a function, signal, memo, or async value yielding Options.
type OptionsValue interface {
	Options | func() Options | *ui.Signal[Options] | *ui.Memo[Options] | *ui.Async[Options]
}

// PresenceAvatarOptions configures a collaborator avatar or CLI/server node
// tile paired with a corner presence indicator and surface cutout ring.
type PresenceAvatarOptions struct {
	Name         string
	Monogram     string
	Icon         *ui.SVG
	Image        *ui.Bitmap
	Background   s.Color
	Foreground   s.Color
	Shape        AvatarShape
	Size         float32
	Presence     BadgePresence
	Invisible    bool
	CutoutColor  s.Color
	StatusLabel  string
	Decorative   bool
	Disabled     bool
	ReduceMotion bool
}

// PresenceAvatarOptionsValue is what PresenceAvatar accepts: a static
// PresenceAvatarOptions value, or a function, signal, memo, or async value.
type PresenceAvatarOptionsValue interface {
	PresenceAvatarOptions | func() PresenceAvatarOptions | *ui.Signal[PresenceAvatarOptions] | *ui.Memo[PresenceAvatarOptions] | *ui.Async[PresenceAvatarOptions]
}

func optionsSource[V OptionsValue](v V) (read func() Options, dynamic bool, initial Options) {
	switch x := any(v).(type) {
	case Options:
		return func() Options { return x }, false, x
	case func() Options:
		if x == nil {
			return func() Options { return Options{} }, false, Options{}
		}
		return x, true, ui.Untrack(x)
	case *ui.Signal[Options]:
		if x == nil {
			return func() Options { return Options{} }, false, Options{}
		}
		return x.Get, true, x.Peek()
	case *ui.Memo[Options]:
		if x == nil {
			return func() Options { return Options{} }, false, Options{}
		}
		return x.Get, true, x.Peek()
	case *ui.Async[Options]:
		if x == nil {
			return func() Options { return Options{} }, false, Options{}
		}
		return x.Get, true, x.Peek()
	default:
		return func() Options { return Options{} }, false, Options{}
	}
}

func stringSource[S ui.StringValue](v S) (read func() string, dynamic bool, initial string) {
	switch x := any(v).(type) {
	case string:
		return func() string { return x }, false, x
	case func() string:
		if x == nil {
			return func() string { return "" }, false, ""
		}
		return x, true, ui.Untrack(x)
	case *ui.Signal[string]:
		if x == nil {
			return func() string { return "" }, false, ""
		}
		return x.Get, true, x.Peek()
	case *ui.Memo[string]:
		if x == nil {
			return func() string { return "" }, false, ""
		}
		return x.Get, true, x.Peek()
	case *ui.Async[string]:
		if x == nil {
			return func() string { return "" }, false, ""
		}
		return x.Get, true, x.Peek()
	default:
		val := reflect.ValueOf(v).String()
		return func() string { return val }, false, val
	}
}

func resolvePaintTokens(tok *theme.Tokens, native *ui.Theme) *theme.Tokens {
	if native != nil && (tok == nil || tok.Native == nil || *native != *tok.Native) {
		return theme.TokensPtrFor(native)
	}
	return tok
}

func resolveSymbolicColor(tok *theme.Tokens, col s.Color) s.Color {
	if col.Themed() && tok != nil && tok.Native != nil {
		return tok.Native.Resolve(col)
	}
	return col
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
// Call AccessibleSummaryIn with a captured *ui.Context when evaluating inside a
// reactive binding that may flush outside a window turn.
func AccessibleSummary(o Options) string {
	if !BadgeVisible(o) {
		return ""
	}
	if o.Label != "" {
		return o.Label
	}
	if txt := BadgeDisplayText(o); txt != "" {
		return txt
	}
	return AccessibleSummaryIn(ui.Current(), o)
}

// AccessibleSummaryIn returns the visible badge's accessible description using
// locale from c (or the library default locale when c is nil).
func AccessibleSummaryIn(c *ui.Context, o Options) string {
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
		return PresenceTextIn(c, o.Presence)
	}
	if o.Dot {
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "badgeUnread", nil)
	}
	return ""
}

func badgeTone(tok *theme.Tokens, accent s.Color, o Options) theme.Tone {
	seed := resolveSymbolicColor(tok, o.Color)
	if seed.A != 0 {
		return tok.ToneFromSeed(seed)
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
		accent = resolveSymbolicColor(tok, accent)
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

type indicatorShapeKey struct {
	visible  bool
	isDot    bool
	isCount  bool
	hasIcon  bool
	hasText  bool
	iconOnly bool
	hasLabel bool
	decor    bool
}

func classifyIndicator(o Options, text string) indicatorShapeKey {
	if !BadgeVisible(o) && text == "" {
		return indicatorShapeKey{}
	}
	isDot := o.Dot || (text == "" && o.Icon == nil)
	if isDot {
		return indicatorShapeKey{
			visible: true,
			isDot:   true,
			decor:   o.Decorative,
		}
	}
	hasIcon := o.Icon != nil
	hasText := text != ""
	isCount := hasText && o.Text == "" && badgeHasCount(o)
	return indicatorShapeKey{
		visible:  true,
		isDot:    false,
		isCount:  isCount,
		hasIcon:  hasIcon,
		hasText:  hasText,
		iconOnly: hasIcon && !hasText,
		hasLabel: o.Label != "",
		decor:    o.Decorative,
	}
}

type indicatorEnv struct {
	opts      Options
	text      string
	cutout    s.Color
	ringWidth float32
}

func renderIndicator(
	c *ui.Context,
	tokens ui.Reader[*theme.Tokens],
	readEnv func() indicatorEnv,
	envDyn bool,
	cutoutScope func() s.Color,
	ancestorDisabled ui.Reader[bool],
	corner bool,
) ui.Element {
	initEnv := ui.Untrack(readEnv)
	initKey := classifyIndicator(initEnv.opts, initEnv.text)

	if !envDyn {
		if !initKey.visible {
			return ui.Box().Style(s.Width(0), s.Height(0), s.NoShrink(true)).AccessHidden(true)
		}
		return buildIndicatorNode(c, tokens, readEnv, false, initKey, cutoutScope, ancestorDisabled, corner)
	}

	var host ui.Element
	host = ui.Row().Style(s.Direction(s.Horizontal), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		ui.DynamicOn(func() indicatorShapeKey {
			env := readEnv()
			return classifyIndicator(env.opts, env.text)
		}, func(k indicatorShapeKey) {
			if !k.visible {
				ui.Box().Style(s.Width(0), s.Height(0), s.NoShrink(true)).AccessHidden(true)
				return
			}
			buildIndicatorNode(c, tokens, readEnv, true, k, cutoutScope, ancestorDisabled, corner)
		})
	})
	return host
}

// Drawing probes are leaves. A hit test excludes them without asking the
// window to retarget a visible tooltip while sibling views are mounting.
func outsideProbe(float32, float32, ui.Rect) bool { return false }

func buildIndicatorNode(
	c *ui.Context,
	tokens ui.Reader[*theme.Tokens],
	readEnv func() indicatorEnv,
	envDyn bool,
	key indicatorShapeKey,
	cutoutScope func() s.Color,
	ancestorDisabled ui.Reader[bool],
	corner bool,
) ui.Element {
	alive := true
	ui.OnCleanup(func() { alive = false })

	winHidden := c.WindowHidden()
	localAncestorDis := ui.NewSignal(false).OwnedWrite()
	effectiveDisabled := func(o Options) bool {
		if o.Disabled {
			return true
		}
		if ancestorDisabled != nil && ancestorDisabled.Get() {
			return true
		}
		return localAncestorDis.Get()
	}

	var innerRingColor s.Color
	var innerRingInset float32
	var ringOverlay ui.Element

	mountProbe := func(paintRing bool) {
		ui.Box().Style(
			s.Position(s.Absolute),
			s.Insets(0),
		).HitTest(outsideProbe).AccessHidden(true).DimDisabled(false).Ref(&ringOverlay).DrawOver(func(p *ui.Painter, r ui.Rect) {
			if alive {
				ownDis := ui.Untrack(func() bool { return readEnv().opts.Disabled })
				if d := p.Disabled() && !ownDis; d != localAncestorDis.Peek() {
					c.Post(func() {
						if alive {
							localAncestorDis.Set(d)
						}
					})
				}
			}
			if !paintRing || innerRingColor.A == 0 {
				return
			}
			inset := innerRingInset
			if r.W > 2*inset && r.H > 2*inset {
				inner := ui.Rect{X: r.X + inset, Y: r.Y + inset, W: r.W - 2*inset, H: r.H - 2*inset}
				p.Border(inner, innerRingColor, theme.BorderWidthBase, theme.RadiusPill)
			}
		})
	}

	if key.isDot {
		dot := ui.Box().Style(
			s.NoShrink(true),
			s.Radius(theme.RadiusPill),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				env := readEnv()
				o := env.opts
				tone := badgeTone(tok, tok.AccentSeed(), o)
				dotD := float32(8)
				if o.Size == BadgeSmall {
					dotD = 7
				} else if o.Overlap == BadgeCircular || o.Presence != PresenceNone {
					dotD = 10
				}
				total := dotD + 2*env.ringWidth
				bg, innerRing := tone.Mark, s.Transparent
				seed := resolveSymbolicColor(tok, o.Color)
				if seed.A != 0 && !o.Disabled {
					hostCol := resolveSymbolicColor(tok, env.cutout)
					if hostCol.A == 0 {
						hostCol = resolveSymbolicColor(tok, o.CutoutColor)
					}
					if hostCol.A == 0 && cutoutScope != nil {
						hostCol = resolveSymbolicColor(tok, cutoutScope())
					}
					backdrop := theme.Composite(hostCol, tok.Surface.Canvas)
					bg = paintutil.FitInk(bg, backdrop, theme.ContrastNonText, tok.Text.Primary)
				}
				if o.Presence == PresenceOffline && seed.A == 0 {
					if tok.Traits.FlatRestingSurfaces {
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
				innerRingColor = innerRing
				innerRingInset = env.ringWidth + 0.5
				if alive && ringOverlay.Valid() {
					ringOverlay.Repaint()
				}

				attrs := make([]s.Attr, 0, 5)
				attrs = append(attrs, s.Width(total), s.Height(total), s.Background(bg))
				cut := resolveSymbolicColor(tok, env.cutout)
				if env.ringWidth > 0 && cut.A != 0 {
					attrs = append(attrs, s.BorderWidth(env.ringWidth), s.BorderColor(cut))
				} else {
					attrs = append(attrs, s.BorderWidth(0), s.BorderColor(s.Transparent))
				}
				return s.Of(attrs...)
			}),
		)
		dot.Children(func() { mountProbe(true) })

		if key.decor {
			dot.AccessHidden(true)
		} else if envDyn {
			dot.Role(ui.RoleStatus).Label(func() string {
				return AccessibleSummaryIn(c, readEnv().opts)
			})
		} else {
			initO := ui.Untrack(readEnv).opts
			if initO.Label != "" {
				dot.Role(ui.RoleStatus).Label(initO.Label)
			} else if summary := ui.Untrack(func() string { return AccessibleSummaryIn(c, initO) }); summary != "" {
				dot.Role(ui.RoleStatus).Label(func() string {
					return AccessibleSummaryIn(c, initO)
				})
			} else {
				dot.AccessHidden(true)
			}
		}
		return dot
	}

	var meas textmeasure.Single
	pill := ui.Row()
	inView := pill.InView(ui.InViewOptions{})
	baseReduced := motion.Reduced(false)

	stillMemo := ui.NewMemo(func() bool {
		o := readEnv().opts
		sysRed := baseReduced.Get()
		dis := effectiveDisabled(o)
		hid := winHidden.Get()
		vis := inView.Get()
		return o.ReduceMotion || sysRed || dis || hid || !vis
	})
	widthStill := func(o Options) bool {
		sysRed := baseReduced.Get()
		dis := effectiveDisabled(o)
		hid := winHidden.Get()
		// Peek inView inside Style so first-frame InView settlement does not
		// schedule an extra layout frame when width did not change.
		vis := inView.Peek()
		return o.ReduceMotion || sysRed || dis || hid || !vis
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
			env := readEnv()
			o := env.opts
			text := env.text
			tone := badgeTone(tok, tok.AccentSeed(), o)
			bg, edge := tone.Fill, s.Transparent
			if o.Subtle {
				bg, edge = tone.Surface, tone.Border
			}
			if o.Disabled {
				bg = tok.Disabled.Surface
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
			totalH := pillH + 2*env.ringWidth
			cut := resolveSymbolicColor(tok, env.cutout)
			hasCutout := env.ringWidth > 0 && cut.A != 0
			borderPad := float32(0)
			if edge.A != 0 && !hasCutout {
				borderPad = 2 * theme.BorderWidthBase
			}
			var contentW float32
			if text != "" {
				feat := ""
				if key.isCount {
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
			if key.isCount {
				attrs = append(attrs, s.Overflow(s.Clip))
				if !widthStill(o) {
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

	if key.decor {
		pill.AccessHidden(true)
	} else if key.hasLabel {
		if envDyn {
			pill.Label(func() string { return readEnv().opts.Label })
			if key.iconOnly {
				pill.Tooltip(func() string { return readEnv().opts.Label })
			}
		} else {
			lbl := ui.Untrack(readEnv).opts.Label
			pill.Label(lbl)
			if key.iconOnly {
				pill.Tooltip(lbl)
			}
		}
	}

	pill.Children(func() {
		mountProbe(true)

		if key.hasIcon {
			var ic ui.Element
			if envDyn {
				ic = ui.Icon(func() *ui.SVG { return readEnv().opts.Icon })
			} else {
				ic = ui.Icon(ui.Untrack(readEnv).opts.Icon)
			}
			ic.AccessHidden(true).Style(
				s.NoShrink(true),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					o := readEnv().opts
					tone := badgeTone(tok, tok.AccentSeed(), o)
					fg := tone.OnFill
					if o.Subtle {
						fg = tone.Text
					}
					if o.Disabled {
						fg = tok.Text.Muted
					}
					iconSize := float32(11)
					if o.Size == BadgeSmall {
						iconSize = 9
					}
					return s.Of(s.Width(iconSize), s.Height(iconSize), s.TextColor(fg))
				}),
			)
		}

		if key.hasText {
			var lbl ui.Element
			if key.isCount {
				if envDyn {
					lbl = motion.NumericText(
						func() string { return readEnv().text },
						func() float64 { return float64(readEnv().opts.Count) },
						motion.NumericOptions{
							Tempo:            motion.NumericCompact,
							ReduceMotionFunc: stillMemo.Get,
						},
					)
				} else {
					init := ui.Untrack(readEnv)
					lbl = ui.Text(init.text).Style(s.FontFeatures("tnum"))
				}
			} else if envDyn {
				lbl = ui.Text(func() string { return readEnv().text })
			} else {
				lbl = ui.Text(ui.Untrack(readEnv).text)
			}
			lbl.Style(
				s.FontWeight(s.Semibold),
				s.LineHeight(1),
				s.SingleLine(true),
				s.NoShrink(true),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					o := readEnv().opts
					tone := badgeTone(tok, tok.AccentSeed(), o)
					fg := tone.OnFill
					if o.Subtle {
						fg = tone.Text
					}
					if o.Disabled {
						fg = tok.Text.Muted
					}
					fontSize := tok.Typography.Micro
					if o.Size == BadgeSmall {
						fontSize = max(9, tok.Typography.Micro-1)
					}
					return s.Of(s.FontSize(fontSize), s.TextColor(fg))
				}),
			)
			if key.decor || key.hasLabel {
				lbl.AccessHidden(true)
			}
		}
	})

	return pill
}

// Badge renders a standalone inline count pill, text badge or status dot.
// When BadgeVisible(o) is false, an empty hidden placeholder is returned so
// callers can render Badge unconditionally inside dynamic rows.
func Badge[V OptionsValue](o V) ui.Element {
	c := ui.Current()
	baseTokens := theme.TokensOf()
	readOpts, optsDyn, _ := optionsSource(o)
	cutoutScope := captureCutoutColor(c)

	alive := true
	ui.OnCleanup(func() { alive = false })
	overrideTheme := ui.NewSignal[*ui.Theme](nil).OwnedWrite()
	tokens := ui.NewMemo(func() *theme.Tokens {
		if nt := overrideTheme.Get(); nt != nil {
			return theme.TokensPtrFor(nt)
		}
		return baseTokens.Get()
	})

	readEnv := func() indicatorEnv {
		opts := readOpts()
		ring := float32(0)
		cut := opts.CutoutColor
		if cut.A != 0 && !opts.NoCutout {
			ring = 1.5
		}
		return indicatorEnv{
			opts:      opts,
			text:      BadgeDisplayText(opts),
			cutout:    cut,
			ringWidth: ring,
		}
	}

	el := renderIndicator(c, tokens, readEnv, optsDyn, cutoutScope, nil, false)
	// Attach theme override sync on an inert child when possible so dynamic
	// raw ui.Themed(signal) subtrees repaint live without clobbering Draw.
	if el.Valid() {
		mountThemeProbe(c, el, baseTokens, overrideTheme, &alive)
	}
	return el
}

// StatusBadge renders an inline status dot paired with a text label (for
// example CLI, server, worker or build status rows). Invisible hides the dot
// and its inferred status, leaving the row label. Decorative hides the entire
// row from assistive technology.
func StatusBadge[S ui.StringValue, V OptionsValue](label S, o V) ui.Element {
	c := ui.Current()
	baseTokens := theme.TokensOf()
	readLabel, labelDyn, initLabel := stringSource(label)
	readOpts, optsDyn, initOpts := optionsSource(o)
	cutoutScope := captureCutoutColor(c)

	alive := true
	ui.OnCleanup(func() { alive = false })
	overrideTheme := ui.NewSignal[*ui.Theme](nil).OwnedWrite()
	tokens := ui.NewMemo(func() *theme.Tokens {
		if nt := overrideTheme.Get(); nt != nil {
			return theme.TokensPtrFor(nt)
		}
		return baseTokens.Get()
	})

	row := ui.Row().Style(
		s.Direction(s.Horizontal),
		s.MinWidth(0),
		s.Gap(theme.SpaceInline),
		s.Align(s.Center),
	)
	if optsDyn {
		row.Disabled(func() bool { return readOpts().Disabled }).
			AccessHidden(func() bool { return readOpts().Decorative })
	} else {
		if initOpts.Disabled {
			row.Disabled(true)
		}
		if initOpts.Decorative {
			row.AccessHidden(true)
		}
	}

	computeAccLabel := func() string {
		opts := readOpts()
		if opts.Decorative {
			return ""
		}
		lbl := readLabel()
		acc := lbl
		if opts.Label != "" {
			acc = opts.Label
		} else if !opts.Invisible && opts.Presence != PresenceNone {
			status := PresenceTextIn(c, opts.Presence)
			if lbl == "" {
				acc = status
			} else if status != "" && !strings.Contains(lbl, status) {
				acc = i18n.TextFor(i18n.ResolveLocaleIn(c), "presenceAccessible", map[string]any{"name": lbl, "status": status})
			}
		}
		return acc
	}
	if optsDyn || labelDyn || (!initOpts.Decorative && !initOpts.Invisible && initOpts.Presence != PresenceNone && initOpts.Label == "") {
		row.Label(computeAccLabel)
	} else if acc := ui.Untrack(computeAccLabel); acc != "" {
		row.Label(acc)
	}

	row.Children(func() {
		mountThemeProbeDirect(c, baseTokens, overrideTheme, &alive)

		dotReadEnv := func() indicatorEnv {
			opts := readOpts()
			opts.Dot = true
			opts.Decorative = true
			return indicatorEnv{opts: opts}
		}
		if optsDyn {
			ui.Show(func() bool { return !readOpts().Invisible }, func() {
				renderIndicator(c, tokens, dotReadEnv, true, cutoutScope, nil, false)
			})
		} else if !initOpts.Invisible {
			renderIndicator(c, tokens, dotReadEnv, false, cutoutScope, nil, false)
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
				if readOpts().Disabled {
					fg = tok.Text.Muted
				}
				return s.Of(s.FontSize(tok.Typography.Body), s.TextColor(fg))
			}),
		)
	})
	return row
}

func mountThemeProbe(c *ui.Context, host ui.Element, baseTokens ui.Reader[*theme.Tokens], overrideTheme *ui.Signal[*ui.Theme], alive *bool) {
	defer func() { _ = recover() }()
	host.Children(func() {
		mountThemeProbeDirect(c, baseTokens, overrideTheme, alive)
	})
}

func mountThemeProbeDirect(c *ui.Context, baseTokens ui.Reader[*theme.Tokens], overrideTheme *ui.Signal[*ui.Theme], alive *bool) {
	ui.Box().Style(
		s.Position(s.Absolute),
		s.Top(0), s.Left(0),
		s.Width(1), s.Height(1),
	).HitTest(outsideProbe).AccessHidden(true).DimDisabled(false).Draw(func(p *ui.Painter, _ ui.Rect) {
		if !*alive {
			return
		}
		base := baseTokens.Peek()
		nt := p.Theme()
		if resolvePaintTokens(base, nt) != base && nt != nil {
			if prev := overrideTheme.Peek(); prev == nil || *prev != *nt {
				cp := *nt
				c.Post(func() {
					if *alive {
						overrideTheme.Set(&cp)
					}
				})
			}
		} else if overrideTheme.Peek() != nil {
			c.Post(func() {
				if *alive {
					overrideTheme.Set(nil)
				}
			})
		}
	})
}
