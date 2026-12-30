package tag

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceinput"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	tagHeight        float32 = 24
	tagCloseSize     float32 = 18
	tagIconSize      float32 = 13
	tagCloseIconSize float32 = 12
	tagPadX          float32 = 8
	tagIconPad       float32 = 6
	tagClosePad      float32 = 3
	tagGap           float32 = 4
)

var tagPressTransition = &ui.Transition{
	Animation: ui.Animation{Spring: ui.SpringOptions{Duration: theme.DurationRelease, Bounce: 0.12}},
	Pose:      true,
}

// Variant selects a tag's surface treatment without changing its behavior.
type Variant uint8

const (
	// Subtle pairs a soft semantic tint with a quiet matching border.
	Subtle Variant = iota
	// Solid fills the tag with a high-contrast semantic or custom color.
	Solid
	// Outline uses a transparent face with a 1-DIP semantic border.
	Outline
)

// Tone selects a semantic role from the active Mila appearance.
type Tone uint8

const (
	// Neutral selects the quiet neutral status tone.
	Neutral Tone = iota
	// Brand selects the brand accent tone.
	Brand
	// Processing selects the active window accent or info tone.
	Processing
	// Success selects the success status tone.
	Success
	// Warning selects the warning status tone.
	Warning
	// Danger selects the danger status tone.
	Danger
)

// Size selects a tag's vertical density without changing its semantics.
type Size uint8

const (
	// Medium is the standard 24-DIP tag pill.
	Medium Size = iota
	// Micro is a dense inline pill for table cells and compact metadata badges.
	Micro
)

// Options configures a compact metadata, status, removable or checkable tag.
// OnClose adds a trailing native remove button on Tag; the consuming host owns
// the collection and may approve, defer or reject removal (preventing default).
// Spin continuously rotates Icon during painting without rebuilding the view;
// CheckableTag rotates only when checked. Reduced motion keeps the glyph static.
// Pill rounds the tag into a full capsule (theme.RadiusPill).
// Dot renders a 6x6 semantic status indicator before the label when neither
// Spin nor Icon is set (precedence: Spin > Icon > Dot).
// Disable tags by chaining native Element.Disabled on the returned element or
// an ancestor container, and configure reduced motion via theme.WithReducedMotion
// or motion.Adopt.
type Options struct {
	// Tone returns the semantic theme color role used when Color is unset.
	Tone func() Tone
	// Variant selects Subtle (default), Solid, or Outline surface styling.
	Variant Variant
	// Size selects standard Medium (24 DIP) or dense Micro vertical sizing.
	Size Size
	// Pill rounds the tag corners into a full capsule.
	Pill bool
	// Dot renders a 6x6 semantic status dot before the label when neither Spin nor Icon is set.
	Dot bool
	// Monospace renders the tag label in the theme monospace font family.
	Monospace bool
	// Color returns an optional custom seed color that overrides Tone when alpha is nonzero.
	Color func() s.Color
	// Borderless suppresses the outer 1-DIP border on Solid tags and on Subtle
	// base surfaces whose resolved fill is neither transparent nor equal to
	// Surface.Canvas; Outline tags always keep a border. On CheckableTag,
	// unchecked Solid tags use the Subtle base surface, and checked Subtle tags
	// evaluate Borderless on the base Subtle surface before any OLED wash fill.
	Borderless bool
	// Icon returns an optional decorative leading SVG glyph.
	Icon func() *ui.SVG
	// Spin rotates Icon when motion is enabled. CheckableTag also requires a checked state.
	Spin prop.Bool
	// OnClose adds a trailing native remove button and runs when the user requests removal.
	OnClose func()
	// CloseIcon overrides the trailing remove button glyph when OnClose is set.
	CloseIcon func() *ui.SVG
	// CloseLabel overrides the localized accessible label of the trailing remove button.
	CloseLabel prop.Text
}

// LinkTagOptions configures a navigable tag backed by native ui.Link.
// External announces an off-app destination without forcing browser tabs or
// bypassing the host's URL service.
type LinkTagOptions struct {
	// Tone returns the semantic theme color role used when Color is unset.
	Tone func() Tone
	// Variant selects Subtle (default), Solid, or Outline surface styling.
	Variant Variant
	// Color returns an optional custom seed color that overrides Tone when alpha is nonzero.
	Color func() s.Color
	// Borderless suppresses the outer 1-DIP border on Solid link tags and on
	// Subtle link tags whose resolved base fill is neither transparent nor
	// equal to Surface.Canvas; Outline link tags always keep a border.
	Borderless bool
	// Icon returns an optional decorative leading SVG glyph.
	Icon func() *ui.SVG
	// External appends an external-destination indicator and localized accessible description.
	External bool
}

// Tag renders a compact metadata chip. Set OnClose to add a keyboard-accessible
// dismiss button. Chain Element.Disabled on the returned element or an ancestor
// to disable it.
func Tag[S ui.StringValue](label S, o Options) ui.Element {
	readLabel, _, _ := readers.MemoString(label)
	return mountTag(ui.Current(), readLabel, o)
}

func mountTag(c *ui.Context, readLabel func() string, o Options) ui.Element {
	readIcon := func() *ui.SVG { return readSVGOrNil(o.Icon) }
	readSpin := func() bool { return prop.ReadBool(o.Spin) }
	reduced := motion.Reduced()

	row := ui.Row().DimDisabled(false)
	tokens := paintutil.ObserveTheme(row)

	showDot := func() bool {
		return o.Dot && readIcon() == nil && !readSpin()
	}

	resolveColors := func(tok theme.Tokens) (theme.Tone, tagFaceColors, tagFaceColors, bool) {
		tk := readToneOrNeutral(o.Tone)
		custom := paintutil.Color(tok.Native, readColorOrZero(o.Color))
		tone := resolveTagTone(tok, tok.AccentSeed(), tk, custom)
		colors := resolveTagColors(tok, tone, tk, custom, o.Variant, o.Borderless)
		neutral := tk == Neutral && custom.A == 0 && o.Variant == Subtle
		chip := neutral && o.OnClose != nil && !o.Borderless && !o.Pill
		if neutral && o.OnClose == nil && colors.edge.A != 0 {
			colors.edge = themerecipe.NeutralTagBorder(&tok)
		}
		if chip {
			colors.fg = tok.Text.Primary
			colors.hoverBg, colors.pressBg = tok.Surface.Hover, tok.Surface.Pressed
		}
		return tone, colors, disabledTagColors(tok, colors, o.Variant), chip
	}

	var (
		cachedTokens *theme.Tokens
		cachedFg     s.Color
		cachedDis    s.Color
		repaintIcon  func()
	)

	row.Style(s.Dynamic(func() s.Attr {
		tokPtr := tokens.Get()
		tok := *tokPtr

		_, colors, disColors, chip := resolveColors(tok)
		inkChanged := cachedTokens != nil && (cachedFg != colors.fg || cachedDis != disColors.fg)
		cachedTokens, cachedFg, cachedDis = tokPtr, colors.fg, disColors.fg
		if inkChanged && repaintIcon != nil {
			repaintIcon()
		}
		leading := readIcon() != nil || showDot()
		m := resolveTagMetrics(o.Size, leading, o.OnClose != nil)
		var frame s.Attr
		if chip {
			frame = s.Of(themerecipe.Chip(tokPtr), themerecipe.DisabledChip(tokPtr))
		} else {
			frame = s.Of(s.Radius(tagRadius(tok, o.Pill)), s.Background(colors.bg), s.BorderWidth(theme.BorderWidthBase), s.BorderColor(colors.edge),
				s.Disabled(s.Background(disColors.bg), s.BorderColor(disColors.edge)))
		}
		var clipAttr s.Attr
		if o.Pill && o.OnClose == nil {
			clipAttr = s.Overflow(s.Clip)
		}
		var shrinkAttr s.Attr
		if m.micro {
			shrinkAttr = s.NoShrink(true)
		}
		return s.Of(
			s.MinWidth(0),
			s.MaxWidth(s.Percent(100)),
			s.MinHeight(m.minH),
			s.Padding(s.Pad(m.padY, m.padEnd, m.padY, m.padStart).Logical()),
			s.Gap(tagGap),
			s.Align(s.Center),
			frame,
			s.TextColor(colors.fg),
			s.Disabled(s.TextColor(disColors.fg)),
			clipAttr,
			shrinkAttr,
		)
	}))

	row.Children(func() {
		renderLabel := func() {
			tagLeadingIcon(
				o.Icon,
				readSpin, reduced, tokens,
				func(tok *theme.Tokens, disabled bool) s.Color {
					if tok == cachedTokens {
						if disabled {
							return cachedDis
						}
						return cachedFg
					}
					var colors, disColors tagFaceColors
					readers.Untrack(func() { _, colors, disColors, _ = resolveColors(*tok) })
					if disabled {
						return disColors.fg
					}
					return colors.fg
				},
				o.Spin != nil, nil,
				&repaintIcon,
			)

			tagLeadingDot(tokens, o.Dot && (o.Icon != nil || o.Spin != nil), showDot, func(tok theme.Tokens) s.Color {
				tone, colors, _, _ := resolveColors(tok)
				if o.Variant == Solid {
					return colors.fg
				}
				return tone.Mark
			})

			tagText(tokens, o.Size, o.Monospace, readLabel)
		}

		if o.OnClose != nil {
			// Shrink the label group first so the close button stays reachable in narrow containers.
			ui.Row().
				Style(s.MinWidth(0), s.Shrink(1), s.Gap(tagGap), s.Align(s.Center), s.Overflow(s.ClipX)).
				Children(renderLabel)

			closeBtn := ui.ButtonBase().DimDisabled(false)
			var consumeBlocked func() bool
			closeFn := func() {
				if o.OnClose == nil || (consumeBlocked != nil && consumeBlocked()) {
					return
				}
				o.OnClose()
			}
			// Register key handling before bindReleaseBlocked so release-guard
			// key resets run first while repeats are suppressed before ButtonBase.
			closeBtn.OnKey(func(k ui.KeyEvent) bool {
				if k.Mods != 0 {
					return false
				}
				switch k.Key {
				case ui.KeyDelete, ui.KeyBackspace:
					if !k.Repeat {
						closeFn()
					}
					return true
				case ui.KeyEnter, ui.KeySpace:
					return k.Repeat
				}
				return false
			})
			consumeBlocked = bindReleaseBlocked(closeBtn, nil)

			resolveCloseLabel := func() string {
				if lbl := prop.ReadText(o.CloseLabel); lbl != "" {
					return lbl
				}
				return i18n.TextFor(i18n.ResolveLocaleIn(c), "tagClose", map[string]any{"label": readLabel()})
			}
			closeBtn.Label(resolveCloseLabel).Tooltip(resolveCloseLabel)
			bindTagFocusRing(closeBtn, tokens)

			closeBtn.Style(s.Dynamic(func() s.Attr {
				tok := *tokens.Get()
				_, colors, disColors, chip := resolveColors(tok)
				ink, disabledInk := colors.fg, disColors.fg
				if chip {
					ink, disabledInk = themerecipe.ChipCloseInk(&tok, false), themerecipe.ChipCloseInk(&tok, true)
				}
				radius := tagRadius(tok, o.Pill)
				return s.Of(
					s.Size(s.Px(tagCloseSize), s.Px(tagCloseSize)),
					s.NoShrink(true),
					s.Radius(theme.NestedRadius(radius, 2)),
					s.Cursor(s.CursorPointer),
					s.Background(s.Transparent),
					s.TextColor(ink),
					s.Hover(s.Background(colors.hoverBg), s.TextColor(colors.fg)),
					s.Pressed(s.Background(colors.pressBg), s.TextColor(colors.fg)),
					s.Disabled(
						s.Cursor(s.CursorDefault),
						s.Background(s.Transparent),
						s.TextColor(disabledInk),
					),
				)
			}))

			closeBtn.Children(func() {
				ui.Icon(func() *ui.SVG {
					if g := readSVGOrNil(o.CloseIcon); g != nil {
						return g
					}
					return icons.X()
				}).Style(s.Size(s.Px(tagCloseIconSize), s.Px(tagCloseIconSize))).AccessHidden(true)
			})

			closeBtn.OnClick(closeFn)
		} else {
			renderLabel()
		}
	})
	return row
}

// LinkTag renders a compact tag backed by native ui.Link navigation.
// Relative paths push to an enclosing Router; full URLs open via host services.
// Click and Enter activate; Space retains native page scrolling.
// Passing an empty url disables the inner link safely.
func LinkTag[S ui.StringValue](label S, url string, o LinkTagOptions) ui.Element {
	readLabel, _, _ := readers.MemoString(label)
	return mountLinkTag(ui.Current(), url, readLabel, o)
}

func mountLinkTag(c *ui.Context, url string, readLabel func() string, o LinkTagOptions) ui.Element {
	readIcon := func() *ui.SVG { return readSVGOrNil(o.Icon) }
	reduced := motion.Reduced()

	box := ui.Row().
		Style(s.MinWidth(0), s.MaxWidth(s.Percent(100)), s.Align(s.Stretch)).
		DimDisabled(false)
	tokens := paintutil.ObserveTheme(box)

	alive := true
	ui.OnCleanup(func() { alive = false })
	tempBlock := ui.NewSignal(false).OwnedWrite()

	resolveLinkColors := func(tok theme.Tokens) (tagFaceColors, tagFaceColors) {
		tk := readToneOrNeutral(o.Tone)
		custom := paintutil.Color(tok.Native, readColorOrZero(o.Color))
		tone := resolveTagTone(tok, tok.AccentSeed(), tk, custom)
		colors := resolveTagColors(tok, tone, tk, custom, o.Variant, o.Borderless)
		disColors := disabledTagColors(tok, colors, o.Variant)
		return colors, disColors
	}

	var obsEnabledRelease bool
	box.Children(func() {
		link := ui.Link(readLabel, url).Label(readLabel).DimDisabled(false)
		link.Disabled(func() bool { return url == "" || tempBlock.Get() })

		var pointerPressed bool
		link.OnPointer(func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				pointerPressed = ev.Button == 0
				obsEnabledRelease = false
			case ui.PointerRelease:
				if ev.Button != 0 {
					return
				}
				wasPressed := pointerPressed
				pointerPressed = false
				r := link.LayoutBounds()
				inBounds := ev.X >= 0 && ev.Y >= 0 && ev.X <= r.W && ev.Y <= r.H
				if !inBounds {
					obsEnabledRelease = false
					return
				}
				blocked := !wasPressed || !obsEnabledRelease
				obsEnabledRelease = false
				if blocked {
					tempBlock.Set(true)
					c.Post(func() {
						if alive {
							tempBlock.Set(false)
						}
					})
				}
			case ui.PointerCancel:
				pointerPressed = false
				obsEnabledRelease = false
			}
		})
		link.OnKey(func(k ui.KeyEvent) bool {
			obsEnabledRelease = false
			if tempBlock.Peek() {
				tempBlock.Set(false)
			}
			return repeatEnter(k)
		})

		bindTagFocusRing(link, tokens)

		if o.External {
			link.Description(func() string {
				return i18n.TextFor(i18n.ResolveLocaleIn(c), "linkExternal", nil)
			})
		}

		var (
			cachedFg  s.Color
			cachedDis s.Color
		)

		link.Style(s.Dynamic(func() s.Attr {
			tokPtr := tokens.Get()
			tok := *tokPtr
			colors, disColors := resolveLinkColors(tok)
			cachedFg, cachedDis = colors.fg, disColors.fg
			red := reduced.Get()

			padStart := tagPadX
			if readIcon() != nil {
				padStart = tagIconPad + tagIconSize + tagGap
			}
			padEnd := tagPadX
			if o.External {
				padEnd = tagIconPad + tagCloseIconSize + tagGap
			}

			pressAttr := s.Pressed(s.Background(colors.pressBg), s.Underline(false))
			var animAttr s.Attr
			if !red {
				pressAttr = s.Pressed(s.Background(colors.pressBg), s.Underline(false), s.Scale(0.975))
				animAttr = ui.Animate(tagPressTransition)
			}

			return s.Of(
				s.MinWidth(0),
				s.MaxWidth(s.Percent(100)),
				s.Shrink(1),
				s.MinHeight(tagHeight),
				s.Padding(s.Pad(3, padEnd, 3, padStart).Logical()),
				s.Radius(tok.Radius.Small),
				s.FontSize(tok.Typography.Caption),
				s.FontWeight(s.Medium),
				s.LineHeight(1.34),
				s.NoWrap(true),
				s.MaxLines(1),
				s.Ellipsis("…"),
				s.Underline(false),
				s.Background(colors.bg),
				s.TextColor(colors.fg),
				s.BorderWidth(theme.BorderWidthBase),
				s.BorderColor(colors.edge),
				s.Hover(s.Background(colors.hoverBg), s.Underline(false)),
				pressAttr,
				s.Disabled(
					s.Background(disColors.bg),
					s.TextColor(disColors.fg),
					s.BorderColor(disColors.edge),
					s.Underline(false),
					s.Cursor(s.CursorDefault),
					s.Scale(1),
				),
				animAttr,
			)
		}))

		if o.Icon != nil || o.External {
			dirReader := mount.WatchDirection(c, box)
			var startIcon *ui.SVG
			type linkDecorSnap struct {
				icon   *ui.SVG
				dir    ui.Direction
				tokens *theme.Tokens
			}
			paintutil.RepaintOn(func() any {
				startIcon = readIcon()
				return linkDecorSnap{
					icon:   startIcon,
					dir:    dirReader.Get(),
					tokens: tokens.Get(),
				}
			}, link)

			// Paint leading and external icons over the native ui.Link so the link
			// retains RoleLink, keyboard Enter navigation, and Router/URL dispatch.
			link.DrawOver(func(p *ui.Painter, r ui.Rect) {
				if startIcon == nil && !o.External {
					return
				}
				base := tokens.Peek()
				tok := paintutil.PaintTokens(base, p.Theme())
				var fg s.Color
				if tok == base {
					if p.Disabled() {
						fg = cachedDis
					} else {
						fg = cachedFg
					}
				} else {
					var normal, disabled tagFaceColors
					readers.Untrack(func() { normal, disabled = resolveLinkColors(*tok) })
					fg = normal.fg
					if p.Disabled() {
						fg = disabled.fg
					}
				}
				fg = p.Theme().Resolve(fg)
				rtl := dirReader.Peek() == ui.RightToLeft
				if startIcon != nil {
					x := r.X + tagIconPad
					if rtl {
						x = r.X + r.W - tagIconPad - tagIconSize
					}
					p.Icon(startIcon, ui.Rect{X: x, Y: r.Y + (r.H-tagIconSize)/2, W: tagIconSize, H: tagIconSize}, fg)
				}
				if o.External {
					x := r.X + r.W - tagIconPad - tagCloseIconSize
					if rtl {
						x = r.X + tagIconPad
					}
					p.Icon(icons.ExternalLink(), ui.Rect{X: x, Y: r.Y + (r.H-tagCloseIconSize)/2, W: tagCloseIconSize, H: tagCloseIconSize}, fg)
				}
			})

		}
		// Passive sibling observer detects ancestor/box Disabled(true) synchronously
		// at PointerRelease without touching caller-owned box.Disabled.
		mount.ObserveRelease(box, func(ev ui.InputEvent) {
			if !alive {
				return
			}
			switch ev.Kind {
			case ui.InputPointerDown:
				if ev.Button == 0 {
					obsEnabledRelease = false
					if tempBlock.Peek() {
						tempBlock.Set(false)
					}
				}
			case ui.InputPointerUp:
				if ev.Button == 0 && !ev.Canceled {
					obsEnabledRelease = true
				}
			}
		})
	})

	return box
}

// CheckableTag edits a boolean filter or category selection with native checkbox
// semantics (RoleCheckBox, Space and pointer toggle, OnChange notices).
// Use OnChange to observe edits. OnClick replaces the toggle handler.
// Unchecked tags rest in a quiet neutral state; checked tags adopt Tone or Color
// (defaulting to Processing when Tone is Neutral and Color is unset).
// Passing a nil signal renders an inert checkbox with disabled accessibility
// semantics without binding Element.Disabled on the returned root.
func CheckableTag[S ui.StringValue](checked *ui.Signal[bool], label S, o Options) ui.Element {
	readLabel, _, _ := readers.MemoString(label)
	return mountCheckableTag(checked, readLabel, o)
}

func repeatEnter(k ui.KeyEvent) bool { return k.Mods == 0 && k.Key == ui.KeyEnter && k.Repeat }

func mountCheckableTag(checked *ui.Signal[bool], readLabel func() string, o Options) ui.Element {
	readIcon := func() *ui.SVG { return readSVGOrNil(o.Icon) }
	readSpin := func() bool { return prop.ReadBool(o.Spin) }
	reduced := motion.Reduced()

	writable := checked != nil
	readChecked := readers.False
	if writable {
		readChecked = checked.Get
	}

	var consumeBlocked func() bool
	var unavailable ui.Reader[bool]
	if writable {
		unavailable = readers.Func[bool](func() bool { return consumeBlocked != nil && consumeBlocked() })
	}
	cb := choiceinput.Checkbox(checked, unavailable).DimDisabled(false).Label(readLabel)
	tokens := paintutil.ObserveTheme(cb)
	if writable {
		cb.OnKey(repeatEnter)
		consumeBlocked = bindReleaseBlocked(cb, nil)
		bindTagFocusRing(cb, tokens)
	} else {
		cb.KeepFocus()
	}

	showDot := func() bool {
		return o.Dot && readIcon() == nil && !readSpin()
	}

	resolveCheckColors := func(tok theme.Tokens, on bool) (theme.Tone, tagFaceColors, tagFaceColors, s.Color) {
		vr := o.Variant
		bl := o.Borderless
		tone := tok.Status.Neutral
		var colors tagFaceColors
		if on {
			tk := readToneOrNeutral(o.Tone)
			custom := paintutil.Color(tok.Native, readColorOrZero(o.Color))
			activeTone := tk
			if activeTone == Neutral && custom.A == 0 {
				activeTone = Processing
			}
			tone = resolveTagTone(tok, tok.AccentSeed(), activeTone, custom)
			colors = resolveTagColors(tok, tone, activeTone, custom, vr, bl)
			if vr == Subtle {
				wash := tok.InlineWash(tone)
				if wash != tone.Surface {
					// Elevate selected OLED checkable tags above resting black pills so
					// selected state stays clearly crisper and brighter than unselected.
					colors.bg = wash
					colors.hoverBg = tone.SurfaceHover
					colors.pressBg = tone.SurfacePressed
					if !bl {
						colors.edge = tone.Mark
					}
				}
			}
		} else {
			// Unchecked tags use the same quiet face regardless of solid emphasis.
			variant := Subtle
			if vr == Outline {
				variant = Outline
			}
			colors = resolveTagColors(tok, tone, Neutral, s.Color{}, variant, bl)
			if colors.edge.A != 0 {
				if tok.Surface.Base == tok.Surface.Canvas && variant != Outline {
					colors.edge = tok.Border.Subtle
				} else {
					colors.edge = tok.Border.Control
				}
			}
		}
		hoverFg := colors.fg
		if !on {
			hoverFg = tok.Text.Primary
			if vr == Outline {
				hoverFg = outlineTagInk(tok, hoverFg, colors.hoverBg, colors.pressBg)
			}
		}
		disColors := disabledTagColors(tok, colors, vr)
		return tone, colors, disColors, hoverFg
	}

	var (
		cachedTokens *theme.Tokens
		cachedOn     bool
		cachedFg     s.Color
		cachedDis    s.Color
		repaintIcon  func()
	)

	cb.Style(s.Dynamic(func() s.Attr {
		tokPtr := tokens.Get()
		tok := *tokPtr
		on := readChecked()

		_, colors, disColors, hoverFg := resolveCheckColors(tok, on)
		inkChanged := cachedTokens != nil && (cachedFg != colors.fg || cachedDis != disColors.fg || cachedOn != on)
		cachedTokens, cachedOn, cachedFg, cachedDis = tokPtr, on, colors.fg, disColors.fg
		if inkChanged && repaintIcon != nil {
			repaintIcon()
		}
		leading := readIcon() != nil || showDot()
		m := resolveTagMetrics(o.Size, leading, false)
		radius := tagRadius(tok, o.Pill)
		red := reduced.Get()

		var shrinkAttr s.Attr
		if m.micro {
			shrinkAttr = s.NoShrink(true)
		}
		if !writable {
			return s.Of(
				s.MinWidth(0),
				s.MaxWidth(s.Percent(100)),
				s.MinHeight(m.minH),
				s.Padding(s.Pad(m.padY, m.padEnd, m.padY, m.padStart).Logical()),
				s.Gap(tagGap),
				s.Align(s.Center),
				s.Radius(radius),
				s.Cursor(s.CursorDefault),
				s.Background(disColors.bg),
				s.TextColor(disColors.fg),
				s.BorderWidth(theme.BorderWidthBase),
				s.BorderColor(disColors.edge),
				shrinkAttr,
			)
		}

		pressAttr := s.Pressed(s.Background(colors.pressBg), s.TextColor(colors.fg))
		var animAttr s.Attr
		if !red {
			pressAttr = s.Pressed(s.Background(colors.pressBg), s.TextColor(colors.fg), s.Scale(0.975))
			animAttr = ui.Animate(tagPressTransition)
		}

		return s.Of(
			s.MinWidth(0),
			s.MaxWidth(s.Percent(100)),
			s.MinHeight(m.minH),
			s.Padding(s.Pad(m.padY, m.padEnd, m.padY, m.padStart).Logical()),
			s.Gap(tagGap),
			s.Align(s.Center),
			s.Radius(radius),
			s.Cursor(s.CursorPointer),
			s.Background(colors.bg),
			s.TextColor(colors.fg),
			s.BorderWidth(theme.BorderWidthBase),
			s.BorderColor(colors.edge),
			s.Hover(s.Background(colors.hoverBg), s.TextColor(hoverFg)),
			pressAttr,
			s.Disabled(
				s.Cursor(s.CursorDefault),
				s.Background(disColors.bg),
				s.TextColor(disColors.fg),
				s.BorderColor(disColors.edge),
				s.Scale(1),
			),
			shrinkAttr,
			animAttr,
		)
	}))

	cb.Children(func() {
		tagLeadingIcon(
			o.Icon,
			func() bool { return writable && readSpin() && readChecked() },
			reduced, tokens,
			func(tok *theme.Tokens, disabled bool) s.Color {
				on := ui.Untrack(readChecked)
				if tok == cachedTokens && on == cachedOn {
					if !writable || disabled {
						return cachedDis
					}
					return cachedFg
				}
				var colors, disColors tagFaceColors
				readers.Untrack(func() { _, colors, disColors, _ = resolveCheckColors(*tok, on) })
				if !writable || disabled {
					return disColors.fg
				}
				return colors.fg
			},
			writable && o.Spin != nil, readChecked,
			&repaintIcon,
		)

		tagLeadingDot(tokens, o.Dot && (o.Icon != nil || o.Spin != nil), showDot, func(tok theme.Tokens) s.Color {
			on := readChecked()
			tone, colors, _, _ := resolveCheckColors(tok, on)
			if !writable {
				return tok.Disabled.Icon
			}
			if on && o.Variant == Solid {
				return colors.fg
			}
			return tone.Mark
		})

		tagText(tokens, o.Size, o.Monospace, readLabel).AccessHidden(true)
	})
	return cb
}
