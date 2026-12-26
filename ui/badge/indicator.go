package badge

import (
	"math"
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

type indicatorVisual struct {
	visible     bool
	dot         bool
	isCount     bool
	count       int
	text        string
	hasIcon     bool
	presence    BadgePresence
	tone        Tone
	color       s.Color
	cutout      s.Color
	subtle      bool
	size        Size
	anchor      BadgeAnchor
	overlap     BadgeOverlap
	noCutout    bool
	allowCutout bool
}

type indicatorSource struct {
	visual     func() indicatorVisual
	icon       func() *ui.SVG
	label      func() string
	decorative func() bool
}

func resolveIndicatorVisual(readCount func() int, readText func() string, o Options, overflowText string, allowCutout bool) (indicatorVisual, *ui.SVG) {
	if prop.ReadBool(o.Invisible) {
		return indicatorVisual{}, nil
	}
	var (
		text    string
		isCount bool
		count   int
		icon    *ui.SVG
	)
	if !o.Dot {
		if readText != nil {
			text = normalizeBadgeText(readText())
		} else if o.Text != nil {
			text = normalizeBadgeText(o.Text())
		}
		if text == "" && readCount != nil {
			n := readCount()
			if n > 0 || (n == 0 && o.ShowZero) {
				text, count = resolveCountDisplay(n, o.Max, overflowText)
				isCount = true
			}
		}
		if o.Icon != nil {
			icon = o.Icon()
		}
	}
	var presence BadgePresence
	if o.Presence != nil {
		presence = o.Presence()
	}
	hasIcon := icon != nil
	visible := o.Dot || presence != PresenceNone || hasIcon || text != ""
	if !visible {
		return indicatorVisual{}, nil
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
	if allowCutout && !o.NoCutout && o.CutoutColor != nil {
		cutout = o.CutoutColor()
	}
	return indicatorVisual{
		visible:     true,
		dot:         o.Dot,
		isCount:     isCount,
		count:       count,
		text:        text,
		hasIcon:     hasIcon,
		presence:    presence,
		tone:        tone,
		color:       col,
		cutout:      cutout,
		subtle:      o.Subtle,
		size:        o.Size,
		anchor:      o.Anchor,
		overlap:     o.Overlap,
		noCutout:    o.NoCutout,
		allowCutout: allowCutout,
	}, icon
}

func badgeTone(tok *theme.Tokens, accent s.Color, v indicatorVisual) theme.Tone {
	seed := paintutil.TokenColor(tok, v.color)
	if seed.A != 0 {
		return tok.ToneFromSeed(seed)
	}
	if v.presence != PresenceNone {
		switch v.presence {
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
	switch v.tone {
	case Brand:
		return tok.Accent.Brand
	case Accent:
		accent = paintutil.TokenColor(tok, accent)
		if accent.A != 0 && (tok.Mode == theme.AppearanceLight || accent != theme.DefaultAccent(tok.Mode, tok.Preset, tok.HighContrast)) {
			return tok.ToneFromSeed(accent)
		}
		return tok.Status.Info
	case Success:
		return tok.Status.Success
	case Warning:
		return tok.Status.Warning
	case Neutral:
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
)

func classifyVisual(v indicatorVisual) int {
	if !v.visible {
		return 0
	}
	if v.dot || (v.text == "" && !v.hasIcon) {
		return shapeVisible | shapeDot
	}
	hasText := v.text != ""
	k := shapeVisible
	if v.isCount {
		k |= shapeCount
	}
	if v.hasIcon {
		k |= shapeIcon
	}
	if hasText {
		k |= shapeText
	}
	if v.hasIcon && !hasText {
		k |= shapeIconOnly
	}
	return k
}

func resolveCutoutRing(tok *theme.Tokens, v indicatorVisual, cutoutScope func() s.Color, corner bool) (s.Color, float32) {
	if v.noCutout || !v.allowCutout {
		return s.Transparent, 0
	}
	cut := paintutil.TokenColor(tok, v.cutout)
	if corner {
		if cut.A == 0 && cutoutScope != nil {
			cut = paintutil.TokenColor(tok, cutoutScope())
		}
		if cut.A == 0 {
			cut = tok.Surface.Canvas
		}
		if cut.A == 0 {
			return s.Transparent, 0
		}
		if v.size == Small {
			return cut, 1.5
		}
		return cut, 2
	}
	if cut.A == 0 {
		return s.Transparent, 0
	}
	return cut, 1.5
}

func resolvePillFont(tok *theme.Tokens) string {
	if tok != nil {
		if tok.Typography.UIFont != "" {
			return tok.Typography.UIFont
		}
		if tok.Native != nil && tok.Native.Font != "" {
			return tok.Native.Font
		}
	}
	return "system-ui"
}

func pillTextKey(tok *theme.Tokens, sz Size, isCount bool, text string) textmeasure.Key {
	fontSize := tok.Typography.Micro
	if sz == Small {
		fontSize = max(9, tok.Typography.Micro-1)
	}
	feat := ""
	if isCount {
		feat = "tnum"
	}
	return textmeasure.Key{
		Text:     text,
		Font:     resolvePillFont(tok),
		Size:     fontSize,
		Weight:   s.Semibold,
		Italic:   false,
		Features: feat,
		Tracking: 0,
	}
}

func pillTextStyle(k textmeasure.Key, fg s.Color) s.Attr {
	feat := k.Features
	if feat == "" {
		feat = "normal"
	}
	return s.Of(
		s.Font(k.Font),
		s.FontSize(k.Size),
		s.FontWeight(k.Weight),
		s.Italic(k.Italic),
		s.LetterSpacing(k.Tracking),
		s.TabSize(0),
		s.BreakAll(false),
		s.FontFeatures(feat),
		s.TextColor(fg),
	)
}

func indicatorAccessibleSummary(c *ui.Context, v indicatorVisual, label string) string {
	return i18n.BadgeAccessibleSummaryIn(c, v.visible, label, v.text, uint8(v.presence), v.dot)
}

func renderIndicator(
	c *ui.Context,
	tokens ui.Reader[*theme.Tokens],
	disabled ui.Reader[bool],
	src indicatorSource,
	envDyn bool,
	cutoutScope func() s.Color,
	corner bool,
) ui.Element {
	if !envDyn {
		initVisual := readers.UntrackValue(src.visual)
		initKey := classifyVisual(initVisual)
		if initKey&shapeVisible == 0 {
			return ui.Box().Hidden(true).AccessHidden(true)
		}
		return buildIndicatorNode(c, tokens, disabled, src, false, initKey, cutoutScope, corner)
	}

	shapeKey := ui.NewMemo(func() int {
		return classifyVisual(src.visual())
	})
	row := ui.Row().Style(s.Direction(s.Horizontal), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center))
	if !corner {
		row.Hidden(func() bool { return shapeKey.Get()&shapeVisible == 0 })
	}
	if tokens == nil {
		tokens = paintutil.ObserveTheme(row)
	}
	if disabled == nil {
		disabled = paintutil.EffectiveDisabled(row)
	}
	return row.Children(func() {
		mount.KeyedInt(shapeKey.Get, func(k int) {
			if k&shapeVisible == 0 {
				return
			}
			buildIndicatorNode(c, tokens, disabled, src, true, k, cutoutScope, corner)
		})
	})
}

func outsideRing(float32, float32, ui.Rect) bool { return false }

func indicatorInk(tok *theme.Tokens, v indicatorVisual, isDisabled bool) s.Color {
	if isDisabled {
		return tok.Text.Muted
	}
	tone := badgeTone(tok, tok.AccentSeed(), v)
	if v.subtle {
		return tone.Text
	}
	return tone.OnFill
}

func buildIndicatorNode(
	c *ui.Context,
	tokens ui.Reader[*theme.Tokens],
	disabled ui.Reader[bool],
	src indicatorSource,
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
				v := src.visual()
				tone := badgeTone(tok, tok.AccentSeed(), v)
				dotD := float32(8)
				if v.size == Small {
					dotD = 7
				} else if v.overlap == Circular || v.presence != PresenceNone {
					dotD = 10
				}
				cut, ringWidth := resolveCutoutRing(tok, v, cutoutScope, corner)
				total := dotD + 2*ringWidth
				bg, innerRing := tone.Mark, s.Transparent
				seed := paintutil.TokenColor(tok, v.color)
				if seed.A != 0 && !isDis {
					hostCol := cut
					if hostCol.A == 0 {
						hostCol = paintutil.TokenColor(tok, v.cutout)
					}
					if hostCol.A == 0 && cutoutScope != nil {
						hostCol = paintutil.TokenColor(tok, cutoutScope())
					}
					backdrop := theme.Composite(hostCol, tok.Surface.Canvas)
					bg = paintutil.FitInk(bg, backdrop, theme.ContrastNonText, tok.Text.Primary)
				}
				if v.presence == PresenceOffline && seed.A == 0 {
					if tok.Surface.Base == tok.Surface.Canvas {
						bg = tok.Text.Tertiary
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
				innerRingInset = ringWidth + 0.5
				if alive && ringOverlay.Valid() {
					ringOverlay.Repaint()
				}

				var attrs [5]s.Attr
				attrs[0] = s.Width(total)
				attrs[1] = s.Height(total)
				attrs[2] = s.Background(bg)
				if ringWidth > 0 && cut.A != 0 {
					attrs[3] = s.BorderWidth(ringWidth)
					attrs[4] = s.BorderColor(cut)
				} else {
					attrs[3] = s.BorderWidth(0)
					attrs[4] = s.BorderColor(s.Transparent)
				}
				return s.Of(attrs[:]...)
			}),
		)
		dot.Children(mountRing)

		if envDyn {
			dot.Role(ui.RoleStatus).
				AccessHidden(src.decorative).
				Label(func() string {
					if src.decorative() {
						return ""
					}
					return indicatorAccessibleSummary(c, src.visual(), prop.ReadText(src.label))
				})
		} else {
			if src.decorative() {
				dot.AccessHidden(true)
			} else {
				initV := readers.UntrackValue(src.visual)
				dot.Role(ui.RoleStatus).Label(func() string {
					return indicatorAccessibleSummary(c, initV, "")
				})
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

	var (
		inView      ui.Reader[bool]
		still       func() bool
		widthTrans  *ui.Transition
		animateSize = envDyn && key&shapeCount != 0
	)
	if animateSize {
		inView = pill.InView(ui.InViewOptions{})
		baseReduced := motion.Reduced()
		winHidden := c.WindowHidden()
		winActive := c.WindowActive()
		still = func() bool {
			red, isDis, hidden, active := baseReduced.Get(), disabled.Get(), winHidden.Get(), winActive.Get()
			return red || isDis || hidden || !active
		}
		widthTrans = &ui.Transition{
			Size:      true,
			Position:  corner,
			Animation: overlay.NumericPillTransition,
		}
	}

	pill.Style(
		s.Direction(s.Horizontal),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Radius(theme.RadiusPill),
		s.Overflow(s.Clip),
		s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			isDis := disabled.Get()
			v := src.visual()
			text := v.text
			tone := badgeTone(tok, tok.AccentSeed(), v)
			bg, edge := tone.Fill, s.Transparent
			if v.subtle {
				bg, edge = tone.Surface, tone.Border
			}
			if isDis {
				bg = tok.Disabled.Surface
				if v.subtle {
					edge = tok.Disabled.Border
				}
			}

			pillH := float32(18)
			padX := float32(5)
			iconSize := float32(11)
			iconGap := float32(3)
			if v.size == Small {
				pillH = 15
				padX = 4
				iconSize = 9
				iconGap = 2
			}
			hasIcon := v.hasIcon
			iconOnly := hasIcon && text == ""
			if iconOnly || (!hasIcon && utf8.RuneCountInString(text) <= 1) {
				padX = 0
			}
			cut, ringWidth := resolveCutoutRing(tok, v, cutoutScope, corner)
			hasCutout := ringWidth > 0 && cut.A != 0
			totalH := pillH + 2*ringWidth
			borderPad := float32(0)
			if edge.A != 0 && !hasCutout {
				borderPad = 2 * theme.BorderWidthBase
			}
			var contentW float32
			if text != "" {
				tk := pillTextKey(tok, v.size, key&shapeCount != 0, text)
				contentW = float32(math.Ceil(float64(meas.MeasureIn(c, tk))))
				if hasIcon {
					contentW += iconSize + iconGap
				}
			} else if hasIcon {
				contentW = iconSize
			}
			width := max(totalH, contentW+2*padX+2*ringWidth+borderPad)

			var attrs [8]s.Attr
			n := 0
			attrs[n] = s.Width(width)
			n++
			attrs[n] = s.Height(totalH)
			n++
			attrs[n] = s.PaddingX(padX)
			n++
			attrs[n] = s.Background(bg)
			n++
			if hasIcon && text != "" {
				attrs[n] = s.Gap(iconGap)
				n++
			}
			if animateSize {
				// Subscribe to InView only once a width transition is eligible so
				// initial visibility settlement triggers no extra layout, while
				// leaving the viewport or entering a hidden ancestor cancels motion.
				if !still() && inView.Peek() {
					_ = inView.Get()
					attrs[n] = ui.Animate(widthTrans)
					n++
				}
			}
			if hasCutout {
				attrs[n] = s.BorderWidth(ringWidth)
				n++
				attrs[n] = s.BorderColor(cut)
				n++
				innerRingColor = edge
				innerRingInset = ringWidth + theme.BorderWidthBase*0.5
			} else if edge.A != 0 {
				attrs[n] = s.BorderWidth(theme.BorderWidthBase)
				n++
				attrs[n] = s.BorderColor(edge)
				n++
				innerRingColor = s.Transparent
			} else {
				attrs[n] = s.BorderWidth(0)
				n++
				attrs[n] = s.BorderColor(s.Transparent)
				n++
				innerRingColor = s.Transparent
			}
			if alive && ringOverlay.Valid() {
				ringOverlay.Repaint()
			}
			return s.Of(attrs[:n]...)
		}),
	)

	if envDyn {
		pill.AccessHidden(src.decorative)
		if key&shapeIconOnly != 0 {
			pill.Label(func() string {
				if src.decorative() {
					return ""
				}
				if lbl := prop.ReadText(src.label); lbl != "" {
					return lbl
				}
				return indicatorAccessibleSummary(c, src.visual(), "")
			})
			if !corner && src.label != nil {
				pill.Tooltip(src.label)
			}
		} else if src.label != nil {
			pill.Label(func() string {
				if src.decorative() {
					return ""
				}
				return src.label()
			})
		}
	} else if src.decorative() {
		pill.AccessHidden(true)
	}

	pill.Children(func() {
		mountRing()

		if key&shapeIcon != 0 && src.icon != nil {
			ui.Icon(src.icon).AccessHidden(true).Style(
				s.NoShrink(true),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					v := src.visual()
					fg := indicatorInk(tok, v, disabled.Get())
					iconSize := float32(11)
					if v.size == Small {
						iconSize = 9
					}
					return s.Of(s.Width(iconSize), s.Height(iconSize), s.TextColor(fg))
				}),
			)
		}

		if key&shapeText != 0 {
			var lbl ui.Element
			if !envDyn {
				lbl = ui.Text(readers.UntrackValue(src.visual).text)
			} else {
				text := func() string { return src.visual().text }
				if key&shapeCount != 0 {
					lbl = motion.NumericText(text, func() float64 { return float64(src.visual().count) }, motion.NumericOptions{
						Tempo: motion.NumericCompact,
					})
				} else {
					lbl = ui.Text(text)
				}
			}
			lbl.Style(
				s.LineHeight(1),
				s.SingleLine(true),
				s.NoShrink(true),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					v := src.visual()
					tk := pillTextKey(tok, v.size, key&shapeCount != 0, "")
					fg := indicatorInk(tok, v, disabled.Get())
					return pillTextStyle(tk, fg)
				}),
			)
			if envDyn {
				if src.label != nil {
					lbl.AccessHidden(func() bool {
						return src.decorative() || src.label() != ""
					})
				} else {
					lbl.AccessHidden(src.decorative)
				}
			} else if src.decorative() {
				lbl.AccessHidden(true)
			}
		}
	})

	return pill
}
