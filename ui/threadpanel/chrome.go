package threadpanel

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	// WideSplitThreshold is the container width in DIPs at which inspector
	// panels switch from narrow single-column drill-down to side-by-side
	// master-detail layout.
	WideSplitThreshold float32 = 520
)

func seamColor(tok theme.Tokens) ui.Color {
	if tok.Mode == theme.AppearanceLight {
		return tok.Border.Subtle
	}
	return tok.Border.Hairline
}

func panelText(c *ui.Context, key string, args map[string]any) string {
	return i18n.Text(c, key, args)
}

func renderDrillBackBar(c *ui.Context, title string, onBack func(), trailing func(), reduced bool) {
	tok := theme.TokensOf(c)
	backLabel := panelText(c, "threadPanelBack", nil)
	ui.Row(c).FillWidth().Height(36).Shrink(0).
		Padding(0, theme.SpaceTight).AlignItems(ui.Center).Gap(theme.SpaceMicro).
		BorderWidth(0, 0, 1, 0).BorderColor(seamColor(tok)).Children(func() {
		c.Key("drill-back")
		button.IconButton(c, backLabel, icons.ArrowLeft(), button.Style{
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
