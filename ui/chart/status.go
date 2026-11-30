package chart

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func chartStatus(c *ui.Context, t theme.Tokens, loading bool, message string) {
	if loading {
		ui.Text(c, i18n.Text(c, "lineLoading", nil)).FontSize(t.Typography.Caption).TextColor(t.Text.Secondary)
	}
	if message != "" {
		ui.Text(c, message).FontSize(t.Typography.Caption).TextColor(t.Status.Danger.Text).Selectable()
	}
}

func chartEmpty(c *ui.Context, t theme.Tokens, height float32, loading bool, message string) {
	if loading || message != "" {
		return
	}
	ui.Box(c).FillWidth().Height(height).Justify(ui.Center).AlignItems(ui.Center).Children(func() {
		ui.Text(c, i18n.Text(c, "lineEmpty", nil)).FontSize(t.Typography.Caption).TextColor(t.Text.Secondary)
	})
}
