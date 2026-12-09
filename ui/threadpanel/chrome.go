package threadpanel

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/seamdivider"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func threadPanelSafeKey(prefix, raw string) string {
	return keyutil.SafeKey(prefix, raw)
}

func threadPanelHashKey(prefix string, parts ...string) string {
	return keyutil.HashKey(prefix, parts...)
}

const maxTextWidthCacheEntries = 256

type textWidthCache struct {
	font     string
	size     float32
	weight   int
	features string
	locale   string
	zoom     float32
	widths   map[string]float32
}

func (tc *textWidthCache) measure(c *ui.Context, text, font string, size float32, weight int, features string) float32 {
	locale := c.Locale()
	zoom := c.Zoom()
	if tc.font != font || tc.size != size || tc.weight != weight || tc.features != features || tc.locale != locale || tc.zoom != zoom {
		tc.font = font
		tc.size = size
		tc.weight = weight
		tc.features = features
		tc.locale = locale
		tc.zoom = zoom
		clear(tc.widths)
	}
	if w, ok := tc.widths[text]; ok {
		return w
	}
	if tc.widths == nil {
		tc.widths = make(map[string]float32, 16)
	} else if len(tc.widths) >= maxTextWidthCacheEntries {
		clear(tc.widths)
	}
	w, _ := c.MeasureText(0, ui.Span{
		Text:     text,
		Font:     font,
		Size:     size,
		Weight:   weight,
		Features: features,
	})
	tc.widths[text] = w
	return w
}

type promoteSheenDisabledKey struct{}

var (
	panelDisclosureTransition = ui.ElementTransition{
		Duration:     theme.DurationNormal,
		ExitDuration: theme.DurationFast,
		Ease:         overlay.EnterEase,
		ExitEase:     ui.EaseIn,
		Enter:        &ui.Motion{Collapse: true, Opacity: 1},
		Exit:         &ui.Motion{Collapse: true, Opacity: 0},
	}
	panelImmediateTransition = ui.ElementTransition{
		Duration:     -1,
		ExitDuration: -1,
	}
)

func panelGroupTransition(c *ui.Context, reduced bool) ui.ElementTransition {
	if reduced || c.WindowHidden() {
		return panelImmediateTransition
	}
	return panelDisclosureTransition
}

func saturatingAddUint64(a, b uint64) uint64 {
	if math.MaxUint64-a < b {
		return math.MaxUint64
	}
	return a + b
}

const (
	// WideSplitThreshold is the container width in DIPs at which inspector
	// panels switch from narrow single-column drill-down to side-by-side
	// master-detail layout.
	WideSplitThreshold float32 = 520
)

func seamColor(tok theme.Tokens) ui.Color {
	return seamdivider.SeamColor(tok)
}

func panelText(c *ui.Context, key string, args map[string]any) string {
	return i18n.Text(c, key, args)
}

func renderDrillBackBar(c *ui.Context, title string, onBack func(), trailing func(), reduced bool) {
	tok := theme.TokensOf(c)
	backLabel := panelText(c, "threadPanelBack", nil)
	backIcon := icons.ArrowLeft()
	if c.Direction() == ui.RightToLeft {
		backIcon = icons.ArrowRight()
	}
	ui.Row(c).FillWidth().Height(36).Shrink(0).
		Padding(0, theme.SpaceTight).AlignItems(ui.Center).Gap(theme.SpaceMicro).
		BorderWidth(0, 0, 1, 0).BorderColor(seamColor(tok)).Children(func() {
		c.Key("drill-back")
		button.IconButton(c, backLabel, backIcon, button.Style{
			Variant:      button.Quiet,
			Size:         button.Compact,
			ReduceMotion: reduced,
		}).Tooltip(backLabel).OnClick(onBack)
		ui.Text(c, title).FontSize(tok.Typography.Body).FontWeight(600).
			TextColor(tok.Text.Primary).SingleLine().Ellipsis("…").MinWidth(48).Grow(1)
		if trailing != nil {
			trailing()
		}
	})
}

func applyLeadingPaneDivider(c *ui.Context, tok theme.Tokens, el ui.Element) ui.Element {
	if c.Direction() == ui.RightToLeft {
		return el.BorderWidth(0, 0, 0, theme.BorderWidthBase).BorderColor(seamColor(tok))
	}
	return el.BorderWidth(0, theme.BorderWidthBase, 0, 0).BorderColor(seamColor(tok))
}

func renderEmptyPanelState(c *ui.Context, icon *ui.SVG, title, detail string) {
	tok := theme.TokensOf(c)
	ui.Column(c).Fill().MinWidth(0).MinHeight(0).Center().
		Padding(theme.SpaceSection).Gap(theme.SpaceMicro).Children(func() {
		if icon != nil {
			ui.Icon(c, icon).Size(theme.IconDefault, theme.IconDefault).TextColor(tok.Text.Muted).AccessHidden(true)
		}
		if title != "" {
			ui.Text(c, title).FontSize(tok.Typography.Body).FontWeight(500).TextColor(tok.Text.Secondary)
		}
		if detail != "" {
			ui.Text(c, detail).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted)
		}
	})
}

func renderPromoteTabIconButton(
	c *ui.Context,
	key, label, tooltip string,
	sheen, reduced bool,
	onClick func(),
) ui.Element {
	icon := icons.SquareArrowOutUpLeft()
	if !sheen || motion.Reduced(c, reduced) {
		return button.IconButton(c.Key(key), label, icon, button.Style{
			Variant:      button.Quiet,
			Size:         button.Compact,
			ReduceMotion: reduced,
		}).KeepFocus().Shrink(0).Tooltip(tooltip).OnClick(onClick)
	}
	tok := theme.TokensOf(c)
	baseInk, hiInk := paintutil.IconSheenColors(tok)
	iconSize := button.Compact.IconSize()
	pace := motion.PaceOf(c, motion.CadenceAmbient)
	rtl := c.Direction() == ui.RightToLeft

	var btn ui.Element
	btn = button.Button(c.Key(key), label, button.Options{
		Style: button.Style{
			Variant:      button.Quiet,
			Size:         button.Compact,
			IconOnly:     true,
			ReduceMotion: reduced,
		},
		Content: func() {
			glyph := ui.Box(c.Key("glyph")).Size(iconSize, iconSize).Shrink(0).AccessHidden(true)
			watch := paintutil.BindDisabledWatch(c, glyph)
			disabled := ui.Local(glyph, promoteSheenDisabledKey{}, func() bool { return false })
			glyph.Draw(func(p *ui.Painter, r ui.Rect) {
				if off, _ := watch.Sample(c, disabled); off || !paintutil.PaintActive(c, r, p.Visible()) {
					p.Icon(icon, r, baseInk)
					return
				}
				active, nextWake := paintutil.PaintIconSheen(p, icon, r, p.Now(), baseInk, hiInk, rtl)
				if active {
					motion.RequestFrame(p, pace)
				} else if nextWake > 0 {
					p.After(nextWake)
				}
			})
		},
	}).KeepFocus().Shrink(0).Tooltip(tooltip).OnClick(onClick)
	return btn
}
