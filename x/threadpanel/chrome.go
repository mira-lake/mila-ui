package threadpanel

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/seamdivider"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func threadPanelSafeKey(prefix, raw string) string {
	return keyutil.SafeKey(prefix, raw)
}

func threadPanelHashKey(prefix string, parts ...string) string {
	return keyutil.HashKey(prefix, parts...)
}

func panelGroupTransition(reduced bool) s.Attr {
	if reduced {
		return s.Of()
	}
	pose := s.Of(s.Collapse(true), s.Opacity(0))
	return s.Of(ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: theme.DurationNormal, Ease: overlay.EnterEase}}), s.Enter(pose), s.Exit(pose))
}

func saturatingAddUint64(a, b uint64) uint64 {
	return threadcore.SaturatingAddUint64(a, b)
}

const (
	// WideSplitThreshold is the container width in DIPs at which inspector
	// panels switch from narrow single-column drill-down to side-by-side
	// master-detail layout.
	WideSplitThreshold float32 = 520
)

func seamColor(tok theme.Tokens) s.Color {
	return seamdivider.SeamColor(tok)
}

func seamBorderColor(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.BorderColor(func() s.Color { return seamColor(*tokens.Get()) })
}

func monoFont(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.Font(func() string { return tokens.Get().Typography.MonoFont })
}

func mutedMicro(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.Of(paintutil.MicroSize(tokens), paintutil.MutedText(tokens))
}

func primaryCaption(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.Of(paintutil.CaptionSize(tokens), paintutil.PrimaryText(tokens))
}

func panelTextFor(locale, key string, args map[string]any) string {
	return i18n.TextFor(locale, key, args)
}

func panelTextIn(c *ui.Context, key string, args map[string]any) string {
	return i18n.TextFor(i18n.ResolveLocaleIn(c), key, args)
}

func panelTextLive(key string, args map[string]any) prop.Text {
	c := ui.Current()
	return func() string { return panelTextIn(c, key, args) }
}

func renderDrillBackBar(title prop.Text, onBack func(), trailing func()) {
	c := ui.Current()
	tokens := theme.TokensOf()
	backLabel := i18n.Live(c, "threadPanelBack")
	ui.Row().Style(
		s.Width(s.Fill),
		s.Height(36),
		s.NoShrink(true),
		s.Padding(0, theme.SpaceTight),
		s.Align(s.Center),
		s.Gap(theme.SpaceMicro),
		seamBorderColor(tokens),
		s.BorderWidth(0, 0, 1, 0),
	).Children(func() {
		btn := button.Button(backLabel, button.Options{
			Style: button.Style{
				Variant:  button.Quiet,
				Size:     button.Compact,
				IconOnly: true,
			},
			Icon: func() *ui.SVG {
				if c.Direction() == ui.RightToLeft {
					return icons.ArrowRight()
				}
				return icons.ArrowLeft()
			},
		}).Key("drill-back").Tooltip(backLabel)
		bindPanelClick(btn, onBack)
		ui.Text(propTextOr(title, "")).Style(
			paintutil.PrimaryBody(tokens),
			s.FontWeight(600),
			s.SingleLine(true),
			s.Ellipsis("…"),
			s.MinWidth(48),
			s.Grow(1),
		)
		if trailing != nil {
			trailing()
		}
	})
}

func applyLeadingPaneDivider(tokens ui.Reader[*theme.Tokens], el ui.Element) ui.Element {
	c := ui.Current()
	return el.Style(
		seamBorderColor(tokens),
		s.Dynamic(func() s.Attr {
			if c.Direction() == ui.RightToLeft {
				return s.BorderWidth(0, 0, 0, theme.BorderWidthBase)
			}
			return s.BorderWidth(0, theme.BorderWidthBase, 0, 0)
		}),
	)
}

func renderEmptyPanelState(icon *ui.SVG, title, detail prop.Text) {
	tokens := theme.TokensOf()
	ui.Column().Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.MinWidth(0),
		s.MinHeight(0),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Padding(theme.SpaceSection),
		s.Gap(theme.SpaceMicro),
	).Children(func() {
		if icon != nil {
			ui.Icon(icon).Style(
				s.Width(theme.IconDefault),
				s.Height(theme.IconDefault),
				paintutil.MutedText(tokens),
			).AccessHidden(true)
		}
		if title != nil {
			ui.Show(func() bool { return title() != "" }, func() {
				ui.Text(title).Style(paintutil.SecondaryBody(tokens), s.FontWeight(500))
			})
		}
		if detail != nil {
			ui.Show(func() bool { return detail() != "" }, func() {
				ui.Text(detail).Style(paintutil.MutedCaption(tokens))
			})
		}
	})
}

func packFramePace(p motion.FramePace) uint64 {
	return uint64(math.Float32bits(p.FPS))<<32 | uint64(math.Float32bits(p.SoftwareFPS))
}

func renderPromoteTabIconButton(
	key string,
	label, tooltip prop.Text,
	sheen bool,
	onClick func(),
) ui.Element {
	c := ui.Current()
	icon := icons.SquareArrowOutUpLeft()
	if !sheen {
		return bindPanelClick(button.IconButton(propTextOr(label, ""), icon, button.Style{
			Variant: button.Quiet,
			Size:    button.Compact,
		}).Key(key).KeepFocus().Style(s.NoShrink(true)).Tooltip(propTextOr(tooltip, "")), onClick)
	}
	iconSize := button.Compact.IconSize()
	pace := motion.PaceOf(motion.CadenceAmbient)

	return bindPanelClick(button.Button(propTextOr(label, ""), button.Options{
		Style: button.Style{
			Variant:  button.Quiet,
			Size:     button.Compact,
			IconOnly: true,
		},
		Content: func() {
			glyph := ui.Box().Key("glyph").Style(s.Width(iconSize), s.Height(iconSize), s.NoShrink(true)).AccessHidden(true)
			glyphTokens := paintutil.ObserveTheme(glyph)
			paintutil.Bind(func() uint64 { return paintutil.TokenStamp(glyphTokens.Get()) }, glyph)
			inView := glyph.InView(ui.InViewOptions{})
			disabled := paintutil.EffectiveDisabled(glyph)
			active, hidden, still := c.WindowActive(), c.WindowHidden(), motion.Reduced()
			running := ui.NewMemo(func() bool {
				return active.Get() && !hidden.Get() && !still.Get() && !disabled.Get() && inView.Get()
			})
			// Only the sweep needs paced frames. Sleep until the next cycle between sweeps.
			timer := paintutil.NewRepaintTimer(glyph)
			var wake func()
			cancel := func() {
				timer.Cancel()
				if wake != nil {
					wake()
					wake = nil
				}
			}
			mounted := true
			ui.OnCleanup(func() {
				mounted = false
				cancel()
			})
			readers.WatchUint64(func() uint64 { return packFramePace(pace.Get()) }, func(next, prev uint64) {
				if next != prev && running.Peek() && wake == nil {
					glyph.Repaint()
				}
			})
			ui.Watch(running.Get, func(on, _ bool) {
				if !on {
					cancel()
				}
				glyph.Repaint()
			})
			glyph.Draw(func(p *ui.Painter, r ui.Rect) {
				if r.W <= 0 || r.H <= 0 {
					cancel()
					return
				}
				tok := paintutil.PainterTokens(p.Theme(), glyphTokens.Peek())
				baseInk, hiInk := paintutil.IconSheenColors(*tok)
				baseInk = paintutil.PainterColor(p, tok, baseInk)
				hiInk = paintutil.PainterColor(p, tok, hiInk)
				if !mounted || p.Disabled() || !running.Peek() || !paintutil.VisibleOverlap(r, p.Visible()) {
					cancel()
					p.Icon(icon, r, baseInk)
					return
				}
				rtl := panelRTL(c)
				activeSweep, nextWake := paintutil.PaintIconSheen(p, icon, r, p.Now(), baseInk, hiInk, rtl)
				if activeSweep {
					timer.Request(p, motion.BoundedFrameDelay(pace.Peek().EffectiveFPS(p.Accelerated()), 0))
					return
				}
				timer.Cancel()
				if wake == nil && nextWake > 0 {
					wake = c.After(nextWake, func() {
						wake = nil
						if glyph.Valid() && running.Peek() {
							glyph.Repaint()
						}
					})
				}
			})
		},
	}).Key(key).KeepFocus().Style(s.NoShrink(true)).Tooltip(propTextOr(tooltip, "")), onClick)
}
