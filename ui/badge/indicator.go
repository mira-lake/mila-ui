package badge

import (
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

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
	shapeLabel
)

func classifyIndicator(v Item, text string) int {
	if !Visible(v) && text == "" {
		return 0
	}
	isDot := v.Dot || (text == "" && v.Icon == nil)
	if isDot {
		return shapeVisible | shapeDot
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
				if v.Size == Small {
					dotD = 7
				} else if v.Overlap == Circular || v.Presence != PresenceNone {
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

		if envDyn {
			dot.Role(ui.RoleStatus).
				AccessHidden(func() bool { return readEnv().item.Decorative }).
				Label(func() string {
					item := readEnv().item
					if item.Decorative {
						return ""
					}
					return accessibleSummaryIn(c, item)
				})
		} else {
			initV := readers.UntrackValue(readEnv).item
			if initV.Decorative {
				dot.AccessHidden(true)
			} else if initV.Label != "" {
				dot.Role(ui.RoleStatus).Label(initV.Label)
			} else if summary := ui.Untrack(func() string { return accessibleSummaryIn(c, initV) }); summary != "" {
				dot.Role(ui.RoleStatus).Label(func() string {
					return accessibleSummaryIn(c, initV)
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
	baseReduced := motion.Reduced()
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
			if v.Size == Small {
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

	if envDyn {
		pill.AccessHidden(func() bool { return readEnv().item.Decorative })
		if key&shapeLabel != 0 {
			label := func() string {
				item := readEnv().item
				if item.Decorative {
					return ""
				}
				return item.Label
			}
			pill.Label(label)
			if key&shapeIconOnly != 0 {
				pill.Tooltip(label)
			}
		}
	} else {
		initV := readers.UntrackValue(readEnv).item
		if initV.Decorative {
			pill.AccessHidden(true)
		} else if key&shapeLabel != 0 {
			pill.Label(initV.Label)
			if key&shapeIconOnly != 0 {
				pill.Tooltip(initV.Label)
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
					if v.Size == Small {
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
					if v.Size == Small {
						fontSize = max(9, tok.Typography.Micro-1)
					}
					return s.Of(s.FontSize(fontSize), s.TextColor(fg))
				}),
			)
			if key&shapeLabel != 0 {
				lbl.AccessHidden(true)
			} else if envDyn {
				lbl.AccessHidden(func() bool { return readEnv().item.Decorative })
			} else if readers.UntrackValue(readEnv).item.Decorative {
				lbl.AccessHidden(true)
			}
		}
	})

	return pill
}
