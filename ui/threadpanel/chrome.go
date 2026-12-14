package threadpanel

import (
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

func panelText(key string, args map[string]any) string {
	return i18n.Text(key, args)
}

func panelTextLive(key string, args map[string]any) prop.Text {
	return func() string { return i18n.Text(key, args) }
}

func withPanelOverlayReduced(reduced bool, build func()) {
	if reduced {
		theme.WithReducedMotion(readers.FlagOf(prop.True), build).Style(paintutil.AnchorStyle).PassThrough(true).IgnoreInput(true).AccessHidden(true)
		return
	}
	build()
}

func renderDrillBackBar(title string, onBack func(), trailing func(), reduced bool) {
	c := ui.Current()
	tok := *theme.TokensOf().Peek()
	backLabel := panelText("threadPanelBack", nil)
	backIcon := icons.ArrowLeft()
	if panelRTL(c) {
		backIcon = icons.ArrowRight()
	}
	ui.Row().Style(s.Width(s.Fill), s.Height(36), s.NoShrink(true), s.Padding(0, theme.SpaceTight), s.Align(s.Center), s.Gap(theme.SpaceMicro), s.BorderColor(seamColor(tok)), s.BorderWidth(0, 0, 1, 0)).Children(func() {
		onPanelClick(button.IconButton(backLabel, backIcon, button.Style{
			Variant: button.Quiet,
			Size:    button.Compact,
		}).Key("drill-back").Tooltip(backLabel), onBack)
		ui.Text(title).Style(s.FontSize(tok.Typography.Body), s.FontWeight(600), s.TextColor(tok.Text.Primary), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(48), s.Grow(1))
		if trailing != nil {
			trailing()
		}
	})
}

func applyLeadingPaneDivider(tok theme.Tokens, el ui.Element) ui.Element {
	c := ui.Current()
	if panelRTL(c) {
		return el.Style(s.BorderWidth(0, 0, 0, theme.BorderWidthBase)).Style(s.BorderColor(seamColor(tok)))
	}
	return el.Style(s.BorderWidth(0, theme.BorderWidthBase, 0, 0)).Style(s.BorderColor(seamColor(tok)))
}

func renderEmptyPanelState(icon *ui.SVG, title, detail string) {
	tok := *theme.TokensOf().Peek()
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Align(s.Center), s.Justify(s.Center), s.Padding(theme.SpaceSection), s.Gap(theme.SpaceMicro)).Children(func() {
		if icon != nil {
			ui.Icon(icon).Style(s.Width(theme.IconDefault), s.Height(theme.IconDefault), s.TextColor(tok.Text.Muted)).AccessHidden(true)
		}
		if title != "" {
			ui.Text(title).Style(s.FontSize(tok.Typography.Body), s.FontWeight(500), s.TextColor(tok.Text.Secondary))
		}
		if detail != "" {
			ui.Text(detail).Style(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
		}
	})
}

func renderPromoteTabIconButton(
	key, label, tooltip string,
	sheen, reduced bool,
	onClick func(),
) ui.Element {
	c := ui.Current()
	icon := icons.SquareArrowOutUpLeft()
	if !sheen || reduced {
		return onPanelClick(button.IconButton(label, icon, button.Style{
			Variant: button.Quiet,
			Size:    button.Compact,
		}).Key(key).KeepFocus().Style(s.NoShrink(true)).Tooltip(tooltip), onClick)
	}
	iconSize := button.Compact.IconSize()
	pace := motion.PaceOf(motion.CadenceAmbient)
	rtl := panelRTL(c)

	return onPanelClick(button.Button(label, button.Options{
		Style: button.Style{
			Variant:  button.Quiet,
			Size:     button.Compact,
			IconOnly: true,
		},
		Content: func() {
			glyph := ui.Box().Key("glyph").Style(s.Width(iconSize), s.Height(iconSize), s.NoShrink(true)).AccessHidden(true)
			inView, disabled := glyph.InView(ui.InViewOptions{}), paintutil.ObserveHost(glyph)
			active, hidden, still := c.WindowActive(), c.WindowHidden(), motion.Reduced(reduced)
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
			readers.WatchSnapshot(pace.Get, func(next, prev motion.FramePace) {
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
				baseInk, hiInk := paintutil.IconSheenColors(*theme.TokensPtrFor(p.Theme()))
				baseInk, hiInk = p.Theme().Resolve(baseInk), p.Theme().Resolve(hiInk)
				if !mounted || p.Disabled() || !running.Peek() || !paintutil.VisibleOverlap(r, p.Visible()) {
					cancel()
					p.Icon(icon, r, baseInk)
					return
				}
				active, nextWake := paintutil.PaintIconSheen(p, icon, r, p.Now(), baseInk, hiInk, rtl)
				if active {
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
	}).Key(key).KeepFocus().Style(s.NoShrink(true)).Tooltip(tooltip), onClick)
}
